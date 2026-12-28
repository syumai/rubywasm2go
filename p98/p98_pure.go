package p98

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p88"
	"math"
	"unsafe"
)

func Fn80(m *base.Module, l0 int32) int32 {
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
	if B == 17161200 {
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
	Fn2371(m, o, 17161200)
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
	aR = Fn2500(m, 68, c, p)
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
	Fn2372(m, h, 16818215)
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
	Fn2345(m, E, 16779849, 0)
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
	Fn2365(m, 16883477, u)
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
	bp = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	P = bp
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2494(m, P, t)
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
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn186(m, b, l)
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
	Fn2345(m, v, 16877928, 0)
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
func Fn251(m *base.Module, l0 int32) int32 {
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
	if A == 17163796 {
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
	Fn2371(m, k, 17163796)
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
	b6 = Fn360(m, c)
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
	Fn361(m, S, aw, e+12, e+8, e+at)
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
	bI = Fn356(m, i)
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
	Fn357(m, l, G, x)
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
	bQ = Fn6978(m, H, 45, av, h)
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
	Fn2372(m, y, 16855314)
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
func Fn252(m *base.Module, l0 int32) int32 {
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
	if A == 17163796 {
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
	Fn2371(m, k, 17163796)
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
	b6 = Fn360(m, c)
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
	Fn361(m, S, aw, e+12, e+8, e+at)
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
	bI = Fn356(m, i)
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
	Fn357(m, l, G, x)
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
	bQ = Fn6978(m, H, 45, av, h)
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
	Fn2372(m, y, 16855314)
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
func Fn255(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, e, ae, af, q int32
	var r, bd, be, bf, bg, bh, bi, bj, s, bk, bl, ag, k, f, bm, bn int32
	var ah, ai, P, x, l, bo, y, Q, R, bp, aj, bq, br, ak, bs, al int32
	var bt, S, am, d, t, u, bu, bv, i, bw, an, bx, by, ao, ap, aq int32
	var ar, T, as, at, au, av, aw, ax, ay, U, bz, bA, az, aA, aB, bB int32
	var aC, bC, bD, bE, bF, V, bG, z, bH, bI, bJ, bK, bL, A, bM, bN int32
	var bO, c, aD, aE, bP, bQ, bR, bS, bT, bU, bV, aF, bW, bX, aG, aH int32
	var B, aI, g, bY, bZ, b0, W, aJ, aK, v, aL, aM, X, aN, aO, b1 int32
	var aP, aQ, Y, b2, aR, b3, b4, aS, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, C, ch, ci, cj, ck, Z, cl, cm, w, D, E, F int32
	var cn, co, cp, G, H, I, J, K, cq, cr, cs, ct, cu, cv, n, cw int32
	var cx, cy int32
	var cz, h, cA, o, L, aT, aU, aV, aW, aX, aY, aa, aZ, a0, ab, cB float64
	var ac, cC, a1, ad, N, O float64
	var a2 int64
	p = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	e = l0
	ae = p
	af = p
	q = p
	r = p
	h = float64(0)
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = p
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	k = ae
	f = af
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	P = k
	x = q
	l = r
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	R = P
p:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(s == aj) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	ak = R
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	d = e
	t = ak
	u = x
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	i = t
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto y
	}
	o = h
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	V = i
	ab = o
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	Z = V
	ad = ab
c:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	w = d
	D = Z
	E = u
	F = l
	N = ad
b:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
G:
	cp = m.G1
	if cp == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cz = *(*float64)(unsafe.Add(a, uint32(j)+20))
	e = a8
	ae = a9
	af = ba
	q = bb
	r = bc
	h = cz
	goto h
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = K
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 28
	m.StepsLeft = b
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	ag = bl - 16
	m.G0 = ag
	k = base.B2i32(e == 0)
	f = ag
	goto l
m:
	if k != 0 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	if e&3 != 0 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn&31 != 12 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = ah & -2
	P = ai
	x = ai
	l = ah
	goto n
o:
	y = P
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17163796 {
		ak = y
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if Q != 0 {
		y = Q
		goto I
	}
	R = Q
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, x, 17163796)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		G = e
		H = R
		I = x
		J = l
		O = h
		K = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = e + 20
	if l&1 == 0 {
		goto J
	}
	S = al
K:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	d = S
	t = am
	u = am & 128
	goto v
J:
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	S = bt
	goto K
w:
	if u != 0 {
		V = t
		ab = h
		goto B
	}
	if t&4 != 0 {
		Z = t
		ad = h
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bv
	goto x
y:
	m.StepsLeft = b - 1
	cA = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bx = m.G1
	if bx == an {
		G = d
		H = i
		I = u
		J = l
		O = h
		K = an
		goto a
	}
	o = cA
	goto z
A:
	ao = f + 12
	ap = f + 8
	aq = f + 4
	L = base.F64_convert_i32_s(i)
	if uint32(i-538000001) < 3392967295 {
		goto d
	}
	if base.B2i32(base.F64_le(o, L) == 0)&base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	ar = i << 2
	T = ar - 6884477
	if T < 0 {
		goto L
	}
	av = 146097
	aw = base.I32_div_u_s(T, av)
	ax = T - aw*av
	ay = aw
M:
	a2 = base.I64_extend_i32_u(ax|3) * 2939745
	U = base.I32_wrap_i64(a2)
	bz = base.B2i32(3598247879 < uint32(U))
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.I32_wrap_i64(int64(uint64(a2)>>32)) + ay*100 + bz
	bA = base.I32_div_u_s(U, int32(11758980))
	az = bA*2141 + 197913
	aA = int32(uint32(az) >> 16)
	if 3598247879 < uint32(U) {
		goto N
	}
	aB = aA
O:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aB
	bB = base.I32_div_u_s(az&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
P:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bD | 4
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE<<17 | bF<<22
	Z = i
	ad = o
	goto c
d:
	if base.F64_gt(o, L) != 0 {
		goto Q
	}
	aT = base.F64_floor(base.F64_div(base.F64_add(L, float64(-1.86721625e+06)), float64(36524.25)))
	aU = base.F64_sub(base.F64_add(aT, base.F64_convert_i32_s(i+1)), base.F64_floor(base.F64_mul(aT, float64(0.25))))
R:
	aV = base.F64_add(aU, float64(1524))
	aW = float64(365.25)
	aX = base.F64_floor(base.F64_div(base.F64_add(aV, float64(-122.1)), aW))
	aY = base.F64_sub(aV, base.F64_floor(base.F64_mul(aX, aW)))
	aa = base.F64_floor(base.F64_div(aY, float64(30.6001)))
	aC = base.F64_le(aa, float64(13))
	if aC != 0 {
		goto S
	}
	aZ = float64(-4715)
T:
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, aZ))
	if aC != 0 {
		goto U
	}
	a0 = float64(-13)
V:
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.I32_trunc_sat_f64_s(base.F64_add(aa, a0))
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_trunc_sat_f64_s(base.F64_sub(aY, base.F64_floor(base.F64_mul(aa, float64(30.6001)))))
	goto P
L:
	as = 6884476 - ar
	at = 146097
	au = base.I32_div_u_s(as, at)
	ax = au*at - as + 146096
	ay = au ^ -1
	goto M
N:
	aB = aA - 12
	goto O
Q:
	aU = L
	goto R
S:
	aZ = float64(-4716)
	goto T
U:
	a0 = float64(-1)
	goto V
C:
	z = 0
	bH = m.G1
	if bH == 2 {
		goto W
	}
	c = d
	aD = z
	aE = z
	ac = float64(0)
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	aF = z
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = aD
	aI = z
	g = aE
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	Y = B
ad:
	b2 = m.G1
	aR = 0
	if base.B2i32(b2 == aR)|base.B2i32(aF == aR) != 0 {
		goto ae
	}
	a1 = ac
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
e:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
f:
	ck = m.G1
	if ck == 1 {
		G = d
		H = V
		I = u
		J = l
		O = ab
		K = 2
		goto a
	}
	goto D
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = *(*float64)(unsafe.Add(a, uint32(A)+12))
	c = bM
	aD = bN
	aE = bO
	ac = cB
	goto X
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(C)+12)) = ac
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	goto f
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aF = bV
	goto Z
aa:
	bX = m.G0
	aG = bX - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aH
	aI = aH & 4
	g = aG
	goto ab
ac:
	if aI != 0 {
		goto e
	}
	if B&2 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B | 2
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = 63
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = W&aJ - aK + int32(uint32(W)>>12)&31*3600 + int32(uint32(W)>>6)&aJ*60
	aL = 86400
	if 86399 < uint32(v) {
		goto ak
	}
	aM = v
al:
	if v < 0 {
		goto am
	}
	X = aM
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	aN = X
	aO = aK
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = aN + aO
	if aP < 0 {
		goto ap
	}
	aQ = base.B2i32(86399 < uint32(aP))
aq:
	Y = b1 + aQ
	goto ad
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = b0
	aO = bZ
	goto ao
ak:
	aM = v - aL
	goto al
am:
	X = v + aL
	goto an
ap:
	aQ = -1
	goto aq
ae:
	m.StepsLeft = b - 1
	cC = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ai
	}
	a1 = cC
	goto af
ag:
	aS = 4
	m.StepsLeft = b - 1
	Fn361(m, Y, a1, g+12, g+8, g+aS)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 | aS
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7&131071 | b8<<22 | b9<<17
	goto e
ah:
	m.G0 = g + 16
	goto f
E:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.G0 = f + 16
	m.StepsLeft = b
	return int32(uint32(cm)>>21)&30 | 1
F:
	m.StepsLeft = b - 1
	Fn2372(m, w, 16855314)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		G = w
		H = D
		I = E
		J = F
		O = N
		K = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn256(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, e, ae, af, q int32
	var r, bd, be, bf, bg, bh, bi, bj, s, bk, bl, ag, k, f, bm, bn int32
	var ah, ai, P, x, l, bo, y, Q, R, bp, aj, bq, br, ak, bs, al int32
	var bt, S, am, d, t, u, bu, bv, i, bw, an, bx, by, ao, ap, aq int32
	var ar, T, as, at, au, av, aw, ax, ay, U, bz, bA, az, aA, aB, bB int32
	var aC, bC, bD, bE, bF, V, bG, z, bH, bI, bJ, bK, bL, A, bM, bN int32
	var bO, c, aD, aE, bP, bQ, bR, bS, bT, bU, bV, aF, bW, bX, aG, aH int32
	var B, aI, g, bY, bZ, b0, W, aJ, aK, v, aL, aM, X, aN, aO, b1 int32
	var aP, aQ, Y, b2, aR, b3, b4, aS, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, C, ch, ci, cj, ck, Z, cl, cm, w, D, E, F int32
	var cn, co, cp, G, H, I, J, K, cq, cr, cs, ct, cu, cv, n, cw int32
	var cx, cy int32
	var cz, h, cA, o, L, aT, aU, aV, aW, aX, aY, aa, aZ, a0, ab, cB float64
	var ac, cC, a1, ad, N, O float64
	var a2 int64
	p = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	e = l0
	ae = p
	af = p
	q = p
	r = p
	h = float64(0)
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = p
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	k = ae
	f = af
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	P = k
	x = q
	l = r
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	R = P
p:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(s == aj) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	ak = R
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	d = e
	t = ak
	u = x
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	i = t
x:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto y
	}
	o = h
z:
	by = m.G1
	if by == 0 {
		goto A
	}
	V = i
	ab = o
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	Z = V
	ad = ab
c:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	w = d
	D = Z
	E = u
	F = l
	N = ad
b:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(s == 3) != 0 {
		goto F
	}
G:
	cp = m.G1
	if cp == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cz = *(*float64)(unsafe.Add(a, uint32(j)+20))
	e = a8
	ae = a9
	af = ba
	q = bb
	r = bc
	h = cz
	goto h
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = K
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 28
	m.StepsLeft = b
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	ag = bl - 16
	m.G0 = ag
	k = base.B2i32(e == 0)
	f = ag
	goto l
m:
	if k != 0 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	if e&3 != 0 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn&31 != 12 {
		w = e
		D = k
		E = q
		F = r
		N = h
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = ah & -2
	P = ai
	x = ai
	l = ah
	goto n
o:
	y = P
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17163796 {
		ak = y
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if Q != 0 {
		y = Q
		goto I
	}
	R = Q
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, x, 17163796)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		G = e
		H = R
		I = x
		J = l
		O = h
		K = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = e + 20
	if l&1 == 0 {
		goto J
	}
	S = al
K:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	d = S
	t = am
	u = am & 128
	goto v
J:
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	S = bt
	goto K
w:
	if u != 0 {
		V = t
		ab = h
		goto B
	}
	if t&4 != 0 {
		Z = t
		ad = h
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bv
	goto x
y:
	m.StepsLeft = b - 1
	cA = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bx = m.G1
	if bx == an {
		G = d
		H = i
		I = u
		J = l
		O = h
		K = an
		goto a
	}
	o = cA
	goto z
A:
	ao = f + 12
	ap = f + 8
	aq = f + 4
	L = base.F64_convert_i32_s(i)
	if uint32(i-538000001) < 3392967295 {
		goto d
	}
	if base.B2i32(base.F64_le(o, L) == 0)&base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	ar = i << 2
	T = ar - 6884477
	if T < 0 {
		goto L
	}
	av = 146097
	aw = base.I32_div_u_s(T, av)
	ax = T - aw*av
	ay = aw
M:
	a2 = base.I64_extend_i32_u(ax|3) * 2939745
	U = base.I32_wrap_i64(a2)
	bz = base.B2i32(3598247879 < uint32(U))
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.I32_wrap_i64(int64(uint64(a2)>>32)) + ay*100 + bz
	bA = base.I32_div_u_s(U, int32(11758980))
	az = bA*2141 + 197913
	aA = int32(uint32(az) >> 16)
	if 3598247879 < uint32(U) {
		goto N
	}
	aB = aA
O:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aB
	bB = base.I32_div_u_s(az&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
P:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bD | 4
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE<<17 | bF<<22
	Z = i
	ad = o
	goto c
d:
	if base.F64_gt(o, L) != 0 {
		goto Q
	}
	aT = base.F64_floor(base.F64_div(base.F64_add(L, float64(-1.86721625e+06)), float64(36524.25)))
	aU = base.F64_sub(base.F64_add(aT, base.F64_convert_i32_s(i+1)), base.F64_floor(base.F64_mul(aT, float64(0.25))))
R:
	aV = base.F64_add(aU, float64(1524))
	aW = float64(365.25)
	aX = base.F64_floor(base.F64_div(base.F64_add(aV, float64(-122.1)), aW))
	aY = base.F64_sub(aV, base.F64_floor(base.F64_mul(aX, aW)))
	aa = base.F64_floor(base.F64_div(aY, float64(30.6001)))
	aC = base.F64_le(aa, float64(13))
	if aC != 0 {
		goto S
	}
	aZ = float64(-4715)
T:
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, aZ))
	if aC != 0 {
		goto U
	}
	a0 = float64(-13)
V:
	*(*int32)(unsafe.Add(a, uint32(ap))) = base.I32_trunc_sat_f64_s(base.F64_add(aa, a0))
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.I32_trunc_sat_f64_s(base.F64_sub(aY, base.F64_floor(base.F64_mul(aa, float64(30.6001)))))
	goto P
L:
	as = 6884476 - ar
	at = 146097
	au = base.I32_div_u_s(as, at)
	ax = au*at - as + 146096
	ay = au ^ -1
	goto M
N:
	aB = aA - 12
	goto O
Q:
	aU = L
	goto R
S:
	aZ = float64(-4716)
	goto T
U:
	a0 = float64(-1)
	goto V
C:
	z = 0
	bH = m.G1
	if bH == 2 {
		goto W
	}
	c = d
	aD = z
	aE = z
	ac = float64(0)
X:
	bP = m.G1
	if bP == 2 {
		goto Y
	}
	aF = z
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = aD
	aI = z
	g = aE
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	Y = B
ad:
	b2 = m.G1
	aR = 0
	if base.B2i32(b2 == aR)|base.B2i32(aF == aR) != 0 {
		goto ae
	}
	a1 = ac
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
e:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
f:
	ck = m.G1
	if ck == 1 {
		G = d
		H = V
		I = u
		J = l
		O = ab
		K = 2
		goto a
	}
	goto D
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = *(*float64)(unsafe.Add(a, uint32(A)+12))
	c = bM
	aD = bN
	aE = bO
	ac = cB
	goto X
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(C)+12)) = ac
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	goto f
Y:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aF = bV
	goto Z
aa:
	bX = m.G0
	aG = bX - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aH
	aI = aH & 4
	g = aG
	goto ab
ac:
	if aI != 0 {
		goto e
	}
	if B&2 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B | 2
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = 63
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = W&aJ - aK + int32(uint32(W)>>12)&31*3600 + int32(uint32(W)>>6)&aJ*60
	aL = 86400
	if 86399 < uint32(v) {
		goto ak
	}
	aM = v
al:
	if v < 0 {
		goto am
	}
	X = aM
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	aN = X
	aO = aK
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = aN + aO
	if aP < 0 {
		goto ap
	}
	aQ = base.B2i32(86399 < uint32(aP))
aq:
	Y = b1 + aQ
	goto ad
aj:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = b0
	aO = bZ
	goto ao
ak:
	aM = v - aL
	goto al
am:
	X = v + aL
	goto an
ap:
	aQ = -1
	goto aq
ae:
	m.StepsLeft = b - 1
	cC = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ai
	}
	a1 = cC
	goto af
ag:
	aS = 4
	m.StepsLeft = b - 1
	Fn361(m, Y, a1, g+12, g+8, g+aS)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 | aS
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7&131071 | b8<<22 | b9<<17
	goto e
ah:
	m.G0 = g + 16
	goto f
E:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	m.G0 = f + 16
	m.StepsLeft = b
	return cm&62 | 1
F:
	m.StepsLeft = b - 1
	Fn2372(m, w, 16855314)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		G = w
		H = D
		I = E
		J = F
		O = N
		K = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn349(m *base.Module, l0 int32, l1 float64) {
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
	bn = Fn360(m, b)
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
	Fn365(m, b)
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
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bf, c, ae, d, i, t, u, v, n, af, F, o, bg, g, bh, bi int32
	var bj, ag, ah, bk, p, ai, bl, bm, G, aj, ak, al, H, bn, am, bo int32
	var bp, bq, br, I, bs, bt, bu, bv, j, bw, an, ao, ap, aq, bx, by int32
	var J, ar, as, K, bz, bA, at, au, av, bB, e, L, w, bC, bD, x int32
	var bE, bF, N, aw, ax, ay, az, aA, O, bG, bH, aB, P, aC, aD, aE int32
	var Q, aF, aG, aH, aI, bI, bJ, R, k, y, z, A, q, aJ, S, r int32
	var bK, h, bL, bM, bN, aK, aL, bO, s, aM, bP, bQ, T, aN, aO, aP int32
	var U, bR, aQ, bS, bT, bU, bV, V, bW, bX, bY, bZ, l, b0, B, b1 int32
	var b2, W, aR, aS, aT, aU, X, aV, Y, b3, b4, aW, aX, aY, aZ, a0 int32
	var b5, f, Z, C, b6, b7, D, b8, b9, aa, a1, a2, a3, a4, a5, ab int32
	var ca, cb, a6, ac, a7, a8, a9, ad, ba, bb, bc, bd, be, cc, cd, ce int32
	var E int32
	bf = m.G0
	c = bf - 32
	m.G0 = c
	if l1 < 0 {
		goto d
	}
	R = l1
e:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	B = l0 - 1
	if B < 0 {
		goto g
	}
	b2 = base.I32_div_u_s(B, int32(100))
	W = b2
h:
	aR = B * 1461
	aS = 2
	if B < 0 {
		goto i
	}
	aT = int32(uint32(aR) >> (uint(aS) % 32))
j:
	aU = aT - W + W>>2 + 1721426
k:
	if l2 < 0 {
		goto l
	}
	X = l2
m:
	aV = aU + 6
	Y = aV - l3
	if Y <= -2 {
		goto n
	}
	b4 = base.I32_rem_u_s(Y+1, int32(7))
	aW = b4
o:
	aX = 7
	aY = X + R*aX + aV - aW - aX
	*(*int32)(unsafe.Add(b, uint32(l7))) = aY
	*(*int32)(unsafe.Add(b, uint32(l8))) = base.B2i32(base.F64_gt(l4, base.F64_convert_i32_s(aY)) == 0)
	aZ = *(*int32)(unsafe.Add(b, uint32(l7)))
	a0 = c + 12
	b5 = m.G0
	f = b5 - 32
	m.G0 = f
	m.StepsLeft = a - 1
	Fn361(m, aZ, l4, a0, f+20, f+16)
	b = m.M
	a = m.StepsLeft
	Z = *(*int32)(unsafe.Add(b, uint32(a0)))
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto p
	}
	D = Z - 1
	if D < 0 {
		goto q
	}
	b9 = base.I32_div_u_s(D, int32(100))
	aa = b9
r:
	a1 = D * 1461
	a2 = 2
	if D < 0 {
		goto s
	}
	a3 = int32(uint32(a1) >> (uint(a2) % 32))
t:
	a4 = a3 - aa + aa>>2 + 1721426
u:
	a5 = a4 + 6
	ab = a5 - l3
	if ab <= -2 {
		goto v
	}
	cb = base.I32_rem_u_s(ab+1, int32(7))
	a6 = cb
w:
	ac = aZ + (a6 - a5)
	if ac <= -8 {
		goto x
	}
	ad = 7
	ba = ac + ad
	bb = base.I32_div_u_s(ba, ad)
	bc = bb
	bd = ba - bb*ad
y:
	*(*int32)(unsafe.Add(b, uint32(l5))) = bc
	*(*int32)(unsafe.Add(b, uint32(l6))) = bd
	m.G0 = f + 32
	be = 0
	cc = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l0 != cc {
		E = be
		goto c
	}
	cd = *(*int32)(unsafe.Add(b, uint32(l5)))
	if R != cd {
		E = be
		goto c
	}
	ce = *(*int32)(unsafe.Add(b, uint32(l6)))
	E = base.B2i32(X == ce)
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return E
d:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto z
	}
	an = l0 * 1461
	ao = 2
	if l0 < 0 {
		goto A
	}
	ap = int32(uint32(an) >> (uint(ao) % 32))
B:
	if l0 < 0 {
		goto C
	}
	by = base.I32_div_u_s(l0, int32(100))
	J = by
D:
	ar = ap - J + J>>2 + 1721426
E:
	as = ar + 6
	K = as - l3
	if K <= -2 {
		goto F
	}
	bA = base.I32_rem_u_s(K+1, int32(7))
	at = bA
G:
	au = l3 + l1*7 + as - at
	av = c + 12
	bB = m.G0
	e = bB - 32
	m.G0 = e
	m.StepsLeft = a - 1
	Fn361(m, au, l4, av, e+20, e+16)
	b = m.M
	a = m.StepsLeft
	L = *(*int32)(unsafe.Add(b, uint32(av)))
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto H
	}
	x = L - 1
	if x < 0 {
		goto I
	}
	bF = base.I32_div_u_s(x, int32(100))
	N = bF
J:
	aw = x * 1461
	ax = 2
	if x < 0 {
		goto K
	}
	ay = int32(uint32(aw) >> (uint(ax) % 32))
L:
	az = ay - N + N>>2 + 1721426
M:
	aA = az + 6
	O = aA - l3
	if O <= -2 {
		goto N
	}
	bH = base.I32_rem_u_s(O+1, int32(7))
	aB = bH
O:
	P = au + (aB - aA)
	if P <= -8 {
		goto P
	}
	Q = 7
	aF = P + Q
	aG = base.I32_div_u_s(aF, Q)
	aH = aG
	aI = aF - aG*Q
Q:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = aH
	*(*int32)(unsafe.Add(b, uint32(c+4))) = aI
	m.G0 = e + 32
	bI = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bI != l0 {
		E = 0
		goto c
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = bJ
	goto e
z:
	ae = 1
	d = l0 + ae
	i = ae
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = c + 28
	v = c + 24
	n = c + 20
	af = 16
	F = c + af
	o = 0
	bg = m.G0
	g = bg - af
	m.G0 = g
	if i < 0 {
		goto S
	}
	I = i
T:
	m.StepsLeft = a - 1
	Fn367(m, d, t, I, l4, n, F)
	b = m.M
	a = m.StepsLeft
	bs = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn361(m, bs, l4, g+4, u, v)
	b = m.M
	a = m.StepsLeft
	bt = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bt != d {
		j = o
		goto a
	}
	bu = *(*int32)(unsafe.Add(b, uint32(u)))
	if bu != t {
		j = o
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(v)))
	j = base.B2i32(bv == I)
a:
	m.G0 = g + 16
	if j == 0 {
		goto U
	}
V:
	bw = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ar = bw
	goto E
W:
	j = o
	goto a
S:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto X
	}
	bh = base.I32_rem_s(d, int32(100))
	if d&3 == 0 {
		goto Y
	}
Z:
	if d < 0 {
		goto aa
	}
	bj = base.I32_rem_u_s(d, int32(400))
	ag = bj
ab:
	ah = base.B2i32(ag == 0)
ac:
	bk = *(*int32)(unsafe.Add(b, uint32(ah*52)+uint32(_consts[1])))
	p = d - 1
	if p < 0 {
		goto ad
	}
	bm = base.I32_div_u_s(p, int32(100))
	G = bm
ae:
	aj = p * 1461
	ak = 2
	if p < 0 {
		goto af
	}
	al = int32(uint32(aj) >> (uint(ak) % 32))
ag:
	*(*int32)(unsafe.Add(b, uint32(n))) = bk + (306 + al) - G + G>>2 + 1721119
	*(*int32)(unsafe.Add(b, uint32(F))) = 1
ah:
	bo = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn361(m, i+bo+1, l4, g+4, u, v)
	b = m.M
	a = m.StepsLeft
	bp = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bp != d {
		j = o
		goto a
	}
	bq = *(*int32)(unsafe.Add(b, uint32(u)))
	if bq != t {
		j = o
		goto a
	}
	br = *(*int32)(unsafe.Add(b, uint32(v)))
	I = br
	goto T
X:
	H = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bn = Fn382(m, d, t, H^31, l4, g+12, g+8, n, F)
	b = m.M
	a = m.StepsLeft
	if bn != 0 {
		goto ah
	}
	am = H + 1
	if am != 30 {
		H = am
		goto ai
	}
	goto W
Y:
	if bh != 0 {
		ah = 1
		goto ac
	}
	goto Z
aa:
	bi = base.I32_rem_u_s(d^-1, int32(400))
	ag = 399 - bi
	goto ab
ad:
	ai = -1
	bl = base.I32_div_u_s(p^ai, int32(100))
	G = bl ^ ai
	goto ae
af:
	al = aj >> (uint(ak) % 32)
	goto ag
U:
	if i != 30 {
		i = i + 1
		goto R
	}
	goto V
A:
	ap = an >> (uint(ao) % 32)
	goto B
C:
	aq = -1
	bx = base.I32_div_u_s(l0^aq, int32(100))
	J = bx ^ aq
	goto D
F:
	bz = base.I32_rem_u_s(-2-K, int32(7))
	at = 6 - bz
	goto G
H:
	w = 1
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bC = Fn382(m, L, 1, w, l4, e+28, e+24, e+12, e+8)
	b = m.M
	a = m.StepsLeft
	if bC == 0 {
		goto ak
	}
al:
	bD = *(*int32)(unsafe.Add(b, uint32(e)+12))
	az = bD
	goto M
ak:
	if w != 30 {
		w = w + 1
		goto aj
	}
	goto al
I:
	bE = base.I32_div_u_s(0-L, int32(100))
	N = bE ^ -1
	goto J
K:
	ay = aw >> (uint(ax) % 32)
	goto L
N:
	bG = base.I32_rem_u_s(-2-O, int32(7))
	aB = 6 - bG
	goto O
P:
	aC = -8 - P
	aD = 7
	aE = base.I32_div_u_s(aC, aD)
	aH = aE ^ -1
	aI = aE*aD - aC + 6
	goto Q
f:
	k = 1
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = c + 28
	A = c + 24
	q = c + 20
	aJ = 16
	S = c + aJ
	r = 0
	bK = m.G0
	h = bK - aJ
	m.G0 = h
	if k < 0 {
		goto an
	}
	V = k
ao:
	m.StepsLeft = a - 1
	Fn367(m, l0, y, V, l4, q, S)
	b = m.M
	a = m.StepsLeft
	bW = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	Fn361(m, bW, l4, h+4, z, A)
	b = m.M
	a = m.StepsLeft
	bX = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if bX != l0 {
		l = r
		goto b
	}
	bY = *(*int32)(unsafe.Add(b, uint32(z)))
	if bY != y {
		l = r
		goto b
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(A)))
	l = base.B2i32(bZ == V)
b:
	m.G0 = h + 16
	if l == 0 {
		goto ap
	}
aq:
	b0 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aU = b0
	goto k
ar:
	l = r
	goto b
an:
	if base.F64_ne(l4, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto as
	}
	bL = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto at
	}
au:
	if l0 < 0 {
		goto av
	}
	bN = base.I32_rem_u_s(l0, int32(400))
	aK = bN
aw:
	aL = base.B2i32(aK == 0)
ax:
	bO = *(*int32)(unsafe.Add(b, uint32(aL*52)+uint32(_consts[1])))
	s = l0 - 1
	if s < 0 {
		goto ay
	}
	bQ = base.I32_div_u_s(s, int32(100))
	T = bQ
az:
	aN = s * 1461
	aO = 2
	if s < 0 {
		goto aA
	}
	aP = int32(uint32(aN) >> (uint(aO) % 32))
aB:
	*(*int32)(unsafe.Add(b, uint32(q))) = bO + (306 + aP) - T + T>>2 + 1721119
	*(*int32)(unsafe.Add(b, uint32(S))) = 1
aC:
	bS = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	Fn361(m, k+bS+1, l4, h+4, z, A)
	b = m.M
	a = m.StepsLeft
	bT = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if bT != l0 {
		l = r
		goto b
	}
	bU = *(*int32)(unsafe.Add(b, uint32(z)))
	if bU != y {
		l = r
		goto b
	}
	bV = *(*int32)(unsafe.Add(b, uint32(A)))
	V = bV
	goto ao
as:
	U = 0
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bR = Fn382(m, l0, y, U^31, l4, h+12, h+8, q, S)
	b = m.M
	a = m.StepsLeft
	if bR != 0 {
		goto aC
	}
	aQ = U + 1
	if aQ != 30 {
		U = aQ
		goto aD
	}
	goto ar
at:
	if bL != 0 {
		aL = 1
		goto ax
	}
	goto au
av:
	bM = base.I32_rem_u_s(l0^-1, int32(400))
	aK = 399 - bM
	goto aw
ay:
	aM = -1
	bP = base.I32_div_u_s(s^aM, int32(100))
	T = bP ^ aM
	goto az
aA:
	aP = aN >> (uint(aO) % 32)
	goto aB
ap:
	if k != 30 {
		k = k + 1
		goto am
	}
	goto aq
g:
	b1 = base.I32_div_u_s(0-l0, int32(100))
	W = b1 ^ -1
	goto h
i:
	aT = aR >> (uint(aS) % 32)
	goto j
l:
	X = l2 + 7
	goto m
n:
	b3 = base.I32_rem_u_s(-2-Y, int32(7))
	aW = 6 - b3
	goto o
p:
	C = 1
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	b6 = Fn382(m, Z, 1, C, l4, f+28, f+24, f+12, f+8)
	b = m.M
	a = m.StepsLeft
	if b6 == 0 {
		goto aF
	}
aG:
	b7 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	a4 = b7
	goto u
aF:
	if C != 30 {
		C = C + 1
		goto aE
	}
	goto aG
q:
	b8 = base.I32_div_u_s(0-Z, int32(100))
	aa = b8 ^ -1
	goto r
s:
	a3 = a1 >> (uint(a2) % 32)
	goto t
v:
	ca = base.I32_rem_u_s(-2-ab, int32(7))
	a6 = 6 - ca
	goto w
x:
	a7 = -8 - ac
	a8 = 7
	a9 = base.I32_div_u_s(a7, a8)
	bc = a9 ^ -1
	bd = a9*a8 - a7 + 6
	goto y
}
func Fn479(m *base.Module, l0 int32, l1 int32) int32 {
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
	aN = Fn523(m, o, e, w, H, X)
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
	aS = Fn511(m, x)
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
	aV = Fn468(m, p)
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
	aZ = Fn511(m, c)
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
	bj = Fn1416(m, 2, B)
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
	by = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bB = Fn6292(m, 16872244, 6)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = K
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
	Fn4236(m, E, F)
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
	b3 = Fn6978(m, R, P, S, g)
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
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6954(m, e, F, G)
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
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	n = ay
	o = az
	goto q
r:
	H = 0
	m.StepsLeft = b - 1
	aB = Fn6978(m, f, o, H, H)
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
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	q = aE
	goto u
v:
	J = 1
	m.StepsLeft = b - 1
	aG = Fn6978(m, f, q, J, k)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	r = aJ
	goto y
z:
	L = 0
	m.StepsLeft = b - 1
	aL = Fn6978(m, f, r, L, L)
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
	aO = *(*int32)(unsafe.Add(a, _consts[3]))
	t = aO
	goto C
D:
	N = 0
	m.StepsLeft = b - 1
	aQ = Fn6978(m, f, t, N, N)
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
	bc = Fn4417(m, c, 2)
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
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	A = br
	goto K
L:
	Y = 0
	m.StepsLeft = b - 1
	bt = Fn6978(m, v, A, Y, Y)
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
func Fn575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, au, av, aw, ax, ay, g, az, aA, aB, aC, aD, aE, c, J, U int32
	var V, h, K, aF, aG, aH, aI, aJ, aK, aL, i, aM, W, L, X, o int32
	var w, aN, Y, N, aO, Z, aa, x, j, e, aP, ab, aQ, aR, d, aS int32
	var k, aT, aU, ac, ad, O, y, p, aV, z, P, Q, aW, ae, aX, aY int32
	var af, aZ, ag, a0, ah, q, A, a1, R, a2, a3, a4, a5, a6, ai, a7 int32
	var a8, B, aj, a9, ba, bb, bc, bd, be, bf, ak, bg, al, f, am, bh int32
	var bi, bj, an, bk, bl, S, bm, ao, bn, bo, bp, bq, br, bs, bt, ap int32
	var bu, bv, bw, aq, bx, ar, by, T, as, bz, bA, bB, at, bC, C, D int32
	var E, bD, bE, bF, F, G, H, I, bG, bH, bI, r, s, t, u, v int32
	var bJ, bK, bL, bM, bN, bO, l, bP, bQ, bR int32
	n = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	c = l0
	J = l1
	U = n
	V = n
	h = n
	K = n
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	i = n
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	x = J
	j = U
	e = V
l:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(i == ab) != 0 {
		goto m
	}
	d = K
n:
	aS = m.G1
	if aS != 0 {
		goto o
	}
	k = base.B2i32(c == 0)
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	O = k
	y = j
	p = h
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	Q = O
t:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	af = Q
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	q = af
	A = y
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	ar = A
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	C = ar
	D = p
	E = d
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	F = q
	G = C
	H = D
	I = E
c:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bI = m.G1
	if bI == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = az
	J = aE
	U = aA
	V = aB
	h = aC
	K = aD
	goto h
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = v
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 24
	m.StepsLeft = b
	return 0
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	i = aL
	goto j
k:
	W = m.G0
	L = W - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	o = c + 4
b:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto K
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aN&8220 != 0 {
		goto L
	}
	Z = w
M:
	aa = Z
N:
	x = aa
	j = W
	e = L
	goto l
d:
	switch c {
	case 0:
		o = 18652948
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
	X = 18654428
R:
	o = X
	goto b
P:
	o = 18652944
	goto b
O:
	o = 18652940
	goto b
Q:
	X = 18652876
	goto R
K:
	aa = 0
	goto N
L:
	Y = w
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aO&8220 != 0 {
		Y = N
		goto S
	}
	Z = N
	goto M
m:
	m.StepsLeft = b - 1
	aQ = Fn580(m, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		r = x
		s = j
		t = h
		u = K
		v = 0
		goto a
	}
	d = aQ
	goto n
o:
	k = x
	goto p
q:
	if k != 0 {
		F = k
		G = j
		H = h
		I = d
		goto c
	}
	if c&3 != 0 {
		F = k
		G = j
		H = h
		I = d
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		F = k
		G = j
		H = h
		I = d
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	O = ad
	y = ad
	p = ac
	goto r
s:
	z = O
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17176000 {
		af = z
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if P != 0 {
		z = P
		goto T
	}
	Q = P
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, y, 17176000)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aX = m.G1
	if aX == ae {
		r = Q
		s = y
		t = p
		u = d
		v = ae
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ag = c + 20
	if p&1 != 0 {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a0
V:
	q = ah
	A = e + 12
	goto z
U:
	ah = ag
	goto V
A:
	R = 0
	a2 = m.G1
	if a2 == 2 {
		goto W
	}
	B = A
	aj = R
X:
	a9 = m.G1
	if a9 == 2 {
		goto Y
	}
	ak = R
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	f = aj
	am = R
ab:
	bh = m.G1
	if bh == 0 {
		goto ac
	}
ad:
	bj = m.G1
	an = 0
	if base.B2i32(bj == an)|base.B2i32(ak == an) != 0 {
		goto ae
	}
	S = f
af:
	bm = m.G1
	if bm == 0 {
		goto ag
	}
ah:
	ao = S
ai:
	bn = m.G1
	if bn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = m.G1
	if bx == 1 {
		r = q
		s = A
		t = p
		u = d
		v = 2
		goto a
	}
	ar = aq
	goto B
W:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = a7
	aj = a8
	goto X
ak:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	aq = 0
	goto e
Y:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ak = bf
	goto Z
aa:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	f = al
	am = base.B2i32(al == 0)
	goto ab
ac:
	if am != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi&31 == 5 {
		ao = f
		goto ai
	}
f:
	goto ad
ae:
	m.StepsLeft = b - 1
	bk = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto ak
	}
	S = bk
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	goto ah
aj:
	aq = ao
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = T + 16
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if bA&32 != 0 {
		goto al
	}
	at = as
am:
	bC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	C = at
	D = bC
	E = bz
	goto D
al:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bB
	goto am
E:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, q, C, D)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		r = q
		s = C
		t = D
		u = E
		v = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return c
H:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16785781)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		r = F
		s = G
		t = H
		u = I
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn694(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aO = Fn8174(m, e, aa, d, n)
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
	aT = Fn5919(m, x, y, d)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	O = a0
	goto J
K:
	m.StepsLeft = c - 1
	Fn2345(m, O, 16819389, 0)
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
func Fn985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, R, S, T, U, V, W, X, Y, r, u, h, v, Z, w, aa int32
	var x, i, y, c, z, j, A, k, B, d, C, ab, ac, ad, at, ae int32
	var af, ag, ah, s, D, g, E, l, F, ai, G, H, I, e, J, n int32
	var K, f, L, o, N, aj, O, ak, p, t, al, au, av, am, P, Q int32
	var an, ao, aw, ap, aq, ar, as int32
	q = l0 + 40
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = T
	v = 0
	w = R
	x = V
	y = W
	z = S
	A = U
	B = X
	C = Y
	r = u
	h = v
	Z = w
	aa = x
	i = y
	c = z
	j = A
	k = B
	d = C
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l1+h)))
		ac = 16711935
		ad = base.I32_rotr(ab&ac, int32(8)) | base.I32_rotr(ab, int32(24))&ac
		*(*int32)(unsafe.Add(a, uint32(l0+h+40))) = ad
		at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
		ae = at + (aa + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7))) + (j ^ (j^r)&c) + ad)
		af = ae + (base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (d&(k^i) ^ i&k))
		ag = Z + ae
		ah = h + 4
		if ah != 64 {
			u = c
			v = ah
			w = i
			x = j
			y = k
			z = ag
			A = r
			B = d
			C = af
			r = u
			h = v
			Z = w
			aa = x
			i = y
			c = z
			j = A
			k = B
			d = C
			continue
		}
		break
		break
	}
	D = c
	E = 30
	F = d
	G = j
	I = 17275952
	J = ag
	K = r
	L = af
	N = k
	O = i
	s = D
	g = E
	l = F
	ai = G
	H = I
	e = J
	n = K
	f = L
	o = N
	aj = O
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ak = 14
		p = 15
		t = 2
		al = q + (g-ak)&p<<(uint(t)%32)
		au = *(*int32)(unsafe.Add(a, uint32(al)))
		av = *(*int32)(unsafe.Add(a, uint32(q+(g-5)&p<<(uint(t)%32))))
		am = 13
		P = *(*int32)(unsafe.Add(a, uint32(q+(g-am)&p<<(uint(t)%32))))
		Q = *(*int32)(unsafe.Add(a, uint32(q+g&p<<(uint(t)%32))))
		an = 10
		ao = au + (av + (base.I32_rotl(P, int32(25)) ^ base.I32_rotl(P, ak) ^ int32(uint32(P)>>3)) + (base.I32_rotl(Q, p) ^ base.I32_rotl(Q, am) ^ int32(uint32(Q)>>(uint(an)%32))))
		*(*int32)(unsafe.Add(a, uint32(al))) = ao
		aw = *(*int32)(unsafe.Add(a, uint32(H)))
		ap = aw + (ai + (base.I32_rotl(e, int32(26)) ^ base.I32_rotl(e, int32(21)) ^ base.I32_rotl(e, int32(7))) + (n ^ (n^s)&e)) + ao
		aq = base.I32_rotl(f, int32(30)) ^ base.I32_rotl(f, int32(19)) ^ base.I32_rotl(f, an) + (f&(l^o) ^ l&o) + ap
		ar = ap + aj
		as = g + 1
		if as != 78 {
			D = e
			E = as
			F = f
			G = n
			I = H + 4
			J = ar
			K = s
			L = aq
			N = l
			O = o
			s = D
			g = E
			l = F
			ai = G
			H = I
			e = J
			n = K
			f = L
			o = N
			aj = O
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n + V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s + U
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + T
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar + S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + X
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + Y
	m.StepsLeft = b
	return
}
func Fn1088(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = 17280060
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
	Fn2371(m, B, j)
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
	Fn2372(m, e, R)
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
	bM = Fn4254(m, d)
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
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	G = ca
	H = aD ^ v - aD
	goto ax
ay:
	W = 1
	m.StepsLeft = b - 1
	cc = Fn1604(m, G, W, W)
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
	Fn2345(m, I, 16794769, 0)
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
	cx = *(*int32)(unsafe.Add(a, _consts[9]))
	J = cx
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16865301, 0)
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
	cC = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = cC
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16865301, 0)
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
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if B == 17887224 {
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
	Fn2371(m, A, 17887224)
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
	aH = Fn1236(m, n, C)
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
	Fn6954(m, o, 0, ab)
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
	Fn2372(m, c, 16834528)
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
	Fn1343(m, P, Q)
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
func Fn1324(m *base.Module, l0 int32) int32 {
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
	if A == 17887312 {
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
	Fn2371(m, j, 17887312)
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
	Fn1371(m, d, 2)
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
	be = *(*int32)(unsafe.Add(a, _consts[10]))
	U = be
	goto aa
ab:
	m.StepsLeft = b - 1
	bg = Fn5911(m, U, F)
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
	Fn2372(m, g, 16861593)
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
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	V = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16798448, 0)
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
func Fn1367(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1397(m, f)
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
	et = *(*int32)(unsafe.Add(a, uint32((es^ac)&255<<2)+uint32(_consts[12])))
	aE = et ^ int32(uint32(ac)>>8)
	if s == 1 {
		t = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ci = 2
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<(uint(ci)%32))+uint32(_consts[12])))
	aF = ev ^ int32(uint32(aE)>>8)
	if s == ci {
		t = aF
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ex = *(*int32)(unsafe.Add(a, uint32((ew^aF)&255<<2)+uint32(_consts[12])))
	aG = ex ^ int32(uint32(aF)>>8)
	if s == 3 {
		t = aG
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	ez = *(*int32)(unsafe.Add(a, uint32((ey^aG)&255<<2)+uint32(_consts[12])))
	aH = ez ^ int32(uint32(aG)>>8)
	if s == 4 {
		t = aH
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	eB = *(*int32)(unsafe.Add(a, uint32((eA^aH)&255<<2)+uint32(_consts[12])))
	aI = eB ^ int32(uint32(aH)>>8)
	if s == 5 {
		t = aI
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	eD = *(*int32)(unsafe.Add(a, uint32((eC^aI)&255<<2)+uint32(_consts[12])))
	aJ = eD ^ int32(uint32(aI)>>8)
	if s == 6 {
		t = aJ
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	eF = *(*int32)(unsafe.Add(a, uint32((eE^aJ)&255<<2)+uint32(_consts[12])))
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
	dh = *(*int32)(unsafe.Add(a, uint32((dg^V)&255<<2)+uint32(_consts[12])))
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
	dj = *(*int32)(unsafe.Add(a, uint32((di^av)&255<<(uint(aw)%32))+uint32(_consts[12])))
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
	dl = *(*int32)(unsafe.Add(a, uint32((dk^ax)&255<<2)+uint32(_consts[12])))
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
	dn = *(*int32)(unsafe.Add(a, uint32((dm^ay)&255<<2)+uint32(_consts[12])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(E)%32))&h)+uint32(_consts[13])))
	F = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(F)%32))&h)+uint32(_consts[14])))
	G = 6
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(G)%32))&h)+uint32(_consts[15])))
	H = 255
	I = 2
	ds = *(*int32)(unsafe.Add(a, uint32(W&H<<(uint(I)%32))+uint32(_consts[16])))
	bB = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+16)))
	X = dt ^ bz
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dx = *(*int32)(unsafe.Add(a, uint32(X&H<<(uint(I)%32))+uint32(_consts[16])))
	bC = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Y = dy ^ by
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dC = *(*int32)(unsafe.Add(a, uint32(Y&H<<(uint(I)%32))+uint32(_consts[16])))
	bD = dz ^ (dA ^ (dB ^ dC))
	dD = *(*int32)(unsafe.Add(a, uint32(v+8)))
	Z = dD ^ bw
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dH = *(*int32)(unsafe.Add(a, uint32(Z&H<<(uint(I)%32))+uint32(_consts[16])))
	bE = dE ^ (dF ^ (dG ^ dH))
	dI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aa = dI ^ bx
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&h)+uint32(_consts[13])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&h)+uint32(_consts[14])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(G)%32))&h)+uint32(_consts[15])))
	dM = *(*int32)(unsafe.Add(a, uint32(aa&H<<(uint(I)%32))+uint32(_consts[16])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(bN&d<<(uint(e)%32))+uint32(_consts[12])))
	bO = int32(uint32(bN)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bO&d<<(uint(e)%32))+uint32(_consts[12])))
	bP = int32(uint32(bO)>>(uint(c)%32)) ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(bP&d<<(uint(e)%32))+uint32(_consts[12])))
	bQ = int32(uint32(bP)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bQ&d<<(uint(e)%32))+uint32(_consts[12])))
	bR = dQ ^ (dV ^ bK) ^ int32(uint32(bQ)>>(uint(c)%32))
	dW = *(*int32)(unsafe.Add(a, uint32(bR&d<<(uint(e)%32))+uint32(_consts[12])))
	bS = int32(uint32(bR)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS&d<<(uint(e)%32))+uint32(_consts[12])))
	bT = int32(uint32(bS)>>(uint(c)%32)) ^ dX
	dY = *(*int32)(unsafe.Add(a, uint32(bT&d<<(uint(e)%32))+uint32(_consts[12])))
	bU = int32(uint32(bT)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bU&d<<(uint(e)%32))+uint32(_consts[12])))
	bV = dP ^ (dZ ^ bJ) ^ int32(uint32(bU)>>(uint(c)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(bV&d<<(uint(e)%32))+uint32(_consts[12])))
	bW = int32(uint32(bV)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bW&d<<(uint(e)%32))+uint32(_consts[12])))
	bX = int32(uint32(bW)>>(uint(c)%32)) ^ d1
	d2 = *(*int32)(unsafe.Add(a, uint32(bX&d<<(uint(e)%32))+uint32(_consts[12])))
	bY = int32(uint32(bX)>>(uint(c)%32)) ^ d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bY&d<<(uint(e)%32))+uint32(_consts[12])))
	bZ = dO ^ (d3 ^ bL) ^ int32(uint32(bY)>>(uint(c)%32))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ&d<<(uint(e)%32))+uint32(_consts[12])))
	b0 = int32(uint32(bZ)>>(uint(c)%32)) ^ d4
	d5 = *(*int32)(unsafe.Add(a, uint32(b0&d<<(uint(e)%32))+uint32(_consts[12])))
	b1 = int32(uint32(b0)>>(uint(c)%32)) ^ d5
	d6 = *(*int32)(unsafe.Add(a, uint32(b1&d<<(uint(e)%32))+uint32(_consts[12])))
	b2 = int32(uint32(b1)>>(uint(c)%32)) ^ d6
	d7 = *(*int32)(unsafe.Add(a, uint32(b2&d<<(uint(e)%32))+uint32(_consts[12])))
	b3 = dN ^ (d7 ^ bM) ^ int32(uint32(b2)>>(uint(c)%32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b3&d<<(uint(e)%32))+uint32(_consts[12])))
	b4 = int32(uint32(b3)>>(uint(c)%32)) ^ d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b4&d<<(uint(e)%32))+uint32(_consts[12])))
	b5 = int32(uint32(b4)>>(uint(c)%32)) ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(b5&d<<(uint(e)%32))+uint32(_consts[12])))
	b6 = int32(uint32(b5)>>(uint(c)%32)) ^ ea
	eb = *(*int32)(unsafe.Add(a, uint32(b6&d<<(uint(e)%32))+uint32(_consts[12])))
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
	ed = *(*int32)(unsafe.Add(a, uint32((ec^aC)&q<<(uint(p)%32))+uint32(_consts[12])))
	n = 8
	b8 = ed ^ int32(uint32(aC)>>(uint(n)%32))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^b8)&q<<(uint(p)%32))+uint32(_consts[12])))
	b9 = int32(uint32(b8)>>(uint(n)%32)) ^ ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l+p))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^b9)&q<<(uint(p)%32))+uint32(_consts[12])))
	ca = int32(uint32(b9)>>(uint(n)%32)) ^ eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ca)&q<<(uint(p)%32))+uint32(_consts[12])))
	cb = int32(uint32(ca)>>(uint(n)%32)) ^ ej
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	el = *(*int32)(unsafe.Add(a, uint32((ek^cb)&q<<(uint(p)%32))+uint32(_consts[12])))
	cc = int32(uint32(cb)>>(uint(n)%32)) ^ el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	en = *(*int32)(unsafe.Add(a, uint32((em^cc)&q<<(uint(p)%32))+uint32(_consts[12])))
	cd = int32(uint32(cc)>>(uint(n)%32)) ^ en
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^cd)&q<<(uint(p)%32))+uint32(_consts[12])))
	ce = int32(uint32(cd)>>(uint(n)%32)) ^ ep
	cf = 7
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l+cf))))
	er = *(*int32)(unsafe.Add(a, uint32((eq^ce)&q<<(uint(p)%32))+uint32(_consts[12])))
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
	cm = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cm
	eH = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	m.StepsLeft = b - 1
	eI = Fn6941(m, eH)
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
	aO = 906
	aP = i
	aQ = 907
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
	cq = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cq
	aT = cq
	aU = aS
	goto am
an:
	m.StepsLeft = b - 1
	e6 = Fn2501(m, aT, aO, aP, aQ, aR)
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
	fG = Fn1346(m, j)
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
	fK = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = fK
	aj = fJ
	goto aC
aD:
	a4 = 1
	m.StepsLeft = b - 1
	fM = Fn6978(m, aj, ai, a4, K)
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
	fQ = *(*int32)(unsafe.Add(a, _consts[19]))
	fR = *(*int32)(unsafe.Add(a, uint32(j)+80))
	ak = fR
	al = fQ
	goto aG
aH:
	m.StepsLeft = b - 1
	fT = Fn7087(m, ak, al)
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
	fW = *(*int32)(unsafe.Add(a, _consts[19]))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+80))
	a6 = fX
	a7 = fW
	goto aK
aL:
	cC = 0
	m.StepsLeft = b - 1
	fZ = Fn6978(m, a6, a7, cC, cC)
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
	ge = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = ge
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, ar, 16798448, 0)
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
	Fn2365(m, 16883477, N)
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
	gF = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	bd = gF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn2494(m, bd, L)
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
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bo, bp, bq, br, bs, g, bt, bu, bv, bw, bx, by, u, d, h int32
	var ap, aq, ar, bz, bA, bB, bC, bD, bE, bF, v, bG, bH, as, at, bI int32
	var au, z, c, A, av, bJ, bK, aw, ax, ay, i, j, bL, B, bM, az int32
	var bN, aA, C, bO, bP, bQ, bR, bS, k, bT, bU, bV, bW, bX, bY, l int32
	var D, E, aB, aC, aD, bZ, b0, b1, b2, b3, b4, b5, aa, b6, b7, F int32
	var aE, aF, b8, b9, ca, G, w, ab, cb, aG, aH, cc, cd, e, ce, cf int32
	var aI, n, ac, H, ad, cg, aJ, aK, aL, aM, ch, aN, aO, aP, aQ, aR int32
	var ci, aS, cj, ck, aT, aU, aV, aW, aX, cl, cm, cn, co, cp, cq, o int32
	var cr, cs, ct, aY, cu, ae, cv, I, cw, aZ, x, cx, af, cy, cz, cA int32
	var cB, cC, p, cD, cE, cF, cG, cH, cI, ag, J, K, L, a0, a1, cJ int32
	var cK, cL, cM, cN, cO, cP, ah, cQ, cR, ai, a2, cS, cT, cU, N, O int32
	var aj, cV, a3, a4, cW, cX, f, cY, cZ, a5, P, Q, ak, c0, a6, a7 int32
	var a8, c1, a9, ba, bb, bc, c2, bd, c3, c4, be, bf, bg, bh, c5, c6 int32
	var c7, c8, c9, da, q, db, dc, dd, bi, bj, de, r, df, bk, bl, R int32
	var S, dg, dh, di, al, dj, am, an, ao, T, bm, dk, dl, dm, bn, y int32
	var dn, U, V, W, X, Y, Z, do, dp, dq, dr, ds, dt, s, du, dv int32
	var dw int32
	t = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	u = l0
	d = l1
	h = l2
	ap = t
	aq = t
	ar = t
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	v = t
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	z = ap
	c = aq
	A = ar
	av = t
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	i = h
	j = z
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	B = u
r:
	bM = m.G1
	if B != 0 {
		goto s
	}
	az = 1
t:
	if az != 0 {
		goto u
	}
	I = j
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	x = B
x:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
	r = I
z:
	df = m.G1
	if df == 0 {
		goto A
	}
	R = d
	S = i
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(v == 2) != 0 {
		goto C
	}
	al = c
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	am = x
	an = R
	ao = S
	T = r
	bm = al
F:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(v == 3) != 0 {
		goto G
	}
	bn = T
H:
	y = bn
a:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	by = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = bt
	d = by
	h = bu
	ap = bv
	aq = bw
	ar = bx
	goto j
b:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = Z
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = A
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 24
	m.StepsLeft = b
	return 0
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	v = bF
	goto l
m:
	bH = m.G0
	as = bH - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if at&8192 != 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u+12)))
	au = bI
K:
	z = 2
	c = au
	A = as
	av = base.B2i32(d|h < 0)
	goto n
J:
	au = int32(uint32(at)>>15) & 127
	goto K
o:
	if av != 0 {
		y = z
		goto a
	}
	if c < d {
		y = z
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = c - d
	if c < d+h {
		goto L
	}
	ax = h
M:
	if c < h {
		goto N
	}
	ay = ax
O:
	i = ay
	j = bK
	goto p
L:
	ax = aw
	goto M
N:
	ay = aw
	goto O
q:
	if i != 0 {
		am = u
		an = d
		ao = i
		T = j
		bm = c
		goto F
	}
	B = 0
	goto r
s:
	az = bM
	goto t
u:
	bN = m.G1
	aA = 0
	if base.B2i32(bN == aA)|base.B2i32(v == aA) != 0 {
		goto P
	}
	ae = j
Q:
	cv = m.G1
	if cv == 0 {
		y = ae
		goto a
	}
	I = ae
	goto v
P:
	C = 0
	bO = m.G1
	if bO == 2 {
		goto R
	}
	l = j
	D = 8199
	E = 24
	aB = C
	aC = C
	aD = C
S:
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	aa = C
U:
	b6 = m.G1
	if b6 == 0 {
		goto V
	}
	G = aB
	w = aC
	ab = aD
W:
	cb = m.G1
	aG = 0
	if base.B2i32(cb == aG)|base.B2i32(aa == aG) != 0 {
		goto X
	}
	e = E
Y:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto Z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if e&3 != 0 {
		ac = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		ac = n
		goto c
	}
	if n&127002 == 53274 {
		ac = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	aK = n
	aL = aI
	aM = w
aa:
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aN = aK
	aO = aL
	aP = aM
	aQ = base.B2i32(ch&64 == 0)
ab:
	if aQ != 0 {
		goto ac
	}
	aR = 1
ad:
	if aR != 0 {
		goto ae
	}
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = m.G1
	if cu == 1 {
		U = B
		V = d
		W = i
		X = j
		Y = c
		Z = 0
		goto b
	}
	ae = aY
	goto Q
R:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bT
	D = bY
	E = bU
	aB = bV
	aC = bW
	aD = bX
	goto S
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	aY = 0
	goto e
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aa = b5
	goto U
V:
	b7 = m.G0
	F = b7 - 16
	m.G0 = F
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aE
	aF = 12
	b8 = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+aF)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+328)))
	G = F
	w = ca
	ab = F + aF
	goto W
X:
	aH = 1
	m.StepsLeft = b - 1
	cc = Fn2812(m, w, l, D, aH, E, ab)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aH {
		aT = l
		aU = D
		aV = E
		aW = w
		aX = 0
		goto f
	}
	e = cc
	goto Y
Z:
	aN = l
	aO = D
	aP = w
	aQ = l
	goto ab
c:
	H = int32(uint32(aI-12) >> 2)
	ad = 127
	cg = base.B2i32(uint32(H) < uint32(ad))
	if uint32(H) < uint32(ad) {
		goto ah
	}
	aJ = ad
ai:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aJ<<19 | 1610612736
	aK = ac
	aL = H
	aM = cg
	goto aa
ah:
	aJ = H
	goto ai
ac:
	aR = ce
	goto ad
ae:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(aa == 1) != 0 {
		goto aj
	}
ak:
	goto af
aj:
	m.StepsLeft = b - 1
	Fn2813(m, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cj = m.G1
	if cj == aS {
		aT = aN
		aU = aO
		aV = e
		aW = aP
		aX = aS
		goto f
	}
	goto ak
ag:
	m.G0 = G + 16
	aY = e
	goto e
w:
	aZ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aZ
	x = aZ
	goto x
y:
	af = 0
	cy = m.G1
	if cy == 2 {
		goto al
	}
	ag = x
	J = I
	K = 7
	L = 24
	a0 = af
	a1 = af
am:
	cJ = m.G1
	if cJ == 2 {
		goto an
	}
	ah = af
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	N = ag
	O = a0
	aj = a1
aq:
	cV = m.G1
	a3 = 0
	if base.B2i32(cV == a3)|base.B2i32(ah == a3) != 0 {
		goto ar
	}
	f = N
as:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto at
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f&3 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&31 != 26 {
		goto d
	}
	if P&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P & -131078
	a7 = P
	a8 = a5
au:
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	a9 = a7
	ba = a8
	bb = base.B2i32(c1&64 == 0)
av:
	if bb != 0 {
		goto aw
	}
	bc = 1
ax:
	if bc != 0 {
		goto ay
	}
az:
	c4 = m.G1
	if c4 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = 1
	de = m.G1
	if de == bj {
		U = x
		V = d
		W = i
		X = I
		Y = c
		Z = bj
		goto b
	}
	r = bi
	goto z
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = cD
	J = cI
	K = cE
	L = cF
	a0 = cG
	a1 = cH
	goto am
h:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = bh
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(q))) = be
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aj
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	bi = 0
	goto g
an:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	ah = cP
	goto ao
ap:
	cR = m.G0
	ai = cR - 16
	m.G0 = ai
	a2 = 12
	cS = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+a2)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+328)))
	N = cU
	O = ai
	aj = ai + a2
	goto aq
ar:
	a4 = 1
	m.StepsLeft = b - 1
	cW = Fn2812(m, N, J, K, a4, L, aj)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a4 {
		be = N
		bf = K
		bg = L
		bh = 0
		goto h
	}
	f = cW
	goto as
at:
	a9 = K
	ba = L
	bb = J
	goto av
d:
	Q = int32(uint32(a5-12) >> 2)
	ak = 127
	c0 = base.B2i32(uint32(Q) < uint32(ak))
	if uint32(Q) < uint32(ak) {
		goto aB
	}
	a6 = ak
aC:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a6<<19 | 1610612736
	a7 = c0
	a8 = Q
	goto au
aB:
	a6 = Q
	goto aC
aw:
	bc = cY
	goto ax
ay:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ah == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn2813(m, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c3 = m.G1
	if c3 == bd {
		be = f
		bf = a9
		bg = ba
		bh = bd
		goto h
	}
	goto aE
aA:
	m.G0 = O + 16
	bi = f
	goto g
A:
	bk = r + 20
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = r + 12
	*(*int64)(unsafe.Add(a, uint32(bl))) = 0
	R = bk
	S = bl
	goto B
C:
	m.StepsLeft = b - 1
	dh = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		U = x
		V = R
		W = S
		X = r
		Y = c
		Z = 2
		goto b
	}
	al = dh
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = al
	y = r
	goto a
G:
	m.StepsLeft = b - 1
	dl = Fn1440(m, am, T, an, ao)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		U = am
		V = an
		W = ao
		X = T
		Y = bm
		Z = 3
		goto b
	}
	bn = dl
	goto H
I:
	m.G0 = A + 16
	m.StepsLeft = b
	return y
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, j, z, A, c, d, B, C, D, E, F int32
	var G, H, k, I, J, l, K, n, L, N, o, e, O, p, P, Q int32
	var q, f, h, r, s, R, g, S, T, U, V, W, X, t, Y, Z int32
	var aa int32
	i = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	k = i
e:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto f
	}
	l = base.B2i32(d&1 == 0)
g:
	if I|l != 0 {
		goto h
	}
	e = d >> 1
i:
	O = m.G1
	if O == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = z
	d = A
	goto c
k:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
	m.StepsLeft = b
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto e
f:
	l = i
	goto g
h:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto l
	}
	o = d
m:
	e = o
	goto i
l:
	m.StepsLeft = b - 1
	L = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto k
	}
	o = L
	goto m
j:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&8192 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	q = P
	f = Q
o:
	h = 2
	if f == 0 {
		g = h
		goto a
	}
	if e < 0 {
		goto p
	}
	if f <= e {
		g = h
		goto a
	}
	s = e
q:
	R = *(*int32)(unsafe.Add(a, uint32(q+s<<2)))
	g = R
a:
	m.StepsLeft = b
	return g
n:
	q = c + 12
	f = int32(uint32(p)>>15) & 127
	goto o
p:
	r = f + e
	if 0 <= r {
		s = r
		goto q
	}
	g = h
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = 16780924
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
	bo = Fn7115(m, s, u, H, H)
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
	bt = Fn6300(m, u)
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
	bs = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[22])))
	I = p
	J = bs
	goto h
W:
	m.StepsLeft = b - 1
	Fn2392(m, s, E, K, c)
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
	bO = Fn1474(m, w, y)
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
func Fn1525(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, c, I int32
	var J, X, o, K, p, aJ, aK, aL, aM, aN, aO, aP, l, aQ, aR, Y int32
	var L, Z, aS, aT, q, aU, aV, N, aa, aW, ab, aX, aY, r, ac, ad int32
	var ae, aZ, af, ag, s, O, a0, ah, t, a1, a2, a3, a4, a5, h, a6 int32
	var a7, a8, a9, ba, bb, u, P, Q, R, S, ai, bc, bd, be, bf, bg int32
	var bh, bi, aj, bj, bk, T, bl, ak, bm, bn, al, bo, bp, bq, br, bs int32
	var bt, bu, i, bv, bw, bx, am, by, U, bz, an, ao, V, bA, ap, bB int32
	var aq, bC, v, w, j, W, bD, bE, ar, bF, f, bG, as, x, k, at int32
	var n, bH, au, bI, bJ, av, bK, y, bL, bM, bN, z, bO, bP, bQ, aw int32
	var bR, A, bS, B, C, D, E, F, G, H, bT, bU, bV, bW, bX, bY int32
	var g, bZ, b0, b1 int32
	d = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	c = l0
	I = d
	J = d
	X = d
	o = d
	K = d
	p = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	l = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	q = X
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	s = I
	O = q
k:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(l == ah) != 0 {
		goto l
	}
	U = o
m:
	bz = m.G1
	if bz == 0 {
		A = U
		goto b
	}
	an = s
	ao = O
	V = U
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	v = an
	w = J
	j = ao
	W = K
p:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	f = V
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	as = v
	x = p
t:
	k = as
	at = w
	n = W
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = m.G1
	if bH == 0 {
		goto v
	}
	y = at
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	z = y
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
	aw = z
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	A = f
b:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aC
	I = aD
	J = aI
	X = aE
	o = aF
	K = aG
	p = aH
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = H
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 28
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto g
h:
	aR = m.G0
	Y = 16
	L = aR - Y
	m.G0 = L
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = Z
	aS = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	m.StepsLeft = b - 1
	aT = Fn6941(m, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Y
	q = base.B2i32(aT != 0)
	goto i
j:
	if q != 0 {
		an = I
		ao = q
		V = o
		goto n
	}
	aV = m.G0
	N = aV - 16
	m.G0 = N
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aa
	aW = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	ab = Fn6958(m, aW)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto D
	}
	r = 0
E:
	m.G0 = N + 16
	ac = 0
	ad = base.B2i32(r&1 == ac)
	if ad == ac {
		goto F
	}
	m.StepsLeft = b - 1
	aZ = Fn6298(m, r)
	a = m.M
	b = m.StepsLeft
	af = ad
	ag = aZ
G:
	s = ag
	O = af
	goto k
D:
	aX = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+32)))
	r = aY
	goto E
F:
	ae = r << 8
	af = ae
	ag = ae | 14
	goto G
l:
	t = 0
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	u = c
	P = s
	Q = t
	R = t
	S = 949
	ai = t
I:
	bc = m.G1
	if bc == 2 {
		goto J
	}
	aj = t
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
	T = ai
M:
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(aj == ak) != 0 {
		goto N
	}
	al = u
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = m.G1
	if by == 1 {
		B = s
		C = J
		D = O
		E = o
		F = K
		G = p
		H = 0
		goto a
	}
	U = am
	goto m
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 24
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = a6
	P = a7
	Q = a8
	R = a9
	S = ba
	ai = bb
	goto I
Q:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	am = 0
	goto c
J:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = bi
	goto K
L:
	m.StepsLeft = b - 1
	bk = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	T = bk
	goto M
N:
	m.StepsLeft = b - 1
	bm = Fn2194(m, u, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Q
	}
	al = bm
	goto O
P:
	am = al
	goto c
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 != 0 {
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aq = bB
S:
	bC = *(*int32)(unsafe.Add(a, _consts[20]))
	v = aq
	w = bC
	j = c + 12
	W = 0
	goto p
R:
	aq = int32(uint32(ap)>>15) & 127
	goto S
q:
	m.StepsLeft = b - 1
	bE = Fn1414(m, w, v)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bF = m.G1
	if bF == ar {
		B = v
		C = w
		D = j
		E = V
		F = W
		G = p
		H = ar
		goto a
	}
	f = bE
	goto r
s:
	as = 0
	x = c + 20
	goto t
v:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 == 0 {
		goto T
	}
	if uint32(int32(uint32(au)>>15)&127) <= uint32(k) {
		A = f
		goto b
	}
	av = j
U:
	bK = *(*int32)(unsafe.Add(a, uint32(av+n)))
	y = bK
	goto w
T:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if bI <= k {
		A = f
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	av = bJ
	goto U
x:
	m.StepsLeft = b - 1
	bM = Fn7129(m, y)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		B = k
		C = y
		D = j
		E = f
		F = n
		G = x
		H = 2
		goto a
	}
	z = bM
	goto y
z:
	m.StepsLeft = b - 1
	bP = Fn1428(m, f, z)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		B = k
		C = z
		D = j
		E = f
		F = n
		G = x
		H = 3
		goto a
	}
	aw = bP
	goto A
B:
	k = k + 1
	at = aw
	n = n + 4
	goto u
C:
	m.StepsLeft = b
	return A
}
func Fn1560(m *base.Module, l0 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	bd = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	be = Fn6941(m, bd)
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
	bl = Fn7129(m, u)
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
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	w = bH
	x = av ^ r - av
	goto Q
R:
	U = 1
	m.StepsLeft = b - 1
	bJ = Fn1604(m, w, U, U)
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
	bY = Fn1559(m, c, y)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	aK = Fn6958(m, b3)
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
	b6 = Fn6298(m, A)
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
	cr = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ae = cr
	goto ai
aj:
	m.StepsLeft = b - 1
	ct = Fn2194(m, B, aa, ab, ac, ad, ae)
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
func Fn1941(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, g, av, aw, ax, ay, az, d, aa, h, ab int32
	var I, aA, aB, aC, aD, aE, aF, aG, i, aH, aI, ac, s, c, aJ, t int32
	var ad, aK, j, aL, ae, aM, aN, e, k, l, aO, af, aP, ag, aQ, aR int32
	var u, aS, J, aT, ah, n, o, p, aU, aV, v, aW, ai, aX, aY, aj int32
	var w, K, L, aZ, a0, x, a1, ak, a2, a3, a4, a5, a6, N, a7, a8 int32
	var a9, q, y, al, ba, bb, bc, bd, be, bf, bg, z, bh, bi, O, A int32
	var bj, am, bk, bl, B, bm, bn, C, bo, bp, an, bq, P, br, ao, bs int32
	var bt, Q, R, S, T, bu, bv, bw, bx, by, bz, U, bA, bB, bC, bD int32
	var bE, V, W, ap, X, bF, bG, bH, Y, Z, bI, bJ, bK, D, E, F int32
	var G, H, bL, bM, bN, bO, bP, bQ, r, bR, bS, bT int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	d = l0
	aa = f
	h = f
	ab = f
	I = f
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	i = f
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	s = aa
	c = ab
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	e = s
	k = h
	l = I
k:
	aO = m.G1
	if k != 0 {
		goto l
	}
	af = 1
m:
	if af != 0 {
		goto n
	}
	J = k
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	n = e
	o = J
	p = l
b:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	v = d
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	aj = v
	w = n
	K = o
	L = p
v:
	aZ = m.G1
	if aZ == 0 {
		goto w
	}
	x = aj
x:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	V = x
	W = w
	ap = K
	X = L
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	Y = V
	Z = W
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = av
	aa = aw
	h = az
	ab = ax
	I = ay
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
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
	i = aG
	goto g
h:
	aI = m.G0
	ac = aI - 48
	m.G0 = ac
	s = base.B2i32(d < 0)
	c = ac
	goto i
j:
	if s != 0 {
		n = s
		o = h
		p = I
		goto b
	}
	t = d & 16777215
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	aK = base.B2i32(ad <= t)
	if ad <= t {
		n = t
		o = h
		p = aK
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[25])))
	aL = base.B2i32(j == 0)
	if j == 0 {
		n = j
		o = h
		p = aL
		goto b
	}
	ae = j + 68
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM&16777215<<4)+uint32(_consts[26])))
	e = j
	k = aN
	l = ae
	goto k
l:
	af = aO
	goto m
n:
	aP = m.G1
	ag = 0
	if base.B2i32(aP == ag)|base.B2i32(i == ag) != 0 {
		goto H
	}
	u = k
I:
	aS = m.G1
	if base.B2i32(aS == 0)&base.B2i32(u == -1) != 0 {
		aj = d
		w = e
		K = u
		L = l
		goto v
	}
	J = u
	goto o
H:
	m.StepsLeft = b - 1
	aQ = Fn1918(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		D = d
		E = e
		F = k
		G = l
		H = 0
		goto a
	}
	u = aQ
	goto I
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if (ah^d)&16777215 != 0 {
		V = d
		W = e
		ap = J
		X = ah
		goto B
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return e
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	v = aV
	goto r
s:
	m.StepsLeft = b - 1
	Fn2345(m, v, 16884795, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aX = m.G1
	if aX == ai {
		D = v
		E = n
		F = o
		G = p
		H = ai
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a0
	x = c + 16
	goto x
y:
	ak = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	q = 16932549
	y = x
	al = ak
K:
	ba = m.G1
	if ba == 2 {
		goto L
	}
	z = ak
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	A = al
O:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(z == am) != 0 {
		goto P
	}
	B = y
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	C = A
S:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(z == 1) != 0 {
		goto T
	}
	P = q
U:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(z == 2) != 0 {
		goto V
	}
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
Y:
	bD = m.G1
	if bD == 1 {
		D = x
		E = w
		F = K
		G = L
		H = 2
		goto a
	}
	goto z
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	q = a7
	y = a9
	al = a8
	goto K
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = T
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	goto Y
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	z = bg
	goto M
N:
	bi = m.G0
	O = bi - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = y
	A = O
	goto O
P:
	m.StepsLeft = b - 1
	bk = Fn1966(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Q = q
		R = y
		S = A
		T = 0
		goto c
	}
	B = bk
	goto Q
R:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = bn
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn5793(m, B, q, C)
	a = m.M
	b = m.StepsLeft
	an = 1
	bq = m.G1
	if bq == an {
		Q = q
		R = B
		S = C
		T = an
		goto c
	}
	P = bp
	goto U
V:
	ao = 2
	m.StepsLeft = b - 1
	Fn2441(m, ao, P)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		Q = P
		R = B
		S = C
		T = ao
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bG = *(*int32)(unsafe.Add(a, uint32(W+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X & 16777215
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = bH
	Z = c + 32
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16939401, Z)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		D = Y
		E = Z
		F = ap
		G = X
		H = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aB, aC, aD, aE, aF, y, aG, aH, aI, aJ, c, d, ad, j, aK int32
	var aL, aM, aN, aO, aP, aQ, g, aR, z, aS, aT, h, k, aU, L, aV int32
	var aW, aX, l, N, aY, ae, aZ, af, a0, a1, O, a2, e, a3, i, a4 int32
	var ag, A, a5, a6, a7, a8, a9, ba, P, bb, bc, bd, B, Q, C, be int32
	var bf, bg, bh, bi, bj, bk, R, bl, ah, bm, bn, bo, ai, bp, bq, aj int32
	var br, bs, bt, bu, bv, bw, S, bx, by, bz, ak, al, bA, am, bB, n int32
	var D, bC, T, bD, bE, bF, bG, bH, U, bI, bJ, bK, o, an, ao, bL int32
	var bM, bN, bO, bP, bQ, bR, ap, bS, aq, bT, E, F, bU, ar, V, bV int32
	var bW, f, bX, W, as, bY, at, au, bZ, b0, b1, b2, b3, b4, X, b5 int32
	var b6, b7, av, b8, G, b9, ca, cb, cc, cd, ce, Y, cf, cg, ch, H int32
	var Z, I, ci, cj, ck, cl, cm, cn, co, aa, cp, aw, cq, cr, cs, ax int32
	var ct, cu, ay, cv, cw, cx, cy, cz, cA, ab, cB, cC, cD, az, cE, aA int32
	var cF, p, q, r, s, cG, cH, ac, cI, cJ, cK, t, u, v, w, x int32
	var cL, cM, cN, cO, cP, cQ, J, cR, cS, cT int32
	_, _ = bo, cs
	K = 0
	aB = m.G1
	if aB == 2 {
		goto j
	}
	c = l0
	d = l1
	ad = K
	j = K
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	g = K
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	z = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	l = z
	N = j
q:
	aY = m.G1
	if l != 0 {
		goto r
	}
	ae = 1
s:
	if ae != 0 {
		goto t
	}
	e = l
u:
	a3 = m.G1
	if a3 != 0 {
		goto v
	}
	i = base.B2i32(1073741823 < uint32(d))
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	A = d
y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	am = c
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	n = am
	D = A
C:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	G = D
E:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aA = n
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	p = aA
	q = G
	r = e
	s = i
b:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	ac = p
J:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	m.StepsLeft = b
	return
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = aG
	d = aJ
	ad = aH
	j = aI
	goto k
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = x
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	m.StepsLeft = b
	return
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto m
n:
	z = ad
	goto o
p:
	if z != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	h = aT & 31
	if 20 < uint32(h) {
		p = c
		q = d
		r = h
		s = j
		goto b
	}
	k = int32(1) << (uint(h) % 32) & 1050720
	if k != 0 {
		L = k
		goto c
	}
	if h != 12 {
		p = c
		q = d
		r = h
		s = k
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aU&-2 == 17888848 {
		L = k
		goto c
	}
	p = c
	q = d
	r = h
	s = k
	goto b
c:
	if d <= 126 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW | 532676608
	aX = *(*int32)(unsafe.Add(a, _consts[27]))
	l = aX
	N = L
	goto q
d:
	if c&255 != 14 {
		p = c
		q = d
		r = z
		s = j
		goto b
	}
	L = j
	goto c
N:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aV&-532676609 | d<<22
	m.StepsLeft = b
	return
r:
	ae = aY
	goto s
t:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(g == af) != 0 {
		goto O
	}
	O = l
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
R:
	e = O
	goto u
O:
	m.StepsLeft = b - 1
	a0 = Fn6292(m, 16847122, 8)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		t = c
		u = d
		v = l
		w = N
		x = 0
		goto a
	}
	O = a0
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[27])) = O
	goto R
v:
	i = N
	goto w
x:
	if i != 0 {
		n = c
		D = d
		goto C
	}
	ag = 1
	A = d<<(uint(ag)%32) | ag
	goto y
z:
	a6 = m.G1
	if a6 == 2 {
		goto S
	}
	B = c
	Q = e
	C = A
T:
	be = m.G1
	if be == 2 {
		goto U
	}
	R = 0
V:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(R == ah) != 0 {
		goto W
	}
X:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(R == 1) != 0 {
		goto Y
	}
Z:
	bq = m.G1
	if bq == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bA = m.G1
	if bA == al {
		t = c
		u = A
		v = e
		w = i
		x = al
		goto a
	}
	am = ak
	goto A
S:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	B = bb
	Q = bc
	C = bd
	goto T
f:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	ak = 0
	goto e
U:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	R = bk
	goto V
W:
	m.StepsLeft = b - 1
	Fn6851(m, B)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		aj = 0
		goto f
	}
	goto X
Y:
	m.StepsLeft = b - 1
	bo = Fn6854(m, B, Q, C)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		aj = ai
		goto f
	}
	goto Z
aa:
	ak = C
	goto e
B:
	m.StepsLeft = b
	return
D:
	T = 0
	bD = m.G1
	if bD == 2 {
		goto ab
	}
	o = D
	an = T
	ao = T
ac:
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	ap = T
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	E = an
	F = ao
ag:
	bU = m.G1
	ar = 0
	if base.B2i32(bU == ar)|base.B2i32(ap == ar) != 0 {
		goto ah
	}
	f = E
ai:
	bX = m.G1
	if bX == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		t = n
		u = D
		v = e
		w = i
		x = 2
		goto a
	}
	G = av
	goto E
ab:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(U)+8))
	o = bI
	an = bJ
	ao = bK
	goto ac
ak:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	av = 0
	goto g
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = bR
	goto ae
af:
	aq = o >> 31
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	E = bT
	F = aq ^ o - aq
	goto ag
ah:
	V = 1
	m.StepsLeft = b - 1
	bV = Fn1604(m, E, V, V)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == V {
		goto ak
	}
	f = bV
	goto ai
aj:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W&16384 != 0 {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = F
	at = W
	au = 1
am:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = au
	if o < 0 {
		goto an
	}
ao:
	av = f
	goto g
al:
	as = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	at = as
	au = F
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = at & -8193
	goto ao
F:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	H = n
	Z = e
	I = G
aq:
	ci = m.G1
	if ci == 2 {
		goto ar
	}
	aa = 0
as:
	cp = m.G1
	aw = 0
	if base.B2i32(cp == aw)|base.B2i32(aa == aw) != 0 {
		goto at
	}
au:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aa == 1) != 0 {
		goto av
	}
aw:
	cu = m.G1
	if cu == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cE = m.G1
	if cE == 1 {
		t = n
		u = G
		v = e
		w = i
		x = 3
		goto a
	}
	aA = az
	goto G
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	H = cf
	Z = cg
	I = ch
	goto aq
i:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ay
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	az = 0
	goto h
ar:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aa = co
	goto as
at:
	m.StepsLeft = b - 1
	Fn6851(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ay = 0
		goto i
	}
	goto au
av:
	m.StepsLeft = b - 1
	cs = Fn6854(m, H, Z, I)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ct = m.G1
	if ct == ax {
		ay = ax
		goto i
	}
	goto aw
ax:
	az = I
	goto h
H:
	m.StepsLeft = b
	return
I:
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cH
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16794955, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		t = ac
		u = q
		v = r
		w = s
		x = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1975(m *base.Module, l0 int32) int32 {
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
	if q&-2 != 17888848 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[24]))
	if aO <= r {
		w = b
		x = d
		y = r
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[25])))
	if aP != d {
		w = b
		x = d
		y = r
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	if d == aT {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ac = aU
G:
	ad = *(*int32)(unsafe.Add(a, uint32(d+68)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad&16777215<<4)+uint32(_consts[26])))
	if ad&16777216 != 0 {
		goto H
	}
	B = 16976656
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if aV != 0 {
		goto J
	}
	C = 16938412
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
		k = 18652948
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
	Y = 18654428
O:
	k = Y
	goto b
M:
	k = 18652944
	goto b
L:
	k = 18652940
	goto b
N:
	Y = 18652876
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
	ac = 16939730
	goto G
H:
	B = 16929038
	goto I
J:
	C = 16976656
	goto K
o:
	af = 0
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	F = t
	G = 16913692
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
	bg = Fn5793(m, F, G, l)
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
	bL = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = c - 1
	bM = Fn4410(m, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	N = bL
	O = L
	goto af
ag:
	m.StepsLeft = c - 1
	Fn2345(m, N, 16936069, O)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[28]))
	P = b2
	goto v
w:
	m.StepsLeft = c - 1
	Fn2345(m, P, 16847131, 0)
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
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[20]))
	y = a3
	goto U
V:
	m.StepsLeft = b - 1
	a5 = Fn1414(m, y, h)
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
	Fn1418(m, d, 0, h, x, d)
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
	bo = Fn1428(m, c, r)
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
	bu = Fn7129(m, c)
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
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	K = bP
	goto am
an:
	m.StepsLeft = b - 1
	bR = Fn1414(m, K, D)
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
	Fn2819(m, f, i)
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
	b9 = Fn1477(m, L)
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
func Fn2214(m *base.Module, l0 int32) int32 {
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
	if B == 17889008 {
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
	Fn2371(m, e, 17889008)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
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
	a2 = Fn6990(m, S, T, U, V, 10, ae)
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
	Fn2372(m, c, 16813977)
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
	Fn2345(m, L, 16813940, 0)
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
	Fn2455(m, W)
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
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = au
	bp = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	av = Fn6941(m, bp)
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
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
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
	E = 17889240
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
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	bN = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+328)))
	U = bP
	V = T
	goto U
V:
	m.StepsLeft = b - 1
	bR = Fn2826(m, U, R, S, E)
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
	w = 1484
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
	cu = Fn4766(m, w, aa, aL, -1)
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
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aM
	ag = x + 8
	ah = aM
	goto ao
ap:
	m.StepsLeft = b - 1
	cy = Fn7136(m, 4055, ag, af, ah)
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
	cM = *(*int32)(unsafe.Add(a, _consts[33]))
	y = cM
	goto v
w:
	I = 0
	m.StepsLeft = b - 1
	cO = Fn2196(m, c, e, y, I, I, I, g, I)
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
	cR = *(*int32)(unsafe.Add(a, _consts[34]))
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
	Fn6851(m, K)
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
	db = Fn6854(m, K, aj, ak)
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
	Fn6954(m, L, aZ, 2)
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
	Fn2345(m, ar, 16839896, 0)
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
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bc, bd, be, bf, bg, f, bh, bi, bj, bk, bl, bm, bn, c, K int32
	var g, h, aA, y, z, bo, bp, bq, br, bs, bt, bu, i, bv, l, bw int32
	var bx, aB, aC, L, ak, e, by, N, al, am, bz, aD, bA, bB, an, bC int32
	var aE, bD, aF, bE, O, P, bF, aG, bG, bH, bI, bJ, bK, Q, bL, bM int32
	var bN, bO, R, ao, ap, aq, bP, bQ, bR, bS, bT, bU, bV, bW, aH, aI int32
	var bX, bY, aJ, bZ, b0, b1, b2, b3, b4, b5, S, b6, b7, b8, aK, aL int32
	var b9, n, ca, aM, cb, cc, aN, T, ar, aO, aP, cd, A, U, o, ce int32
	var aQ, cf, as, cg, ch, ci, cj, ck, aR, cl, cm, aS, at, cn, co, cp int32
	var cq, cr, cs, ct, au, cu, cv, V, cw, aT, cx, cy, B, cz, aU, cA int32
	var cB, aV, av, cC, cD, aW, cE, cF, aX, aY, aZ, cG, cH, cI, cJ, cK int32
	var cL, a0, cM, cN, cO, a1, cP, j, cQ, cR, cS, W, cT, X, cU, cV int32
	var cW, cX, cY, C, cZ, c0, c1, c2, c3, d, p, D, a2, E, c4, c5 int32
	var c6, c7, c8, c9, da, F, db, q, dc, dd, a3, a4, aw, r, s, de int32
	var Y, ax, ay, df, a5, dg, dh, a6, di, a7, dj, a8, Z, dk, dl, a9 int32
	var dm, G, dn, do, dp, dq, aa, ab, ac, dr, ds, dt, ad, ae, af, ag int32
	var du, dv, dw, dx, dy, dz, H, dA, dB, dC, ba, dD, az, dE, bb, I int32
	var ah, ai, aj, dF, dG, dH, t, u, v, w, x, dI, dJ, dK, dL, dM int32
	var dN, k, dO, dP, dQ int32
	_ = cD
	J = 0
	bc = m.G1
	if bc == 2 {
		goto l
	}
	c = l0
	K = l1
	g = l2
	h = l3
	aA = J
	y = J
	z = J
m:
	bo = m.G1
	if bo == 2 {
		goto n
	}
	i = J
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	l = base.B2i32(c == 0)
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	L = l
	ak = y
	e = z
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	am = ak
u:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(i == aD) != 0 {
		goto v
	}
w:
	bB = m.G1
	if bB == 0 {
		goto x
	}
	an = am
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
	O = c
	P = L
A:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	n = an
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	U = O
	o = P
E:
	ce = m.G1
	if o != 0 {
		goto F
	}
	aQ = 1
G:
	if aQ != 0 {
		goto H
	}
	W = U
I:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	az = W
K:
	dE = m.G1
	if dE == 0 {
		goto L
	}
	I = az
	ah = o
	ai = n
	aj = e
d:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 28
	bg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bh
	K = bn
	g = bi
	h = bj
	aA = bk
	y = bl
	z = bm
	goto m
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = x
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = w
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 28
	m.StepsLeft = b
	return 0
n:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = bu
	goto o
p:
	l = aA
	goto q
r:
	if l != 0 {
		I = c
		ah = l
		ai = y
		aj = z
		goto d
	}
	if c&3 != 0 {
		I = c
		ah = l
		ai = y
		aj = z
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx&31 != 12 {
		I = c
		ah = l
		ai = y
		aj = z
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	L = aC
	ak = aC
	e = aB
	goto s
t:
	N = ak
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17889304 {
		an = N
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if al != 0 {
		N = al
		goto P
	}
	am = al
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, L, 17889304)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		t = c
		u = L
		v = am
		w = e
		x = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aE = c + 20
	if e&1 != 0 {
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bD
R:
	bE = *(*int32)(unsafe.Add(a, uint32(aF)))
	O = K + 8
	P = bE
	goto A
Q:
	aF = aE
	goto R
B:
	aG = 2
	bG = m.G1
	if bG == aG {
		goto S
	}
	R = P
	ao = 1
	ap = O
	aq = aG
T:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto U
	}
	aH = 0
V:
	if base.B2i32(bP == 0)|base.B2i32(aH == 0) != 0 {
		goto W
	}
	aJ = R
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aL = 1
	b9 = m.G1
	if b9 == aL {
		t = O
		u = P
		v = an
		w = e
		x = aL
		goto a
	}
	n = aK
	goto C
S:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bL
	ao = bM
	ap = bN
	aq = bO
	goto T
Z:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aI
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aq
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aK = 0
	goto g
U:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aH = bW
	goto V
W:
	aI = 0
	m.StepsLeft = b - 1
	bX = Fn4774(m, R, ao, ap, aq, aI)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto Z
	}
	aJ = bX
	goto X
Y:
	aK = aJ
	goto g
D:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if aM&8192 != 0 {
		goto aa
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	cc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aN = cb
	T = cc
ab:
	ar = 2
	if T == 0 {
		A = ar
		goto e
	}
	if h < 0 {
		goto ac
	}
	if T <= h {
		A = ar
		goto e
	}
	aP = h
ad:
	cd = *(*int32)(unsafe.Add(a, uint32(aN+aP<<2)))
	A = cd
e:
	U = A
	o = base.B2i32(A != 2)
	goto E
aa:
	aN = g + 12
	T = int32(uint32(aM)>>15) & 127
	goto ab
ac:
	aO = T + h
	if 0 <= aO {
		aP = aO
		goto ad
	}
	A = ar
	goto e
F:
	aQ = ce
	goto G
H:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 2) != 0 {
		goto ae
	}
	j = U
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
ah:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 3) != 0 {
		goto ai
	}
aj:
	W = j
	goto I
ae:
	as = 0
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	aS = as
	at = as
al:
	cn = m.G1
	if cn == 2 {
		goto am
	}
	au = as
an:
	cu = m.G1
	if cu == 0 {
		goto ao
	}
	V = aS
ap:
	cw = m.G1
	aT = 0
	if base.B2i32(cw == aT)|base.B2i32(au == aT) != 0 {
		goto aq
	}
	B = V
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
	av = at
at:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(au == 1) != 0 {
		goto au
	}
av:
	cF = m.G1
	if cF == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cP = m.G1
	if cP == 1 {
		t = U
		u = o
		v = n
		w = e
		x = 2
		goto a
	}
	j = a1
	goto af
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	cm = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = cl
	at = cm
	goto al
i:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aZ
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	a1 = 0
	goto h
am:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	au = ct
	goto an
ao:
	cv = *(*int32)(unsafe.Add(a, _consts[35]))
	V = cv
	goto ap
aq:
	m.StepsLeft = b - 1
	cx = Fn2825(m, V, 24, 18004156)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aX = V
		aY = at
		aZ = 0
		goto i
	}
	B = cx
	goto ar
as:
	aU = B + 20
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if cA&1 != 0 {
		goto ax
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cB
ay:
	av = aV
	goto at
ax:
	aV = aU
	goto ay
au:
	m.StepsLeft = b - 1
	cD = Fn5846(m, av, 18004228, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cE = m.G1
	if cE == aW {
		aX = B
		aY = av
		aZ = aW
		goto i
	}
	goto av
aw:
	a1 = B
	goto h
ag:
	if j == 0 {
		goto j
	}
	if j&3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
j:
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1426(m, g, h, j)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		t = j
		u = o
		v = n
		w = e
		x = 3
		goto a
	}
	goto aj
J:
	X = 0
	cU = m.G1
	if cU == 2 {
		goto az
	}
	d = W
	p = n
	D = X
	a2 = X
	E = X
aA:
	c4 = m.G1
	if c4 == 2 {
		goto aB
	}
	F = X
aC:
	db = m.G1
	if db != 0 {
		goto aD
	}
	q = base.B2i32(d == 0)
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	aw = D
	r = q
	s = E
aG:
	de = m.G1
	if de == 0 {
		goto aH
	}
	ay = aw
aI:
	df = m.G1
	a5 = 0
	if base.B2i32(df == a5)|base.B2i32(F == a5) != 0 {
		goto aJ
	}
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
	a6 = ay
aM:
	di = m.G1
	if di == 0 {
		goto aN
	}
	Z = a6
aO:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(F == 1) != 0 {
		goto aP
	}
	G = Z
aQ:
	dn = m.G1
	if dn == 0 {
		goto aR
	}
aS:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(F == 2) != 0 {
		goto aT
	}
b:
	dq = m.G1
	if dq == 0 {
		goto aU
	}
	aa = G
	ab = r
	ac = s
f:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(F == 3) != 0 {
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
k:
	dD = m.G1
	if dD == 1 {
		t = W
		u = o
		v = n
		w = e
		x = 4
		goto a
	}
	az = ba
	goto K
az:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = cZ
	p = c3
	D = c0
	a2 = c1
	E = c2
	goto aA
c:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = ag
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = af
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 20
	ba = 0
	goto k
aB:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	F = da
	goto aC
aD:
	q = a2
	goto aE
aF:
	if q != 0 {
		aa = D
		ab = q
		ac = E
		goto f
	}
	if d&3 != 0 {
		aa = D
		ab = q
		ac = E
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd&31 != 12 {
		aa = D
		ab = q
		ac = E
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a4 = a3 & -2
	aw = a4
	r = a4
	s = a3
	goto aG
aH:
	Y = aw
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 18004156 {
		a6 = Y
		goto aM
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if ax != 0 {
		Y = ax
		goto aY
	}
	ay = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2371(m, r, 18004156)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		ad = ay
		ae = r
		af = s
		ag = 0
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	a7 = d + 20
	if s&1 != 0 {
		goto aZ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dj
a0:
	Z = a8
	goto aO
aZ:
	a8 = a7
	goto a0
aP:
	m.StepsLeft = b - 1
	dl = Fn5854(m, Z, p)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dm = m.G1
	if dm == a9 {
		ad = Z
		ae = r
		af = s
		ag = a9
		goto c
	}
	G = dl
	goto aQ
aR:
	if G != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	if p&3 != 0 {
		goto b
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2819(m, d, p)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ad = G
		ae = r
		af = s
		ag = 2
		goto c
	}
	goto b
aU:
	ba = base.B2i32(G == 0)
	goto k
aV:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16793575)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		ad = aa
		ae = ab
		af = ac
		ag = 3
		goto c
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if az != 0 {
		goto a1
	}
	bb = 0
a2:
	m.StepsLeft = b
	return bb
a1:
	bb = K
	goto a2
M:
	m.StepsLeft = b - 1
	Fn2372(m, I, 16778228)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		t = I
		u = ah
		v = ai
		w = aj
		x = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, s, A, o int32
	var Y, Z, K, aQ, aR, aS, aT, aU, aV, aW, d, aX, aY, aa, ab, aZ int32
	var ac, ad, ae, af, a0, L, a1, N, e, a2, a3, B, a4, ag, p, a5 int32
	var a6, a7, a8, a9, t, ba, bb, bc, bd, be, q, ah, ai, aj, ak, bf int32
	var bg, bh, bi, bj, bk, bl, al, bm, bn, O, C, bo, bp, am, an, P int32
	var Q, u, R, ao, bq, D, br, bs, ap, aq, E, F, bt, ar, bu, as int32
	var bv, bw, at, bx, by, bz, S, au, bA, bB, av, v, bC, bD, bE, bF int32
	var bG, bH, bI, w, bJ, bK, bL, aw, bM, G, bN, bO, f, bP, bQ, ax int32
	var bR, c, bS, T, bT, ay, bU, g, x, bV, bW, bX, bY, bZ, az, b0 int32
	var y, b1, b2, aA, b3, b4, b5, b6, b7, H, b8, b9, ca, cb, U, V int32
	var I, aB, cc, cd, ce, cf, cg, ch, ci, aC, cj, ck, W, X, cl, aD int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, J, cv, cw, cx, cy, cz, aE int32
	var cA, cB, cC, cD, cE, h, i, j, k, l, cF, cG, cH, cI, cJ, cK int32
	var r, cL, cM, cN int32
	_, _ = cm, cA
	z = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	s = l0
	A = l1
	o = l2
	Y = z
	Z = z
	K = z
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	d = z
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = Y
	e = Z
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
	B = N
o:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(d == ag) != 0 {
		goto p
	}
	G = B
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	f = K
s:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	c = o
u:
	bS = m.G1
	if bS == 0 {
		goto v
	}
	g = s
	x = G
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	az = x
A:
	b0 = m.G1
	if b0 != 0 {
		goto B
	}
	y = base.B2i32(A == 0)
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 4) != 0 {
		goto F
	}
d:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 6) != 0 {
		goto I
	}
c:
	cE = m.G1
	if cE == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
h:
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
	s = aK
	A = aP
	o = aL
	Y = aM
	Z = aN
	K = aO
	goto i
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = l
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	m.StepsLeft = b
	return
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
	aa = 16
	ab = aY - aa
	m.G0 = ab
	aZ = m.G0
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	if ac != 0 {
		L = ac
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(aZ-aa)+12)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if af == ae {
		L = ae
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	L = a0
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(L+312)))
	N = base.B2i32(a1 == 2)
	e = ab
	goto m
n:
	if N != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a3&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	B = e + 12
	goto o
p:
	p = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	q = B
	ah = p
	ai = p
	aj = p
	ak = p
M:
	bf = m.G1
	if bf == 2 {
		goto N
	}
	al = p
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	P = ah
	Q = ai
	u = aj
	R = ak
	ao = p
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	E = P
	F = Q
S:
	bt = m.G1
	if F != 0 {
		goto T
	}
	ar = 1
U:
	if ar != 0 {
		goto V
	}
W:
	by = m.G1
	if by == 0 {
		goto X
	}
	av = u
Y:
	v = av
b:
	bC = m.G1
	if bC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		h = s
		i = o
		j = B
		k = K
		l = 0
		goto a
	}
	G = aw
	goto q
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	q = ba
	ah = bb
	ai = be
	aj = bc
	ak = bd
	goto M
aa:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = R
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	aw = 0
	goto f
N:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	al = bl
	goto O
P:
	bn = m.G0
	O = bn - 16
	m.G0 = O
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = C
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	bp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	am = bo + bp<<2
	an = *(*int32)(unsafe.Add(a, uint32(C+8)))
	P = an
	Q = am
	u = 0
	R = O
	ao = base.B2i32(uint32(am) <= uint32(an))
	goto Q
R:
	if ao == 0 {
		goto ab
	}
ac:
	if q == 0 {
		v = u
		goto b
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	v = aq
	goto b
ad:
	E = D
	F = base.B2i32(q == 0)
	goto S
ab:
	D = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs&128 == 0 {
		goto ad
	}
	ap = D + 28
	if uint32(ap) < uint32(Q) {
		D = ap
		goto ae
	}
	goto ac
T:
	ar = bt
	goto U
V:
	bu = m.G1
	as = 0
	if base.B2i32(bu == as)|base.B2i32(al == as) != 0 {
		goto af
	}
	at = F
ag:
	bx = m.G1
	if bx == 0 {
		goto ah
	}
ai:
	goto W
af:
	m.StepsLeft = b - 1
	bv = Fn7396(m, E)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto aa
	}
	at = bv
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	goto ai
X:
	bz = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	S = Fn4020(m, bz)
	a = m.M
	b = m.StepsLeft
	if S == 2 {
		v = u
		goto b
	}
	au = S + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if bA&32 == 0 {
		v = au
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bB
	goto Y
Z:
	m.G0 = R + 16
	aw = v
	goto f
r:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = bO
	goto s
t:
	m.StepsLeft = b - 1
	bQ = Fn2352(m, 0, G, f, s, o)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bR = m.G1
	if bR == ax {
		h = s
		i = o
		j = G
		k = f
		l = ax
		goto a
	}
	c = bQ
	goto u
v:
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	if T&1 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	bT = Fn6298(m, T)
	a = m.M
	b = m.StepsLeft
	ay = bT
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = ay
	x = bU - 1
	goto w
aj:
	ay = T<<8 | 14
	goto ak
x:
	m.StepsLeft = b - 1
	Fn5915(m, c, x)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = g
		i = c
		j = x
		k = f
		l = 2
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	bY = Fn5919(m, c, 16878404, 14)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		h = g
		i = c
		j = x
		k = f
		l = 3
		goto a
	}
	az = bY
	goto A
B:
	y = az
	goto C
D:
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	goto E
F:
	aA = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	U = c
	V = 16882043
	I = e
	aB = aA
am:
	cc = m.G1
	if cc == 2 {
		goto an
	}
	aC = aA
ao:
	cj = m.G1
	if cj == 0 {
		goto ap
	}
	X = aB
aq:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(aC == aD) != 0 {
		goto ar
	}
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		h = g
		i = c
		j = y
		k = f
		l = 4
		goto a
	}
	goto d
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	U = b8
	V = b9
	I = ca
	aB = cb
	goto am
au:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = X
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	goto g
an:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aC = ci
	goto ao
ap:
	ck = m.G0
	W = ck - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = I
	X = W
	goto aq
ar:
	m.StepsLeft = b - 1
	cm = Fn5794(m, U, V, I)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto au
	}
	goto as
at:
	m.G0 = X + 16
	goto g
G:
	aE = 1
	m.StepsLeft = b - 1
	cA = Fn5919(m, c, 16976653, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aE {
		h = g
		i = c
		j = y
		k = f
		l = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn2354(m, c, g)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		h = g
		i = c
		j = y
		k = f
		l = 6
		goto a
	}
	goto c
J:
	m.G0 = e + 16
	goto K
}
func Fn2379(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, p, ag, ah, ai, b, H, I, aj, ak, al int32
	var am, an, ao, ap, k, aq, ar, J, K, q, L, i, as, l, at, N int32
	var au, j, av, aw, O, P, ax, ay, r, az, Q, aA, aB, aC, s, R int32
	var S, n, T, f, t, aD, aE, U, u, V, aF, v, aG, o, w, aH int32
	var W, aI, aJ, d, x, aK, aL, aM, y, X, z, Y, Z, aa, g, e int32
	var aN, A, B, aO, aP, C, aQ, aR, aS, D, E, F, aT, aU, aV, aW int32
	var aX, aY, G, aZ, a0, a1 int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto i
	}
	b = l0
	H = h
	I = h
j:
	aj = m.G1
	if aj == 2 {
		goto k
	}
	k = h
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	q = H
	L = h
	i = I
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	l = q
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	j = l
r:
	av = m.G1
	if av == 0 {
		goto s
	}
t:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(k == O) != 0 {
		goto u
	}
	r = j
v:
	az = m.G1
	if az == 0 {
		g = b
		e = r
		goto a
	}
	Q = r
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	o = b
	w = Q
y:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	d = o
	x = w
f:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	Z = d
	aa = x
D:
	g = Z
	e = aa
a:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	A = g
	B = e
g:
	aO = m.G1
	if aO == 0 {
		goto F
	}
	C = A
G:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(k == 2) != 0 {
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
i:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b = ag
	H = ah
	I = ai
	goto j
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = F
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = c
	return 0
k:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto l
m:
	ar = m.G0
	J = ar - 16
	m.G0 = J
	K = 2
	q = K
	L = base.B2i32(b == K)
	i = J
	goto n
o:
	if L != 0 {
		g = b
		e = q
		goto a
	}
	l = base.B2i32(b == 0)
	goto p
q:
	if l != 0 {
		d = b
		x = l
		goto f
	}
	N = b & 3
	if N != 0 {
		d = b
		x = N
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	j = base.B2i32(au&31 != 5)
	goto r
s:
	if j != 0 {
		Q = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	goto t
u:
	P = 1
	m.StepsLeft = c - 1
	ax = Fn1416(m, P, i)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == P {
		D = b
		E = j
		F = 0
		goto b
	}
	r = ax
	goto v
x:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if aB&31 != 12 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = aC & -2
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 18014008 {
		S = 1
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if R != 0 {
		s = R
		goto K
	}
c:
	S = 0
L:
	if S != 0 {
		goto M
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&31 != 7 {
		A = b
		B = n
		goto g
	}
	T = b + 12
	f = 0
	t = h
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n&8192 == 0 {
		goto O
	}
	if uint32(f) < uint32(int32(uint32(n)>>15)&127) {
		U = T
		goto h
	}
	g = b
	e = b
	goto a
M:
	g = b
	e = b
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	o = aG
	w = v
	goto y
d:
	goto P
h:
	u = *(*int32)(unsafe.Add(a, uint32(U+t)))
	if u == 0 {
		v = f
		goto d
	}
	if u&3 != 0 {
		v = f
		goto d
	}
	V = f + 1
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF&31 == 5 {
		f = V
		t = t + 4
		goto N
	}
	v = V
	goto d
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = aE
	goto h
O:
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if f < aD {
		goto Q
	}
	g = b
	e = b
	goto a
z:
	m.StepsLeft = c - 1
	Fn2345(m, o, 17890272, 0)
	a = m.M
	c = m.StepsLeft
	W = 1
	aI = m.G1
	if aI == W {
		D = o
		E = w
		F = W
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 != 12 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	y = aM & -2
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y == 18014008 {
		z = 1
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if X != 0 {
		y = X
		goto R
	}
e:
	z = 0
S:
	Y = base.B2i32(z == 0)
	if z == 0 {
		A = Y
		B = d
		goto g
	}
	Z = Y
	aa = d
	goto D
E:
	m.G0 = i + 16
	m.StepsLeft = c
	return e
F:
	aP = *(*int32)(unsafe.Add(a, _consts[28]))
	C = aP
	goto G
H:
	m.StepsLeft = c - 1
	Fn2345(m, C, 17890272, 0)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		D = C
		E = B
		F = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	bF = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bG = Fn6940(m, bF)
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
	bZ = Fn3097(m, l, H)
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
	b5 = Fn3097(m, r, ae)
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
	cl = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cl
	J = f + 12
	n = f + 8
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	cn = Fn1828(m, h, J, ai, n)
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
	cH = Fn7050(m, K, aj, a0)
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
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	dg = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	dh = Fn7043(m, am, dg+28)
	a = m.M
	b = m.StepsLeft
	w = dh
	an = al
	goto as
at:
	m.StepsLeft = b - 1
	dj = Fn6853(m, o, 3761, N)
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
	dn = *(*int32)(unsafe.Add(a, _consts[40]))
	P = dn
	goto ay
az:
	m.StepsLeft = b - 1
	dp = Fn6853(m, o, P, i)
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
	dw = *(*int32)(unsafe.Add(a, _consts[41]))
	Q = dw
	R = dv
	goto aF
aG:
	m.StepsLeft = b - 1
	dy = Fn4025(m, R)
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
	dB = Fn6853(m, o, Q, ap)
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
	Fn6954(m, ar, 0, -1)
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
func Fn2491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, d, f, ay, az int32
	var n, bf, bg, bh, bi, bj, bk, bl, h, bm, bn, ae, bo, o, i, bp int32
	var aA, bq, aB, br, bs, af, bt, g, bu, bv, bw, ag, aC, aD, I, bx int32
	var aE, p, by, J, bz, aF, bA, bB, bC, bD, bE, ah, bF, bG, bH, q int32
	var ai, aG, bI, bJ, bK, bL, bM, bN, bO, aH, bP, r, bQ, aI, aJ, bR int32
	var bS, K, bT, aK, bU, bV, L, bW, bX, bY, bZ, b0, b1, aj, b2, b3 int32
	var b4, ak, aL, b5, al, b6, b7, s, j, b8, aM, b9, ca, cb, aN, cc int32
	var am, cd, N, ce, cf, cg, ch, ci, O, cj, ck, cl, cm, c, t, aO int32
	var u, cn, co, cp, cq, cr, cs, ct, v, cu, k, cv, cw, aP, aQ, an int32
	var P, Q, cx, R, ao, ap, cy, aR, cz, cA, aS, cB, aT, cC, aq, aU int32
	var cD, w, x, y, cE, aV, cF, cG, aW, cH, e, cI, cJ, cK, cL, aX int32
	var cM, aY, aZ, S, z, cN, A, T, U, V, cO, cP, cQ, W, X, Y int32
	var Z, aa, cR, cS, cT, cU, cV, cW, ab, cX, cY, cZ, a0, c0, ar, c1 int32
	var as, a1, a2, c2, at, c3, c4, c5, c6, c7, c8, ac, c9, da, db, dc int32
	var au, av, aw, ax, dd, de, df, dg, dh, di, dj, dk, a3, a4, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, ad, du, dv, dw, dx, dy, B, C, D int32
	var E, F, dz, dA, dB, dC, dD, dE, G, dF, dG, dH int32
	_ = dl
	H = 0
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	d = l0
	f = l1
	ay = H
	az = H
	n = H
n:
	bf = m.G1
	if bf == 2 {
		goto o
	}
	h = H
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	o = ay
	i = az
r:
	bp = m.G1
	if o != 0 {
		goto s
	}
	aA = 1
t:
	if aA != 0 {
		goto u
	}
	g = o
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	I = f
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	J = I
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	al = J
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	s = al
	j = n
D:
	b8 = m.G1
	if s != 0 {
		goto E
	}
	aM = 1
F:
	if aM != 0 {
		goto G
	}
	am = d
H:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	ar = s
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
L:
	as = am
	a1 = ar
	a2 = j
M:
	c2 = m.G1
	if c2 != 0 {
		goto N
	}
	at = i + 12
O:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
i:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 20
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ba
	f = be
	ay = bc
	az = bb
	n = bd
	goto n
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = F
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	m.StepsLeft = b
	return
o:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = bl
	goto p
q:
	bn = m.G0
	ae = bn - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = f
	bo = *(*int32)(unsafe.Add(a, _consts[42]))
	o = bo
	i = ae
	goto r
s:
	aA = bp
	goto t
u:
	bq = m.G1
	aB = 0
	if base.B2i32(bq == aB)|base.B2i32(h == aB) != 0 {
		goto S
	}
	af = o
T:
	bt = m.G1
	if bt == 0 {
		goto U
	}
V:
	g = af
	goto v
S:
	m.StepsLeft = b - 1
	br = Fn6292(m, 16871409, 13)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		B = d
		C = f
		D = o
		E = n
		F = 0
		goto a
	}
	af = br
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[42])) = af
	goto V
w:
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if bv&31 != 12 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ag = bw & -2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 18014008 {
		aD = 1
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ag+52)))
	if aC != 0 {
		ag = aC
		goto W
	}
d:
	aD = 0
X:
	I = base.B2i32(aD == 0)
	goto x
y:
	if I != 0 {
		as = d
		a1 = I
		a2 = n
		goto M
	}
	if d == 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	p = d + 4
b:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	J = by
	goto z
j:
	switch d {
	case 0:
		p = 18652948
		goto b
	default:
	case 2:
		goto Y
	case 6:
		goto Z
	}
	if d&1 != 0 {
		goto aa
	}
	aE = 18654428
ab:
	p = aE
	goto b
Z:
	p = 18652944
	goto b
Y:
	p = 18652940
	goto b
aa:
	aE = 18652876
	goto ab
A:
	aF = 0
	bA = m.G1
	if bA == 2 {
		goto ac
	}
	q = J
	ai = g
	aG = aF
ad:
	bI = m.G1
	if bI == 2 {
		goto ae
	}
	aH = aF
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	r = aG
ah:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(aH == aI) != 0 {
		goto ai
	}
	K = q
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	b5 = m.G1
	if b5 == aL {
		B = d
		C = J
		D = g
		E = n
		F = aL
		goto a
	}
	al = ak
	goto B
ac:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	q = bF
	ai = bG
	aG = bH
	goto ad
al:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aJ
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = r
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	ak = 0
	goto e
ae:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aH = bO
	goto af
ag:
	if q != 0 {
		r = 0
		goto ah
	}
	ak = 1
	goto e
ai:
	aJ = 0
	m.StepsLeft = b - 1
	bR = Fn6971(m, q, ai, aJ)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto al
	}
	K = bR
	goto aj
ak:
	if K == 0 {
		L = r
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aK == 0 {
		L = r
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bU&15 == 7 {
		L = r
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(uint32(bV)>>20) & 1
f:
	ak = L
	goto e
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = base.B2i32(al == 0)
	j = b7
	goto D
E:
	aM = b8
	goto F
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 2) != 0 {
		goto am
	}
	aN = d
an:
	cc = m.G1
	if cc == 0 {
		goto i
	}
	am = aN
	goto H
am:
	m.StepsLeft = b - 1
	ca = Fn2381(m, d, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		B = d
		C = s
		D = g
		E = j
		F = 2
		goto a
	}
	aN = ca
	goto an
I:
	N = 0
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	c = j
	t = N
	aO = N
	u = N
ap:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	v = N
ar:
	cu = m.G1
	if cu != 0 {
		goto as
	}
	k = base.B2i32(c == 0)
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	an = t
	P = k
	Q = u
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	ap = an
ax:
	cy = m.G1
	aR = 0
	if base.B2i32(cy == aR)|base.B2i32(v == aR) != 0 {
		goto ay
	}
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
	aS = ap
aB:
	cB = m.G1
	if cB == 0 {
		goto aC
	}
	w = aS
	x = P
	y = Q
aD:
	cE = m.G1
	if w != 0 {
		goto aE
	}
	aV = 1
aF:
	if aV == 0 {
		S = c
		z = w
		goto g
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(v == 1) != 0 {
		goto aG
	}
	e = w
aH:
	cI = m.G1
	if cI == 0 {
		goto aI
	}
aJ:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(v == 2) != 0 {
		goto aK
	}
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
	aY = c
	aZ = e
aN:
	S = aY
	z = aZ
g:
	cN = m.G1
	if cN == 0 {
		goto aO
	}
	A = S
	T = z
	U = x
	V = y
h:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(v == 3) != 0 {
		goto aP
	}
aQ:
	cQ = m.G1
	if cQ == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c0 = m.G1
	if c0 == 1 {
		B = am
		C = s
		D = g
		E = j
		F = 3
		goto a
	}
	ar = a0
	goto J
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	ck = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c = cj
	t = cm
	aO = ck
	u = cl
	goto ap
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aa
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = W
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	a0 = 0
	goto k
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	v = ct
	goto ar
as:
	k = aO
	goto at
au:
	if k != 0 {
		A = c
		T = t
		U = k
		V = u
		goto h
	}
	if c&3 != 0 {
		A = c
		T = t
		U = k
		V = u
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw&31 != 12 {
		A = c
		T = t
		U = k
		V = u
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aQ = aP & -2
	an = aQ
	P = aQ
	Q = aP
	goto av
aw:
	R = an
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 18014008 {
		aS = R
		goto aB
	}
	ao = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if ao != 0 {
		R = ao
		goto aS
	}
	ap = ao
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2371(m, P, 18014008)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		W = c
		X = ap
		Y = P
		Z = Q
		aa = 0
		goto c
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aT = c + 20
	if Q&1 == 0 {
		goto aT
	}
	aq = aT
aU:
	aU = aq + 4
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	w = cD
	x = aq
	y = aU
	goto aD
aT:
	cC = *(*int32)(unsafe.Add(a, uint32(aT)))
	aq = cC
	goto aU
aE:
	aV = cE
	goto aF
aG:
	m.StepsLeft = b - 1
	cG = Fn7405(m, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cH = m.G1
	if cH == aW {
		W = c
		X = w
		Y = x
		Z = y
		aa = aW
		goto c
	}
	e = cG
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	if e == 0 {
		S = c
		z = e
		goto g
	}
	if e&3 != 0 {
		S = c
		z = e
		goto g
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2819(m, c, e)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		W = c
		X = e
		Y = x
		Z = y
		aa = 2
		goto c
	}
	goto aL
aM:
	aX = x + 4
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = cM
	goto aN
aO:
	a0 = z
	goto k
aP:
	m.StepsLeft = b - 1
	Fn2372(m, A, 16871413)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		W = A
		X = T
		Y = U
		Z = V
		aa = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ar
	goto L
N:
	at = a1
	goto O
P:
	c4 = m.G1
	if c4 == 2 {
		goto aV
	}
	au = as
	av = g
	aw = 1
	ax = at
aW:
	dd = m.G1
	de = m.G1
	if de == 2 {
		goto aX
	}
	a3 = 0
aY:
	if base.B2i32(dd == 0)|base.B2i32(a3 == 0) != 0 {
		goto aZ
	}
a0:
	dn = m.G1
	if dn == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dx = m.G1
	if dx == 1 {
		B = as
		C = at
		D = g
		E = a2
		F = 4
		goto a
	}
	goto i
aV:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	au = c9
	av = da
	aw = db
	ax = dc
	goto aW
a1:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a4
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = au
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ax
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	goto l
aX:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a3 = dk
	goto aY
aZ:
	a4 = 0
	m.StepsLeft = b - 1
	dl = Fn6990(m, au, av, aw, ax, 10, a4)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto a1
	}
	goto a0
Q:
	m.G0 = i + 16
	goto R
}
func Fn2689(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bn, bo, bp, bq, br, ah, bs, bt, bu, aE, e, aF, bv, bw, bx int32
	var by, bz, bA, bB, g, bC, bD, ai, c, I, bE, bF, bG, s, bH, aG int32
	var bI, aH, bJ, bK, aj, bL, t, bM, ak, bN, bO, bP, bQ, bR, u, bS int32
	var bT, bU, bV, bW, J, al, am, an, ao, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, aI, aJ, b5, b6, aK, b7, b8, b9, ca, cb, cc, cd, v, ce, cf int32
	var cg, aL, aM, ch, K, ci, cj, ap, ck, cl, cm, cn, co, aN, cp, cq int32
	var L, aO, cr, cs, ct, cu, cv, cw, cx, aP, cy, aQ, h, aR, cz, cA int32
	var cB, aS, cC, cD, aq, cE, aT, cF, cG, cH, cI, cJ, cK, cL, aU, cM int32
	var cN, cO, aV, cP, aW, cQ, cR, aX, N, O, cS, P, cT, cU, cV, cW int32
	var cX, Q, cY, cZ, c0, c1, d, aY, aZ, w, c2, c3, c4, c5, c6, c7 int32
	var c8, k, c9, da, a0, a1, R, ar, db, a2, as, dc, a3, dd, de, f int32
	var df, S, dg, T, a4, a5, x, at, dh, di, a6, dj, y, dk, dl, dm int32
	var U, V, dn, do, dp, a7, i, l, n, o, dq, dr, ds, W, dt, du int32
	var dv, a8, dw, z, A, B, C, D, dx, dy, dz, dA, dB, dC, X, dD int32
	var dE, dF, a9, dG, au, dH, av, Y, dI, Z, dJ, dK, dL, dM, dN, aw int32
	var dO, dP, dQ, E, ba, bb, dR, dS, dT, dU, dV, dW, dX, F, dY, dZ int32
	var bc, bd, j, be, G, d0, d1, d2, bf, d3, d4, ax, d5, aa, d6, H int32
	var d7, d8, bg, d9, ab, ea, bh, eb, ac, ec, ed, ee, ay, ef, az, eg int32
	var eh, ei, ad, ae, af, ej, ek, el, em, en, eo, aA, ep, eq, er, bi int32
	var es, aB, et, ag, eu, ev, ew, bj, ex, ey, bk, bl, bm, p, q, r int32
	var ez, eA, eB, eC, eD, eE, aC, eF, eG, eH int32
	aD = 0
	bn = m.G1
	if bn == 2 {
		goto l
	}
	aE = l0
	e = l1
	aF = aD
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	g = aD
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	c = aE
	I = aF
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	s = I
s:
	bH = m.G1
	if s != 0 {
		goto t
	}
	aG = 1
u:
	if aG != 0 {
		goto v
	}
	t = s
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	K = e
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
A:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aW = K
C:
	cQ = m.G1
	if cQ == 0 {
		goto D
	}
	aX = aW
E:
	N = aX
	O = t
F:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	au = N
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Y = au
J:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	aB = Y
L:
	et = m.G1
	if et == 0 {
		goto M
	}
	ag = aB
N:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
	bj = ag
P:
	ex = m.G1
	if ex == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aE = bs
	e = bu
	aF = bt
	goto m
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = r
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = q
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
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
	ai = bD - 160
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+148)) = e
	c = ai
	I = base.B2i32(e == 0)
	goto q
r:
	if I != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF&31 == 5 {
		N = e
		O = I
		goto F
	}
e:
	bG = *(*int32)(unsafe.Add(a, _consts[43]))
	s = bG
	goto s
t:
	aG = bH
	goto u
v:
	bI = m.G1
	aH = 0
	if base.B2i32(bI == aH)|base.B2i32(g == aH) != 0 {
		goto R
	}
	aj = s
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
U:
	t = aj
	goto w
R:
	m.StepsLeft = b - 1
	bJ = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		p = e
		q = s
		r = 0
		goto a
	}
	aj = bJ
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[43])) = aj
	goto U
x:
	ak = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	J = e
	al = t
	am = ak
	an = ak
	ao = e
W:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto X
	}
	aI = ak
Y:
	if base.B2i32(bX == 0)|base.B2i32(aI == 0) != 0 {
		goto Z
	}
	aK = J
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = 1
	ch = m.G1
	if ch == aM {
		p = e
		q = t
		r = aM
		goto a
	}
	K = aL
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
	J = bS
	al = bT
	am = bU
	an = bV
	ao = bW
	goto W
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aJ
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ao
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	aL = 0
	goto f
X:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto Y
Z:
	aJ = 0
	m.StepsLeft = b - 1
	b5 = Fn6990(m, J, al, am, an, ao, aJ)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aK = b5
	goto aa
ab:
	aL = aK
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto A
B:
	ap = 0
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	L = c
	aO = ap
ae:
	cr = m.G1
	if cr == 2 {
		goto af
	}
	aP = ap
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	h = aO
	aR = ap
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
ak:
	cB = m.G1
	aS = 0
	if base.B2i32(cB == aS)|base.B2i32(aP == aS) != 0 {
		goto al
	}
	aq = h
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
ao:
	aT = aq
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
		p = K
		q = t
		r = 2
		goto a
	}
	aW = aV
	goto C
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	L = cp
	aO = cq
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
	aU = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aV = 0
	goto g
af:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aP = cx
	goto ag
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	h = aQ
	aR = base.B2i32(aQ == 0)
	goto ai
aj:
	if aR != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if cA&31 == 5 {
		aT = h
		goto ap
	}
h:
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn4447(m, h, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ar
	}
	aq = cC
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	goto ao
aq:
	aV = aT
	goto g
D:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = cR
	goto E
G:
	P = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	d = N
	aY = P
	aZ = P
	w = P
at:
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	k = P
av:
	c9 = m.G1
	if c9 == 0 {
		goto aw
	}
	R = aY
	ar = aZ
ax:
	db = m.G1
	if R != 0 {
		goto ay
	}
	a2 = 1
az:
	as = 0
	dc = m.G1
	if base.B2i32(dc == as)|base.B2i32(k == as) != 0 {
		goto aA
	}
	a3 = as
aB:
	if a3 != 0 {
		goto aC
	}
	f = ar
aD:
	df = m.G1
	if df != 0 {
		goto aE
	}
	S = base.B2i32(f&-3 == 0)
aF:
	dg = m.G1
	if dg == 0 {
		goto aG
	}
	x = S
	at = w
aH:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 1) != 0 {
		goto aI
	}
	y = at
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	U = x
	V = f
aL:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 2) != 0 {
		goto aM
	}
	a7 = d
aN:
	i = a7
	l = U
	n = V
	o = y
c:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(k == 3) != 0 {
		goto aO
	}
	W = i
aP:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aQ
	}
	a8 = W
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
		p = N
		q = O
		r = 3
		goto a
	}
	au = a9
	goto H
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d = cY
	aY = cZ
	aZ = c1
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
	X = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a9 = 0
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
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = 127
	a1 = int32(uint32(da)>>22) & a0
	R = base.B2i32(a1 != a0)
	ar = a1
	goto ax
ay:
	a2 = db
	goto az
aA:
	a3 = a2
	goto aB
aC:
	m.StepsLeft = b - 1
	dd = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		z = d
		A = R
		B = ar
		C = w
		D = 0
		goto b
	}
	f = dd
	goto aD
aE:
	S = R
	goto aF
aG:
	if S != 0 {
		i = d
		l = S
		n = f
		o = w
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T == f {
		i = d
		l = T
		n = f
		o = w
		goto c
	}
	m.StepsLeft = b - 1
	a4 = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	a5 = base.B2i32(a4 == 0)
	if a4 == 0 {
		i = d
		l = T
		n = f
		o = a5
		goto c
	}
	x = T
	at = a5
	goto aH
aI:
	m.StepsLeft = b - 1
	di = Fn5896(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dj = m.G1
	if dj == a6 {
		z = d
		A = x
		B = f
		C = at
		D = a6
		goto b
	}
	y = di
	goto aJ
aK:
	if y != 0 {
		i = d
		l = x
		n = f
		o = y
		goto c
	}
	m.StepsLeft = b - 1
	dl = Fn1926(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dm = Fn1926(m, x)
	a = m.M
	b = m.StepsLeft
	U = dm
	V = dl
	goto aL
aM:
	m.StepsLeft = b - 1
	do = Fn5920(m, d, V, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = d
		A = U
		B = V
		C = y
		D = 2
		goto b
	}
	a7 = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dr = Fn2636(m, i)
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
	W = dr
	goto aP
aQ:
	m.StepsLeft = b - 1
	du = Fn5926(m, W)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		z = W
		A = l
		B = n
		C = o
		D = 4
		goto b
	}
	a8 = du
	goto aR
aS:
	a9 = a8
	goto i
I:
	av = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	Y = av
	goto J
K:
	Z = 0
	dJ = m.G1
	if dJ == 2 {
		goto aT
	}
	E = Y
	ba = Z
	bb = Z
aU:
	dR = m.G1
	if dR == 2 {
		goto aV
	}
	F = Z
aW:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
	j = ba
	be = Z
	G = bb
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
a0:
	d2 = m.G1
	bf = 0
	if base.B2i32(d2 == bf)|base.B2i32(F == bf) != 0 {
		goto a1
	}
	ax = j
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
a4:
	aa = ax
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
	ab = aa
a9:
	ea = m.G1
	if ea == 0 {
		goto ba
	}
	ac = ab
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
	ay = ac
bf:
	ef = m.G1
	if ef == 0 {
		goto bg
	}
	az = ay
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
		p = Y
		q = O
		r = 4
		goto a
	}
	aB = bi
	goto L
aT:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	dP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	E = dO
	ba = dP
	bb = dQ
	goto aU
d:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = af
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ad
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bi = 0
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
	bc = dZ - 16
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	j = bd
	be = base.B2i32(bd == 0)
	G = bc
	goto aY
aZ:
	if be != 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d1&31 == 5 {
		aa = j
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn4447(m, j, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ad = E
		ae = j
		af = 0
		goto d
	}
	ax = d3
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	goto a4
a6:
	H = E
	goto a7
a8:
	m.StepsLeft = b - 1
	d8 = Fn5968(m, aa, H)
	a = m.M
	b = m.StepsLeft
	bg = 1
	d9 = m.G1
	if d9 == bg {
		ad = H
		ae = aa
		af = bg
		goto d
	}
	ab = d8
	goto a9
ba:
	if ab != 0 {
		ay = ab
		goto bf
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eb != 0 {
		az = bh
		goto bh
	}
	ac = bh
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ad = H
		ae = ac
		af = 2
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.G0 = G + 16
	bi = ay
	goto j
bi:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		ad = H
		ae = az
		af = 3
		goto d
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	ag = c + 152
	goto N
O:
	m.StepsLeft = b - 1
	ev = Fn6445(m, 1816, ag, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ag
		q = O
		r = 5
		goto a
	}
	bj = ev
	goto P
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 160
	if ey&61440 == 40960 {
		goto bl
	}
	bk = 0
bm:
	bl = 0
	if bl <= bj {
		goto bn
	}
	bm = bl
bo:
	m.StepsLeft = b
	return bm
bl:
	bk = 6
	goto bm
bn:
	bm = bk
	goto bo
}
func Fn2845(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, c, z, A int32
	var B, C, D, af, ag, ah, ai, aj, ak, al, E, am, an, F, G, q int32
	var j, k, ao, r, H, s, I, ap, l, aq, n, ar, as, J, at, au int32
	var av, aw, K, ax, L, ay, o, t, az, aA, p, aB, N, u, d, v int32
	var w, aC, O, aD, aE, x, aF, i, P, y, aG, aH, Q, R, S, b int32
	var aI, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR int32
	var T int64
	f = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	c = l0
	z = f
	A = f
	B = f
	C = f
	D = f
d:
	af = m.G1
	if af == 2 {
		goto e
	}
	E = f
f:
	am = m.G1
	if am == 0 {
		goto g
	}
	q = z
	j = A
	k = B
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	u = q
	d = j
	v = C
	w = D
j:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(E == O) != 0 {
		goto k
	}
	x = u
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	S = d
n:
	b = S
a:
	aI = m.G1
	if aI == 0 {
		goto o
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
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = Z
	z = aa
	A = ab
	B = ae
	C = ac
	D = ad
	goto d
p:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = e
	return 0
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	E = al
	goto f
g:
	an = m.G0
	F = an - 16
	m.G0 = F
	G = 0
	q = base.B2i32(c == G)
	j = G
	k = F
	goto h
i:
	if q != 0 {
		b = j
		goto a
	}
	if c&3 != 0 {
		b = j
		goto a
	}
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[36]))
	if H == r {
		goto q
	}
	l = H
r:
	if l != 0 {
		goto s
	}
t:
	n = l
b:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if ar == 1 {
		goto u
	}
v:
	if n == 0 {
		goto w
	}
	K = n + 328
x:
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax
y:
	o = L
z:
	t = 0
	az = *(*int32)(unsafe.Add(a, uint32(o+536)))
	if uint32(c) < uint32(az) {
		b = t
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o+540)))
	if uint32(aA) < uint32(c) {
		b = t
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+524)))
	if p != 0 {
		goto A
	}
	N = 0
B:
	u = p
	d = t
	v = N
	w = p + 8
	goto j
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l+328)))
	o = ay
	goto z
q:
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	if s == 0 {
		n = r
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if I == 0 {
		n = r
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+12)))
	l = ap
	goto r
s:
	aq = *(*int32)(unsafe.Add(a, _consts[46]))
	if aq == 0 {
		goto C
	}
	goto t
u:
	as = *(*int32)(unsafe.Add(a, _consts[47]))
	J = as + 616
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if at != 0 {
		K = J
		goto x
	}
	goto v
w:
	au = *(*int32)(unsafe.Add(a, _consts[47]))
	av = *(*int32)(unsafe.Add(a, uint32(au+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+328)))
	L = aw
	goto y
A:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	N = aB
	goto B
k:
	m.StepsLeft = e - 1
	aD = Fn8183(m, c, w, v, 4, 1840)
	a = m.M
	e = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto p
	}
	x = aD
	goto l
m:
	if x == 0 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if i == 0 {
		b = d
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i+18))))
	if P == 0 {
		b = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(c) < uint32(y) {
		b = d
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(i+16))))
	if uint32(y+P*aG) <= uint32(c) {
		b = d
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(i+8)))
	if uint64(T) <= uint64(T*base.I64_extend_i32_u(c-y)&281474976710655) {
		b = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aH & 31
	if int32(1)<<(uint(Q)%32)&1610612737 != 0 {
		goto D
	}
	R = 0
E:
	if R != 0 {
		b = d
		goto a
	}
	S = 1
	goto n
D:
	R = base.B2i32(uint32(Q) <= 30)
	goto E
o:
	m.G0 = k + 16
	m.StepsLeft = e
	return b
}
func Fn2875(m *base.Module, l0 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	j = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if aQ == 0 {
		goto O
	}
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, _consts[47]))
	X = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if aT != 0 {
		Y = X
		goto L
	}
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn2864(m, H, i)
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
func Fn2918(m *base.Module, l0 int32) {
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
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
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
	T = *(*int32)(unsafe.Add(a, _consts[47]))
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	if U != 0 {
		p = U
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	if ac != 0 {
		B = ac
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn7437(m, C, r, o)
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
	by = 18648352
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bz + 1
	D = *(*int32)(unsafe.Add(a, _consts[47]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[36]))
	if ao == 0 {
		goto Q
	}
	g = ao
R:
	if g == 0 {
		h = g
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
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
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	G = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bG = *(*int32)(unsafe.Add(a, _consts[47]))
	aq = bG + 616
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bH != 0 {
		ar = aq
		goto W
	}
	goto U
V:
	bI = *(*int32)(unsafe.Add(a, _consts[47]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+328)))
	as = bK
	goto X
x:
	m.StepsLeft = b - 1
	Fn2919(m, I, u)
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
	bP = 18648352
	bQ = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bQ - 1
	goto b
A:
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	if bS == 0 {
		goto Y
	}
Z:
	m.G0 = c + 16
	goto B
Y:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn2989(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, _consts[36]))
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
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	l = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aY = *(*int32)(unsafe.Add(a, _consts[46]))
	if aY == 0 {
		goto M
	}
	goto F
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = a0 + 616
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a1 != 0 {
		ae = ad
		goto J
	}
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	bn = *(*int32)(unsafe.Add(a, _consts[49]))
	v = bn
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn2815(m, v, 8, 40)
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
	bE = Fn6292(m, 16838243, 22)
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
	bH = Fn6298(m, p)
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
	bK = Fn3127(m, d, q, w)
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
	bN = Fn6292(m, 16828437, 14)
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
	bR = Fn6298(m, f)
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
	y = 16791549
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
	S = Fn8202(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca
	cb = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(cb)
	z = c + 4
	g = c
	T = S
	goto ai
aj:
	m.StepsLeft = b - 1
	cd = Fn5883(m, z)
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
	ch = Fn5867(m, 18654384, A, V)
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
	cv = Fn3127(m, d, x, X)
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
func Fn3021(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, c, v, w, x, y, z, A, B, C, D, aj, ak, al, am, an int32
	var ao, ap, E, aq, i, j, k, l, o, p, q, F, G, ar, as, r int32
	var at, g, H, I, J, au, av, aw, ax, K, ay, L, h, N, az, O int32
	var s, n, aA, P, aB, aC, aD, Q, aE, t, u, R, S, aF, aG, T int32
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, aP int32
	d = 0
	U = m.G1
	if U == 2 {
		goto a
	}
	c = l0
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
b:
	aj = m.G1
	if aj == 2 {
		goto c
	}
	E = d
d:
	aq = m.G1
	if aq == 0 {
		goto e
	}
	i = x
	j = y
	k = z
	l = A
	o = B
	p = C
	q = D
f:
	F = v
	G = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = m.G1
	if ar == 0 {
		goto h
	}
	r = F
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	s = r
	n = G
k:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(E == P) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		F = s
		G = n
		goto g
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
a:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 40
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	af = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Z
	v = ai
	w = aa
	x = ab
	y = ac
	z = ad
	A = ae
	B = ah
	C = af
	D = ag
	goto b
q:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = o
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 40
	m.StepsLeft = b
	return
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	E = ap
	goto d
e:
	i = c + 488
	j = c + 480
	k = c + 484
	l = c + 496
	o = c + 780
	p = c + 776
	q = c + 492
	goto f
h:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	r = as
	goto i
j:
	g = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == 1 {
		goto s
	}
	K = H - 1
	ay = *(*int32)(unsafe.Add(a, uint32(K<<2+g)))
	L = g
	h = ay
	N = K
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if h == 10 {
		g = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = int32(uint32(az)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(O)
	s = O
	n = h
	goto k
s:
	I = g + 2000
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	L = J
	h = av
	N = ax
	goto t
l:
	m.StepsLeft = b - 1
	Fn2945(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto q
	}
	goto m
o:
	Q = c + 500
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = c + 496
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(u)>>1)) < uint32(aE) {
		goto u
	}
	T = u
v:
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = u - 1
	R = c + 484
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(S+2000)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	m.StepsLeft = b - 1
	Fn8210(m, S)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	T = aG
	goto v
}
func Fn3026(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, aB, aC, aD, aE, aF, g, aG, aH, aI, b, I, J, aJ, aK, aL int32
	var aM, aN, aO, aP, t, aQ, aR, K, aS, k, e, aT, u, aU, L, N int32
	var v, aV, O, aW, aX, aY, aZ, a0, P, a1, c, a2, a3, a4, a5, a6 int32
	var a7, a8, Q, a9, R, ba, bb, S, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, T, bn, bo, bp, l, bq, n, br, bs, bt, U, V, o int32
	var bu, w, W, X, bv, bw, x, bx, Y, by, y, bz, Z, bA, bB, aa int32
	var bC, ab, bD, ac, ad, bE, bF, bG, bH, bI, bJ, h, bK, bL, bM int32
	var ae, bN, bO, z, A, af, ag, f, i, bP, B, bQ, C, ah, ai, aj int64
	var p, q, D, bR, ak, al, am, j, r, an, ao, ap, aq, E, ar, bS int64
	var F, bT, G, bU, as, at, au, H, av, aw, ax, ay, az, aA int64
	s = 0
	ae = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	b = l0
	I = s
	J = s
	z = ae
	A = ae
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	t = s
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	k = I
	e = J
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	u = k
	f = z
	i = A
l:
	aU = m.G1
	if aU|u == 0 {
		goto m
	}
	v = u
n:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(t == O) != 0 {
		goto o
	}
	n = v
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	V = n
	al = f
	am = i
r:
	o = V
	j = al
	r = am
b:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	W = o
	ap = j
	aq = r
t:
	X = W
	E = ap
	ar = aq
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	x = X
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	y = x
	F = ar
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	G = E
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
c:
	bD = m.G1
	if bD == 0 {
		goto C
	}
D:
	m.StepsLeft = d
	return
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aG
	I = aI
	J = aH
	z = bN
	A = bO
	goto f
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ad
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = d
	return
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	t = aP
	goto h
i:
	aR = m.G0
	K = aR - 32
	m.G0 = K
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	k = base.B2i32(aS&64 == 0)
	e = K
	goto j
k:
	if k != 0 {
		X = k
		E = z
		ar = A
		goto u
	}
	af = 0
	ag = *(*int64)(unsafe.Add(a, uint32(b+752)))
	u = base.B2i32(af < ag)
	f = af
	i = ag
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(b+760)))
	N = base.B2i32(L <= 0)
	if L <= 0 {
		o = N
		j = f
		r = i
		goto b
	}
	v = N
	goto n
o:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	c = e
	B = 0
F:
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	Q = 0
H:
	a9 = m.G1
	if a9 != 0 {
		goto I
	}
	R = 0
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
L:
	bb = m.G1
	S = 0
	if base.B2i32(bb == S)|base.B2i32(Q == S) != 0 {
		goto M
	}
	C = B
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bq = m.G1
	if bq == 1 {
		ac = v
		az = f
		aA = i
		ad = 0
		goto d
	}
	n = l
	goto p
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	bP = *(*int64)(unsafe.Add(a, uint32(P)+4))
	c = a1
	B = bP
	goto F
T:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = B
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	l = 0
	goto a
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	Q = a8
	goto H
I:
	R = 1
	goto J
K:
	switch R {
	case 0:
	case 1:
		goto P
	default:
		goto R
	}
	goto L
M:
	m.StepsLeft = d - 1
	bQ = Fn8025(m)
	a = m.M
	d = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto T
	}
	C = bQ
	goto N
O:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	ai = 1000000000
	aj = base.I64_div_u_s(C, ai)
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	be = base.I32_div_u_s(base.I32_wrap_i64(C-aj*ai), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(be)
	l = 0
	goto a
Q:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	l = 0
	goto a
S:
	*(*int32)(unsafe.Add(a, _consts[50])) = 28
	l = -1
	goto a
q:
	if n != 0 {
		o = n
		j = f
		r = i
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	D = *(*int64)(unsafe.Add(a, uint32(b+752)))
	bs = base.B2i32(q < D)
	if q < D {
		o = bs
		j = f
		r = q
		goto b
	}
	bR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b+760)))
	U = base.I32_wrap_i64(bR)*1000 - bt
	ak = base.I64_extend_i32_s(U)
	V = U
	al = (q-D)*1000000000 + ak
	am = ak
	goto r
s:
	w = b + 744
	an = *(*int64)(unsafe.Add(a, uint32(w)))
	ao = an + j
	*(*int64)(unsafe.Add(a, uint32(w))) = ao
	W = w
	ap = ao
	aq = an
	goto t
v:
	bw = *(*int32)(unsafe.Add(a, uint32(b+560)))
	x = base.B2i32(bw == 0)
	goto w
x:
	if x != 0 {
		goto c
	}
	Y = b + 572
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if by == 0 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b+704)))
	y = Y
	F = bS
	goto y
z:
	m.StepsLeft = d - 1
	bT = Fn6406(m)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bA = m.G1
	if bA == Z {
		ac = y
		az = E
		aA = F
		ad = Z
		goto d
	}
	G = bT
	goto A
B:
	aa = b + 664
	bU = *(*int64)(unsafe.Add(a, uint32(aa)))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = as
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = bC + 72
	at = *(*int64)(unsafe.Add(a, uint32(ab)))
	au = G - F
	if uint64(G) < uint64(au) {
		goto U
	}
	H = au
V:
	av = H - bU
	if uint64(av) <= uint64(H) {
		goto W
	}
	aw = 0
X:
	ax = at + aw
	if uint64(ax) < uint64(at) {
		goto Y
	}
	ay = ax
Z:
	*(*int64)(unsafe.Add(a, uint32(ab))) = ay
	goto c
U:
	H = as
	goto V
W:
	aw = av
	goto X
Y:
	ay = -1
	goto Z
C:
	m.G0 = e + 32
	goto D
}
func Fn3069(m *base.Module, l0 int32, l1 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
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
		P = 16903930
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
	b = 16825688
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
		T = 16903930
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
	c = 16825688
b:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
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
	aG = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[53])))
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
	O = 16911187
aB:
	b = O
	goto a
W:
	b = 16904763
	goto a
X:
	b = 16910090
	goto a
V:
	b = 16894462
	goto a
U:
	b = 16897944
	goto a
T:
	b = 16902827
	goto a
S:
	b = 16899945
	goto a
R:
	b = 16900127
	goto a
Q:
	b = 16903633
	goto a
P:
	b = 16903338
	goto a
O:
	b = 16900328
	goto a
N:
	b = 16900966
	goto a
M:
	b = 16891335
	goto a
L:
	b = 16901692
	goto a
J:
	b = 16904471
	goto a
I:
	b = 16899954
	goto a
H:
	b = 16893795
	goto a
G:
	b = 16901660
	goto a
F:
	b = 16891077
	goto a
E:
	b = 16897654
	goto a
D:
	b = 16902059
	goto a
C:
	b = 16893873
	goto a
B:
	b = 16904394
	goto a
A:
	b = 16894406
	goto a
z:
	b = 16893857
	goto a
az:
	b = 16911187
	goto a
aA:
	O = N
	goto aB
g:
	c = T
	goto b
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[53])))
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
	S = 16911187
aF:
	c = S
	goto b
aw:
	c = 16904763
	goto b
ax:
	c = 16910090
	goto b
av:
	c = 16894462
	goto b
au:
	c = 16897944
	goto b
at:
	c = 16902827
	goto b
as:
	c = 16899945
	goto b
ar:
	c = 16900127
	goto b
aq:
	c = 16903633
	goto b
ap:
	c = 16903338
	goto b
ao:
	c = 16900328
	goto b
an:
	c = 16900966
	goto b
am:
	c = 16891335
	goto b
al:
	c = 16901692
	goto b
aj:
	c = 16904471
	goto b
ai:
	c = 16899954
	goto b
ah:
	c = 16893795
	goto b
ag:
	c = 16901660
	goto b
af:
	c = 16891077
	goto b
ae:
	c = 16897654
	goto b
ad:
	c = 16902059
	goto b
ac:
	c = 16893873
	goto b
ab:
	c = 16904394
	goto b
aa:
	c = 16894406
	goto b
Z:
	c = 16893857
	goto b
aD:
	c = 16911187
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
	v = 16963192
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
	a5 = Fn8028(m, u, v, l)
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
func Fn3245(m *base.Module, l0 int32, l1 int32) int32 {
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
	cJ = Fn4447(m, k, 5, 16845851, 3377)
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
	o = 16861111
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
	dk = Fn1921(m, c)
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
	dp = Fn1916(m, p)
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
	au = Fn8192(m, bc, 0, ds)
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
	du = Fn5971(m, c)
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
	Fn2345(m, J, 16808520, K)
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
	Fn2345(m, az, 16852090, e)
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
	d9 = Fn1965(m)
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
	ec = *(*int32)(unsafe.Add(a, _consts[24]))
	if ec <= bl {
		aE = 0
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bl<<4)+uint32(_consts[25])))
	aE = ed
j:
	bn = aE
	goto i
F:
	ep = *(*int32)(unsafe.Add(a, _consts[36]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	bt = *(*int32)(unsafe.Add(a, _consts[36]))
	if bt != 0 {
		V = bt
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[36]))
	if bB != 0 {
		aG = bB
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn7437(m, aH, X, U)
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
	Fn8079(m)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		goto bm
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	bH = Fn8196(m, n, 61)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[54]))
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
	fl = Fn8204(m, n, aK, aI)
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
	Fn2345(m, ad, 16831967, bN)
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
	fW = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	fX = Fn8202(m, C)
	a = m.M
	b = m.StepsLeft
	fY = *(*int32)(unsafe.Add(a, _consts[30]))
	aR = fX
	aS = fY
	aT = fW
	goto bF
bG:
	m.StepsLeft = b - 1
	f0 = Fn5881(m, aT, C, aR, aS)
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
	ge = *(*int32)(unsafe.Add(a, _consts[36]))
	if ge == 0 {
		goto bJ
	}
bK:
	ah = 2
	goto R
bJ:
	ag = *(*int32)(unsafe.Add(a, _consts[47]))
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
	gk = Fn3158(m, af, l)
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
	gI = Fn1416(m, 2, am)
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
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, H, d, Z int32
	var aa, e, f, aF, aG, aH, aI, aJ, aK, aL, k, aM, l, n, aN, aO int32
	var g, aP, ab, I, aQ, aR, aS, aT, aU, o, aV, aW, aX, aY, aZ, J int32
	var K, t, ac, ad, a0, a1, a2, a3, a4, a5, a6, ae, a7, a8, L, af int32
	var a9, ba, bb, N, O, bc, ag, bd, be, ah, bf, bg, bh, bi, bj, bk int32
	var bl, p, bm, bn, bo, ai, bp, c, bq, br, aj, ak, P, u, v, bs int32
	var w, Q, R, bt, al, bu, bv, am, bw, an, bx, S, T, U, V, W int32
	var by, bz, q, bA, ao, bB, bC, bD, X, bE, r, bF, bG, ap, aq, ar int32
	var Y, as, at, bH, x, y, s, z, A, bI, bJ, bK, B, C, D, E int32
	var F, G, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	j = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	H = l0
	d = l1
	Z = j
	aa = j
	e = j
	f = j
e:
	aF = m.G1
	if aF == 2 {
		goto f
	}
	k = j
g:
	aM = m.G1
	if aM == 0 {
		goto h
	}
	l = Z
	n = aa
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	g = l
k:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(k == ab) != 0 {
		goto l
	}
	c = n
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	P = g
	u = e
	v = f
o:
	bs = m.G1
	if bs == 0 {
		goto p
	}
	R = P
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	am = R
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
	T = am
	U = c
	V = u
	W = v
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	q = d
y:
	bA = m.G1
	if q != 0 {
		goto z
	}
	ao = 1
A:
	if ao != 0 {
		goto B
	}
	r = q
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	ap = U
E:
	aq = r
	ar = T
	Y = ap
	as = V
	at = W
F:
	bH = m.G1
	if bH == 0 {
		goto G
	}
	x = aq
	y = ar
	s = Y
	z = as
	A = at
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = az
	d = aE
	Z = aA
	aa = aB
	e = aC
	f = aD
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = G
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return 0
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto g
h:
	l = d + 1
	n = 2
	goto i
j:
	switch l {
	case 0:
		T = l
		U = n
		V = e
		W = f
		goto w
	case 1:
		aq = d
		ar = l
		Y = n
		as = e
		at = f
		goto F
	default:
	}
	aO = *(*int32)(unsafe.Add(a, _consts[55]))
	g = aO
	goto k
l:
	I = 0
	aQ = m.G1
	if aQ == 2 {
		goto K
	}
	J = g
	K = 8
	t = 17891756
	ac = I
	ad = I
L:
	a0 = m.G1
	if a0 == 2 {
		goto M
	}
	ae = I
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	N = ac
	O = ad
P:
	bc = m.G1
	ag = 0
	if base.B2i32(bc == ag)|base.B2i32(ae == ag) != 0 {
		goto Q
	}
	ah = t
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bp = m.G1
	if bp == 1 {
		B = d
		C = g
		D = n
		E = e
		F = f
		G = 0
		goto a
	}
	c = ai
	goto m
K:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	J = aV
	K = aW
	t = aX
	ac = aZ
	ad = aY
	goto L
T:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = N
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ai = 0
	goto c
M:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ae = a6
	goto N
O:
	a8 = m.G0
	L = a8 - 16
	m.G0 = L
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	a9 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+328)))
	N = bb
	O = L
	goto P
Q:
	m.StepsLeft = b - 1
	bd = Fn2826(m, N, J, K, t)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto T
	}
	ah = bd
	goto R
S:
	m.G0 = O + 16
	ai = ah
	goto c
n:
	if c == 0 {
		x = d
		y = g
		s = c
		z = e
		A = f
		goto b
	}
	if c&3 != 0 {
		x = d
		y = g
		s = c
		z = e
		A = f
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		x = d
		y = g
		s = c
		z = e
		A = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	P = ak
	u = aj
	v = ak
	goto o
p:
	w = P
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17891756 {
		am = w
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if Q != 0 {
		w = Q
		goto U
	}
	R = Q
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, v, 17891756)
	a = m.M
	b = m.StepsLeft
	al = 1
	bu = m.G1
	if bu == al {
		B = d
		C = R
		D = c
		E = u
		F = v
		G = al
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = c + 20
	if u&1 == 0 {
		goto V
	}
	S = an
W:
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	*(*int32)(unsafe.Add(a, uint32(S+4))) = d
	m.StepsLeft = b
	return c
V:
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	S = bx
	goto W
x:
	bz = *(*int32)(unsafe.Add(a, _consts[56]))
	q = bz
	goto y
z:
	ao = bA
	goto A
B:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	X = q
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
aa:
	r = X
	goto C
X:
	m.StepsLeft = b - 1
	bC = Fn6292(m, 16892641, 25)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		B = q
		C = T
		D = U
		E = V
		F = W
		G = 2
		goto a
	}
	X = bC
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[56])) = X
	goto aa
D:
	if r&1 == 0 {
		m.StepsLeft = b - 1
		bG = Fn6298(m, r)
		a = m.M
		b = m.StepsLeft
		ap = bG
		goto E
	}
	m.StepsLeft = b
	return r<<8 | 14
G:
	m.StepsLeft = b
	return Y
H:
	m.StepsLeft = b - 1
	Fn2372(m, s, 16866328)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		B = x
		C = y
		D = s
		E = z
		F = A
		G = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3390(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ay, az, aA, aB, aC, q, aD, aE, aF, aG, d, X, Y, f, aH int32
	var aI, aJ, aK, aL, aM, aN, g, aO, aP, Z, r, n, aQ, aa, ab, ac int32
	var F, s, ad, G, t, aR, ae, H, aS, aT, aU, aV, aW, af, aX, aY int32
	var ag, ah, aZ, a0, a1, a2, a3, a4, a5, ai, a6, a7, I, aj, J, K int32
	var a8, ak, a9, ba, bb, bc, bd, be, bf, bg, al, bh, bi, bj, bk, bl int32
	var bm, u, bn, am, bo, bp, c, v, bq, br, w, bs, L, bt, bu, bv int32
	var bw, bx, x, by, bz, bA, bB, y, N, O, P, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, an, ao, bK, bL, ap, bM, bN, bO, bP, bQ, bR, bS, z int32
	var bT, bU, bV, aq, bW, e, bX, h, bY, bZ, b0, ar, o, A, b1, as int32
	var Q, b2, at, R, S, B, b3, b4, b5, T, C, b6, b7, b8, au, D int32
	var U, V, b9, av, aw, ax, ca, cb, W, cc, cd, ce, i, j, k, l int32
	var cf, cg, ch, ci, cj, ck, E, cl, cm, cn int32
	p = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	d = l0
	X = p
	Y = p
	f = p
i:
	aH = m.G1
	if aH == 2 {
		goto j
	}
	g = p
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	r = X
	n = Y
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	G = d
	t = r
o:
	aR = m.G1
	ae = 0
	if base.B2i32(aR == ae)|base.B2i32(g == ae) != 0 {
		goto p
	}
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	u = G
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	c = u
	v = t
c:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	w = v
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	e = w
z:
	bX = m.G1
	if bX != 0 {
		goto A
	}
	h = base.B2i32(e == 10)
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	S = c
	B = e
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	b5 = m.G1
	if b5 == 0 {
		goto G
	}
	T = S
	C = B
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	au = T
J:
	D = au
	U = C
	V = h
d:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	av = D
	aw = U
	ax = V
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	W = av
N:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	ce = m.G1
	if ce == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aD
	X = aG
	Y = aE
	f = aF
	goto i
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = l
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	m.StepsLeft = b
	return 0
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	g = aN
	goto k
l:
	aP = m.G0
	Z = aP - 16
	m.G0 = Z
	r = base.B2i32(d == 0)
	n = Z
	goto m
n:
	if r != 0 {
		c = d
		v = r
		goto c
	}
	aa = d & 3
	if aa != 0 {
		c = d
		v = aa
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = base.B2i32(ab&31 != 11)
	if ab&31 != 11 {
		c = d
		v = ac
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if F == 0 {
		av = F
		aw = ac
		ax = f
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ad = base.B2i32(0 <= s)
	if 0 <= s {
		D = s
		U = ad
		V = f
		goto d
	}
	G = s
	t = ad
	goto o
p:
	H = 0
	aS = m.G1
	if aS == 2 {
		goto R
	}
	ag = H
	ah = H
S:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	ai = H
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
	J = ag
	K = ah
W:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(ai == ak) != 0 {
		goto X
	}
Y:
	ba = m.G1
	if ba == 0 {
		goto Z
	}
e:
	bk = m.G1
	if bk == 1 {
		i = G
		j = t
		k = f
		l = 0
		goto a
	}
	goto q
R:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = aY
	ah = aX
	goto S
aa:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	goto e
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ai = a5
	goto U
V:
	a7 = m.G0
	I = a7 - 16
	m.G0 = I
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	J = aj
	K = I
	goto W
X:
	m.StepsLeft = b - 1
	Fn6440(m, J)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto aa
	}
	goto Y
Z:
	m.G0 = K + 16
	goto e
r:
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	u = bm
	goto s
t:
	m.StepsLeft = b - 1
	Fn2345(m, u, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bo = m.G1
	if bo == am {
		i = u
		j = t
		k = f
		l = am
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	br = *(*int32)(unsafe.Add(a, _consts[57]))
	w = br
	goto x
y:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	y = c
	N = w
	O = L
	P = L
ac:
	bC = m.G1
	bD = m.G1
	if bD == 2 {
		goto ad
	}
	an = L
ae:
	if base.B2i32(bC == 0)|base.B2i32(an == 0) != 0 {
		goto af
	}
	ap = y
ag:
	bM = m.G1
	if bM == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		i = c
		j = w
		k = f
		l = 2
		goto a
	}
	e = aq
	goto z
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = by
	N = bz
	O = bA
	P = bB
	goto ac
ai:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ao
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	aq = 0
	goto f
ad:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	an = bJ
	goto ae
af:
	ao = 0
	m.StepsLeft = b - 1
	bK = Fn6990(m, y, N, O, P, 10, ao)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto ai
	}
	ap = bK
	goto ag
ah:
	aq = ap
	goto f
A:
	h = f
	goto B
C:
	if h == 0 {
		goto aj
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	o = c + 4
b:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A == 0 {
		goto ak
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if b1&8220 != 0 {
		goto al
	}
	at = A
am:
	R = at
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	S = R
	B = b0
	goto D
aj:
	bZ = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		T = bZ
		C = e
		goto H
	}
	D = e >> 1
	U = e
	V = h
	goto d
g:
	switch c {
	case 0:
		o = 18652948
		goto b
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if c&1 != 0 {
		goto aq
	}
	ar = 18654428
ar:
	o = ar
	goto b
ap:
	o = 18652944
	goto b
ao:
	o = 18652940
	goto b
aq:
	ar = 18652876
	goto ar
ak:
	R = 0
	goto an
al:
	as = A
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(as+20)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if b2&8220 != 0 {
		as = Q
		goto as
	}
	at = Q
	goto am
E:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16832503, n)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		i = S
		j = B
		k = h
		l = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	b7 = Fn4254(m, C)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = T
		j = C
		k = h
		l = 4
		goto a
	}
	au = b7
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return D
M:
	cb = *(*int32)(unsafe.Add(a, _consts[6]))
	W = cb
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		i = W
		j = aw
		k = ax
		l = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ak, al, am, an, ao, e, ap, aq, ar, as, at, au, av, aw, ax int32
	var c, k, l, J, K, L, N, O, P, ay, az, aA, aB, aC, aD, aE int32
	var h, aF, Q, i, j, u, v, w, R, aG, aH, n, d, aI, S, T int32
	var x, aJ, U, aK, aL, o, aM, V, W, X, aN, Y, aO, aP, aQ, aR int32
	var y, aS, p, aT, aU, Z, aV, z, aW, A, aX, aa, aY, ab, ac, B int32
	var aZ, C, D, a0, E, a1, a2, a3, a4, a5, ad, a6, a7, ae, af, a8 int32
	var a9, ba, bb, bc, bd, be, ag, bf, bg, F, ah, G, H, bh, ai, bi int32
	var bj, bk, bl, bm, bn, bo, bp, aj, bq, br, bs, bt, bu, bv, I, bw int32
	var bx, by, q, r, s, t, bz, bA, bB, bC, bD, bE, f, bF, bG, bH int32
	g = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	c = l0
	k = l1
	l = l2
	J = g
	K = g
	L = g
	N = g
	O = g
	P = g
d:
	ay = m.G1
	if ay == 2 {
		goto e
	}
	h = g
f:
	aF = m.G1
	if aF == 0 {
		goto g
	}
	Q = J
	i = L
	j = N
	u = O
	v = P
h:
	w = Q
	R = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto j
	}
	n = w
	d = R
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	x = n
m:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	o = x
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	W = o
q:
	X = W
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	p = X
t:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	z = p
v:
	aW = m.G1
	if base.B2i32(aW == 0)&base.B2i32(z <= -2) != 0 {
		goto w
	}
	aa = z
x:
	aY = m.G1
	if aY != 0 {
		goto y
	}
	ab = d + 1
z:
	ac = aa
	B = ab
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	C = ac
	D = B
C:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
	I = c
G:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	by = m.G1
	if by == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 36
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
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ap
	k = ax
	l = aq
	J = ar
	K = as
	L = at
	N = au
	O = av
	P = aw
	goto d
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = t
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 36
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
	h = aE
	goto f
g:
	Q = 0
	i = c + 56
	j = c + 52
	u = c + 8
	v = c + 48
	goto h
j:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	n = aH
	d = w
	goto k
l:
	if n != 0 {
		X = n
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = base.B2i32(S < 0)
	if S < 0 {
		C = T
		D = d
		goto C
	}
	x = T
	goto m
n:
	m.StepsLeft = b - 1
	aK = Fn3386(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		q = c
		r = x
		s = d
		t = 0
		goto a
	}
	o = aK
	goto o
p:
	V = base.B2i32(o < 0)
	if o < 0 {
		ac = V
		B = d
		goto A
	}
	W = V
	goto q
s:
	Y = l + d
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + y
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS - y
	p = Y + y
	goto t
u:
	m.StepsLeft = b - 1
	aU = Fn1960(m, l, p, k)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aV = m.G1
	if aV == Z {
		q = c
		r = p
		s = d
		t = Z
		goto a
	}
	z = aU
	goto v
w:
	A = d + 1
	aX = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A < aX {
		w = A
		R = d
		goto i
	}
	aa = A
	goto x
y:
	ab = d
	goto z
B:
	m.StepsLeft = b
	return B
D:
	E = 0
	a1 = m.G1
	if a1 == 2 {
		goto K
	}
	ae = E
	af = E
L:
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	ag = E
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	G = ae
	H = af
P:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(ag == ai) != 0 {
		goto Q
	}
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
b:
	bt = m.G1
	if bt == 1 {
		q = c
		r = C
		s = D
		t = 2
		goto a
	}
	goto E
K:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = a7
	af = a6
	goto L
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = G
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	goto b
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = be
	goto N
O:
	bg = m.G0
	F = bg - 16
	m.G0 = F
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ah
	G = ah
	H = F
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6440(m, G)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto R
S:
	m.G0 = H + 16
	goto b
F:
	bv = *(*int32)(unsafe.Add(a, _consts[6]))
	I = bv
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, I, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = I
		r = C
		s = D
		t = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3414(m *base.Module, l0 int32) {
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
	Fn2967(m, cj)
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
	Fn6694(m, Y)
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
	Fn2967(m, cu)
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
	Fn2967(m, cx)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn2967(m, cy)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, d)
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
	Fn2967(m, c7)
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
	Fn6694(m, ae)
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
	Fn2967(m, di)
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
	Fn2967(m, dl)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn2967(m, dm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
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
	dA = *(*int32)(unsafe.Add(a, _consts[30]))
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
	Fn2967(m, dX)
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
	Fn6694(m, ak)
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
	Fn2967(m, d8)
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
	Fn2967(m, eb)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(f+48)))
	m.StepsLeft = b - 1
	Fn2967(m, ec)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, f)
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
	Fn2967(m, bo)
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
	Fn2967(m, eL)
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
	Fn6694(m, at)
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
	Fn2967(m, eW)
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
	Fn2967(m, eZ)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	m.StepsLeft = b - 1
	Fn2967(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, g)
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
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = 16890490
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
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	J = a8
	goto O
P:
	Z = 0
	m.StepsLeft = b - 1
	ba = Fn5906(m, J, s, I, Z)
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
	bp = Fn3431(m, N, t, r)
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
	bL = Fn4449(m, d, 7, 16780924, 3361)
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
	b5 = Fn3431(m, ar, x, r)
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
func Fn3454(m *base.Module, l0 int32, l1 int32) {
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
		f = 18649508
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
	aV = 18649512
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
	Fn2345(m, w, 16831967, av)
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
	bW = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	bX = Fn8202(m, o)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[30]))
	R = bX
	S = bY
	T = bW
	goto af
ag:
	m.StepsLeft = b - 1
	b0 = Fn5881(m, T, o, R, S)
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
		f = 18649496
		goto b
	}
	aF = base.B2i32(c != 26)
	if aF == 0 {
		B = aF
		f = 18649500
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[58]))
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
	cx = Fn2446(m, z, W)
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
	Fn1783(m, A, Z)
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
	Fn2474(m, A)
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
	dz = Fn4439(m, D, ad, ae, aX)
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
	Fn2486(m, ag, 6, 10)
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
	eh = *(*int32)(unsafe.Add(a, _consts[59]))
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
	ez = Fn2446(m, I, aj)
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
	Fn1783(m, J, am)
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
	Fn2474(m, J)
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
	Fn2365(m, 16884140, h)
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
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a1, a2, a3, a4, a5, d, a6, a7, a8, a9, ba, bb, bc, z, A int32
	var c, al, B, C, D, bd, be, bf, bg, bh, bi, bj, h, bk, bl, am int32
	var L, an, bm, bn, q, bo, ao, bp, ap, bq, br, E, bs, bt, aq, e int32
	var ar, N, O, bu, bv, r, bw, as, bx, by, at, bz, P, bA, F, bB int32
	var bC, bD, bE, au, Q, av, bF, bG, i, j, bH, aw, bI, bJ, bK, bL int32
	var bM, k, bN, bO, bP, bQ, bR, bS, R, G, s, S, T, ax, bT, bU int32
	var bV, bW, bX, bY, bZ, U, b0, b1, f, ay, H, V, t, b2, az, W int32
	var b3, aA, aB, b4, b5, X, b6, aC, Y, Z, b7, b8, aD, b9, aE, ca int32
	var aF, aG, aH, aI, cb, cc, cd, ce, cf, cg, l, ch, ci, cj, aJ, ck int32
	var aa, cl, aK, cm, aL, cn, aM, ab, co, cp, cq, I, cr, aN, cs, aO int32
	var aP, aQ, aR, ct, cu, ac, aS, cv, aT, cw, cx, J, cy, aU, ad, cz int32
	var ae, cA, cB, cC, cD, cE, n, cF, cG, cH, cI, cJ, cK, K, af, ag int32
	var ah, ai, aV, cL, cM, cN, cO, cP, cQ, cR, aW, cS, cT, aj, cU, aX int32
	var cV, cW, aY, cX, cY, cZ, c0, c1, c2, c3, o, c4, c5, c6, aZ, c7 int32
	var a0, ak, c8, u, v, w, x, y, c9, da, db, dc, dd, de, g, df int32
	var dg, dh int32
	p = 0
	a1 = m.G1
	if a1 == 2 {
		goto f
	}
	z = l0
	A = l1
	c = l2
	al = p
	B = p
	C = p
	D = p
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	h = p
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	q = al
k:
	bo = m.G1
	if q != 0 {
		goto l
	}
	ao = 1
m:
	if ao != 0 {
		goto n
	}
	aO = q
	aP = B
	aQ = C
	aR = D
o:
	ct = m.G1
	if ct == 0 {
		goto p
	}
	ad = aO
q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 4) != 0 {
		goto r
	}
	a0 = c
s:
	ak = a0
b:
	c8 = m.G1
	if c8 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 28
	a5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = a6
	A = bc
	c = a7
	al = a8
	B = a9
	C = ba
	D = bb
	goto g
a:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 28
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
	h = bj
	goto i
j:
	bl = m.G0
	am = 16
	L = bl - am
	m.G0 = L
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	bm = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	bn = Fn6941(m, bm)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + am
	q = base.B2i32(base.B2i32(bn != 0) == 0)
	goto k
l:
	ao = bo
	goto m
n:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(h == ap) != 0 {
		goto u
	}
	E = q
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	aq = E
	e = B
x:
	ar = aq
	N = C
	O = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto z
	}
	r = ar
A:
	bw = m.G1
	if r != 0 {
		goto B
	}
	as = 1
C:
	if as != 0 {
		goto D
	}
	F = r
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	i = N
	j = O
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	aa = F
I:
	cl = m.G1
	if cl == 0 {
		goto J
	}
	ab = aa
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	I = ab
M:
	cr = m.G1
	if I != 0 {
		goto N
	}
	aN = 1
O:
	if aN == 0 {
		ar = I
		N = i
		O = j
		goto y
	}
	cs = m.G1
	if cs == 0 {
		ak = c
		goto b
	}
	aO = I
	aP = e
	aQ = i
	aR = j
	goto o
u:
	m.StepsLeft = b - 1
	bq = Fn3446(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		u = q
		v = B
		w = C
		x = D
		y = 0
		goto a
	}
	E = bq
	goto v
w:
	bt = base.B2i32(E == 0)
	if E == 0 {
		ak = c
		goto b
	}
	aq = bt
	e = c + 20
	goto x
z:
	bv = *(*int32)(unsafe.Add(a, _consts[60]))
	r = bv
	goto A
B:
	as = bw
	goto C
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	P = r
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
S:
	F = P
	goto E
P:
	m.StepsLeft = b - 1
	by = Fn6292(m, 16858908, 9)
	a = m.M
	b = m.StepsLeft
	at = 1
	bz = m.G1
	if bz == at {
		u = r
		v = e
		w = N
		x = O
		y = at
		goto a
	}
	P = by
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[60])) = P
	goto S
F:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bE = m.G0
	au = 16
	Q = bE - au
	m.G0 = Q
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	bF = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bG = Fn6940(m, bF)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + au
	i = bG
	j = bD
	goto G
H:
	aw = 0
	bI = m.G1
	if bI == 2 {
		goto T
	}
	R = j
	G = F
	s = 2323
	S = c
	T = i
	ax = aw
U:
	bT = m.G1
	if bT == 2 {
		goto V
	}
	U = aw
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	H = R
	V = T
	t = ax
Y:
	b2 = m.G1
	if H != 0 {
		goto Z
	}
	az = 1
aa:
	W = 0
	b3 = m.G1
	if base.B2i32(b3 == W)|base.B2i32(U == W) != 0 {
		goto ab
	}
	aA = W
ac:
	if aA != 0 {
		goto ad
	}
	X = V
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	Y = H
	Z = G
ag:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	aE = s
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		u = F
		v = e
		w = i
		x = j
		y = 2
		goto a
	}
	aa = aJ
	goto I
T:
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
	R = bN
	G = bO
	s = bP
	S = bQ
	T = bR
	ax = bS
	goto U
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aI
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aJ = 0
	goto c
V:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	U = bZ
	goto W
X:
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	ay = 0
	H = base.B2i32(s == ay)
	V = ay
	t = f
	goto Y
Z:
	az = b2
	goto aa
ab:
	aA = az
	goto ac
ad:
	aB = 0
	m.StepsLeft = b - 1
	b4 = Fn4766(m, s, S, aB, -1)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aF = H
		aG = G
		aH = V
		aI = aB
		goto d
	}
	X = b4
	goto ae
af:
	aC = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aC
	Y = t + 8
	Z = aC
	goto ag
ah:
	m.StepsLeft = b - 1
	b8 = Fn7136(m, 4055, Y, X, Z)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b9 = m.G1
	if b9 == aD {
		aF = Y
		aG = Z
		aH = X
		aI = aD
		goto d
	}
	aE = b8
	goto ai
aj:
	m.G0 = t + 32
	aJ = aE
	goto c
J:
	aK = base.B2i32(aa == 10)
	if aK == 0 {
		goto ak
	}
	aM = aK
al:
	ab = aM
	goto K
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = cm + 41
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cn)
	aM = aL
	goto al
L:
	m.StepsLeft = b - 1
	cp = Fn3446(m, c)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		u = ab
		v = e
		w = i
		x = j
		y = 3
		goto a
	}
	I = cp
	goto M
N:
	aN = cr
	goto O
p:
	cu = m.G0
	ac = cu - 16
	m.G0 = ac
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aS
	cv = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn6958(m, cv)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto am
	}
	J = 0
an:
	m.G0 = ac + 16
	if J&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	cy = Fn6298(m, J)
	a = m.M
	b = m.StepsLeft
	aU = cy
ap:
	ad = aU
	goto q
am:
	cw = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+32)))
	J = cx
	goto an
ao:
	aU = J<<8 | 14
	goto ap
r:
	ae = 0
	cA = m.G1
	if cA == 2 {
		goto aq
	}
	K = c
	af = ad
	ag = z
	ah = A
	ai = ae
	aV = ae
ar:
	cL = m.G1
	if cL == 2 {
		goto as
	}
	aW = ae
at:
	cS = m.G1
	if cS == 0 {
		goto au
	}
	aj = aV
av:
	cU = m.G1
	aX = 0
	if base.B2i32(cU == aX)|base.B2i32(aW == aX) != 0 {
		goto aw
	}
	aY = K
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
		u = ad
		v = aP
		w = aQ
		x = aR
		y = 4
		goto a
	}
	a0 = aZ
	goto s
aq:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	cG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	K = cF
	af = cG
	ag = cH
	ah = cI
	ai = cJ
	aV = cK
	goto ar
az:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aj
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	aZ = 0
	goto e
as:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aW = cR
	goto at
au:
	m.StepsLeft = b - 1
	cT = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	aj = cT
	goto av
aw:
	m.StepsLeft = b - 1
	cV = Fn2194(m, K, af, ag, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto az
	}
	aY = cV
	goto ax
ay:
	aZ = aY
	goto e
t:
	m.StepsLeft = b
	return ak
}
func Fn3597(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, c int32
	var aw, Y, ax, Z, aa, ab, x, bh, bi, bj, bk, bl, bm, bn, i, bo int32
	var ay, y, G, bp, az, bq, aA, br, bs, H, f, z, A, g, bt, aB int32
	var bu, bv, I, bw, J, bx, l, n, K, L, N, by, O, bz, bA, bB int32
	var bC, bD, P, bE, bF, bG, bH, ac, aC, aD, aE, bI, bJ, bK, bL, bM int32
	var bN, bO, aF, bP, bQ, ad, B, bR, j, bS, bT, bU, bV, bW, bX, aG int32
	var bY, bZ, ae, b0, aH, b1, af, b2, Q, ag, ah, ai, b3, aI, aJ, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, R, cc, cd, ce, aK, cf, cg, ch, ci int32
	var aL, cj, ck, cl, cm, cn, S, T, C, D, co, cp, cq, E, cr, aM int32
	var aN, aj, ak, al, am, an, cs, aO, U, ct, cu, cv, cw, cx, V, cy int32
	var cz, cA, cB, ao, aP, aQ, aR, cC, cD, cE, cF, cG, cH, cI, aS, cJ int32
	var cK, ap, F, cL, k, cM, cN, cO, cP, cQ, cR, aT, cS, cT, aq, cU int32
	var aU, cV, ar, cW, W, as, at, au, cX, aV, aW, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, X, c6, c7, c8, c9, da, aX, aY, aZ, a0, a1, a2, a3 int32
	var db, dc, av, dd, de, df, o, p, q, r, s, t, u, v, w, dg int32
	var dh, di, dj, dk, dl, h, dm, dn, do int32
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	c = l0
	aw = d
	Y = d
	ax = d
	Z = d
	aa = d
	ab = d
	x = d
g:
	bh = m.G1
	if bh == 2 {
		goto h
	}
	i = d
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	y = aw
	G = ax
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	H = Y
	f = G
	z = Z
	A = aa
	g = ab
m:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(i == aB) != 0 {
		goto n
	}
	I = y
o:
	bw = m.G1
	if bw != 0 {
		goto p
	}
	J = base.B2i32(I == 2)
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	l = J
s:
	n = I
	K = z
	L = A
	N = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	aL = n
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	S = aL
	T = K
	C = L
	D = N
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	E = S
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	aN = T
D:
	aj = E
	ak = l
	al = aN
	am = C
	an = D
E:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	da = m.G1
	if da == 0 {
		goto H
	}
	aX = aj
	aY = ak
	aZ = f
	a0 = al
	a1 = am
	a2 = g
	a3 = an
I:
	db = m.G1
	if db == 0 {
		goto J
	}
	av = c
K:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	df = m.G1
	if df == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 32
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a9
	aw = bg
	Y = ba
	ax = bb
	Z = bc
	aa = bd
	ab = be
	x = bf
	goto g
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = w
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = v
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 32
	m.StepsLeft = b
	return 0
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	i = bn
	goto i
j:
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = ay
	G = base.B2i32(ay == 0)
	goto k
l:
	if G != 0 {
		aX = y
		aY = Y
		aZ = G
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = x
		goto I
	}
	az = c + 12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = c + 4
	br = *(*int32)(unsafe.Add(a, uint32(aA)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	H = br
	f = aA
	z = bq & 1
	A = bs
	g = az
	goto m
n:
	m.StepsLeft = b - 1
	bu = Fn3393(m, H, y, z, A)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		o = c
		p = y
		q = H
		r = f
		s = z
		t = A
		u = g
		v = x
		w = 0
		goto a
	}
	I = bu
	goto o
p:
	J = H
	goto q
r:
	if J != 0 {
		aj = I
		ak = J
		al = z
		am = A
		an = x
		goto E
	}
	l = c + 8
	goto s
u:
	O = 0
	bz = m.G1
	if bz == 2 {
		goto O
	}
	ac = n
	aC = O
	aD = O
	aE = O
P:
	bI = m.G1
	if bI == 2 {
		goto Q
	}
	aF = O
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	ag = aC
	ah = aD
	ai = aE
T:
	b3 = m.G1
	aI = 0
	if base.B2i32(b3 == aI)|base.B2i32(aF == aI) != 0 {
		goto U
	}
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
d:
	aK = 1
	cf = m.G1
	if cf == aK {
		o = c
		p = n
		q = l
		r = f
		s = K
		t = L
		u = g
		v = N
		w = aK
		goto a
	}
	goto v
O:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ac = bE
	aC = bF
	aD = bH
	aE = bG
	goto P
X:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aJ
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ac
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ah
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	goto d
Q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aF = bO
	goto R
S:
	bQ = m.G0
	ad = bQ - 16
	m.G0 = ad
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = B
	bR = *(*int32)(unsafe.Add(a, uint32(B+8)))
	j = bR
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if bS != 0 {
		goto Z
	}
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV&2147418113 == 1717960705 {
		goto ab
	}
	aG = j + 28
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	bZ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if uint32(aG) < uint32(bY+bZ<<2) {
		j = aG
		goto Y
	}
	Q = 0
b:
	ag = Q
	ah = B
	ai = ad
	goto T
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(j+16)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if b0&2 != 0 {
		Q = ae
		goto b
	}
	aH = ae
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	af = b1 & -4
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if b2&2 == 0 {
		aH = af
		goto ad
	}
	Q = af
	goto b
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bT != 0 {
		goto ac
	}
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	Q = bX
	goto b
U:
	aJ = 0
	m.StepsLeft = b - 1
	Fn7006(m, ah, ag, aJ, ac)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto X
	}
	goto V
W:
	m.G0 = ai + 16
	goto d
w:
	m.StepsLeft = b - 1
	ch = Fn7129(m, n)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		o = c
		p = n
		q = l
		r = f
		s = K
		t = L
		u = g
		v = N
		w = 2
		goto a
	}
	aL = ch
	goto x
y:
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	S = cn
	T = ck
	C = cl & 1
	D = cm
	goto z
A:
	m.StepsLeft = b - 1
	cp = Fn3393(m, S, T, C, D)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = c
		p = S
		q = l
		r = f
		s = T
		t = C
		u = g
		v = D
		w = 3
		goto a
	}
	E = cp
	goto B
C:
	aM = base.B2i32(E != 2)
	if E != 2 {
		n = E
		K = aM
		L = C
		N = D
		goto t
	}
	aN = aM
	goto D
F:
	aO = 2
	U = 0
	ct = m.G1
	if ct == aO {
		goto ae
	}
	ao = aO
	aP = U
	aQ = U
	aR = U
af:
	cC = m.G1
	if cC == 2 {
		goto ag
	}
	aS = U
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	as = aP
	at = aQ
	au = aR
aj:
	cX = m.G1
	aV = 0
	if base.B2i32(cX == aV)|base.B2i32(aS == aV) != 0 {
		goto ak
	}
al:
	cZ = m.G1
	if cZ == 0 {
		goto am
	}
e:
	c9 = m.G1
	if c9 == 1 {
		o = c
		p = aj
		q = ak
		r = f
		s = al
		t = am
		u = g
		v = an
		w = 4
		goto a
	}
	goto G
ae:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	cz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ao = cy
	aP = cz
	aQ = cB
	aR = cA
	goto af
an:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aW
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ao
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = at
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	goto e
ag:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aS = cI
	goto ah
ai:
	cK = m.G0
	ap = cK - 16
	m.G0 = ap
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = F
	cL = *(*int32)(unsafe.Add(a, uint32(F+8)))
	k = cL
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM != 0 {
		goto ap
	}
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(k+16)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP&2147418113 == 1717960705 {
		goto ar
	}
	aT = k + 28
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	cT = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if uint32(aT) < uint32(cS+cT<<2) {
		k = aT
		goto ao
	}
	W = 0
c:
	as = W
	at = F
	au = ap
	goto aj
as:
	aq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cU&2 != 0 {
		W = aq
		goto c
	}
	aU = aq
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aU-4)))
	ar = cV & -4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cW&2 == 0 {
		aU = ar
		goto at
	}
	W = ar
	goto c
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if cN != 0 {
		goto as
	}
	goto aq
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	W = cR
	goto c
ak:
	aW = 0
	m.StepsLeft = b - 1
	Fn7006(m, at, as, aW, ao)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto an
	}
	goto al
am:
	m.G0 = au + 16
	goto e
H:
	m.StepsLeft = b
	return 2
J:
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	av = dc
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16843400, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		o = av
		p = aX
		q = aY
		r = aZ
		s = a0
		t = a1
		u = a2
		v = a3
		w = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3667(m *base.Module, l0 int32, l1 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, _consts[61]))
	a2 = *(*int32)(unsafe.Add(a, _consts[62]))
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
	a5 = Fn4436(m, g, h)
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
	bs = Fn4447(m, e, 5, 16845851, 3377)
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
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	bI = *(*int32)(unsafe.Add(a, uint32(am+8)))
	m.StepsLeft = b - 1
	bJ = Fn6941(m, bI)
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
	H = 2344
	I = w
	J = 2345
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
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	L = ar
	N = K
	goto am
an:
	m.StepsLeft = b - 1
	b8 = Fn2501(m, L, H, I, J, x)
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
	cG = Fn4410(m, f)
	a = m.M
	b = m.StepsLeft
	Q = cG
	goto ay
az:
	aB = 1
	m.StepsLeft = b - 1
	cI = Fn5886(m, Q, f, aB)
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
	cX = Fn3665(m, q, r, 128)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[28]))
	S = c1
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16950013, 0)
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
func Fn3791(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, an, ao, ap int32
	var k, aq, l, w, ar, f, x, y, as, at, n, z, d, o, p, c int32
	var g, A, B, C, D, E, F, G, q, r, h, au, av, H, aw, ax int32
	var I, J, K, s, L, N, ay, O, P, Q, R, t, S, T, U, V int32
	var az, aA, i, aB, W, X, aC, aD, u, aE, aF, v, aG, Y, aH, aI int32
	var Z, aa, aJ, aK, aL, aM, aN, ab, aO, aP, aQ, aR, aS int32
	e = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	j = l0
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = e
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	f = j
	x = e
	y = e
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	i = f
j:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(k == W) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	u = i
a:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	v = u
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto d
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + ab
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + ab
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	w = l + 12
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	f = l
	x = base.B2i32(ar == 0)
	y = w
	goto h
i:
	if x == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
u:
	aA = *(*int32)(unsafe.Add(a, _consts[63]))
	i = aA
	goto j
s:
	at = *(*int32)(unsafe.Add(a, uint32(f+16)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = f + 4
	d = at
	o = e
	p = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	if c&1 == 0 {
		goto w
	}
	C = d + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(D) < uint32(C) {
		u = c
		goto a
	}
	t = int32(uint32(c) >> 1)
	S = C
	T = D
x:
	if uint32(T-o) <= uint32(t) {
		goto u
	}
	U = t + o
	*(*int32)(unsafe.Add(a, uint32(l1+p<<2))) = U
	V = p + 1
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(V) < uint32(az) {
		d = S
		o = U
		p = V
		goto v
	}
	goto t
y:
	E = g - 1
	F = 3
	G = E & F
	if uint32(g-2) < uint32(F) {
		goto z
	}
	q = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + 4
	if E&-4 != r {
		q = r
		goto A
	}
	h = d + (n - 3) + r
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	H = 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	I = (au<<16|av<<(uint(H)%32)|aw)<<(uint(H)%32) | ax
	if G == 0 {
		R = I
		goto B
	}
	J = I
	K = q + 5
C:
	s = n + (K + d)
	L = J
	N = G
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = ay | L<<8
	P = 1
	Q = N - P
	if Q != 0 {
		s = s + P
		L = O
		N = Q
		goto D
	}
	R = O
B:
	t = R
	S = A
	T = B
	goto x
w:
	if c != 0 {
		goto E
	}
	g = 9
F:
	A = d + g
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(A) <= uint32(B) {
		goto y
	}
	u = c
	goto a
E:
	g = base.I32_ctz(c) + 1
	goto F
z:
	J = int32(uint32(c) >> (uint(g) % 32))
	K = 1
	goto C
k:
	X = 0
	m.StepsLeft = b - 1
	Fn2345(m, i, 16865387, X)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		Z = i
		aa = X
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = *(*int32)(unsafe.Add(a, _consts[64]))
	v = aF
	goto o
p:
	m.StepsLeft = b - 1
	Fn2345(m, v, 16870244, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aH = m.G1
	if aH == Y {
		Z = v
		aa = Y
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, _consts[65]))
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
	aB = Fn5818(m, i, u, F)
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
	aH = Fn4421(m, f)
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
	aM = Fn4421(m, y)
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
	a8 = Fn5804(m, H, 17891568, I)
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
	bo = Fn5821(m, C, k, j)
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
	bs = Fn4421(m, D)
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
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, o, ab, ac, p, q, ad, ae, af, ag, ah, ai int32
	var aj, r, ak, A, al, am, B, f, an, h, ao, ap, aq, ar, as, i int32
	var at, au, av, C, D, E, aw, ax, ay, az, aA, aB, aC, s, aD, aE int32
	var t, F, aF, j, k, u, aG, G, aH, aI, e, aJ, v, aK, aL, aM int32
	var H, aN, aO, I, J, K, aP, aQ, aR, aS, aT, aU, l, aV, aW, aX int32
	var L, N, aY, O, aZ, P, a0, a1, a2, a3, a4, a5, w, a6, a7, a8 int32
	var a9, x, ba, c, Q, d, R, S, T, U, g, y, bb, z, V float64
	var n int64
	W = m.G1
	if W == 2 {
		goto f
	}
	p = l0
	q = l1
	x = float64(0)
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	r = 0
i:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(r == A) != 0 {
		goto j
	}
	c = x
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	y = c
m:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	O = p
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ab
	q = ac
	x = a9
	goto g
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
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
	r = aj
	goto i
j:
	m.StepsLeft = b - 1
	ba = Fn4470(m, q)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		V = x
		P = 0
		goto c
	}
	c = ba
	goto k
l:
	n = base.I64_reinterpret_f64(c)
	B = base.I32_wrap_i64(int64(uint64(n) >> 32))
	f = B & 2147483647
	if 2146435072 <= uint32(f) {
		goto q
	}
	if uint32(f) <= 1072365567 {
		goto r
	}
	if uint32(f) <= 1077673983 {
		goto s
	}
	if 0 <= n {
		goto t
	}
	U = float64(2)
u:
	g = U
a:
	y = g
	goto m
q:
	g = base.F64_add(base.F64_div(float64(1), c), base.F64_convert_i32_u(int32(uint32(B)>>30)&2))
	goto a
r:
	if uint32(f) <= 1013972991 {
		g = base.F64_sub(float64(1), c)
		goto a
	}
	Q = float64(1)
	d = base.F64_mul(c, c)
	R = base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), Q))
	if base.B2i32(1070596095 < uint32(f))&base.B2i32(0 <= n) == 0 {
		g = base.F64_sub(Q, base.F64_add(base.F64_mul(c, R), c))
		goto a
	}
	g = base.F64_sub(float64(0.5), base.F64_add(base.F64_mul(c, R), base.F64_add(c, float64(-0.5))))
	goto a
s:
	m.StepsLeft = b - 1
	S = Fn8133(m, f, c)
	a = m.M
	b = m.StepsLeft
	if 0 <= n {
		goto v
	}
	T = base.F64_sub(float64(2), S)
w:
	g = T
	goto a
v:
	T = S
	goto w
t:
	U = float64(0)
	goto u
n:
	h = 0
	ao = m.G1
	if ao == 2 {
		goto x
	}
	z = y
	C = h
	D = h
	E = h
y:
	aw = m.G1
	if aw == 2 {
		goto z
	}
	s = h
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	j = C
	k = D
	u = E
C:
	aG = m.G1
	G = 0
	if base.B2i32(aG == G)|base.B2i32(s == G) != 0 {
		goto D
	}
	e = j
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	v = k
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
I:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(s == 1) != 0 {
		goto J
	}
b:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aY = m.G1
	if aY == N {
		V = y
		P = N
		goto c
	}
	O = L
	goto o
x:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	bb = *(*float64)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = bb
	C = av
	D = at
	E = au
	goto y
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	L = 0
	goto d
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	s = aC
	goto A
B:
	aE = m.G0
	t = aE - 16
	m.G0 = t
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	j = F
	k = aF
	u = t
	goto C
D:
	m.StepsLeft = b - 1
	aH = Fn2814(m, j, k, 4, 20)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		I = j
		J = k
		K = 0
		goto e
	}
	e = aH
	goto E
F:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = z
	v = base.B2i32(e == 0)
	goto G
H:
	if v != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aL&8 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	aN = m.G1
	if aN == H {
		I = e
		J = v
		K = H
		goto e
	}
	goto b
K:
	m.G0 = u + 16
	L = e
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn4313(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn1680(m, d, c)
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
	Fn4236(m, B, C)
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
	E = 2597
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
	bz = Fn2852(m, F)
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
	bC = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn6480(m, E, P, T, Q, 0, U)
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
	cf = Fn4426(m, f)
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
	cj = Fn4410(m, aa)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	cm = Fn4410(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	ac = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16958492, s)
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
	cE = Fn1680(m, c, d)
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
func Fn4314(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = c ^ d | 1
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
	a7 = Fn1683(m, d, c)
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 94
	B = e + 8
	C = e + 12
	goto u
v:
	m.StepsLeft = b - 1
	Fn4236(m, B, C)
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
	E = 2597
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
	bz = Fn2852(m, F)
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
	bC = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn6480(m, E, P, T, Q, 0, U)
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
	cf = Fn4426(m, f)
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
	cj = Fn4410(m, aa)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	cm = Fn4410(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	ac = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16958492, s)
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
	cE = Fn1683(m, c, d)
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
func Fn4355(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn1682(m, d, c)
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
	Fn4236(m, B, C)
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
	E = 2597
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
	bz = Fn2852(m, F)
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
	bC = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto R
S:
	m.StepsLeft = b - 1
	bE = Fn6480(m, E, P, T, Q, 0, U)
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
	cf = Fn4426(m, f)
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
	cj = Fn4410(m, aa)
	a = m.M
	b = m.StepsLeft
	aA = cj
	goto ai
aj:
	cl = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	cm = Fn4410(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	ac = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16958492, s)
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
	cE = Fn1682(m, c, d)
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
func Fn4417(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 18652948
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
	O = 18654428
J:
	j = O
	goto c
H:
	j = 18652944
	goto c
G:
	j = 18652940
	goto c
I:
	O = 18652876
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
	aB = Fn4414(m, c, v, A)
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
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	w = aF
	goto v
w:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16799384, 0)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[28]))
	K = a0
	L = J
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16958401, L)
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
	Fn2348(m, i, 2)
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
func Fn4447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[22])))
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
	bP = Fn6990(m, y, W, X, Y, 10, aE)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(b5) <= uint32(t) {
		h = A
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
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
	cq = Fn8197(m, 17900808, d)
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
	cp = Fn8197(m, 17900800, d)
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
	cn = Fn8197(m, 17900784, d)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto f
	}
	e = 8
	goto a
ax:
	m.StepsLeft = b - 1
	cm = Fn8197(m, 17900776, d)
	a = m.M
	b = m.StepsLeft
	if cm != 0 {
		goto f
	}
	e = 7
	goto a
ay:
	m.StepsLeft = b - 1
	cl = Fn8197(m, 17900768, d)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto f
	}
	e = 6
	goto a
aq:
	m.StepsLeft = b - 1
	cf = Fn8197(m, 17900720, d)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto ay
	}
	e = 0
	goto a
at:
	m.StepsLeft = b - 1
	ck = Fn8197(m, 17900760, d)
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
	cj = Fn8197(m, 17900752, d)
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
	ch = Fn8197(m, 17900736, d)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	ci = Fn8197(m, 17900744, d)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto aw
	}
	e = 3
	goto a
ar:
	m.StepsLeft = b - 1
	cg = Fn8197(m, 17900728, d)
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
	co = Fn8197(m, 17900792, d)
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
	Fn2389(m, ah, ai, 16786236)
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
	cW = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[22])))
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
	Fn2389(m, an, ao, 16848005)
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
	dt = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(dt) <= uint32(v) {
		o = H
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn2392(m, ap, q, ax, aq)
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
func Fn4465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, br, bs, bt, bu, bv, i, bw, bx, by, bz, bA, j, w, aw, ax int32
	var x, bB, bC, bD, bE, bF, bG, bH, g, bI, ay, V, c, bJ, bK, u int32
	var bL, az, W, bM, aA, y, bN, bO, bP, bQ, bR, z, bS, bT, bU, aB int32
	var aC, aD, bV, bW, bX, bY, bZ, b0, b1, X, b2, b3, Y, aE, b4, A int32
	var B, Z, b5, aF, b6, b7, d, b8, aa, b9, ca, cb, aG, cc, cd, aH int32
	var aI, aJ, ce, cf, cg, ch, ci, cj, C, ck, cl, cm, aK, cn, ab, co int32
	var D, cp, cq, cr, cs, ct, cu, cv, aL, cw, cx, ac, ad, cy, cz, cA int32
	var cB, cC, cD, cE, cF, aM, cG, cH, cI, cJ, cK, cL, cM, cN, aN, cO int32
	var cP, cQ, aO, cR, cS, aP, aQ, cT, cU, aR, h, k, l, cV, cW, cX int32
	var cY, cZ, c0, c1, aS, c2, E, c3, c4, c5, c6, c7, c8, c9, ae, da int32
	var aT, db, dc, dd, aU, aV, de, aW, df, dg, dh, aX, di, dj, dk, dl int32
	var dm, dn, aY, do, dp, dq, dr, ds, F, dt, du, dv, dw, dx, G, dy int32
	var dz, dA, aZ, a0, a1, dB, dC, dD, dE, dF, dG, dH, af, dI, dJ, ag int32
	var a2, dK, H, I, ah, dL, a3, dM, dN, e, dO, ai, dP, dQ, dR, a4 int32
	var dS, dT, a5, a6, a7, dU, dV, dW, dX, dY, dZ, J, d0, d1, d2, a8 int32
	var d3, aj, d4, K, d5, d6, d7, L, d8, d9, ea, eb, ec, N, ed, ee int32
	var ef, a9, ba, bb, eg, eh, ei, ej, ek, el, em, ak, en, eo, al, bc int32
	var ep, O, P, am, eq, bd, er, es, f, et, an, eu, ev, ew, be, ex int32
	var ey, bf, bg, bh, ez, eA, eB, eC, eD, eE, Q, eF, eG, eH, bi, eI int32
	var ao, eJ, bj, eK, bk, bl, eL, n, o, p, q, eM, eN, eO, eP, eQ int32
	var eR, r, eS, eT, eU int32
	var eV, R, S, eW, ap, aq, T, eX, ar, eY, s, bm, bn, bo, bp, bq float64
	var U, eZ, as, at, e0, au, e1, av, t float64
	v = 0
	br = m.G1
	if br == 2 {
		goto m
	}
	j = l0
	w = l1
	aw = v
	ax = v
	x = v
	R = float64(0)
n:
	bB = m.G1
	if bB == 2 {
		goto o
	}
	g = v
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	V = aw
	c = ax
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	u = V
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	W = w
	S = R
v:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(g == aA) != 0 {
		goto w
	}
	ab = W
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	D = ab
	aq = S
z:
	cp = m.G1
	if cp|D == 0 {
		goto A
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	aP = D
	aQ = u
	T = aq
E:
	cT = m.G1
	if cT == 0 {
		goto F
	}
	h = aP
	k = aQ
	l = x
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
I:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	U = T
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aj = h
M:
	d4 = m.G1
	if d4 == 0 {
		goto N
	}
	K = aj
	at = U
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	au = at
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	ao = K
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	bj = ao
U:
	eK = m.G1
	if eK != 0 {
		goto V
	}
	bk = k
W:
	bl = bk
X:
	eL = m.G1
	if eL == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eV = *(*float64)(unsafe.Add(a, uint32(i)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bw
	w = bA
	aw = bx
	ax = by
	x = bz
	R = eV
	goto n
a:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = q
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 28
	m.StepsLeft = b
	return 0
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	g = bH
	goto p
q:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	V = base.B2i32(ay == 0)
	c = ay
	goto r
s:
	if V == 0 {
		goto Z
	}
aa:
	u = base.B2i32(c&1 == 0)
	goto t
Z:
	bK = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aP = w
		aQ = bK
		T = R
		goto E
	}
	goto aa
u:
	if u != 0 {
		D = w
		aq = R
		goto z
	}
	az = c >> 1
	W = az
	S = base.F64_convert_i32_s(az)
	goto v
w:
	y = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	ap = S
	aB = y
	aC = y
	aD = y
ac:
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	X = y
ae:
	b2 = m.G1
	if b2 == 0 {
		goto af
	}
	A = aB
	B = aC
	Z = aD
ag:
	b5 = m.G1
	aF = 0
	if base.B2i32(b5 == aF)|base.B2i32(X == aF) != 0 {
		goto ah
	}
	d = A
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	aa = B
ak:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
am:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(X == 1) != 0 {
		goto an
	}
b:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		n = W
		o = u
		p = x
		t = S
		q = 0
		goto a
	}
	ab = aK
	goto x
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bR)))
	eW = *(*float64)(unsafe.Add(a, uint32(z)))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ap = eW
	aB = bU
	aC = bS
	aD = bT
	goto ac
f:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aJ
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*float64)(unsafe.Add(a, uint32(C))) = ap
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = Z
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	aK = 0
	goto e
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	X = b1
	goto ae
af:
	b3 = m.G0
	Y = b3 - 16
	m.G0 = Y
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	b4 = *(*int32)(unsafe.Add(a, _consts[66]))
	A = aE
	B = b4
	Z = Y
	goto ag
ah:
	m.StepsLeft = b - 1
	b6 = Fn2814(m, A, B, 4, 20)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aH = A
		aI = B
		aJ = 0
		goto f
	}
	d = b6
	goto ai
aj:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = ap
	aa = base.B2i32(d == 0)
	goto ak
al:
	if aa != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ca&8 != 0 {
		goto b
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn6784(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cc = m.G1
	if cc == aG {
		aH = d
		aI = aa
		aJ = aG
		goto f
	}
	goto b
ao:
	m.G0 = Z + 16
	aK = d
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	m.StepsLeft = b
	return 4
A:
	m.StepsLeft = b
	return 0
B:
	cr = m.G1
	if cr == 2 {
		goto ap
	}
	ac = c
	ad = 16795689
aq:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	aM = 0
as:
	if base.B2i32(cy == 0)|base.B2i32(aM == 0) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
aw:
	aO = 1
	cR = m.G1
	if cR == aO {
		n = D
		o = u
		p = x
		t = aq
		q = aO
		goto a
	}
	goto C
ap:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aL)))
	cx = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ac = cw
	ad = cx
	goto aq
ax:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = ad
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	goto aw
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aM = cF
	goto as
at:
	m.StepsLeft = b - 1
	Fn2389(m, ac, ad, 16786236)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ax
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = cU & 31
	h = 0
	k = aR
	l = aR - 4
	goto G
H:
	switch l {
	case 0, 1:
		bj = h
		goto U
	default:
		bl = h
		goto X
	case 6:
	case 11:
		K = h
		at = T
		goto O
	}
	goto I
J:
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	E = c
	ar = float64(0)
az:
	c3 = m.G1
	if c3 == 2 {
		goto aA
	}
	ae = 0
aB:
	da = m.G1
	aT = 0
	if base.B2i32(da == aT)|base.B2i32(ae == aT) != 0 {
		goto aC
	}
	s = ar
aD:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aE
	}
	aU = base.F64_ne(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000)))
aF:
	if aU != 0 {
		goto aG
	}
	aV = 1
aH:
	if aV != 0 {
		goto aI
	}
	bo = s
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dr = m.G1
	if dr == 1 {
		n = h
		o = k
		p = l
		t = T
		q = 2
		goto a
	}
	U = bq
	goto K
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	eX = *(*float64)(unsafe.Add(a, uint32(aS)+4))
	E = c2
	ar = eX
	goto az
h:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aX
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	*(*float64)(unsafe.Add(a, uint32(aY)+4)) = bp
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	bq = float64(0)
	goto g
aA:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ae = c9
	goto aB
aC:
	m.StepsLeft = b - 1
	eY = Fn1651(m, E)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		bp = ar
		aX = 0
		goto h
	}
	s = eY
	goto aD
aE:
	aU = E
	goto aF
aG:
	aV = dc
	goto aH
aI:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ae == 1) != 0 {
		goto aL
	}
aM:
	dg = m.G1
	if dg != 0 {
		goto aN
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto aO
	}
	bm = math.Float64frombits(uint64(0x7ff0000000000000))
aP:
	bn = bm
aQ:
	bo = bn
	goto aJ
aL:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	df = m.G1
	if df == aW {
		bp = s
		aX = aW
		goto h
	}
	goto aM
aN:
	bn = s
	goto aQ
aO:
	bm = math.Float64frombits(uint64(0xfff0000000000000))
	goto aP
aK:
	bq = bo
	goto g
L:
	F = 0
	dt = m.G1
	if dt == 2 {
		goto aR
	}
	as = U
	aZ = F
	a0 = F
	a1 = F
aS:
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	af = F
aU:
	dI = m.G1
	if dI == 0 {
		goto aV
	}
	H = aZ
	I = a0
	ah = a1
aW:
	dL = m.G1
	a3 = 0
	if base.B2i32(dL == a3)|base.B2i32(af == a3) != 0 {
		goto aX
	}
	e = H
aY:
	dO = m.G1
	if dO == 0 {
		goto aZ
	}
	ai = I
a0:
	dP = m.G1
	if dP == 0 {
		goto a1
	}
a2:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(af == 1) != 0 {
		goto a3
	}
c:
	dT = m.G1
	if dT == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d3 = m.G1
	if d3 == 1 {
		n = h
		o = k
		p = l
		t = U
		q = 3
		goto a
	}
	aj = a8
	goto M
aR:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dx)))
	eZ = *(*float64)(unsafe.Add(a, uint32(G)))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	as = eZ
	aZ = dA
	a0 = dy
	a1 = dz
	goto aS
j:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a7
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*float64)(unsafe.Add(a, uint32(J))) = as
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ah
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	a8 = 0
	goto i
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	af = dH
	goto aU
aV:
	dJ = m.G0
	ag = dJ - 16
	m.G0 = ag
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a2
	dK = *(*int32)(unsafe.Add(a, _consts[66]))
	H = a2
	I = dK
	ah = ag
	goto aW
aX:
	m.StepsLeft = b - 1
	dM = Fn2814(m, H, I, 4, 20)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		a5 = H
		a6 = I
		a7 = 0
		goto j
	}
	e = dM
	goto aY
aZ:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = as
	ai = base.B2i32(e == 0)
	goto a0
a1:
	if ai != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dQ&8 != 0 {
		goto c
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dS = m.G1
	if dS == a4 {
		a5 = e
		a6 = ai
		a7 = a4
		goto j
	}
	goto c
a4:
	m.G0 = ah + 16
	a8 = e
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	m.StepsLeft = b
	return 4
P:
	m.StepsLeft = b - 1
	e0 = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		n = K
		o = k
		p = l
		t = at
		q = 4
		goto a
	}
	au = e0
	goto Q
R:
	L = 0
	d8 = m.G1
	if d8 == 2 {
		goto a5
	}
	av = au
	a9 = L
	ba = L
	bb = L
a6:
	eg = m.G1
	if eg == 2 {
		goto a7
	}
	ak = L
a8:
	en = m.G1
	if en == 0 {
		goto a9
	}
	O = a9
	P = ba
	am = bb
ba:
	eq = m.G1
	bd = 0
	if base.B2i32(eq == bd)|base.B2i32(ak == bd) != 0 {
		goto bb
	}
	f = O
bc:
	et = m.G1
	if et == 0 {
		goto bd
	}
	an = P
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
bg:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ak == 1) != 0 {
		goto bh
	}
d:
	ey = m.G1
	if ey == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		n = K
		o = k
		p = l
		t = au
		q = 5
		goto a
	}
	ao = bi
	goto S
a5:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 20
	ec = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ec)))
	e1 = *(*float64)(unsafe.Add(a, uint32(N)))
	ed = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+8))
	av = e1
	a9 = ef
	ba = ed
	bb = ee
	goto a6
l:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bh
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*float64)(unsafe.Add(a, uint32(Q))) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = am
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	bi = 0
	goto k
a7:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ak = em
	goto a8
a9:
	eo = m.G0
	al = eo - 16
	m.G0 = al
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bc
	ep = *(*int32)(unsafe.Add(a, _consts[66]))
	O = bc
	P = ep
	am = al
	goto ba
bb:
	m.StepsLeft = b - 1
	er = Fn2814(m, O, P, 4, 20)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bf = O
		bg = P
		bh = 0
		goto l
	}
	f = er
	goto bc
bd:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = av
	an = base.B2i32(f == 0)
	goto be
bf:
	if an != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ev&8 != 0 {
		goto d
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn6784(m, f)
	a = m.M
	b = m.StepsLeft
	be = 1
	ex = m.G1
	if ex == be {
		bf = f
		bg = an
		bh = be
		goto l
	}
	goto d
bi:
	m.G0 = am + 16
	bi = f
	goto k
T:
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	m.StepsLeft = b
	return 4
V:
	bk = bj
	goto W
Y:
	m.StepsLeft = b
	return bl
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bJ, bK, bL, bM, bN, h, bO, bP, bQ, bR, bS, bT, bU, d, e int32
	var g, aS, ap, aT, i, bV, bW, bX, bY, bZ, b0, b1, j, b2, b3, aU int32
	var b4, O, B, b5, aV, b6, b7, b8, b9, ca, aW, cb, cc, P, aq, cd int32
	var ce, cf, cg, ch, ci, cj, ck, aX, cl, cm, aY, cn, co, cp, cq, cr int32
	var cs, ct, aZ, cu, cv, cw, a0, cx, c, cy, C, cz, a1, a2, ar, cA int32
	var Q, cB, cC, cD, cE, cF, R, cG, cH, cI, cJ, f, a3, a4, S, cK int32
	var cL, cM, cN, cO, cP, cQ, o, cR, cS, a5, cT, D, p, cU, a6, cV int32
	var a7, cW, cX, q, cY, a8, cZ, as, a9, at, T, c0, c1, ba, c2, U int32
	var c3, V, au, c4, c5, c6, E, F, c7, c8, c9, W, da, db, dc, dd int32
	var bb, bc, bd, de, df, av, dg, dh, di, G, H, I, J, dj, dk, dl int32
	var dm, dn, do, X, dp, dq, dr, be, bf, ds, bg, dt, du, bh, aw, bi int32
	var dv, dw, dx, k, r, dy, bj, dz, Y, dA, dB, dC, dD, dE, s, dF int32
	var dG, dH, dI, dJ, dK, ax, Z, ay, K, az, bk, dL, dM, dN, dO, dP int32
	var dQ, dR, aA, dS, dT, l, aB, aa, aC, L, dU, bl, aD, dV, bm, bn int32
	var dW, dX, aE, dY, bo, aF, aG, dZ, d0, bp, d1, bq, d2, br, bs, bt int32
	var bu, d3, d4, d5, d6, d7, d8, t, d9, ea, eb, bv, ec, aH, ed, ab int32
	var ee, ef, eg, eh, ei, ej, ac, ek, el, em, en, ad, aI, aJ, aK, eo int32
	var ep, eq, er, es, et, eu, ev, bw, bx, ew, ex, by, ey, ez, eA, eB int32
	var eC, eD, eE, ae, eF, eG, eH, bz, eI, bA, af, eJ, bB, N, ag, eK int32
	var bC, aL, eL, bD, bE, ah, ai, eM, eN, eO, eP, eQ, eR, aM, eS, eT int32
	var eU, aj, aN, aO, eV, eW, eX, eY, eZ, e0, e1, e2, bF, bG, e3, e4 int32
	var bH, e5, e6, e7, e8, e9, fa, fb, aP, fc, fd, fe, bI, ff, aQ, fg int32
	var ak, al, am, an, ao, fh, fi, aR, fj, fk, fl, u, v, w, x, y int32
	var z, fm, fn, fo, fp, fq, fr, n, fs, ft, fu int32
	A = 0
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	d = l0
	e = l1
	g = l2
	aS = A
	ap = A
	aT = A
	i = A
n:
	bV = m.G1
	if bV == 2 {
		goto o
	}
	j = A
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	O = aS
	B = aT
r:
	b5 = m.G1
	aV = 0
	if base.B2i32(b5 == aV)|base.B2i32(j == aV) != 0 {
		goto s
	}
	c = O
t:
	cy = m.G1
	if cy != 0 {
		goto u
	}
	C = base.B2i32(c == 0)
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	ar = C
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	bg = ar
z:
	dt = m.G1
	if dt == 0 {
		goto A
	}
	k = bg
	r = i
B:
	dy = m.G1
	bj = 0
	if r&base.B2i32(dy == bj) == bj {
		goto C
	}
	ab = c
D:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	bA = ab
F:
	af = bA
G:
	eJ = m.G1
	if eJ == 0 {
		goto H
	}
	ah = d
	ai = e
I:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	aQ = af
K:
	fg = m.G1
	if fg == 0 {
		goto L
	}
	ak = ah
	al = ai
	am = aQ
	an = k
	ao = r
d:
	fh = m.G1
	if fh == 0 {
		goto M
	}
	aR = ak
N:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	fl = m.G1
	if fl == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 28
	bN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bO
	e = bU
	g = bP
	aS = bQ
	ap = bR
	aT = bS
	i = bT
	goto n
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = z
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 28
	m.StepsLeft = b
	return 0
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	j = b1
	goto p
q:
	b3 = m.G0
	aU = b3 - 16
	m.G0 = aU
	b4 = *(*int32)(unsafe.Add(a, _consts[69]))
	O = b4
	B = aU
	goto r
s:
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	P = g
	aq = O
S:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto T
	}
	aX = 0
U:
	if base.B2i32(cd == 0)|base.B2i32(aX == 0) != 0 {
		goto V
	}
	aY = P
W:
	cn = m.G1
	if cn == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cx = m.G1
	if cx == 1 {
		u = d
		v = e
		w = O
		x = ap
		y = i
		z = 0
		goto a
	}
	c = a0
	goto t
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	cc = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	P = cb
	aq = cc
	goto S
Y:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aq
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 8
	a0 = 0
	goto e
T:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aX = ck
	goto U
V:
	m.StepsLeft = b - 1
	cl = Fn6838(m, P, aq, 2)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto Y
	}
	aY = cl
	goto W
X:
	a0 = aY
	goto e
u:
	C = ap
	goto v
w:
	if C != 0 {
		ak = d
		al = e
		am = c
		an = C
		ao = i
		goto d
	}
	if c&3 != 0 {
		ak = d
		al = e
		am = c
		an = C
		ao = i
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		ak = d
		al = e
		am = c
		an = a2
		ao = i
		goto d
	}
	ar = a2
	goto x
y:
	Q = 0
	cB = m.G1
	if cB == 2 {
		goto Z
	}
	f = c
	a3 = Q
	a4 = Q
	S = Q
aa:
	cK = m.G1
	if cK == 2 {
		goto ab
	}
	o = Q
ac:
	cR = m.G1
	if cR == 0 {
		goto ad
	}
	D = a3
	p = a4
ae:
	cU = m.G1
	if D != 0 {
		goto af
	}
	a6 = 1
ag:
	if a6 != 0 {
		goto ah
	}
	at = D
	T = S
ai:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(o == 1) != 0 {
		goto aj
	}
	U = at
ak:
	c3 = m.G1
	if c3 == 0 {
		goto al
	}
	V = U
	au = T
f:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	E = V
	F = au
an:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 2) != 0 {
		goto ao
	}
	W = f
ap:
	da = m.G1
	if da == 0 {
		goto aq
	}
ar:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(o == 3) != 0 {
		goto as
	}
at:
	dd = m.G1
	if dd == 0 {
		goto au
	}
	bb = W
	bc = E
	bd = F
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	av = bb
ax:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(o == 4) != 0 {
		goto ay
	}
az:
	di = m.G1
	if di == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = 1
	ds = m.G1
	if ds == bf {
		u = d
		v = e
		w = c
		x = ar
		y = i
		z = bf
		goto a
	}
	bg = be
	goto z
Z:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	cH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = cG
	a3 = cJ
	a4 = cH
	S = cI
	goto aa
b:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = J
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = G
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = I
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	be = 0
	goto g
ab:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	o = cQ
	goto ac
ad:
	cS = m.G0
	a5 = cS - 16
	m.G0 = a5
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	D = base.B2i32(uint32(cT&532676608) < 12582912)
	p = a5
	goto ae
af:
	a6 = cU
	goto ag
ah:
	cV = m.G1
	a7 = 0
	if base.B2i32(cV == a7)|base.B2i32(o == a7) != 0 {
		goto aB
	}
	q = D
aC:
	cY = m.G1
	if cY == 0 {
		goto aD
	}
	a9 = S
aE:
	at = q
	T = a9
	goto ai
aB:
	m.StepsLeft = b - 1
	cW = Fn2637(m, f)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		G = f
		H = D
		I = S
		J = 0
		goto b
	}
	q = cW
	goto aC
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	cZ = base.B2i32(a8 != 1)
	if a8 != 1 {
		V = q
		au = cZ
		goto f
	}
	m.StepsLeft = b - 1
	as = Fn1916(m, q)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		V = q
		au = as
		goto f
	}
	a9 = as
	goto aE
aj:
	m.StepsLeft = b - 1
	c1 = Fn5969(m, f)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c2 = m.G1
	if c2 == ba {
		G = f
		H = at
		I = T
		J = ba
		goto b
	}
	U = c1
	goto ak
al:
	if U == 0 {
		bb = f
		bc = U
		bd = T
		goto av
	}
	m.G0 = p + 16
	be = f
	goto g
am:
	c5 = *(*int32)(unsafe.Add(a, _consts[70]))
	c6 = *(*int32)(unsafe.Add(a, uint32(V+4)))
	E = c6
	F = c5
	goto an
ao:
	m.StepsLeft = b - 1
	c8 = Fn6014(m, f)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		G = f
		H = E
		I = F
		J = 2
		goto b
	}
	W = c8
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16960164, p)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		G = W
		H = E
		I = F
		J = 3
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	av = df
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		G = av
		H = bc
		I = bd
		J = 4
		goto b
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	du = m.G0
	bh = 16
	aw = du - bh
	m.G0 = aw
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bi
	dv = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	dw = Fn6941(m, dv)
	a = m.M
	b = m.StepsLeft
	m.G0 = aw + bh
	dx = *(*int32)(unsafe.Add(a, _consts[71]))
	k = dx
	r = base.B2i32(base.B2i32(dw != 0) == 0)
	goto B
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(j == 2) != 0 {
		goto aF
	}
	aH = c
aG:
	ed = m.G1
	if ed == 0 {
		af = aH
		goto G
	}
	ab = aH
	goto D
aF:
	Y = 0
	dA = m.G1
	if dA == 2 {
		goto aH
	}
	ax = c
	Z = k
	ay = e
	K = Y
	az = Y
	bk = Y
aI:
	dL = m.G1
	if dL == 2 {
		goto aJ
	}
	aA = Y
aK:
	dS = m.G1
	if dS == 0 {
		goto aL
	}
	aa = ax
	aC = ay
	L = bk
aM:
	dU = m.G1
	if aa != 0 {
		goto aN
	}
	bl = 1
aO:
	aD = 0
	dV = m.G1
	if base.B2i32(dV == aD)|base.B2i32(aA == aD) != 0 {
		goto aP
	}
	bm = aD
aQ:
	if bm != 0 {
		goto aR
	}
	aE = aC
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	aF = aa
	aG = Z
aU:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aA == 1) != 0 {
		goto aV
	}
	bq = K
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ec = m.G1
	if ec == 1 {
		u = d
		v = e
		w = c
		x = k
		y = r
		z = 2
		goto a
	}
	aH = bv
	goto aG
aH:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 24
	dE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	dG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ax = dF
	Z = dG
	ay = dH
	K = dI
	az = dJ
	bk = dK
	goto aI
i:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bu
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = L
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	bv = 0
	goto h
aJ:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aA = dR
	goto aK
aL:
	dT = m.G0
	l = dT - 32
	m.G0 = l
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax
	aa = base.B2i32(K == aB)
	aC = aB
	L = l
	goto aM
aN:
	bl = dU
	goto aO
aP:
	bm = bl
	goto aQ
aR:
	bn = 0
	m.StepsLeft = b - 1
	dW = Fn4766(m, K, az, bn, -1)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		br = aa
		bs = Z
		bt = aC
		bu = bn
		goto i
	}
	aE = dW
	goto aS
aT:
	bo = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = bo
	aF = L + 8
	aG = bo
	goto aU
aV:
	m.StepsLeft = b - 1
	d0 = Fn7136(m, 4055, aF, aE, aG)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d1 = m.G1
	if d1 == bp {
		br = aF
		bs = aG
		bt = aE
		bu = bp
		goto i
	}
	bq = d0
	goto aW
aX:
	m.G0 = L + 32
	bv = bq
	goto h
E:
	ef = m.G1
	if ef == 2 {
		goto aY
	}
	ad = ab
	aI = k
	aJ = d
	aK = e
aZ:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto a0
	}
	bw = 0
a1:
	if base.B2i32(eo == 0)|base.B2i32(bw == 0) != 0 {
		goto a2
	}
	by = ad
a3:
	ey = m.G1
	if ey == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eI = m.G1
	if eI == 1 {
		u = d
		v = e
		w = ab
		x = k
		y = r
		z = 3
		goto a
	}
	bA = bz
	goto F
aY:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ac)))
	el = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	en = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = ek
	aI = el
	aJ = em
	aK = en
	goto aZ
a5:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aK
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 16
	bz = 0
	goto j
a0:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bw = ev
	goto a1
a2:
	bx = 1
	m.StepsLeft = b - 1
	ew = Fn7002(m, ad, aI, aJ, aK, bx)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bx {
		goto a5
	}
	by = ew
	goto a3
a4:
	bz = by
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = af
	if g == 0 {
		goto k
	}
	if g&3 != 0 {
		goto k
	}
	N = g + 4
c:
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if ag == 0 {
		goto a6
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if eK&8220 != 0 {
		goto a7
	}
	bD = ag
a8:
	bE = bD
a9:
	ah = B + 12
	ai = bE
	goto I
k:
	switch g {
	case 0:
		N = 18652948
		goto c
	default:
	case 2:
		goto ba
	case 6:
		goto bb
	}
	if g&1 != 0 {
		goto bc
	}
	bB = 18654428
bd:
	N = bB
	goto c
bb:
	N = 18652944
	goto c
ba:
	N = 18652940
	goto c
bc:
	bB = 18652876
	goto bd
a6:
	bE = 0
	goto a9
a7:
	bC = ag
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if eL&8220 != 0 {
		bC = aL
		goto be
	}
	bD = aL
	goto a8
J:
	eN = m.G1
	if eN == 2 {
		goto bf
	}
	aj = 1
	aN = ah
	aO = ai
bg:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bh
	}
	bF = 0
bi:
	if base.B2i32(eV == 0)|base.B2i32(bF == 0) != 0 {
		goto bj
	}
	bH = aj
bk:
	e5 = m.G1
	if e5 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ff = m.G1
	if ff == 1 {
		u = ah
		v = ai
		w = af
		x = k
		y = r
		z = 4
		goto a
	}
	aQ = bI
	goto K
bf:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aM)))
	eT = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aj = eS
	aN = eT
	aO = eU
	goto bg
bm:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bG
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aj
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	bI = 0
	goto l
bh:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bF = e2
	goto bi
bj:
	bG = 0
	m.StepsLeft = b - 1
	e3 = Fn4439(m, aj, aN, aO, bG)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bm
	}
	bH = e3
	goto bk
bl:
	bI = bH
	goto l
L:
	m.G0 = B + 16
	m.StepsLeft = b
	return aQ
M:
	fi = *(*int32)(unsafe.Add(a, _consts[28]))
	aR = fi
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, aR, 16842132, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		u = aR
		v = al
		w = am
		x = an
		y = ao
		z = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq, br, bs, bt, aC int32
	var c, aD, p, f, g, h, i, bu, bv, bw, bx, by, bz, bA, w, bB int32
	var bC, aE, x, j, bD, aF, aG, aq, bE, aH, K, bF, bG, bH, bI, bJ int32
	var L, bK, bL, bM, bN, d, aI, aJ, N, bO, bP, bQ, bR, bS, bT, bU int32
	var q, bV, bW, aK, bX, y, r, bY, aL, bZ, aM, b0, b1, s, b2, aN int32
	var b3, ar, aO, as, O, b4, b5, aP, b6, P, b7, Q, at, b8, b9, ca int32
	var z, A, cb, cc, cd, R, ce, cf, cg, ch, aQ, aR, aS, ci, cj, au int32
	var ck, cl, cm, B, C, D, E, cn, co, cp, cq, cr, cs, S, ct, cu int32
	var cv, aT, cw, aU, cx, aV, aW, F, n, cy, aX, cz, aY, cA, cB, cC int32
	var cD, cE, aZ, cF, cG, T, a0, cH, av, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, a1, cQ, cR, aw, cS, a2, cT, cU, ax, cV, cW, cX, cY, cZ, c0 int32
	var a3, c1, c2, c3, a4, a5, c4, U, c5, ay, c6, c7, a6, V, o, t int32
	var u, c8, a7, c9, da, db, dc, dd, G, de, df, dg, dh, di, W, az int32
	var aA, X, a8, dj, dk, dl, dm, dn, do, dp, a9, dq, dr, aB, ds, ba int32
	var dt, du, bb, dv, dw, dx, dy, dz, dA, dB, H, dC, dD, dE, bc, dF int32
	var v, dG, I, dH, dI, dJ, dK, bd, dL, be, bf, bg, Y, J, Z, aa int32
	var ab, ac, dM, ad, ae, af, ag, ah, ai, dN, dO, dP, aj, ak, al, am int32
	var an, ao, ap, dQ, dR, dS, dT, dU, dV, k, dW, dX, dY int32
	l = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	aC = l0
	c = l1
	aD = l
	p = l
	f = l
	g = l
	h = l
	i = l
k:
	bu = m.G1
	if bu == 2 {
		goto l
	}
	w = l
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	x = aC
	j = aD
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	aq = x
q:
	bE = m.G1
	aH = 0
	if base.B2i32(bE == aH)|base.B2i32(w == aH) != 0 {
		goto r
	}
	aU = aq
s:
	cx = m.G1
	if cx == 0 {
		goto t
	}
	F = aU
	n = p
u:
	cy = m.G1
	if F != 0 {
		goto v
	}
	aX = 1
w:
	if aX == 0 {
		Y = F
		J = n
		Z = f
		aa = g
		ab = h
		ac = i
		goto c
	}
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	U = f
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	V = F
	o = g
	t = h
	u = i
A:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	v = V
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	bf = n
	bg = U
E:
	Y = v
	J = bf
	Z = bg
	aa = o
	ab = t
	ac = u
c:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	ad = Y
	ae = J
	af = Z
	ag = aa
	ah = ab
	ai = ac
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(w == 3) != 0 {
		goto G
	}
H:
	dP = m.G1
	if dP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 32
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = bm
	c = bt
	aD = bn
	p = bo
	f = bp
	g = bq
	h = br
	i = bs
	goto k
b:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = ap
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ao
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 32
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
	w = bA
	goto m
n:
	bC = m.G0
	aE = bC - 16
	m.G0 = aE
	x = base.B2i32(c == 0)
	j = aE
	goto o
p:
	if x != 0 {
		ad = x
		ae = p
		af = f
		ag = g
		ah = h
		ai = i
		goto d
	}
	if c&3 != 0 {
		ad = x
		ae = p
		af = f
		ag = g
		ah = h
		ai = i
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = base.B2i32(aF&31 != 5)
	if aF&31 != 5 {
		ad = aG
		ae = p
		af = f
		ag = g
		ah = h
		ai = i
		goto d
	}
	aq = aG
	goto q
r:
	K = 0
	bF = m.G1
	if bF == 2 {
		goto J
	}
	d = c
	aI = K
	aJ = K
	N = K
K:
	bO = m.G1
	if bO == 2 {
		goto L
	}
	q = K
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	y = aI
	r = aJ
O:
	bY = m.G1
	if y != 0 {
		goto P
	}
	aL = 1
Q:
	if aL != 0 {
		goto R
	}
	as = y
	O = N
S:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(q == 1) != 0 {
		goto T
	}
	P = as
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
	Q = P
	at = O
e:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	z = Q
	A = at
X:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(q == 2) != 0 {
		goto Y
	}
	R = d
Z:
	ce = m.G1
	if ce == 0 {
		goto aa
	}
ab:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(q == 3) != 0 {
		goto ac
	}
ad:
	ch = m.G1
	if ch == 0 {
		goto ae
	}
	aQ = R
	aR = z
	aS = A
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
	au = aQ
ah:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(q == 4) != 0 {
		goto ai
	}
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		aj = aq
		ak = p
		al = f
		am = g
		an = h
		ao = i
		ap = 0
		goto b
	}
	aU = aT
	goto s
J:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	bL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d = bK
	aI = bN
	aJ = bL
	N = bM
	goto K
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = D
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	aT = 0
	goto f
L:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	q = bU
	goto M
N:
	bW = m.G0
	aK = bW - 16
	m.G0 = aK
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	y = base.B2i32(uint32(bX&532676608) < 12582912)
	r = aK
	goto O
P:
	aL = bY
	goto Q
R:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(q == aM) != 0 {
		goto al
	}
	s = y
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	aO = N
ao:
	as = s
	O = aO
	goto S
al:
	m.StepsLeft = b - 1
	b0 = Fn2637(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		B = d
		C = y
		D = N
		E = 0
		goto a
	}
	s = b0
	goto am
an:
	aN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	b3 = base.B2i32(aN != 1)
	if aN != 1 {
		Q = s
		at = b3
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn1916(m, s)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		Q = s
		at = ar
		goto e
	}
	aO = ar
	goto ao
T:
	m.StepsLeft = b - 1
	b5 = Fn5969(m, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b6 = m.G1
	if b6 == aP {
		B = d
		C = as
		D = O
		E = aP
		goto a
	}
	P = b5
	goto U
V:
	if P == 0 {
		aQ = d
		aR = P
		aS = O
		goto af
	}
	m.G0 = r + 16
	aT = d
	goto f
W:
	b9 = *(*int32)(unsafe.Add(a, _consts[70]))
	ca = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	z = ca
	A = b9
	goto X
Y:
	m.StepsLeft = b - 1
	cc = Fn6014(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		B = d
		C = z
		D = A
		E = 2
		goto a
	}
	R = cc
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, A, 16960164, r)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		B = R
		C = z
		D = A
		E = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cj
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = au
		C = aR
		D = aS
		E = 4
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aV
	aW = 0
	F = base.B2i32(aV <= aW)
	n = aW
	goto u
v:
	aX = cy
	goto w
x:
	aY = 0
	cA = m.G1
	if cA == 2 {
		goto ap
	}
	T = c
	a0 = aY
aq:
	cH = m.G1
	if cH != 0 {
		goto ar
	}
	av = 0
as:
	cI = m.G1
	cJ = m.G1
	if cJ == 2 {
		goto at
	}
	a1 = aY
au:
	if base.B2i32(cI == 0)|base.B2i32(a1 == 0) != 0 {
		goto av
	}
	aw = T
aw:
	cS = m.G1
	if cS == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	c4 = m.G1
	if c4 == a5 {
		aj = F
		ak = n
		al = f
		am = g
		an = h
		ao = i
		ap = a5
		goto b
	}
	U = a4
	goto y
ay:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = T
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = av
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	a4 = 0
	goto g
ap:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cG = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	T = cF
	a0 = cG
	goto aq
ar:
	av = a0
	goto as
at:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a1 = cP
	goto au
av:
	m.StepsLeft = b - 1
	cQ = Fn1919(m, T)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ay
	}
	aw = cQ
	goto aw
ax:
	if aw < 0 {
		ax = av
		goto h
	}
	a2 = aw & 16777215
	cT = *(*int32)(unsafe.Add(a, _consts[24]))
	if cT <= a2 {
		ax = 0
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a2<<4)+uint32(_consts[25])))
	ax = cU
h:
	a4 = ax
	goto g
z:
	ay = c + 16
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c6&32 != 0 {
		goto az
	}
	a6 = ay
aA:
	V = a6
	o = ay
	t = j + 12
	u = j + 8
	goto A
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	a6 = c7
	goto aA
B:
	a7 = 0
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	W = V
	az = t
	aA = u
	X = U
	a8 = a7
aC:
	dj = m.G1
	if dj == 2 {
		goto aD
	}
	a9 = a7
aE:
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	aB = a8
aG:
	ds = m.G1
	ba = 0
	if base.B2i32(ds == ba)|base.B2i32(a9 == ba) != 0 {
		goto aH
	}
	bb = W
aI:
	dv = m.G1
	if dv == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dF = m.G1
	if dF == 1 {
		aj = V
		ak = n
		al = U
		am = o
		an = t
		ao = u
		ap = 2
		goto b
	}
	v = bc
	goto C
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	df = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	di = *(*int32)(unsafe.Add(a, uint32(G)+16))
	W = de
	az = df
	aA = dg
	X = dh
	a8 = di
	goto aC
aK:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = 0
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(H))) = W
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aB
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	bc = 0
	goto i
aD:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a9 = dp
	goto aE
aF:
	m.StepsLeft = b - 1
	dr = Fn1915(m, X)
	a = m.M
	b = m.StepsLeft
	aB = base.B2i32(2 < uint32(dr))
	goto aG
aH:
	m.StepsLeft = b - 1
	dt = Fn2664(m, W, az, aA, aB, X)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto aK
	}
	bb = dt
	goto aI
aJ:
	bc = bb
	goto i
D:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I <= 0 {
		Y = v
		J = n
		Z = I
		aa = o
		ab = t
		ac = u
		goto c
	}
	if I == 1 {
		goto aL
	}
aM:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dJ&32 != 0 {
		goto aN
	}
	bd = o
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(dI+v) < uint32(bd+dL) {
		goto aP
	}
	be = 0
aQ:
	bf = be
	bg = I
	goto E
aL:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dH == 47 {
		Y = v
		J = n
		Z = I
		aa = o
		ab = t
		ac = u
		goto c
	}
	goto aM
aN:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = dK
	goto aO
aP:
	be = 6
	goto aQ
F:
	m.G0 = j + 16
	m.StepsLeft = b
	return J
G:
	m.StepsLeft = b - 1
	Fn2348(m, c, 5)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		aj = ad
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = 3
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, J, K, L, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var g, h, q, i, f, k, l, n, v, Y, Z, aa, ab, ac, ad, ae int32
	var r, af, ag, o, w, ah, x, s, ai, aj, t, ak, al, p, am, an int32
	var y, ao, b, ap, z, A, aq, ar, j, B, C, D, E, as, F, G int32
	var H, at, au, av, aw, ax, ay, e, az, aA, aB int32
	var I, aC, aD, aE, aF, aG, aH, aI, aJ int64
	u = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	g = l0
	h = l1
	q = l2
	i = l3
	f = l4
	k = l5
	l = l6
	n = l7
	v = u
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	r = u
e:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto f
	}
	o = base.B2i32(h == 0)
g:
	if o != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
	E = i
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 36
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = P
	h = X
	q = Q
	i = R
	f = S
	k = T
	l = U
	n = V
	v = W
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 36
	m.StepsLeft = c
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto e
f:
	o = v
	goto g
h:
	w = af
	goto i
j:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(r == x) != 0 {
		goto m
	}
	t = o
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	p = h
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	b = p
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	D = i
t:
	E = D
	goto k
m:
	s = 1
	m.StepsLeft = c - 1
	ai = Fn4578(m, g, h, s, f, s)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == s {
		F = h
		G = o
		H = 0
		goto a
	}
	t = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(g+204)))
	p = al
	goto p
q:
	m.StepsLeft = c - 1
	an = Fn4221(m, p, 2, 84)
	a = m.M
	c = m.StepsLeft
	y = 1
	ao = m.G1
	if ao == y {
		F = p
		G = t
		H = y
		goto a
	}
	b = an
	goto r
s:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = I
	*(*int64)(unsafe.Add(a, uint32(b+12))) = I
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	aC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+32))) = i
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	z = g + 208
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ar<<15
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aJ
	j = b
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B&32512 != 4608 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if C != 0 {
		j = C
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = B | 128
	D = j
	goto t
l:
	m.StepsLeft = c
	return E
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, J, K, L, N, O, d, P, Q, R, S, T, U, V, W, X int32
	var g, h, q, i, f, k, l, n, v, Y, Z, aa, ab, ac, ad, ae int32
	var r, af, ag, o, w, ah, x, s, ai, aj, t, ak, al, p, am, an int32
	var y, ao, b, ap, z, A, aq, ar, j, B, C, D, E, as, F, G int32
	var H, at, au, av, aw, ax, ay, e, az, aA, aB int32
	var I, aC, aD, aE, aF, aG, aH, aI, aJ int64
	u = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	g = l0
	h = l1
	q = l2
	i = l3
	f = l4
	k = l5
	l = l6
	n = l7
	v = u
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	r = u
e:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto f
	}
	o = base.B2i32(h == 0)
g:
	if o != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
	E = i
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 36
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = P
	h = X
	q = Q
	i = R
	f = S
	k = T
	l = U
	n = V
	v = W
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = H
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = G
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 36
	m.StepsLeft = c
	return 0
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto e
f:
	o = v
	goto g
h:
	w = af
	goto i
j:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(r == x) != 0 {
		goto m
	}
	t = o
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	p = h
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	b = p
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	D = i
t:
	E = D
	goto k
m:
	s = 1
	m.StepsLeft = c - 1
	ai = Fn4578(m, g, h, s, f, s)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == s {
		F = h
		G = o
		H = 0
		goto a
	}
	t = ai
	goto n
o:
	al = *(*int32)(unsafe.Add(a, uint32(g+204)))
	p = al
	goto p
q:
	m.StepsLeft = c - 1
	an = Fn4221(m, p, 3, 84)
	a = m.M
	c = m.StepsLeft
	y = 1
	ao = m.G1
	if ao == y {
		F = p
		G = t
		H = y
		goto a
	}
	b = an
	goto r
s:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = I
	*(*int64)(unsafe.Add(a, uint32(b+12))) = I
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 768
	aC = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+32))) = i
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = t
	z = g + 208
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ar<<15
	aE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b+60))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aJ
	j = b
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B&32512 != 4608 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if C != 0 {
		j = C
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = B | 128
	D = j
	goto t
l:
	m.StepsLeft = c
	return E
}
func Fn4605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, av, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, l, n, o, A, p, g, B, k, C, R, aK, aL, aM, aN, aO int32
	var aP, aQ, D, aR, r, aS, aT, S, T, E, aU, U, j, aV, aW, aX int32
	var aY, aZ, h, a0, a1, a2, a3, a4, a5, a6, a7, a8, c, q, F, s int32
	var G, V, W, X, H, a9, ba, bb, bc, bd, be, bf, I, bg, bh, Y int32
	var bi, bj, bk, Z, aa, bl, bm, t, u, J, K, bn, ab, bo, bp, ac int32
	var bq, ad, br, bs, ae, bt, bu, bv, v, L, N, O, bw, bx, af, by int32
	var ag, bz, ah, ai, aj, ak, al, bA, bB, bC, bD, bE, bF, i, bG, bH int32
	var bI, bJ, w, bK, bL, am, bM, P, Q, x, bN, bO, an, bP, b, bQ int32
	var ao, ap, bR, bS, y, bT, bU, aq, ar, as, at, bV, bW, bX, bY, bZ int32
	var b0, f, b1, b2, b3 int32
	var au, b4, b5, b6, b7 int64
	z = 0
	av = m.G1
	if av == 2 {
		goto e
	}
	l = l0
	n = l1
	o = l2
	A = l3
	p = l4
	g = l5
	B = l6
	k = l7
	C = z
	R = z
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	D = z
h:
	aR = m.G1
	if aR != 0 {
		goto i
	}
	r = base.B2i32(p == 0)
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	E = r
l:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(D == U) != 0 {
		goto m
	}
n:
	w = E
a:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	P = n
	Q = C
	x = w
p:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(D == 1) != 0 {
		goto q
	}
	b = P
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 40
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	l = aA
	n = aB
	o = aC
	A = aD
	p = aE
	g = aF
	B = aG
	k = aH
	C = aJ
	R = aI
	goto f
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = at
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ar
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 40
	m.StepsLeft = d
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	D = aQ
	goto h
i:
	r = R
	goto j
k:
	if r != 0 {
		w = r
		goto a
	}
	aT = base.B2i32(g == 0)
	if g == 0 {
		w = aT
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = base.B2i32(S&32512 != 20224)
	if S&32512 != 20224 {
		w = T
		goto a
	}
	E = T
	goto l
m:
	j = 0
	aV = m.G1
	if aV == 2 {
		goto t
	}
	c = l
	q = j
	F = 16832042
	s = j
	G = j
	V = j
	W = j
	X = j
	H = j
u:
	a9 = m.G1
	if a9 == 2 {
		goto v
	}
	I = j
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	t = q
	u = V
	J = W
	K = X
y:
	bn = m.G1
	ab = 0
	if base.B2i32(bn == ab)|base.B2i32(I == ab) != 0 {
		goto z
	}
	ac = t
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	v = c
	L = ac
	N = G
	O = H
C:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(I == 1) != 0 {
		goto D
	}
	ag = v
E:
	bz = m.G1
	if bz == 0 {
		goto F
	}
c:
	bJ = m.G1
	if bJ == 1 {
		aq = n
		ar = C
		as = E
		at = 0
		goto b
	}
	goto n
t:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 36
	aZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a0
	q = a8
	F = a1
	s = a2
	G = a3
	V = a4
	W = a5
	X = a6
	H = a7
	goto u
d:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = al
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ak
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 36
	goto c
v:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	I = bf
	goto w
x:
	bh = m.G0
	Y = bh - 16
	m.G0 = Y
	if q != 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Z = bj - bk
	aa = c + 144
H:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(c+180)))
	t = bm
	u = Y
	J = Z
	K = bl
	goto y
G:
	bi = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Z = bi
	aa = q + 8
	goto H
z:
	m.StepsLeft = d - 1
	bo = Fn3384(m, t)
	a = m.M
	d = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		ah = c
		ai = t
		aj = G
		ak = H
		al = 0
		goto d
	}
	ac = bo
	goto A
B:
	ad = c + 240
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bs = br | 4096
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	ae = c + 260
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	bu = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bv = *(*int32)(unsafe.Add(a, uint32(c+156)))
	v = bv
	L = ae
	N = bt
	O = bu
	goto C
D:
	m.StepsLeft = d - 1
	bx = Fn2344(m, N, O, K, J, v, F, s)
	a = m.M
	d = m.StepsLeft
	af = 1
	by = m.G1
	if by == af {
		ah = v
		ai = L
		aj = N
		ak = O
		al = af
		goto d
	}
	ag = bx
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = ag
	m.G0 = u + 16
	goto c
o:
	bL = base.B2i32(n == 150)
	if n == 150 {
		goto I
	}
	am = 36
J:
	bM = *(*int32)(unsafe.Add(a, uint32(l+204)))
	P = bL
	Q = bM
	x = am
	goto p
I:
	am = 40
	goto J
q:
	m.StepsLeft = d - 1
	bO = Fn4221(m, Q, x, 36)
	a = m.M
	d = m.StepsLeft
	an = 1
	bP = m.G1
	if bP == an {
		aq = P
		ar = Q
		as = x
		at = an
		goto b
	}
	b = bO
	goto r
s:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = au
	*(*int64)(unsafe.Add(a, uint32(b+12))) = au
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x << 8 & 32512
	b4 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = b5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	ao = l + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ap
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR&32767 | bS<<15
	if g == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g+28))) = b
	b6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g+4))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g+12))) = b7
	y = g
L:
	if o != 0 {
		goto M
	}
N:
	m.StepsLeft = d
	return y
K:
	y = b
	goto L
M:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bT&32767 | bU&-32768
	goto N
}
func Fn4685(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, be, bf, bg, bh, bi, d, bj, bk, bl, bm, bn, bo, bp, i, e int32
	var al, am, an, J, ao, bq, br, bs, bt, bu, bv, bw, K, bx, by, ap int32
	var aq, L, j, k, bz, bA, N, ar, as, at, bB, v, w, x, au, av int32
	var bC, aw, ax, bD, bE, ay, bF, bG, az, aA, aB, aC, O, P, bH, bI int32
	var bJ, aD, aE, Q, aF, l, aG, R, n, bK, aH, c, y, bL, bM, aI int32
	var bN, z, bO, S, o, bP, T, aJ, bQ, bR, U, aK, bS, bT, V, aL int32
	var bU, bV, aM, A, bW, W, B, aN, bX, bY, X, aO, bZ, b0, b1, Y int32
	var C, b2, Z, p, b3, aa, aP, b4, b5, ab, aQ, b6, b7, ac, aR, b8 int32
	var b9, aS, D, ca, ad, aT, E, F, cb, ae, cc, cd, ce, cf, cg, q int32
	var ch, ci, cj, ck, cl, G, H, I, r, aU, cm, cn, co, cp, cq, cr int32
	var cs, af, ct, cu, aV, cv, cw, h, aW, cx, cy, aX, aY, cz, cA, ag int32
	var cB, cC, cD, ah, ai, aj, cE, ak, cF, cG, cH, aZ, a0, a1, a2, a3 int32
	var cI, cJ, cK, cL, cM, cN, s, cO, cP, cQ, a4, cR, t, u, cS, a5 int32
	var a6, cT, a7, a8, a9, ba, bb, bc, bd, cU, cV, cW, cX, cY, cZ, f int32
	var c0, c1, c2 int32
	_ = cF
	g = 0
	be = m.G1
	if be == 2 {
		goto l
	}
	i = l0
	e = l1
	al = g
	am = g
	an = g
	J = g
	ao = g
m:
	bq = m.G1
	if bq == 2 {
		goto n
	}
	K = g
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	L = al
	j = an
	k = ao
q:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto r
	}
	if L != 0 {
		goto b
	}
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(j+N)))
	as = e + N
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	bB = *(*int32)(unsafe.Add(a, uint32(at+N)))
	v = at
	w = ar
	x = as
	au = base.B2i32(ar == bB)
s:
	if au != 0 {
		goto t
	}
	av = 1
u:
	if av != 0 {
		goto v
	}
	aC = e
	O = v
	P = j
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	aD = aC
	aE = P
	Q = x
y:
	aF = i
	l = aD
	aG = O
	R = w
	n = aE
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto A
	}
	c = aF
	y = aG
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	E = c
	F = y
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(K == 1) != 0 {
		goto E
	}
F:
	t = E
	u = F
a:
	cS = m.G1
	if cS == 0 {
		goto G
	}
b:
	cT = m.G1
	if cT == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
l:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i = bj
	e = bk
	al = bl
	am = bp
	an = bm
	J = bn
	ao = bo
	goto m
d:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bd
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ba
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 28
	m.StepsLeft = b
	return
n:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	K = bw
	goto o
p:
	by = m.G0
	ap = by - 16
	m.G0 = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	L = base.B2i32(aq == 0)
	j = aq
	k = ap
	goto q
r:
	v = L
	w = am
	x = J
	au = J
	goto s
t:
	av = bz
	goto u
v:
	bC = m.G1
	aw = 0
	if base.B2i32(bC == aw)|base.B2i32(K == aw) != 0 {
		goto J
	}
K:
	bE = m.G1
	if bE != 0 {
		goto L
	}
	ay = e + 8
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	az = ay
	aA = bF
	aB = bG
M:
	aC = az
	O = aB
	P = aA
	goto w
J:
	ax = 0
	m.StepsLeft = b - 1
	Fn4696(m, i, 16800816, ax)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		a7 = i
		a8 = e
		a9 = v
		ba = w
		bb = j
		bc = x
		bd = ax
		goto d
	}
	goto K
L:
	az = e
	aA = j
	aB = v
	goto M
x:
	if w <= 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = bJ
	aE = bI
	Q = i + 148
	goto y
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	c = aH
	y = base.B2i32(aH == 0)
	goto B
C:
	if y != 0 {
		t = c
		u = y
		goto a
	}
	bM = base.B2i32(c == 3889)
	if c == 3889 {
		t = c
		u = bM
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	bN = base.B2i32(aI < 0)
	if aI < 0 {
		t = c
		u = bN
		goto a
	}
	if uint32(c) < 175 {
		goto c
	}
	if c&14 != 0 {
		goto c
	}
	z = 0
	bO = m.G0
	S = bO - 16
	if 174 < uint32(c) {
		goto N
	}
	o = c
O:
	if o == 0 {
		W = z
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(bP) <= uint32(o) {
		W = z
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	aJ = T + 20
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(T+16))))
	if bQ&1 == 0 {
		goto P
	}
	U = aJ
Q:
	aK = int32(uint32(o) >> 9)
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(bS) <= uint32(aK) {
		A = z
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bT+aK<<2)))
	if V == 0 {
		A = z
		goto f
	}
	aL = V + 20
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if bU&1 != 0 {
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bV
S:
	A = aM + o&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = S + 12
	if A == 0 {
		goto T
	}
	bW = *(*int32)(unsafe.Add(a, uint32(A+4)))
	W = bW
e:
	B = W
U:
	if B == 0 {
		goto c
	}
	aN = B + 16
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bX&32 != 0 {
		goto V
	}
	X = aN
W:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bZ = base.B2i32(aO == 95)
	if aO == 95 {
		t = bZ
		u = X
		goto a
	}
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	C = 0
	b2 = m.G0
	Z = b2 - 16
	if 174 < uint32(Y) {
		goto X
	}
	p = Y
Y:
	if p == 0 {
		ad = C
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(b3) <= uint32(p) {
		ad = C
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	aP = aa + 20
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+16))))
	if b4&1 == 0 {
		goto Z
	}
	ab = aP
aa:
	aQ = int32(uint32(p) >> 9)
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(b6) <= uint32(aQ) {
		D = C
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(b7+aQ<<2)))
	if ac == 0 {
		D = C
		goto h
	}
	aR = ac + 20
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if b8&1 != 0 {
		goto ab
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = b9
ac:
	D = aS + p&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Z + 12
	if D == 0 {
		goto ad
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ad = ca
g:
	aT = ad
ae:
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	E = b0
	F = b1
	goto D
N:
	o = int32(uint32(c) >> 4)
	goto O
P:
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	U = bR
	goto Q
R:
	aM = aL
	goto S
T:
	B = 0
	goto U
V:
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	X = bY
	goto W
X:
	p = int32(uint32(Y) >> 4)
	goto Y
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ab = b5
	goto aa
ab:
	aS = aR
	goto ac
ad:
	aT = 0
	goto ae
E:
	ae = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	G = E
	H = F
	I = 16960424
	r = k
	aU = ae
ag:
	cm = m.G1
	if cm == 2 {
		goto ah
	}
	af = ae
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	h = aU
	aW = ae
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
am:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)|base.B2i32(af == aX) != 0 {
		goto an
	}
	ag = r
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	ah = G
	ai = H
	aj = I
aq:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(af == 1) != 0 {
		goto ar
	}
i:
	cH = m.G1
	if cH == 0 {
		goto as
	}
j:
	a4 = 1
	cR = m.G1
	if cR == a4 {
		a7 = E
		a8 = l
		a9 = F
		ba = R
		bb = n
		bc = Q
		bd = a4
		goto d
	}
	goto F
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 20
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	G = ch
	H = ci
	I = cj
	r = ck
	aU = cl
	goto ag
k:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a3
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = h
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	goto j
ah:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ai
aj:
	cu = m.G0
	aV = cu - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	cv = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = aV
	aW = base.B2i32(cw == 2)
	goto ak
al:
	if aW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	goto am
an:
	aY = 0
	m.StepsLeft = b - 1
	cz = Fn2352(m, aY, G, H, I, r)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aZ = G
		a0 = H
		a1 = I
		a2 = r
		a3 = aY
		goto k
	}
	ag = cz
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ag
	cD = *(*int32)(unsafe.Add(a, _consts[73]))
	ah = cD
	ai = h + 12
	aj = cC
	goto aq
ar:
	ak = 1
	m.StepsLeft = b - 1
	cF = Fn7065(m, aj, ah, ak, ai)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ak {
		aZ = ah
		a0 = ai
		a1 = aj
		a2 = ag
		a3 = ak
		goto k
	}
	goto i
as:
	m.G0 = h + 16
	goto j
G:
	a5 = 4
	a6 = R - 1
	if a6 != 0 {
		aF = t
		l = l + a5
		aG = u
		R = a6
		n = n + a5
		goto z
	}
	goto b
H:
	m.G0 = k + 16
	goto I
}
func Fn4711(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, e, I, J int32
	var K, L, N, az, aA, aB, aC, aD, aE, aF, w, aG, aH, n, aI, O int32
	var P, Q, aJ, x, k, y, c, o, aK, z, R, S, aL, A, T, U int32
	var V, W, f, p, aM, aN, q, aO, l, aP, X, aQ, aR, r, aS, Y int32
	var B, aT, s, Z, C, D, aa, ab, aU, i, ac, ad, E, F, aV, ae int32
	var t, af, aW, ag, u, G, aX, aY, ah, aZ, H, a0, v, a1, ai, d int32
	var a2, aj, a3, ak, al, am, an, a4, a5, a6, a7, a8, a9, j, ba, bb int32
	var bc int32
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	e = l0
	I = g
	J = g
	K = g
	L = g
	N = g
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	w = g
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	n = I
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	x = n
	k = J
	y = K
	c = L
	o = N
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	V = x
m:
	W = V
	f = k
	p = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto o
	}
	q = W
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	l = q
r:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(w == X) != 0 {
		goto s
	}
	r = p
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	Y = l
	B = r
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	D = Y
	aa = f
	ab = B
x:
	aU = m.G1
	if aU == 0 {
		d = D
		goto a
	}
	i = D
	ac = aa
	ad = ab
y:
	E = ac
	F = ad
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto A
	}
	u = E
	G = F
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
	H = G
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	v = i
b:
	a1 = m.G1
	if a1 != 0 {
		goto F
	}
	ai = 2
G:
	d = ai
a:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
I:
	aj = d
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = at
	I = au
	J = av
	K = ay
	L = aw
	N = ax
	goto e
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = an
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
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
	w = aF
	goto g
h:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aH
	goto i
j:
	if n != 0 {
		aj = n
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	P = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	x = base.B2i32(Q != aJ)
	k = P
	y = O
	c = O + P
	o = Q
	goto k
l:
	if x == 0 {
		goto L
	}
	U = base.B2i32(uint32(k) < uint32(c))
	if U == 0 {
		goto M
	}
	V = U
	goto m
L:
	if uint32(c) <= uint32(k) {
		goto N
	}
	z = k
	R = y
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aL = base.B2i32(S < 0)
	if S < 0 {
		v = aL
		goto b
	}
	A = 1
	T = R - A
	if T != 0 {
		z = z + A
		R = T
		goto O
	}
	d = A
	goto a
N:
	d = 1
	goto a
M:
	d = 1
	goto a
o:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = base.B2i32(0 <= aN)
	goto p
q:
	if q != 0 {
		Y = q
		B = p
		goto v
	}
	l = 3
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn1960(m, f, c, o)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ak = l
		al = f
		am = p
		an = 0
		goto c
	}
	r = aQ
	goto t
u:
	if r <= 0 {
		d = l
		goto a
	}
	i = l
	ac = f
	ad = r
	goto y
w:
	s = 1
	Z = f + s
	C = B - s
	if C != 0 {
		W = s
		f = Z
		p = C
		goto n
	}
	D = s
	aa = Z
	ab = C
	goto x
A:
	ae = E + F
	if uint32(c) <= uint32(ae) {
		v = i
		goto b
	}
	t = ae
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aW = base.B2i32(af < 0)
	if af < 0 {
		goto Q
	}
	ag = t + 1
	if c != ag {
		t = ag
		goto P
	}
	v = i
	goto b
Q:
	u = t
	G = aW
	goto B
C:
	m.StepsLeft = b - 1
	aY = Fn1960(m, u, c, o)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		ak = i
		al = u
		am = G
		an = ah
		goto c
	}
	H = aY
	goto D
E:
	if H <= 0 {
		d = i
		goto a
	}
	E = u
	F = H
	goto z
F:
	ai = v
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto I
K:
	m.StepsLeft = b
	return aj
}
func Fn4804(m *base.Module, l0 int32) int32 {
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
	bP = *(*int32)(unsafe.Add(a, _consts[20]))
	w = bP
	i = az
	goto T
ab:
	az = int32(uint32(ay)>>15) & 127
	goto ac
U:
	m.StepsLeft = b - 1
	bR = Fn1414(m, w, i)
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
	Fn1418(m, c, 0, i, T, c)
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
	cg = Fn4782(m, z, 0)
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
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	B = cI
	C = aX ^ s - aX
	goto aq
ar:
	ae = 1
	m.StepsLeft = b - 1
	cK = Fn1604(m, B, ae, ae)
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
	dh = *(*int32)(unsafe.Add(a, _consts[20]))
	F = dh
	goto aE
aF:
	m.StepsLeft = b - 1
	dj = Fn1414(m, F, g)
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
	Fn1418(m, d, 0, g, E, d)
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
func Fn4839(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ax == 17997472 {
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
	if ay == 17997600 {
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
	cP = Fn7084(m, c, 3569, bk)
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
	cT = Fn5890(m, 16877742, 27)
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
	cW = *(*int32)(unsafe.Add(a, _consts[28]))
	R = cW
	goto ae
af:
	m.StepsLeft = b - 1
	cY = Fn2349(m, R, Q)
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
	Fn2474(m, S)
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
	df = *(*int32)(unsafe.Add(a, _consts[74]))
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
	x = 2857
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
	dD = Fn4766(m, x, aD, bs, -1)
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
	bt = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bt
	aJ = y + 8
	aK = bt
	goto aA
aB:
	m.StepsLeft = b - 1
	dH = Fn7136(m, 4055, aJ, aI, aK)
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
	if aN == 17997472 {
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
	if aO == 17997600 {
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
	ek = Fn7084(m, d, 3569, bK)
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
	eo = Fn5890(m, 16877742, 27)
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
	er = *(*int32)(unsafe.Add(a, _consts[28]))
	ag = er
	goto aV
aW:
	m.StepsLeft = b - 1
	et = Fn2349(m, ag, af)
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
	Fn2474(m, ah)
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
	e2 = Fn1414(m, ap, h)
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
	Fn1418(m, e, 0, h, ao, e)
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
	fo = *(*int32)(unsafe.Add(a, _consts[74]))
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
	B = 2922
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
	fM = Fn4766(m, B, a1, b0, -1)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = b1
	a7 = C + 8
	a8 = b1
	goto bx
by:
	m.StepsLeft = b - 1
	fQ = Fn7136(m, 4055, a7, a6, a8)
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
func Fn4863(m *base.Module, l0 int32, l1 int32) int32 {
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
	bn = *(*int32)(unsafe.Add(a, _consts[75]))
	s = bn
	t = ak
	goto U
V:
	if s == 0 {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, _consts[76]))
	if bp == 0 {
		L = s
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = al
	u = al
	goto W
ab:
	L = 18637072
	goto f
X:
	m.StepsLeft = c - 1
	br = Fn7216(m, u)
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
	bL = Fn5818(m, x, n, o)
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
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bY = Fn4891(m, o)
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
	b2 = Fn4915(m, 16791677)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[77]))
	N = d + 4
	p = b5
	goto an
ao:
	aC = 2
	m.StepsLeft = b - 1
	b7 = Fn4440(m, aC, N, p)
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
	Fn2474(m, O)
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
	Fn2483(m, af)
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
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cM = Fn4891(m, u)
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
	cQ = Fn4915(m, 16791677)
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
	cT = *(*int32)(unsafe.Add(a, _consts[77]))
	R = e + 4
	v = cT
	goto aM
aN:
	aM = 2
	m.StepsLeft = b - 1
	cV = Fn4440(m, aM, R, v)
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
	Fn2474(m, S)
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
	Fn2483(m, aj)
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
	df = Fn4254(m, T)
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
	aT = *(*int32)(unsafe.Add(a, _consts[17]))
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
	dB = Fn4891(m, A)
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
	dF = Fn4915(m, 16791677)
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
	dI = *(*int32)(unsafe.Add(a, _consts[77]))
	X = f + 4
	B = dI
	goto bb
bc:
	aY = 2
	m.StepsLeft = b - 1
	dK = Fn4440(m, aY, X, B)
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
	Fn2474(m, Y)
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
	Fn2483(m, an)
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
	Fn6954(m, ao, 0, a3)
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
func Fn5101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, t, h, E int32
	var F, u, v, ar, as, at, au, av, aw, ax, w, ay, az, G, H, I int32
	var aA, aB, x, J, K, aC, L, i, j, k, c, aD, N, O, aE, l int32
	var n, o, p, aF, P, aG, aH, y, aI, aJ, aK, Q, z, q, R, aL int32
	var S, aM, aN, aO, aP, T, g, U, A, B, aQ, aR, r, C, aS, aT int32
	var V, aU, W, aV, aW, aX, X, D, aY, Y, aZ, a0, a1, s, a2, Z int32
	var aa, ab, ac, ad, ae, af, a3, a4, a5, a6, a7, a8, e, a9, ba, bb int32
	f = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	t = l0
	h = l1
	E = f
	F = f
	u = f
	v = f
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	w = f
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	i = t
	j = h
	k = E
	c = F
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	l = i
	n = j
	o = k
	p = u
k:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(w == P) != 0 {
		goto l
	}
	y = n
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	Q = l
	z = y
	q = o
	R = p
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	g = Q
	U = z
	A = R
	B = v
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	r = q
	C = B
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	W = r
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	X = g
w:
	D = X
b:
	aY = m.G1
	if aY == 0 {
		goto x
	}
y:
	s = D
a:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = al
	h = aq
	E = am
	F = an
	u = ao
	v = ap
	goto e
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = af
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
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
	w = ax
	goto g
h:
	az = m.G0
	G = 16
	H = az - G
	m.G0 = H
	I = h + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
	if aA&1 == 0 {
		goto A
	}
	x = I
B:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	K = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if K != 0 {
		goto C
	}
	L = 0
D:
	i = base.B2i32(L != J)
	j = J
	k = x
	c = H
	goto i
A:
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	x = aB
	goto B
C:
	aC = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = aC
	goto D
j:
	if i != 0 {
		Q = i
		z = j
		q = k
		R = u
		goto o
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if O == 0 {
		s = N
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = N
	n = O
	o = aE
	p = c + 8
	goto k
l:
	m.StepsLeft = b - 1
	aG = Fn5818(m, n, o, p)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		aa = l
		ab = n
		ac = o
		ad = p
		ae = v
		af = 0
		goto c
	}
	y = aG
	goto m
n:
	if y == 0 {
		s = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+8))))
	s = aK
	goto a
p:
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	if S != 0 {
		goto E
	}
F:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	g = 1
	U = z - -64
	A = T
	B = base.B2i32(T == 0)
	goto q
E:
	aM = *(*int32)(unsafe.Add(a, uint32(S+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+320))) = uint8(aO)
	goto F
r:
	if B != 0 {
		D = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = aR
	C = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	aT = Fn5818(m, A, r, C)
	a = m.M
	b = m.StepsLeft
	V = 1
	aU = m.G1
	if aU == V {
		aa = g
		ab = U
		ac = r
		ad = A
		ae = C
		af = V
		goto c
	}
	W = aT
	goto u
v:
	if W == 0 {
		D = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	X = aX
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if Y != 0 {
		goto G
	}
H:
	goto y
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+320))) = uint8(a1)
	goto H
z:
	m.G0 = c + 16
	if s&1 != 0 {
		goto I
	}
	Z = 0
J:
	m.StepsLeft = b
	return Z
I:
	Z = 6
	goto J
}
func Fn5125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, l, N, O int32
	var P, n, o, am, an, ao, ap, aq, ar, as, p, at, au, Q, av, aw int32
	var G, R, c, d, h, i, ax, ay, az, S, T, H, e, s, j, aA int32
	var t, I, J, aB, U, aC, aD, V, aE, W, aF, K, X, aG, Y, Z int32
	var L, q, u, aH, aI, aa, aJ, v, aK, aL, aM, r, w, x, y, z int32
	var aN, aO, aP, A, B, C, D, E, F, aQ, aR, aS, aT, aU, aV, k int32
	var aW, aX, aY int32
	f = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	l = l0
	N = f
	O = f
	P = f
	n = f
	o = f
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	p = f
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	c = l
	d = N
	h = O
	i = P
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	H = h
	e = i
	s = n
	j = o
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	J = H
l:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(p == U) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	V = J
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	L = c
	q = V
	u = s
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	v = L
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	r = v
	w = q
	x = e
	y = u
	z = j
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 3) != 0 {
		goto x
	}
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+20))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = ag
	N = al
	O = ah
	P = ai
	n = aj
	o = ak
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = F
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto f
g:
	au = m.G0
	Q = au - 16
	m.G0 = Q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if av&32 != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+20)))
	G = aw
B:
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	c = R
	d = Q
	h = base.B2i32(R == 0)
	i = G
	goto h
A:
	G = l + 12
	goto B
i:
	if h != 0 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	if c&3 != 0 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		r = c
		w = h
		x = i
		y = n
		z = o
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	H = T
	e = az
	s = S
	j = T
	goto j
k:
	t = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17998272 {
		V = t
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if I != 0 {
		t = I
		goto C
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, j, 17998272)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		A = c
		B = J
		C = e
		D = s
		E = j
		F = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = c + 20
	if s&1 == 0 {
		goto D
	}
	K = W
E:
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	Y = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	L = Z
	q = X
	u = Y
	goto r
D:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	K = aF
	goto E
s:
	m.StepsLeft = b - 1
	aI = Fn4991(m, q, e, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aJ = m.G1
	if aJ == aa {
		A = L
		B = q
		C = e
		D = u
		E = j
		F = aa
		goto a
	}
	v = aI
	goto t
u:
	m.StepsLeft = b - 1
	Fn4987(m, d, v, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		A = v
		B = q
		C = e
		D = u
		E = j
		F = 2
		goto a
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
x:
	m.StepsLeft = b - 1
	Fn2372(m, r, 16857033)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		A = r
		B = w
		C = x
		D = y
		E = z
		F = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5135(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, j, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, k, K, L, N, b, az, O, aA, P int64
	var aB, Q, aC, R, aD, S, aE, T, aF, l, U, f, V, W, g, X int64
	var c, Y, Z, h, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, d, n, ay int32
	o = *(*int64)(unsafe.Add(a, _consts[78]))
	p = o ^ 7816392313619706465
	q = o ^ 8317987319222330741
	ax = l1 & -8
	d = l0 + ax
	r = *(*int64)(unsafe.Add(a, _consts[79]))
	s = r ^ 8387220255154660723
	t = r ^ 7237128888997146477
	if ax != 0 {
		goto g
	}
	k = t
	K = p
	L = q
	N = s
h:
	b = base.I64_extend_i32_u(l1) << 56
	switch l1&7 - 1 {
	case 0:
		T = b
		goto a
	case 1:
		S = b
		goto b
	case 2:
		R = b
		goto c
	case 3:
		Q = b
		goto d
	case 4:
		P = b
		goto e
	case 5:
		O = b
		goto f
	case 6:
		goto i
	default:
		l = b
	}
j:
	U = l ^ N
	f = 16
	V = K + U
	W = base.I64_rotl(U, f) ^ V
	g = 21
	X = k + L
	c = 32
	Y = W + base.I64_rotl(X, c)
	Z = base.I64_rotl(W, g) ^ Y
	h = 13
	aa = X ^ base.I64_rotl(k, h)
	ab = V + aa
	ac = base.I64_rotl(ab, c) ^ 255 + Z
	ad = base.I64_rotl(Z, f) ^ ac
	i = 17
	ae = ab ^ base.I64_rotl(aa, i)
	af = ae + (l ^ Y)
	ag = base.I64_rotl(af, c) + ad
	ah = base.I64_rotl(ad, g) ^ ag
	ai = af ^ base.I64_rotl(ae, h)
	aj = ai + ac
	ak = base.I64_rotl(aj, c) + ah
	al = base.I64_rotl(ah, f) ^ ak
	am = base.I64_rotl(ai, i) ^ aj
	an = am + ag
	ao = base.I64_rotl(an, c) + al
	ap = base.I64_rotl(al, g) ^ ao
	aq = base.I64_rotl(am, h) ^ an
	ar = aq + ak
	as = base.I64_rotl(ar, c) + ap
	at = base.I64_rotl(aq, i) ^ ar
	au = base.I64_rotl(at, h) ^ (at + ao)
	av = au + as
	aw = base.I64_rotl(base.I64_rotl(ap, f)^as, g) ^ base.I64_rotl(au, i) ^ base.I64_rotl(av, c) ^ av
	m.StepsLeft = e
	return base.I32_wrap_i64(int64(uint64(aw)>>(uint(c)%64)) ^ aw)
g:
	n = l0
	j = t
	u = p
	v = q
	w = s
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	x = *(*int64)(unsafe.Add(a, uint32(n)))
	y = x ^ w
	z = y + u
	A = j + v
	B = A ^ base.I64_rotl(j, int64(13))
	C = z + B
	D = C ^ base.I64_rotl(B, int64(17))
	E = base.I64_rotl(y, int64(16)) ^ z
	F = 32
	G = E + base.I64_rotl(A, F)
	H = base.I64_rotl(E, int64(21)) ^ G
	I = base.I64_rotl(C, F)
	J = x ^ G
	ay = n + 8
	if ay != d {
		n = ay
		j = D
		u = I
		v = J
		w = H
		goto k
	}
	k = D
	K = I
	L = J
	N = H
	goto h
a:
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	l = T | aF
	goto j
b:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	T = aE<<8 | S
	goto a
c:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	S = aD<<16 | R
	goto b
d:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	R = aC<<24 | Q
	goto c
e:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	Q = aB<<32 | P
	goto d
f:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	P = aA<<40 | O
	goto e
i:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	O = az<<48 | b
	goto f
}
func Fn5242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, an, ao, ap, aq, ar, f, as, at, au, av, aw, C, D, E, T int32
	var s, ax, ay, az, aA, aB, aC, aD, d, aE, aF, t, U, p, V, F int32
	var aG, aH, q, G, aI, W, X, aJ, aK, aL, aM, aN, Y, aO, H, aP int32
	var aQ, aR, aS, aT, aU, aV, I, aW, Z, aX, aY, u, aZ, a0, aa, a1 int32
	var ab, a2, ac, ad, a3, a4, a5, a6, a7, a8, ae, a9, ba, bb, af, bc int32
	var e, bd, c, be, bf, v, bg, bh, ag, bi, J, bj, K, bk, g, bl int32
	var ah, w, bm, bn, bo, x, bp, bq, y, br, ai, bs, bt, L, bu, N int32
	var z, bv, A, bw, bx, by, B, bz, bA, O, bB, bC, bD, aj, P, bE int32
	var h, i, j, k, l, bF, bG, bH, bI, bJ, bK, n, bL, bM, bN int32
	var bO, ak, r, bP, al, Q, R, bQ, S float64
	var am int64
	o = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	C = l0
	D = o
	E = o
	T = o
	s = o
	ak = float64(0)
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	d = o
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	q = C
	G = T
	R = ak
k:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(d == W) != 0 {
		goto l
	}
	e = D
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	c = q - 53
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	v = q
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	J = v
s:
	bj = m.G1
	if bj == 0 {
		P = J
		goto b
	}
	K = J
t:
	bk = m.G1
	if bk != 0 {
		goto u
	}
	g = base.B2i32(c <= 0)
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	w = K
x:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	x = w
z:
	bp = m.G1
	if bp == 0 {
		goto A
	}
	y = e
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	L = x
D:
	bu = m.G1
	if bu == 0 {
		P = L
		goto b
	}
	N = L
	z = y
E:
	bv = m.G1
	if bv != 0 {
		goto F
	}
	A = 107 - N<<1
G:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	B = A
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	O = c
K:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	aj = B
M:
	P = aj
b:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*float64)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = as
	D = aw
	E = at
	T = au
	s = av
	ak = bO
	goto g
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = l
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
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
	d = aD
	goto i
j:
	aF = m.G0
	t = aF - 16
	m.G0 = t
	U = 12
	r = *(*float64)(unsafe.Add(a, uint32(C+U)))
	p = t + U
	am = base.I64_reinterpret_f64(r)
	V = 2047
	F = base.I32_wrap_i64(int64(uint64(am)>>52)) & V
	if F != V {
		goto O
	}
	al = r
P:
	Q = al
c:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	q = aH
	G = t
	R = base.F64_mul(Q, base.F64_reinterpret_i64(base.I64_extend_i32_u(int32(1076))<<52))
	goto k
O:
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = F - 1022
		al = base.F64_reinterpret_i64(am&-9218868437227405313 | 4602678819172646912)
		goto P
	}
	if base.F64_eq(r, float64(0)) == 0 {
		m.StepsLeft = b - 1
		bP = Fn8140(m, base.F64_mul(r, float64(1.8446744073709552e+19)), p)
		a = m.M
		b = m.StepsLeft
		aG = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = aG + -64
		Q = bP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	Q = r
	goto c
l:
	X = 0
	aJ = m.G1
	if aJ == 2 {
		goto Q
	}
	S = R
	H = X
R:
	aP = m.G1
	if aP == 2 {
		goto S
	}
	I = X
T:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(I == Z) != 0 {
		goto U
	}
	u = H
V:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(I == 1) != 0 {
		goto W
	}
	ab = u
X:
	a2 = m.G1
	if a2 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G1
	if bc == 1 {
		h = q
		i = D
		j = E
		k = s
		l = 0
		goto a
	}
	e = af
	goto m
Q:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	bQ = *(*float64)(unsafe.Add(a, uint32(Y)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	S = bQ
	H = aO
	goto R
e:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = S
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ac
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	af = 0
	goto d
S:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	I = aV
	goto T
U:
	m.StepsLeft = b - 1
	aX = Fn1649(m, S)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ac = H
		ad = 0
		goto e
	}
	u = aX
	goto V
W:
	m.StepsLeft = b - 1
	a0 = Fn1619(m, u)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a1 = m.G1
	if a1 == aa {
		ac = u
		ad = aa
		goto e
	}
	ab = a0
	goto X
Y:
	af = ab
	goto d
n:
	c = E
	goto o
p:
	if c != 0 {
		K = q
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, _consts[80]))
	v = bf
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn5224(m, v, e, 3)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bi = m.G1
	if bi == ag {
		h = v
		i = e
		j = c
		k = s
		l = ag
		goto a
	}
	J = bh
	goto s
u:
	g = s
	goto v
w:
	if g != 0 {
		N = K
		z = e
		goto E
	}
	ah = 1
	w = c<<(uint(ah)%32) | ah
	goto x
y:
	m.StepsLeft = b - 1
	bn = Fn4315(m, e, w)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		h = w
		i = e
		j = c
		k = g
		l = 2
		goto a
	}
	x = bn
	goto z
A:
	bq = *(*int32)(unsafe.Add(a, _consts[80]))
	y = bq
	goto B
C:
	ai = 3
	m.StepsLeft = b - 1
	bs = Fn5224(m, y, x, ai)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = x
		i = y
		j = c
		k = g
		l = ai
		goto a
	}
	L = bs
	goto D
F:
	A = N
	goto G
H:
	m.StepsLeft = b - 1
	bx = Fn4315(m, 3, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		h = A
		i = z
		j = c
		k = g
		l = 4
		goto a
	}
	B = bx
	goto I
J:
	bA = *(*int32)(unsafe.Add(a, _consts[80]))
	O = bA
	goto K
L:
	m.StepsLeft = b - 1
	bC = Fn5224(m, O, z, B)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = B
		i = z
		j = O
		k = g
		l = 5
		goto a
	}
	aj = bC
	goto M
N:
	m.G0 = G + 16
	m.StepsLeft = b
	return P
}
func Fn5243(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bG, bH, bI, bJ, bK, F, bL, bM, bN, bO, G, aB, aC, aD, bP int32
	var bQ, bR, bS, bT, bU, bV, g, bW, bX, aE, e, h, af, bY, ag, aF int32
	var bZ, ah, aG, ai, aj, b0, aH, aI, b1, b2, b3, b4, b5, aJ, b6, b7 int32
	var u, aK, b8, b9, ca, cb, cc, cd, ce, ak, cf, H, cg, aL, aM, aN int32
	var aO, aP, al, I, ch, aQ, ci, cj, am, ck, J, aR, cl, cm, aS, cn int32
	var aT, co, aU, aV, aW, cp, cq, cr, cs, ct, cu, aX, cv, cw, cx, K int32
	var cy, aY, v, f, j, cz, cA, aZ, cB, L, cC, an, cD, cE, cF, cG int32
	var cH, N, cI, cJ, cK, cL, r, k, a0, a1, cM, cN, cO, cP, cQ, cR int32
	var cS, w, cT, cU, a2, c, O, cV, a3, cW, a4, cX, cY, ao, cZ, d int32
	var c0, x, c1, c2, c3, c4, a5, c5, ap, c6, y, c7, P, Q, c8, c9 int32
	var da, db, dc, R, dd, a6, de, df, a7, aq, dg, S, T, U, V, dh int32
	var di, dj, dk, dl, dm, W, dn, do, dp, a8, dq, z, dr, ds, dt, X int32
	var du, dv, dw, A, dx, dy, dz, ar, dA, a9, s, i, Y, dB, ba, as int32
	var at, bb, dC, au, bc, bd, dD, be, bf, bg, av, aw, bh, dE, bi, B int32
	var C, bj, bk, ax, dF, dG, dH, bl, t, Z, dI, dJ, bm, bn, dK, bo int32
	var dL, dM, dN, dO, dP, bp, dQ, dR, D, bq, dS, dT, dU, dV, dW, dX int32
	var dY, ay, dZ, aa, d0, br, bs, bt, bu, bv, az, ab, d1, bw, d2, d3 int32
	var aA, d4, ac, bx, d5, d6, by, d7, bz, d8, bA, bB, bC, d9, ea, eb int32
	var ec, ed, ee, bD, ef, eg, eh, ad, ei, bE, bF, ej, l, n, o, p int32
	var q, ek, el, em, en, eo, ep, ae, eq, er, es int32
	E = 0
	bG = m.G1
	if bG == 2 {
		goto p
	}
	G = l0
	aB = E
	aC = E
	aD = E
q:
	bP = m.G1
	if bP == 2 {
		goto r
	}
	g = E
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	e = G
	h = aB
	af = aC
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	ai = af
	aj = aD
w:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(g == aH) != 0 {
		goto x
	}
	aY = e
y:
	v = aY
	f = ai
	j = aj
h:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	L = v
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	z = L
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	X = h
E:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	A = z
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	s = A
	i = X
	Y = j
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	ax = i
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	bl = s
M:
	t = bl
	Z = ax
i:
	dI = m.G1
	dJ = m.G1
	if dJ != 0 {
		goto N
	}
	bm = base.B2i32(f == 0)
O:
	if bm != 0 {
		goto P
	}
	bn = 1
Q:
	if bn != 0 {
		goto R
	}
	bF = t
S:
	ej = m.G1
	if ej == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = bL
	aB = bO
	aC = bM
	aD = bN
	goto q
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = p
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = b
	return 0
r:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	g = bV
	goto s
t:
	bX = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(G+12)))
	e = aE
	h = bX
	af = base.B2i32(aE&1 == 0)
	goto u
v:
	if af == 0 {
		goto U
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = bZ & 32
	if ah != 0 {
		v = e
		f = 0
		j = ah
		goto h
	}
	aG = ah
V:
	ai = 1
	aj = aG
	goto w
U:
	ag = 0
	aF = base.B2i32(e < ag)
	if e < ag {
		aG = aF
		goto V
	}
	v = e
	f = ag
	j = aF
	goto h
x:
	aI = 0
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	u = e
	aK = aI
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	ak = aI
Z:
	cf = m.G1
	if cf != 0 {
		goto aa
	}
	H = base.B2i32(u&1 == 0)
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	al = u
	I = H
ad:
	ch = m.G1
	aQ = 0
	if base.B2i32(ch == aQ)|base.B2i32(ak == aQ) != 0 {
		goto ae
	}
	am = al
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
	J = am
	aR = I
ah:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ak == 1) != 0 {
		goto ai
	}
	aT = J
aj:
	co = m.G1
	if co == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cy = m.G1
	if cy == 1 {
		l = e
		n = h
		o = ai
		p = aj
		q = 0
		goto a
	}
	aY = K
	goto y
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = b6
	aK = b7
	goto X
j:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	K = 0
	goto c
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ak = ce
	goto Z
aa:
	H = aK
	goto ab
ac:
	if H != 0 {
		J = u
		aR = H
		goto ah
	}
	aL = 0
	aM = u >> 1
	aN = aL - aM
	aO = base.B2i32(aM == -1073741824)
	if aO != aL {
		al = aO
		I = aN
		goto ad
	}
	aP = 1
	K = aN<<(uint(aP)%32) | aP
	goto c
ae:
	m.StepsLeft = b - 1
	ci = Fn1621(m, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aU = al
		aV = I
		aW = 0
		goto j
	}
	am = ci
	goto af
ag:
	K = am
	goto c
ai:
	m.StepsLeft = b - 1
	cm = Fn1658(m, J)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cn = m.G1
	if cn == aS {
		aU = J
		aV = aR
		aW = aS
		goto j
	}
	aT = cm
	goto aj
ak:
	K = aT
	goto c
z:
	m.StepsLeft = b - 1
	cA = Fn4266(m, v, 5)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cB = m.G1
	if cB == aZ {
		l = v
		n = h
		o = f
		p = j
		q = aZ
		goto a
	}
	L = cA
	goto A
B:
	an = 0
	cD = m.G1
	if cD == 2 {
		goto al
	}
	r = L
	k = h
	a0 = an
	a1 = an
am:
	cM = m.G1
	if cM == 2 {
		goto an
	}
	w = an
ao:
	cT = m.G1
	if cT == 0 {
		goto ap
	}
	c = a0
	O = a1
aq:
	cV = m.G1
	if O != 0 {
		goto ar
	}
	a3 = 1
as:
	if a3 != 0 {
		goto at
	}
	d = r
au:
	c0 = m.G1
	if c0 != 0 {
		goto av
	}
	x = base.B2i32(d == 0)
aw:
	c1 = m.G1
	if c1 == 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(w == 1) != 0 {
		goto az
	}
	ap = d
aA:
	c6 = m.G1
	if c6 == 0 {
		aq = ap
		goto k
	}
	y = ap
f:
	c7 = m.G1
	if c7 == 0 {
		goto aB
	}
	P = y
	Q = k
aC:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(w == 2) != 0 {
		goto aD
	}
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	R = P
aG:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(w == 3) != 0 {
		goto aH
	}
	a7 = R
aI:
	aq = a7
k:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dq = m.G1
	if dq == 1 {
		l = L
		n = h
		o = f
		p = j
		q = 2
		goto a
	}
	z = a8
	goto C
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(N)))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = cI
	k = cL
	a0 = cJ
	a1 = cK
	goto am
d:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = V
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	a8 = 0
	goto l
an:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	w = cS
	goto ao
ap:
	cU = m.G0
	a2 = cU - 16
	m.G0 = a2
	c = a2
	O = base.B2i32(r&1 == 0)
	goto aq
ar:
	a3 = cV
	goto as
at:
	cW = m.G1
	a4 = 0
	if base.B2i32(cW == a4)|base.B2i32(w == a4) != 0 {
		goto aK
	}
	ao = r
aL:
	cZ = m.G1
	if cZ == 0 {
		aq = ao
		goto k
	}
	d = ao
	goto au
aK:
	m.StepsLeft = b - 1
	cX = Fn4271(m, r, k)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		S = r
		T = k
		U = O
		V = 0
		goto d
	}
	ao = cX
	goto aL
av:
	x = O
	goto aw
ax:
	if x != 0 {
		y = d
		goto f
	}
	if d&2 != 0 {
		y = d
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c2&31 != 10 {
		y = d
		goto f
	}
	goto ay
az:
	m.StepsLeft = b - 1
	c4 = Fn1659(m, d, k)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	c5 = m.G1
	if c5 == a5 {
		S = d
		T = k
		U = x
		V = a5
		goto d
	}
	ap = c4
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	P = c + 12
	Q = c + 8
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4236(m, P, Q)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		S = P
		T = Q
		U = x
		V = 2
		goto d
	}
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = dc
	goto aG
aH:
	a6 = 1
	m.StepsLeft = b - 1
	de = Fn6978(m, R, 43, a6, c)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == a6 {
		S = R
		T = Q
		U = x
		V = 3
		goto d
	}
	a7 = de
	goto aI
aJ:
	m.G0 = c + 16
	a8 = aq
	goto l
D:
	m.StepsLeft = b - 1
	ds = Fn4266(m, h, 5)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		l = z
		n = h
		o = f
		p = j
		q = 3
		goto a
	}
	X = ds
	goto E
F:
	m.StepsLeft = b - 1
	dv = Fn4301(m, z, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		l = z
		n = X
		o = f
		p = j
		q = 4
		goto a
	}
	A = dv
	goto G
H:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dy&32 != 0 {
		goto aM
	}
	dz = *(*int32)(unsafe.Add(a, uint32(A+20)))
	ar = dz
aN:
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	s = dA
	i = a9
	Y = base.B2i32(a9&1 == 0)
	goto I
aM:
	ar = A + 12
	goto aN
J:
	if Y == 0 {
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as&16384 == 0 {
		goto aP
	}
	au = 1
	bc = as & 16744448
	if bc == 0 {
		B = au
		goto b
	}
	bd = i + 12
	dD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dD == 0 {
		goto aQ
	}
	C = 0
g:
	bj = base.B2i32(C == 0)
	if C == 0 {
		t = s
		Z = bj
		goto i
	}
	bk = bj
aR:
	ax = bk
	goto K
aO:
	ba = base.B2i32(i == 1)
	if i == 1 {
		bk = ba
		goto aR
	}
	t = s
	Z = ba
	goto i
b:
	C = B
	goto g
m:
	B = 1
	goto b
n:
	aw = av<<2 + bg - 4
	bh = av
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dE != 0 {
		goto aT
	}
	bi = bh - 1
	if bi != 0 {
		aw = aw - 4
		bh = bi
		goto aS
	}
	goto m
aQ:
	if bc == 32768 {
		B = au
		goto b
	}
	bf = int32(uint32(as)>>15) & 511
	if bf == 0 {
		B = au
		goto b
	}
	bg = bd
	av = bf
	goto n
aU:
	be = 1
	if at != be {
		bg = bb
		av = at
		goto n
	}
	B = be
	goto b
aP:
	at = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if at == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if dC == 0 {
		goto aU
	}
	C = 0
	goto g
aT:
	C = 0
	goto g
L:
	m.StepsLeft = b - 1
	dG = Fn4313(m, s, -3)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = s
		n = ax
		o = f
		p = Y
		q = 5
		goto a
	}
	bl = dG
	goto M
N:
	bm = Z
	goto O
P:
	bn = dI
	goto Q
R:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	bE = t
aW:
	bF = bE
	goto S
aV:
	bo = 0
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	D = t
	bq = bo
aY:
	dS = m.G1
	if dS == 2 {
		goto aZ
	}
	ay = bo
a0:
	dZ = m.G1
	if dZ != 0 {
		goto a1
	}
	aa = base.B2i32(D&1 == 0)
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
	az = D
	ab = aa
a4:
	d1 = m.G1
	bw = 0
	if base.B2i32(d1 == bw)|base.B2i32(ay == bw) != 0 {
		goto a5
	}
	aA = az
a6:
	d4 = m.G1
	if d4 == 0 {
		goto a7
	}
	ac = aA
	bx = ab
a8:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(ay == 1) != 0 {
		goto a9
	}
	bz = ac
ba:
	d8 = m.G1
	if d8 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ei = m.G1
	if ei == 1 {
		l = t
		n = Z
		o = f
		p = Y
		q = 6
		goto a
	}
	bE = ad
	goto aW
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	dR = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	D = dQ
	bq = dR
	goto aY
o:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bC
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bB
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 8
	ad = 0
	goto e
aZ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ay = dY
	goto a0
a1:
	aa = bq
	goto a2
a3:
	if aa != 0 {
		ac = D
		bx = aa
		goto a8
	}
	br = 0
	bs = D >> 1
	bt = br - bs
	bu = base.B2i32(bs == -1073741824)
	if bu != br {
		az = bu
		ab = bt
		goto a4
	}
	bv = 1
	ad = bt<<(uint(bv)%32) | bv
	goto e
a5:
	m.StepsLeft = b - 1
	d2 = Fn1621(m, ab)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bA = az
		bB = ab
		bC = 0
		goto o
	}
	aA = d2
	goto a6
a7:
	ad = aA
	goto e
a9:
	m.StepsLeft = b - 1
	d6 = Fn1658(m, ac)
	a = m.M
	b = m.StepsLeft
	by = 1
	d7 = m.G1
	if d7 == by {
		bA = ac
		bB = bx
		bC = by
		goto o
	}
	bz = d6
	goto ba
bb:
	ad = bz
	goto e
T:
	m.StepsLeft = b
	return bF
}
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bB, bC, bD, bE, bF, X, bG, bH, bI, k, y, l, bJ, bK, bL int32
	var bM, bN, bO, bP, f, bQ, bR, aD, aE, bS, g, aF, bT, Y, aG, z int32
	var Z, bU, aH, aI, bV, bW, bX, bY, bZ, aJ, b0, b1, r, aK, b2, b3 int32
	var b4, b5, b6, b7, b8, aa, b9, A, ca, aL, aM, aN, aO, aP, ab, B int32
	var cb, aQ, cc, cd, ac, ce, C, aR, cf, cg, aS, ch, aT, ci, aU, aV int32
	var aW, cj, ck, cl, cm, cn, co, aX, cp, cq, cr, D, cs, E, ct, cu int32
	var s, cv, aY, cw, cx, cy, cz, cA, ad, cB, cC, cD, n, t, aZ, cE int32
	var cF, cG, cH, cI, cJ, cK, F, cL, a0, cM, G, a1, cN, a2, cO, cP int32
	var ae, cQ, c, cR, H, cS, cT, cU, cV, a3, cW, af, cX, o, cY, cZ int32
	var c0, a4, c1, ag, ah, ai, c2, c3, c4, c5, c6, c7, aj, c8, c9, da int32
	var I, a5, db, J, dc, a6, dd, de, df, dg, dh, a7, di, dj, u, a8 int32
	var dk, dl, dm, dn, do, dp, dq, ak, dr, K, ds, a9, ba, bb, bc, bd int32
	var al, L, dt, be, du, dv, am, dw, N, bf, dx, dy, bg, dz, bh, dA int32
	var bi, bj, bk, dB, dC, dD, dE, dF, dG, bl, dH, dI, dJ, O, dK, an int32
	var dL, bm, ao, dM, e, bn, dN, bo, bp, bq, br, P, ap, dO, dP, dQ int32
	var aq, dR, Q, ar, dS, bs, dT, dU, R, v, dV, dW, S, dX, dY, dZ int32
	var w, as, d0, d1, at, d2, bt, d3, d4, d5, d6, d7, au, d8, d9, ea int32
	var p, x, bu, eb, ec, ed, ee, ef, eg, eh, T, ei, bv, ej, U, bw int32
	var ek, bx, el, em, av, en, d, eo, V, ep, eq, er, es, by, et, aw int32
	var eu, q, ev, ew, ex, bz, ey, ax, ay, az, ez, eA, eB, eC, eD, eE int32
	var aA, eF, eG, eH, W, eI, bA, eJ, h, i, j, eK, eL, eM, eN, eO int32
	var eP, aB, eQ, eR, eS int32
	aC = 0
	bB = m.G1
	if bB == 2 {
		goto n
	}
	k = l0
	y = l1
	l = l2
o:
	bJ = m.G1
	if bJ == 2 {
		goto p
	}
	f = aC
q:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto r
	}
	aD = base.B2i32(2 <= uint32(k))
s:
	if aD != 0 {
		goto t
	}
	aE = 1
u:
	if aE != 0 {
		goto v
	}
	Q = k
	ar = y
w:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 4) != 0 {
		goto x
	}
y:
	dU = m.G1
	if dU == 0 {
		goto z
	}
	R = Q
	v = ar
f:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	S = R
B:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 5) != 0 {
		goto C
	}
D:
	dZ = m.G1
	if dZ == 0 {
		goto E
	}
	w = S
	as = v
k:
	d0 = m.G1
	if d0 == 0 {
		goto F
	}
	at = as
G:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 6) != 0 {
		goto H
	}
	bA = w
I:
	eJ = m.G1
	if eJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	bH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	k = bG
	y = bH
	l = bI
	goto o
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = j
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = h
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = l
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	m.StepsLeft = b
	return 0
p:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	f = bP
	goto q
r:
	aD = aC
	goto s
t:
	aE = bQ
	goto u
v:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	z = k
	Z = y
L:
	bU = m.G1
	aH = 0
	if base.B2i32(bU == aH)|base.B2i32(f == aH) != 0 {
		goto M
	}
	E = z
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	s = Z
P:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 1) != 0 {
		goto Q
	}
	J = E
R:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 2) != 0 {
		goto S
	}
	an = J
T:
	dL = m.G1
	if dL == 0 {
		goto U
	}
	bm = an
	ao = s
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	P = bm
	ap = ao
X:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	aq = P
Z:
	dR = m.G1
	if dR == 0 {
		goto aa
	}
	Q = aq
	ar = ap
	goto w
K:
	if k != 0 {
		bm = k
		ao = y
		goto V
	}
	g = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if g&1 != 0 {
		goto ab
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	Y = bT & 32
	if Y != 0 {
		w = g
		as = Y
		goto k
	}
	aG = Y
ac:
	z = g
	Z = aG
	goto L
ab:
	aF = base.B2i32(g < 0)
	if g < 0 {
		aG = aF
		goto ac
	}
	w = g
	as = aF
	goto k
M:
	aI = 0
	bV = m.G1
	if bV == 2 {
		goto ad
	}
	r = z
	aK = aI
ae:
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	aa = aI
ag:
	b9 = m.G1
	if b9 != 0 {
		goto ah
	}
	A = base.B2i32(r&1 == 0)
ai:
	ca = m.G1
	if ca == 0 {
		goto aj
	}
	ab = r
	B = A
ak:
	cb = m.G1
	aQ = 0
	if base.B2i32(cb == aQ)|base.B2i32(aa == aQ) != 0 {
		goto al
	}
	ac = ab
am:
	ce = m.G1
	if ce == 0 {
		goto an
	}
	C = ac
	aR = B
ao:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(aa == 1) != 0 {
		goto ap
	}
	aT = C
aq:
	ci = m.G1
	if ci == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cs = m.G1
	if cs == 1 {
		h = z
		i = Z
		j = 0
		goto a
	}
	E = D
	goto N
ad:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	r = b0
	aK = b1
	goto ae
l:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aW
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	D = 0
	goto b
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto ag
ah:
	A = aK
	goto ai
aj:
	if A != 0 {
		C = r
		aR = A
		goto ao
	}
	aL = 0
	aM = r >> 1
	aN = aL - aM
	aO = base.B2i32(aM == -1073741824)
	if aO != aL {
		ab = aO
		B = aN
		goto ak
	}
	aP = 1
	D = aN<<(uint(aP)%32) | aP
	goto b
al:
	m.StepsLeft = b - 1
	cc = Fn1621(m, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aU = ab
		aV = B
		aW = 0
		goto l
	}
	ac = cc
	goto am
an:
	D = ac
	goto b
ap:
	m.StepsLeft = b - 1
	cg = Fn1658(m, C)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		aU = C
		aV = aR
		aW = aS
		goto l
	}
	aT = cg
	goto aq
ar:
	D = aT
	goto b
O:
	cu = *(*int32)(unsafe.Add(a, uint32(l+16)))
	s = cu
	goto P
Q:
	aY = 0
	cw = m.G1
	if cw == 2 {
		goto as
	}
	n = E
	t = s
	aZ = aY
at:
	cE = m.G1
	if cE == 2 {
		goto au
	}
	F = aY
av:
	cL = m.G1
	a0 = 1
	cM = m.G1
	if cM != 0 {
		goto aw
	}
	G = base.B2i32(n&a0 == 0)
ax:
	if G != 0 {
		goto ay
	}
	a1 = a0
az:
	if a1 != 0 {
		goto aA
	}
	c = n
aB:
	cR = m.G1
	if cR != 0 {
		goto aC
	}
	H = base.B2i32(c == 0)
aD:
	cS = m.G1
	if cS == 0 {
		goto aE
	}
aF:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(F == 1) != 0 {
		goto aG
	}
	af = c
aH:
	cX = m.G1
	if cX == 0 {
		goto aI
	}
	o = af
g:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(F == 2) != 0 {
		goto aJ
	}
	a4 = o
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = 1
	db = m.G1
	if db == a5 {
		h = E
		i = s
		j = a5
		goto a
	}
	J = I
	goto R
as:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	n = cB
	t = cD
	aZ = cC
	goto at
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ai
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	I = 0
	goto c
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	F = cK
	goto av
aw:
	G = aZ
	goto ax
ay:
	a1 = cL
	goto az
aA:
	cN = m.G1
	a2 = 0
	if base.B2i32(cN == a2)|base.B2i32(F == a2) != 0 {
		goto aM
	}
	ae = n
aN:
	cQ = m.G1
	if cQ == 0 {
		goto aO
	}
	c = ae
	goto aB
aM:
	m.StepsLeft = b - 1
	cO = Fn4265(m, n, t, 3697)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		ag = n
		ah = G
		ai = 0
		goto h
	}
	ae = cO
	goto aN
aO:
	I = ae
	goto c
aC:
	H = G
	goto aD
aE:
	if H != 0 {
		o = c
		goto g
	}
	if c&2 != 0 {
		o = c
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if cT&31 != 10 {
		o = c
		goto g
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	cV = Fn1671(m, c, t)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cW = m.G1
	if cW == a3 {
		ag = c
		ah = H
		ai = a3
		goto h
	}
	af = cV
	goto aH
aI:
	I = af
	goto c
aJ:
	m.StepsLeft = b - 1
	cZ = Fn4296(m, o, t)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ag = o
		ah = H
		ai = 2
		goto h
	}
	a4 = cZ
	goto aK
aL:
	I = a4
	goto c
S:
	a6 = 0
	dd = m.G1
	if dd == 2 {
		goto aP
	}
	u = J
	a8 = a6
aQ:
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	ak = a6
aS:
	dr = m.G1
	if dr != 0 {
		goto aT
	}
	K = base.B2i32(u&1 == 0)
aU:
	ds = m.G1
	if ds == 0 {
		goto aV
	}
	al = u
	L = K
aW:
	dt = m.G1
	be = 0
	if base.B2i32(dt == be)|base.B2i32(ak == be) != 0 {
		goto aX
	}
	am = al
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	N = am
	bf = L
a0:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ak == 1) != 0 {
		goto a1
	}
	bh = N
a2:
	dA = m.G1
	if dA == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dK = m.G1
	if dK == 1 {
		h = J
		i = s
		j = 2
		goto a
	}
	an = O
	goto T
aP:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 8
	dh = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(a7)))
	dj = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	u = di
	a8 = dj
	goto aQ
m:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bk
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bi
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	O = 0
	goto d
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ak = dq
	goto aS
aT:
	K = a8
	goto aU
aV:
	if K != 0 {
		N = u
		bf = K
		goto a0
	}
	a9 = 0
	ba = u >> 1
	bb = a9 - ba
	bc = base.B2i32(ba == -1073741824)
	if bc != a9 {
		al = bc
		L = bb
		goto aW
	}
	bd = 1
	O = bb<<(uint(bd)%32) | bd
	goto d
aX:
	m.StepsLeft = b - 1
	du = Fn1621(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		bi = al
		bj = L
		bk = 0
		goto m
	}
	am = du
	goto aY
aZ:
	O = am
	goto d
a1:
	m.StepsLeft = b - 1
	dy = Fn1658(m, N)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dz = m.G1
	if dz == bg {
		bi = N
		bj = bf
		bk = bg
		goto m
	}
	bh = dy
	goto a2
a3:
	O = bh
	goto d
U:
	m.StepsLeft = b
	return an
W:
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	bn = e & 1
	if bn == 0 {
		goto a4
	}
	br = bn
a5:
	P = e
	ap = br
	goto X
a4:
	dN = base.B2i32(e == 0)
	if e == 0 {
		R = e
		v = dN
		goto f
	}
	bo = e & 2
	if bo != 0 {
		R = e
		v = bo
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = base.B2i32(bp&31 != 10)
	if bp&31 != 10 {
		R = e
		v = bq
		goto f
	}
	br = bq
	goto a5
Y:
	m.StepsLeft = b - 1
	dP = Fn5241(m, l, P, 3207)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		h = P
		i = ap
		j = 3
		goto a
	}
	aq = dP
	goto Z
aa:
	m.StepsLeft = b
	return aq
x:
	bs = 1
	m.StepsLeft = b - 1
	Fn6954(m, Q, 0, bs)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bs {
		h = Q
		i = ar
		j = 4
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dW = *(*int32)(unsafe.Add(a, _consts[28]))
	S = dW
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16819083, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = S
		i = v
		j = 5
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	d1 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	at = d1
	goto G
H:
	bt = 0
	d3 = m.G1
	if d3 == 2 {
		goto a6
	}
	p = w
	x = at
	bu = bt
a7:
	eb = m.G1
	if eb == 2 {
		goto a8
	}
	T = bt
a9:
	ei = m.G1
	bv = 1
	ej = m.G1
	if ej != 0 {
		goto ba
	}
	U = base.B2i32(p&bv == 0)
bb:
	if U != 0 {
		goto bc
	}
	bw = bv
bd:
	if bw != 0 {
		goto be
	}
	d = p
bf:
	eo = m.G1
	if eo != 0 {
		goto bg
	}
	V = base.B2i32(d == 0)
bh:
	ep = m.G1
	if ep == 0 {
		goto bi
	}
bj:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(T == 1) != 0 {
		goto bk
	}
	aw = d
bl:
	eu = m.G1
	if eu == 0 {
		goto bm
	}
	q = aw
i:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(T == 2) != 0 {
		goto bn
	}
	bz = q
bo:
	ey = m.G1
	if ey == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eI = m.G1
	if eI == 1 {
		h = w
		i = at
		j = 6
		goto a
	}
	bA = W
	goto I
a6:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(au)+4))
	p = d8
	x = ea
	bu = d9
	goto a7
j:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = az
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	W = 0
	goto e
a8:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	T = eh
	goto a9
ba:
	U = bu
	goto bb
bc:
	bw = ei
	goto bd
be:
	ek = m.G1
	bx = 0
	if base.B2i32(ek == bx)|base.B2i32(T == bx) != 0 {
		goto bq
	}
	av = p
br:
	en = m.G1
	if en == 0 {
		goto bs
	}
	d = av
	goto bf
bq:
	m.StepsLeft = b - 1
	el = Fn4265(m, p, x, 3697)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		ax = p
		ay = U
		az = 0
		goto j
	}
	av = el
	goto br
bs:
	W = av
	goto e
bg:
	V = U
	goto bh
bi:
	if V != 0 {
		q = d
		goto i
	}
	if d&2 != 0 {
		q = d
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if eq&31 != 10 {
		q = d
		goto i
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	es = Fn1671(m, d, x)
	a = m.M
	b = m.StepsLeft
	by = 1
	et = m.G1
	if et == by {
		ax = d
		ay = V
		az = by
		goto j
	}
	aw = es
	goto bl
bm:
	W = aw
	goto e
bn:
	m.StepsLeft = b - 1
	ew = Fn4296(m, q, x)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ax = q
		ay = V
		az = 2
		goto j
	}
	bz = ew
	goto bo
bp:
	W = bz
	goto e
J:
	m.StepsLeft = b
	return bA
}
func Fn5303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bg, bh, bi, bj, bk, c, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, p, j, e, g, V, W, X, au, av, B, bv, bw, bx, by, bz int32
	var bA, bB, q, bC, aw, Y, h, Z, bD, ax, k, bE, bF, bG, bH, bI int32
	var r, bJ, bK, bL, bM, bN, C, ay, az, aA, aB, bO, bP, bQ, bR, bS int32
	var bT, bU, D, bV, bW, aC, aD, aE, aa, bX, bY, s, t, u, E, bZ int32
	var aF, F, b0, aG, b1, b2, v, b3, aH, l, aI, b4, aJ, G, b5, b6 int32
	var aK, b7, n, b8, ab, b9, aL, ca, cb, ac, cc, cd, aM, ce, ad, ae int32
	var af, ag, cf, cg, ch, ci, cj, ck, w, cl, cm, cn, aN, co, f, cp int32
	var cq, H, cr, cs, ah, aO, ai, ct, cu, cv, cw, cx, cy, aP, cz, cA int32
	var x, y, cB, cC, cD, cE, cF, cG, cH, aj, cI, aQ, cJ, aR, aS, cK int32
	var cL, ak, cM, I, cN, cO, al, cP, cQ, aT, cR, aU, cS, aV, aW, aX int32
	var cT, cU, cV, cW, cX, cY, aY, cZ, c0, c1, am, aZ, c2, a0, a1, c3 int32
	var J, K, L, c4, c5, c6, an, c7, c8, c9, i, ao, da, ap, N, db int32
	var dc, dd, de, df, dg, a2, dh, di, z, A, dj, dk, dl, dm, dn, do int32
	var dp, aq, dq, a3, dr, a4, a5, ds, dt, ar, du, O, dv, dw, as, dx int32
	var dy, a6, dz, a7, dA, a8, a9, ba, dB, dC, dD, dE, dF, dG, bb, dH int32
	var dI, dJ, at, dK, bc, bd, dL, be, bf, dM, P, Q, R, S, T, U int32
	var dN, dO, dP, dQ, dR, dS, d, dT, dU, dV int32
	o = 0
	bg = m.G1
	if bg == 2 {
		goto j
	}
	p = l0
	j = l1
	e = l2
	g = l3
	V = l4
	W = l5
	X = o
	au = o
	av = o
	B = o
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	q = o
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	h = au
	Z = av
o:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(q == ax) != 0 {
		goto p
	}
	f = Z
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	H = X
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	ai = H
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
	a0 = ai
w:
	a1 = a0
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
	J = p
	K = a1
	L = B
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
	an = j
B:
	c7 = m.G1
	if c7 == 0 {
		goto C
	}
	i = J
	ao = an
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	N = i
F:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
	bc = N
H:
	bd = bc
I:
	dL = m.G1
	if dL != 0 {
		goto J
	}
	be = f
K:
	bf = be
L:
	dM = m.G1
	if dM == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 40
	bk = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = bl
	j = bu
	e = bm
	g = bn
	V = bo
	W = bp
	X = br
	au = bq
	av = bs
	B = bt
	goto k
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = U
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 40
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
	q = bB
	goto m
n:
	aw = m.G0
	Y = aw - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	h = Y
	Z = aw
	goto o
p:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto N
	}
	C = k
	ay = k
	az = k
	aA = k
	aB = k
O:
	bO = m.G1
	if bO == 2 {
		goto P
	}
	D = k
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	s = ay
	t = az
	u = aA
	E = aB
S:
	bZ = m.G1
	if bZ == 0 {
		goto T
	}
	F = C
U:
	b0 = m.G1
	aG = 0
	if base.B2i32(b0 == aG)|base.B2i32(D == aG) != 0 {
		goto V
	}
	v = s
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	l = F
	aI = v
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	G = aI
aa:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(D == 1) != 0 {
		goto ab
	}
	n = G
ac:
	b8 = m.G1
	if b8 == 0 {
		goto ad
	}
	ab = t
ae:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(D == 2) != 0 {
		goto af
	}
	ac = l
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
ai:
	aM = n
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = m.G1
	if co == 1 {
		P = p
		Q = j
		R = X
		S = Z
		T = B
		U = 0
		goto a
	}
	f = aN
	goto q
N:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	C = bJ
	ay = bN
	az = bK
	aA = bL
	aB = bM
	goto O
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ag
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aN = 0
	goto e
P:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	D = bU
	goto Q
R:
	bW = m.G0
	aC = bW - 16
	m.G0 = aC
	aD = C + 17
	aE = 24
	if uint32(aE) < uint32(aD) {
		goto al
	}
	aa = aE
am:
	m.StepsLeft = b - 1
	bX = Fn2931(m, aa)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[10]))
	s = base.B2i32(bX == 0)
	t = aa
	u = aC
	E = bY
	goto S
al:
	aa = aD
	goto am
T:
	if s != 0 {
		l = C
		aI = s
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aF
	F = aF
	goto U
V:
	m.StepsLeft = b - 1
	b1 = Fn2814(m, F, E, 5, t)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		ad = F
		ae = s
		af = t
		ag = 0
		goto b
	}
	v = b1
	goto W
X:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aH
	aM = v
	goto aj
Z:
	aJ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aJ
	G = aJ
	goto aa
ab:
	m.StepsLeft = b - 1
	b6 = Fn2814(m, G, E, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b7 = m.G1
	if b7 == aK {
		ad = l
		ae = G
		af = t
		ag = aK
		goto b
	}
	n = b6
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ab = n + 16
	goto ae
af:
	aL = 1
	m.StepsLeft = b - 1
	ca = Fn2969(m, l, aL)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aL {
		ad = l
		ae = n
		af = ab
		ag = 2
		goto b
	}
	ac = ca
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cd)
	goto ai
ak:
	m.G0 = u + 16
	aN = aM
	goto e
r:
	cq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	H = base.B2i32(cq != 1)
	goto s
t:
	if H != 0 {
		aO = H
		goto f
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	ah = cs & 1
	if ah != 0 {
		aO = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	a1 = ah
	goto x
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	ai = aO
	goto u
v:
	cu = m.G1
	if cu == 2 {
		goto an
	}
	x = f
	y = e
ao:
	cB = m.G1
	if cB == 2 {
		goto ap
	}
	aj = 0
aq:
	cI = m.G1
	if y != 0 {
		goto ar
	}
	aQ = 1
as:
	if aQ != 0 {
		goto at
	}
	I = x
au:
	cN = m.G1
	if cN == 0 {
		goto av
	}
	al = y
aw:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(aj == 1) != 0 {
		goto ax
	}
	aU = I
ay:
	cS = m.G1
	if cS == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aZ = 1
	c2 = m.G1
	if c2 == aZ {
		P = p
		Q = j
		R = ai
		S = f
		T = B
		U = aZ
		goto a
	}
	a0 = am
	goto w
an:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aP)))
	cA = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = cz
	y = cA
	goto ao
g:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aX
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 8
	am = 0
	goto c
ap:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aj = cH
	goto aq
ar:
	aQ = cI
	goto as
at:
	cJ = m.G1
	aR = 0
	if base.B2i32(cJ == aR)|base.B2i32(aj == aR) != 0 {
		goto aA
	}
	ak = x
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	I = ak
	goto au
aA:
	aS = 0
	m.StepsLeft = b - 1
	cK = Fn1948(m, x, aS)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aV = x
		aW = y
		aX = aS
		goto g
	}
	ak = cK
	goto aB
aC:
	am = ak
	goto c
av:
	cO = *(*int32)(unsafe.Add(a, uint32(y+68)))
	al = cO & 16777215
	goto aw
ax:
	m.StepsLeft = b - 1
	cQ = Fn1948(m, I, al)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cR = m.G1
	if cR == aT {
		aV = I
		aW = al
		aX = aT
		goto g
	}
	aU = cQ
	goto ay
az:
	am = aU
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	J = 2
	K = h + 12
	L = h + 8
	goto z
A:
	m.StepsLeft = b - 1
	c5 = Fn5321(m, K, j, e, f, g, L, V, W, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		P = J
		Q = j
		R = K
		S = f
		T = L
		U = 2
		goto a
	}
	an = c5
	goto B
C:
	if an != 0 {
		bf = J
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	i = c9
	ao = base.B2i32(c8 == 0)
	goto D
E:
	if ao == 0 {
		goto aD
	}
	if i == 0 {
		bd = i
		goto I
	}
	ap = i
h:
	N = ap
	goto F
aD:
	if i != 0 {
		ap = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	ap = e
	goto h
G:
	dc = m.G1
	if dc == 2 {
		goto aE
	}
	z = f
	A = N
aF:
	dj = m.G1
	if dj == 2 {
		goto aG
	}
	aq = 0
aH:
	dq = m.G1
	if A != 0 {
		goto aI
	}
	a3 = 1
aJ:
	if a3 != 0 {
		goto aK
	}
	O = z
aL:
	dv = m.G1
	if dv == 0 {
		goto aM
	}
	as = A
aN:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aq == 1) != 0 {
		goto aO
	}
	a7 = O
aP:
	dA = m.G1
	if dA == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dK = m.G1
	if dK == 1 {
		P = N
		Q = ao
		R = K
		S = f
		T = L
		U = 3
		goto a
	}
	bc = at
	goto H
aE:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a2)))
	di = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	z = dh
	A = di
	goto aF
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ba
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 8
	at = 0
	goto d
aG:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	aq = dp
	goto aH
aI:
	a3 = dq
	goto aJ
aK:
	dr = m.G1
	a4 = 0
	if base.B2i32(dr == a4)|base.B2i32(aq == a4) != 0 {
		goto aR
	}
	ar = z
aS:
	du = m.G1
	if du == 0 {
		goto aT
	}
	O = ar
	goto aL
aR:
	a5 = 0
	m.StepsLeft = b - 1
	ds = Fn1948(m, z, a5)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		a8 = z
		a9 = A
		ba = a5
		goto i
	}
	ar = ds
	goto aS
aT:
	at = ar
	goto d
aM:
	dw = *(*int32)(unsafe.Add(a, uint32(A+68)))
	as = dw & 16777215
	goto aN
aO:
	m.StepsLeft = b - 1
	dy = Fn1948(m, O, as)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dz = m.G1
	if dz == a6 {
		a8 = O
		a9 = as
		ba = a6
		goto i
	}
	a7 = dy
	goto aP
aQ:
	at = a7
	goto d
J:
	be = bd
	goto K
M:
	m.G0 = h + 16
	m.StepsLeft = b
	return bf
}
func Fn5319(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, I, J, Z int32
	var u, K, v, aR, aS, aT, aU, aV, aW, aX, g, aY, aZ, i, w, c int32
	var a0, aa, L, a1, a2, a3, a4, a5, ab, a6, a7, x, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, ae, d, af, bg, bh, bi, ag, bj, bk, N int32
	var bl, ah, bm, bn, bo, bp, bq, br, bs, ai, bt, bu, bv, aj, bw, ak int32
	var bx, y, al, by, bz, O, bA, z, j, k, bB, am, bC, bD, bE, bF int32
	var bG, an, bH, bI, A, ao, bJ, P, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var ap, bS, bT, Q, bU, aq, bV, bW, R, bX, bY, bZ, b0, b1, b2, ar int32
	var b3, b4, b5, as, at, b6, B, b7, l, n, b8, b9, ca, S, cb, au int32
	var T, U, cc, C, av, cd, ce, cf, aw, D, E, F, cg, ax, ch, ci int32
	var cj, ck, cl, ay, cm, cn, G, az, co, V, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aA, cx, cy, W, cz, aB, cA, cB, X, cC, cD, cE, cF, cG int32
	var cH, aC, cI, cJ, cK, aD, cL, H, cM, Y, cN, cO, cP, aE, aF, cQ int32
	var o, p, q, r, s, t, cR, cS, cT, cU, cV, cW, h, cX, cY, cZ int32
	e = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	I = l0
	J = e
	Z = e
	u = e
	K = e
	v = e
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	g = e
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	w = I
	c = Z
m:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(g == aa) != 0 {
		goto n
	}
	ak = w
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	z = ak
	j = J
	k = K
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	B = z
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	l = u
	n = v
u:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	S = j
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	T = B
	U = S
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	D = T
	E = U
	F = k
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	H = D
C:
	cM = m.G1
	if cM != 0 {
		goto D
	}
	Y = c + 16
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	aE = H
G:
	aF = aE
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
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
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = aL
	J = aQ
	Z = aM
	u = aN
	K = aO
	v = aP
	goto i
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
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
	g = aX
	goto k
l:
	aZ = m.G0
	i = aZ - 128
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = I
	base.MemoryFill(m, i+16, int32(0), int32(90))
	w = i + 124
	c = i
	goto m
n:
	L = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	x = w
	ac = L
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	ad = L
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	d = ac
	af = L
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
Q:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(ad == ag) != 0 {
		goto R
	}
	N = d
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
U:
	ah = N
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		o = w
		p = J
		q = u
		r = K
		s = v
		t = 0
		goto a
	}
	ak = aj
	goto o
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	x = a6
	ac = a7
	goto K
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	aj = 0
	goto b
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ad = be
	goto M
N:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	d = ae
	af = base.B2i32(ae == 0)
	goto O
P:
	if af != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&31 == 5 {
		ah = d
		goto V
	}
c:
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto X
	}
	N = bj
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	goto U
W:
	aj = ah
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	al = y + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if by&32 != 0 {
		goto Y
	}
	O = al
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = y
	j = O
	k = O + bA
	goto q
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	O = bz
	goto Z
r:
	am = 0
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	A = z
	ao = am
ab:
	bJ = m.G1
	if bJ != 0 {
		goto ac
	}
	P = 0
ad:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto ae
	}
	ap = am
af:
	if base.B2i32(bK == 0)|base.B2i32(ap == 0) != 0 {
		goto ag
	}
	Q = A
ah:
	bU = m.G1
	if bU == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	b6 = m.G1
	if b6 == at {
		o = z
		p = j
		q = u
		r = k
		s = v
		t = at
		goto a
	}
	B = as
	goto s
aj:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = A
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = P
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	as = 0
	goto d
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = bH
	ao = bI
	goto ab
ac:
	P = ao
	goto ad
ae:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = bR
	goto af
ag:
	m.StepsLeft = b - 1
	bS = Fn1919(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aj
	}
	Q = bS
	goto ah
ai:
	if Q < 0 {
		R = P
		goto e
	}
	aq = Q & 16777215
	bV = *(*int32)(unsafe.Add(a, _consts[24]))
	if bV <= aq {
		R = 0
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aq<<4)+uint32(_consts[25])))
	R = bW
e:
	as = R
	goto d
t:
	l = c + 120
	n = c + 16
	goto u
v:
	m.StepsLeft = b - 1
	b9 = Fn5303(m, j, k, B, l, n, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = B
		p = j
		q = l
		r = k
		s = n
		t = 2
		goto a
	}
	S = b9
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 124
	au = 2
	T = au
	U = base.B2i32(S != au)
	goto y
z:
	if U != 0 {
		aF = T
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+124))
	av = C + 16
	cd = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ce&32 != 0 {
		goto ak
	}
	aw = av
al:
	D = C
	E = aw
	F = cd
	goto A
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = cf
	goto al
B:
	ax = 0
	ch = m.G1
	if ch == 2 {
		goto am
	}
	G = D
	az = ax
an:
	co = m.G1
	if co != 0 {
		goto ao
	}
	V = 0
ap:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	aA = ax
ar:
	if base.B2i32(cp == 0)|base.B2i32(aA == 0) != 0 {
		goto as
	}
	W = G
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		o = D
		p = E
		q = l
		r = F
		s = n
		t = 3
		goto a
	}
	H = aD
	goto C
av:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = V
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aD = 0
	goto f
am:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(ay)))
	cn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	G = cm
	az = cn
	goto an
ao:
	V = az
	goto ap
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aA = cw
	goto ar
as:
	m.StepsLeft = b - 1
	cx = Fn1919(m, G)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto av
	}
	W = cx
	goto at
au:
	if W < 0 {
		X = V
		goto g
	}
	aB = W & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[24]))
	if cA <= aB {
		X = 0
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[25])))
	X = cB
g:
	aD = X
	goto f
D:
	Y = l
	goto E
F:
	m.StepsLeft = b - 1
	cO = Fn5320(m, E, F, H, 0, Y)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		o = H
		p = E
		q = Y
		r = F
		s = n
		t = 4
		goto a
	}
	aE = cO
	goto G
I:
	m.G0 = c + 128
	m.StepsLeft = b
	return aF
}
func Fn5320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, h, br, bs, bt, bu, bv, bw, bx, e, N int32
	var d, q, x, au, O, by, bz, bA, bB, bC, bD, bE, f, bF, bG, av int32
	var g, bH, aw, P, bI, bJ, bK, bL, bM, Q, bN, bO, bP, y, R, ax int32
	var bQ, bR, bS, bT, bU, bV, bW, S, bX, bY, z, bZ, ay, b0, b1, A int32
	var b2, b3, az, b4, b5, aA, aB, b6, b7, b8, b9, ca, cb, T, cc, cd int32
	var ce, aC, cf, c, cg, U, aD, aE, ch, ci, V, W, r, cj, aF, ck int32
	var X, cl, cm, cn, co, cp, aG, cq, cr, aH, aI, cs, ct, cu, cv, cw int32
	var cx, cy, aJ, cz, cA, B, cB, Y, aK, cC, cD, Z, aa, C, cE, aL int32
	var cF, cG, ab, cH, aM, cI, cJ, aN, D, cK, cL, cM, cN, cO, cP, cQ int32
	var aO, cR, cS, cT, ac, aP, cU, aQ, i, cV, cW, cX, cY, cZ, c0, aR int32
	var c1, c2, s, t, c3, c4, c5, c6, c7, c8, c9, ad, da, aS, db, aT int32
	var aU, dc, dd, aV, de, ae, df, dg, af, dh, di, aW, dj, dk, aX, aY int32
	var aZ, dl, dm, dn, do, dp, dq, a0, dr, ds, dt, du, dv, a1, dw, dx int32
	var dy, dz, dA, dB, dC, E, dD, u, dE, a2, dF, F, ag, dG, a3, dH int32
	var dI, dJ, dK, dL, ah, dM, dN, dO, ai, v, aj, dP, dQ, dR, dS, dT int32
	var dU, dV, ak, dW, dX, G, dY, a4, a5, dZ, d0, H, d1, d2, al, d3 int32
	var d4, a6, d5, a7, d6, a8, a9, ba, d7, d8, d9, ea, eb, ec, am, ed int32
	var ee, ef, bb, eg, bc, eh, ei, an, ej, bd, ek, el, em, en, eo, ao int32
	var ep, eq, er, ap, aq, be, es, et, eu, ev, ew, ex, ey, ar, ez, eA int32
	var w, eB, I, J, eC, bf, eD, eE, bg, eF, K, eG, as, eH, eI, bh int32
	var eJ, bi, bj, eK, eL, eM, eN, eO, eP, at, eQ, eR, eS, bk, eT, bl int32
	var eU, j, k, l, n, o, eV, eW, eX, eY, eZ, e0, p, e1, e2, e3 int32
	_, _, _ = b3, di, dw
	L = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	e = l0
	N = l1
	d = l2
	q = l3
	x = l4
	au = L
	O = L
n:
	by = m.G1
	if by == 2 {
		goto o
	}
	f = L
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	g = au
r:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(f == aw) != 0 {
		goto s
	}
	c = x
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	r = O
v:
	cj = m.G1
	if r != 0 {
		goto w
	}
	aF = 1
x:
	if aF != 0 {
		goto y
	}
	i = r
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	dA = m.G1
	if dA == 0 {
		goto G
	}
	F = e
	ag = d
H:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	bc = F
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	an = bc
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	bl = c
N:
	eU = m.G1
	if eU == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 28
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = br
	N = bx
	d = bs
	q = bt
	x = bu
	au = bv
	O = bw
	goto n
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = o
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	m.StepsLeft = b
	return 0
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	f = bE
	goto p
q:
	bG = m.G0
	av = bG - 16
	m.G0 = av
	g = av
	goto r
s:
	P = 0
	bI = m.G1
	if bI == 2 {
		goto P
	}
	y = x
	R = P
	ax = P
Q:
	bQ = m.G1
	if bQ == 2 {
		goto R
	}
	S = P
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	z = ax
U:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(S == ay) != 0 {
		goto V
	}
	A = R
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == 1) != 0 {
		goto X
	}
Y:
	b5 = m.G1
	if b5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cf = m.G1
	if cf == 1 {
		j = e
		k = d
		l = x
		n = O
		o = 0
		goto a
	}
	c = aC
	goto t
P:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = bN
	R = bP
	ax = bO
	goto Q
f:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aB
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aA
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aC = 0
	goto e
R:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn8202(m, y)
	a = m.M
	b = m.StepsLeft
	z = bY
	goto U
V:
	m.StepsLeft = b - 1
	b0 = Fn5912(m, z)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aA = R
		aB = 0
		goto f
	}
	A = b0
	goto W
X:
	m.StepsLeft = b - 1
	b3 = Fn5919(m, A, y, z)
	a = m.M
	b = m.StepsLeft
	az = 1
	b4 = m.G1
	if b4 == az {
		aA = A
		aB = az
		goto f
	}
	goto Y
Z:
	aC = A
	goto e
u:
	U = *(*int32)(unsafe.Add(a, _consts[81]))
	if U != 0 {
		W = U
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, _consts[82]))
	if aD < 0 {
		W = U
		goto g
	}
	aE = aD & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[24]))
	if aE < ch {
		goto aa
	}
	V = 0
ab:
	*(*int32)(unsafe.Add(a, _consts[81])) = V
	W = V
g:
	r = W
	goto v
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[25])))
	V = ci
	goto ab
w:
	aF = cj
	goto x
y:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto ac
	}
	aQ = r
ad:
	i = aQ
	goto z
ac:
	X = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	aH = X
	aI = X
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aJ = X
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	B = aI
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	aa = aH
	C = B
al:
	cE = m.G1
	aL = 0
	if base.B2i32(cE == aL)|base.B2i32(aJ == aL) != 0 {
		goto am
	}
	ab = aa
an:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	aN = C
ap:
	D = aN
b:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cU = m.G1
	if cU == aP {
		j = e
		k = d
		l = c
		n = r
		o = aP
		goto a
	}
	aQ = ac
	goto ad
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aG)))
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = cr
	aI = cq
	goto af
ar:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aa
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	ac = 0
	goto c
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aJ = cy
	goto ah
ai:
	cA = *(*int32)(unsafe.Add(a, _consts[83]))
	B = cA
	goto aj
ak:
	if B != 0 {
		D = B
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[84]))
	if !(0 <= Y) {
		aa = Y
		C = 0
		goto al
	}
	aK = Y & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[24]))
	if aK < cC {
		goto as
	}
	Z = 0
at:
	*(*int32)(unsafe.Add(a, _consts[83])) = Z
	ac = Z
	goto c
as:
	cD = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[25])))
	Z = cD
	goto at
am:
	m.StepsLeft = b - 1
	cF = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ar
	}
	ab = cF
	goto an
ao:
	if ab < 0 {
		D = C
		goto b
	}
	aM = ab & 16777215
	cI = *(*int32)(unsafe.Add(a, _consts[24]))
	if cI <= aM {
		D = 0
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aM<<4)+uint32(_consts[25])))
	aN = cJ
	goto ap
aq:
	ac = D
	goto c
A:
	cW = m.G1
	if cW == 2 {
		goto au
	}
	s = c
	t = d
av:
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	ad = 0
ax:
	da = m.G1
	if t != 0 {
		goto ay
	}
	aS = 1
az:
	if aS != 0 {
		goto aA
	}
	ae = s
aB:
	df = m.G1
	if df == 0 {
		goto aC
	}
	af = t
aD:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ad == 1) != 0 {
		goto aE
	}
aF:
	dk = m.G1
	if dk == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		j = e
		k = d
		l = c
		n = i
		o = 2
		goto a
	}
	goto B
au:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	s = c1
	t = c2
	goto av
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aZ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aX
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aY
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 8
	goto d
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ad = c9
	goto ax
ay:
	aS = da
	goto az
aA:
	db = m.G1
	aT = 0
	if base.B2i32(db == aT)|base.B2i32(ad == aT) != 0 {
		goto aG
	}
	aV = s
aH:
	de = m.G1
	if de == 0 {
		goto d
	}
	ae = aV
	goto aB
aG:
	aU = 0
	m.StepsLeft = b - 1
	dc = Fn1948(m, s, aU)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aX = s
		aY = t
		aZ = aU
		goto h
	}
	aV = dc
	goto aH
aC:
	dg = *(*int32)(unsafe.Add(a, uint32(t+68)))
	af = dg & 16777215
	goto aD
aE:
	m.StepsLeft = b - 1
	di = Fn1948(m, ae, af)
	a = m.M
	b = m.StepsLeft
	aW = 1
	dj = m.G1
	if dj == aW {
		aX = ae
		aY = af
		aZ = aW
		goto h
	}
	goto aF
C:
	a1 = 3
	m.StepsLeft = b - 1
	dw = Fn5919(m, c, 16923298, a1)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		j = e
		k = d
		l = c
		n = i
		o = a1
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn5408(m, c, e, N, d, i, 47)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = e
		k = d
		l = c
		n = i
		o = 4
		goto a
	}
	goto F
G:
	dB = 47
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(dB)
	if q&4 != 0 {
		goto aI
	}
	E = g + 12
aJ:
	if q&1 != 0 {
		goto aK
	}
	u = E
aL:
	if q&2 != 0 {
		goto aM
	}
	a2 = u
aN:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(dF)
	F = g + 11
	ag = u
	goto H
aI:
	dC = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(dC)
	E = g + 13
	goto aJ
aK:
	dD = 105
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dD)
	u = E + 1
	goto aL
aM:
	dE = 120
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dE)
	a2 = u + 1
	goto aN
I:
	a3 = 0
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	ai = c
	v = F
	aj = a3
aP:
	dP = m.G1
	if dP == 2 {
		goto aQ
	}
	ak = a3
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	G = ai
aT:
	dY = m.G1
	a4 = 0
	if base.B2i32(dY == a4)|base.B2i32(ak == a4) != 0 {
		goto aU
	}
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	H = G
aX:
	d1 = m.G1
	if d1 == 0 {
		goto aY
	}
	al = aj
aZ:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ak == 1) != 0 {
		goto a0
	}
	a7 = H
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eg = m.G1
	if eg == 1 {
		j = F
		k = ag
		l = c
		n = i
		o = 5
		goto a
	}
	bc = bb
	goto J
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	dN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = dM
	v = dN
	aj = dO
	goto aP
j:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ba
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a8
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = a9
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bb = 0
	goto i
aQ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ak = dV
	goto aR
aS:
	if v != 0 {
		H = ai
		goto aX
	}
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	G = dX
	goto aT
aU:
	a5 = 0
	m.StepsLeft = b - 1
	Fn2345(m, G, 16831967, a5)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		a8 = G
		a9 = aj
		ba = a5
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.StepsLeft = b - 1
	d2 = Fn8202(m, v)
	a = m.M
	b = m.StepsLeft
	al = d2
	goto aZ
a0:
	m.StepsLeft = b - 1
	d4 = Fn5919(m, H, v, al)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	d5 = m.G1
	if d5 == a6 {
		a8 = H
		a9 = al
		ba = a6
		goto j
	}
	a7 = d4
	goto a1
a2:
	bb = a7
	goto i
K:
	ei = *(*int32)(unsafe.Add(a, _consts[85]))
	an = ei
	goto L
M:
	bd = 0
	ek = m.G1
	if ek == 2 {
		goto a3
	}
	ap = an
	aq = c
	be = bd
a4:
	es = m.G1
	if es == 2 {
		goto a5
	}
	ar = bd
a6:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
	I = aq
	J = be
a8:
	eC = m.G1
	bf = 0
	if base.B2i32(eC == bf)|base.B2i32(ar == bf) != 0 {
		goto a9
	}
	bg = I
ba:
	eF = m.G1
	if eF != 0 {
		goto bb
	}
	K = J + 8
bc:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ar == 1) != 0 {
		goto bd
	}
	bh = K
be:
	eJ = m.G1
	if eJ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eT = m.G1
	if eT == 1 {
		j = an
		k = ag
		l = c
		n = i
		o = 6
		goto a
	}
	bl = bk
	goto N
a3:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ao)))
	eq = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ep
	aq = er
	be = eq
	goto a4
l:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bj
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = J
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bk = 0
	goto k
a5:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ar = ey
	goto a6
a7:
	eA = m.G0
	w = eA - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aq
	eB = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = eB
	I = w + 8
	J = w
	goto a8
a9:
	m.StepsLeft = b - 1
	eD = Fn5960(m, I)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bi = I
		bj = 0
		goto l
	}
	bg = eD
	goto ba
bb:
	K = bg
	goto bc
bd:
	as = 1
	m.StepsLeft = b - 1
	eH = Fn4440(m, as, K, ap)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == as {
		bi = K
		bj = as
		goto l
	}
	bh = eH
	goto be
bf:
	m.G0 = J + 16
	bk = bh
	goto k
O:
	m.G0 = g + 16
	m.StepsLeft = b
	return bl
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, o, au, av, aw, ax, ay, e, g, c, Z int32
	var aa, az, aA, aB, aC, aD, aE, aF, p, aG, aH, H, t, h, aI, aJ int32
	var I, ab, aK, ac, u, ad, J, v, K, L, aL, ae, aM, aN, af, N int32
	var O, j, aO, w, f, aP, aQ, ag, aR, P, aS, Q, aT, d, aU, k int32
	var ah, R, i, ai, aV, l, n, aj, aW, ak, S, al, aX, aY, am, T int32
	var U, V, x, aZ, a0, a1, an, y, z, A, q, a2, B, W, X, Y int32
	var a3, ao, a4, a5, C, D, E, F, G, a6, a7, a8, a9, ba, bb, r int32
	var bc, bd, be int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	e = l0
	g = l1
	c = l2
	Z = s
	aa = s
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	p = s
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	t = Z
	h = aa
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	I = t
	ab = s
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
	v = e
	K = g
	L = I
o:
	aL = m.G1
	ae = 0
	if base.B2i32(aL == ae)|base.B2i32(p == ae) != 0 {
		goto p
	}
	af = L
q:
	N = v
	O = K
	j = af
d:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	w = N
	f = O
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	P = w
u:
	aS = m.G1
	if aS != 0 {
		goto v
	}
	Q = base.B2i32(0 <= P)
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	T = Q
	U = f
	V = c
	x = j
y:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto z
	}
	an = T
A:
	y = U
	z = V
	A = x
	q = an
b:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	B = q
	W = y
	X = z
	Y = A
e:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
D:
	a5 = m.G1
	if a5 == 0 {
		goto E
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
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	e = au
	g = av
	c = aw
	Z = ax
	aa = ay
	goto g
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = G
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = h
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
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
	p = aF
	goto i
j:
	aH = m.G0
	H = aH - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 2
	t = base.B2i32(e <= 0)
	h = H
	goto k
l:
	if t != 0 {
		B = e
		W = g
		X = c
		Y = t
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	I = 0
	ab = base.B2i32(e == 1)
	goto m
n:
	if ab != 0 {
		N = e
		O = g
		j = I
		goto d
	}
	ac = base.B2i32(e != 2)
	if e != 2 {
		B = e
		W = g
		X = c
		Y = ac
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ad = 0
	J = base.B2i32(u&1 == ad)
	if J != ad {
		v = u
		K = J
		L = ac
		goto o
	}
	N = u
	O = J
	j = u >> 1
	goto d
p:
	m.StepsLeft = b - 1
	aM = Fn4254(m, v)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		C = v
		D = K
		E = c
		F = L
		G = 0
		goto a
	}
	af = aM
	goto q
r:
	w = h + 8
	f = h + 12
	goto s
t:
	m.StepsLeft = b - 1
	aQ = Fn5333(m, c, w, j, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aR = m.G1
	if aR == ag {
		C = w
		D = f
		E = c
		F = j
		G = ag
		goto a
	}
	P = aQ
	goto u
v:
	Q = P
	goto w
x:
	if Q == 0 {
		y = f
		z = c
		A = j
		q = 2
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == 0 {
		l = f
		n = c
		goto c
	}
	if d&3 != 0 {
		l = f
		n = c
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	k = aU
	ah = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = k | 4096
	if R == k {
		l = ah
		n = R
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == k {
		goto G
	}
	ai = i
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aV = base.B2i32(k != i)
	if k != i {
		k = i
		ah = i
		goto F
	}
	l = i
	n = aV
c:
	aj = 2
	if d == aj {
		y = l
		z = n
		A = d
		q = aj
		goto b
	}
	aW = m.G0
	ak = 16
	S = aW - ak
	m.G0 = S
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = al
	aX = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	aY = Fn6941(m, aX)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + ak
	am = base.B2i32(aY != 0)
	if am == 0 {
		y = l
		z = n
		A = d
		q = d
		goto b
	}
	T = am
	U = l
	V = n
	x = d
	goto y
G:
	ai = R
	goto H
z:
	m.StepsLeft = b - 1
	a0 = Fn7129(m, x)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = T
		D = U
		E = V
		F = x
		G = 2
		goto a
	}
	an = a0
	goto A
B:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
C:
	ao = 1
	m.StepsLeft = b - 1
	Fn6954(m, B, ao, 2)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == ao {
		C = B
		D = W
		E = X
		F = Y
		G = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5383(m *base.Module, l0 int32, l1 int32) int32 {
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
	aL = Fn5298(m, b, v)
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
	aW = Fn5401(m, b)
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
	bi = *(*int32)(unsafe.Add(a, _consts[8]))
	x = bi
	y = aj ^ n - aj
	goto P
Q:
	J = 1
	m.StepsLeft = c - 1
	bk = Fn1604(m, x, J, J)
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
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
	A = bA
	goto z
A:
	m.StepsLeft = c - 1
	Fn2345(m, A, 16887532, 0)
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
	bF = *(*int32)(unsafe.Add(a, _consts[63]))
	V = bF
	goto E
F:
	m.StepsLeft = c - 1
	Fn2345(m, V, 16803948, j)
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
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, j, h int32
	var w, k, i, x, D, ar, as, at, au, av, aw, ax, y, ay, d, az int32
	var aA, aB, l, c, E, aC, F, aD, G, z, A, n, aE, H, o, aF int32
	var aG, p, aH, aI, I, q, r, s, aJ, aK, J, t, K, L, aL, B int32
	var aM, aN, aO, aP, aQ, N, aR, aS, e, O, aT, aU, aV, aW, aX, aY int32
	var aZ, C, a0, a1, a2, a3, P, u, Q, a4, R, a5, S, a6, a7, a8 int32
	var T, a9, U, ba, bb, bc, bd, be, bf, V, bg, bh, bi, W, bj, bk int32
	var bl, X, Y, bm, Z, aa, ab, ac, ad, bn, bo, bp, bq, br, bs, g int32
	var bt, bu, bv int32
	var ae int64
	v = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	j = l0
	h = l1
	w = l2
	k = l3
	i = l4
	x = l6
	D = v
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	y = v
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	c = D
	E = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	A = k
	n = i
l:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(y == H) != 0 {
		goto m
	}
	p = A
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	I = h
p:
	q = I
	r = p
	s = n
b:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	t = J
	K = base.B2i32(J == 0)
r:
	if K != 0 {
		goto s
	}
	L = 1
t:
	if L != 0 {
		goto u
	}
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	X = s
x:
	Y = X
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 28
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	j = ak
	h = al
	w = am
	k = an
	i = ao
	x = ap
	D = aq
	goto f
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ad
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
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
	y = ax
	goto h
i:
	m.StepsLeft = b - 1
	d = Fn8209(m, 400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	if d == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, _consts[86]))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if aA == 0 {
		goto B
	}
C:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d+392))) = l
	*(*int32)(unsafe.Add(a, uint32(d+100))) = l
	*(*int32)(unsafe.Add(a, uint32(d+68))) = l
	*(*int32)(unsafe.Add(a, uint32(d+56))) = l
	c = d
	E = az
	goto j
A:
	m.StepsLeft = b
	return -5
B:
	aB = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(aB)
	goto C
k:
	if i == 0 {
		goto D
	}
	F = 384
	if k&F == F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c+60))) = i
	*(*int32)(unsafe.Add(a, uint32(c+76))) = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = l5
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c+384))) = ae
	*(*int32)(unsafe.Add(a, uint32(c+72))) = E
	*(*int64)(unsafe.Add(a, uint32(c+4))) = ae
	aD = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	G = aD | k
	if k&64 != 0 {
		goto F
	}
	z = G
G:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = z
	A = z
	n = 0
	goto l
D:
	q = h
	r = -21
	s = i
	goto b
E:
	q = h
	r = -403
	s = i
	goto b
F:
	z = G & -9
	goto G
m:
	o = 0
	m.StepsLeft = b - 1
	aF = Fn5418(m, c, h, w, x, o, o, o)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		Z = h
		aa = A
		ab = n
		ac = c
		ad = o
		goto c
	}
	p = aF
	goto n
o:
	aI = base.B2i32(p == 0)
	if p == 0 {
		Y = n
		goto y
	}
	I = aI
	goto p
q:
	t = c
	K = q
	goto r
s:
	L = aJ
	goto t
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
K:
	goto v
H:
	B = 0
	aM = m.G1
	if aM == 2 {
		goto L
	}
	e = t
	O = B
M:
	aT = m.G1
	if aT == 2 {
		goto N
	}
	C = B
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	u = O
	Q = B
Q:
	a4 = m.G1
	R = 0
	if Q&base.B2i32(a4 == R) == R {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(C == 1) != 0 {
		goto T
	}
a:
	W = 1
	bj = m.G1
	if bj == W {
		Z = q
		aa = r
		ab = s
		ac = t
		ad = W
		goto c
	}
	goto I
L:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = aR
	O = aS
	goto M
d:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = U
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = u
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	goto a
N:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	C = aZ
	goto O
P:
	if e == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn8210(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(e+100)))
	m.StepsLeft = b - 1
	Fn8210(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn8210(m, a3)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e+392)))
	u = P
	Q = base.B2i32(P == 0)
	goto Q
R:
	a5 = m.G1
	S = 0
	if base.B2i32(a5 == S)|base.B2i32(C == S) != 0 {
		goto U
	}
V:
	a7 = m.G1
	if a7 == 0 {
		goto W
	}
X:
	goto S
U:
	m.StepsLeft = b - 1
	Fn5413(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		U = 0
		goto d
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn8210(m, u)
	a = m.M
	b = m.StepsLeft
	goto X
T:
	m.StepsLeft = b - 1
	Fn5503(m, e)
	a = m.M
	b = m.StepsLeft
	T = 1
	a9 = m.G1
	if a9 == T {
		U = T
		goto d
	}
	goto a
J:
	m.StepsLeft = b - 1
	Fn8210(m, t)
	a = m.M
	b = m.StepsLeft
	goto K
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	X = r
	goto x
z:
	m.StepsLeft = b
	return Y
}
func Fn5478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, D, f, E, n, F, g, G, H, I, J, ao, ap, aq, ar, as int32
	var at, au, t, av, u, aw, K, v, w, x, e, j, L, y, z, ax int32
	var ay, az, o, aA, N, aB, aC, k, aD, aE, A, aF, O, P, Q, aG int32
	var B, l, aH, aI, p, aJ, aK, R, aL, h, aM, S, T, U, V, q int32
	var r, aN, s, C, aO, aP, W, X, Y, aQ, aR, aS, aT, aU, aV, d int32
	var aW, aX, aY int32
	i = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	D = l0
	f = l1
	E = l2
	n = l3
	F = i
	g = 18031824
	G = i
	H = i
	I = i
	J = i
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	t = i
g:
	av = m.G1
	if av != 0 {
		goto h
	}
	u = base.B2i32(n <= 0)
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	K = G
	v = H
	w = I
	x = J
k:
	e = D
	j = E
	L = n
	y = u
	z = K
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto m
	}
	o = L
n:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(t == N) != 0 {
		goto o
	}
	k = o
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	B = k
	l = y
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	p = B
t:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	h = l
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	U = p
	V = h
x:
	q = U
	r = V
a:
	aN = m.G1
	if aN == 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 40
	ad = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = an
	f = af
	E = ag
	n = ah
	F = ai
	g = ae
	G = aj
	H = ak
	I = al
	J = am
	goto e
c:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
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
	t = au
	goto g
h:
	u = F
	goto i
j:
	if u != 0 {
		goto b
	}
	K = n + 1
	v = g + 20
	w = g + 12
	x = g + 8
	goto k
m:
	if !(uint32(f) <= uint32(e)) {
		az = *(*int32)(unsafe.Add(a, uint32(v)))
		o = az
		goto n
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b
	return ay
o:
	m.StepsLeft = b - 1
	aB = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		W = o
		X = y
		Y = 0
		goto c
	}
	k = aB
	goto p
q:
	if uint32(k) <= 127 {
		goto A
	}
	A = k
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[88]))))
	if A != O {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	B = Q
	l = base.B2i32(Q == aG)
	goto r
A:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))))
	A = aE
	goto B
C:
	if uint32(A) < uint32(O) {
		goto D
	}
	P = -1
E:
	m.StepsLeft = b
	return P
D:
	P = 1
	goto E
s:
	if l != 0 {
		q = B
		r = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	p = aI
	goto t
u:
	m.StepsLeft = b - 1
	aK = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, e, f, g)
	a = m.M
	b = m.StepsLeft
	R = 1
	aL = m.G1
	if aL == R {
		W = p
		X = l
		Y = R
		goto c
	}
	h = aK
	goto v
w:
	if 0 < h {
		goto F
	}
	T = base.B2i32(-2 < h)
	if -2 < h {
		q = 1
		r = T
		goto a
	}
	U = f - e
	V = T
	goto x
F:
	if uint32(f) < uint32(e+h) {
		goto G
	}
	S = h
H:
	q = S
	r = h
	goto a
G:
	S = f - e
	goto H
y:
	s = 1
	C = z - s
	aO = base.B2i32(uint32(s) < uint32(C))
	if uint32(s) < uint32(C) {
		e = e + q
		j = j + s
		L = aO
		y = r
		z = C
		goto l
	}
	goto b
z:
	m.StepsLeft = b
	return 0
}
func Fn5521(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, j, k, l, n, H, o, p, q, r, I, d, f, J, K int32
	var L, s, t, u, v, w, x, e, N, y, O, z, P, A, Q, B int32
	var C, R, D, c, E, S, g, T, F, h, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if G != 0 {
		goto i
	}
	switch i {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	d = -1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if J != 0 {
		goto l
	}
	switch f {
	case 0:
		s = 3
		t = 4
		goto g
	case 1:
		goto m
	default:
	}
b:
	m.StepsLeft = b
	return
i:
	switch i {
	case 0:
		goto n
	case 1:
	default:
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H != -1 {
		goto e
	}
	d = 2
	goto c
n:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == j {
		goto o
	}
	l = j
p:
	if k != 1 {
		goto q
	}
	n = 0
r:
	d = n
	goto c
o:
	l = 1
	goto p
q:
	n = l
	goto r
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I != -1 {
		goto e
	}
	d = 5
	goto c
j:
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p == o {
		goto s
	}
	q = o
t:
	if p == 1 {
		goto u
	}
	r = q
v:
	d = r
	goto c
s:
	q = 4
	goto t
u:
	r = 3
	goto v
f:
	if d < 0 {
		goto b
	}
	if e < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e*24+d<<2)+uint32(_consts[89])))
	switch N {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	default:
	}
d:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = D
	if l1 == D {
		goto h
	}
	c = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(E-8) {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn5512(m, T)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8210(m, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		c = F
		goto C
	}
h:
	goto b
g:
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if v != u {
		goto E
	}
	w = t
F:
	if v == 1 {
		goto G
	}
	x = w
H:
	e = x
	goto f
l:
	switch f {
	case 0:
		s = f
		t = 1
		goto g
	case 1:
	default:
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if K != -1 {
		goto b
	}
	e = 2
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if L != -1 {
		goto b
	}
	e = 5
	goto f
E:
	w = u
	goto F
G:
	x = s
	goto H
x:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	m.StepsLeft = b
	return
B:
	B = 12
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = 0
	C = 16
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1+B))) = 1
	*(*int64)(unsafe.Add(a, uint32(l1+C))) = 8589934591
	m.StepsLeft = b
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
	A = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	*(*int32)(unsafe.Add(a, uint32(l0+A))) = Q
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = -4294967296
	z = 8
	P = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	*(*int32)(unsafe.Add(a, uint32(l0+z))) = P
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = -4294967296
	y = 8
	O = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = O
	goto d
a:
	m.StepsLeft = b - 1
	Fn8210(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
I:
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn5512(m, Y)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	X = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn8210(m, X)
	a = m.M
	b = m.StepsLeft
	goto a
K:
	W = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn5512(m, W)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn5512(m, V)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	h = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn8210(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	switch E {
	case 0:
	case 1:
		goto M
	default:
		goto a
	case 4:
		goto J
	case 5:
		goto L
	case 6:
		goto K
	case 7:
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if S == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if g == 0 {
		goto a
	}
	if g == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8210(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, bk, bl, bm, bn, bo, w, bp, bq, br, bs, d, at, x, au, bt int32
	var bu, bv, bw, bx, by, bz, e, bA, bB, av, aw, p, bC, y, c, bD int32
	var ax, z, bE, bF, bG, bH, bI, A, bJ, bK, bL, bM, B, ay, az, aA int32
	var bN, bO, bP, bQ, bR, bS, bT, R, bU, bV, S, C, D, T, bW, aB int32
	var bX, bY, E, bZ, b0, aC, aD, b1, b2, aE, b3, aF, aG, b4, aH, aI int32
	var b5, b6, b7, b8, b9, ca, F, cb, cc, cd, aJ, ce, q, cf, f, cg int32
	var G, ch, H, ci, cj, ck, cl, cm, r, cn, co, cp, cq, cr, U, I int32
	var aK, V, aL, cs, ct, cu, cv, cw, cx, cy, W, cz, aM, X, Y, Z int32
	var cA, aN, cB, cC, g, cD, aO, cE, cF, aP, aa, cG, aQ, cH, cI, aR int32
	var aS, aT, cJ, cK, cL, cM, cN, cO, s, cP, cQ, cR, aU, aV, cS, J int32
	var cT, cU, K, cV, aW, cW, cX, cY, cZ, c0, ab, c1, c2, c3, h, ac int32
	var ad, c4, c5, c6, c7, c8, c9, da, ae, db, dc, dd, aX, aY, af, aZ int32
	var a0, ag, de, a1, df, dg, ah, dh, di, ai, dj, dk, a2, dl, a3, dm int32
	var a4, a5, dn, do, dp, dq, dr, ds, aj, dt, du, dv, a6, dw, ak, dx int32
	var t, L, dy, dz, N, dA, dB, dC, dD, dE, u, dF, dG, dH, dI, dJ int32
	var al, O, a7, am, a8, dK, dL, dM, dN, dO, dP, dQ, an, dR, a9, ao int32
	var ap, aq, dS, ba, dT, dU, i, dV, bb, dW, dX, bc, ar, dY, bd, dZ int32
	var d0, be, bf, bg, d1, d2, d3, d4, d5, d6, v, d7, d8, d9, bh, ea int32
	var j, eb, P, ec, ed, ee, bi, ef, eg, bj, eh, k, l, n, o, ei int32
	var ej, ek, el, em, en, Q, eo, ep, eq int32
	_ = ef
	as = 0
	bk = m.G1
	if bk == 2 {
		goto l
	}
	d = l0
	at = l1
	x = l2
	au = as
m:
	bt = m.G1
	if bt == 2 {
		goto n
	}
	e = as
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	y = at
	c = au
q:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(e == ax) != 0 {
		goto r
	}
	q = y
s:
	cf = m.G1
	if cf != 0 {
		goto t
	}
	f = base.B2i32(x == 0)
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	G = d
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	J = G
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	K = q
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	ak = K
C:
	dx = m.G1
	if dx == 0 {
		bj = ak
		goto D
	}
	t = J
	L = ak
E:
	dy = m.G1
	if dy == 0 {
		goto F
	}
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	j = L
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	P = f
K:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bj = j
D:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	br = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bp
	at = bs
	x = bq
	au = br
	goto m
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = o
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	m.StepsLeft = b
	return 0
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	e = bz
	goto o
p:
	bB = m.G0
	av = bB - 32
	m.G0 = av
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	p = d + 4
b:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	y = bC
	c = av
	goto q
c:
	switch d {
	case 0:
		p = 18652948
		goto b
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if d&1 != 0 {
		goto S
	}
	aw = 18654428
T:
	p = aw
	goto b
R:
	p = 18652944
	goto b
Q:
	p = 18652940
	goto b
S:
	aw = 18652876
	goto T
r:
	z = 0
	bE = m.G1
	if bE == 2 {
		goto U
	}
	B = y
	ay = z
	az = z
	aA = z
V:
	bN = m.G1
	if bN == 2 {
		goto W
	}
	R = z
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	C = ay
	D = az
	T = aA
Z:
	bW = m.G1
	aB = 0
	if base.B2i32(bW == aB)|base.B2i32(R == aB) != 0 {
		goto aa
	}
	E = B
ab:
	bZ = m.G1
	b0 = m.G1
	if b0 != 0 {
		goto ac
	}
	aC = base.B2i32(E == 2)
ad:
	if aC != 0 {
		goto ae
	}
	aD = 1
af:
	if aD != 0 {
		goto ag
	}
	aG = C
ah:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		k = d
		l = y
		n = x
		o = 0
		goto a
	}
	q = aJ
	goto s
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bJ
	ay = bM
	az = bK
	aA = bL
	goto V
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aI
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aJ = 0
	goto d
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	R = bT
	goto X
Y:
	bV = m.G0
	S = bV - 16
	m.G0 = S
	C = 2
	D = S + 15
	T = S
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn6783(m, B, D, 3956)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aH = B
		aI = 0
		goto e
	}
	E = bX
	goto ab
ac:
	aC = D
	goto ad
ae:
	aD = bZ
	goto af
ag:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(R == 1) != 0 {
		goto aj
	}
	aF = C
ak:
	aG = aF
	goto ah
aj:
	m.StepsLeft = b - 1
	b2 = Fn5914(m, E)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b3 = m.G1
	if b3 == aE {
		aH = E
		aI = aE
		goto e
	}
	aF = b2
	goto ak
ai:
	m.G0 = T + 16
	aJ = aG
	goto d
t:
	f = x
	goto u
v:
	if f != 0 {
		t = d
		L = q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	G = c + 16
	goto w
x:
	H = 0
	ci = m.G1
	if ci == 2 {
		goto al
	}
	U = 16890486
	I = G
	aK = H
	V = H
	aL = H
am:
	cs = m.G1
	if cs == 2 {
		goto an
	}
	W = H
ao:
	cz = m.G1
	if cz == 0 {
		goto ap
	}
	Y = aK
	Z = aL
aq:
	cA = m.G1
	aN = 0
	if base.B2i32(cA == aN)|base.B2i32(W == aN) != 0 {
		goto ar
	}
	g = Y
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	aa = V
au:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(W == 1) != 0 {
		goto av
	}
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = 1
	cS = m.G1
	if cS == aV {
		k = G
		l = q
		n = f
		o = aV
		goto a
	}
	J = aU
	goto y
al:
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
	U = cn
	I = cr
	aK = co
	V = cp
	aL = cq
	goto am
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aT
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aU = 0
	goto f
an:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	W = cy
	goto ao
ap:
	aM = m.G0
	X = aM - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = I
	Y = aM
	Z = X
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aR = Y
		aS = V
		aT = 0
		goto g
	}
	g = cB
	goto as
at:
	aO = g + 16
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cE&32 != 0 {
		goto ay
	}
	aP = aO
az:
	aa = aP
	goto au
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cF
	goto az
av:
	m.StepsLeft = b - 1
	Fn5799(m, g, aa, U, I)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cH = m.G1
	if cH == aQ {
		aR = g
		aS = aa
		aT = aQ
		goto g
	}
	goto aw
ax:
	m.G0 = Z + 16
	aU = g
	goto f
z:
	cU = *(*int32)(unsafe.Add(a, _consts[29]))
	K = cU
	goto A
B:
	aW = 0
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	h = J
	ac = K
	ad = aW
aB:
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	ae = aW
aD:
	db = m.G1
	dc = m.G1
	if dc != 0 {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = 127
	aY = int32(uint32(dd)>>22) & aX
	af = aY
	aZ = base.B2i32(aY != aX)
aF:
	if aZ != 0 {
		goto aG
	}
	a0 = 1
aH:
	ag = 0
	de = m.G1
	if base.B2i32(de == ag)|base.B2i32(ae == ag) != 0 {
		goto aI
	}
	a1 = ag
aJ:
	if a1 != 0 {
		goto aK
	}
	ah = af
aL:
	dh = m.G1
	if dh == 0 {
		goto aM
	}
	ai = ah
aN:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(ae == 1) != 0 {
		goto aO
	}
	a3 = h
aP:
	dm = m.G1
	if dm == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		k = J
		l = K
		n = f
		o = 2
		goto a
	}
	ak = a6
	goto C
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = c1
	ac = c3
	ad = c2
	goto aB
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a5
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = h
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a4
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	a6 = 0
	goto h
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ae = da
	goto aD
aE:
	af = ad
	aZ = ad
	goto aF
aG:
	a0 = db
	goto aH
aI:
	a1 = a0
	goto aJ
aK:
	m.StepsLeft = b - 1
	df = Fn1919(m, h)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		a4 = af
		a5 = 0
		goto i
	}
	ah = df
	goto aL
aM:
	m.StepsLeft = b - 1
	di = Fn1926(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = di
	goto aN
aO:
	m.StepsLeft = b - 1
	dk = Fn5910(m, h, ai, ac, 0, 2)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dl = m.G1
	if dl == a2 {
		a4 = ai
		a5 = a2
		goto i
	}
	a3 = dk
	goto aP
aQ:
	a6 = a3
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto G
H:
	N = 0
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	al = 16890540
	O = c
	a7 = N
	am = N
	a8 = N
aS:
	dK = m.G1
	if dK == 2 {
		goto aT
	}
	an = N
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	ap = a7
	aq = a8
aW:
	dS = m.G1
	ba = 0
	if base.B2i32(dS == ba)|base.B2i32(an == ba) != 0 {
		goto aX
	}
	i = ap
aY:
	dV = m.G1
	if dV == 0 {
		goto aZ
	}
	ar = am
a0:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(an == 1) != 0 {
		goto a1
	}
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		k = t
		l = L
		n = f
		o = 3
		goto a
	}
	j = bh
	goto I
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = dF
	O = dJ
	a7 = dG
	am = dH
	a8 = dI
	goto aS
k:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bg
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aq
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	bh = 0
	goto j
aT:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	an = dQ
	goto aU
aV:
	a9 = m.G0
	ao = a9 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = O
	ap = a9
	aq = ao
	goto aW
aX:
	m.StepsLeft = b - 1
	dT = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		be = ap
		bf = am
		bg = 0
		goto k
	}
	i = dT
	goto aY
aZ:
	bb = i + 16
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if dW&32 != 0 {
		goto a4
	}
	bc = bb
a5:
	ar = bc
	goto a0
a4:
	dX = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = dX
	goto a5
a1:
	m.StepsLeft = b - 1
	Fn5799(m, i, ar, al, O)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dZ = m.G1
	if dZ == bd {
		be = i
		bf = ar
		bg = bd
		goto k
	}
	goto a2
a3:
	m.G0 = aq + 16
	bh = i
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	P = c + 24
	goto K
L:
	m.StepsLeft = b - 1
	Fn5658(m, t, 3441, P)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		k = t
		l = j
		n = P
		o = 4
		goto a
	}
	goto M
N:
	bi = 1
	m.StepsLeft = b - 1
	ef = Fn5919(m, j, 16890504, bi)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bi {
		k = t
		l = j
		n = P
		o = 5
		goto a
	}
	goto O
P:
	m.G0 = c + 32
	m.StepsLeft = b
	return bj
}
func Fn5806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, ar, h, i int32
	var R, J, K, L, N, as, at, au, av, aw, ax, ay, o, az, v, aA int32
	var S, T, w, O, aB, aC, p, x, d, j, k, l, aD, U, aE, V int32
	var aF, aG, P, aH, y, aI, aJ, q, z, aK, aL, W, aM, r, aN, s int32
	var aO, A, X, Y, t, n, u, aP, aQ, aR, c, aS, Z, aa, ab, ac int32
	var ad, ae, af, aT, aU, Q, aV, aW, aX, B, C, D, E, F, G, H int32
	var I, aY, aZ, a0, a1, a2, a3, f, a4, a5, a6 int32
	g = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	i = l1
	R = g
	J = g
	K = g
	L = g
	N = g
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	o = g
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	v = base.B2i32(134217728 <= uint32(i))
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	p = i
	x = v
	d = J
	j = K
	k = L
	l = N
j:
	aD = m.G1
	if p != 0 {
		goto k
	}
	U = 1
l:
	if U != 0 {
		goto m
	}
	y = x
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	q = p
	z = y
p:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	r = z
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	X = q
	Y = d
t:
	t = X
	n = r
	u = Y
b:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	c = t
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	aa = c
	ab = n
	ac = u
	ad = j
	ae = k
	af = l
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	Q = h
z:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 28
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = al
	i = ar
	R = am
	J = an
	K = ao
	L = ap
	N = aq
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = I
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 28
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
	o = ay
	goto f
g:
	v = R
	goto h
i:
	if v != 0 {
		aa = i
		ab = v
		ac = J
		ad = K
		ae = L
		af = N
		goto x
	}
	S = 32 - base.I32_clz(i)
	T = 2
	if uint32(T) < uint32(S) {
		goto D
	}
	w = T
E:
	O = w << 3
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[90]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[91]))))
	p = base.B2i32(15 < uint32(i))
	x = O
	d = int32(12) << (uint(w) % 32)
	j = w
	k = aB
	l = aC
	goto j
D:
	w = S
	goto E
k:
	U = aD
	goto l
m:
	aE = m.G1
	V = 0
	if base.B2i32(aE == V)|base.B2i32(o == V) != 0 {
		goto F
	}
	P = x
G:
	aH = m.G1
	if aH == 0 {
		t = p
		n = P
		u = d
		goto b
	}
	y = P
	goto n
F:
	m.StepsLeft = b - 1
	aF = Fn2944(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		B = h
		C = p
		D = x
		E = d
		F = j
		G = k
		H = l
		I = 0
		goto a
	}
	P = aF
	goto G
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	q = y + 18005748
	z = d + aJ<<2
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn2944(m, z)
	a = m.M
	b = m.StepsLeft
	W = 1
	aM = m.G1
	if aM == W {
		B = h
		C = q
		D = z
		E = d
		F = j
		G = k
		H = l
		I = W
		goto a
	}
	r = aL
	goto r
s:
	s = r + d
	if s == 0 {
		t = q
		n = r
		u = s
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	A = aO << 2
	if A == 0 {
		t = A
		n = r
		u = s
		goto b
	}
	base.MemoryFill(m, s, int32(0), A)
	X = A
	Y = s
	goto t
u:
	m.StepsLeft = b - 1
	aQ = Fn2944(m, 24)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		B = h
		C = t
		D = n
		E = u
		F = j
		G = k
		H = l
		I = 2
		goto a
	}
	c = aQ
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	m.StepsLeft = b
	return c
y:
	aU = *(*int32)(unsafe.Add(a, _consts[64]))
	Q = aU
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16847558, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		B = Q
		C = aa
		D = ab
		E = ac
		F = ad
		G = ae
		H = af
		I = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var j, i, H, p, q, r, s, t, u, aD, aE, aF, aG, aH, aI, aJ int32
	var v, aK, I, aL, aM, w, aN, aO, k, g, aP, J, aQ, aR, x, aS int32
	var aT, K, L, N, aU, O, P, y, z, l, A, B, C, Q, D, R int32
	var E, S, F, aV, T, U, V, h, n, f, o, aW, W, aX, aY, X int32
	var aZ, Y, a0, Z, aa, ab, ac, ad, a1, G, a2, ae, a3, a4, af, ag int32
	var a5, ah, ai, aj, ak, al, am, an, ao, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	j = l0
	i = l1
	H = e
	p = e
	q = e
	r = e
	s = e
	t = e
	u = e
d:
	aD = m.G1
	if aD == 2 {
		goto e
	}
	v = e
f:
	aK = m.G1
	if aK == 0 {
		goto g
	}
	k = j
	g = H
h:
	aP = m.G1
	J = 0
	if base.B2i32(aP == J)|base.B2i32(v == J) != 0 {
		goto i
	}
	x = k
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	O = x
	P = p
	y = t
	z = u
l:
	A = O
	C = P
	D = q
	E = r
	F = s
	l = A
	B = C
	Q = D
	R = E
	S = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto n
	}
	h = B
	n = Q
	f = R
	o = S
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	G = o
q:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	af = f
	ag = G
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 36
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = au
	i = aC
	H = av
	p = aw
	q = ax
	r = ay
	s = az
	t = aA
	u = aB
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ao
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = an
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 36
	m.StepsLeft = b
	return
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	v = aJ
	goto f
g:
	I = j + 20
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if aL&1 == 0 {
		goto w
	}
	w = I
x:
	aN = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	k = aO
	g = w
	goto h
w:
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	w = aM
	goto x
i:
	m.StepsLeft = b - 1
	aQ = m.T0[k].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		ah = k
		ai = p
		aj = q
		ak = r
		al = s
		am = t
		an = u
		ao = 0
		goto a
	}
	x = aQ
	goto j
k:
	aT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	K = 2147483647
	L = x & K
	if L != 0 {
		goto y
	}
	N = K
z:
	aU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	O = 1
	P = N
	y = aT - 1
	z = aU
	goto l
y:
	N = L
	goto z
n:
	T = B & y
	U = z + T<<3
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	h = U
	n = T
	f = V
	o = base.B2i32(uint32(V) < 2)
	goto o
p:
	if o != 0 {
		ac = f
		ad = o
		goto b
	}
	W = base.B2i32(f == 2)
	if f == 2 {
		goto A
	}
	aX = base.B2i32(i != f)
	if i != f {
		ac = aX
		ad = W
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY < 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a0 - 1
	Z = 0
	aa = Z
	ab = Z
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+4))) = ab
	m.StepsLeft = b
	return
A:
	G = W
	goto q
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 < 0 {
		af = ac
		ag = ad
		goto u
	}
	m.StepsLeft = b
	return
B:
	X = g + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ + Y
	aa = -2147483648
	ab = Y
	goto C
r:
	m.StepsLeft = b - 1
	Fn2365(m, 16778257, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a3 = m.G1
	if a3 == ae {
		ah = l
		ai = h
		aj = n
		ak = f
		al = G
		am = y
		an = z
		ao = ae
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	A = l + 1
	C = l + n
	D = n
	E = af
	F = ag
	l = A
	B = C
	Q = D
	R = E
	S = F
	goto m
}
func Fn5869(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2365(m, 16778307, 0)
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
func Fn6185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aQ = Fn5480(m, n, i, f, p, h, C)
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
	aX = Fn1919(m, c)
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
	a0 = Fn1948(m, g, u)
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
	Fn2345(m, G, 16875438, 0)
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
func Fn6219(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, k, I, J, K, L, N, O, P, Q, R, ar, as, at, au, av int32
	var aw, ax, i, ay, u, S, az, aA, v, aB, T, B, w, x, l, aC int32
	var U, C, D, j, E, V, F, n, aD, aE, y, aF, W, X, aG, aH int32
	var f, aI, aJ, z, g, aK, aL, Y, aM, h, aN, aO, aP, aQ, o, Z int32
	var aR, aS, aT, G, aU, A, aV, aW, aX, aa, ab, aY, H, aZ, a0, p int32
	var q, r, s, t, a1, a2, a3, a4, a5, a6, e, a7, a8, a9 int32
	c = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	k = l0
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
	P = c
	Q = c
	R = c
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	i = c
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	B = J
	w = K
	x = L
	l = N
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	U = k
	C = P
	D = Q
j:
	j = U
	E = I
	V = B
	F = O
	n = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if aD == 0 {
		goto l
	}
	y = V
m:
	aF = m.G1
	W = 0
	if base.B2i32(aF == W)|base.B2i32(i == W) != 0 {
		goto n
	}
	f = y
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	z = E
	g = F
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	h = z
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto v
	}
	o = base.B2i32(g == 0)
w:
	if o != 0 {
		goto x
	}
	Z = 1
y:
	if Z != 0 {
		goto z
	}
	A = h
A:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aa = A
C:
	ab = aa
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
b:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 40
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = ah
	I = aq
	J = ai
	K = aj
	L = ak
	N = al
	O = am
	P = an
	Q = ao
	R = ap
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
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 40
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
	i = ax
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	S = u + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if az&32 != 0 {
		goto G
	}
	v = S
H:
	aB = *(*int32)(unsafe.Add(a, uint32(u+12)))
	T = v + aB
	B = base.B2i32(uint32(T) <= uint32(v))
	w = v
	x = u
	l = T
	goto h
G:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	v = aA
	goto H
i:
	if B != 0 {
		goto b
	}
	U = w
	C = k + 8
	D = k + 4
	goto j
l:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	y = aE
	goto m
n:
	X = 0
	m.StepsLeft = b - 1
	aG = Fn5489(m, y, j, l, j, X)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = E
		q = y
		r = F
		s = n
		t = X
		goto a
	}
	f = aG
	goto o
p:
	if f <= 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	z = j - w
	g = aJ
	goto q
r:
	m.StepsLeft = b - 1
	aL = Fn5976(m, x, z, f)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aM = m.G1
	if aM == Y {
		p = z
		q = f
		r = g
		s = n
		t = Y
		goto a
	}
	h = aL
	goto s
t:
	m.StepsLeft = b - 1
	Fn5962(m, h, x)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = h
		q = f
		r = g
		s = n
		t = 2
		goto a
	}
	goto u
v:
	o = n
	goto w
x:
	Z = aP
	goto y
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	G = h
J:
	aU = m.G1
	if aU == 0 {
		ab = G
		goto D
	}
	A = G
	goto A
I:
	m.StepsLeft = b - 1
	aS = Fn1428(m, g, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		p = h
		q = f
		r = g
		s = o
		t = 3
		goto a
	}
	G = aS
	goto J
B:
	m.StepsLeft = b - 1
	aW = Fn7129(m, A)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		p = A
		q = f
		r = g
		s = o
		t = 4
		goto a
	}
	aa = aW
	goto C
E:
	H = j + f
	aZ = base.B2i32(uint32(H) < uint32(l))
	if uint32(H) < uint32(l) {
		j = H
		E = ab
		V = aZ
		F = g
		n = o
		goto k
	}
	goto b
F:
	m.StepsLeft = b
	return 2
}
func Fn6396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, i, ac, ad, ae, af, ag, E, c, g, F int32
	var G, ah, ai, aj, ak, al, am, an, j, ao, ap, H, I, e, f, k int32
	var aq, ar, J, K, z, r, h, as, s, A, B, at, L, au, av, N int32
	var aw, O, ax, d, ay, t, az, u, C, aA, P, aB, Q, R, S, aC int32
	var l, n, o, aD, aE, aF, T, U, V, aG, aH, D, aI, aJ, aK, v int32
	var w, x, y, aL, aM, aN, aO, aP, aQ, p, aR, aS, aT int32
	var W, aU int64
	q = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	E = l0
	c = l1
	g = q
	F = q
	G = q
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	j = q
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	e = E
	f = F
	k = G
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	z = e
	r = g
	h = f
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	B = z
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(j == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	N = B
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	u = N
	C = r
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	Q = u
	R = C
	S = h
u:
	aC = m.G1
	if aC == 0 {
		goto v
	}
	l = Q
	n = R
	o = S
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	T = l
	U = n
	V = o
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	D = T
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	aK = m.G1
	if aK == 0 {
		goto E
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
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	E = ac
	c = ad
	g = ag
	F = ae
	G = af
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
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
	j = an
	goto f
g:
	ap = m.G0
	H = ap - 16
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	e = I
	f = I & 131072
	k = H
	goto h
i:
	if f != 0 {
		Q = e
		R = g
		S = f
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e | 131072
	if c == 0 {
		l = e
		n = g
		o = f
		goto b
	}
	if c&3 != 0 {
		l = e
		n = g
		o = f
		goto b
	}
	ar = base.B2i32(e&31 != 12)
	if e&31 != 12 {
		l = ar
		n = g
		o = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	z = K
	r = J
	h = K
	goto j
k:
	s = z
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18008192 {
		N = s
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if A != 0 {
		s = A
		goto F
	}
	B = A
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, h, 18008192)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = B
		w = r
		x = h
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = c + 20
	if r&1 == 0 {
		goto G
	}
	d = O
H:
	ay = *(*int32)(unsafe.Add(a, _consts[47]))
	W = *(*int64)(unsafe.Add(a, uint32(ay+192)))
	t = d + 8
	aU = *(*int64)(unsafe.Add(a, uint32(t)))
	if W != aU {
		goto I
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if az == 0 {
		T = d
		U = t
		V = h
		goto z
	}
	u = d
	C = t
	goto r
G:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	d = ax
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(t))) = W
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto J
s:
	m.StepsLeft = b - 1
	Fn6397(m, u, 2147483647)
	a = m.M
	b = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		v = u
		w = C
		x = h
		y = P
		goto a
	}
	goto t
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16851771)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = l
		w = n
		x = o
		y = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	aH = *(*int32)(unsafe.Add(a, _consts[28]))
	D = aH
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16876178, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = D
		w = U
		x = V
		y = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, aB, g int32
	var B, C, D, E, F, G, H, aC, aD, aE, aF, aG, aH, aI, t, aJ int32
	var u, aK, I, J, i, c, K, L, N, O, v, aL, w, P, Q, R int32
	var S, T, aM, U, l, h, j, n, aN, V, o, p, aO, x, aP, W int32
	var aQ, aR, q, k, aS, X, aT, aU, Y, aV, y, z, aW, aX, Z, aY int32
	var aa, A, r, aZ, a0, s, a1, ab, a2, ac, a3, a4, ad, a5, ae, af int32
	var ag, a6, ah, ai, aj, ak, al, a7, a8, am, an, ao, a9, ba, bb, bc int32
	var bd, be, e, bf, bg, bh int32
	f = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	g = l0
	B = l1
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	t = f
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	I = C
	J = F
i:
	i = B
	c = I
	K = D
	L = E
	N = J
	O = G
	v = H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto k
	}
	l = K
	h = L
	j = N
	n = O
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	o = l
	p = v
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	q = c
	k = o
p:
	aS = m.G1
	X = 0
	if base.B2i32(aS == X)|base.B2i32(t == X) != 0 {
		goto q
	}
	Y = q
r:
	aV = m.G1
	if aV == 0 {
		ag = k
		goto s
	}
	y = Y
	z = k
b:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	A = y
	r = z
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	s = r
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
y:
	ac = s
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	af = ac
B:
	ag = af
s:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	ai = i
D:
	aj = ai
	ak = ag
	al = p
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
a:
	m.StepsLeft = b
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 32
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = au
	B = aB
	C = av
	D = aw
	E = ax
	F = ay
	G = az
	H = aA
	goto e
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ao
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 32
	m.StepsLeft = b
	return
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	t = aI
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = base.B2i32(u == g)
	if u == g {
		goto a
	}
	I = u
	J = aK
	goto i
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	P = 4
	Q = c + P
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(w+P))) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	S = c - 8
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(T+160))))
	U = 3
	l = base.B2i32(aM&U == U)
	h = T
	j = w
	n = S
	goto l
m:
	if l != 0 {
		aj = i
		ak = l
		al = v
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(h+244)))
	o = base.B2i32(V == 2)
	p = V
	goto n
o:
	if o != 0 {
		y = c
		z = o
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-4)))
	aP = base.B2i32(x == 0)
	if x == 0 {
		y = c
		z = aP
		goto b
	}
	W = 12
	aQ = *(*int32)(unsafe.Add(a, uint32(c-W)))
	aR = *(*int32)(unsafe.Add(a, uint32(x+W)))
	q = aR
	k = aQ
	goto p
q:
	m.StepsLeft = b - 1
	aT = Fn5638(m, p, k, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		am = q
		an = k
		ao = 0
		goto c
	}
	Y = aT
	goto r
t:
	aX = *(*int32)(unsafe.Add(a, uint32(h+24)))
	Z = aX + 16
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY | 2
	aa = *(*int32)(unsafe.Add(a, uint32(h+192)))
	A = aa
	r = base.B2i32(aa == 0)
	goto u
v:
	if r != 0 {
		ac = r
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h+196)))
	s = a0
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a2 = m.G1
	if a2 == ab {
		am = A
		an = s
		ao = ab
		goto c
	}
	goto y
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = a4 + 160
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = a5 & 252
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ae)
	af = ae
	goto B
C:
	ah = i - 1
	if ah == 0 {
		goto a
	}
	ai = ah
	goto D
F:
	a8 = base.B2i32(j != g)
	if j != g {
		i = aj
		c = j
		K = ak
		L = h
		N = a8
		O = n
		v = al
		goto j
	}
	goto a
	goto a
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if u == 18008384 {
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
	Fn2371(m, i, 18008384)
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
	bq = *(*int32)(unsafe.Add(a, _consts[8]))
	x = bq
	y = aq ^ q - aq
	goto N
O:
	R = 1
	m.StepsLeft = b - 1
	bs = Fn1604(m, x, R, R)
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
	V = 3727
	W = d
	X = 3728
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
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aB
	Z = aB
	aa = Y
	goto ab
ac:
	m.StepsLeft = b - 1
	b3 = Fn2501(m, Z, V, W, X, A)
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
	Fn2372(m, r, 16811070)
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
func Fn6456(m *base.Module, l0 int32) int32 {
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
	ar = Fn6475(m, n, j, q, r, p)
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
	au = *(*int32)(unsafe.Add(a, _consts[50]))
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
func Fn6631(m *base.Module, l0 int32) int32 {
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
	if J == 18008752 {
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
	Fn2371(m, w, 18008752)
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
	Fn2372(m, g, 16859712)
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
	cm = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	cn = Fn4410(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	am = cm
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16958983, u)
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
	Fn6649(m, L, B, d)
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
		cV = *(*int32)(unsafe.Add(a, _consts[8]))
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
	cX = Fn1604(m, O, 2, a8)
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
	dB = Fn1856(m, c, i)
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
	dI = Fn7065(m, c, 3729, aC, U)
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
	dM = Fn4445(m, c, 15, 16837676, 16821339)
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
	dP = Fn5233(m, aE, l)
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
func Fn6665(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a1, a2, a3, a4, a5, Y, a6, a7, a8, o, ao, x, a9, ba, bb int32
	var bc, bd, be, bf, h, bg, y, bh, Z, bi, bj, z, aa, bk, ap, aq int32
	var bl, bm, i, ab, bn, ar, bo, bp, bq, br, bs, bt, bu, e, bv, bw int32
	var bx, by, bz, bA, bB, as, bC, at, bD, bE, bF, au, bG, bH, av, aw int32
	var bI, bJ, bK, bL, bM, bN, ax, bO, bP, bQ, bR, bS, ay, az, bT, c int32
	var bU, aA, aB, ac, ad, bV, bW, aC, ae, af, aD, p, q, aE, aF, aG int32
	var ag, ah, ai, aH, aI, aJ, aK, aL, A, d, B, bX, aM, aN, aO, aj int32
	var bY, C, bZ, b0, b1, b2, b3, j, b4, b5, b6, b7, b8, b9, ak, k int32
	var D, aP, E, F, ca, cb, cc, cd, ce, cf, cg, r, ch, ci, G, H int32
	var g, cj, aQ, ck, cl, aR, cm, cn, I, co, aS, cp, cq, al, aT, cr int32
	var cs, aU, aV, ct, J, K, L, cu, cv, cw, s, cx, am, cy, cz, N int32
	var cA, cB, cC, O, cD, aW, P, Q, R, S, T, cE, cF, cG, cH, cI int32
	var cJ, l, cK, cL, cM, aX, cN, aY, f, n, cO, cP, aZ, cQ, cR, cS int32
	var a0, U, cT, cU, V, cV, cW, cX, W, cY, t, u, v, w, cZ, c0 int32
	var c1, c2, c3, c4, an, c5, c6, c7 int32
	X = 0
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	o = l0
	ao = X
	x = X
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	h = X
m:
	bg = m.G1
	if bg != 0 {
		goto n
	}
	y = base.B2i32(o&1 == 0)
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	z = o
	aa = y
q:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(h == ap) != 0 {
		goto r
	}
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	i = z
	ab = aa
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	c = x
w:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	d = i
	B = ab
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	aj = B
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	aY = d
C:
	f = aY
	n = aj
c:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto D
	}
	aZ = base.B2i32(f&1 == 0)
E:
	if cO|aZ != 0 {
		goto F
	}
	U = f >> 1
G:
	cT = m.G1
	if cT == 0 {
		goto H
	}
	V = U
I:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cX = m.G1
	if cX == 0 {
		goto L
	}
	W = V
d:
	cY = m.G1
	if cY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	o = a6
	ao = a7
	x = a8
	goto k
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = w
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = v
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	m.StepsLeft = b
	return 0
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	h = bf
	goto m
n:
	y = ao
	goto o
p:
	if y != 0 {
		i = o
		ab = y
		goto u
	}
	Z = o >> 1
	bi = base.B2i32(uint32(Z) < 16)
	if uint32(Z) < 16 {
		W = Z
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bj
	aa = bi
	goto q
r:
	aq = 0
	m.StepsLeft = b - 1
	Fn2345(m, z, 16865341, aq)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		t = z
		u = aa
		v = x
		w = aq
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ar = 0
	bo = m.G1
	if bo == 2 {
		goto N
	}
	e = i
O:
	bv = m.G1
	if bv == 2 {
		goto P
	}
	as = ar
Q:
	bC = m.G1
	if bC != 0 {
		goto R
	}
	at = base.B2i32(e == 0)
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
U:
	bF = m.G1
	au = 0
	if base.B2i32(bF == au)|base.B2i32(as == au) != 0 {
		goto V
	}
	av = e
W:
	aw = av
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	bT = m.G1
	if bT == az {
		t = i
		u = ab
		v = x
		w = az
		goto a
	}
	c = ay
	goto w
N:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = bu
	goto O
Z:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + ax
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = e
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ax
	ay = 0
	goto e
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto Q
R:
	at = ar
	goto S
T:
	if at != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bE&31 == 5 {
		aw = e
		goto X
	}
f:
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn4449(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto Z
	}
	av = bG
	goto W
Y:
	ay = aw
	goto e
x:
	if c == 2 {
		A = i
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aA <= 0 {
		A = i
		goto g
	}
	aB = c + 16
	ac = 1
	ad = 18010512
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aA != 3) == 0 {
		goto ab
	}
ac:
	aL = ac + 1
	if aL != 13 {
		ac = aL
		ad = ad + 4
		goto aa
	}
	A = c
g:
	d = A
	B = base.B2i32(A == 0)
	goto y
ab:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV&32 != 0 {
		goto ad
	}
	aC = aB
ae:
	ae = ad
	af = aC
	aD = 3
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if q != 0 {
		goto ag
	}
	aE = 0
ah:
	if aE == 0 {
		goto ai
	}
	if uint32((p-65)&255) < 26 {
		goto aj
	}
	ag = p
ak:
	if uint32((q-65)&255) < 26 {
		goto al
	}
	ah = q
am:
	if ag == ah&255 {
		goto an
	}
	if base.I32_extend8_s(ah) < base.I32_extend8_s(ag) {
		goto ao
	}
	aI = -1
ap:
	aJ = aI
aq:
	aK = aJ
ar:
	if aK == 0 {
		W = ac
		goto d
	}
	goto ac
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW
	goto ae
ag:
	aE = p
	goto ah
ai:
	if q&255 != 0 {
		goto as
	}
	aF = 0
at:
	if p != 0 {
		goto au
	}
	aG = aF
av:
	aK = aG
	goto ar
as:
	aF = -1
	goto at
au:
	aG = 1
	goto av
aj:
	ag = p | 32
	goto ak
al:
	ah = q | 32
	goto am
an:
	ai = 1
	aH = aD - ai
	if aH == 0 {
		aJ = 0
		goto aq
	}
	ae = ae + ai
	af = af + ai
	aD = aH
	goto af
ao:
	aI = 1
	goto ap
z:
	if B != 0 {
		f = d
		n = B
		goto c
	}
	aM = d & 3
	if aM != 0 {
		f = d
		n = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		f = d
		n = aO
		goto c
	}
	aj = aO
	goto A
B:
	C = 0
	bZ = m.G1
	if bZ == 2 {
		goto aw
	}
	ak = d
	k = 10
	D = 1
	aP = C
	E = C
	F = C
ax:
	ca = m.G1
	if ca == 2 {
		goto ay
	}
	r = C
az:
	ch = m.G1
	if ch == 0 {
		goto aA
	}
	H = ak
	g = aP
aB:
	cj = m.G1
	aQ = 0
	if base.B2i32(cj == aQ)|base.B2i32(r == aQ) != 0 {
		goto aC
	}
	aR = H
aD:
	cm = m.G1
	if cm == 0 {
		goto aE
	}
	I = aR
aF:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(r == 1) != 0 {
		goto aG
	}
aH:
	cq = m.G1
	if cq == 0 {
		goto aI
	}
	J = I
	K = E
	L = F
aJ:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(r == 2) != 0 {
		goto aK
	}
	s = J
aL:
	cx = m.G1
	if cx != 0 {
		goto aM
	}
	am = base.B2i32(D == 0)
aN:
	cy = m.G1
	if cy == 0 {
		goto aO
	}
	N = s
aP:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 3) != 0 {
		goto aQ
	}
aR:
	cC = m.G1
	if cC == 0 {
		goto aS
	}
	O = N
h:
	cD = m.G1
	if cD == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cN = m.G1
	if cN == 1 {
		t = d
		u = aj
		v = c
		w = 2
		goto a
	}
	aY = aX
	goto C
aw:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ak = b4
	k = b9
	D = b5
	aP = b6
	E = b7
	F = b8
	goto ax
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = T
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = S
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	aX = 0
	goto i
ay:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	r = cg
	goto az
aA:
	ci = m.G0
	G = ci - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	H = G + 12
	g = G
	goto aB
aC:
	m.StepsLeft = b - 1
	ck = Fn5960(m, H)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		P = H
		Q = k
		R = E
		S = F
		T = 0
		goto b
	}
	aR = ck
	goto aD
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = cn
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5964(m, I)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cp = m.G1
	if cp == aS {
		P = I
		Q = k
		R = E
		S = F
		T = aS
		goto b
	}
	goto aH
aI:
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = al + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if cr&32 != 0 {
		goto aU
	}
	aU = aT
aV:
	if D != 0 {
		goto aW
	}
	aV = g + 8
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(al+12)))
	J = ct
	K = aU
	L = aV
	goto aJ
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cs
	goto aV
aW:
	aV = 0
	goto aX
aK:
	m.StepsLeft = b - 1
	cv = Fn1633(m, K, J, L, 0, k, 7)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		P = J
		Q = k
		R = K
		S = L
		T = 2
		goto b
	}
	s = cv
	goto aL
aM:
	am = k
	goto aN
aO:
	if am != 0 {
		O = s
		goto h
	}
	if s != 2 {
		O = s
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = cz
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1638(m, N)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		P = N
		Q = am
		R = K
		S = L
		T = 3
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.G0 = g + 16
	if O == 2 {
		goto aY
	}
	aW = O
aZ:
	aX = aW
	goto i
aY:
	aW = 1
	goto aZ
D:
	aZ = n
	goto E
F:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(h == 3) != 0 {
		goto a0
	}
	a0 = f
a1:
	U = a0
	goto G
a0:
	m.StepsLeft = b - 1
	cR = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		t = f
		u = n
		v = c
		w = 3
		goto a
	}
	a0 = cR
	goto a1
H:
	if uint32(U) < 16 {
		W = U
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	V = cU
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16865341, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		t = V
		u = n
		v = c
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b
	return W
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, am, c int32
	var n, d, h, F, G, H, t, an, ao, ap, aq, ar, as, at, u, au int32
	var av, I, J, v, aw, ax, ay, o, az, w, j, e, aA, x, y, k int32
	var l, K, L, N, O, z, A, P, p, B, aB, Q, aC, aD, q, aE int32
	var R, aF, r, C, aG, S, aH, T, aI, s, aJ, D, E, aK, U, aL int32
	var aM, aN, aO, V, W, aP, X, Y, Z, aQ, aR, aS, aT, aU, aV, g int32
	var aW, aX, aY int32
	i = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	n = l1
	d = l2
	h = l3
	F = i
	G = i
	H = i
	t = i
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	u = i
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	w = F
	j = G
	e = H
j:
	aA = m.G1
	if aA|w == 0 {
		goto k
	}
	B = w
l:
	aB = m.G1
	Q = 0
	if base.B2i32(aB == Q)|base.B2i32(u == Q) != 0 {
		goto m
	}
	q = B
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	R = q
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	r = R
	C = t
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	s = r
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	D = h
	E = s
a:
	aK = m.G1
	if aK != 0 {
		goto v
	}
	U = c + 52
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	if aL != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = E
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aN
	*(*int32)(unsafe.Add(a, uint32(c+28))) = D
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aO
	V = 0
y:
	W = V
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+24))
	al = *(*int32)(unsafe.Add(a, uint32(f)+28))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = af
	n = am
	d = ag
	h = ah
	F = ai
	G = aj
	H = ak
	t = al
	goto f
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Z
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 32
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
	u = at
	goto h
i:
	av = m.G0
	I = av - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if J == 0 {
		o = 16976656
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if aw == 2 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v+4)))
	o = ay
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(az == 0)
	j = o
	e = I
	goto j
B:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	o = ax
	goto c
k:
	x = h
	y = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if l != 0 {
		goto D
	}
	K = 0
E:
	if K == 0 {
		goto F
	}
	O = 1
	if uint32((k-65)&255) < 26 {
		goto G
	}
	z = k
H:
	if uint32((l-65)&255) < 26 {
		goto I
	}
	A = l
J:
	if z == A&255 {
		x = x + O
		y = y + O
		goto C
	}
	if base.I32_extend8_s(A) < base.I32_extend8_s(z) {
		goto K
	}
	P = -1
L:
	p = P
M:
	if p != 0 {
		R = p
		goto p
	}
	B = p
	goto l
D:
	K = k
	goto E
F:
	if l&255 != 0 {
		goto N
	}
	L = 0
O:
	if k != 0 {
		goto P
	}
	N = L
Q:
	p = N
	goto M
N:
	L = -1
	goto O
P:
	N = 1
	goto Q
G:
	z = k | 32
	goto H
I:
	A = l | 32
	goto J
K:
	P = 1
	goto L
m:
	m.StepsLeft = b - 1
	aC = Fn2944(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		X = B
		Y = t
		Z = 0
		goto b
	}
	q = aC
	goto n
o:
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, q, n, d)
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	D = h
	E = q
	goto a
q:
	r = e + 12
	C = e + 8
	goto r
s:
	S = 0
	m.StepsLeft = b - 1
	aH = Fn6698(m, h, j, n, d, S, S, r, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	aI = m.G1
	if aI == T {
		X = r
		Y = C
		Z = T
		goto b
	}
	s = aH
	goto t
u:
	if s != 0 {
		D = j
		E = s
		goto a
	}
	W = -1
	goto z
v:
	V = c
	goto y
w:
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	m.StepsLeft = b - 1
	Fn2967(m, aM)
	a = m.M
	b = m.StepsLeft
	goto x
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
}
func Fn6873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, as, at, au, av, aw, e, ax, ay, az, aA, aB, p, g, P, Q int32
	var q, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, R, S, T, aL, r int32
	var i, aM, U, aN, aO, j, aP, aQ, aR, aS, aT, aU, aV, s, aW, aX int32
	var aY, k, t, u, aZ, a0, a1, a2, a3, a4, a5, v, a6, V, a7, a8 int32
	var w, a9, W, ba, bb, X, Y, bc, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, Z, bl, bm, bn, bo, bp, bq, br, bs, aa, bt, bu, c, l, bv int32
	var bw, bx, by, bz, bA, bB, y, bC, ab, ac, bD, bE, ad, z, bF, ae int32
	var af, bG, bH, ag, bI, bJ, bK, bL, bM, A, bN, bO, bP, n, B, C int32
	var bQ, bR, bS, bT, bU, bV, bW, D, bX, ah, bY, bZ, E, b0, ai, b1 int32
	var b2, aj, ak, b3, b4, b5, b6, b7, b8, F, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, G, ck, cl, cm, o, H, I, cn, co, cp, cq int32
	var cr, cs, ct, J, cu, al, cv, cw, K, cx, am, cy, cz, an, ao, cA int32
	var cB, cC, cD, cE, cF, L, cG, cH, cI, ap, cJ, cK, aq, cL, cM, cN int32
	var cO, cP, cQ, ar, cR, cS, cT, cU, cV, N, O, cW, cX, cY, cZ, c0 int32
	var c1, f, c2, c3, c4 int32
	d = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	p = l0
	g = l1
	P = d
	Q = d
	q = d
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = d
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	r = P
	i = Q
l:
	aM = m.G1
	U = 0
	if base.B2i32(aM == U)|base.B2i32(h == U) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	j = base.B2i32(i == 0)
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	cV = m.G1
	if cV == 0 {
		goto y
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
	e = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = ax
	g = ay
	P = aB
	Q = az
	q = aA
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = O
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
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
	R = aK - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	T = S + 88
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	r = T
	i = aL
	goto l
m:
	m.StepsLeft = b - 1
	Fn7139(m)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		N = q
		O = 0
		goto a
	}
	goto n
o:
	j = q
	goto p
q:
	if j != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto r
s:
	aR = m.G1
	if aR == 2 {
		goto z
	}
	k = 16881804
	t = i
	u = g
A:
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	v = 0
C:
	a6 = m.G1
	V = 0
	if base.B2i32(a6 == V)|base.B2i32(v == V) != 0 {
		goto D
	}
	w = k
E:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto F
	}
G:
	bb = m.G1
	if bb == 0 {
		goto H
	}
I:
	Z = 1
	bl = m.G1
	if bl == Z {
		N = j
		O = Z
		goto a
	}
	goto t
z:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	k = aW
	t = aX
	u = aY
	goto A
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	goto I
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	v = a5
	goto C
D:
	m.StepsLeft = b - 1
	a7 = Fn5892(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		X = k
		Y = 0
		goto b
	}
	w = a7
	goto E
F:
	m.StepsLeft = b - 1
	Fn2473(m, w, t, u)
	a = m.M
	b = m.StepsLeft
	W = 1
	ba = m.G1
	if ba == W {
		X = w
		Y = W
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bo = m.G1
	if bo == 2 {
		goto J
	}
	c = p
	l = g
K:
	bv = m.G1
	if bv == 2 {
		goto L
	}
	y = d
M:
	bC = m.G1
	if bC != 0 {
		goto N
	}
	ab = c
O:
	ac = 0
	bD = m.G1
	if bD == ac {
		goto P
	}
Q:
	bH = m.G1
	ag = 0
	if base.B2i32(bH == ag)|base.B2i32(y == ag) != 0 {
		goto R
	}
S:
	cd = m.G1
	if cd == 0 {
		goto T
	}
c:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(y == 1) != 0 {
		goto U
	}
V:
	cK = m.G1
	if cK == 0 {
		goto W
	}
X:
	cU = m.G1
	if cU == 1 {
		N = j
		O = 2
		goto a
	}
	goto x
J:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = bt
	l = bu
	goto K
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aq
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = l
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto X
L:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	y = bB
	goto M
N:
	ab = 1
	goto O
P:
	if ab == ac {
		goto c
	}
	if c == 0 {
		goto Y
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bE&8220 != 0 {
		goto Z
	}
	ae = c
aa:
	af = ae
ab:
	bG = *(*int32)(unsafe.Add(a, _consts[93]))
	if af == bG {
		goto c
	}
	goto Q
Y:
	af = 0
	goto ab
Z:
	ad = c
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(ad+20)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bF&8220 != 0 {
		ad = z
		goto ac
	}
	ae = z
	goto aa
R:
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	n = 16810652
	B = c
	C = l
ae:
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	D = 0
ag:
	bX = m.G1
	ah = 0
	if base.B2i32(bX == ah)|base.B2i32(D == ah) != 0 {
		goto ah
	}
	E = n
ai:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(D == 1) != 0 {
		goto aj
	}
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
am:
	cc = m.G1
	if cc == 1 {
		aq = 0
		goto d
	}
	goto S
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	n = bN
	B = bO
	C = bP
	goto ae
e:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ak
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto am
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	D = bW
	goto ag
ah:
	m.StepsLeft = b - 1
	bY = Fn5892(m, n)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aj = n
		ak = 0
		goto e
	}
	E = bY
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2473(m, E, B, C)
	a = m.M
	b = m.StepsLeft
	ai = 1
	b1 = m.G1
	if b1 == ai {
		aj = E
		ak = ai
		goto e
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cf = m.G1
	if cf == 2 {
		goto an
	}
	o = 16810711
	H = c
	I = l
ao:
	cn = m.G1
	if cn == 2 {
		goto ap
	}
	J = 0
aq:
	cu = m.G1
	al = 0
	if base.B2i32(cu == al)|base.B2i32(J == al) != 0 {
		goto ar
	}
	K = o
as:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 1) != 0 {
		goto at
	}
au:
	cz = m.G1
	if cz == 0 {
		goto av
	}
aw:
	ap = 1
	cJ = m.G1
	if cJ == ap {
		aq = ap
		goto d
	}
	goto V
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 12
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ck
	H = cl
	I = cm
	goto ao
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ao
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(L))) = an
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	goto aw
ap:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	J = ct
	goto aq
ar:
	m.StepsLeft = b - 1
	cv = Fn5892(m, o)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		an = o
		ao = 0
		goto f
	}
	K = cv
	goto as
at:
	m.StepsLeft = b - 1
	Fn2473(m, K, H, I)
	a = m.M
	b = m.StepsLeft
	am = 1
	cy = m.G1
	if cy == am {
		an = K
		ao = am
		goto f
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6904(m *base.Module, l0 int32, l1 int32) int32 {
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
	aU = Fn6902(m, c, o)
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
	bg = *(*int32)(unsafe.Add(a, _consts[75]))
	y = bg
	z = ak
	goto S
T:
	if y == 0 {
		goto Z
	}
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	if bi == 0 {
		K = y
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = al
	A = al
	goto U
Z:
	K = 18637072
	goto e
V:
	m.StepsLeft = b - 1
	bk = Fn7216(m, A)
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
	bF = Fn5818(m, C, p, q)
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
	t = *(*int32)(unsafe.Add(a, _consts[93]))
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
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = Fn7002(m, q, r, c, o, aa)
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
	Fn2345(m, F, 16929902, G)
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
func Fn7250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aD, aE, aF, aG, aH, C, aI, aJ, aK, D, E, F, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, Z, aT, aU, aV, aW, aX, n, aY, aZ, a0, a1 int32
	var c, aa, e, ab, a2, a3, a4, a5, a6, a7, a8, f, a9, ba, ac, G int32
	var g, bb, bc, ad, H, bd, ae, I, be, bf, h, bg, bh, o, bi, bj int32
	var bk, bl, bm, i, bn, bo, bp, bq, br, J, p, af, K, ag, bs, bt int32
	var bu, bv, bw, bx, by, L, bz, ah, N, O, P, bA, ai, bB, bC, d int32
	var bD, aj, bE, bF, ak, Q, bG, al, bH, bI, am, an, ao, bJ, bK, bL int32
	var bM, bN, bO, j, bP, bQ, bR, ap, aq, bS, q, bT, bU, r, bV, ar int32
	var bW, bX, bY, bZ, b0, R, b1, b2, b3, S, T, as, b4, b5, b6, b7 int32
	var b8, b9, ca, U, cb, cc, k, cd, s, t, ce, at, cf, cg, au, ch int32
	var u, ci, V, cj, ck, av, cl, aw, ax, cm, cn, co, cp, cq, cr, W int32
	var cs, ct, cu, ay, cv, v, cw, cx, cy, cz, cA, cB, cC, cD, X, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, az, cM, cN, cO, cP, cQ, cR, cS, aA int32
	var cT, cU, cV, cW, cX, cY, cZ, l, c0, w, x, y, z, c1, c2, c3 int32
	var c4, c5, c6, A, c7, c8, c9, aB, da, aC, db, dc, dd, de, df, dg int32
	var dh, Y, di, dj, dk int32
	B = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	D = l0
	E = l1
	F = l2
i:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto j
	}
	Z = 0
k:
	if base.B2i32(aL == 0)|base.B2i32(Z == 0) != 0 {
		goto l
	}
	aC = D
m:
	db = m.G1
	if db == 0 {
		goto n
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
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = aI
	E = aJ
	F = aK
	goto i
o:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = D
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = F
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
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
	Z = aS
	goto k
l:
	aT = m.G1
	if aT == 2 {
		goto p
	}
	c = E
	aa = B
	e = F
	ab = B
q:
	a2 = m.G1
	if a2 == 2 {
		goto r
	}
	f = B
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	G = aa
	g = ab
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	H = G
w:
	bd = m.G1
	ae = 0
	if base.B2i32(bd == ae)|base.B2i32(f == ae) != 0 {
		goto x
	}
	h = H
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
A:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	q = c
C:
	bT = m.G1
	if bT == 0 {
		goto D
	}
	r = e
E:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	v = q
G:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	l = v
a:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	da = m.G1
	if da == 1 {
		goto o
	}
	aC = aB
	goto m
p:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aY
	aa = aZ
	e = a1
	ab = a0
	goto q
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = z
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aB = 0
	goto c
r:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	f = a8
	goto s
t:
	ba = m.G0
	ac = ba - 16
	m.G0 = ac
	G = base.B2i32(c == 0)
	g = ac
	goto u
v:
	if G != 0 {
		l = c
		goto a
	}
	if c&3 != 0 {
		l = c
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ad = bc & 1
	if ad != 0 {
		l = c
		goto a
	}
	H = ad
	goto w
x:
	I = 0
	m.StepsLeft = b - 1
	be = Fn5014(m, c, 3028, I, I)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		w = c
		x = H
		y = e
		z = I
		goto b
	}
	h = be
	goto y
z:
	if h == 0 {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto A
B:
	o = 0
	bi = m.G1
	if bi == 2 {
		goto L
	}
	J = 16958630
	p = g
	af = o
	K = o
	ag = o
M:
	bs = m.G1
	if bs == 2 {
		goto N
	}
	L = o
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	O = af
	P = ag
Q:
	bA = m.G1
	ai = 0
	if base.B2i32(bA == ai)|base.B2i32(L == ai) != 0 {
		goto R
	}
	d = O
S:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	Q = K
U:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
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
d:
	aq = 1
	bS = m.G1
	if bS == aq {
		w = c
		x = h
		y = e
		z = aq
		goto b
	}
	q = ap
	goto C
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = bn
	p = br
	af = bo
	K = bp
	ag = bq
	goto M
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ao
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = P
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	ap = 0
	goto d
N:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	L = by
	goto O
P:
	ah = m.G0
	N = ah - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	O = ah
	P = N
	goto Q
R:
	m.StepsLeft = b - 1
	bB = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		am = O
		an = K
		ao = 0
		goto e
	}
	d = bB
	goto S
T:
	aj = d + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bE&32 != 0 {
		goto Y
	}
	ak = aj
Z:
	Q = ak
	goto U
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bF
	goto Z
V:
	m.StepsLeft = b - 1
	Fn5799(m, d, Q, J, p)
	a = m.M
	b = m.StepsLeft
	al = 1
	bH = m.G1
	if bH == al {
		am = d
		an = Q
		ao = al
		goto e
	}
	goto W
X:
	m.G0 = P + 16
	ap = d
	goto d
D:
	bU = *(*int32)(unsafe.Add(a, _consts[94]))
	r = bU
	goto E
F:
	ar = 0
	bW = m.G1
	if bW == 2 {
		goto aa
	}
	S = r
	T = q
	as = ar
ab:
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	U = ar
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	s = T
	t = as
af:
	ce = m.G1
	at = 0
	if base.B2i32(ce == at)|base.B2i32(U == at) != 0 {
		goto ag
	}
	au = s
ah:
	ch = m.G1
	if ch != 0 {
		goto ai
	}
	u = t + 8
aj:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(U == 1) != 0 {
		goto ak
	}
	av = u
al:
	cl = m.G1
	if cl == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		w = q
		x = h
		y = r
		z = 2
		goto b
	}
	v = ay
	goto G
aa:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = b1
	T = b3
	as = b2
	goto ab
g:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = t
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	ay = 0
	goto f
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	U = ca
	goto ad
ae:
	cc = m.G0
	k = cc - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	cd = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cd
	s = k + 8
	t = k
	goto af
ag:
	m.StepsLeft = b - 1
	cf = Fn5960(m, s)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aw = s
		ax = 0
		goto g
	}
	au = cf
	goto ah
ai:
	u = au
	goto aj
ak:
	V = 1
	m.StepsLeft = b - 1
	cj = Fn4440(m, V, u, S)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == V {
		aw = u
		ax = V
		goto g
	}
	av = cj
	goto al
am:
	m.G0 = t + 16
	ay = av
	goto f
H:
	cx = m.G1
	if cx == 2 {
		goto an
	}
	X = v
ao:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	az = 0
aq:
	if base.B2i32(cE == 0)|base.B2i32(az == 0) != 0 {
		goto ar
	}
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
au:
	cY = m.G1
	if cY == 1 {
		w = v
		x = h
		y = r
		z = 3
		goto b
	}
	goto I
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	X = cD
	goto ao
av:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + aA
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = X
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aA
	goto au
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	az = cL
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2486(m, X, 6, 10)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = g + 16
	aB = l
	goto c
n:
	m.StepsLeft = b
	return aC
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, i, e int32
	var c, F, G, t, l, am, an, ao, ap, aq, ar, as, n, at, H, au int32
	var u, k, av, I, aw, ax, J, o, f, ay, K, az, aA, L, N, aB int32
	var p, q, r, aC, aD, O, aE, v, aF, s, P, g, Q, aG, R, S int32
	var T, U, aH, aI, V, aJ, W, X, w, x, Y, y, aK, aL, aM, Z int32
	var aN, z, A, B, C, D, E, aO, aP, aQ, aR, aS, aT, h, aU, aV int32
	var aW int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	i = l0
	e = l1
	c = l2
	F = j
	G = j
	t = j
	l = j
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	n = j
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	u = F
	k = G
h:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(n == I) != 0 {
		goto i
	}
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	o = u
	f = t
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	p = o
	q = k
	r = f
n:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	v = i
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	s = v
	P = p
	g = q
	Q = r
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	w = P
	x = g
	Y = Q
	y = l
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	Z = s
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	i = af
	e = al
	c = ag
	F = ah
	G = ai
	t = aj
	l = ak
	goto d
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
	m.StepsLeft = b
	return 0
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	n = as
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	u = H
	k = au
	goto h
i:
	m.StepsLeft = b - 1
	Fn7259(m, e, c, k, -3)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		z = i
		A = u
		B = k
		C = t
		D = l
		E = 0
		goto b
	}
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(c+24)))
	o = base.B2i32(J == 0)
	f = J
	goto l
m:
	if o != 0 {
		s = i
		P = o
		g = k
		Q = f
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K&8192 != 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = az
	N = aA
y:
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	p = aB - 8
	q = L
	r = N
	goto n
x:
	L = f + 12
	N = int32(uint32(K)>>15) & 127
	goto y
o:
	m.StepsLeft = b - 1
	aD = Fn7318(m, i, e, c, r, q, p)
	a = m.M
	b = m.StepsLeft
	O = 1
	aE = m.G1
	if aE == O {
		z = i
		A = p
		B = q
		C = r
		D = l
		E = O
		goto b
	}
	v = aD
	goto p
q:
	m.StepsLeft = b
	return v
s:
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = g & 1
	if S == 0 {
		goto z
	}
	if g&16 != 0 {
		goto a
	}
	U = int32(uint32(g) >> 4)
A:
	if U&96 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aH != 0 {
		goto a
	}
	if S == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = 4125
a:
	V = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(e+V)))
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = aJ - W<<2
	w = W
	x = X
	Y = R
	y = X - V
	goto t
z:
	T = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if T&1 == 0 {
		U = T
		goto A
	}
	goto a
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	if aI&32 != 0 {
		goto a
	}
	goto C
u:
	m.StepsLeft = b - 1
	aL = Fn7318(m, s, e, c, w, x, y)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		z = s
		A = w
		B = x
		C = Y
		D = y
		E = 2
		goto b
	}
	Z = aL
	goto v
w:
	m.StepsLeft = b
	return Z
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, u, ag, ah, v, w, x, y, g, z int32
	var ai, e, i, aj, j, A, B, C, k, l, c, D, n, o, f, ak int32
	var al, am, an, p, E, F, G, d, H, q, I, J, r, K, L, s int32
	var N, O, ao, P, Q, ap, aq, ar, as, at, au, av, R, aw, ax, ay int32
	var az, aA, aB, aC, S, aD, aE, T, U, t, aF, V, W, aG, aH, aI int32
	var aJ, aK, aL, aM, X, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY int32
	var Y, h int64
	Z = m.G1
	if Z == 2 {
		goto b
	}
	u = 0
c:
	ag = m.G1
	if ag == 0 {
		goto d
	}
e:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(u == P) != 0 {
		goto f
	}
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	m.StepsLeft = b
	return 0
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = af
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	x = *(*int32)(unsafe.Add(a, uint32(w+v)))
	y = 16
	g = *(*int32)(unsafe.Add(a, uint32(x+y)))
	Y = *(*int64)(unsafe.Add(a, uint32(g+y)))
	z = base.I32_wrap_i64(Y)
	if z&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(Y)>>40)) & 255
k:
	i = 8
	aj = *(*int32)(unsafe.Add(a, uint32(x+i)))
	j = 4
	A = l1 + j
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	k = 2
	l = B - C<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = l - j
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	D = 28
	n = c - D
	o = *(*int32)(unsafe.Add(a, uint32(g+i)))
	f = o<<(uint(k)%32) + l
	ak = *(*int32)(unsafe.Add(a, uint32(g+j)))
	if uint32(f+ak<<(uint(k)%32)+D) < uint32(n) {
		goto l
	}
	goto e
j:
	ai = *(*int32)(unsafe.Add(a, uint32(z+4)))
	e = ai
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	p = o - e
	if p <= 0 {
		goto a
	}
	E = p & 7
	if uint32(e-o) <= 4294967288 {
		goto m
	}
	I = 0
n:
	J = 2
	r = B + (e<<2 + I<<(uint(J)%32) - C<<(uint(J)%32))
	K = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	L = K - 1
	if L != 0 {
		r = r + 4
		K = L
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	s = 8
	N = f + s
	*(*int32)(unsafe.Add(a, uint32(N))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = al
	*(*int64)(unsafe.Add(a, uint32(c-s))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	O = 12
	*(*int32)(unsafe.Add(a, uint32(c-O))) = N
	*(*int32)(unsafe.Add(a, uint32(c-20))) = aj
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + O
	*(*int32)(unsafe.Add(a, uint32(c-16))) = am
	*(*int32)(unsafe.Add(a, uint32(l0+s))) = n
	m.StepsLeft = b
	return 10
m:
	F = 0
	G = F
	d = l + e<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d+H))) = h
	q = G - H
	if F-p&2147483640 != q {
		G = q
		d = d + 32
		goto p
	}
	if E == 0 {
		goto a
	}
	I = 0 - q
	goto n
f:
	Q = 0
	ap = m.G1
	if ap == 2 {
		goto q
	}
	R = Q
r:
	aw = m.G1
	if aw == 2 {
		goto s
	}
	S = Q
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	t = R
v:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(S == V) != 0 {
		goto w
	}
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 1 {
		goto i
	}
	goto g
q:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	R = av
	goto r
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + X
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = t
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + X
	goto z
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	S = aC
	goto t
u:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto v
w:
	W = 1
	m.StepsLeft = b - 1
	Fn6950(m, t, W)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == W {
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
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, h, Q, b, k, l, n, o, p, q, r int32
	var s, t, u, v, w, aJ, aK, aL, aM, aN, aO, aP, x, aQ, aR, i int32
	var aS, aT, y, z, R, S, T, aU, U, V, aV, j, A, aW, W, X int32
	var aX, aY, g, B, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, C, D, E, F, G, H, I, J, K, L, N, O, P, bd int32
	var be, Y, bf, Z, bg, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, bh, bi, bj, bk, bl, bm, d, bn, bo, bp int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	Q = l1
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
	u = e
	v = e
	w = e
d:
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	x = e
f:
	aQ = m.G1
	if aQ == 0 {
		goto g
	}
	i = Q
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	j = h
	A = i
j:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(x == W) != 0 {
		goto k
	}
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	g = j
	B = A
a:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = B
	D = b
	E = l
	F = n
	G = o
	H = p
	I = q
	J = r
	K = s
	L = t
	N = u
	O = v
	P = w
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(x == 1) != 0 {
		goto p
	}
	Z = g
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 60
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = au
	Q = av
	b = aw
	k = ax
	l = aI
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aD
	t = aE
	u = aF
	v = aG
	w = aH
	goto d
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 60
	m.StepsLeft = f
	return 0
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = aP
	goto f
g:
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	i = aR
	goto h
i:
	if i != 0 {
		g = h
		B = i
		goto a
	}
	aT = m.G0
	y = 16
	z = aT - y
	m.G0 = z
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R+28)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(S+y)))
	U = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	m.G0 = z + y
	V = base.B2i32(U == T)
	if U == T {
		g = h
		B = V
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[95]))
	j = aV
	A = V
	goto j
k:
	X = 0
	m.StepsLeft = f - 1
	Fn2345(m, j, 16811110, X)
	a = m.M
	f = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		aa = j
		ab = A
		ac = b
		ad = l
		ae = n
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		al = u
		am = v
		an = w
		ao = X
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	C = a0
	D = bc
	E = bb
	F = a1
	G = a2
	H = a3
	I = a4
	J = a5
	K = a6
	L = a7
	N = a8
	O = a9
	P = ba
	goto o
p:
	m.StepsLeft = f - 1
	be = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, C, F, G, H, I, J, K, L, N, O, P, E, D)
	a = m.M
	f = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		aa = g
		ab = C
		ac = D
		ad = E
		ae = F
		af = G
		ag = H
		ah = I
		ai = J
		aj = K
		ak = L
		al = N
		am = O
		an = P
		ao = Y
		goto b
	}
	Z = be
	goto q
r:
	m.StepsLeft = f
	return Z
}
func Fn7542(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, f, ad, ae, af, ag, q, A, B, j, k, aU, aV, aW, aX, aY int32
	var aZ, a0, C, a1, a2, D, E, ah, F, n, r, o, s, a3, G, t int32
	var ai, aj, u, h, g, l, i, a4, a5, ak, H, v, I, al, am, a6 int32
	var p, w, x, a7, an, a8, a9, J, ba, K, y, L, N, bb, O, P int32
	var Q, R, S, T, U, bc, V, W, X, Y, Z, aa, ab, bd, ao, be int32
	var bf, bg, bh, bi, bj, bk, ap, bl, bm, bn, bo, bp, bq, br, aq, bs int32
	var bt, ac, bu, ar, as, bv, bw, bx, by, bz, bA, bB, bC, at, bD, bE int32
	var bF, bG, bH, au, bI, bJ, av, aw, ax, ay, az, aA, aB, aC, bK, bL int32
	var bM, bN, bO, bP, e, bQ, bR, bS int32
	var z, aD, aE int64
	_ = bv
	c = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	f = l0
	ad = c
	ae = c
	af = c
	ag = c
	q = c
	A = c
	B = c
	j = c
	k = c
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	C = c
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	n = ad
	r = ae
	o = af
	s = ag
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = n
	h = r
	g = q
	l = A
	i = B
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	p = u
	w = j
	x = k
m:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(C == an) != 0 {
		goto n
	}
	J = h
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	K = p
	y = J
	L = w
	N = x
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	O = K
	P = y
	Q = g
	R = l
	S = i
	T = L
	U = N
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	V = O
	W = P
	X = Q
	Y = R
	Z = S
	aa = T
	ab = U
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 40
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aK
	ad = aL
	ae = aT
	af = aM
	ag = aN
	q = aO
	A = aP
	B = aQ
	j = aR
	k = aS
	goto e
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aC
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 40
	m.StepsLeft = b
	return
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	C = a0
	goto g
h:
	a2 = m.G0
	D = a2 - 32
	m.G0 = D
	z = l1
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 10
	aE = base.I64_div_u_s(z, aD)
	ah = base.I32_wrap_i64(z-aE*aD) | 48
	*(*uint8)(unsafe.Add(a, uint32(E+D+19))) = uint8(ah)
	F = E - 1
	if 9 < uint64(z) {
		z = aE
		E = F
		goto y
	}
	n = base.B2i32(F == 0)
	r = ah
	o = F
	s = D
	goto i
j:
	if n != 0 {
		O = n
		P = r
		Q = q
		R = A
		S = B
		T = j
		U = k
		goto a
	}
	G = 0 - o
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(t^-1) < uint32(G) {
		V = n
		W = r
		X = q
		Y = t
		Z = G
		aa = j
		ab = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = t - o
	u = base.B2i32(uint32(ai) < uint32(aj))
	h = ai
	g = aj
	l = t
	i = G
	goto k
l:
	if u == 0 {
		goto z
	}
	ak = 1
	if uint32(h) <= uint32(ak) {
		goto A
	}
	H = h
B:
	if 2 <= uint32(g) {
		goto C
	}
	al = H
D:
	am = f + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	p = al
	w = a6
	x = am
	goto m
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = u
	y = a5
	L = j
	N = k
	goto r
A:
	H = ak
	goto B
C:
	v = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < 0 {
		V = v
		W = h
		X = g
		Y = l
		Z = i
		aa = j
		ab = k
		goto b
	}
	I = v << 1
	if uint32(I) < uint32(g) {
		v = I
		goto E
	}
	al = I
	goto D
n:
	m.StepsLeft = b - 1
	a8 = Fn2962(m, w, p, h)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		av = p
		aw = h
		ax = g
		ay = l
		az = i
		aA = w
		aB = x
		aC = 0
		goto c
	}
	J = a8
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if i == 0 {
		O = K
		P = y
		Q = g
		R = l
		S = i
		T = L
		U = N
		goto a
	}
	base.MemoryCopy(m, y+l, o+s+20, i)
	goto t
u:
	m.G0 = s + 32
	m.StepsLeft = b
	return
v:
	ao = 0
	be = m.G1
	if be == 2 {
		goto F
	}
	ap = ao
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	aq = ao
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	ac = ap
K:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto L
	}
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
O:
	au = 1
	bI = m.G1
	if bI == au {
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ab
		aC = au
		goto c
	}
	goto w
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto G
P:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + at
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ac
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + at
	goto O
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aq = br
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = bt
	goto K
L:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn8174(m, 16965872, 33, as, ac)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, U, V, W, X, Y, r, Z, aa, ab, c, n, H, ac, ad, ae int32
	var af, ag, ah, ai, d, aj, ak, h, s, I, o, J, K, al, L, t int32
	var C, u, v, am, w, D, N, an, ao, ap, p, O, aq, P, x, E int32
	var y, z, ar, A, F, Q, as, at, i, q, au, R, av, aw, S, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, e, f, aT, aU, aV, aW, aX, aY, B, aZ int32
	var a0, a1 int32
	var a2, T, a3, j, a4, l, g int64
	_, _ = am, ar
	G = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	c = l0
	n = l2
	H = G
	T = 0
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	d = G
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	i = n
	q = H
	j = T
g:
	au = m.G1
	R = 0
	if base.B2i32(au == R)|base.B2i32(d == R) != 0 {
		goto h
	}
i:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
k:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto l
	}
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(d == 3) != 0 {
		goto n
	}
o:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 4) != 0 {
		goto p
	}
q:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 5) != 0 {
		goto r
	}
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
	k = i
	l = j
u:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 6) != 0 {
		goto v
	}
w:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 7) != 0 {
		goto x
	}
y:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 8) != 0 {
		goto z
	}
A:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 9) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 10) != 0 {
		goto D
	}
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(r)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = Z
	n = ab
	H = aa
	T = a2
	goto c
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = f
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = g
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	d = ai
	goto e
f:
	ak = m.G0
	h = ak - 16
	m.G0 = h
	s = h + 8
	I = l1 + 380
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	J = l1 + 452
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	t = 0
	C = al - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(C-t)>>1) + t
	v = *(*int32)(unsafe.Add(a, uint32(L+u<<2)))
	if o == v {
		goto I
	}
	am = base.B2i32(uint32(v) < uint32(o))
	if uint32(v) < uint32(o) {
		goto J
	}
	w = t
K:
	if uint32(v) < uint32(o) {
		goto L
	}
	D = u - 1
M:
	if uint32(w) <= uint32(D) {
		t = w
		C = D
		goto H
	}
	N = w - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = N + K
	an = *(*int32)(unsafe.Add(a, uint32(L+N<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o - an
N:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(n+4)))
	p = ao + ap
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	x = 0
	E = aq - 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(uint32(E-x)>>1) + x
	z = *(*int32)(unsafe.Add(a, uint32(P+y<<2)))
	if p == z {
		goto P
	}
	ar = base.B2i32(uint32(z) < uint32(p))
	if uint32(z) < uint32(p) {
		goto Q
	}
	A = x
R:
	if uint32(z) < uint32(p) {
		goto S
	}
	F = y - 1
T:
	if uint32(A) <= uint32(F) {
		x = A
		E = F
		goto O
	}
	Q = A - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + O
	as = *(*int32)(unsafe.Add(a, uint32(P+Q<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p - as
U:
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = at
	q = h
	j = a3
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = K + u
	goto N
J:
	w = u + 1
	goto K
L:
	D = C
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = O + y
	goto U
Q:
	A = y + 1
	goto R
S:
	F = E
	goto T
h:
	m.StepsLeft = b - 1
	Fn7549(m, c, 40)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		e = i
		g = j
		f = 0
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn7548(m, c, i, 0)
	a = m.M
	b = m.StepsLeft
	S = 1
	ax = m.G1
	if ax == S {
		e = i
		g = j
		f = S
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn7549(m, c, 44)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		e = i
		g = j
		f = 2
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn7542(m, c, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		e = i
		g = j
		f = 3
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn7549(m, c, 41)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		e = i
		g = j
		f = 4
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn7549(m, c, 45)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = i
		g = j
		f = 5
		goto a
	}
	goto s
t:
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	k = aH
	l = a4
	goto u
v:
	m.StepsLeft = b - 1
	Fn7549(m, c, 40)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		e = k
		g = l
		f = 6
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn7548(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		e = k
		g = l
		f = 7
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn7549(m, c, 44)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		e = k
		g = l
		f = 8
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn7542(m, c, l)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		e = k
		g = l
		f = 9
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn7549(m, c, 41)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		e = k
		g = l
		f = 10
		goto a
	}
	goto E
F:
	m.G0 = q + 16
	goto G
}
func Fn7760(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn7724(m, E, u)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16840579
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(n))) = 16922273
	H = n
	goto N
O:
	m.StepsLeft = b - 1
	bF = Fn8169(m, 18622928, 16974679, H)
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
func Fn8033(m *base.Module, l0 int32) int32 {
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
	r = 16866722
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
	F = Fn8209(m, o)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		q = F
		goto q
	}
	p = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	t = 16956612
	g = aO
	u = L
	goto D
E:
	O = 1
	m.StepsLeft = b - 1
	aQ = Fn8174(m, t, 11, O, g)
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
	aU = Fn8028(m, g, s, j)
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
	bg = Fn8170(m, d, x)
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
