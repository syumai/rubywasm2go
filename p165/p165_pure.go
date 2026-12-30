package p165

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p155"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, r, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, s, j, T, U, V, W, X, c, Y, Z, aa, ab, ac int32
	var k, l, e, t, u, ad, ae, af, ag, ah, ai, aj, v, ak, al, n int32
	var w, am, an, ao, o, p, ap, x, aq, ar, y, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, z, aC, f, aD, A, aE, aF, g, aG, aH int32
	var aI, aJ, aK, aL, B, aM, aN, aO int32
	var C int64
	q = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	i = q
c:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(K == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	f = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = I
	i = J
	goto c
i:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto e
f:
	j = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	k = h
	l = 24
	e = 25577548
	t = j
	u = j
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	v = j
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = t
	p = u
o:
	ap = m.G1
	x = 0
	if base.B2i32(ap == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = e
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto i
	}
	f = z
	goto g
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = Y
	l = Z
	e = aa
	t = ac
	u = ab
	goto k
s:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	z = 0
	goto a
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj
	goto m
n:
	al = m.G0
	n = al - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	am = *(*int32)(unsafe.Add(a, uint32(w+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn5613(m, o, k, l, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	y = aq
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = f + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aE&1 == 0 {
		goto t
	}
	g = A
u:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	m.StepsLeft = b
	return f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aF
	goto u
}
func Fn210(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, v, w, c, x, y, z, A, B, C, D int32
	var h, E, F, G, f, i, j, k, H, I, l, J, d, K, n, o int32
	var L, N, e, O, P, Q, R, S, T, p, U, V, W, X, Y int32
	g = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	c = l0
d:
	x = m.G1
	if x == 2 {
		goto e
	}
	h = g
f:
	E = m.G1
	if E == 0 {
		goto g
	}
	k = g
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	d = c
j:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(h == n) != 0 {
		goto k
	}
l:
	N = m.G1
	if N == 0 {
		goto m
	}
	e = d
a:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	goto d
o:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = T + p
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + p
	m.StepsLeft = b
	return 0
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = D
	goto f
g:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&31 != 12 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	f = G & -2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 27855536 {
		j = 6
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if i != 0 {
		f = i
		goto p
	}
b:
	j = 0
q:
	k = j
	goto h
i:
	if k != 0 {
		e = c
		goto a
	}
	if c == 6 {
		goto r
	}
	l = 0
	if c&-3 == l {
		e = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	d = J
	goto j
r:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	e = I
	goto a
k:
	o = 0
	m.StepsLeft = b - 1
	Fn5036(m, d, 25297491, o)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto o
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return e
}
func Fn211(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, r, ae, af, ag, s, k, l, ah, ai, aj, ak int32
	var al, am, an, t, ao, ap, G, aq, H, u, ar, as, at, au, av, n int32
	var aw, ax, ay, az, v, w, x, y, aA, aB, aC, aD, aE, aF, aG, z int32
	var aH, I, aI, aJ, c, aK, J, aL, aM, K, A, aN, L, aO, aP, N int32
	var O, P, aQ, aR, aS, aT, aU, aV, o, aW, aX, aY, Q, aZ, B, a0 int32
	var R, a1, a2, a3, a4, a5, C, a6, a7, a8, D, d, S, a9, ba, bb int32
	var bc, bd, be, bf, e, bg, bh, p, bi, T, bj, bk, U, bl, bm, g int32
	var bn, bo, V, bp, f, bq, br, bs, q, bt, bu, bv, bw, bx, by, h int32
	var i, j, bz, bA, bB, bC, bD, bE, E, bF, bG, bH, W, bI, bJ, X int32
	var Y, bK, bL, bM, bN, bO, bP, F, bQ, bR, bS int32
	_ = bu
	Z = m.G1
	if Z == 2 {
		goto e
	}
	s = l0
	k = l1
	l = l2
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	t = 0
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
j:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(t == H) != 0 {
		goto k
	}
	B = k
l:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 1) != 0 {
		goto m
	}
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	m.StepsLeft = b
	return
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = ae
	k = af
	l = ag
	goto f
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Y
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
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
	t = an
	goto h
i:
	ap = m.G0
	G = ap - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	goto j
k:
	u = 0
	ar = m.G1
	if ar == 2 {
		goto p
	}
	v = k
	w = l
	x = u
	y = u
q:
	aA = m.G1
	if aA == 2 {
		goto r
	}
	z = u
s:
	aH = m.G1
	I = 0
	if base.B2i32(aH == I)|base.B2i32(z == I) != 0 {
		goto t
	}
	c = y
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	A = x
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(z == 1) != 0 {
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
	aZ = m.G1
	if aZ == 1 {
		X = k
		Y = 0
		goto b
	}
	B = Q
	goto l
p:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = aw
	w = az
	x = ax
	y = ay
	goto q
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	Q = 0
	goto c
r:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	z = aG
	goto s
t:
	m.StepsLeft = b - 1
	aI = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		N = x
		O = y
		P = 0
		goto d
	}
	c = aI
	goto u
v:
	J = c + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aL&32 != 0 {
		goto A
	}
	K = J
B:
	A = K
	goto w
A:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aM
	goto B
x:
	m.StepsLeft = b - 1
	Fn9362(m, c, A, v, w)
	a = m.M
	b = m.StepsLeft
	L = 1
	aO = m.G1
	if aO == L {
		N = A
		O = c
		P = L
		goto d
	}
	goto y
z:
	Q = c
	goto c
m:
	R = 0
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	D = s
	d = B
	S = R
D:
	a9 = m.G1
	if a9 == 2 {
		goto E
	}
	e = R
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	p = S
H:
	bi = m.G1
	T = 0
	if base.B2i32(bi == T)|base.B2i32(e == T) != 0 {
		goto I
	}
	U = p
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	g = U
L:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	f = d
N:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	q = g
P:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
R:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	by = m.G1
	if by == 0 {
		goto U
	}
V:
	W = 1
	bI = m.G1
	if bI == W {
		X = B
		Y = W
		goto b
	}
	goto n
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = a6
	d = a8
	S = a7
	goto D
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = j
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	goto V
E:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	e = bf
	goto F
G:
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	p = bh
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn4593(m, d, p)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = d
		i = p
		j = 0
		goto a
	}
	U = bj
	goto J
K:
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	g = bm
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn5040(m, g, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	bp = m.G1
	if bp == V {
		h = d
		i = g
		j = V
		goto a
	}
	f = bo
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn211(m, 28475996, 25186382)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		h = f
		i = g
		j = 2
		goto a
	}
	q = br
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn10661(m, f, q, D)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		h = f
		i = q
		j = 3
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5210(m, f)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = f
		i = q
		j = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn238(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, x, c, j, k, y, z, A int32
	var B, C, D, E, l, F, G, g, H, I, h, d, J, n, o, K int32
	var L, p, N, O, P, Q, R, S, T, i, U, V, W int32
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = e
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	d = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = v
	j = x
	k = w
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	h = I
	d = g
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	K = Fn10834(m, c, h, o, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == o {
		goto j
	}
	p = K
	goto h
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
}
func Fn242(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, G, H, I, J, p, K, L, c, q, N, O, P, Q, R int32
	var S, T, g, U, V, d, W, r, X, Y, Z, aa, ab, ac, ad, e int32
	var ae, af, ag, ah, ai, aj, ak, h, al, s, am, an, ao, t, ap, i int32
	var aq, u, ar, as, at, au, av, v, aw, ax, ay, az, aA, j, aB, w int32
	var aC, aD, k, aE, aF, aG, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP int32
	var aQ, aR, aS, l, aT, x, aU, aV, aW, y, aX, n, aY, z, aZ, a0 int32
	var a1, a2, a3, A, a4, a5, a6, a7, a8, B, a9, ba, C, D, bb, bc int32
	var bd, be, bf, bg, E, bh, bi, bj int32
	o = 0
	F = m.G1
	if F == 2 {
		goto g
	}
	c = l0
	q = o
h:
	N = m.G1
	if N == 2 {
		goto i
	}
	g = o
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	d = q
l:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(g == r) != 0 {
		goto m
	}
	w = d
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	k = w
p:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	ba = m.G1
	if ba == 0 {
		goto s
	}
c:
	m.StepsLeft = b
	return
g:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = K
	q = L
	goto h
d:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = D
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	m.StepsLeft = b
	return
i:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	g = T
	goto j
k:
	if c != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(c)))
		d = V
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	m.StepsLeft = b
	return
m:
	X = m.G1
	if X == 2 {
		goto t
	}
	e = d
u:
	ae = m.G1
	if ae == 2 {
		goto v
	}
	h = 0
w:
	al = m.G1
	s = 0
	if base.B2i32(al == s)|base.B2i32(h == s) != 0 {
		goto x
	}
y:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	i = e
A:
	aq = m.G1
	if aq == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		C = d
		D = 0
		goto d
	}
	w = j
	goto n
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
	goto u
e:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + v
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = e
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + v
	j = 0
	goto a
v:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn12529(m)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		u = 0
		goto e
	}
	goto y
z:
	m.StepsLeft = b - 1
	ao = Fn12453(m, e)
	a = m.M
	b = m.StepsLeft
	t = 1
	ap = m.G1
	if ap == t {
		u = t
		goto e
	}
	i = ao
	goto A
B:
	if i != 0 {
		*(*int32)(unsafe.Add(a, _consts[6])) = i
		j = -1
		goto a
	}
	j = 0
	goto a
o:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = aD
	goto p
q:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	f = k
D:
	aM = m.G1
	if aM == 2 {
		goto E
	}
	l = 0
F:
	aT = m.G1
	x = 0
	if base.B2i32(aT == x)|base.B2i32(l == x) != 0 {
		goto G
	}
H:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
	n = f
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = 1
	a9 = m.G1
	if a9 == B {
		C = k
		D = B
		goto d
	}
	goto r
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	f = aL
	goto D
f:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + A
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = f
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + A
	goto b
E:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = aS
	goto F
G:
	m.StepsLeft = b - 1
	Fn12529(m)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = 0
		goto f
	}
	goto H
I:
	m.StepsLeft = b - 1
	aW = Fn12453(m, f)
	a = m.M
	b = m.StepsLeft
	y = 1
	aX = m.G1
	if aX == y {
		z = y
		goto f
	}
	n = aW
	goto J
K:
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	goto b
s:
	m.StepsLeft = b - 1
	Fn12693(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
	goto c
}
func Fn274(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, s, t, u, v, w, b, x, y, z, A, B, C, D, g int32
	var E, h, F, i, j, G, H, I, J, K, L, N, k, O, P, Q int32
	var R, S, T, U, l, V, W, d, f, X, n, Y, Z, aa, ab, ac int32
	var ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, p, at, au, av, aw, ax int32
	var e int64
	_ = Y
	q = m.G1
	if q == 2 {
		goto a
	}
	b = l0
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	g = 0
d:
	E = m.G1
	if b != 0 {
		goto e
	}
	h = 1
f:
	if h != 0 {
		goto g
	}
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	b = w
	goto b
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + p
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + p
	m.StepsLeft = c
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto d
e:
	h = E
	goto f
g:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto k
	}
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	goto h
k:
	j = 0
	G = m.G1
	if G == 2 {
		goto n
	}
	k = j
o:
	O = m.G1
	if O == 2 {
		goto p
	}
	l = j
q:
	V = m.G1
	if V == 0 {
		goto r
	}
	f = k
s:
	X = m.G1
	n = 0
	if base.B2i32(X == n)|base.B2i32(l == n) != 0 {
		goto t
	}
u:
	aa = m.G1
	if aa == 0 {
		goto v
	}
w:
	al = m.G1
	if al == 1 {
		goto j
	}
	goto l
n:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	k = N
	goto o
x:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + o
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + o
	goto w
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	l = U
	goto q
r:
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 690
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25254798
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(d))) = 25178575
	f = d
	goto s
t:
	m.StepsLeft = c - 1
	Y = Fn12631(m, 28475104, 25402088, f)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto x
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	m.StepsLeft = c
	return 1
}
func Fn281(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, s, t, u, v, w, b, x, y, z, A, B, C, D, g int32
	var E, h, F, i, j, G, H, I, J, K, L, N, k, O, P, Q int32
	var R, S, T, U, l, V, W, d, f, X, n, Y, Z, aa, ab, ac int32
	var ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, p, at, au, av, aw, ax int32
	var e int64
	_ = Y
	q = m.G1
	if q == 2 {
		goto a
	}
	b = l0
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	g = 0
d:
	E = m.G1
	if b != 0 {
		goto e
	}
	h = 1
f:
	if h != 0 {
		goto g
	}
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	b = w
	goto b
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + p
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + p
	m.StepsLeft = c
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto d
e:
	h = E
	goto f
g:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto k
	}
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	goto h
k:
	j = 0
	G = m.G1
	if G == 2 {
		goto n
	}
	k = j
o:
	O = m.G1
	if O == 2 {
		goto p
	}
	l = j
q:
	V = m.G1
	if V == 0 {
		goto r
	}
	f = k
s:
	X = m.G1
	n = 0
	if base.B2i32(X == n)|base.B2i32(l == n) != 0 {
		goto t
	}
u:
	aa = m.G1
	if aa == 0 {
		goto v
	}
w:
	al = m.G1
	if al == 1 {
		goto j
	}
	goto l
n:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	k = N
	goto o
x:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + o
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + o
	goto w
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	l = U
	goto q
r:
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 918
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25254865
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(d))) = 25178575
	f = d
	goto s
t:
	m.StepsLeft = c - 1
	Y = Fn12631(m, 28475104, 25402088, f)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto x
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	m.StepsLeft = c
	return 1
}
func Fn283(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, s, t, u, v, w, b, x, y, z, A, B, C, D, g int32
	var E, h, F, i, j, G, H, I, J, K, L, N, k, O, P, Q int32
	var R, S, T, U, l, V, W, d, f, X, n, Y, Z, aa, ab, ac int32
	var ad, ae, af, o, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, p, at, au, av, aw, ax int32
	var e int64
	_ = Y
	q = m.G1
	if q == 2 {
		goto a
	}
	b = l0
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	g = 0
d:
	E = m.G1
	if b != 0 {
		goto e
	}
	h = 1
f:
	if h != 0 {
		goto g
	}
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	b = w
	goto b
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + p
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + p
	m.StepsLeft = c
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	g = D
	goto d
e:
	h = E
	goto f
g:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto k
	}
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	goto h
k:
	j = 0
	G = m.G1
	if G == 2 {
		goto n
	}
	k = j
o:
	O = m.G1
	if O == 2 {
		goto p
	}
	l = j
q:
	V = m.G1
	if V == 0 {
		goto r
	}
	f = k
s:
	X = m.G1
	n = 0
	if base.B2i32(X == n)|base.B2i32(l == n) != 0 {
		goto t
	}
u:
	aa = m.G1
	if aa == 0 {
		goto v
	}
w:
	al = m.G1
	if al == 1 {
		goto j
	}
	goto l
n:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	k = N
	goto o
x:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + o
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = f
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + o
	goto w
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	l = U
	goto q
r:
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 973
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25254831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(d))) = 25178575
	f = d
	goto s
t:
	m.StepsLeft = c - 1
	Y = Fn12631(m, 28475104, 25402088, f)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto x
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn12484(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	m.StepsLeft = c
	return 1
}
func Fn309(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, O, P, o, Q, R, S, T, U, V, W, h int32
	var X, Y, c, Z, aa, d, ab, p, q, ac, ad, r, ae, i, af, ag int32
	var ah, ai, aj, s, ak, al, j, k, am, an, ao, ap, aq, ar, as, e int32
	var at, t, au, av, u, aw, ax, ay, v, f, w, x, az, aA, y, aB int32
	var z, aC, aD, aE, A, g, aF, aG, B, C, aH, aI, aJ, l, n, aK int32
	var aL, aM, aN, aO, aP, D, aQ, aR, aS, E, aT, aU, F, G, aV, aW int32
	var aX, aY, aZ, H, a0, a1, a2, a3, a4 int32
	_ = aI
	I = m.G1
	if I == 2 {
		goto d
	}
	o = l0
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	h = 0
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	c = o
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	d = c
k:
	ab = m.G1
	p = 0
	if base.B2i32(ab == p)|base.B2i32(h == p) != 0 {
		goto l
	}
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	r = d
o:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	o = P
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + H
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = F
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + H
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
	h = W
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	c = base.B2i32(Y == 2)
	goto i
j:
	if c != 0 {
		r = c
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	d = aa
	goto k
l:
	q = 0
	m.StepsLeft = b - 1
	Fn5036(m, d, 25250677, q)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		F = d
		G = q
		goto b
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = 0
	af = m.G1
	if af == 2 {
		goto s
	}
	j = i
	k = i
t:
	am = m.G1
	if am == 2 {
		goto u
	}
	e = i
v:
	at = m.G1
	t = 0
	if base.B2i32(at == t)|base.B2i32(e == t) != 0 {
		goto w
	}
	u = j
x:
	aw = m.G1
	ax = m.G1
	if ax != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(ay+572)))
	f = v
	w = base.B2i32(v&2 == 0)
z:
	if w != 0 {
		goto A
	}
	x = 1
B:
	if x != 0 {
		goto C
	}
	g = f
D:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto E
	}
	B = base.B2i32(g&4 == 0)
F:
	if B != 0 {
		goto G
	}
	C = 1
H:
	if C != 0 {
		goto I
	}
c:
	E = 1
	aT = m.G1
	if aT == E {
		F = r
		G = E
		goto b
	}
	goto q
s:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = ak
	k = al
	goto t
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = n
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	goto c
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	e = as
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn11455(m, 4763)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		l = j
		n = 0
		goto a
	}
	u = au
	goto x
y:
	f = u
	w = k
	goto z
A:
	x = aw
	goto B
C:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	z = f
K:
	aC = m.G1
	if aC != 0 {
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+572)))
	A = aE
M:
	g = A
	goto D
J:
	m.StepsLeft = b - 1
	aA = Fn11455(m, 4764)
	a = m.M
	b = m.StepsLeft
	y = 1
	aB = m.G1
	if aB == y {
		l = f
		n = y
		goto a
	}
	z = aA
	goto K
L:
	A = z
	goto M
E:
	B = g
	goto F
G:
	C = aF
	goto H
I:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	goto c
N:
	m.StepsLeft = b - 1
	aI = Fn11455(m, 4765)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = g
		n = 2
		goto a
	}
	goto O
r:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	m.StepsLeft = b
	return 2
}
func Fn337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, g, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	h = l0
	i = q
c:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(J == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	f = i
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = H
	i = I
	goto c
i:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = R
	goto e
f:
	j = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	k = h
	l = 36
	e = 25600628
	t = j
	u = j
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = j
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	o = t
	p = u
o:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = e
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto i
	}
	f = z
	goto g
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = X
	l = Y
	e = Z
	t = ab
	u = aa
	goto k
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	z = 0
	goto a
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = ai
	goto m
n:
	ak = m.G0
	n = ak - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn5613(m, o, k, l, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aD&1 == 0 {
		goto t
	}
	g = A
u:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aE
	goto u
}
func Fn511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, f, j, k, z, A, B int32
	var C, D, E, F, l, G, H, g, h, c, I, n, o, p, J, K int32
	var L, N, q, O, P, Q, R, S, T, i, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	j = d
	k = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
	c = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = w
	j = y
	k = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = m.G0
	g = H - 16
	m.G0 = g
	h = g + 8
	c = g
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn626(m, h, f, o, p)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == p {
		goto j
	}
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = int32(*(*int16)(unsafe.Add(a, uint32(L)+12)))
	m.G0 = c + 16
	q = 1
	m.StepsLeft = b
	return N<<(uint(q)%32) | q
}
func Fn703(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, f, j, k, z, A, B int32
	var C, D, E, F, l, G, H, g, h, c, I, n, o, p, J, K int32
	var L, N, q, O, P, Q, R, S, T, i, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	j = d
	k = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
	c = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = w
	j = y
	k = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = m.G0
	g = H - 16
	m.G0 = g
	h = g + 8
	c = g
	goto f
g:
	o = 0
	p = 1
	m.StepsLeft = b - 1
	Fn626(m, h, f, o, p)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == p {
		goto j
	}
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+12)))
	m.G0 = c + 16
	if N != 0 {
		goto k
	}
	q = 6
l:
	m.StepsLeft = b
	return q
k:
	q = 0
	goto l
}
func Fn783(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, c, S, T, U, V, W, X, Y, k int32
	var Z, q, e, f, aa, r, l, ab, s, t, g, ac, u, ad, ae, n int32
	var af, o, v, h, ag, w, ah, ai, aj, ak, al, x, am, an, i, y int32
	var ao, ap, aq, ar, as, at, au, z, av, aw, j, ax, A, p, ay, az int32
	var d, aA, B, aB, C, aC, aD, aE, aF, aG, aH, D, aI, aJ, aK, E int32
	var F, aL, G, aM, H, I, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV int32
	var aW int32
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	k = 0
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	g = c
j:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(k == u) != 0 {
		goto k
	}
	n = g
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = n
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	G = h
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = R
	goto f
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	m.StepsLeft = b
	return 0
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	k = Y
	goto h
i:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto r
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aa&8220 != 0 {
		goto s
	}
	s = f
t:
	t = s
u:
	g = t
	goto j
c:
	switch c {
	case 0:
		e = 28506244
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	q = 28507740
y:
	e = q
	goto a
w:
	e = 28506240
	goto a
v:
	e = 28506236
	goto a
x:
	q = 28506172
	goto y
r:
	t = 0
	goto u
s:
	r = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+20)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ab&8220 != 0 {
		r = l
		goto z
	}
	s = l
	goto t
k:
	m.StepsLeft = b - 1
	ad = Fn786(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = g
		I = 0
		goto b
	}
	n = ad
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(uint32(o) <= 1073741823) {
		h = o
		goto n
	}
	v = 1
	m.StepsLeft = b
	return o<<(uint(v)%32) | v
o:
	w = 0
	ah = m.G1
	if ah == 2 {
		goto A
	}
	i = h
	y = w
B:
	ao = m.G1
	if ao == 2 {
		goto C
	}
	z = w
D:
	av = m.G1
	if av == 0 {
		goto E
	}
	j = y
F:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(z == A) != 0 {
		goto G
	}
	d = j
H:
	aA = m.G1
	if aA == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 1
	aL = m.G1
	if aL == F {
		H = h
		I = F
		goto b
	}
	G = E
	goto p
A:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = am
	y = an
	goto B
J:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	E = 0
	goto d
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	j = aw
	goto F
G:
	p = 1
	m.StepsLeft = b - 1
	ay = Fn4174(m, j, p, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == p {
		goto J
	}
	d = ay
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	C = 1
L:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = C
	E = d
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = B&-16744449 | 32768
	C = i
	goto L
q:
	m.StepsLeft = b
	return G
}
func Fn784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, Q, R, c, S, T, U, V, W, X, Y, k int32
	var Z, q, e, f, aa, r, l, ab, s, t, g, ac, u, ad, ae, n int32
	var af, o, v, h, ag, w, ah, ai, aj, ak, al, x, am, an, i, y int32
	var ao, ap, aq, ar, as, at, au, z, av, aw, j, ax, A, p, ay, az int32
	var d, aA, B, aB, C, aC, aD, aE, aF, aG, aH, D, aI, aJ, aK, E int32
	var F, aL, G, aM, H, I, aN, aO, aP, aQ, aR, J, aS, aT, aU, aV int32
	var aW int32
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	k = 0
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	g = c
j:
	ac = m.G1
	u = 0
	if base.B2i32(ac == u)|base.B2i32(k == u) != 0 {
		goto k
	}
	n = g
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = n
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	G = h
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = R
	goto f
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + J
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	m.StepsLeft = b
	return 0
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	k = Y
	goto h
i:
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	e = c + 4
a:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto r
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aa&8220 != 0 {
		goto s
	}
	s = f
t:
	t = s
u:
	g = t
	goto j
c:
	switch c {
	case 0:
		e = 28506244
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	q = 28507740
y:
	e = q
	goto a
w:
	e = 28506240
	goto a
v:
	e = 28506236
	goto a
x:
	q = 28506172
	goto y
r:
	t = 0
	goto u
s:
	r = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+20)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ab&8220 != 0 {
		r = l
		goto z
	}
	s = l
	goto t
k:
	m.StepsLeft = b - 1
	ad = Fn786(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = g
		I = 0
		goto b
	}
	n = ad
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if !(uint32(o) <= 1073741823) {
		h = o
		goto n
	}
	v = 1
	m.StepsLeft = b
	return o<<(uint(v)%32) | v
o:
	w = 0
	ah = m.G1
	if ah == 2 {
		goto A
	}
	i = h
	y = w
B:
	ao = m.G1
	if ao == 2 {
		goto C
	}
	z = w
D:
	av = m.G1
	if av == 0 {
		goto E
	}
	j = y
F:
	ax = m.G1
	A = 0
	if base.B2i32(ax == A)|base.B2i32(z == A) != 0 {
		goto G
	}
	d = j
H:
	aA = m.G1
	if aA == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = 1
	aL = m.G1
	if aL == F {
		H = h
		I = F
		goto b
	}
	G = E
	goto p
A:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i = am
	y = an
	goto B
J:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	E = 0
	goto d
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	j = aw
	goto F
G:
	p = 1
	m.StepsLeft = b - 1
	ay = Fn4174(m, j, p, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == p {
		goto J
	}
	d = ay
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = i
	C = 1
L:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = C
	E = d
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = B&-16744449 | 32768
	C = i
	goto L
q:
	m.StepsLeft = b
	return G
}
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var k, o, l, b, n, p, c, q, t, r, e, d, g, h, s, i int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(o) {
		goto d
	}
	if uint32(l4) <= uint32(l3) {
		goto e
	}
	l = o
	b = k
	n = l3
f:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + p
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(p)%32))+uint32(_consts[11]))))
	if q&1024 == 0 {
		goto c
	}
	if b&540672 == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	e = t
	d = b | 262144
a:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	if d&32768 != 0 {
		goto g
	}
	g = d
h:
	h = n + 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(s) {
		i = g
		j = h
		goto b
	}
	if uint32(h) < uint32(l4) {
		l = s
		b = g
		n = h
		goto f
	}
	i = g
	j = h
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = f
	return j - l3
d:
	i = k
	j = l3
	goto b
e:
	i = k
	j = l3
	goto b
c:
	if q&64 == 0 {
		e = c
		d = b
		goto a
	}
	if b&8192 == 0 {
		e = c
		d = b
		goto a
	}
	r = b | 262144
	if !(241 <= uint32(c)) {
		e = c - 32
		d = r
		goto a
	}
	e = c - 80
	d = r
	goto a
g:
	g = d ^ 57344
	goto h
}
func Fn1006(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, C, D, E, F, G, h, H, I, J, e, i, v, K, L, N int32
	var O, P, Q, R, w, S, T, c, U, j, k, l, V, x, y, W int32
	var X, Y, Z, aa, f, ab, ac, ad, ae, n, o, p, z, af, ag, ah int32
	var ai, aj, ak, al, A, am, an, d, q, r, ao, B, s, ap, aq, ar int32
	var as, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, t, aJ, aK, aL int32
	_ = ap
	u = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	e = l0
	i = l1
	v = u
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	w = u
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	j = e
	k = i
	l = v
g:
	V = m.G1
	x = 0
	if base.B2i32(V == x)|base.B2i32(w == x) != 0 {
		goto h
	}
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = H
	i = I
	v = J
	goto c
l:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 12
	m.StepsLeft = b
	return
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = R
	goto e
f:
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = U
	k = c + 8
	l = c
	goto g
h:
	y = 0
	W = m.G1
	if W == 2 {
		goto m
	}
	n = j
	o = 719
	p = k
	z = y
n:
	af = m.G1
	if af == 2 {
		goto o
	}
	A = y
p:
	am = m.G1
	if am == 0 {
		goto q
	}
	q = o
	r = z
r:
	ao = m.G1
	B = 0
	if base.B2i32(ao == B)|base.B2i32(A == B) != 0 {
		goto s
	}
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	goto i
m:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 16
	aa = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = ab
	o = ac
	p = ad
	z = ae
	goto n
v:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	goto a
o:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto p
q:
	an = m.G0
	d = an - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	q = d + 8
	r = d
	goto r
s:
	s = 0
	m.StepsLeft = b - 1
	ap = Fn9403(m, n, 4430, s, q, s)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto v
	}
	goto t
u:
	m.G0 = r + 16
	goto a
j:
	m.G0 = l + 16
	goto k
}
func Fn1010(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, l, K, L, h, e, N, O, P, Q, R, S int32
	var T, i, U, n, V, W, d, X, o, p, j, Y, q, Z, aa, ab int32
	var ac, ad, r, ae, af, f, s, ag, ah, ai, aj, ak, al, am, t, an int32
	var ao, g, ap, u, k, aq, ar, c, as, v, at, w, au, av, aw, ax int32
	var ay, az, x, aA, aB, aC, y, z, aD, A, aE, B, C, D, aF, aG int32
	var aH, aI, aJ, aK, E, aL, aM, aN int32
	F = m.G1
	if F == 2 {
		goto c
	}
	h = l0
	e = l1
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	i = 0
f:
	U = m.G1
	n = 0
	if base.B2i32(U == n)|base.B2i32(i == n) != 0 {
		goto g
	}
	d = e
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	j = h
j:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	A = j
l:
	aE = m.G1
	if aE == 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = K
	e = L
	goto d
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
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
	i = T
	goto f
g:
	m.StepsLeft = b - 1
	V = Fn5656(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		B = h
		C = e
		D = 0
		goto a
	}
	d = V
	goto h
i:
	o = base.B2i32(1073741823 < uint32(d))
	if o != 0 {
		j = o
		goto j
	}
	p = 1
	m.StepsLeft = b
	return d<<(uint(p)%32) | p
k:
	q = 0
	Z = m.G1
	if Z == 2 {
		goto n
	}
	f = d
	s = q
o:
	ag = m.G1
	if ag == 2 {
		goto p
	}
	t = q
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	g = s
s:
	ap = m.G1
	u = 0
	if base.B2i32(ap == u)|base.B2i32(t == u) != 0 {
		goto t
	}
	c = g
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = 1
	aD = m.G1
	if aD == z {
		B = j
		C = d
		D = z
		goto a
	}
	A = y
	goto l
n:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	af = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = ae
	s = af
	goto o
w:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	y = 0
	goto b
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	t = am
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	g = ao
	goto s
t:
	k = 1
	m.StepsLeft = b - 1
	aq = Fn4174(m, g, k, k)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == k {
		goto w
	}
	c = aq
	goto u
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&16384 != 0 {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f
	w = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
	y = c
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = v&-16744449 | 32768
	w = f
	goto y
m:
	m.StepsLeft = b
	return A
}
func Fn1038(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, av, aw, ax, ay, az, aA, p, aB, aC, aD, aE, aF, aG, aH, I int32
	var aI, aJ, aK, ab, T, ac, aL, aM, ad, ae, af, aN, aO, aP, aQ, aR int32
	var q, aS, aT, aU, aV, aW, f, c, J, K, U, aX, aY, aZ, a0, a1 int32
	var a2, a3, i, a4, ag, a5, a6, j, a7, ah, a8, a9, ba, bb, L, bc int32
	var bd, be, V, bf, ai, bg, r, s, t, u, bh, bi, bj, bk, bl, bm int32
	var v, bn, bo, bp, bq, br, aj, bs, bt, bu, bv, bw, w, bx, by, bz int32
	var bA, bB, g, d, N, O, W, bC, bD, bE, bF, bG, bH, bI, k, bJ int32
	var ak, bK, bL, l, bM, al, bN, bO, bP, bQ, P, bR, bS, bT, X, bU int32
	var am, bV, x, y, z, A, bW, bX, bY, bZ, b0, b1, B, b2, b3, b4 int32
	var an, b5, b6, ao, ap, b7, b8, b9, ca, cb, C, cc, cd, ce, cf, cg int32
	var h, e, Q, R, Y, ch, ci, cj, ck, cl, cm, cn, n, co, aq, cp int32
	var cq, o, cr, ar, cs, ct, cu, cv, S, cw, cx, cy, Z, cz, as, cA int32
	var D, E, F, G, cB, cC, cD, cE, cF, cG, H, cH, cI, cJ, cK, aa int32
	var cL, cM, cN, cO, cP, at, cQ, cR, cS, cT, cU int32
	au = m.G1
	if au == 2 {
		goto h
	}
	p = l0
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	I = 0
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
m:
	aM = m.G1
	ad = 0
	if base.B2i32(aM == ad)|base.B2i32(I == ad) != 0 {
		goto n
	}
o:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(I == 1) != 0 {
		goto p
	}
q:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(I == 2) != 0 {
		goto r
	}
s:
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
	p = aA
	goto i
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aa
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + at
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = p
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + at
	m.StepsLeft = b
	return
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	I = aH
	goto k
l:
	aJ = 1
	aK = m.G0
	ab = 16
	T = aK - ab
	m.G0 = T
	m.StepsLeft = b - 1
	ac = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ac
	aL = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	*(*uint8)(unsafe.Add(a, uint32(aL+260))) = uint8(aJ)
	m.G0 = T + ab
	goto m
n:
	ae = 2
	af = 0
	aN = m.G1
	if aN == ae {
		goto t
	}
	f = p
	c = 25222344
	J = 751
	K = ae
	U = af
u:
	aX = m.G1
	if aX == 2 {
		goto v
	}
	i = af
w:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(i == ag) != 0 {
		goto x
	}
	j = U
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
A:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	L = f
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	V = c
E:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
f:
	bq = m.G1
	if bq == 1 {
		aa = 0
		goto d
	}
	goto o
t:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aS
	c = aW
	J = aT
	K = aU
	U = aV
	goto u
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = u
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	goto f
v:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
	goto w
x:
	m.StepsLeft = b - 1
	a5 = Fn9947(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		r = f
		s = c
		t = U
		u = 0
		goto a
	}
	j = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn10914(m, f, j, J, K, 2)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a8 = m.G1
	if a8 == ah {
		r = f
		s = c
		t = j
		u = ah
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	ba = Fn4402(m, f, 0, 10)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		r = f
		s = c
		t = j
		u = 2
		goto a
	}
	L = ba
	goto C
D:
	m.StepsLeft = b - 1
	bd = Fn9947(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = L
		s = c
		t = j
		u = 3
		goto a
	}
	V = bd
	goto E
F:
	ai = 1
	m.StepsLeft = b - 1
	Fn10914(m, L, V, J, K, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == ai {
		r = L
		s = V
		t = j
		u = 4
		goto a
	}
	goto f
p:
	aj = 0
	bs = m.G1
	if bs == 2 {
		goto G
	}
	g = p
	d = 25239434
	N = 752
	O = 4
	W = aj
H:
	bC = m.G1
	if bC == 2 {
		goto I
	}
	k = aj
J:
	bJ = m.G1
	ak = 0
	if base.B2i32(bJ == ak)|base.B2i32(k == ak) != 0 {
		goto K
	}
	l = W
L:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 1) != 0 {
		goto M
	}
N:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto O
	}
	P = g
P:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(k == 3) != 0 {
		goto Q
	}
	X = d
R:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
g:
	an = 1
	b5 = m.G1
	if b5 == an {
		aa = an
		goto d
	}
	goto q
G:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = bx
	d = bB
	N = by
	O = bz
	W = bA
	goto H
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = A
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	goto g
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	k = bI
	goto J
K:
	m.StepsLeft = b - 1
	bK = Fn9947(m, d)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		x = g
		y = d
		z = W
		A = 0
		goto b
	}
	l = bK
	goto L
M:
	m.StepsLeft = b - 1
	Fn10914(m, g, l, N, O, 2)
	a = m.M
	b = m.StepsLeft
	al = 1
	bN = m.G1
	if bN == al {
		x = g
		y = d
		z = l
		A = al
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	bP = Fn4402(m, g, 0, 10)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		x = g
		y = d
		z = l
		A = 2
		goto b
	}
	P = bP
	goto P
Q:
	m.StepsLeft = b - 1
	bS = Fn9947(m, d)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		x = P
		y = d
		z = l
		A = 3
		goto b
	}
	X = bS
	goto R
S:
	am = 1
	m.StepsLeft = b - 1
	Fn10914(m, P, X, N, O, am)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == am {
		x = P
		y = X
		z = l
		A = 4
		goto b
	}
	goto g
r:
	ao = 2
	ap = 0
	b7 = m.G1
	if b7 == ao {
		goto T
	}
	h = p
	e = 25197864
	Q = 753
	R = ao
	Y = ap
U:
	ch = m.G1
	if ch == 2 {
		goto V
	}
	n = ap
W:
	co = m.G1
	aq = 0
	if base.B2i32(co == aq)|base.B2i32(n == aq) != 0 {
		goto X
	}
	o = Y
Y:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 1) != 0 {
		goto Z
	}
aa:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(n == 2) != 0 {
		goto ab
	}
	S = h
ac:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 3) != 0 {
		goto ad
	}
	Z = e
ae:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 4) != 0 {
		goto af
	}
e:
	cK = m.G1
	if cK == 1 {
		aa = 2
		goto d
	}
	goto s
T:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = cc
	e = cg
	Q = cd
	R = ce
	Y = cf
	goto U
c:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = G
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = F
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto e
V:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = cn
	goto W
X:
	m.StepsLeft = b - 1
	cp = Fn9947(m, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		D = h
		E = e
		F = Y
		G = 0
		goto c
	}
	o = cp
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10914(m, h, o, Q, R, 2)
	a = m.M
	b = m.StepsLeft
	ar = 1
	cs = m.G1
	if cs == ar {
		D = h
		E = e
		F = o
		G = ar
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	cu = Fn4402(m, h, 0, 10)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		D = h
		E = e
		F = o
		G = 2
		goto c
	}
	S = cu
	goto ac
ad:
	m.StepsLeft = b - 1
	cx = Fn9947(m, e)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		D = S
		E = e
		F = o
		G = 3
		goto c
	}
	Z = cx
	goto ae
af:
	as = 1
	m.StepsLeft = b - 1
	Fn10914(m, S, Z, Q, R, as)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == as {
		D = S
		E = Z
		F = o
		G = 4
		goto c
	}
	goto e
	goto e
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, v, j, f, d, w, x, y, z int32
	var A, B, C, k, D, E, c, g, h, F, l, G, H, n, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	f = l1
	d = l2
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
	h = f
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = t
	f = u
	d = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = c
	h = c + 8
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn11445(m, 754, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	n = G
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return n
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, t, u, v, j, f, d, w, x, y, z int32
	var A, B, C, k, D, E, c, g, h, F, l, G, H, n, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	f = l1
	d = l2
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
	h = f
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	I = m.G1
	if I == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = t
	f = u
	d = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	g = c
	h = c + 8
	goto f
g:
	m.StepsLeft = b - 1
	G = Fn11445(m, 756, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	n = G
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return n
}
func Fn1104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn1108(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, h, I, J, K, d, i, e, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = f
	l = f
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = f
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = c
	i = k
	e = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	k = y
	l = x
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	d = K
	i = I
	e = h
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	N = Fn10834(m, i, d, p, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == p {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn1110(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, h, I, J, K, d, i, e, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = f
	l = f
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = f
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = c
	i = k
	e = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	k = y
	l = x
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	d = K
	i = I
	e = h
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	N = Fn10834(m, i, d, p, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == p {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn1111(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, g, w, x, y, c, k, l, z, A, B int32
	var C, D, E, F, n, G, H, h, I, J, K, d, i, e, L, o int32
	var p, N, O, q, P, Q, R, S, T, U, V, j, W, X, Y int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	k = f
	l = f
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = f
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = c
	i = k
	e = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	q = d
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = w
	k = y
	l = x
	goto b
j:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	h = H - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	d = K
	i = I
	e = h
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	N = Fn10834(m, i, d, p, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == p {
		goto j
	}
	q = N
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, e, u, v, w, x, c, g, h, j, y int32
	var z, A, B, C, D, E, k, F, l, d, G, n, o, H, I, J int32
	var K, L, N, O, P, Q, f, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	g = l1
	h = l2
	j = i
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	k = i
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	d = j
g:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(k == n) != 0 {
		goto h
	}
i:
	I = m.G1
	if I == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = u
	g = v
	h = w
	j = x
	goto c
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if l == 0 {
		goto a
	}
	d = l
	goto g
h:
	o = 1
	m.StepsLeft = b - 1
	Fn1239(m, c, g, d, o, h)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == o {
		goto k
	}
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = J
	m.StepsLeft = b - 1
	Fn5800(m, d, 40)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn1246(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, l, n, o, p, q, h, r, s, e, f, t, u, v, w, x int32
	var y, z, i, A, B, b, C, j, D, E, d, F, G, H, I, J int32
	var K, L, N, O, P, Q, k, R, S, T int32
	g = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	e = l0
	f = g
b:
	t = m.G1
	if t == 2 {
		goto c
	}
	i = g
d:
	A = m.G1
	if A == 0 {
		goto e
	}
	b = e
f:
	C = m.G1
	j = 0
	if base.B2i32(C == j)|base.B2i32(i == j) != 0 {
		goto g
	}
	d = f
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 8
	q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = r
	f = s
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = c
	return 0
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	i = z
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)+128))
	b = B
	goto f
g:
	m.StepsLeft = c - 1
	D = Fn5775(m, 8)
	a = m.M
	c = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto j
	}
	d = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c
	return d
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	goto l
}
func Fn1389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, d, r, s, t, u, c, g, h, e, v, w int32
	var x, y, z, A, B, C, j, D, E, i, F, k, G, H, I, J int32
	var K, L, N, O, f, P, Q, R int32
	l = m.G1
	if l == 2 {
		goto a
	}
	c = l0
	g = l1
	h = l2
	e = l3
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	j = 0
d:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	i = e
f:
	F = m.G1
	k = 0
	if base.B2i32(F == k)&base.B2i32(k <= i) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 16
	q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = r
	g = s
	h = t
	e = u
	goto b
i:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 16
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	m.StepsLeft = b - 1
	D = Fn1387(m, c, g, h, e)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	i = D
	goto f
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	H = G&63487 | i<<11&2048
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(H)
	goto h
}
func Fn1415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, i, D, E, j, c, F, G, H, I, J, K int32
	var L, f, N, d, O, P, k, Q, R, l, g, S, n, T, U, V int32
	var W, X, o, Y, Z, e, h, aa, ab, ac, ad, ae, af, ag, ah, p int32
	var ai, aj, q, ak, al, am, an, ao, ap, aq, r, ar, as, at, s, t int32
	var au, u, av, v, w, aw, ax, ay, az, aA, aB, x, aC, aD, aE int32
	y = m.G1
	if y == 2 {
		goto c
	}
	j = l0
	c = l1
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	f = 0
f:
	N = m.G1
	if N != 0 {
		goto g
	}
	d = base.B2i32(c&1 == 0)
h:
	O = m.G1
	if d|O != 0 {
		goto i
	}
	g = c >> 1
j:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
	u = d
l:
	av = m.G1
	if av == 0 {
		goto m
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
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	c = E
	goto d
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = w
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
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
	f = L
	goto f
g:
	d = j
	goto h
i:
	P = m.G1
	k = 0
	if base.B2i32(P == k)|base.B2i32(f == k) != 0 {
		goto n
	}
	l = c
o:
	g = l
	goto j
n:
	m.StepsLeft = b - 1
	Q = Fn7407(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		v = c
		w = 0
		goto a
	}
	l = Q
	goto o
k:
	n = 0
	T = m.G1
	if T == 2 {
		goto p
	}
	e = n
	h = g
q:
	aa = m.G1
	ab = m.G1
	if ab == 2 {
		goto r
	}
	p = n
s:
	if base.B2i32(aa == 0)|base.B2i32(p == 0) != 0 {
		goto t
	}
	q = e
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = 1
	au = m.G1
	if au == t {
		v = g
		w = t
		goto a
	}
	u = s
	goto l
p:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = Y
	h = Z
	goto q
w:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	s = 0
	goto b
r:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto s
t:
	m.StepsLeft = b - 1
	ai = Fn7960(m, e, h)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto w
	}
	q = ai
	goto u
v:
	s = q
	goto b
m:
	m.StepsLeft = b
	return u
}
func Fn1494(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, U, V, W, X, Y, x, Z, aa, f, q, ab, ac, ad, ae, af int32
	var ag, ah, r, ai, y, h, aj, ak, al, am, an, i, ao, ap, aq, ar int32
	var c, d, g, z, as, at, au, av, aw, ax, ay, s, az, e, aA, aB int32
	var A, B, C, j, k, aC, t, D, aD, E, aE, aF, aG, F, aH, G int32
	var l, n, aI, aJ, u, aK, H, aL, aM, I, J, K, L, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, aV, N, aW, v, aX, aY, p, aZ, O, a0 int32
	var a1, P, a2, Q, R, S, a3, a4, a5, a6, a7, a8, T, a9, ba, bb int32
	w = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	f = l0
	q = w
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	r = w
h:
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(r == y) != 0 {
		goto i
	}
	v = q
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	p = f
l:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(r == 1) != 0 {
		goto m
	}
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	P = p
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = Z
	q = aa
	goto f
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = S
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	r = ah
	goto h
i:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto r
	}
	c = f
	d = 25743500
	g = h
	z = h
s:
	as = m.G1
	if as == 2 {
		goto t
	}
	s = h
u:
	az = m.G1
	if az != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	C = h
	j = g
	k = e
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
A:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(s == E) != 0 {
		goto B
	}
C:
	aF = m.G1
	if aF == 0 {
		goto D
	}
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
	l = j
	n = k
a:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	u = d
H:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(s == 1) != 0 {
		goto I
	}
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		Q = f
		R = q
		S = 0
		goto b
	}
	v = N
	goto j
r:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = ao
	d = ap
	g = ar
	z = aq
	goto s
d:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = L
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	N = 0
	goto c
t:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	s = ay
	goto u
v:
	e = z
	goto w
x:
	if e != 0 {
		l = g
		n = e
		goto a
	}
	if c&3 != 0 {
		l = g
		n = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		l = g
		n = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	j = A
	k = B
	goto y
z:
	t = C
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	D = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if D != 0 {
		t = D
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, k, d)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = d
		J = j
		K = k
		L = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = c + 20
	if j&1 != 0 {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH
N:
	N = G
	goto c
M:
	G = F
	goto N
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn5077(m, c, u)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		I = u
		J = l
		K = n
		L = H
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if v != 0 {
		P = f
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, _consts[16]))
	p = aY
	goto l
m:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a0 = m.G1
	if a0 == O {
		Q = p
		R = v
		S = O
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return P
}
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, w, W, X, g, p, Y, Z, aa, ab, ac, ad int32
	var ae, q, af, x, h, ag, ah, ai, aj, ak, i, al, am, an, ao, c int32
	var d, f, y, ap, aq, ar, as, at, au, av, r, aw, e, ax, ay, z int32
	var A, B, j, k, az, s, C, aA, D, aB, aC, aD, E, aE, F, l int32
	var n, aF, aG, t, aH, G, aI, aJ, H, I, J, K, aK, aL, aM, aN int32
	var aO, aP, o, aQ, aR, aS, L, aT, u, aU, aV, v, aW, N, aX, aY int32
	var aZ, O, P, a0, a1, a2, a3, a4, a5, Q, a6, a7, a8 int32
	R = m.G1
	if R == 2 {
		goto e
	}
	g = l0
	p = l1
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	q = 0
h:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(q == x) != 0 {
		goto i
	}
	u = g
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	v = u
l:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = W
	p = X
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	m.StepsLeft = b
	return 0
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	q = ae
	goto h
i:
	h = 0
	ag = m.G1
	if ag == 2 {
		goto r
	}
	c = g
	d = 25743500
	f = h
	y = h
s:
	ap = m.G1
	if ap == 2 {
		goto t
	}
	r = h
u:
	aw = m.G1
	if aw != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	B = h
	j = f
	k = e
y:
	az = m.G1
	if az == 0 {
		goto z
	}
A:
	aA = m.G1
	D = 0
	if base.B2i32(aA == D)|base.B2i32(r == D) != 0 {
		goto B
	}
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
E:
	aD = m.G1
	if aD == 0 {
		goto F
	}
	l = j
	n = k
a:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	t = d
H:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G1
	if aT == 1 {
		O = g
		P = 0
		goto b
	}
	u = L
	goto j
r:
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
	c = al
	d = am
	f = ao
	y = an
	goto s
d:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
	L = 0
	goto c
t:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto u
v:
	e = y
	goto w
x:
	if e != 0 {
		l = f
		n = e
		goto a
	}
	if c&3 != 0 {
		l = f
		n = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		l = f
		n = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	B = A
	j = z
	k = A
	goto y
z:
	s = B
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == s {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if C != 0 {
		s = C
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, k, d)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		H = d
		I = j
		J = k
		K = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	E = c + 20
	if j&1 != 0 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aE
N:
	L = F
	goto c
M:
	F = E
	goto N
G:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aG
	goto H
I:
	m.StepsLeft = b - 1
	Fn5077(m, c, t)
	a = m.M
	b = m.StepsLeft
	G = 1
	aI = m.G1
	if aI == G {
		H = t
		I = l
		J = n
		K = G
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u != 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, _consts[16]))
	v = aV
	goto l
m:
	m.StepsLeft = b - 1
	Fn5036(m, v, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	N = 1
	aX = m.G1
	if aX == N {
		O = v
		P = N
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return p
}
func Fn1547(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, E, F, G, H, I, r, J, K, h, i, L, N, O, P, Q int32
	var R, S, T, s, j, U, V, W, X, Y, d, Z, aa, ab, ac, ad int32
	var k, l, f, t, u, ae, af, ag, ah, ai, aj, ak, v, al, am, n int32
	var w, an, ao, ap, o, p, aq, x, ar, as, y, at, au, av, aw, ax int32
	var ay, az, e, aA, aB, aC, z, aD, g, aE, A, aF, aG, c, aH, B int32
	var aI, aJ, aK, aL, aM, aN, C, aO, aP, aQ int32
	var D int64
	q = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	h = l0
	i = q
c:
	L = m.G1
	N = m.G1
	if N == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(L == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	g = i
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 8
	I = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = J
	i = K
	goto c
i:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	m.StepsLeft = b
	return 0
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto e
f:
	j = 0
	U = m.G1
	if U == 2 {
		goto j
	}
	k = h
	l = 40
	f = 25743564
	t = j
	u = j
k:
	ae = m.G1
	if ae == 2 {
		goto l
	}
	v = j
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	o = t
	p = u
o:
	aq = m.G1
	x = 0
	if base.B2i32(aq == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = f
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = m.G1
	if aD == 1 {
		goto i
	}
	g = z
	goto g
j:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Z
	l = aa
	f = ab
	t = ad
	u = ac
	goto k
s:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
	z = 0
	goto a
l:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto m
n:
	am = m.G0
	n = am - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	an = *(*int32)(unsafe.Add(a, uint32(w+28)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+328)))
	o = ap
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn5613(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		goto s
	}
	y = ar
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = g + 20
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aF&1 == 0 {
		goto t
	}
	c = A
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH & -2
	B = c + 16
	D = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	m.StepsLeft = b
	return g
t:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	c = aG
	goto u
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, d, f, g, h, A, B int32
	var C, D, E, F, G, k, H, l, n, i, j, I, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, e, T, U, V int32
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = g
	j = h
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	q = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = w
	f = x
	g = y
	h = z
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = -3
	n = 0
	i = base.B2i32(g&l != n)
	j = base.B2i32(h&l != n)
	goto f
g:
	p = 1
	m.StepsLeft = b - 1
	J = Fn1595(m, d, f, i, j, p)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == p {
		goto j
	}
	q = J
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, d, f, g, h, A, B int32
	var C, D, E, F, G, k, H, l, n, i, j, I, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, e, T, U, V int32
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = g
	j = h
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	q = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = w
	f = x
	g = y
	h = z
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = -3
	n = 0
	i = base.B2i32(g&l != n)
	j = base.B2i32(h&l != n)
	goto f
g:
	p = 0
	m.StepsLeft = b - 1
	J = Fn1595(m, d, f, i, j, p)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	q = J
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, z, A, B, b int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = base.I32_extend8_s(c)
	if d <= e {
		h = 0
		*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(h)
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		b = i
	} else {
		if c&224 == 192 {
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			l = int32(uint32(k)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(l)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			b = n&63 | o<<6
		} else {
			if c&240 == 224 {
				p = 0
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(p)
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				s = int32(uint32(q)>>2) ^ 32 | r<<4
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(s)
				t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				b = t ^ -128 | u<<6
			} else {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				f = 4
				g = 2
				w = int32(uint32(v)>>(uint(f)%32))&3 | e<<(uint(g)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				z = int32(uint32(x)>>(uint(g)%32))&15 | y<<(uint(f)%32)
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(z)
				A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				b = A&63 | B<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(b)
	return 4
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, e, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, z, A, B, b int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(d)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = base.I32_extend8_s(c)
	if d <= e {
		h = 0
		*(*uint16)(unsafe.Add(a, uint32(l3)+1)) = uint16(h)
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		b = i
	} else {
		if c&224 == 192 {
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			l = int32(uint32(k)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(l)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			b = n&63 | o<<6
		} else {
			if c&240 == 224 {
				p = 0
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(p)
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				s = int32(uint32(q)>>2) ^ 32 | r<<4
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(s)
				t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				b = t ^ -128 | u<<6
			} else {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				f = 4
				g = 2
				w = int32(uint32(v)>>(uint(f)%32))&3 | e<<(uint(g)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				z = int32(uint32(x)>>(uint(g)%32))&15 | y<<(uint(f)%32)
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(z)
				A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				b = A&63 | B<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	return 4
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.StepsLeft
	A := m.M
	var f, g, h, o, b, i, c, p, q, r, s, t, j, k, d, l int32
	var e, u, v, w, x, y int32
	var n, z int64
	f = -2147483648
	if l2 != 0 {
		goto b
	}
	k = f
c:
	d = l0
	l = 0
	e = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&e != 0 {
		goto e
	}
	v = l
f:
	w = 1
	x = int32(uint32(d) >> (uint(w) % 32))
	if d&w != 0 {
		goto g
	}
	y = x
h:
	d = y
	l = v
	e = int32(uint32(e) >> 1)
	goto d
b:
	n = l2
	g = f
	h = 3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n&1 == 0 {
		j = g
		goto a
	}
	o = *(*int32)(unsafe.Add(A, uint32(h&31<<2)+uint32(_consts[17])))
	b = g
	i = 0
	c = -2147483648
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&o != 0 {
		goto k
	}
	q = i
l:
	r = 1
	s = int32(uint32(b) >> (uint(r) % 32))
	if b&r != 0 {
		goto m
	}
	t = s
n:
	b = t
	i = q
	c = int32(uint32(c) >> 1)
	goto j
o:
	k = j
	goto c
a:
	z = n >> 1
	if z != 0 {
		n = z
		g = j
		h = h + 1
		goto i
	}
	goto o
k:
	p = b ^ i
	if (c-1)&o == 0 {
		j = p
		goto a
	}
	q = p
	goto l
m:
	t = s ^ -306674912
	goto n
p:
	m.StepsLeft = a
	return l1 ^ u
e:
	u = d ^ l
	if (e-1)&k == 0 {
		goto p
	}
	v = u
	goto f
g:
	y = x ^ -306674912
	goto h
}
func Fn1875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, l, R, S, T, f, n, g, U, V, W, X int32
	var Y, Z, aa, o, ab, x, ac, ad, d, ae, af, y, z, ag, h, ah int32
	var ai, aj, ak, al, i, am, an, ao, ap, p, A, B, C, aq, ar, as int32
	var at, au, av, aw, D, ax, ay, q, e, az, c, aA, aB, aC, aD, aE int32
	var aF, E, aG, aH, r, aI, F, aJ, s, aK, j, t, u, v, aL, G int32
	var H, aM, aN, aO, aP, aQ, aR, aS, aT, k, aU, aV, aW, I, aX, aY int32
	var J, K, aZ, a0, a1, a2, a3, a4, w, a5, a6, a7 int32
	L = m.G1
	if L == 2 {
		goto d
	}
	f = l0
	n = l1
	g = l2
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	o = 0
g:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(o == x) != 0 {
		goto h
	}
	d = g
i:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto j
	}
	y = base.B2i32(d == 2)
k:
	if y != 0 {
		goto l
	}
	z = 1
m:
	if z != 0 {
		goto n
	}
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = R
	n = S
	g = T
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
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
	o = aa
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn1916(m, f, n, g)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		J = g
		K = 0
		goto b
	}
	d = ac
	goto i
j:
	y = f
	goto k
l:
	z = ae
	goto m
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	goto o
q:
	h = 0
	ah = m.G1
	if ah == 2 {
		goto s
	}
	p = d
	A = h
	B = h
	C = h
t:
	aq = m.G1
	if aq == 2 {
		goto u
	}
	D = h
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	t = A
	u = B
	v = C
x:
	aL = m.G1
	G = 0
	if base.B2i32(aL == G)|base.B2i32(D == G) != 0 {
		goto y
	}
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
c:
	I = 1
	aX = m.G1
	if aX == I {
		J = d
		K = I
		goto b
	}
	goto r
s:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = am
	A = an
	B = ap
	C = ao
	goto t
B:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = H
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	goto c
u:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	D = aw
	goto v
w:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	e = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	az = *(*int32)(unsafe.Add(a, uint32(e+8)))
	c = az
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 0 {
		goto D
	}
E:
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&2147418113 == 1717960705 {
		goto F
	}
	E = c + 28
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(E) < uint32(aG+aH<<2) {
		c = E
		goto C
	}
	j = 0
a:
	t = j
	u = e
	v = q
	goto x
G:
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI&2 != 0 {
		j = r
		goto a
	}
	F = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F-4)))
	s = aJ & -4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aK&2 == 0 {
		F = s
		goto H
	}
	j = s
	goto a
D:
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB != 0 {
		goto G
	}
	goto E
F:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	j = aF
	goto a
y:
	H = 0
	m.StepsLeft = b - 1
	Fn10875(m, u, t, H, p)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto B
	}
	goto z
A:
	m.G0 = v + 16
	goto c
p:
	m.StepsLeft = b
	return d
}
func Fn1879(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, at, au, av, aw, ax, K, ay, az, n, x, aA, aB, aC, aD, aE int32
	var aF, aG, y, aH, L, o, aI, aJ, aK, aL, aM, z, aN, aO, aP, c int32
	var g, N, aQ, aR, aS, aT, aU, aV, aW, h, aX, d, aY, aZ, O, P int32
	var Q, e, f, a0, A, R, a1, S, a2, a3, a4, T, a5, i, U, j int32
	var k, a6, V, a7, a8, W, B, C, a9, ba, p, bb, bc, bd, X, Y int32
	var Z, be, bf, D, bg, bh, bi, q, r, s, t, bj, bk, bl, bm, bn int32
	var bo, E, bp, bq, br, aa, bs, u, bt, ab, bu, ac, v, bv, ad, bw int32
	var bx, by, bz, bA, ae, bB, bC, w, af, bD, bE, bF, bG, bH, bI, bJ int32
	var ag, bK, bL, ah, l, bM, bN, F, ai, bO, G, aj, H, bP, ak, bQ int32
	var bR, I, bS, bT, bU, bV, bW, bX, bY, al, bZ, b0, b1, am, an, b2 int32
	var ao, b3, ap, aq, ar, b4, b5, b6, b7, b8, b9, as, ca, cb, cc int32
	J = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	n = l0
	x = J
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	y = J
j:
	aH = m.G1
	L = 0
	if base.B2i32(aH == L)|base.B2i32(y == L) != 0 {
		goto k
	}
	u = x
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	v = n
n:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(y == 1) != 0 {
		goto o
	}
	ao = v
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = ay
	x = az
	goto h
c:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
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
	y = aG
	goto j
k:
	o = 0
	aI = m.G1
	if aI == 2 {
		goto r
	}
	c = n
	g = o
	N = o
s:
	aQ = m.G1
	if aQ == 2 {
		goto t
	}
	h = o
u:
	aX = m.G1
	if aX != 0 {
		goto v
	}
	d = base.B2i32(c == 0)
w:
	aY = m.G1
	if aY == 0 {
		goto x
	}
	Q = o
	e = g
	f = d
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
A:
	a1 = m.G1
	S = 0
	if base.B2i32(a1 == S)|base.B2i32(h == S) != 0 {
		goto B
	}
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	j = e
	k = f
b:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	W = c
	B = j
	C = k
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	p = W
L:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	X = p
	Y = B
	Z = C
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	D = X
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bs = m.G1
	if bs == 1 {
		ap = n
		aq = x
		ar = 0
		goto c
	}
	u = aa
	goto l
r:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aN
	g = aP
	N = aO
	goto s
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	aa = 0
	goto d
t:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	h = aW
	goto u
v:
	d = N
	goto w
x:
	if d != 0 {
		j = g
		k = d
		goto b
	}
	if c&3 != 0 {
		j = g
		k = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&31 != 12 {
		j = g
		k = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = O & -2
	Q = P
	e = O
	f = P
	goto y
z:
	A = Q
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27705632 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if R != 0 {
		A = R
		goto V
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, f, 27705632)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		q = c
		r = e
		s = f
		t = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	T = c + 20
	if e&1 == 0 {
		goto W
	}
	i = T
X:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&1 == 0 {
		W = i
		B = e
		C = f
		goto J
	}
	if U&64 != 0 {
		X = i
		Y = e
		Z = f
		goto P
	}
	aa = i
	goto d
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	i = a5
	goto X
G:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25269095)
	a = m.M
	b = m.StepsLeft
	V = 1
	a7 = m.G1
	if a7 == V {
		q = c
		r = j
		s = k
		t = V
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	p = ba
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = p
		r = B
		s = C
		t = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bf = *(*int32)(unsafe.Add(a, _consts[20]))
	D = bf
	goto R
S:
	m.StepsLeft = b - 1
	Fn5036(m, D, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		q = D
		r = Y
		s = Z
		t = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+136))
	if ab == 0 {
		goto Y
	}
	ac = ab
Z:
	v = ac
	goto n
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+132))
	ac = bu
	goto Z
o:
	ad = 0
	bw = m.G1
	if bw == 2 {
		goto aa
	}
	w = v
	af = ad
ab:
	bD = m.G1
	if bD == 2 {
		goto ac
	}
	ag = ad
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	l = af
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	H = w
ah:
	bP = m.G1
	ak = 0
	if base.B2i32(bP == ak)|base.B2i32(ag == ak) != 0 {
		goto ai
	}
aj:
	bR = m.G1
	if bR == 0 {
		goto ak
	}
	I = H
e:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = 1
	b2 = m.G1
	if b2 == an {
		ap = v
		aq = u
		ar = an
		goto c
	}
	ao = am
	goto p
aa:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	w = bB
	af = bC
	goto ab
am:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	am = 0
	goto f
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ag = bJ
	goto ad
ae:
	bL = m.G0
	ah = bL - 16
	m.G0 = ah
	l = ah
	goto af
ag:
	if w == 0 {
		goto an
	}
	bN = *(*int32)(unsafe.Add(a, uint32(w+68)))
	F = bN & 16777215
	ai = base.B2i32(255 < uint32(F))
	if ai == 0 {
		goto ao
	}
	aj = ai
ap:
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	H = aj
	goto ah
an:
	I = 2
	goto e
ao:
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	G = Fn3994(m, bO, F)
	a = m.M
	b = m.StepsLeft
	if G != 2 {
		I = G
		goto e
	}
	aj = G
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn5066(m, 25183959, l)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.G0 = l + 16
	am = I
	goto f
q:
	m.StepsLeft = b
	return ao
}
func Fn1924(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, w, x, y, z, g, A, B, C, c, p, q, D, E, F int32
	var G, H, I, J, r, K, L, h, N, O, P, i, j, Q, s, R int32
	var S, T, U, k, V, t, l, n, u, W, d, X, Y, e, Z, aa int32
	var ab, ac, ad, ae, af, o, ag, ah, ai int32
	_ = R
	f = 0
	v = m.G1
	if v == 2 {
		goto d
	}
	c = l0
	p = f
	q = f
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	r = f
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	h = q
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	i = p
	j = h
k:
	Q = m.G1
	s = 0
	if base.B2i32(Q == s)|base.B2i32(r == s) != 0 {
		goto l
	}
c:
	T = m.G1
	if T == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = A
	p = C
	q = B
	goto e
o:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 12
	m.StepsLeft = b
	return
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = J
	goto g
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.B2i32(L&1 == 0)
	goto i
j:
	if h != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = P
	j = c + 20
	goto k
l:
	m.StepsLeft = b - 1
	R = m.T0[i].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	goto c
m:
	U = m.G0
	k = U - 16
	m.G0 = k
	if c == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	if V != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn12692(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 16
	goto n
p:
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	if t == 0 {
		goto q
	}
	d = t
r:
	if d == 0 {
		e = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[23]))
	if X != 0 {
		e = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5700(m, Y, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	Z = Fn5582(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, Z, c)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	m.StepsLeft = b - 1
	l = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		e = n
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if u == 0 {
		e = n
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+12)))
	d = W
	goto r
}
func Fn1941(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int32
	var f, A, g, h, e, B, i, C, D, E, j, F, G, H, I, J int32
	var K, L, k, N, O, P, Q, R int32
	d = 0
	l = m.G1
	if l == 2 {
		goto b
	}
	c = l0
c:
	t = m.G1
	if t == 2 {
		goto d
	}
	f = d
e:
	A = m.G1
	if A == 0 {
		goto f
	}
	h = d
	e = d
g:
	B = m.G1
	if B == 0 {
		goto h
	}
i:
	E = m.G1
	j = 0
	if base.B2i32(E == j)|base.B2i32(f == j) != 0 {
		goto j
	}
a:
	G = m.G1
	if G == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto c
l:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + k
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + k
	m.StepsLeft = b
	return 0
d:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = z
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.B2i32(g&4 == 0)
	e = g
	goto g
h:
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 2 {
		goto m
	}
	if e&512 != 0 {
		goto a
	}
n:
	goto i
m:
	if e&512 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == D {
		goto n
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn1911(m, c, 2)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 2
}
func Fn2018(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, f, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, e, aC, A, aD, aE, g, aF, aG int32
	var aH, aI, aJ, aK, aL, B, aM, aN, aO int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	h = l0
	i = q
c:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(J == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	e = i
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = H
	i = I
	goto c
i:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = R
	goto e
f:
	j = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	k = h
	l = 104
	f = 27705892
	t = j
	u = j
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = j
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	o = t
	p = u
o:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = f
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto i
	}
	e = z
	goto g
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = X
	l = Y
	f = Z
	t = ab
	u = aa
	goto k
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	z = 0
	goto a
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = ai
	goto m
n:
	ak = m.G0
	n = ak - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn5613(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = e + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aD&1 == 0 {
		goto t
	}
	g = A
u:
	m.StepsLeft = b - 1
	Fn1948(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = e
	aF = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = aF
	m.StepsLeft = b
	return e
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aE
	goto u
}
func Fn2067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, g, c, k, y, z, A int32
	var B, C, D, E, l, F, G, d, n, H, h, e, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, i, T, U, V int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	g = l0
	c = l1
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = g
	e = k
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	p = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = v
	c = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g<<(uint(n)%32) | n
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	h = H
	e = d
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9886(m, h, e)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	p = J
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
}
func Fn2183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, q, r, s, t, d, u, v, w, e, f, l, x, y, z int32
	var A, B, C, D, n, E, F, c, G, g, h, i, H, o, I, J int32
	var K, L, N, O, P, Q, R, j, S, T, U int32
	_ = I
	k = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	e = l0
	f = l1
	l = k
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	n = k
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	g = e
	h = f
	i = l
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(n == o) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = u
	f = v
	l = w
	goto b
k:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	n = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	g = c + 8
	h = c + 4
	i = c
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn2123(m, 1381, g, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto h
i:
	m.G0 = i + 16
	goto j
}
func Fn2290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, l, H, I, n, f, J, K, L, N, O, P int32
	var Q, o, R, S, p, c, T, q, g, U, V, W, X, Y, h, Z int32
	var aa, ab, e, r, s, ac, ad, ae, af, ag, ah, ai, t, aj, ak, u int32
	var d, i, al, j, am, v, w, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, k, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, x, aJ int32
	var aK, aL int32
	var y, z, A, aM, B, aN, aO int64
	_ = an
	C = m.G1
	if C == 2 {
		goto c
	}
	n = l0
	f = l1
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	o = 0
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	c = n
h:
	T = m.G1
	q = 0
	if base.B2i32(T == q)|base.B2i32(o == q) != 0 {
		goto i
	}
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = H
	f = I
	goto d
l:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	m.StepsLeft = b
	return 0
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	o = Q
	goto f
g:
	S = m.G0
	p = S - 16
	m.G0 = p
	c = p
	goto h
i:
	g = 0
	U = m.G1
	if U == 2 {
		goto m
	}
	e = c
	r = g
	s = g
n:
	ac = m.G1
	if ac == 2 {
		goto o
	}
	t = g
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	d = r
	i = s
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	j = i
t:
	am = m.G1
	v = 0
	if base.B2i32(am == v)|base.B2i32(t == v) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
a:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		goto l
	}
	goto j
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = Z
	r = aa
	s = ab
	goto n
y:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	goto b
o:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = ai
	goto p
q:
	ak = m.G0
	u = ak - 16
	m.G0 = u
	d = u
	i = base.B2i32(e == 0)
	goto r
s:
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	j = d + 8
	goto t
u:
	w = 0
	m.StepsLeft = b - 1
	an = Fn12451(m, w, 1000, j)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto y
	}
	goto v
w:
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	aq = base.I32_div_u_s(base.I32_wrap_i64(y-A*z), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aq)
	goto a
x:
	m.G0 = d + 16
	goto b
k:
	aM = *(*int64)(unsafe.Add(a, uint32(c)))
	B = 1000
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aO = base.I64_div_s(aN, B)
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(base.F64_convert_i64_s(aM*B+aO+210866760000000), float64(8.64e+07))
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
}
func Fn2390(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, f, q, c, r, s, t, u, v, w, x, g int32
	var y, d, z, h, A, B, C, D, E, F, G, H, i, I, J, K int32
	var L, e, N, O, j float64
	var P int64
	k = m.G1
	if k == 2 {
		goto a
	}
	c = l0
	e = float64(0)
b:
	r = m.G1
	if r == 2 {
		goto c
	}
	g = 0
d:
	y = m.G1
	if y == 0 {
		goto e
	}
f:
	z = m.G1
	h = 0
	if base.B2i32(z == h)|base.B2i32(g == h) != 0 {
		goto g
	}
	j = e
h:
	B = m.G1
	if B == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 12
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*float64)(unsafe.Add(a, uint32(f)+4))
	c = q
	e = L
	goto b
j:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*float64)(unsafe.Add(a, uint32(i)+4)) = e
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 12
	m.StepsLeft = b
	return float64(0)
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = x
	goto d
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if d&8 != 0 {
		goto k
	}
	if d&36 != 0 {
		goto l
	}
	if d&18 == 0 {
		goto m
	}
	goto f
k:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return N
l:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.F64_convert_i64_s(P)
m:
	m.StepsLeft = b
	return float64(0)
g:
	m.StepsLeft = b - 1
	O = Fn2259(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.G1
	if A == 1 {
		goto j
	}
	j = O
	goto h
i:
	m.StepsLeft = b
	return j
}
func Fn2404(m *base.Module, l0 int32, l1 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, p, q, r, s, g, t, e, u, v, w, x, y, z, A int32
	var h, B, C, i, D, c, j, k, E, l, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, n, S, T, U int32
	var V, d float64
	f = 0
	o = m.G1
	if o == 2 {
		goto b
	}
	e = l0
	d = l1
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	h = f
e:
	B = m.G1
	C = m.G1
	if C != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	c = i
	j = base.B2i32(D&144 == 0)
g:
	if j != 0 {
		goto h
	}
	k = 1
i:
	if k != 0 {
		goto j
	}
k:
	H = m.G1
	if H == 0 {
		goto l
	}
a:
	J = m.G1
	if base.B2i32(J == 0)&base.F64_eq(d, d) != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*float64)(unsafe.Add(a, uint32(g)+4))
	e = t
	d = V
	goto c
o:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*float64)(unsafe.Add(a, uint32(n)+4)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto e
f:
	c = e
	j = f
	goto g
h:
	k = B
	goto i
j:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(h == l) != 0 {
		goto p
	}
q:
	G = m.G1
	if G == 0 {
		goto a
	}
	goto k
p:
	m.StepsLeft = b - 1
	Fn2316(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto o
	}
	goto q
l:
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(I)
	goto a
m:
	K = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(K)
	*(*float64)(unsafe.Add(a, uint32(c))) = d
	goto n
}
func Fn2412(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, n, o, p, q, r, f, s, t, b, d, u, v, w, x, y int32
	var z, A, g, B, C, h, D, E, F, i, G, H, I, J, j, k int32
	var K, L, N, O, P, Q, l, R, S, T int32
	e = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	b = l0
	d = l1
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	g = e
e:
	B = m.G1
	if B != 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	h = C & 144
g:
	D = m.G1
	if h|D == 0 {
		goto h
	}
i:
	F = m.G1
	i = 0
	if base.B2i32(F == i)|base.B2i32(g == i) != 0 {
		goto j
	}
a:
	H = m.G1
	if H == 0 {
		goto k
	}
l:
	m.StepsLeft = c
	return
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = s
	d = t
	goto c
m:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = c
	return
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	g = A
	goto e
f:
	h = e
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn2384(m, b)
	a = m.M
	c = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto m
	}
	goto a
k:
	I = 1040
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	j = 0
	if j < d {
		goto n
	}
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto l
n:
	k = d
	goto o
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, h, i, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	i = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = u
	g = v
	c = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn2329(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn2501(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, u, v, w, i, x, c, y, z, A, B, C, D, E int32
	var e, F, G, j, k, H, l, I, J, f, K, g, L, N, n, O int32
	var o, P, p, q, Q, R, S, T, U, V, r, W, X, Y int32
	var Z, d int64
	h = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	e = h
e:
	F = m.G1
	G = m.G1
	if G != 0 {
		goto f
	}
	j = base.B2i32(c == 0)
g:
	if j != 0 {
		goto h
	}
	k = 1
i:
	if k != 0 {
		goto j
	}
	g = c
k:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	o = g
m:
	P = m.G1
	if P == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int64)(unsafe.Add(a, uint32(i)+4))
	c = x
	d = Z
	goto c
a:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = E
	goto e
f:
	j = h
	goto g
h:
	k = F
	goto i
j:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(e == l) != 0 {
		goto o
	}
	f = c
p:
	K = m.G1
	if K == 0 {
		goto q
	}
	g = f
	goto k
o:
	m.StepsLeft = b - 1
	I = Fn2267(m, c, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		p = c
		q = 0
		goto a
	}
	f = I
	goto p
q:
	m.StepsLeft = b
	return f
l:
	m.StepsLeft = b - 1
	N = Fn2251(m, d)
	a = m.M
	b = m.StepsLeft
	n = 1
	O = m.G1
	if O == n {
		p = g
		q = n
		goto a
	}
	o = N
	goto m
n:
	m.StepsLeft = b
	return o
}
func Fn2578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var X, Y, Z, aa, n, ab, r, ac, s, ad, t, ae, af, ag, ah int64
	var aG, aH, u, ai, k, v, aI, w, x, y, z, aj, aJ, ak, al, aK int32
	var aL, aM, g, A, aN, B, C, am, aO, an, ao, ap, D, E, aP, F int32
	var aq, G, H, ar, aQ, I, as, aR, J, at, d, e, h, au, aS, K int32
	var L, i, f, o, aT, N, c, p, aU, O, P, Q, av, aw, ax, ay int32
	var l, R, az, aV, aW, aA, j, aB, q, S, T, U, aX, aY, V, aC int32
	var aD, W, aE, aF int32
	_ = aL
	X = 0
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aG != 48 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if aH|32 != 120 {
		goto b
	}
	u = 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	k = u + ai
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u+ai))))
	if v == 48 {
		u = k
		goto l
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[26]))))
	if aI&8 == 0 {
		goto m
	}
	w = v
	x = k
	Y = X
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	Z = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(w<<(uint(y)%32)))>>7)&9+w)&15) | Y<<4
	z = x + y
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0+x+y))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aj)+uint32(_consts[26]))))
	if aJ&8 != 0 {
		w = aj
		x = z
		Y = Z
		goto n
	}
	ak = z
	aa = Z
	al = l0 + z
o:
	*(*int64)(unsafe.Add(b, uint32(l1))) = aa
	if 16 < ak-k {
		aF = 2
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a
	return base.B2i32(aK != 0)
c:
	m.StepsLeft = a
	return aF
b:
	aL = 25336335
	aM = m.G0
	g = aM - 32
	n = 0
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	A = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if A == 0 {
		goto p
	}
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if aN != 0 {
		goto q
	}
	H = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = H + 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	if aQ == A {
		H = ar
		goto r
	}
	I = ar - 1
d:
	as = I & 1073741823
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0+as))))
	J = 0
	at = 1
	ab = 0
	d = 1
	e = l0 + (as + base.B2i32(aR != J))
	if uint32(e) <= uint32(l0) {
		i = l0
		f = at
		goto e
	}
	h = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[26]))))
	if aS&1 != 0 {
		goto t
	}
	switch au - 43 {
	case 0:
		goto u
	default:
		L = h
	case 2:
		goto v
	}
f:
	i = L
	f = at
e:
	if uint32(e) <= uint32(i) {
		c = i
		goto g
	}
	o = i
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aT != 48 {
		c = o
		goto g
	}
	N = o + d
	if uint32(N) < uint32(e) {
		o = N
		goto w
	}
	c = N
g:
	if uint32(e) <= uint32(c) {
		goto x
	}
	p = 0
	r = ab
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(p+c))))
	O = aU - 48
	if uint32(O) <= 9 {
		goto z
	}
	Q = p
	s = r
A:
	av = base.B2i32(uint32(O) < 10)
	if 0 <= s {
		aw = av
		ax = Q
		t = s
		goto h
	}
	if f != 0 {
		goto B
	}
	ad = int64(-9223372036854775807 - 1)
C:
	ay = av
	l = Q
	af = ad
D:
	*(*int64)(unsafe.Add(b, uint32(l1))) = af
	if l != 0 {
		goto i
	}
	if i != c {
		goto i
	}
	j = -1
a:
	aB = 19
	if uint32(l) < uint32(aB) {
		W = j
		goto j
	}
	if uint32(aB) < uint32(l) {
		goto E
	}
	q = 0
	S = c
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[29]))))
	aX = base.B2i32(T != U)
	if aX == 0 {
		goto G
	}
H:
	if T != U {
		goto I
	}
	aY = int32(*(*int8)(unsafe.Add(b, uint32(c+18))))
	V = aY - 56
J:
	if V < 0 {
		W = j
		goto j
	}
	if f != 0 {
		goto K
	}
	ag = int64(-9223372036854775807 - 1)
L:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ag
	if f != 0 {
		goto M
	}
	aC = j
N:
	if V != 0 {
		goto O
	}
	aD = aC
P:
	W = aD
j:
	aE = W
Q:
	aF = aE
	goto c
m:
	ak = k
	aa = X
	al = l0 + k
	goto o
p:
	I = 0
	goto d
q:
	B = 25336336
	C = A
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = g + int32(uint32(C)>>3)&28
	aO = *(*int32)(unsafe.Add(b, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(b, uint32(am))) = int32(int64(aO) | int64(an<<(uint(C)%32)))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ao != 0 {
		B = B + an
		C = ao
		goto R
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ap == 0 {
		G = l0
		goto k
	}
	D = l0
	E = ap
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(g+int32(uint32(E)>>3)&28)))
	if int32(uint32(aP)>>(uint(E)%32))&1 == 0 {
		G = D
		goto k
	}
	F = D + 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aq != 0 {
		D = F
		E = aq
		goto S
	}
	G = F
k:
	I = G - l0
	goto d
t:
	K = h + d
	if uint32(K) < uint32(e) {
		h = K
		goto s
	}
	L = K
	goto f
u:
	L = h + d
	goto f
v:
	i = h + d
	f = 0
	goto e
h:
	if f != 0 {
		goto T
	}
	ae = 0 - t
U:
	ay = aw
	l = ax
	af = ae
	goto D
x:
	aw = 1
	ax = 0
	t = ab
	goto h
z:
	ac = base.I64_extend_i32_u(O) + r*10
	P = p + d
	if uint32(c+P) < uint32(e) {
		p = P
		r = ac
		goto y
	}
	Q = P
	s = ac
	goto A
B:
	ad = 9223372036854775807
	goto C
T:
	ae = t
	goto U
i:
	if ay|J != 0 {
		j = J
		goto a
	}
	R = l + c
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 1
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV)+uint32(_consts[26]))))
	if aW&az == 0 {
		j = az
		goto a
	}
	aA = R + d
	if uint32(aA) < uint32(e) {
		R = aA
		goto V
	}
	j = 0
	goto a
E:
	if f != 0 {
		goto W
	}
	ah = int64(-9223372036854775807 - 1)
X:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ah
	aE = 2
	goto Q
G:
	if uint32(q) < 17 {
		q = q + 1
		S = S + d
		goto F
	}
	goto H
I:
	V = (base.I32_extend8_s(T) - base.I32_extend8_s(U)) * 10
	goto J
K:
	ag = 9223372036854775807
	goto L
M:
	aC = 3
	goto N
O:
	aD = 2
	goto P
W:
	ah = 9223372036854775807
	goto X
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aa, ab, ac, ad, ae, h, af, ag, ah, ai, u, v, i, H, aj int32
	var ak, al, am, an, ao, ap, I, aq, ar, w, j, as, J, x, at, au int32
	var av, aw, ax, c, ay, az, aA, aB, aC, d, y, K, L, k, aD, aE int32
	var aF, aG, aH, aI, aJ, l, aK, aL, N, e, n, aM, f, aN, O, P int32
	var aO, aP, z, aQ, o, Q, aR, aS, p, q, aT, aU, R, aV, S, r int32
	var T, U, aW, V, A, B, aX, aY, s, aZ, a0, a1, W, X, a2, C int32
	var D, E, F, a3, a4, a5, a6, a7, a8, g, a9, ba, bb, Y, bc, Z int32
	var bd, be, bf, bg, bh, bi, bj, t, bk, bl, bm int32
	G = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	u = l0
	v = l1
	i = l2
	H = G
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	I = G
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	j = H
h:
	as = m.G1
	J = 0
	if base.B2i32(as == J)|base.B2i32(I == J) != 0 {
		goto i
	}
	Z = i
j:
	bd = m.G1
	if bd == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = af
	v = ag
	i = ah
	H = ai
	goto d
l:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	m.StepsLeft = b
	return 0
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = ap
	goto f
g:
	ar = m.G0
	w = ar - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = w
	goto h
i:
	x = 0
	at = m.G1
	if at == 2 {
		goto m
	}
	d = u
	y = v
	K = j
	L = x
	k = x
n:
	aD = m.G1
	if aD == 2 {
		goto o
	}
	l = x
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	e = K
	n = L
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	f = n
t:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(l == O) != 0 {
		goto u
	}
	z = d
v:
	aQ = m.G1
	if aQ == 0 {
		r = z
		T = f
		U = k
		goto w
	}
	o = z
	Q = f
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	p = Q
	q = k
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
	S = o
B:
	r = S
	T = p
	U = q
w:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	A = T
	B = U
D:
	aX = m.G1
	if aX == 0 {
		goto E
	}
	s = A
F:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	W = s
H:
	X = W
I:
	a2 = m.G1
	if a2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		goto l
	}
	Z = Y
	goto j
m:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ay
	y = aC
	K = az
	L = aA
	k = aB
	goto n
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = F
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto b
o:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto p
q:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	e = N
	n = 0
	goto r
s:
	if n != 0 {
		o = d
		Q = n
		goto x
	}
	f = e + 12
	goto t
u:
	P = 1
	m.StepsLeft = b - 1
	aO = Fn12504(m, d, f, 28745364, 28745368, P)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == P {
		C = d
		D = f
		E = k
		F = 0
		goto a
	}
	z = aO
	goto v
y:
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	p = e + 12
	q = aS
	goto z
A:
	m.StepsLeft = b - 1
	aU = Fn12531(m, o, p, 28745364, q)
	a = m.M
	b = m.StepsLeft
	R = 1
	aV = m.G1
	if aV == R {
		C = o
		D = p
		E = q
		F = R
		goto a
	}
	S = aU
	goto B
C:
	V = -1
	A = V
	B = base.B2i32(r != V)
	goto D
E:
	if B != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[31]))
		s = aY
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	X = A
	goto I
G:
	m.StepsLeft = b - 1
	a0 = Fn12485(m, r, s, y)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = r
		D = s
		E = B
		F = 2
		goto a
	}
	W = a0
	goto H
J:
	m.G0 = e + 16
	Y = X
	goto b
k:
	m.G0 = j + 16
	m.StepsLeft = b
	return Z
}
func Fn2645(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, D, h, E, i, F, o, j, G, k, f, p, q, r, s, l int32
	var t, u, v, n, w, x, H, g, y, z, d, A, I, J, K, L int32
	var N, B, O, P, Q, R, S, T, U, V, W, X, Y, Z, C, aa int32
	var ab, c int32
	b = 0
	if l0&3 == b {
		f = l0
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D == 0 {
		goto d
	}
	h = l0 + 1
	if h&3 == 0 {
		f = h
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 0 {
		g = h
		goto c
	}
	i = l0 + 2
	if i&3 == 0 {
		f = i
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 0 {
		g = i
		goto c
	}
	o = 3
	j = l0 + o
	if j&o == 0 {
		f = j
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G == 0 {
		g = j
		goto c
	}
	k = l0 + 4
	if k&3 != 0 {
		g = k
		goto c
	}
	f = k
b:
	p = f - 5
	q = f - 4
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto e
	}
	v = s
	n = l
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = 1
	x = v + w
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H != 0 {
		v = x
		n = n + w
		goto f
	}
	g = x
c:
	y = g - l0
g:
	z = y & 1073741823
	if uint32(z) < 12 {
		c = b
		goto a
	}
	d = l0 + z
	A = d - 12
	I = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if I^27949|(J^106) != 0 {
		c = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if K != 57 {
		c = b
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d-9))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[26]))))
	if N&8 == 0 {
		c = b
		goto a
	}
	B = 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d-B))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))))
	if P&B == 0 {
		c = b
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d-7))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[26]))))
	if R&8 == 0 {
		c = b
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-6))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[26]))))
	if T&8 == 0 {
		c = b
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d-5))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[26]))))
	if V&8 == 0 {
		c = b
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[26]))))
	if X&8 == 0 {
		c = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[26]))))
	if Z&8 == 0 {
		c = b
		goto a
	}
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d-C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[26]))))
	c = int32(uint32(ab)>>3) & C
a:
	m.StepsLeft = e
	return c
d:
	y = 0
	goto g
}
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, h, u, v, c, e, w, x, y, z, A int32
	var B, C, i, D, E, F, j, k, G, l, n, H, I, f, J, d int32
	var K, L, N, O, P, Q, R, S, T, U, o, V, W, X int32
	g = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	e = l1
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	i = g
d:
	D = m.G1
	E = m.G1
	if E != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = base.B2i32(e <= F)
f:
	if j != 0 {
		goto g
	}
	k = 1
h:
	if k != 0 {
		goto i
	}
	d = c
j:
	K = m.G1
	if K == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = u
	e = v
	goto b
l:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto d
e:
	j = g
	goto f
g:
	k = D
	goto h
i:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(i == l) != 0 {
		goto m
	}
	f = c
n:
	J = m.G1
	if J == 0 {
		goto o
	}
	d = f
	goto j
m:
	n = 0
	m.StepsLeft = b - 1
	H = Fn2312(m, c, e, n)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	f = H
	goto n
o:
	m.StepsLeft = b
	return f
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	O = N & 45
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(O)
	m.StepsLeft = b
	return 0
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, l, n, o, A, B, C, e, p, D, q, r, E, F, f int32
	var s, G, t, u, H, I, J, g, h, i, v, K, L, w, j, x int32
	var k, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+16)))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if (l|n)&1024 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d < c {
		goto c
	}
	g = c
d:
	if g != 0 {
		goto e
	}
f:
	k = 0
g:
	if k != 0 {
		goto h
	}
	y = d - c
i:
	z = y
j:
	m.StepsLeft = a
	return z
b:
	o = n & 1024
	if o&l != 0 {
		goto k
	}
	if o != 0 {
		goto l
	}
	if d <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = F
	s = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if G == 0 {
		goto n
	}
	m.StepsLeft = a
	return 1
k:
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return A - B
l:
	if 0 < c {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return E - c
o:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	e = C
	p = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if D != 0 {
		z = -1
		goto j
	}
	q = 1
	r = p - q
	if r != 0 {
		e = e + q
		p = r
		goto q
	}
	goto p
a:
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return d - H
n:
	t = 1
	u = s - t
	if u != 0 {
		f = f + t
		s = u
		goto m
	}
	goto a
c:
	g = d
	goto d
e:
	h = I
	i = J
	v = g
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	w = K - L
	if w != 0 {
		k = w
		goto g
	}
	j = 1
	x = v - j
	if x != 0 {
		h = h + j
		i = i + j
		v = x
		goto r
	}
	goto f
h:
	y = k
	goto i
}
func Fn2829(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, v, w, x, y, h, z, A, c, i, B, C, D, E, F int32
	var G, H, e, I, j, J, f, K, k, l, L, N, d, O, n, P int32
	var Q, o, R, p, q, S, r, s, T, U, V, W, X, Y, t, Z int32
	var aa, ab int32
	g = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	i = g
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	e = g
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	f = i
g:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(e == k) != 0 {
		goto h
	}
	d = f
i:
	O = m.G1
	if d != 0 {
		goto j
	}
	n = 1
k:
	if n != 0 {
		goto l
	}
	q = d
m:
	S = m.G1
	if S == 0 {
		goto n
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
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = z
	i = A
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = r
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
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
	e = H
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	f = j
	goto g
h:
	l = 0
	m.StepsLeft = b - 1
	L = Fn2348(m, c, l)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		r = f
		s = l
		goto a
	}
	d = L
	goto i
j:
	n = O
	goto k
l:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	p = d
p:
	q = p
	goto m
o:
	m.StepsLeft = b - 1
	Q = Fn2347(m, c, 0)
	a = m.M
	b = m.StepsLeft
	o = 1
	R = m.G1
	if R == o {
		r = d
		s = o
		goto a
	}
	p = Q
	goto p
n:
	m.StepsLeft = b
	return q
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, l, n, o, p, q, e, r, s, t, u, b, g, d, h, v int32
	var w, x, y, z, A, B, C, j, D, E, k, F, G, H, I, J int32
	var K, L, N, O, f, P, Q, R int32
	var S int64
	i = 0
	l = m.G1
	if l == 2 {
		goto a
	}
	b = l0
	g = l1
	d = l2
	h = i
b:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto c
	}
	j = i
d:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto e
	}
	k = h
f:
	F = m.G1
	if F|k == 0 {
		goto g
	}
h:
	m.StepsLeft = c
	return
a:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 16
	q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = r
	g = s
	d = t
	h = u
	goto b
i:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 16
	m.StepsLeft = c
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	m.StepsLeft = c - 1
	D = Fn2931(m, b, d)
	a = m.M
	c = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto i
	}
	k = D
	goto f
g:
	if d != 0 {
		goto j
	}
k:
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S + base.I64_extend_i32_u(d)
	goto h
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, G+H, g, d)
	goto k
}
func Fn2928(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, R, S, T, U, V, p, W, X, Y, f, k, q, Z, aa, ab int32
	var ac, ad, ae, af, y, ag, ah, z, ai, l, A, B, aj, C, r, ak int32
	var al, am, an, ao, h, ap, aq, ar, as, b, s, D, E, at, au, av int32
	var aw, ax, ay, az, t, aA, F, u, G, aB, aC, i, e, aD, H, aE int32
	var I, aF, aG, v, aH, d, aI, aJ, aK, aL, aM, aN, J, aO, K, n int32
	var aP, aQ, o, aR, aS, L, aT, N, O, aU, aV, aW, aX, aY, aZ, j int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, w, bd, be int32
	var bf int32
	var bg, P, Q, g, bh int64
	x = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	f = l0
	k = l1
	q = x
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	y = x
h:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = z
	A = base.B2i32(uint32(z) < uint32(ai))
j:
	if A != 0 {
		goto k
	}
	B = 1
l:
	if B != 0 {
		goto m
	}
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
p:
	m.StepsLeft = c
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = W
	k = X
	q = Y
	goto f
q:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = c
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	y = af
	goto h
i:
	l = q
	A = q
	goto j
k:
	B = ag
	goto l
m:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(y == C) != 0 {
		goto r
	}
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	goto n
r:
	r = 0
	ak = m.G1
	if ak == 2 {
		goto u
	}
	b = f
	s = k
	D = r
	E = r
	P = 0
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	t = r
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	i = D
	e = E
	g = P
z:
	aD = m.G1
	if i != 0 {
		goto A
	}
	H = 1
B:
	if H != 0 {
		goto C
	}
	d = i
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
F:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
	K = d
H:
	n = K
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	o = n
b:
	aR = m.G1
	if aR == 0 {
		goto K
	}
a:
	a3 = m.G1
	if a3 == 1 {
		goto q
	}
	goto s
u:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int64)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = ap
	s = as
	D = aq
	E = ar
	P = bg
	goto v
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = O
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = g
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 24
	goto a
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto x
y:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto L
	}
	u = 100
M:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(G) < uint32(u) {
		goto N
	}
	Q = base.I64_extend_i32_u(G) + 101
O:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	i = aC
	e = aB
	g = Q
	goto z
L:
	u = F << 1
	goto M
N:
	Q = base.I64_extend_i32_u(u)
	goto O
A:
	H = aD
	goto B
C:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(t == I) != 0 {
		goto P
	}
	v = i
Q:
	aH = m.G1
	if aH == 0 {
		n = v
		goto I
	}
	d = v
	goto D
P:
	m.StepsLeft = c - 1
	aF = Fn2267(m, e, g)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		N = i
		O = 0
		goto d
	}
	v = aF
	goto Q
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if uint32(aJ) <= uint32(d) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(aK) <= uint32(d) {
		goto R
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(d) < uint32(aL) {
		goto c
	}
	bh = int64(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	if uint64(g) <= uint64(bh) {
		o = d
		goto b
	}
c:
	goto F
R:
	if 129 <= uint64(g) {
		goto c
	}
	o = d
	goto b
G:
	m.StepsLeft = c - 1
	aN = Fn2268(m, e, d, g)
	a = m.M
	c = m.StepsLeft
	J = 1
	aO = m.G1
	if aO == J {
		N = d
		O = J
		goto d
	}
	K = aN
	goto H
J:
	if n != 0 {
		o = n
		goto b
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(aQ)
	goto a
K:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if aS != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(L+aT))) = uint8(s)
	goto a
t:
	m.StepsLeft = c
	return
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(l+a6))) = uint8(k)
	goto p
}
func Fn2934(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, A, B, C, D, g, E, F, c, e, G, H, I, J, K int32
	var L, N, o, O, P, p, q, Q, r, s, R, S, T, U, V, h int32
	var W, X, Y, d, i, j, Z, aa, ab, ac, ad, ae, af, ag, t, u int32
	var ah, ai, v, aj, ak, al, am, an, ao, ap, aq, k, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, l, aE, aF, aG int32
	var aH, w, x, aI, f, y int64
	n = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	e = l1
	w = 0
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	o = n
e:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = x
	p = base.B2i32(uint64(x) < uint64(aI))
g:
	if p != 0 {
		goto h
	}
	q = 1
i:
	if q != 0 {
		goto j
	}
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int64)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = E
	e = F
	w = aH
	goto c
n:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = f
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	o = N
	goto e
f:
	f = w
	p = n
	goto g
h:
	q = O
	goto i
j:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(o == r) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	goto k
o:
	s = 0
	R = m.G1
	if R == 2 {
		goto r
	}
	d = c
	i = e
	j = s
s:
	Z = m.G1
	aa = m.G1
	if aa == 2 {
		goto t
	}
	t = s
u:
	if base.B2i32(Z == 0)|base.B2i32(t == 0) != 0 {
		goto v
	}
	v = j
w:
	aj = m.G1
	if aj|v == 0 {
		goto x
	}
a:
	au = m.G1
	if au == 1 {
		goto n
	}
	goto p
r:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = W
	i = X
	j = Y
	goto s
y:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	goto a
t:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = ag
	goto u
v:
	u = 1
	m.StepsLeft = b - 1
	ah = Fn2931(m, d, u)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == u {
		goto y
	}
	v = ah
	goto w
x:
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y + 1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(ak+base.I32_wrap_i64(y)))) = uint8(i)
	goto a
q:
	m.StepsLeft = b
	return
l:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint8)(unsafe.Add(a, uint32(ax+base.I32_wrap_i64(f)))) = uint8(e)
	goto m
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, g, s, t, c, d, u, v, w, x, y, z int32
	var A, h, B, C, i, j, D, k, E, F, e, G, f, H, I, J int32
	var K, L, N, O, P, Q, l, R, S, T int32
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	h = 0
e:
	B = m.G1
	C = m.G1
	if C != 0 {
		goto f
	}
	if d == 0 {
		goto a
	}
	i = base.B2i32(l2 == 0)
g:
	if i != 0 {
		goto h
	}
	j = 1
i:
	if j != 0 {
		goto j
	}
	f = d
k:
	H = m.G1
	if H == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = s
	d = t
	goto c
m:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto e
f:
	i = l2
	goto g
h:
	j = B
	goto i
j:
	D = m.G1
	k = 0
	if base.B2i32(D == k)|base.B2i32(h == k) != 0 {
		goto n
	}
	e = d
o:
	G = m.G1
	if G|e == 0 {
		goto a
	}
	f = e
	goto k
n:
	m.StepsLeft = b - 1
	E = Fn3099(m, c, 1485, d)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		goto m
	}
	e = E
	goto o
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = f
	goto a
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, s, t, u, v, f, d, g, h, i int32
	var w, x, y, z, A, B, C, j, D, E, F, G, H, I, k, J int32
	var K, L, N, O, P, Q, e, R, S, T int32
	l = m.G1
	if l == 2 {
		goto b
	}
	f = l0
	d = l1
	g = l2
	h = l3
	i = l4
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	j = 0
e:
	D = m.G1
	if D == 0 {
		goto f
	}
g:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(j == k) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 20
	q = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = r
	d = s
	g = t
	h = u
	i = v
	goto c
i:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 20
	m.StepsLeft = b
	return
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto e
f:
	if d == 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<4)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if H == 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn3261(m, f, d, g, h, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn3415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, e, f, u, g, v, w, h, i, j, k, c, l, n, x, o int32
	var p, q, y, z, r, s, d int32
	t = m.G0
	e = t - 16
	m.G0 = e
	f = 1
	m.StepsLeft = a - 1
	u = Fn2576(m, l0, e+8)
	b = m.M
	a = m.StepsLeft
	if 0 < u {
		d = f
		goto a
	}
	if l2 != 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	j = base.B2i32(i == 45)
	if uint32(j^-1+l1) <= 2 {
		goto d
	}
e:
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	g = l0 + l1
	v = 48
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(v)
	m.StepsLeft = a - 1
	w = Fn2576(m, l0, e+8)
	b = m.M
	a = m.StepsLeft
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(h)
	if h < w {
		d = f
		goto a
	}
	goto c
d:
	if i == 45 {
		goto f
	}
	k = 0
g:
	c = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+(l0+j)))))
	if l != 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[32]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+uint32(_consts[33]))))
	r = 0
	s = z
j:
	if r == s&255 {
		d = 1
		goto a
	}
	goto e
f:
	k = -1
	goto g
i:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[33]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[32]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[33]))))
	if n != o {
		r = n
		s = o
		goto j
	}
	p = 1
	q = c + p
	if l1+k != q {
		c = q
		goto h
	}
	d = p
	goto a
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, i, F, f, G, H, I, J, K, L, N, j int32
	var O, P, k, Q, l, R, d, n, o, S, p, q, T, U, V, W int32
	var X, r, Y, c, Z, aa, ab, ac, ad, ae, af, s, ag, ah, ai, t int32
	var u, g, aj, v, ak, al, am, an, ao, ap, aq, ar, as, w, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, x, aG, aH, aI int32
	var aJ, y, aK, z, e, aL, h int64
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l2
	y = 0
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	j = 0
e:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if Q&8 != 0 {
		goto g
	}
	z = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	d = l
	e = z
	n = base.B2i32(R&144 == 0)
i:
	if n != 0 {
		goto j
	}
	o = 1
k:
	if o != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+4))
	f = F
	y = aJ
	goto c
p:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = e
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
	m.StepsLeft = b
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto e
f:
	d = f
	e = y
	n = l0
	goto i
g:
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(k)+19)))
	z = aK
	goto h
j:
	o = O
	goto k
l:
	S = m.G1
	p = 0
	if base.B2i32(S == p)|base.B2i32(j == p) != 0 {
		goto q
	}
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	goto m
q:
	q = 0
	T = m.G1
	if T == 2 {
		goto t
	}
	c = d
	h = e
u:
	Z = m.G1
	if Z == 2 {
		goto v
	}
	s = q
w:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	t = base.B2i32(ai&144 == 0)
y:
	if t != 0 {
		goto z
	}
	u = 1
A:
	g = 0
	aj = m.G1
	if base.B2i32(aj == g)|base.B2i32(s == g) != 0 {
		goto B
	}
	v = g
C:
	if v != 0 {
		goto D
	}
E:
	al = m.G1
	if al == 0 {
		goto F
	}
a:
	aw = m.G1
	if aw == 1 {
		goto p
	}
	goto r
t:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int64)(unsafe.Add(a, uint32(r)+4))
	c = Y
	h = aL
	goto u
G:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = h
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	goto a
v:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto w
x:
	t = q
	goto y
z:
	u = ag
	goto A
B:
	v = u
	goto C
D:
	m.StepsLeft = b - 1
	Fn2316(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto G
	}
	goto E
F:
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	goto a
s:
	m.StepsLeft = b
	return
n:
	az = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	goto o
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, V, W, X, Y, u, Z, aa, e, v, ab, ac, ad, ae, af, ag int32
	var ah, w, ai, aj, x, ak, o, y, z, al, A, p, am, an, ao, ap int32
	var aq, g, ar, as, at, au, h, d, B, C, av, aw, ax, ay, az, aA int32
	var aB, q, aC, aD, i, b, aE, aF, j, aG, D, aH, E, aI, aJ, aK int32
	var aL, aM, F, r, aN, aO, f, aP, G, aQ, aR, H, aS, I, aT, aU int32
	var J, aV, K, L, s, aW, aX, aY, aZ, N, O, P, a0, a1, a2, a3 int32
	var a4, a5, k, a6, a7, a8, l, a9, t, ba, Q, bb, bc, R, n, bd int32
	var S, be, bf, bg, bh, bi, bj, T, bk, bl, bm int32
	var bn int64
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	w = 0
g:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	o = x
	y = base.B2i32(ak < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	R = Q
o:
	n = R
p:
	bd = m.G1
	if n != 0 {
		goto q
	}
	S = 1
r:
	if S == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Z
	v = aa
	goto e
u:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = o
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = ah
	goto g
h:
	o = v
	y = l2
	goto i
j:
	z = ai
	goto k
l:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(w == A) != 0 {
		goto v
	}
	t = e
w:
	ba = m.G1
	if ba == 0 {
		n = t
		goto p
	}
	Q = t
	goto m
v:
	p = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	h = e
	d = 8
	B = p
	C = p
y:
	av = m.G1
	if av == 2 {
		goto z
	}
	q = p
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	i = B
	b = C
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	j = h
E:
	aG = m.G1
	if j != 0 {
		goto F
	}
	D = 1
G:
	if D != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
b:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	r = j
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	f = i
N:
	aP = m.G1
	if f != 0 {
		goto O
	}
	G = 1
P:
	if G != 0 {
		goto Q
	}
	J = f
R:
	aV = m.G1
	if aV == 0 {
		goto S
	}
	L = J
T:
	s = L
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a9 = m.G1
	if a9 == 1 {
		goto u
	}
	t = l
	goto w
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ar
	d = as
	B = au
	C = at
	goto y
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	l = 0
	goto a
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aD
	goto C
D:
	if i != 0 {
		r = h
		goto L
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aF&144 == 0)
	goto E
F:
	D = aG
	goto G
H:
	aH = m.G1
	E = 0
	if base.B2i32(aH == E)|base.B2i32(q == E) != 0 {
		goto W
	}
X:
	aJ = m.G1
	if aJ == 0 {
		goto b
	}
	goto I
W:
	m.StepsLeft = c - 1
	Fn2316(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto X
J:
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	goto b
K:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aO)
	goto N
O:
	G = aP
	goto P
Q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(q == 1) != 0 {
		goto Y
	}
	I = f
Z:
	aT = m.G1
	if aT == 0 {
		goto aa
	}
	J = I
	goto R
Y:
	m.StepsLeft = c - 1
	aR = Fn2312(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aS = m.G1
	if aS == H {
		N = r
		O = f
		P = H
		goto c
	}
	I = aR
	goto Z
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aU
	goto U
S:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto T
V:
	aX = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if s == 0 {
		goto ab
	}
	if d != 0 {
		goto ac
	}
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aZ
	goto a
ab:
	l = 0
	goto a
ac:
	base.MemoryFill(m, s, int32(0), d)
	goto ad
n:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = bc
	goto o
q:
	S = bd
	goto r
s:
	bn = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bn + 1
	goto t
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, V, W, X, Y, u, Z, aa, e, v, ab, ac, ad, ae, af, ag int32
	var ah, w, ai, aj, x, ak, o, y, z, al, A, p, am, an, ao, ap int32
	var aq, g, ar, as, at, au, h, d, B, C, av, aw, ax, ay, az, aA int32
	var aB, q, aC, aD, i, b, aE, aF, j, aG, D, aH, E, aI, aJ, aK int32
	var aL, aM, F, r, aN, aO, f, aP, G, aQ, aR, H, aS, I, aT, aU int32
	var J, aV, K, L, s, aW, aX, aY, aZ, N, O, P, a0, a1, a2, a3 int32
	var a4, a5, k, a6, a7, a8, l, a9, t, ba, Q, bb, bc, R, n, bd int32
	var S, be, bf, bg, bh, bi, bj, T, bk, bl, bm int32
	var bn int64
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	w = 0
g:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	o = x
	y = base.B2i32(ak < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	R = Q
o:
	n = R
p:
	bd = m.G1
	if n != 0 {
		goto q
	}
	S = 1
r:
	if S == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Z
	v = aa
	goto e
u:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = o
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = ah
	goto g
h:
	o = v
	y = l2
	goto i
j:
	z = ai
	goto k
l:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(w == A) != 0 {
		goto v
	}
	t = e
w:
	ba = m.G1
	if ba == 0 {
		n = t
		goto p
	}
	Q = t
	goto m
v:
	p = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	h = e
	d = 24
	B = p
	C = p
y:
	av = m.G1
	if av == 2 {
		goto z
	}
	q = p
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	i = B
	b = C
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	j = h
E:
	aG = m.G1
	if j != 0 {
		goto F
	}
	D = 1
G:
	if D != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
b:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	r = j
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	f = i
N:
	aP = m.G1
	if f != 0 {
		goto O
	}
	G = 1
P:
	if G != 0 {
		goto Q
	}
	J = f
R:
	aV = m.G1
	if aV == 0 {
		goto S
	}
	L = J
T:
	s = L
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a9 = m.G1
	if a9 == 1 {
		goto u
	}
	t = l
	goto w
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ar
	d = as
	B = au
	C = at
	goto y
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	l = 0
	goto a
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aD
	goto C
D:
	if i != 0 {
		r = h
		goto L
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aF&144 == 0)
	goto E
F:
	D = aG
	goto G
H:
	aH = m.G1
	E = 0
	if base.B2i32(aH == E)|base.B2i32(q == E) != 0 {
		goto W
	}
X:
	aJ = m.G1
	if aJ == 0 {
		goto b
	}
	goto I
W:
	m.StepsLeft = c - 1
	Fn2316(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto X
J:
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	goto b
K:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aO)
	goto N
O:
	G = aP
	goto P
Q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(q == 1) != 0 {
		goto Y
	}
	I = f
Z:
	aT = m.G1
	if aT == 0 {
		goto aa
	}
	J = I
	goto R
Y:
	m.StepsLeft = c - 1
	aR = Fn2312(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aS = m.G1
	if aS == H {
		N = r
		O = f
		P = H
		goto c
	}
	I = aR
	goto Z
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aU
	goto U
S:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto T
V:
	aX = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if s == 0 {
		goto ab
	}
	if d != 0 {
		goto ac
	}
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aZ
	goto a
ab:
	l = 0
	goto a
ac:
	base.MemoryFill(m, s, int32(0), d)
	goto ad
n:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = bc
	goto o
q:
	S = bd
	goto r
s:
	bn = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bn + 1
	goto t
}
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, W, X, u, Y, Z, e, v, aa, ab, ac, ad, ae, af int32
	var ag, w, ah, ai, x, aj, n, y, z, ak, A, o, al, am, an, ao int32
	var ap, g, aq, ar, as, at, h, d, B, C, au, av, aw, ax, ay, az int32
	var aA, p, aB, aC, i, b, aD, aE, j, aF, D, aG, E, aH, aI, aJ int32
	var aK, aL, F, q, aM, aN, f, aO, G, aP, aQ, H, aR, I, aS, aT int32
	var J, aU, K, L, r, aV, aW, aX, aY, N, O, P, aZ, a0, a1, a2 int32
	var a3, a4, k, a5, a6, a7, l, a8, s, a9, Q, ba, bb, R, t, bc int32
	var bd, be, bf, bg, bh, bi, S, bj, bk, bl int32
	var bm int64
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	w = 0
g:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	n = x
	y = base.B2i32(aj < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	R = Q
o:
	t = R
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Y
	v = Z
	goto e
s:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = ag
	goto g
h:
	n = v
	y = l2
	goto i
j:
	z = ah
	goto k
l:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(w == A) != 0 {
		goto t
	}
	s = e
u:
	a9 = m.G1
	if a9 == 0 {
		t = s
		goto p
	}
	Q = s
	goto m
t:
	o = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	h = e
	d = 24
	B = o
	C = o
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	p = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	i = B
	b = C
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	j = h
C:
	aF = m.G1
	if j != 0 {
		goto D
	}
	D = 1
E:
	if D != 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	q = j
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	f = i
L:
	aO = m.G1
	if f != 0 {
		goto M
	}
	G = 1
N:
	if G != 0 {
		goto O
	}
	J = f
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	L = J
R:
	r = L
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = m.G1
	if a8 == 1 {
		goto s
	}
	s = l
	goto u
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aq
	d = ar
	B = at
	C = as
	goto w
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	l = 0
	goto a
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aC
	goto A
B:
	if i != 0 {
		q = h
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aE&144 == 0)
	goto C
D:
	D = aF
	goto E
F:
	aG = m.G1
	E = 0
	if base.B2i32(aG == E)|base.B2i32(p == E) != 0 {
		goto U
	}
V:
	aI = m.G1
	if aI == 0 {
		goto b
	}
	goto G
U:
	m.StepsLeft = c - 1
	Fn2316(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto V
H:
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto b
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aN)
	goto L
M:
	G = aO
	goto N
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	I = f
X:
	aS = m.G1
	if aS == 0 {
		goto Y
	}
	J = I
	goto P
W:
	m.StepsLeft = c - 1
	aQ = Fn2312(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		N = q
		O = f
		P = H
		goto c
	}
	I = aQ
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aT
	goto S
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto R
T:
	aW = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if r == 0 {
		goto Z
	}
	if d != 0 {
		goto aa
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aY
	goto a
Z:
	l = 0
	goto a
aa:
	base.MemoryFill(m, r, int32(0), d)
	goto ab
n:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = bb
	goto o
q:
	bm = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bm + 1
	goto r
}
func Fn3556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, V, W, X, Y, u, Z, aa, e, v, ab, ac, ad, ae, af, ag int32
	var ah, w, ai, aj, x, ak, o, y, z, al, A, p, am, an, ao, ap int32
	var aq, g, ar, as, at, au, h, d, B, C, av, aw, ax, ay, az, aA int32
	var aB, q, aC, aD, i, b, aE, aF, j, aG, D, aH, E, aI, aJ, aK int32
	var aL, aM, F, r, aN, aO, f, aP, G, aQ, aR, H, aS, I, aT, aU int32
	var J, aV, K, L, s, aW, aX, aY, aZ, N, O, P, a0, a1, a2, a3 int32
	var a4, a5, k, a6, a7, a8, l, a9, t, ba, Q, bb, bc, R, n, bd int32
	var S, be, bf, bg, bh, bi, bj, T, bk, bl, bm int32
	var bn int64
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	w = 0
g:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	o = x
	y = base.B2i32(ak < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	R = Q
o:
	n = R
p:
	bd = m.G1
	if n != 0 {
		goto q
	}
	S = 1
r:
	if S == 0 {
		goto s
	}
t:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Z
	v = aa
	goto e
u:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = o
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = ah
	goto g
h:
	o = v
	y = l2
	goto i
j:
	z = ai
	goto k
l:
	al = m.G1
	A = 0
	if base.B2i32(al == A)|base.B2i32(w == A) != 0 {
		goto v
	}
	t = e
w:
	ba = m.G1
	if ba == 0 {
		n = t
		goto p
	}
	Q = t
	goto m
v:
	p = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	h = e
	d = 24
	B = p
	C = p
y:
	av = m.G1
	if av == 2 {
		goto z
	}
	q = p
A:
	aC = m.G1
	if aC == 0 {
		goto B
	}
	i = B
	b = C
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	j = h
E:
	aG = m.G1
	if j != 0 {
		goto F
	}
	D = 1
G:
	if D != 0 {
		goto H
	}
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
b:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	r = j
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	f = i
N:
	aP = m.G1
	if f != 0 {
		goto O
	}
	G = 1
P:
	if G != 0 {
		goto Q
	}
	J = f
R:
	aV = m.G1
	if aV == 0 {
		goto S
	}
	L = J
T:
	s = L
U:
	aW = m.G1
	if aW == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a9 = m.G1
	if a9 == 1 {
		goto u
	}
	t = l
	goto w
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ar
	d = as
	B = au
	C = at
	goto y
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	l = 0
	goto a
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto A
B:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aD
	goto C
D:
	if i != 0 {
		r = h
		goto L
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aF&144 == 0)
	goto E
F:
	D = aG
	goto G
H:
	aH = m.G1
	E = 0
	if base.B2i32(aH == E)|base.B2i32(q == E) != 0 {
		goto W
	}
X:
	aJ = m.G1
	if aJ == 0 {
		goto b
	}
	goto I
W:
	m.StepsLeft = c - 1
	Fn2316(m, b)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto X
J:
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	goto b
K:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aO)
	goto N
O:
	G = aP
	goto P
Q:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(q == 1) != 0 {
		goto Y
	}
	I = f
Z:
	aT = m.G1
	if aT == 0 {
		goto aa
	}
	J = I
	goto R
Y:
	m.StepsLeft = c - 1
	aR = Fn2312(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aS = m.G1
	if aS == H {
		N = r
		O = f
		P = H
		goto c
	}
	I = aR
	goto Z
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aU
	goto U
S:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto T
V:
	aX = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	if s == 0 {
		goto ab
	}
	if d != 0 {
		goto ac
	}
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aZ
	goto a
ab:
	l = 0
	goto a
ac:
	base.MemoryFill(m, s, int32(0), d)
	goto ad
n:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	R = bc
	goto o
q:
	S = bd
	goto r
s:
	bn = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = bn + 1
	goto t
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, W, X, u, Y, Z, e, v, aa, ab, ac, ad, ae, af int32
	var ag, w, ah, ai, x, aj, n, y, z, ak, A, o, al, am, an, ao int32
	var ap, g, aq, ar, as, at, h, d, B, C, au, av, aw, ax, ay, az int32
	var aA, p, aB, aC, i, b, aD, aE, j, aF, D, aG, E, aH, aI, aJ int32
	var aK, aL, F, q, aM, aN, f, aO, G, aP, aQ, H, aR, I, aS, aT int32
	var J, aU, K, L, r, aV, aW, aX, aY, N, O, P, aZ, a0, a1, a2 int32
	var a3, a4, k, a5, a6, a7, l, a8, s, a9, Q, ba, bb, R, t, bc int32
	var bd, be, bf, bg, bh, bi, S, bj, bk, bl int32
	var bm int64
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	w = 0
g:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	n = x
	y = base.B2i32(aj < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	R = Q
o:
	t = R
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Y
	v = Z
	goto e
s:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = ag
	goto g
h:
	n = v
	y = l2
	goto i
j:
	z = ah
	goto k
l:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(w == A) != 0 {
		goto t
	}
	s = e
u:
	a9 = m.G1
	if a9 == 0 {
		t = s
		goto p
	}
	Q = s
	goto m
t:
	o = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	h = e
	d = 24
	B = o
	C = o
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	p = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	i = B
	b = C
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	j = h
C:
	aF = m.G1
	if j != 0 {
		goto D
	}
	D = 1
E:
	if D != 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	q = j
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	f = i
L:
	aO = m.G1
	if f != 0 {
		goto M
	}
	G = 1
N:
	if G != 0 {
		goto O
	}
	J = f
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	L = J
R:
	r = L
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = m.G1
	if a8 == 1 {
		goto s
	}
	s = l
	goto u
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aq
	d = ar
	B = at
	C = as
	goto w
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	l = 0
	goto a
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aC
	goto A
B:
	if i != 0 {
		q = h
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aE&144 == 0)
	goto C
D:
	D = aF
	goto E
F:
	aG = m.G1
	E = 0
	if base.B2i32(aG == E)|base.B2i32(p == E) != 0 {
		goto U
	}
V:
	aI = m.G1
	if aI == 0 {
		goto b
	}
	goto G
U:
	m.StepsLeft = c - 1
	Fn2316(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto V
H:
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto b
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aN)
	goto L
M:
	G = aO
	goto N
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	I = f
X:
	aS = m.G1
	if aS == 0 {
		goto Y
	}
	J = I
	goto P
W:
	m.StepsLeft = c - 1
	aQ = Fn2312(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		N = q
		O = f
		P = H
		goto c
	}
	I = aQ
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aT
	goto S
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto R
T:
	aW = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if r == 0 {
		goto Z
	}
	if d != 0 {
		goto aa
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aY
	goto a
Z:
	l = 0
	goto a
aa:
	base.MemoryFill(m, r, int32(0), d)
	goto ab
n:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = bb
	goto o
q:
	bm = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bm + 1
	goto r
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, W, X, u, Y, Z, e, v, aa, ab, ac, ad, ae, af int32
	var ag, w, ah, ai, x, aj, n, y, z, ak, A, o, al, am, an, ao int32
	var ap, g, aq, ar, as, at, h, d, B, C, au, av, aw, ax, ay, az int32
	var aA, p, aB, aC, i, b, aD, aE, j, aF, D, aG, E, aH, aI, aJ int32
	var aK, aL, F, q, aM, aN, f, aO, G, aP, aQ, H, aR, I, aS, aT int32
	var J, aU, K, L, r, aV, aW, aX, aY, N, O, P, aZ, a0, a1, a2 int32
	var a3, a4, k, a5, a6, a7, l, a8, s, a9, Q, ba, bb, R, t, bc int32
	var bd, be, bf, bg, bh, bi, S, bj, bk, bl int32
	var bm int64
	T = m.G1
	if T == 2 {
		goto d
	}
	e = l0
	v = l1
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	w = 0
g:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(x)+16)))
	n = x
	y = base.B2i32(aj < 0)
i:
	if y != 0 {
		goto j
	}
	z = 1
k:
	if z != 0 {
		goto l
	}
	Q = e
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	R = Q
o:
	t = R
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = Y
	v = Z
	goto e
s:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = c
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = ag
	goto g
h:
	n = v
	y = l2
	goto i
j:
	z = ah
	goto k
l:
	ak = m.G1
	A = 0
	if base.B2i32(ak == A)|base.B2i32(w == A) != 0 {
		goto t
	}
	s = e
u:
	a9 = m.G1
	if a9 == 0 {
		t = s
		goto p
	}
	Q = s
	goto m
t:
	o = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	h = e
	d = 24
	B = o
	C = o
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	p = o
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	i = B
	b = C
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	j = h
C:
	aF = m.G1
	if j != 0 {
		goto D
	}
	D = 1
E:
	if D != 0 {
		goto F
	}
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	q = j
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	f = i
L:
	aO = m.G1
	if f != 0 {
		goto M
	}
	G = 1
N:
	if G != 0 {
		goto O
	}
	J = f
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	L = J
R:
	r = L
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = m.G1
	if a8 == 1 {
		goto s
	}
	s = l
	goto u
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aq
	d = ar
	B = at
	C = as
	goto w
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	l = 0
	goto a
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	p = aA
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = base.B2i32(0 < d)
	b = aC
	goto A
B:
	if i != 0 {
		q = h
		goto J
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	j = base.B2i32(aE&144 == 0)
	goto C
D:
	D = aF
	goto E
F:
	aG = m.G1
	E = 0
	if base.B2i32(aG == E)|base.B2i32(p == E) != 0 {
		goto U
	}
V:
	aI = m.G1
	if aI == 0 {
		goto b
	}
	goto G
U:
	m.StepsLeft = c - 1
	Fn2316(m, b)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		N = j
		O = i
		P = 0
		goto c
	}
	goto V
H:
	aK = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto b
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = F
	goto a
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = base.B2i32(d <= aN)
	goto L
M:
	G = aO
	goto N
O:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
	I = f
X:
	aS = m.G1
	if aS == 0 {
		goto Y
	}
	J = I
	goto P
W:
	m.StepsLeft = c - 1
	aQ = Fn2312(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		N = q
		O = f
		P = H
		goto c
	}
	I = aQ
	goto X
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = aT
	goto S
Q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = K
	goto R
T:
	aW = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if r == 0 {
		goto Z
	}
	if d != 0 {
		goto aa
	}
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = aY
	goto a
Z:
	l = 0
	goto a
aa:
	base.MemoryFill(m, r, int32(0), d)
	goto ab
n:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = bb
	goto o
q:
	bm = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bm + 1
	goto r
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, y, e, f, g, h int32
	var i, j, z, A, B, C, D, E, F, G, k, l, H, I, n, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	n = e
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 24
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = 1
	m.StepsLeft = b - 1
	H = Fn3656(m, l, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == l {
		goto h
	}
	n = H
	goto f
g:
	m.StepsLeft = b
	return n
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, x, y, e, f, g, h int32
	var i, j, z, A, B, C, D, E, F, G, k, l, H, I, n, J int32
	var K, L, N, O, P, Q, d, R, S, T int32
	o = m.G1
	if o == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(z == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	n = e
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 24
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	goto b
h:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 24
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = 0
	m.StepsLeft = b - 1
	H = Fn3656(m, l, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto h
	}
	n = H
	goto f
g:
	m.StepsLeft = b
	return n
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, x, c, d, k, y, z, A int32
	var B, C, D, E, l, F, G, e, n, H, I, o, J, K, f, L int32
	var p, i, N, O, P, Q, R, S, T, j, U, V, W int32
	g = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	d = l1
	k = g
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	l = g
e:
	F = m.G1
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = 0
	n = base.B2i32(G <= d+1)
g:
	H = m.G1
	if n&base.B2i32(H == 0) != 0 {
		i = e
		goto a
	}
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	f = e
i:
	L = m.G1
	if L == 0 {
		goto j
	}
	p = f
k:
	i = p
a:
	N = m.G1
	if N == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = v
	d = w
	k = x
	goto c
m:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto e
f:
	e = k
	n = g
	goto g
h:
	m.StepsLeft = b - 1
	J = Fn3694(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto m
	}
	f = J
	goto i
j:
	if f != 0 {
		i = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	p = 0
	goto k
l:
	m.StepsLeft = b
	return i
}
func Fn3846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, d, y, z, A, e, f, k, B, C, D int32
	var E, F, G, H, l, I, n, J, g, c, K, o, p, L, N, h int32
	var O, q, r, P, Q, R, S, T, U, i, V, W, X int32
	var s int64
	j = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	f = l1
	k = j
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = j
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	g = e
	c = k
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	h = g
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = y
	f = z
	k = A
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	g = n
	c = J
	goto f
g:
	p = 0
	m.StepsLeft = b - 1
	L = Fn3703(m, c, p)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	h = L
	goto h
i:
	if h != 0 {
		goto k
	}
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	if s <= 0 {
		goto l
	}
	q = 0
m:
	r = q
n:
	m.StepsLeft = b
	return r
k:
	r = h
	goto n
l:
	q = 267
	goto m
}
func Fn3872(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, as, at, L, r, N, c, h, au, av, O, s, P, aw, ax, t int32
	var Q, ay, R, az, aA, aB, aC, u, S, aD, aE, T, aF, aG, aH, aI int32
	var aJ, i, v, w, U, aK, V, aL, aM, aN, aO, x, W, d, j, aP int32
	var aQ, X, y, Y, aR, aS, z, Z, aT, aa, aU, aV, aW, aX, A, ab int32
	var aY, aZ, ac, a0, a1, a2, a3, a4, k, B, ad, a5, e, l, a6, a7 int32
	var ae, C, af, a8, a9, D, ag, ba, ah, bb, bc, bd, be, E, ai, bf int32
	var bg, aj, bh, bi, bj, bk, bl, n, F, f, o, bm, bn, ak, G, al int32
	var bo, bp, H, am, bq, an, br, bs, bt, bu, I, ao, bv, bw, ap, bx int32
	var by, bz, bA, bB, p, J, q, bC, bD, K, aq, bE, ar, bF, bG, bH int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch as {
	case 0, 4, 9:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch a6 {
	case 0, 4, 9:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	bj = Fn3872(m, bi, l1)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	m.StepsLeft = b - 1
	bl = Fn3872(m, bk, l1)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto f
	}
	n = 1
a:
	F = n
l:
	if F == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l1
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bm {
	case 0, 4, 9:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	bz = Fn3872(m, by, l1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m.StepsLeft = b - 1
	bB = Fn3872(m, bA, l1)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto h
	}
	p = 1
b:
	J = p
m:
	if J != 0 {
		goto g
	}
	q = 1
c:
	m.StepsLeft = b
	return q
g:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bC - 4 {
	case 0, 5:
		goto y
	default:
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < bD {
		goto z
	}
i:
	m.StepsLeft = b
	return 0
A:
	x = l0 + 40
	W = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l1
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aP {
	case 0, 4, 9:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	a2 = Fn3872(m, a1, l1)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	a4 = Fn3872(m, a3, l1)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto j
	}
	k = 1
d:
	B = k
n:
	if B == 0 {
		goto g
	}
	ad = W + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ad < a5 {
		x = x + 4
		W = ad
		goto B
	}
	q = V
	goto c
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	m.StepsLeft = b
	return base.B2i32(0 < aO)
r:
	V = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aL <= 0 {
		q = V
		goto c
	}
	goto A
q:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if at <= 0 {
		q = g
		goto c
	}
	L = g
	r = l0 + 40
	N = g
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	switch au {
	case 0, 4, 9:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aH = Fn3872(m, aG, l1)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	aJ = Fn3872(m, aI, l1)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto k
	}
	i = 1
e:
	v = i
o:
	if v != 0 {
		goto J
	}
	w = L
K:
	U = N + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U < aK {
		L = w
		r = r + 4
		N = U
		goto F
	}
	q = w
	goto c
k:
	m.StepsLeft = b - 1
	Fn3873(m, c)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto o
L:
	u = c + 40
	S = h
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	aE = Fn3872(m, aD, l1)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		goto k
	}
	T = S + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if T < aF {
		u = u + 4
		S = T
		goto M
	}
	i = R
	goto e
G:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	v = base.B2i32(0 < aC)
	goto o
I:
	R = 1
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if az <= 0 {
		i = R
		goto e
	}
	goto L
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av <= 0 {
		i = h
		goto e
	}
	O = h
	s = c + 40
	P = h
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ax = Fn3872(m, aw, l1)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto O
	}
	t = O
P:
	Q = P + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Q < ay {
		O = t
		s = s + 4
		P = Q
		goto N
	}
	i = t
	goto e
O:
	t = 1
	goto P
J:
	w = 1
	goto K
j:
	m.StepsLeft = b - 1
	Fn3873(m, d)
	a = m.M
	b = m.StepsLeft
	B = 0
	goto n
Q:
	A = d + 40
	ab = j
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	aZ = Fn3872(m, aY, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto j
	}
	ac = ab + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac < a0 {
		A = A + 4
		ab = ac
		goto R
	}
	k = aa
	goto d
C:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	B = base.B2i32(0 < aX)
	goto n
E:
	aa = 1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aU <= 0 {
		k = aa
		goto d
	}
	goto Q
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aQ <= 0 {
		k = j
		goto d
	}
	X = j
	y = d + 40
	Y = j
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	aS = Fn3872(m, aR, l1)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto T
	}
	z = X
U:
	Z = Y + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Z < aT {
		X = z
		y = y + 4
		Y = Z
		goto S
	}
	k = z
	goto d
T:
	z = 1
	goto U
f:
	m.StepsLeft = b - 1
	Fn3873(m, e)
	a = m.M
	b = m.StepsLeft
	F = 0
	goto l
V:
	E = e + 40
	ai = l
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	bg = Fn3872(m, bf, l1)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto f
	}
	aj = ai + 1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aj < bh {
		E = E + 4
		ai = aj
		goto W
	}
	n = ah
	goto a
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	F = base.B2i32(0 < be)
	goto l
u:
	ah = 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bb <= 0 {
		n = ah
		goto a
	}
	goto V
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if a7 <= 0 {
		n = l
		goto a
	}
	ae = l
	C = e + 40
	af = l
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	a9 = Fn3872(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto Y
	}
	D = ae
Z:
	ag = af + 1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ag < ba {
		ae = D
		C = C + 4
		af = ag
		goto X
	}
	n = D
	goto a
Y:
	D = 1
	goto Z
h:
	m.StepsLeft = b - 1
	Fn3873(m, f)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto m
aa:
	I = f + 40
	ao = o
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	bw = Fn3872(m, bv, l1)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto h
	}
	ap = ao + 1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ap < bx {
		I = I + 4
		ao = ap
		goto ab
	}
	p = an
	goto b
v:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	J = base.B2i32(0 < bu)
	goto m
x:
	an = 1
	br = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if br <= 0 {
		p = an
		goto b
	}
	goto aa
w:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bn <= 0 {
		p = o
		goto b
	}
	ak = o
	G = f + 40
	al = o
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	bp = Fn3872(m, bo, l1)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		goto ad
	}
	H = ak
ae:
	am = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if am < bq {
		ak = H
		G = G + 4
		al = am
		goto ac
	}
	p = H
	goto b
ad:
	H = 1
	goto ae
y:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = 0
	goto i
z:
	K = l0 + 40
	aq = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn3873(m, bE)
	a = m.M
	b = m.StepsLeft
	ar = aq + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ar < bF {
		K = K + 4
		aq = ar
		goto af
	}
	goto i
	goto i
}
func Fn3905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, x, e, f, g, h int32
	var i, j, y, z, A, B, C, D, E, F, k, G, H, l, I, J int32
	var K, L, N, O, P, d, Q, R, S int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	l = e
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 24
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = s
	f = t
	g = u
	h = v
	i = w
	j = x
	goto b
h:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 24
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	m.StepsLeft = b - 1
	G = Fn3906(m, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto h
	}
	l = G
	goto f
g:
	m.StepsLeft = b
	return l
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, x, e, f, g, h int32
	var i, j, y, z, A, B, C, D, E, F, k, G, H, l, I, J int32
	var K, L, N, O, P, d, Q, R, S int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	l = e
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 24
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = s
	f = t
	g = u
	h = v
	i = w
	j = x
	goto b
h:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 24
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	m.StepsLeft = b - 1
	G = Fn3906(m, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto h
	}
	l = G
	goto f
g:
	m.StepsLeft = b
	return l
}
func Fn4429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, r, s, t, u, v, f, w, x, y, c, j, k, z, A, B int32
	var C, D, E, F, l, G, H, d, g, h, I, n, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, i, T, U, V int32
	e = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	j = e
	k = e
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = e
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = j
	h = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	q = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = w
	j = y
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = d + 12
	h = d
	goto f
g:
	o = 1
	p = 0
	m.StepsLeft = b - 1
	J = Fn4421(m, o, g, c, p, 2104)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == o {
		goto j
	}
	q = J
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn4444(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, u, v, w, x, y, i, z, A, B, C, D, E, F int32
	var j, G, k, l, d, e, c, f, H, I, J, K, n, o, g, L int32
	var p, N, O, q, P, Q, R, S, T, r, U, V, W, X, Y int32
	h = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	i = h
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	j = h
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	l = i
g:
	e = l0
	f = l
	d = e
	c = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = m.G1
	I = m.G1
	if I != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&10240 != 8192 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if K != d {
		goto a
	}
	n = c & 3
j:
	if n != 0 {
		goto k
	}
	o = 1
l:
	g = 0
	L = m.G1
	if base.B2i32(L == g)|base.B2i32(j == g) != 0 {
		goto m
	}
	p = g
n:
	if p != 0 {
		goto o
	}
p:
	O = m.G1
	if O == 0 {
		goto q
	}
a:
	m.StepsLeft = b
	return
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	i = y
	goto c
r:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = T + r
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + r
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	j = F
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 0 {
		goto a
	}
	l = k
	goto g
i:
	n = d
	goto j
k:
	o = H
	goto l
m:
	p = o
	goto n
o:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto r
	}
	goto p
q:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 0 {
		e = c
		f = q
		d = e
		c = f
		goto h
	}
	goto a
	goto a
}
func Fn4449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, ab, ac, i, ad, ae, af, j, f, c, ag, ah, ai, aj int32
	var ak, al, am, g, an, F, k, ao, ap, aq, ar, as, l, at, au, av int32
	var d, G, H, aw, ax, ay, az, aA, aB, aC, I, aD, aE, aF, n, o int32
	var aG, J, K, aH, aI, L, aJ, aK, aL, aM, aN, aO, aP, p, aQ, aR int32
	var aS, N, aT, h, aU, q, aV, aW, aX, aY, aZ, r, a0, a1, a2, e int32
	var O, P, a3, a4, a5, a6, a7, a8, a9, Q, ba, bb, bc, s, t, bd int32
	var R, S, be, bf, T, bg, bh, bi, bj, bk, bl, bm, u, bn, bo, bp int32
	var U, V, bq, v, br, bs, bt, bu, bv, bw, w, bx, by, bz, x, y int32
	var z, bA, bB, bC, bD, bE, bF, bG, bH, W, X, bI, bJ, bK, bL, bM int32
	var bN, bO, A, bP, bQ, bR, bS, B, C, D, bT, bU, bV, bW, bX, bY int32
	var E, bZ, b0, b1 int32
	Y = m.G1
	if Y == 2 {
		goto e
	}
	j = l0
	f = l1
	c = l2
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	g = 0
h:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(g == F) != 0 {
		goto i
	}
	h = f
j:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 1) != 0 {
		goto k
	}
	v = c
l:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(g == 2) != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = ad
	f = ae
	c = af
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = D
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	m.StepsLeft = b
	return
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	g = am
	goto h
i:
	k = 0
	ao = m.G1
	if ao == 2 {
		goto o
	}
	d = f
	G = k
	H = k
p:
	aw = m.G1
	if aw == 2 {
		goto q
	}
	I = k
r:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	n = G
	o = H
t:
	aG = m.G1
	J = 0
	if base.B2i32(aG == J)|base.B2i32(I == J) != 0 {
		goto u
	}
	L = d
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aT = m.G1
	if aT == 1 {
		B = f
		C = c
		D = 0
		goto a
	}
	h = N
	goto j
o:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = at
	G = av
	H = au
	goto p
x:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 12
	N = 0
	goto c
q:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = aC
	goto r
s:
	m.StepsLeft = b - 1
	aE = Fn12676(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aF = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	n = aE
	o = aF
	goto t
u:
	K = 0
	m.StepsLeft = b - 1
	aH = Fn9945(m, d, n, o, K)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto x
	}
	L = aH
	goto v
w:
	N = L
	goto c
k:
	q = 0
	aV = m.G1
	if aV == 2 {
		goto y
	}
	e = c
	O = q
	P = q
z:
	a3 = m.G1
	if a3 == 2 {
		goto A
	}
	Q = q
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	s = O
	t = P
D:
	bd = m.G1
	R = 0
	if base.B2i32(bd == R)|base.B2i32(Q == R) != 0 {
		goto E
	}
	T = e
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	bq = m.G1
	if bq == V {
		B = h
		C = c
		D = V
		goto a
	}
	v = U
	goto l
y:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	e = a0
	O = a2
	P = a1
	goto z
H:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = S
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	U = 0
	goto d
A:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Q = a9
	goto B
C:
	m.StepsLeft = b - 1
	bb = Fn12676(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bc = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	s = bb
	t = bc
	goto D
E:
	S = 0
	m.StepsLeft = b - 1
	be = Fn9945(m, e, s, t, S)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto H
	}
	T = be
	goto F
G:
	U = T
	goto d
m:
	bs = m.G1
	if bs == 2 {
		goto I
	}
	x = j
	y = h
	z = v
J:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto K
	}
	W = 0
L:
	if base.B2i32(bA == 0)|base.B2i32(W == 0) != 0 {
		goto M
	}
b:
	bS = m.G1
	if bS == 1 {
		B = h
		C = v
		D = 2
		goto a
	}
	goto n
I:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = bx
	y = by
	z = bz
	goto J
N:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = X
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	goto b
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	W = bH
	goto L
M:
	X = 0
	m.StepsLeft = b - 1
	Fn10975(m, x, y, z, X)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto N
	}
	goto b
	goto b
}
func Fn4563(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, h, s, t, c, i, u, d, v, w, x int32
	var y, z, A, B, C, j, D, E, e, F, k, G, H, f, I, J int32
	var K, L, N, O, l, P, Q, R int32
	g = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
	i = g
c:
	u = m.G1
	if u != 0 {
		goto d
	}
	d = 0
e:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto f
	}
	j = g
g:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	e = c
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = s
	i = t
	goto c
d:
	d = i
	goto e
f:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	e = D
	goto i
j:
	if e < 0 {
		f = d
		goto a
	}
	k = e & 16777215
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	if G <= k {
		f = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k<<4)+uint32(_consts[35])))
	f = H
a:
	m.StepsLeft = b
	return f
}
func Fn4616(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, h, s, t, d, i, u, e, v, w, x int32
	var y, z, A, B, C, j, D, E, f, F, k, G, H, g, I, J int32
	var K, L, N, O, l, P, Q, R int32
	c = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	d = c
	i = c
c:
	u = m.G1
	if u != 0 {
		goto d
	}
	e = 0
e:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto f
	}
	j = c
g:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	f = d
i:
	F = m.G1
	if F == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = t
	i = s
	goto c
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
d:
	e = i
	goto e
f:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto g
h:
	m.StepsLeft = b - 1
	D = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto k
	}
	f = D
	goto i
j:
	if f < 0 {
		g = e
		goto a
	}
	k = f & 16777215
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	if G <= k {
		g = 0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k<<4)+uint32(_consts[35])))
	g = H
a:
	m.StepsLeft = b
	return g
}
func Fn4637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, N, O, q, P, Q, c, g, R, S, T, U, V, W int32
	var X, h, Y, Z, r, s, aa, t, u, ab, ac, ad, ae, af, i, ag int32
	var ah, ai, d, j, k, aj, ak, al, am, an, ao, ap, l, aq, v, ar int32
	var as, n, at, w, au, av, x, y, aw, ax, ay, az, aA, aB, o, aC int32
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, z, aP, aQ int32
	var f, p, aR, aS, aT, aU, aV, aW, aX, aY, A, aZ, a0, B, a1, a2 int32
	var a3, a4, a5, a6, a7, C, a8, a9, ba, D, E, bb, F, bc, G, H int32
	var bd, be, bf, bg, bh, bi, I, bj, bk, bl int32
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	g = l2
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	h = 0
g:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto h
	}
	r = base.B2i32(uint32(c) < 2)
i:
	if r != 0 {
		goto j
	}
	s = 1
k:
	if s != 0 {
		goto l
	}
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	e = c
o:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	F = e
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = P
	g = Q
	goto e
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = H
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	h = X
	goto g
h:
	r = l1
	goto i
j:
	s = Y
	goto k
l:
	aa = m.G1
	t = 0
	if base.B2i32(aa == t)|base.B2i32(h == t) != 0 {
		goto s
	}
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	goto m
s:
	u = 0
	ab = m.G1
	if ab == 2 {
		goto v
	}
	d = c
	j = u
	k = 1
w:
	aj = m.G1
	if aj == 2 {
		goto x
	}
	l = u
y:
	aq = m.G1
	v = 0
	if base.B2i32(aq == v)|base.B2i32(l == v) != 0 {
		goto z
	}
	n = d
A:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	av = m.G1
	if av == 0 {
		goto D
	}
E:
	aF = m.G1
	if aF == 1 {
		G = c
		H = 0
		goto a
	}
	goto t
v:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = ag
	j = ah
	k = ai
	goto w
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = y
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	goto E
x:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	l = ap
	goto y
z:
	m.StepsLeft = b - 1
	ar = Fn10800(m, d, j, k)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		x = d
		y = 0
		goto b
	}
	n = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn5210(m, n)
	a = m.M
	b = m.StepsLeft
	w = 1
	au = m.G1
	if au == w {
		x = n
		y = w
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aI = *(*int32)(unsafe.Add(a, _consts[36]))
	e = aI
	goto o
p:
	aK = m.G1
	if aK == 2 {
		goto F
	}
	f = g
	p = e
G:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto H
	}
	A = 0
I:
	if base.B2i32(aR == 0)|base.B2i32(A == 0) != 0 {
		goto J
	}
	B = f
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = 1
	bb = m.G1
	if bb == E {
		G = e
		H = E
		goto a
	}
	F = D
	goto q
F:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = aP
	p = aQ
	goto G
M:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	D = 0
	goto c
H:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	A = aY
	goto I
J:
	m.StepsLeft = b - 1
	aZ = Fn10642(m, f, p, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto M
	}
	B = aZ
	goto K
L:
	D = B
	goto c
r:
	m.StepsLeft = b
	return F
}
func Fn4658(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, d, i, x, y, z, A, B int32
	var C, D, j, E, F, c, k, l, n, G, e, f, H, o, I, J int32
	var K, L, N, O, P, Q, p, R, S, T int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	i = g
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	j = g
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	e = d
	f = i
f:
	H = m.G1
	o = 0
	if base.B2i32(H == o)|base.B2i32(j == o) != 0 {
		goto g
	}
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = v
	i = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	j = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	if k&1 != 0 {
		goto k
	}
	l = 25234297
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if k&2 != 0 {
		goto m
	}
	n = 25404065
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	e = G
	f = c
	goto f
k:
	l = 25171663
	goto l
m:
	n = 25169781
	goto n
g:
	m.StepsLeft = b - 1
	Fn5036(m, e, 25289690, f)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, i, ai, aj, ak, al, o, p, q, r, am, an int32
	var ao, ap, aq, ar, as, s, at, F, c, au, av, aw, ax, ay, e, az int32
	var aA, aB, aC, aD, t, u, G, H, I, aE, aF, aG, aH, aI, aJ, aK int32
	var v, aL, aM, J, w, x, aN, K, L, N, O, d, y, z, A, P int32
	var aO, Q, aP, B, R, j, C, D, f, E, aQ, S, T, aR, aS, k int32
	var aT, g, aU, U, aV, V, aW, W, X, aX, aY, aZ, a0, a1, a2, h int32
	var a3, a4, a5, Y, a6, l, a7, a8, Z, a9, aa, ba, ab, ac, bb, bc int32
	var bd, be, bf, bg, n, bh, bi, bj int32
	ad = m.G1
	if ad == 2 {
		goto e
	}
	o = l0
	p = l1
	q = l2
	r = l3
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	s = 0
h:
	at = m.G1
	F = 0
	if base.B2i32(at == F)|base.B2i32(s == F) != 0 {
		goto i
	}
	l = o
j:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 1) != 0 {
		goto k
	}
	aa = l
l:
	ba = m.G1
	if ba == 0 {
		goto m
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
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = ai
	p = aj
	q = ak
	r = al
	goto f
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ac
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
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
	s = as
	goto h
i:
	c = 0
	au = m.G1
	if au == 2 {
		goto n
	}
	t = q
	u = r
	G = c
	H = c
	I = c
o:
	aE = m.G1
	if aE == 2 {
		goto p
	}
	v = c
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	O = c
	d = G
	y = H
	z = c
	A = I
	P = c
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	E = d
u:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(v == S) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	k = E
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
	V = k
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		ab = o
		ac = 0
		goto b
	}
	l = Y
	goto j
n:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = az
	u = aA
	G = aB
	H = aD
	I = aC
	goto o
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = X
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	Y = 0
	goto c
p:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto q
r:
	aM = m.G0
	J = 16
	w = aM - J
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	aN = *(*int32)(unsafe.Add(a, uint32(x+8)))
	K = *(*int32)(unsafe.Add(a, uint32(aN+J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L & 2147418113
	O = base.B2i32(N == 858980353)
	d = K
	y = x
	z = N
	A = w
	P = L
	goto s
t:
	if O != 0 {
		f = d
		goto a
	}
	if z == 1145307137 {
		f = d
		goto a
	}
	if P&2 == 0 {
		goto C
	}
	j = d
	C = z
D:
	if C == 858980353 {
		f = j
		goto a
	}
	if C == 1145307137 {
		f = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if D != 0 {
		k = D
		goto y
	}
	f = D
a:
	E = f
	goto u
C:
	Q = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	B = aP & -4
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R&2 == 0 {
		Q = B
		goto E
	}
	j = B
	C = R & 2147418113
	goto D
v:
	T = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, T)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		W = E
		X = T
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g = 0
	m.StepsLeft = b - 1
	aU = Fn11032(m, y, k, t, u, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	U = 1
	aV = m.G1
	if aV == U {
		W = k
		X = U
		goto d
	}
	V = aU
	goto A
B:
	m.G0 = A + 16
	Y = V
	goto c
k:
	m.StepsLeft = b - 1
	a8 = Fn6000(m, p, l)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a9 = m.G1
	if a9 == Z {
		ab = l
		ac = Z
		goto b
	}
	aa = a8
	goto l
m:
	m.StepsLeft = b
	return aa
}
func Fn4729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, i, ah, ai, aj, ak, n, o, p, q, al, am int32
	var an, ao, ap, aq, ar, r, as, F, c, at, au, av, aw, ax, e, ay int32
	var az, aA, aB, aC, s, t, G, H, I, aD, aE, aF, aG, aH, aI, aJ int32
	var u, aK, aL, J, v, w, aM, K, L, N, O, d, x, y, z, P int32
	var aN, Q, aO, A, R, j, B, C, f, D, aP, S, T, aQ, aR, k int32
	var aS, g, aT, U, aU, V, aV, W, X, aW, aX, aY, aZ, a0, a1, h int32
	var a2, a3, a4, Y, a5, E, a6, a7, Z, a8, a9, aa, ab, ba, bb, bc int32
	var bd, be, bf, l, bg, bh, bi int32
	_ = a7
	ac = m.G1
	if ac == 2 {
		goto e
	}
	n = l0
	o = l1
	p = l2
	q = l3
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	r = 0
h:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(r == F) != 0 {
		goto i
	}
	E = n
j:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(r == 1) != 0 {
		goto k
	}
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = ah
	o = ai
	p = aj
	q = ak
	goto f
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ab
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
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
	r = ar
	goto h
i:
	c = 0
	at = m.G1
	if at == 2 {
		goto n
	}
	s = p
	t = q
	G = c
	H = c
	I = c
o:
	aD = m.G1
	if aD == 2 {
		goto p
	}
	u = c
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	O = c
	d = G
	x = H
	y = c
	z = I
	P = c
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	D = d
u:
	aP = m.G1
	S = 0
	if base.B2i32(aP == S)|base.B2i32(u == S) != 0 {
		goto v
	}
w:
	aR = m.G1
	if aR == 0 {
		goto x
	}
	k = D
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	V = k
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		aa = n
		ab = 0
		goto b
	}
	E = Y
	goto j
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = ay
	t = az
	G = aA
	H = aC
	I = aB
	goto o
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = X
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	Y = 0
	goto c
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto q
r:
	aL = m.G0
	J = 16
	v = aL - J
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	aM = *(*int32)(unsafe.Add(a, uint32(w+8)))
	K = *(*int32)(unsafe.Add(a, uint32(aM+J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L & 2147418113
	O = base.B2i32(N == 858980353)
	d = K
	x = w
	y = N
	z = v
	P = L
	goto s
t:
	if O != 0 {
		f = d
		goto a
	}
	if y == 1145307137 {
		f = d
		goto a
	}
	if P&2 == 0 {
		goto C
	}
	j = d
	B = y
D:
	if B == 858980353 {
		f = j
		goto a
	}
	if B == 1145307137 {
		f = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if C != 0 {
		k = C
		goto y
	}
	f = C
a:
	D = f
	goto u
C:
	Q = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	A = aO & -4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R&2 == 0 {
		Q = A
		goto E
	}
	j = A
	B = R & 2147418113
	goto D
v:
	T = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, T)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		W = D
		X = T
		goto d
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g = 0
	m.StepsLeft = b - 1
	aT = Fn11032(m, x, k, s, t, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	U = 1
	aU = m.G1
	if aU == U {
		W = k
		X = U
		goto d
	}
	V = aT
	goto A
B:
	m.G0 = z + 16
	Y = V
	goto c
k:
	m.StepsLeft = b - 1
	a7 = Fn3984(m, o, E)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		aa = E
		ab = Z
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return 2
}
func Fn4805(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, L, N, O, q, P, Q, R, d, r, h, S, T, U, s, i int32
	var V, t, W, u, v, w, x, c, X, j, Y, Z, aa, k, g, y int32
	var l, z, n, A, B, ab, C, ac, o, ad, D, E, ae, F, G, af int32
	var H, ag, ah, ai, aj, ak, al, am, an, e, f, ao, I, J, ap, K int32
	var aq, ar, as int64
	_, _ = ab, ak
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	if r != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn11168(m, l0+48)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
g:
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	Fn5800(m, am, an<<2)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if e != 0 {
		goto h
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap != 0 {
		goto j
	}
	K = 196824
k:
	m.StepsLeft = b - 1
	Fn5800(m, l0, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	q = 2
	m.StepsLeft = b - 1
	Fn5800(m, N, O<<(uint(q)%32))
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	m.StepsLeft = b - 1
	Fn5800(m, P, Q<<(uint(q)%32))
	a = m.M
	b = m.StepsLeft
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	if S == 0 {
		goto l
	}
	s = r
	i = h
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	if t == 0 {
		goto n
	}
	u = t
o:
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	w = 0
	if u <= w {
		goto p
	}
	x = w
q:
	c = s + x
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	if j == 0 {
		goto r
	}
	k = j
	g = v
	y = j
s:
	l = c + 12
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	n = c + 4
	A = 0
	if y <= A {
		goto t
	}
	B = A
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = X + B
	if k != 0 {
		o = k
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn5660(m, d+12)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[42]))
	if C != 0 {
		o = C
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5660(m, d+12)
	a = m.M
	b = m.StepsLeft
	o = ac
a:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	D = 0
	if D < o {
		goto v
	}
	E = D - g
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + E
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae - g
	F = 24
	G = i + 4
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c+F))) = af
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	H = i + 28
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+F)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[42]))
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ak = Fn5660(m, d+12)
	a = m.M
	b = m.StepsLeft
b:
	al = *(*int32)(unsafe.Add(a, _consts[22]))
	if al == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = 0
	goto f
l:
	m.StepsLeft = b - 1
	Fn10033(m, h+36)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	s = U
	i = T
	goto m
n:
	m.StepsLeft = b - 1
	W = Fn5660(m, d+12)
	a = m.M
	b = m.StepsLeft
	u = W
	goto o
p:
	x = V - v
	goto q
r:
	m.StepsLeft = b - 1
	Y = Fn5660(m, d+12)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, _consts[43]))
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	k = aa
	g = Z
	y = Y
	goto s
t:
	B = z
	goto u
v:
	E = g
	goto w
x:
	m.StepsLeft = b - 1
	Fn10034(m, h+36)
	a = m.M
	b = m.StepsLeft
	goto y
h:
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ao = *(*int32)(unsafe.Add(a, _consts[45]))
	if ao == e {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = f
	if f == 0 {
		goto c
	}
	J = I
A:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = J
c:
	m.StepsLeft = b - 1
	Fn12692(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
z:
	*(*int32)(unsafe.Add(a, _consts[45])) = f
	if f != 0 {
		J = p
		goto A
	}
	goto c
j:
	K = 262448
	goto k
}
func Fn4902(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25244056, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747432)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4903(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25243966, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747444)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25243882, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747456)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25244010, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747468)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4906(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25243924, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747480)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4911(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25244185, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747588)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4913(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, v, w, x, y, z, A, e, B, C, D, E, F, G, H int32
	var f, I, J, j, g, k, K, L, l, N, O, c, P, n, o, Q int32
	var R, d, S, h, T, p, U, q, V, r, s, W, X, Y, Z, aa int32
	var t, ab, ac, ad, ae, af int32
	i = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	e = l0
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	f = i
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	l = i
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	c = e
i:
	P = m.G1
	n = 0
	if base.B2i32(P == n)|base.B2i32(f == n) != 0 {
		goto j
	}
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	d = c
m:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	q = d
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + t
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + t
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
	f = H
	goto e
f:
	J = m.G0
	j = 16
	g = J - j
	m.G0 = g
	m.StepsLeft = b - 1
	k = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	K = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.StepsLeft = b - 1
	L = Fn10781(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + j
	l = base.B2i32(L != 0)
	goto g
h:
	if l != 0 {
		d = e
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	c = O
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25244139, o)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		r = c
		s = o
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = 0
	m.StepsLeft = b - 1
	T = Fn4969(m, d, h, h, h, 2, 27747612)
	a = m.M
	b = m.StepsLeft
	p = 1
	U = m.G1
	if U == p {
		r = d
		s = p
		goto a
	}
	q = T
	goto o
p:
	m.StepsLeft = b
	return q
}
func Fn4920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var f, J, K, i, g, j, L, N, k, O, P, c, Q, l, n, R int32
	var S, d, T, o, p, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, u, ac, ad, ae, af, ag int32
	h = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = h
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	k = h
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	c = e
i:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto j
	}
k:
	S = m.G1
	if S == 0 {
		goto l
	}
	d = c
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	r = d
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + u
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + u
	m.StepsLeft = b
	return 0
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	f = I
	goto e
f:
	K = m.G0
	i = 16
	g = K - i
	m.G0 = g
	m.StepsLeft = b - 1
	j = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	L = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	N = Fn10781(m, L)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	k = base.B2i32(N != 0)
	goto g
h:
	if k != 0 {
		d = e
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	c = P
	goto i
j:
	n = 0
	m.StepsLeft = b - 1
	Fn5036(m, c, 25244095, n)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		s = c
		t = n
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = 0
	p = 2
	m.StepsLeft = b - 1
	U = Fn4969(m, d, o, o, p, p, 27747672)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = d
		t = q
		goto a
	}
	r = U
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4927(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ap, aq, ar, as, at, I, au, av, l, n, aw, ax, ay, az, aA int32
	var aB, aC, o, aD, J, y, aE, aF, aG, aH, aI, aJ, aK, K, aL, aM int32
	var aN, aO, aP, aQ, aR, L, aS, aT, z, N, aU, aV, A, O, aW, P int32
	var aX, Q, R, aY, aZ, a0, a1, a2, a3, a4, a5, S, a6, a7, a8, a9 int32
	var ba, bb, bc, T, bd, be, bf, bg, bh, bi, bj, U, bk, bl, bm, bn int32
	var bo, bp, bq, V, br, bs, p, bt, W, X, bu, bv, Y, bw, bx, by int32
	var bz, bA, bB, Z, bC, bD, bE, bF, bG, aa, ab, bH, B, bI, q, bJ int32
	var bK, bL, bM, bN, r, bO, bP, bQ, bR, c, d, ac, g, bS, bT, bU int32
	var bV, bW, bX, bY, h, bZ, e, b0, b1, ad, ae, af, i, f, b2, C int32
	var ag, b3, ah, b4, b5, b6, ai, b7, D, s, b8, b9, aj, ca, cb, j int32
	var k, cc, cd, ce, ak, al, cf, cg, E, ch, ci, cj, t, u, v, w int32
	var ck, cl, cm, cn, co, cp, x, cq, cr, cs, am, ct, an, cu, F, G int32
	var cv, cw, cx, cy, cz, cA, ao, cB, cC, cD int32
	H = 0
	ap = m.G1
	if ap == 2 {
		goto h
	}
	l = l0
	n = H
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	o = H
k:
	aD = m.G1
	J = 0
	if base.B2i32(aD == J)|base.B2i32(o == J) != 0 {
		goto l
	}
m:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	B = n
o:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(o == 2) != 0 {
		goto p
	}
	an = l
q:
	cu = m.G1
	if cu == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	av = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l = au
	n = av
	goto i
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = l
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = F
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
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
	o = aC
	goto k
l:
	y = 0
	aE = m.G1
	if aE == 2 {
		goto s
	}
	K = y
t:
	aL = m.G1
	if aL == 2 {
		goto u
	}
	L = y
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
	A = K
	O = y
x:
	aW = m.G1
	if O != 0 {
		goto y
	}
	P = 1
z:
	if P != 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
e:
	bb = m.G1
	if bb == 1 {
		F = n
		G = 0
		goto b
	}
	goto m
s:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	K = aK
	goto t
D:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + S
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = A
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + S
	goto e
u:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	L = aR
	goto v
w:
	aT = m.G0
	z = aT - 16
	m.G0 = z
	m.StepsLeft = b - 1
	N = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	aU = *(*int32)(unsafe.Add(a, uint32(N+8)))
	m.StepsLeft = b - 1
	aV = Fn10781(m, aU)
	a = m.M
	b = m.StepsLeft
	A = z
	O = aV
	goto x
y:
	P = aW
	goto z
A:
	aX = m.G1
	Q = 0
	if base.B2i32(aX == Q)|base.B2i32(L == Q) != 0 {
		goto E
	}
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	goto B
E:
	R = 0
	m.StepsLeft = b - 1
	Fn10821(m, 25235144, 2, R)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto D
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = A + 16
	goto e
n:
	T = 0
	bd = m.G1
	if bd == 2 {
		goto H
	}
	U = T
I:
	bk = m.G1
	if bk == 2 {
		goto J
	}
	V = T
K:
	br = m.G1
	if br == 0 {
		goto L
	}
	p = U
M:
	bt = m.G1
	W = 0
	if base.B2i32(bt == W)|base.B2i32(V == W) != 0 {
		goto N
	}
	Y = p
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = 1
	bH = m.G1
	if bH == ab {
		F = n
		G = ab
		goto b
	}
	B = aa
	goto o
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	U = bj
	goto I
Q:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = X
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Z
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = p
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + Z
	aa = 0
	goto f
J:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	V = bq
	goto K
L:
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	p = bs
	goto M
N:
	X = 0
	m.StepsLeft = b - 1
	bu = Fn8053(m, p, X)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto Q
	}
	Y = bu
	goto O
P:
	aa = Y
	goto f
p:
	q = 0
	bJ = m.G1
	if bJ == 2 {
		goto R
	}
	c = l
	d = B
	ac = q
	g = q
S:
	bS = m.G1
	if bS == 2 {
		goto T
	}
	h = q
U:
	bZ = m.G1
	if bZ != 0 {
		goto V
	}
	e = base.B2i32(c == 0)
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	af = q
	i = e
	f = g
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
aa:
	b3 = m.G1
	ah = 0
	if base.B2i32(b3 == ah)|base.B2i32(h == ah) != 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
ae:
	b6 = m.G1
	if b6 == 0 {
		goto af
	}
	s = i
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(h == 1) != 0 {
		goto aj
	}
c:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	j = s
	k = f
d:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto al
	}
am:
	ce = m.G1
	if ce == 0 {
		goto an
	}
	ak = j
	al = k
ao:
	cf = m.G1
	if cf == 0 {
		goto ap
	}
	E = c
aq:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 3) != 0 {
		goto ar
	}
as:
	cj = m.G1
	if cj == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ct = m.G1
	if ct == 1 {
		F = B
		G = 2
		goto b
	}
	an = am
	goto q
R:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = bO
	d = bP
	ac = bQ
	g = bR
	goto S
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = w
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	am = 0
	goto g
T:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	h = bY
	goto U
V:
	e = ac
	goto W
X:
	if e != 0 {
		j = e
		k = g
		goto d
	}
	if c&3 != 0 {
		j = e
		k = g
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 12 {
		j = e
		k = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	af = ae
	i = ae
	f = ad
	goto Y
Z:
	C = af
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27747684 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ag != 0 {
		C = ag
		goto au
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5076(m, i, 27747684)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		t = c
		u = i
		v = f
		w = 0
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ai = c + 20
	if f&1 == 0 {
		goto av
	}
	D = ai
aw:
	if D == 0 {
		ak = i
		al = f
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	s = base.B2i32(d == 0)
	goto ag
av:
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	D = b7
	goto aw
ah:
	if s != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	aj = 1
	ca = m.G1
	if ca == aj {
		t = c
		u = s
		v = f
		w = aj
		goto a
	}
	goto c
ak:
	am = c
	goto g
al:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25218998)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		t = c
		u = j
		v = k
		w = 2
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cg = *(*int32)(unsafe.Add(a, _consts[46]))
	E = cg
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25218986, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		t = E
		u = ak
		v = al
		w = 3
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return an
}
func Fn4930(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, C, D, j, E, F, c, k, G, H, I, J, K int32
	var L, N, f, O, P, g, Q, l, R, S, T, U, V, n, W, X int32
	var d, h, Y, Z, aa, ab, ac, ad, ae, af, o, p, ag, ah, q, ai int32
	var aj, ak, al, am, an, ao, r, ap, aq, ar, s, as, e, at, t, au int32
	var u, av, v, aw, w, x, ax, ay, az, aA, aB, aC, y, aD, aE, aF int32
	i = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	k = i
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	f = i
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	g = k
h:
	Q = m.G1
	l = 0
	if base.B2i32(Q == l)|base.B2i32(f == l) != 0 {
		goto i
	}
	e = c
j:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
	v = e
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = E
	k = F
	goto d
a:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	m.StepsLeft = b
	return 0
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	f = N
	goto f
g:
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	g = P
	goto h
i:
	R = m.G1
	if R == 2 {
		goto n
	}
	d = c
	h = g
o:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto p
	}
	o = 0
q:
	if base.B2i32(Y == 0)|base.B2i32(o == 0) != 0 {
		goto r
	}
	q = d
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	as = m.G1
	if as == 1 {
		w = c
		x = 0
		goto a
	}
	e = s
	goto j
n:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = W
	h = X
	goto o
u:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = p
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 8
	s = 0
	goto b
p:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = af
	goto q
r:
	p = 0
	m.StepsLeft = b - 1
	ag = Fn8081(m, d, h, p)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto u
	}
	q = ag
	goto s
t:
	s = q
	goto b
k:
	t = 0
	m.StepsLeft = b - 1
	au = Fn10834(m, e, 3425, t, t)
	a = m.M
	b = m.StepsLeft
	u = 1
	av = m.G1
	if av == u {
		w = e
		x = u
		goto a
	}
	v = au
	goto l
m:
	m.StepsLeft = b
	return v
}
func Fn4986(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, l, v, w, c, f, x, y, z, A, B int32
	var C, D, d, E, n, F, G, e, H, o, I, J, g, K, L, h int32
	var i, j, N, O, P, Q, R, S, p, T, U, V int32
	k = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	c = l0
	f = k
d:
	x = m.G1
	if x == 2 {
		goto e
	}
	d = k
f:
	E = m.G1
	n = 0
	if base.B2i32(E == n)|base.B2i32(d == n) != 0 {
		goto g
	}
h:
	G = m.G1
	if G != 0 {
		goto i
	}
	e = c + 4
j:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	g = c + 8
n:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(d == 2) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = v
	f = w
	goto d
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = D
	goto f
g:
	m.StepsLeft = b - 1
	Fn5676(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = c
		i = f
		j = 0
		goto a
	}
	goto h
i:
	e = f
	goto j
k:
	m.StepsLeft = b - 1
	Fn5676(m, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	I = m.G1
	if I == o {
		h = c
		i = e
		j = o
		goto a
	}
	goto l
m:
	g = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn5676(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		h = g
		i = e
		j = 2
		goto a
	}
	goto b
	goto b
}
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, c, t, u, v, w, j, d, g, h, x, y int32
	var z, A, B, C, D, k, E, F, G, e, i, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	o = m.G1
	if o == 2 {
		goto a
	}
	j = l0
	d = l1
	g = l2
	h = l3
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	e = j
	i = d
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = e
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = t
	d = u
	g = v
	h = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = F
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn5001(m, e, i, g, h)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	n = I
	goto h
i:
	m.StepsLeft = b
	return n
}
func Fn5027(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, l, v, w, c, f, x, y, z, A, B int32
	var C, D, d, E, n, F, G, e, H, o, I, J, g, K, L, h int32
	var i, j, N, O, P, Q, R, S, p, T, U, V int32
	k = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	c = l0
	f = k
d:
	x = m.G1
	if x == 2 {
		goto e
	}
	d = k
f:
	E = m.G1
	n = 0
	if base.B2i32(E == n)|base.B2i32(d == n) != 0 {
		goto g
	}
h:
	G = m.G1
	if G != 0 {
		goto i
	}
	e = c + 4
j:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	g = c + 8
n:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(d == 2) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = v
	f = w
	goto d
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = D
	goto f
g:
	m.StepsLeft = b - 1
	Fn5676(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = c
		i = f
		j = 0
		goto a
	}
	goto h
i:
	e = f
	goto j
k:
	m.StepsLeft = b - 1
	Fn5676(m, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	I = m.G1
	if I == o {
		h = c
		i = e
		j = o
		goto a
	}
	goto l
m:
	g = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn5676(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		h = g
		i = e
		j = 2
		goto a
	}
	goto b
	goto b
}
func Fn5089(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, av, aw, ax, ay, az, R, aA, aB, p, G, aC, aD, aE, aF, aG int32
	var aH, aI, H, aJ, S, aK, aL, aM, aN, aO, T, aP, aQ, q, I, aR int32
	var aS, aT, aU, aV, aW, aX, aY, U, aZ, a0, V, a1, a2, a3, a4, a5 int32
	var a6, a7, W, a8, a9, ba, X, bb, d, bc, bd, be, J, Y, Z, K int32
	var bf, aa, bg, r, bh, bi, bj, bk, bl, s, bm, bn, bo, bp, c, g int32
	var ab, h, bq, br, bs, bt, bu, bv, bw, i, bx, f, by, bz, ac, ad int32
	var L, t, u, bA, v, N, O, bB, ae, bC, bD, af, bE, ag, bF, P int32
	var ah, bG, j, k, l, bH, ai, bI, bJ, aj, bK, e, bL, bM, bN, bO int32
	var ak, bP, al, am, w, n, bQ, o, x, y, z, bR, bS, bT, A, B int32
	var C, D, E, bU, bV, bW, bX, bY, bZ, F, b0, b1, b2, an, ao, b3 int32
	var ap, aq, b4, ar, as, at, b5, b6, b7, b8, b9, ca, au, cb, cc, cd int32
	Q = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	p = l0
	G = Q
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	H = Q
k:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(H == S) != 0 {
		goto l
	}
	d = p
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	K = G
o:
	bf = m.G1
	aa = 0
	if K&base.B2i32(bf == aa) == aa {
		goto p
	}
	aq = d
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p = aA
	G = aB
	goto i
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = at
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	m.StepsLeft = b
	return 0
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	H = aI
	goto k
l:
	aK = m.G1
	if aK == 2 {
		goto s
	}
	q = p
	I = 3537
t:
	aR = m.G1
	aS = m.G1
	if aS == 2 {
		goto u
	}
	U = 0
v:
	if base.B2i32(aR == 0)|base.B2i32(U == 0) != 0 {
		goto w
	}
	V = q
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = m.G1
	if bb == 1 {
		ar = p
		as = G
		at = 0
		goto e
	}
	d = X
	goto m
s:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	q = aP
	I = aQ
	goto t
z:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	X = 0
	goto f
u:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	U = aY
	goto v
w:
	m.StepsLeft = b - 1
	aZ = Fn10642(m, q, I, 2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto z
	}
	V = aZ
	goto x
y:
	X = V
	goto f
n:
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&31 != 12 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	J = be & -2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27872072 {
		Z = 1
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if Y != 0 {
		J = Y
		goto A
	}
b:
	Z = 0
B:
	K = base.B2i32(Z == 0)
	goto o
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(H == 1) != 0 {
		goto C
	}
	ap = d
D:
	aq = ap
	goto q
C:
	r = 0
	bh = m.G1
	if bh == 2 {
		goto E
	}
	c = d
	g = r
	ab = r
	h = r
F:
	bq = m.G1
	if bq == 2 {
		goto G
	}
	i = r
H:
	bx = m.G1
	if bx != 0 {
		goto I
	}
	f = base.B2i32(c == 0)
J:
	by = m.G1
	if by == 0 {
		goto K
	}
	L = g
	t = f
	u = h
L:
	bA = m.G1
	if bA == 0 {
		goto M
	}
	O = L
N:
	bB = m.G1
	ae = 0
	if base.B2i32(bB == ae)|base.B2i32(i == ae) != 0 {
		goto O
	}
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	af = O
R:
	bE = m.G1
	if bE == 0 {
		goto S
	}
	j = af
	k = t
	l = u
T:
	bH = m.G1
	if j != 0 {
		goto U
	}
	ai = 1
V:
	if ai == 0 {
		w = c
		n = j
		goto c
	}
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 1) != 0 {
		goto W
	}
	e = j
X:
	bL = m.G1
	if bL == 0 {
		goto Y
	}
Z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 2) != 0 {
		goto aa
	}
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	al = c
	am = e
ad:
	w = al
	n = am
c:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
	o = w
	x = n
	y = k
	z = l
d:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 3) != 0 {
		goto af
	}
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ao = 1
	b3 = m.G1
	if b3 == ao {
		ar = d
		as = K
		at = ao
		goto e
	}
	ap = an
	goto D
E:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bm
	g = bp
	ab = bn
	h = bo
	goto F
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = E
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	an = 0
	goto g
G:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto H
I:
	f = ab
	goto J
K:
	if f != 0 {
		o = c
		x = g
		y = f
		z = h
		goto d
	}
	if c&3 != 0 {
		o = c
		x = g
		y = f
		z = h
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&31 != 12 {
		o = c
		x = g
		y = f
		z = h
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	L = ad
	t = ad
	u = ac
	goto L
M:
	v = L
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27872072 {
		af = v
		goto R
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if N != 0 {
		v = N
		goto ai
	}
	O = N
	goto N
O:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27872072)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		A = c
		B = O
		C = t
		D = u
		E = 0
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ag = c + 20
	if u&1 == 0 {
		goto aj
	}
	P = ag
ak:
	ah = P + 4
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = bG
	k = P
	l = ah
	goto T
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	P = bF
	goto ak
U:
	ai = bH
	goto V
W:
	m.StepsLeft = b - 1
	bJ = Fn11389(m, c)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bK = m.G1
	if bK == aj {
		A = c
		B = j
		C = k
		D = l
		E = aj
		goto a
	}
	e = bJ
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if e == 0 {
		w = c
		n = e
		goto c
	}
	if e&3 != 0 {
		w = c
		n = e
		goto c
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5606(m, c, e)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		A = c
		B = e
		C = k
		D = l
		E = 2
		goto a
	}
	goto ab
ac:
	ak = k + 4
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ak
	am = bP
	goto ad
ae:
	an = n
	goto g
af:
	m.StepsLeft = b - 1
	Fn5077(m, o, 25280440)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		A = o
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return aq
}
func Fn5183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, c, s, t, u, v, w, x, y, d int32
	var z, e, A, f, B, g, C, D, E, h, F, G, i, H, I, J int32
	var K, L, j, N, O, P, Q, R int32
	k = m.G1
	if k == 2 {
		goto c
	}
	c = l0
d:
	s = m.G1
	if s == 2 {
		goto e
	}
	d = 0
f:
	z = m.G1
	if z != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	A = m.G1
	if A == 0 {
		goto i
	}
j:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(d == g) != 0 {
		goto k
	}
a:
	D = m.G1
	if D == 0 {
		goto l
	}
m:
	E = m.G1
	if base.B2i32(E == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
o:
	G = m.G1
	if G == 0 {
		goto p
	}
	m.StepsLeft = b
	return
c:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = r
	goto d
b:
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(J))) = L + j
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + j
	m.StepsLeft = b
	return
e:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	d = y
	goto f
g:
	e = l1
	goto h
i:
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&2048 != 0 {
		goto m
	}
	if f&16415 != 16389 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.G1
	if C == 1 {
		i = 0
		goto b
	}
	goto a
l:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	h = 1
	F = m.G1
	if F == h {
		i = h
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5189(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, l, v, w, c, f, x, y, z, A, B int32
	var C, D, d, E, n, F, G, e, H, o, I, J, g, K, L, h int32
	var i, j, N, O, P, Q, R, S, p, T, U, V int32
	k = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	c = l0
	f = k
d:
	x = m.G1
	if x == 2 {
		goto e
	}
	d = k
f:
	E = m.G1
	n = 0
	if base.B2i32(E == n)|base.B2i32(d == n) != 0 {
		goto g
	}
h:
	G = m.G1
	if G != 0 {
		goto i
	}
	e = c + 4
j:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	g = c + 8
n:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(d == 2) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = v
	f = w
	goto d
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return
e:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = D
	goto f
g:
	m.StepsLeft = b - 1
	Fn5676(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = c
		i = f
		j = 0
		goto a
	}
	goto h
i:
	e = f
	goto j
k:
	m.StepsLeft = b - 1
	Fn5676(m, e)
	a = m.M
	b = m.StepsLeft
	o = 1
	I = m.G1
	if I == o {
		h = c
		i = e
		j = o
		goto a
	}
	goto l
m:
	g = c
	goto n
o:
	m.StepsLeft = b - 1
	Fn5676(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		h = g
		i = e
		j = 2
		goto a
	}
	goto b
	goto b
}
func Fn5196(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, O, P, Q, R, S, h, T, U, V, d, u, v, W, X, Y int32
	var Z, aa, ab, ac, w, ad, ae, af, ag, i, e, ah, x, y, z, f int32
	var ai, aj, ak, al, am, j, an, ao, ap, k, A, l, aq, ar, as, at int32
	var au, av, aw, n, ax, ay, B, c, C, az, D, o, p, aA, q, aB int32
	var E, aC, aD, r, aE, F, aF, G, aG, aH, H, I, aI, aJ, aK, aL int32
	var aM, aN, s, aO, aP, aQ, J, aR, K, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, t, a0, a1, a2 int32
	var L, N int64
	g = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	d = l0
	u = g
	v = g
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	w = g
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	i = u
	e = v
i:
	ah = m.G1
	x = 0
	if base.B2i32(ah == x)|base.B2i32(w == x) != 0 {
		goto j
	}
	K = e
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = T
	u = V
	v = U
	goto e
m:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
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
	w = ac
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, _consts[49]))
	if ae == d {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	i = ag
	e = af
	goto i
j:
	y = 12
	z = 8
	f = 0
	ai = m.G1
	if ai == 2 {
		goto n
	}
	k = i
	A = f
	l = f
o:
	aq = m.G1
	if aq == 2 {
		goto p
	}
	n = f
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	c = A
	C = f
	N = 0
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	q = l
u:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(n == E) != 0 {
		goto v
	}
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	r = q
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	F = r
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = m.G1
	if aR == 1 {
		goto m
	}
	K = J
	goto k
n:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = an
	A = ao
	l = ap
	goto o
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	J = 0
	goto b
p:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto q
r:
	ay = m.G0
	B = ay - 16
	m.G0 = B
	L = base.I64_extend_i32_u(y) * base.I64_extend_i32_u(e)
	c = B
	C = base.I32_wrap_i64(int64(uint64(L) >> 32))
	N = L
	goto s
t:
	if C == 0 {
		goto E
	}
	p = l
F:
	m.StepsLeft = b - 1
	aA = Fn5585(m)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		F = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	q = p
	goto u
E:
	D = base.I32_wrap_i64(N)
	o = D + z
	if uint32(D) <= uint32(o) {
		r = o
		goto y
	}
	p = o
	goto F
v:
	m.StepsLeft = b - 1
	Fn5586(m, k, 25172830, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		H = q
		I = 0
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = c + 16
	J = r
	goto b
B:
	m.StepsLeft = b - 1
	Fn5587(m)
	a = m.M
	b = m.StepsLeft
	G = 1
	aG = m.G1
	if aG == G {
		H = F
		I = G
		goto c
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if K != aT {
		goto G
	}
	m.StepsLeft = b - 1
	Fn12692(m, d-24)
	a = m.M
	b = m.StepsLeft
H:
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	goto H
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, p, q, r, s, b, t, u, v, w, x, y, z, e, f, g int32
	var h, i, j, k, A, B, C, D, E, F, G, H, l, n, I, J int32
	var K, L, N, O, P, c, Q, R, S int32
	o = m.G1
	if o == 2 {
		goto b
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
	k = l6
c:
	A = m.G1
	B = m.G1
	if B == 2 {
		goto d
	}
	l = 0
e:
	if base.B2i32(A == 0)|base.B2i32(l == 0) != 0 {
		goto f
	}
a:
	m.StepsLeft = d
	return
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 28
	s = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	k = z
	goto c
g:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 28
	m.StepsLeft = d
	return
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto e
f:
	n = 0
	m.StepsLeft = d - 1
	Fn5201(m, e, f, g, h, i, j, k, n)
	a = m.M
	d = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto g
	}
	goto a
	goto a
}
func Fn5205(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, f, t, u, v, c, d, j, w, x, y int32
	var z, A, B, C, k, D, E, e, g, F, l, n, G, H, I, J int32
	var K, L, N, O, h, P, Q, R int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	c = l0
	d = l1
	j = i
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = i
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	g = j
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = t
	d = u
	j = v
	goto b
k:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 12
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
	goto d
e:
	E = m.G0
	e = E - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	g = e
	goto f
g:
	n = 0
	m.StepsLeft = b - 1
	Fn5206(m, c, d, 2, n)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto k
	}
	goto h
i:
	m.G0 = g + 16
	goto j
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, s, N, O, j, t, P, Q, R, S, T, U int32
	var V, k, W, X, l, c, n, Y, Z, u, v, e, o, aa, ab, w int32
	var ac, ad, p, f, ae, x, d, y, g, af, z, h, q, A, ag, ah int32
	var i, ai, B, C, aj, ak, r, al, D, am, E, F, an, ao, ap, aq int32
	var ar, as, G, at, au, av int32
	H = m.G1
	if H == 2 {
		goto g
	}
	j = l0
	t = l1
h:
	P = m.G1
	if P == 2 {
		goto i
	}
	k = 0
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	q = t
	A = l2
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	i = j
n:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(k == B) != 0 {
		goto o
	}
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	r = i
r:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
c:
	m.StepsLeft = b
	return
g:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = N
	t = O
	goto h
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = q
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	m.StepsLeft = b
	return
i:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = V
	goto j
k:
	X = m.G0
	l = X - 16
	m.G0 = l
	m.StepsLeft = b - 1
	c = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	n = 2
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = Y + Z<<(uint(n)%32)
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(v) < uint32(u) {
		goto t
	}
u:
	d = 0
a:
	if d != 0 {
		goto v
	}
	y = c + 76
w:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		h = n
		goto e
	}
	if g&3 != 0 {
		h = n
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af&31 != 1 {
		goto x
	}
	z = g
y:
	h = z
e:
	m.G0 = l + 16
	q = h
	A = base.B2i32(h != 2)
	goto l
t:
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa&128 != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab+w)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+84))))
	switch ad&31 - w {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
b:
	x = e + 28
	if uint32(x) < uint32(u) {
		e = x
		goto z
	}
	goto u
B:
	p = o - 12
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae&31 == 26 {
		goto b
	}
	d = p
	goto a
A:
	d = o - 12
	goto a
f:
	if f&1 == 0 {
		d = p
		goto a
	}
	goto b
v:
	y = d
	goto w
x:
	z = 2
	goto y
m:
	if A != 0 {
		r = j
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, _consts[46]))
	i = ah
	goto n
o:
	C = 0
	m.StepsLeft = b - 1
	Fn5036(m, i, 25184806, C)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		E = i
		F = C
		goto d
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn5240(m, q, r)
	a = m.M
	b = m.StepsLeft
	D = 1
	am = m.G1
	if am == D {
		E = r
		F = D
		goto d
	}
	goto c
	goto c
}
func Fn5329(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ac, ad, ae, af, ag, E, ah, ai, q, F, aj, ak, al, am, an int32
	var ao, ap, r, aq, ar, G, s, H, as, at, t, I, au, J, u, av int32
	var K, c, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, L, N, O int32
	var v, h, aG, aH, aI, aJ, aK, aL, aM, i, aN, aO, P, aP, aQ, e int32
	var j, k, aR, Q, aS, R, aT, aU, w, aV, l, aW, S, n, aX, aY int32
	var T, aZ, f, a0, U, V, x, y, a1, a2, a3, W, a4, X, a5, z int32
	var A, B, C, a6, a7, a8, a9, ba, bb, g, bc, bd, be, Y, bf, o int32
	var bg, D, bh, bi, bj, Z, aa, bk, bl, bm, bn, bo, bp, ab, bq, br int32
	var bs int32
	_ = bh
	p = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	q = l0
	F = p
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	r = p
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	t = F
	I = p
i:
	au = m.G1
	if I != 0 {
		goto j
	}
	J = 1
k:
	u = 0
	av = m.G1
	if base.B2i32(av == u)|base.B2i32(r == u) != 0 {
		goto l
	}
	K = u
m:
	if K != 0 {
		goto n
	}
	o = t
o:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = ah
	F = ai
	goto e
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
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
	r = ap
	goto g
h:
	ar = m.G0
	G = 16
	s = ar - G
	m.G0 = s
	m.StepsLeft = b - 1
	H = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = H
	as = *(*int32)(unsafe.Add(a, uint32(H+8)))
	m.StepsLeft = b - 1
	at = Fn10781(m, as)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + G
	t = 2
	I = base.B2i32(at != 0)
	goto i
j:
	J = au
	goto k
l:
	K = J
	goto m
n:
	c = 0
	aw = m.G1
	if aw == 2 {
		goto s
	}
	L = c
	N = c
	O = c
	v = c
	h = c
t:
	aG = m.G1
	if aG == 2 {
		goto u
	}
	i = c
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	e = L
	j = N
	k = O
x:
	aR = m.G1
	if j != 0 {
		goto y
	}
	Q = 1
z:
	if Q != 0 {
		goto A
	}
	l = e
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
	n = j
D:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	f = l
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	x = n
	y = h
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	W = v
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
L:
	X = f
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bf = m.G1
	if bf == 1 {
		Z = t
		aa = 0
		goto b
	}
	o = Y
	goto o
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = aB
	N = aF
	O = aC
	v = aE
	h = aD
	goto t
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	Y = 0
	goto c
u:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	i = aM
	goto v
w:
	aO = m.G0
	P = aO - 16
	m.G0 = P
	aP = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	aQ = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	e = aP
	j = base.B2i32(aQ == 0)
	k = P
	goto x
y:
	Q = aR
	goto z
A:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(i == R) != 0 {
		goto O
	}
	w = e
P:
	aV = m.G1
	if aV == 0 {
		X = w
		goto M
	}
	l = w
	goto B
O:
	m.StepsLeft = b - 1
	aT = Fn5602(m, e, 8199, 24)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = e
		A = j
		B = h
		C = 0
		goto a
	}
	w = aT
	goto P
C:
	m.StepsLeft = b - 1
	S = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	n = S
	goto D
E:
	m.StepsLeft = b - 1
	aY = Fn5601(m, n, l, 7, 24)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		z = l
		A = n
		B = h
		C = T
		goto a
	}
	f = aY
	goto F
G:
	U = f + 20
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = f + 12
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	x = U
	y = V
	goto H
I:
	m.StepsLeft = b - 1
	a2 = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		z = f
		A = x
		B = y
		C = 2
		goto a
	}
	W = a2
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	goto L
N:
	m.G0 = k + 16
	Y = X
	goto c
p:
	D = 1
	m.StepsLeft = b - 1
	bh = Fn5348(m, q, 2635, o, D)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == D {
		Z = o
		aa = D
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return o
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, d, e, g, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, f, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	e = l1
	g = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = e
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	e = v
	g = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = H
	i = G
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn5354(m, d, g, i, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o ^ 1
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, e, s, t, u, f, c, j, v, w, x, y int32
	var z, A, B, k, C, D, g, h, d, E, l, F, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	_ = F
	n = m.G1
	if n == 2 {
		goto a
	}
	f = l0
	c = l1
	j = l2
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	k = 0
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	h = f
	d = j
f:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 12
	r = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = s
	c = t
	j = u
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = B
	goto d
e:
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	h = g + 12
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn5252(m, 2650, c, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, L, N, O, P, f, Q, R, S, T, c, k, l, u, U int32
	var V, W, X, Y, Z, aa, n, ab, ac, g, ad, h, ae, v, i, af int32
	var o, d, w, x, y, z, p, A, B, C, q, D, E, ag, e, F int32
	var r, ah, G, ai, aj, s, ak, al, H, am, I, J, an, ao, ap, aq int32
	var ar, as, j, at, au, av int32
	_ = al
	t = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	c = l0
	k = l1
	l = l2
	u = t
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	n = t
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	r = u
j:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(n == G) != 0 {
		goto k
	}
	s = c
l:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = Q
	k = T
	l = R
	u = S
	goto f
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	n = aa
	goto h
i:
	if c&3 == 0 {
		d = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 0 {
		goto n
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ad == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 0 {
		e = h
		goto b
	}
	v = 3
	i = c + v
	if i&v == 0 {
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		e = i
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		e = o
		goto b
	}
	d = o
a:
	w = d - 5
	x = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto o
	}
	C = z
	q = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ag != 0 {
		C = E
		q = q + D
		goto p
	}
	e = E
b:
	F = e - c
q:
	r = F
	goto j
n:
	F = 0
	goto q
k:
	m.StepsLeft = b - 1
	ai = Fn9520(m, c, r, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		I = c
		J = 0
		goto d
	}
	s = ai
	goto l
m:
	m.StepsLeft = b - 1
	al = Fn3984(m, k, s)
	a = m.M
	b = m.StepsLeft
	H = 1
	am = m.G1
	if am == H {
		I = s
		J = H
		goto d
	}
	goto c
	goto c
}
func Fn5429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, z, f, g, h, d int32
	var k, A, B, C, D, E, F, G, l, H, I, n, i, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, e, U, V, W int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	d = l3
	k = j
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = j
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = k
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	p = f
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 20
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = v
	g = w
	h = x
	d = y
	k = z
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 20
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	if d == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+68)))
	n = I & 16777215
l:
	i = base.B2i32(2 < uint32(n))
	goto f
k:
	n = 0
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn5430(m, f, g, h, i, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn5457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, u, v, w, e, x, y, z, i, d, j, A, B, C int32
	var D, E, F, G, k, H, I, l, c, f, J, n, K, L, o, N int32
	var p, O, q, r, P, Q, R, S, T, U, g, V, W, X int32
	h = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	i = l0
	d = l1
	j = h
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	k = h
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	c = i
	f = j
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	o = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = x
	d = y
	j = z
	goto b
j:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	I = m.G0
	l = I - 144
	m.G0 = l
	c = l
	f = 0
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn5404(m, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	o = K
	goto h
i:
	if 0 <= o {
		goto k
	}
	r = f
l:
	m.G0 = c + 144
	m.StepsLeft = b
	return r
k:
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if O == p {
		goto m
	}
	q = p
n:
	r = q
	goto l
m:
	q = 6
	goto n
}
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, f, s, t, g, d, u, v, w, x, y, z int32
	var A, h, B, C, i, D, c, j, E, F, e, G, k, H, I, J int32
	var K, L, N, O, P, Q, l, R, S, T int32
	n = m.G1
	if n == 2 {
		goto a
	}
	g = l0
	d = l1
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	h = 0
d:
	B = m.G1
	if B == 0 {
		goto e
	}
	c = g
	j = l2
f:
	E = m.G1
	if E == 0 {
		goto g
	}
	e = d
h:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(h == k) != 0 {
		goto i
	}
j:
	I = m.G1
	if I == 0 {
		goto k
	}
l:
	J = m.G1
	if J == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = s
	d = t
	goto b
o:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto d
e:
	C = m.G0
	i = C - 16
	m.G0 = i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	c = i
	j = base.B2i32(D != 1)
	goto f
g:
	if j != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	e = F
	goto h
i:
	m.StepsLeft = b - 1
	Fn5036(m, e, 25387055, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto o
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c + 16
	goto n
}
func Fn5712(m *base.Module, l0 int32) {
	a := m.M
	var p, d, q, r, b, s, f, c, g, h, i, j, t, u, k, e int32
	var v, l, n, o int32
	var w int64
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[18]))
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	} else {
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	w = *(*int64)(unsafe.Add(a, uint32(b+8)))
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f = base.I32_wrap_i64(int64(uint64(w*base.I64_extend_i32_u(l0-s)) >> 48))
	c = int32(1) << (uint(f) % 32)
	g = b + int32(uint32(f)>>5)<<2
	h = g + 1340
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if c&i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(c) | int64(i))
		j = b + 28
		t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		u = t | 16
		*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
		k = *(*int32)(unsafe.Add(a, uint32(b+36)))
		e = k + 512
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
		l = g + 1596
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if n&c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = n & int32(int64(c)^int64(int32(-1)))
			o = *(*int32)(unsafe.Add(a, uint32(e)))
			if o == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k+512))) = o - 1
			}
		}
	}
	m.G0 = d + 16
	return
}
func Fn5742(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, g int32
	var L, N, O, n, o, P, Q, R, S, T, d, U, V, W, X, e int32
	var h, i, j, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag, ah, r int32
	var ai, aj, ak, al, am, an, ao, f, ap, aq, ar, s, as, k, at, au int32
	var l, av, t, aw, ax, u, v, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	g = 0
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	k = c
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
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
	g = K
	goto g
h:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if N == 0 {
		goto a
	}
	goto i
j:
	o = 0
	P = m.G1
	if P == 2 {
		goto q
	}
	e = c
	h = 2813
	i = 2814
	j = o
r:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto s
	}
	p = o
t:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto u
	}
	r = e
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G1
	if as == 1 {
		u = c
		v = 0
		goto b
	}
	k = s
	goto k
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	h = V
	i = W
	j = X
	goto r
x:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	s = 0
	goto c
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto t
u:
	q = 1
	m.StepsLeft = b - 1
	ag = Fn9403(m, e, h, i, j, q)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		goto x
	}
	r = ag
	goto v
w:
	s = r
	goto c
l:
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[9]))
	l = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25231493, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		u = l
		v = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5747(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, D, c, E, F, G, H, I, J, K, g int32
	var L, N, O, n, o, P, Q, R, S, T, d, U, V, W, X, e int32
	var h, i, j, Y, Z, aa, ab, ac, ad, ae, af, p, q, ag, ah, r int32
	var ai, aj, ak, al, am, an, ao, f, ap, aq, ar, s, as, k, at, au int32
	var l, av, t, aw, ax, u, v, ay, az, aA, aB, aC, w, aD, aE, aF int32
	var aG, aH int32
	x = m.G1
	if x == 2 {
		goto d
	}
	c = l0
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	g = 0
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	k = c
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	l = k
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	c = D
	goto e
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + w
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + w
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
	g = K
	goto g
h:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if N == 0 {
		goto a
	}
	goto i
j:
	o = 0
	P = m.G1
	if P == 2 {
		goto q
	}
	e = c
	h = 2815
	i = 2816
	j = o
r:
	Y = m.G1
	Z = m.G1
	if Z == 2 {
		goto s
	}
	p = o
t:
	if base.B2i32(Y == 0)|base.B2i32(p == 0) != 0 {
		goto u
	}
	r = e
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = m.G1
	if as == 1 {
		u = c
		v = 0
		goto b
	}
	k = s
	goto k
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = U
	h = V
	i = W
	j = X
	goto r
x:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	s = 0
	goto c
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = af
	goto t
u:
	q = 1
	m.StepsLeft = b - 1
	ag = Fn9403(m, e, h, i, j, q)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		goto x
	}
	r = ag
	goto v
w:
	s = r
	goto c
l:
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[9]))
	l = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25231493, 0)
	a = m.M
	b = m.StepsLeft
	t = 1
	aw = m.G1
	if aw == t {
		u = l
		v = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5787(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, h, z, A, c, i, B, C, D, E, F int32
	var G, H, j, I, J, k, d, l, K, L, n, N, O, P, Q, R int32
	var o, S, T, g, e, U, V, W, X, Y, Z, aa, p, ab, ac, q int32
	var ad, r, ae, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, t, az, aA, aB int32
	f = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	i = f
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	j = f
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	d = i
	l = f
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(j == n) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = z
	i = A
	goto b
n:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	j = H
	goto d
e:
	J = m.G0
	k = J - 16
	m.G0 = k
	d = k
	l = base.B2i32(uint32(c) < 12)
	goto f
g:
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	goto h
i:
	N = m.G1
	if N == 2 {
		goto o
	}
	g = 25360350
	e = d
p:
	U = m.G1
	if U == 2 {
		goto q
	}
	p = 0
r:
	ab = m.G1
	if ab == 0 {
		goto s
	}
t:
	ad = m.G1
	r = 0
	if base.B2i32(ad == r)|base.B2i32(p == r) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto j
o:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = S
	e = T
	goto p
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
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	goto x
q:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	p = aa
	goto r
s:
	ac = m.G0
	q = ac - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	goto t
u:
	m.StepsLeft = b - 1
	Fn5064(m, g, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[51])))
	m.G0 = d + 16
	m.StepsLeft = b
	return as
}
func Fn5880(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var f, i, j, t, d, k, l, u, n, g, o, v, h, p, w, b int32
	var q, e, x, r, s int32
	var y int64
	f = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	i = f + 2108
	y = *(*int64)(unsafe.Add(a, uint32(f+8)))
	j = 4
	t = *(*int32)(unsafe.Add(a, uint32(f+j)))
	d = base.I32_wrap_i64(int64(uint64(y*base.I64_extend_i32_u(l0-t)) >> 48))
	k = int32(uint32(d) >> 2)
	l = i + k&16376
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = base.I32_rotl(int32(-2), d)
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(u&n) | int64(l1&g<<(uint(d)%32)))
	o = i + (k|j)&16380
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = int32(int64(v&n) | int64(int32(uint32(l1)>>(uint(g)%32))&g<<(uint(d)%32)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h&256 != 0 {
		goto b
	}
	if l1 == 3 {
		goto c
	}
	s = h & -289
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
a:
	m.StepsLeft = c
	return
b:
	if l1 == 3 {
		goto e
	}
	p = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = w
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = b&-33 | p
	if q == b {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = base.B2i32(b == e)
	if b == e {
		goto h
	}
	r = e
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if x == 0 {
		b = e
		goto g
	}
	goto a
e:
	p = 32
	goto f
h:
	r = q
	goto i
c:
	s = h | 32
	goto d
}
func Fn6044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn5944(m, f, 3018, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn5944(m, f, 3034, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn6071(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = c + 8
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn5944(m, f, 3036, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn6079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, p, J, K, q, c, L, N, O, P, Q, R int32
	var S, r, T, e, U, s, g, h, i, V, t, u, W, X, Y, Z int32
	var aa, j, ab, ac, ad, d, k, v, ae, af, ag, ah, ai, aj, ak, l int32
	var al, am, f, w, an, x, y, ao, ap, aq, ar, n, as, z, at, au int32
	var A, B, av, aw, ax, ay, az, aA, o, aB, aC, aD, aE, aF, C, aG int32
	var aH, aI, aJ, aK, aL, aM, D, aN, aO, aP int32
	E = m.G1
	if E == 2 {
		goto c
	}
	q = l0
	c = l1
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	r = 0
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	i = e
j:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(r == t) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	C = i
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 8
	I = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = J
	c = K
	goto d
p:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	m.StepsLeft = b
	return 0
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	r = S
	goto f
g:
	e = q
	goto h
i:
	if e != 0 {
		h = e
		goto a
	}
	s = c & 3
	if s != 0 {
		h = s
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&31 == 8 {
		C = g
		goto n
	}
	h = g
a:
	i = h
	goto j
k:
	u = 0
	W = m.G1
	if W == 2 {
		goto q
	}
	d = c
	k = 8
	v = u
r:
	ae = m.G1
	if ae == 2 {
		goto s
	}
	l = u
t:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto u
	}
	f = base.B2i32(d != 10)
v:
	if f != 0 {
		goto w
	}
	w = 1
x:
	if w != 0 {
		goto y
	}
z:
	aq = m.G1
	if aq == 0 {
		goto A
	}
	n = f
B:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	au = m.G1
	if au == 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 1 {
		goto p
	}
	goto l
q:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = ab
	k = ac
	v = ad
	goto r
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = B
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	goto F
s:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	l = ak
	goto t
u:
	f = v
	goto v
w:
	w = al
	goto x
y:
	an = m.G1
	x = 0
	if base.B2i32(an == x)|base.B2i32(l == x) != 0 {
		goto G
	}
H:
	ap = m.G1
	if ap == 0 {
		goto I
	}
	goto z
G:
	y = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, y)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		A = f
		B = y
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	ar = Fn5080(m, d)
	a = m.M
	b = m.StepsLeft
	n = ar
	goto B
C:
	m.StepsLeft = b - 1
	Fn5079(m, d, n, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	at = m.G1
	if at == z {
		A = n
		B = z
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b
	return C << 18 >> 31 & 6
}
func Fn6127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, c, t, u, v, w, g, d, e, j, x int32
	var y, z, A, B, C, D, k, E, F, h, G, l, H, I, n, J int32
	var K, L, N, O, P, Q, f, R, S, T int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	g = l0
	d = l1
	e = l2
	j = i
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = i
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	h = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	n = d
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = t
	d = u
	e = v
	j = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	h = F
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn6165(m, d, h)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto h
i:
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(e+4))) = g
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, h, F, G, H, c, i, j, I, J, K, L int32
	var N, O, P, k, Q, n, o, R, S, T, U, V, p, W, X, d int32
	var q, Y, Z, aa, ab, ac, ad, ae, r, af, ag, e, f, ah, s, ai int32
	var aj, t, ak, al, am, an, ao, ap, aq, u, ar, as, at, v, au, g int32
	var av, aw, w, ax, x, ay, y, z, az, aA, aB, aC, aD, aE, l, aF int32
	var aG, aH int32
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	i = l1
	j = l2
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	k = 0
f:
	Q = m.G1
	n = 0
	if base.B2i32(Q == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	g = c
h:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto i
	}
	x = g
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = F
	i = G
	j = H
	goto d
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = z
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	k = P
	goto f
g:
	o = 0
	R = m.G1
	if R == 2 {
		goto l
	}
	d = i
	q = o
m:
	Y = m.G1
	if Y == 2 {
		goto n
	}
	r = o
o:
	af = m.G1
	if af == 0 {
		goto p
	}
	f = q
q:
	ah = m.G1
	s = 0
	if base.B2i32(ah == s)|base.B2i32(r == s) != 0 {
		goto r
	}
	t = d
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	au = m.G1
	if au == 1 {
		y = c
		z = 0
		goto a
	}
	g = v
	goto h
l:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = W
	q = X
	goto m
u:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 8
	v = 0
	goto b
n:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto o
p:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	f = e
	goto q
r:
	m.StepsLeft = b - 1
	ai = Fn3966(m, 2, f)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	t = ai
	goto s
t:
	m.G0 = f + 16
	v = t
	goto b
i:
	m.StepsLeft = b - 1
	aw = Fn11033(m, g)
	a = m.M
	b = m.StepsLeft
	w = 1
	ax = m.G1
	if ax == w {
		y = g
		z = w
		goto a
	}
	x = aw
	goto j
k:
	if x&-3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = 6
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b
	return 0
}
func Fn6172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, c, A, B, C, D, f, g, h, d, E, F int32
	var G, H, I, J, K, i, L, k, N, l, n, O, P, Q, R, S int32
	var T, U, o, V, W, X, Y, Z, aa, ab, p, ac, ad, j, ae, q int32
	var r, af, ag, ah, ai, aj, ak, al, s, am, an, ao, ap, aq, ar, as int32
	var at, t, au, av, u, aw, ax, ay, az, aA, aB, e, aC, aD, aE int32
	v = m.G1
	if v == 2 {
		goto b
	}
	f = l0
	g = l1
	h = l2
	d = l3
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	i = 0
e:
	L = m.G1
	if d != 0 {
		goto f
	}
	k = 1
g:
	if k != 0 {
		goto h
	}
i:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 1) != 0 {
		goto j
	}
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = A
	g = B
	h = C
	d = D
	goto c
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = u
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
	goto e
f:
	k = L
	goto g
h:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(i == l) != 0 {
		goto m
	}
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	goto i
m:
	n = 0
	O = m.G1
	if O == 2 {
		goto p
	}
	o = n
q:
	V = m.G1
	if V == 2 {
		goto r
	}
	p = n
s:
	ac = m.G1
	if ac == 0 {
		goto t
	}
	j = o
u:
	ae = m.G1
	q = 0
	if base.B2i32(ae == q)|base.B2i32(p == q) != 0 {
		goto v
	}
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 1 {
		u = 0
		goto a
	}
	goto n
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = U
	goto q
z:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + s
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = j
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + s
	goto y
r:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	j = ad
	goto u
v:
	r = 0
	m.StepsLeft = b - 1
	Fn5036(m, j, 25231330, r)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn6174(m, f, g, h, d)
	a = m.M
	b = m.StepsLeft
	t = 1
	au = m.G1
	if au == t {
		u = t
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return 0
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ab, ac, ad, ae, af, k, ag, ah, ai, aj, s, t, u, v, ak int32
	var al, am, an, ao, ap, aq, ar, B, h, as, at, au, av, aw, d, ax int32
	var ay, az, aA, aB, aC, e, l, n, C, D, E, aD, aE, aF, aG, aH int32
	var aI, aJ, w, aK, aL, o, F, G, aM, aN, aO, p, i, x, aP, H int32
	var I, aQ, aR, c, aS, aT, J, f, y, q, z, aU, K, L, N, O int32
	var aV, P, Q, R, S, T, aW, U, aX, aY, V, W, X, Y, Z, aZ int32
	var a0, a1, a2, a3, a4, g, a5, a6, a7, aa, a8, j, a9, ba, bb, bc int32
	var bd, be, bf, r, bg, bh, bi int32
	A = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	s = l0
	t = l1
	u = l2
	v = A
e:
	ak = m.G1
	al = m.G1
	if al == 2 {
		goto f
	}
	B = A
g:
	if base.B2i32(ak == 0)|base.B2i32(B == 0) != 0 {
		goto h
	}
	j = v
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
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
	k = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = ag
	t = ah
	u = ai
	v = aj
	goto e
k:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = v
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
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
	B = ar
	goto g
h:
	h = 0
	as = m.G1
	if as == 2 {
		goto l
	}
	e = h
	l = 20506
	n = 16
	C = h
	D = h
	E = h
m:
	aD = m.G1
	if aD == 2 {
		goto n
	}
	w = h
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	p = C
	i = D
	x = E
q:
	aP = m.G1
	H = 0
	if base.B2i32(aP == H)|base.B2i32(w == H) != 0 {
		goto r
	}
	c = n
s:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c&3 != 0 {
		y = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		y = f
		goto a
	}
	if f&127002 == 53274 {
		y = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	L = f
	N = J
	O = i
u:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	P = L
	Q = N
	R = O
	S = base.B2i32(aV&64 == 0)
v:
	if S != 0 {
		goto w
	}
	T = 1
x:
	if T != 0 {
		goto y
	}
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		goto k
	}
	j = aa
	goto i
l:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = ax
	l = aC
	n = ay
	C = az
	D = aA
	E = aB
	goto m
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Z
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	aa = 0
	goto b
n:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto o
p:
	aL = m.G0
	o = aL - 16
	m.G0 = o
	m.StepsLeft = b - 1
	F = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	G = 12
	aM = *(*int32)(unsafe.Add(a, uint32(F+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+G)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+328)))
	p = o
	i = aO
	x = o + G
	goto q
r:
	I = 1
	m.StepsLeft = b - 1
	aQ = Fn5599(m, i, e, l, I, n, x)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == I {
		V = e
		W = l
		X = n
		Y = i
		Z = 0
		goto c
	}
	c = aQ
	goto s
t:
	P = e
	Q = l
	R = i
	S = e
	goto v
a:
	q = int32(uint32(J-12) >> 2)
	z = 127
	aU = base.B2i32(uint32(q) < uint32(z))
	if uint32(q) < uint32(z) {
		goto B
	}
	K = z
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = K<<19 | 1610612736
	L = y
	N = q
	O = aU
	goto u
B:
	K = q
	goto C
w:
	T = aS
	goto x
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(w == 1) != 0 {
		goto D
	}
E:
	goto z
D:
	m.StepsLeft = b - 1
	Fn5600(m, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	aX = m.G1
	if aX == U {
		V = P
		W = Q
		X = c
		Y = R
		Z = U
		goto c
	}
	goto E
A:
	m.G0 = p + 16
	aa = c
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = u
	*(*int32)(unsafe.Add(a, uint32(j+8))) = t
	*(*int32)(unsafe.Add(a, uint32(j+4))) = s
	m.StepsLeft = b
	return j
}
func Fn6234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn6258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, v, w, c, h, x, y, z, A, B int32
	var C, D, i, E, F, d, G, H, e, I, j, k, J, K, l, L int32
	var n, o, N, O, P, Q, R, S, p, T, U, V int32
	f = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	h = f
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	i = f
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = h
f:
	G = m.G1
	if G == 0 {
		goto g
	}
	e = c
h:
	I = m.G1
	j = 0
	if base.B2i32(I == j)|base.B2i32(i == j) != 0 {
		goto i
	}
j:
	K = m.G1
	if K == 0 {
		goto k
	}
	l = e
l:
	L = m.G1
	if L == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = v
	h = w
	goto b
n:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	i = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = F
	goto f
g:
	if d != 0 {
		l = c
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	e = H
	goto h
i:
	k = 0
	m.StepsLeft = b - 1
	Fn5036(m, e, 25238149, k)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if n != 0 {
		goto o
	}
	o = l
p:
	m.StepsLeft = b
	return o
o:
	o = n
	goto p
}
func Fn6490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, s, t, e, u, v, w, f, c, j, x, y, z int32
	var A, B, C, D, k, E, d, F, G, l, H, I, n, g, J, o int32
	var K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	c = l1
	j = i
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = i
d:
	E = m.G1
	if E != 0 {
		goto e
	}
	d = base.B2i32(c&1 == 0)
f:
	F = m.G1
	if d|F != 0 {
		goto g
	}
	g = c >> 1
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = u
	c = v
	j = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	d = j
	goto f
g:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto k
	}
	n = d
l:
	g = n
	goto h
k:
	m.StepsLeft = b - 1
	H = Fn7407(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	n = H
	goto l
i:
	o = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = g
	*(*int32)(unsafe.Add(a, uint32(o+8))) = g
	m.StepsLeft = b
	return c
}
func Fn6579(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, D, E, F, G, r, H, I, h, i, J, K, L, N, O int32
	var P, Q, R, s, j, S, T, U, V, W, c, X, Y, Z, aa, ab int32
	var k, l, e, t, u, ac, ad, ae, af, ag, ah, ai, v, aj, ak, n int32
	var w, al, am, an, o, p, ao, x, ap, aq, y, ar, as, at, au, av int32
	var aw, ax, d, ay, az, aA, z, aB, f, aC, A, aD, aE, g, aF, aG int32
	var aH, aI, aJ, aK, B, aL, aM, aN int32
	q = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	h = l0
	i = q
c:
	J = m.G1
	K = m.G1
	if K == 2 {
		goto d
	}
	s = q
e:
	if base.B2i32(J == 0)|base.B2i32(s == 0) != 0 {
		goto f
	}
	f = i
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 8
	G = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = H
	i = I
	goto c
i:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	m.StepsLeft = b
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = R
	goto e
f:
	j = 0
	S = m.G1
	if S == 2 {
		goto j
	}
	k = h
	l = 20
	e = 27750592
	t = j
	u = j
k:
	ac = m.G1
	if ac == 2 {
		goto l
	}
	v = j
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	o = t
	p = u
o:
	ao = m.G1
	x = 0
	if base.B2i32(ao == x)|base.B2i32(v == x) != 0 {
		goto p
	}
	y = e
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aB = m.G1
	if aB == 1 {
		goto i
	}
	f = z
	goto g
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = X
	l = Y
	e = Z
	t = ab
	u = aa
	goto k
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	z = 0
	goto a
l:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = ai
	goto m
n:
	ak = m.G0
	n = ak - 16
	m.G0 = n
	m.StepsLeft = b - 1
	w = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w+28)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	o = an
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	ap = Fn5613(m, o, k, l, e)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto s
	}
	y = ap
	goto q
r:
	m.G0 = p + 16
	z = y
	goto a
h:
	A = f + 20
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aD&1 == 0 {
		goto t
	}
	g = A
u:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 8589934592
	m.StepsLeft = b
	return f
t:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aE
	goto u
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, v, w, x, c, y, z, A, B, d, g, e, l, C int32
	var D, E, F, G, H, I, n, J, K, L, o, N, p, h, q, O int32
	var P, i, j, Q, r, R, S, s, T, U, V, W, X, Y, Z, f int32
	var aa, ab, ac int32
	k = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
	l = k
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = k
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	i = e
	j = l
f:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(n == r) != 0 {
		goto g
	}
	s = d
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 16
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = y
	g = z
	e = A
	l = B
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
	m.StepsLeft = b
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	n = I
	goto d
e:
	K = *(*int32)(unsafe.Add(a, _consts[53]))
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	if L == e {
		goto k
	}
	o = e
l:
	N = m.G0
	p = 16
	h = N - p
	m.G0 = h
	m.StepsLeft = b - 1
	q = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	m.StepsLeft = b - 1
	P = Fn10780(m, O)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + p
	i = o
	j = base.B2i32(P != 0)
	goto f
k:
	o = K
	goto l
g:
	m.StepsLeft = b - 1
	R = Fn7612(m, d, g, i, j)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	s = R
	goto h
i:
	m.StepsLeft = b
	return s
}
func Fn6688(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, p, q, r, s, t, d, u, v, w, x, y, z, A int32
	var e, B, f, c, h, C, D, E, i, F, G, H, j, I, k, J int32
	var K, L, N, O, l, P, Q, R, S, T int32
	g = 0
	n = m.G1
	if n == 2 {
		goto d
	}
	d = l0
e:
	u = m.G1
	if u == 2 {
		goto f
	}
	e = g
g:
	B = m.G1
	if B == 0 {
		goto h
	}
	c = d
	h = g
i:
	C = m.G1
	if C == 0 {
		goto j
	}
k:
	E = m.G1
	i = 0
	if base.B2i32(E == i)|base.B2i32(e == i) != 0 {
		goto l
	}
m:
	G = m.G1
	if G == 0 {
		goto n
	}
a:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
d:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	d = t
	goto e
c:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	l = 4
	*(*int32)(unsafe.Add(a, uint32(L))) = O + l
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + l
	m.StepsLeft = b
	return
f:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = A
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if f == 2 {
		goto b
	}
	c = f
	h = base.B2i32(f == 0)
	goto i
j:
	if h != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&31 != 5 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn5669(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = 0
		goto c
	}
	goto m
n:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn5665(m, c)
	a = m.M
	b = m.StepsLeft
	j = 1
	I = m.G1
	if I == j {
		k = j
		goto c
	}
	goto b
	goto b
}
func Fn6755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn7086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, b, h, s, i, j, k, c, l, n, d, o, p, t, q int32
	var e, u, f int32
	var v, w, x int64
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(r+60)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h {
	case 0:
		f = g
		goto a
	case 1:
		goto b
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = b + (s+h<<3+15)&-8
	if l1 <= 53 {
		goto c
	}
	c = l1 - 54
	l = i + int32(uint32(c)>>9)*80
	n = l + 48
	d = int32(uint32(c)>>6) & 7
	if d != 0 {
		goto d
	}
	p = 0
e:
	x = *(*int64)(unsafe.Add(a, uint32(n+d<<3+16)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	q = base.I32_wrap_i64(base.I64_popcnt(x<<(uint(base.I64_extend_i32_u(c^-1))%64))) + (t + p)
f:
	e = b + q<<3
g:
	if e == 0 {
		f = g
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	f = u
a:
	return f
b:
	e = b + 8
	goto g
c:
	j = 9
	k = base.I32_div_s(l1, j)
	v = *(*int64)(unsafe.Add(a, uint32(i+k<<3)))
	q = base.I32_wrap_i64(int64(uint64(v)>>(uint(base.I64_extend_i32_u((l1-k*j)*7))%64))) & 127
	goto f
d:
	w = *(*int64)(unsafe.Add(a, uint32(l+56)))
	o = 9
	p = base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(d*o-o))%64))) & 511
	goto e
}
func Fn7101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, t, u, c int64
	var v, b, h, w, i, j, k, d, l, n, e, o, p, x, q, f int32
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = *(*int32)(unsafe.Add(a, uint32(v+60)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h {
	case 0:
		c = g
		goto a
	case 1:
		goto b
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = b + (w+h<<3+15)&-8
	if l2 <= 53 {
		goto c
	}
	d = l2 - 54
	l = i + int32(uint32(d)>>9)*80
	n = l + 48
	e = int32(uint32(d)>>6) & 7
	if e != 0 {
		goto d
	}
	p = 0
e:
	t = *(*int64)(unsafe.Add(a, uint32(n+e<<3+16)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	q = base.I32_wrap_i64(base.I64_popcnt(t<<(uint(base.I64_extend_i32_u(d^-1))%64))) + (x + p)
f:
	f = b + q<<3
g:
	if f == 0 {
		c = g
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	c = u
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	f = b + 8
	goto g
c:
	j = 9
	k = base.I32_div_s(l2, j)
	r = *(*int64)(unsafe.Add(a, uint32(i+k<<3)))
	q = base.I32_wrap_i64(int64(uint64(r)>>(uint(base.I64_extend_i32_u((l2-k*j)*7))%64))) & 127
	goto f
d:
	s = *(*int64)(unsafe.Add(a, uint32(l+56)))
	o = 9
	p = base.I32_wrap_i64(int64(uint64(s)>>(uint(base.I64_extend_i32_u(e*o-o))%64))) & 511
	goto e
}
func Fn7145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, e, t, u, v, f, g, k, w, x, y int32
	var z, A, B, C, l, D, E, c, h, d, F, n, G, H, I, J int32
	var K, L, N, O, P, i, Q, R, S int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	l = j
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = g
	d = k
f:
	F = m.G1
	n = 0
	if base.B2i32(F == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	k = v
	goto b
j:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
	m.StepsLeft = b
	return 0
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	l = C
	goto d
e:
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = c + 4
	d = c
	goto f
g:
	m.StepsLeft = b - 1
	Fn7146(m, f, h)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return I
}
func Fn7166(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, e, P, Q, R, S, T, U, V, i int32
	var W, r, X, Y, j, Z, aa, k, s, f, ab, l, ac, ad, ae, af int32
	var ag, n, ah, ai, aj, d, t, u, ak, al, am, an, ao, ap, aq, v int32
	var ar, w, as, g, h, at, x, o, au, av, c, aw, p, y, ax, z int32
	var A, ay, az, aA, aB, aC, aD, q, aE, aF, aG, B, C, aH, D, aI int32
	var E, F, aJ, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS int32
	H = m.G1
	if H == 2 {
		goto c
	}
	e = l0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	i = 0
f:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(i == r) != 0 {
		goto g
	}
	j = e
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	f = j
j:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	D = f
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + G
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + G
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
	i = V
	goto f
g:
	m.StepsLeft = b - 1
	X = Fn7103(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		E = e
		F = 0
		goto a
	}
	j = X
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = *(*int32)(unsafe.Add(a, uint32(aa+36)))
	if !(0 <= k+1073741824) {
		f = k
		goto j
	}
	s = 1
	m.StepsLeft = b
	return k<<(uint(s)%32) | s
k:
	l = 0
	ac = m.G1
	if ac == 2 {
		goto n
	}
	d = f
	t = l
	u = l
o:
	ak = m.G1
	if ak == 2 {
		goto p
	}
	v = l
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	g = t
	h = u
s:
	at = m.G1
	x = 0
	if base.B2i32(at == x)|base.B2i32(v == x) != 0 {
		goto t
	}
	c = g
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 1
	aH = m.G1
	if aH == C {
		E = f
		F = C
		goto a
	}
	D = B
	goto l
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = ah
	t = ai
	u = aj
	goto o
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	B = 0
	goto b
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto q
r:
	w = d >> 31
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	g = as
	h = w ^ d - w
	goto s
t:
	o = 1
	m.StepsLeft = b - 1
	au = Fn4174(m, g, o, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == o {
		goto w
	}
	c = au
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = h
	z = p
	A = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto z
	}
A:
	B = c
	goto b
x:
	y = p&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = h
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto A
m:
	m.StepsLeft = b
	return D
}
func Fn7180(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, N, O, e, P, Q, R, S, T, U, V, i int32
	var W, r, X, Y, j, Z, aa, k, s, f, ab, l, ac, ad, ae, af int32
	var ag, n, ah, ai, aj, d, t, u, ak, al, am, an, ao, ap, aq, v int32
	var ar, w, as, g, h, at, x, o, au, av, c, aw, p, y, ax, z int32
	var A, ay, az, aA, aB, aC, aD, q, aE, aF, aG, B, C, aH, D, aI int32
	var E, F, aJ, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS int32
	H = m.G1
	if H == 2 {
		goto c
	}
	e = l0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	i = 0
f:
	W = m.G1
	r = 0
	if base.B2i32(W == r)|base.B2i32(i == r) != 0 {
		goto g
	}
	j = e
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	f = j
j:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
	D = f
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	e = O
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = F
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + G
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = E
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + G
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
	i = V
	goto f
g:
	m.StepsLeft = b - 1
	X = Fn7103(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		E = e
		F = 0
		goto a
	}
	j = X
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = *(*int32)(unsafe.Add(a, uint32(aa+40)))
	if !(0 <= k+1073741824) {
		f = k
		goto j
	}
	s = 1
	m.StepsLeft = b
	return k<<(uint(s)%32) | s
k:
	l = 0
	ac = m.G1
	if ac == 2 {
		goto n
	}
	d = f
	t = l
	u = l
o:
	ak = m.G1
	if ak == 2 {
		goto p
	}
	v = l
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	g = t
	h = u
s:
	at = m.G1
	x = 0
	if base.B2i32(at == x)|base.B2i32(v == x) != 0 {
		goto t
	}
	c = g
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = 1
	aH = m.G1
	if aH == C {
		E = f
		F = C
		goto a
	}
	D = B
	goto l
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = ah
	t = ai
	u = aj
	goto o
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 12
	B = 0
	goto b
p:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto q
r:
	w = d >> 31
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	g = as
	h = w ^ d - w
	goto s
t:
	o = 1
	m.StepsLeft = b - 1
	au = Fn4174(m, g, o, o)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == o {
		goto w
	}
	c = au
	goto u
v:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&16384 != 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = h
	z = p
	A = 1
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	if d < 0 {
		goto z
	}
A:
	B = c
	goto b
x:
	y = p&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = y
	A = h
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = z & -8193
	goto A
m:
	m.StepsLeft = b
	return D
}
func Fn7191(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, ad, ae, af, ag, n, ah, ai, aj, e, o, p, ak, al, am int32
	var an, ao, ap, aq, q, ar, C, r, as, at, au, av, aw, D, ax, ay int32
	var E, F, az, aA, aB, aC, aD, aE, aF, G, aG, aH, H, aI, f, g int32
	var aJ, aK, I, h, aL, J, aM, aN, K, s, aO, aP, aQ, aR, aS, aT int32
	var aU, L, aV, aW, aX, N, aY, i, aZ, t, a0, a1, a2, a3, a4, u int32
	var a5, a6, a7, c, O, P, a8, a9, ba, bb, bc, bd, be, v, bf, bg int32
	var Q, R, bh, bi, bj, w, d, bk, bl, bm, x, bn, y, bo, j, bp int32
	var S, bq, br, k, bs, bt, T, z, bu, bv, U, bw, bx, by, V, W int32
	var bz, bA, bB, bC, bD, bE, A, bF, bG, bH, X, Y, bI, Z, bJ, bK int32
	var aa, ab, bL, bM, bN, bO, bP, bQ, B, bR, bS, bT int32
	_ = bv
	l = 0
	ac = m.G1
	if ac == 2 {
		goto h
	}
	e = l0
	o = l
	p = l
i:
	ak = m.G1
	if ak == 2 {
		goto j
	}
	q = l
k:
	ar = m.G1
	C = 0
	if base.B2i32(ar == C)|base.B2i32(q == C) != 0 {
		goto l
	}
	i = o
m:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	Z = p
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = ah
	o = aj
	p = ai
	goto i
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ab
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = p
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	m.StepsLeft = b
	return 0
j:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	q = aq
	goto k
l:
	r = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	E = r
	F = r
r:
	az = m.G1
	if az == 2 {
		goto s
	}
	G = r
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	f = E
	g = F
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	h = f
x:
	aL = m.G1
	J = 0
	if base.B2i32(aL == J)|base.B2i32(G == J) != 0 {
		goto y
	}
	K = h
z:
	s = K
b:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		aa = o
		ab = 0
		goto a
	}
	i = N
	goto m
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = ax
	F = ay
	goto r
B:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	N = 0
	goto c
s:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = aF
	goto t
u:
	aH = m.G0
	H = aH - 16
	m.G0 = H
	aI = *(*int32)(unsafe.Add(a, _consts[55]))
	f = aI
	g = H
	goto v
w:
	if f == 0 {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, _consts[56]))
	if aK == 0 {
		s = f
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	h = I
	goto x
C:
	s = 28490368
	goto b
y:
	m.StepsLeft = b - 1
	aM = Fn11149(m, h)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto B
	}
	K = aM
	goto z
A:
	m.G0 = g + 16
	N = s
	goto c
n:
	t = 0
	a0 = m.G1
	if a0 == 2 {
		goto D
	}
	c = i
	O = t
	P = t
E:
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	v = t
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	w = O
	d = P
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	x = w
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	j = x
M:
	bp = m.G1
	S = 0
	if base.B2i32(bp == S)|base.B2i32(v == S) != 0 {
		goto N
	}
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	T = j
Q:
	z = T
d:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(v == 1) != 0 {
		goto R
	}
e:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = i
		ab = Y
		goto a
	}
	Z = X
	goto o
D:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = a5
	O = a6
	P = a7
	goto E
g:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = W
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	X = 0
	goto f
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	v = be
	goto G
H:
	bg = m.G0
	Q = 16
	R = bg - Q
	m.G0 = R
	bh = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	bi = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	bj = Fn3962(m, bh, bi)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(bj&-3 == 0)
	d = R
	goto I
J:
	if w == 0 {
		goto T
	}
U:
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	x = base.B2i32(bm == 0)
	goto K
T:
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if bl == 0 {
		goto e
	}
	goto U
L:
	if x != 0 {
		j = d + 12
		goto M
	}
	y = c + 56
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bo + 1
	z = y
	goto d
N:
	m.StepsLeft = b - 1
	Fn11436(m, j)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		V = j
		W = 0
		goto g
	}
	goto O
P:
	k = c + 56
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bs + 1
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	if bt != 0 {
		z = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn11440(m, d+12)
	a = m.M
	b = m.StepsLeft
	T = k
	goto Q
R:
	m.StepsLeft = b - 1
	bv = Fn5254(m, 3478, c, 3479, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	bw = m.G1
	if bw == U {
		V = z
		W = U
		goto g
	}
	goto e
S:
	by = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.G0 = d + 16
	X = by
	goto f
p:
	if e != 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return Z
V:
	bK = *(*int32)(unsafe.Add(a, uint32(i+28)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	goto W
}
func Fn7323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, o, W, X, p, q, Y, Z, aa, ab, ac, ad int32
	var ae, r, af, B, ag, ah, ai, f, s, aj, ak, g, al, am, an, ao int32
	var ap, h, aq, ar, as, C, D, E, at, au, av, aw, ax, ay, az, t int32
	var aA, aB, u, F, aC, i, j, v, aD, G, aE, aF, c, aG, w, aH int32
	var aI, aJ, H, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, k, aS int32
	var aT, aU, L, N, aV, O, aW, P, aX, aY, aZ, a0, a1, a2, x, a3 int32
	var a4, a5 int32
	var a6, y, a7, d, a8, l, n, a9, ba, bb, bc, e, z, bd, A, Q float64
	R = m.G1
	if R == 2 {
		goto f
	}
	p = l0
	q = l1
	y = float64(0)
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	r = 0
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(r == B) != 0 {
		goto j
	}
	d = y
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	z = d
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	O = p
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = W
	q = X
	y = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = Q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn7647(m, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		Q = y
		P = 0
		goto c
	}
	d = a7
	goto k
l:
	ai = m.G0
	f = ai - 16
	m.G0 = f
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(s) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(s) {
		e = base.F64_sub(d, d)
		goto a
	}
	m.StepsLeft = b - 1
	aj = Fn12574(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = *(*float64)(unsafe.Add(a, uint32(f)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	switch aj&3 - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	a9 = Fn12572(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = a9
a:
	m.G0 = f + 16
	z = e
	goto m
q:
	if uint32(s) < 1044816030 {
		e = float64(1)
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn12572(m, d, float64(0))
	a = m.M
	b = m.StepsLeft
	e = a8
	goto a
t:
	m.StepsLeft = b - 1
	bc = Fn12575(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = bc
	goto a
s:
	m.StepsLeft = b - 1
	bb = Fn12572(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(bb)
	goto a
r:
	m.StepsLeft = b - 1
	ba = Fn12575(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(ba)
	goto a
n:
	g = 0
	al = m.G1
	if al == 2 {
		goto u
	}
	A = z
	C = g
	D = g
	E = g
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	t = g
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	i = C
	j = D
	v = E
z:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(t == G) != 0 {
		goto A
	}
	c = i
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	w = j
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
b:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aV = m.G1
	if aV == N {
		Q = z
		P = N
		goto c
	}
	O = L
	goto o
u:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	bd = *(*float64)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = bd
	C = as
	D = aq
	E = ar
	goto v
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto d
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto x
y:
	aB = m.G0
	u = aB - 16
	m.G0 = u
	m.StepsLeft = b - 1
	F = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	i = F
	j = aC
	v = u
	goto z
A:
	m.StepsLeft = b - 1
	aE = Fn5601(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = i
		J = j
		K = 0
		goto e
	}
	c = aE
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = A
	w = base.B2i32(c == 0)
	goto D
E:
	if w != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&8 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		I = c
		J = w
		K = H
		goto e
	}
	goto b
H:
	m.G0 = v + 16
	L = c
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, j, Z, aa, k, l, ab, ac, ad, ae, af, ag int32
	var ah, n, ai, A, aj, ak, al, d, am, an, ao, ap, aq, e, ar, as int32
	var at, B, C, D, au, av, aw, ax, ay, az, aA, o, aB, aC, p, E int32
	var aD, f, g, q, aE, F, aF, aG, c, aH, r, aI, aJ, aK, G, aL int32
	var aM, H, I, J, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV, K, L int32
	var aW, N, aX, O, aY, aZ, a0, a1, a2, a3, s, a4, a5, a6 int32
	var a7, t, a8, u, i, v, P, Q, R, a9, S, w, x, ba, y, T float64
	var z int64
	U = m.G1
	if U == 2 {
		goto f
	}
	k = l0
	l = l1
	t = float64(0)
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	n = 0
i:
	ai = m.G1
	A = 0
	if base.B2i32(ai == A)|base.B2i32(n == A) != 0 {
		goto j
	}
	u = t
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	x = u
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	N = k
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = Z
	l = aa
	t = a7
	goto g
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = b
	return 0
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = ah
	goto i
j:
	m.StepsLeft = b - 1
	a8 = Fn7647(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		T = t
		O = 0
		goto b
	}
	u = a8
	goto k
l:
	i = base.F64_abs(u)
	z = base.I64_reinterpret_f64(i)
	if uint64(z) <= 4604418530035630079 {
		goto q
	}
	if uint64(z) <= 4649454526309335039 {
		goto r
	}
	m.StepsLeft = b - 1
	a9 = Fn12577(m, i)
	a = m.M
	b = m.StepsLeft
	S = a9
s:
	w = S
c:
	x = w
	goto m
q:
	if uint64(z) < 4490088828488384512 {
		S = float64(1)
		goto s
	}
	m.StepsLeft = b - 1
	v = Fn12587(m, i)
	a = m.M
	b = m.StepsLeft
	P = float64(1)
	Q = base.F64_add(v, P)
	w = base.F64_add(base.F64_div(base.F64_mul(v, v), base.F64_add(Q, Q)), P)
	goto c
r:
	m.StepsLeft = b - 1
	R = Fn12585(m, i)
	a = m.M
	b = m.StepsLeft
	w = base.F64_mul(base.F64_add(R, base.F64_div(float64(1), R)), float64(0.5))
	goto c
n:
	d = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	y = x
	B = d
	C = d
	D = d
u:
	au = m.G1
	if au == 2 {
		goto v
	}
	o = d
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	f = B
	g = C
	q = D
y:
	aE = m.G1
	F = 0
	if base.B2i32(aE == F)|base.B2i32(o == F) != 0 {
		goto z
	}
	c = f
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	r = g
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 1) != 0 {
		goto F
	}
a:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 1
	aW = m.G1
	if aW == L {
		T = x
		O = L
		goto b
	}
	N = K
	goto o
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	ba = *(*float64)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = ba
	B = at
	C = ar
	D = as
	goto u
e:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*float64)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	K = 0
	goto d
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	o = aA
	goto w
x:
	aC = m.G0
	p = aC - 16
	m.G0 = p
	m.StepsLeft = b - 1
	E = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	f = E
	g = aD
	q = p
	goto y
z:
	m.StepsLeft = b - 1
	aF = Fn5601(m, f, g, 4, 20)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		H = f
		I = g
		J = 0
		goto e
	}
	c = aF
	goto A
B:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = y
	r = base.B2i32(c == 0)
	goto C
D:
	if r != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aJ&8 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	G = 1
	aL = m.G1
	if aL == G {
		H = c
		I = r
		J = G
		goto e
	}
	goto a
G:
	m.G0 = q + 16
	K = c
	goto d
p:
	m.StepsLeft = b
	return N
}
func Fn7327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, n, af, ag, o, p, ah, ai, aj, ak, al, am int32
	var an, q, ao, C, ap, aq, f, D, E, ar, h, as, at, au, av, aw int32
	var i, ax, ay, az, F, G, H, aA, aB, aC, aD, aE, aF, aG, r, aH int32
	var aI, s, I, aJ, j, k, t, aK, J, aL, aM, c, aN, u, aO, aP int32
	var aQ, K, aR, aS, L, N, O, aT, aU, aV, aW, aX, aY, l, aZ, a0 int32
	var a1, P, Q, a2, R, a3, S, a4, a5, a6, a7, a8, a9, v, ba, bb int32
	var bc int32
	var bd, w, be, e, bf, bg, bh, T, U, V, bi, bj, g, x, bk, bl float64
	var bm, bn, bo, W, bp, X, d, y, bq, z, Y float64
	var A, B, br, Z int64
	aa = m.G1
	if aa == 2 {
		goto g
	}
	o = l0
	p = l1
	w = float64(0)
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	q = 0
j:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(q == C) != 0 {
		goto k
	}
	e = w
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	y = e
n:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	R = o
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = af
	p = ag
	w = bd
	goto h
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = Y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = b
	return 0
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
	goto j
k:
	m.StepsLeft = b - 1
	be = Fn7647(m, p)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		Y = w
		S = 0
		goto c
	}
	e = be
	goto l
m:
	A = base.I64_reinterpret_f64(e)
	f = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if uint32(f-969) < 63 {
		goto r
	}
	if uint32(f) < 969 {
		goto s
	}
	if uint32(f) < 1033 {
		D = 0
		goto d
	}
	if A == -4503599627370496 {
		goto t
	}
	if f == 2047 {
		goto u
	}
	if A < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bg = Fn12584(m, 0)
	a = m.M
	b = m.StepsLeft
	d = bg
a:
	y = d
	goto n
d:
	bh = *(*float64)(unsafe.Add(a, _consts[58]))
	T = *(*float64)(unsafe.Add(a, _consts[59]))
	U = base.F64_add(base.F64_mul(e, bh), T)
	V = base.F64_sub(U, T)
	bi = *(*float64)(unsafe.Add(a, _consts[60]))
	bj = *(*float64)(unsafe.Add(a, _consts[61]))
	g = base.F64_add(base.F64_mul(V, bi), base.F64_add(base.F64_mul(V, bj), e))
	x = base.F64_mul(g, g)
	bk = *(*float64)(unsafe.Add(a, _consts[62]))
	bl = *(*float64)(unsafe.Add(a, _consts[63]))
	bm = *(*float64)(unsafe.Add(a, _consts[64]))
	bn = *(*float64)(unsafe.Add(a, _consts[65]))
	B = base.I64_reinterpret_f64(U)
	E = base.I32_wrap_i64(B) << 4 & 2032
	bo = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	W = base.F64_add(base.F64_mul(base.F64_mul(x, x), base.F64_add(base.F64_mul(g, bk), bl)), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(g, bm), bn)), base.F64_add(bo, g)))
	br = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	Z = br + B<<45
	if D == 0 {
		goto w
	}
	X = base.F64_reinterpret_i64(Z)
	d = base.F64_add(base.F64_mul(X, W), X)
	goto a
r:
	D = f
	goto d
s:
	d = float64(1)
	goto a
t:
	d = float64(0)
	goto a
u:
	d = base.F64_add(e, float64(1))
	goto a
v:
	m.StepsLeft = b - 1
	bf = Fn12583(m, 0)
	a = m.M
	b = m.StepsLeft
	d = bf
	goto a
w:
	m.StepsLeft = b - 1
	bp = Fn12586(m, W, Z, B)
	a = m.M
	b = m.StepsLeft
	d = bp
	goto a
o:
	h = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	z = y
	F = h
	G = h
	H = h
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	r = h
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = F
	k = G
	t = H
C:
	aK = m.G1
	J = 0
	if base.B2i32(aK == J)|base.B2i32(r == J) != 0 {
		goto D
	}
	c = j
E:
	aN = m.G1
	if aN == 0 {
		goto F
	}
	u = k
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
I:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(r == 1) != 0 {
		goto J
	}
b:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = 1
	a2 = m.G1
	if a2 == Q {
		Y = y
		S = Q
		goto c
	}
	R = P
	goto p
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	bq = *(*float64)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = bq
	F = az
	G = ax
	H = ay
	goto y
f:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = O
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*float64)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	P = 0
	goto e
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = aG
	goto A
B:
	aI = m.G0
	s = aI - 16
	m.G0 = s
	m.StepsLeft = b - 1
	I = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = I
	aJ = *(*int32)(unsafe.Add(a, _consts[57]))
	j = I
	k = aJ
	t = s
	goto C
D:
	m.StepsLeft = b - 1
	aL = Fn5601(m, j, k, 4, 20)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		L = j
		N = k
		O = 0
		goto f
	}
	c = aL
	goto E
F:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = z
	u = base.B2i32(c == 0)
	goto G
H:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&8 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aR = m.G1
	if aR == K {
		L = c
		N = u
		O = K
		goto f
	}
	goto b
K:
	m.G0 = t + 16
	P = c
	goto e
q:
	m.StepsLeft = b
	return R
}
func Fn7331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, o, W, X, p, q, Y, Z, aa, ab, ac, ad int32
	var ae, r, af, B, ag, ah, ai, f, s, aj, ak, g, al, am, an, ao int32
	var ap, h, aq, ar, as, C, D, E, at, au, av, aw, ax, ay, az, t int32
	var aA, aB, u, F, aC, i, j, v, aD, G, aE, aF, c, aG, w, aH int32
	var aI, aJ, H, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, k, aS int32
	var aT, aU, L, N, aV, O, aW, P, aX, aY, aZ, a0, a1, a2, x, a3 int32
	var a4, a5 int32
	var a6, y, a7, d, a8, l, n, a9, ba, bb, bc, e, z, bd, A, Q float64
	R = m.G1
	if R == 2 {
		goto f
	}
	p = l0
	q = l1
	y = float64(0)
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	r = 0
i:
	af = m.G1
	B = 0
	if base.B2i32(af == B)|base.B2i32(r == B) != 0 {
		goto j
	}
	d = y
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	z = d
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	O = p
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = W
	q = X
	y = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = Q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	r = ae
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn7647(m, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		Q = y
		P = 0
		goto c
	}
	d = a7
	goto k
l:
	ai = m.G0
	f = ai - 16
	m.G0 = f
	s = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(s) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(s) {
		goto r
	}
	m.StepsLeft = b - 1
	aj = Fn12574(m, d, f)
	a = m.M
	b = m.StepsLeft
	l = *(*float64)(unsafe.Add(a, uint32(f)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	switch aj&3 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	m.StepsLeft = b - 1
	a9 = Fn12575(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = a9
a:
	m.G0 = f + 16
	z = e
	goto m
q:
	if uint32(s) < 1045430272 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn12575(m, d, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	e = a8
	goto a
r:
	e = base.F64_sub(d, d)
	goto a
u:
	m.StepsLeft = b - 1
	bc = Fn12572(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(bc)
	goto a
t:
	m.StepsLeft = b - 1
	bb = Fn12575(m, n, l, 1)
	a = m.M
	b = m.StepsLeft
	e = base.F64_neg(bb)
	goto a
s:
	m.StepsLeft = b - 1
	ba = Fn12572(m, n, l)
	a = m.M
	b = m.StepsLeft
	e = ba
	goto a
n:
	g = 0
	al = m.G1
	if al == 2 {
		goto v
	}
	A = z
	C = g
	D = g
	E = g
w:
	at = m.G1
	if at == 2 {
		goto x
	}
	t = g
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	i = C
	j = D
	v = E
A:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(t == G) != 0 {
		goto B
	}
	c = i
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	w = j
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
G:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(t == 1) != 0 {
		goto H
	}
b:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aV = m.G1
	if aV == N {
		Q = z
		P = N
		goto c
	}
	O = L
	goto o
v:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	bd = *(*float64)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	A = bd
	C = as
	D = aq
	E = ar
	goto w
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto d
x:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto y
z:
	aB = m.G0
	u = aB - 16
	m.G0 = u
	m.StepsLeft = b - 1
	F = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = F
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	i = F
	j = aC
	v = u
	goto A
B:
	m.StepsLeft = b - 1
	aE = Fn5601(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = i
		J = j
		K = 0
		goto e
	}
	c = aE
	goto C
D:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = A
	w = base.B2i32(c == 0)
	goto E
F:
	if w != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&8 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		I = c
		J = w
		K = H
		goto e
	}
	goto b
I:
	m.G0 = v + 16
	L = c
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn7333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, l, X, Y, n, o, Z, aa, ab, ac, ad, ae int32
	var af, p, ag, B, ah, ai, aj, f, ak, al, am, an, ao, g, ap, aq int32
	var ar, C, D, E, as, at, au, av, aw, ax, ay, q, az, aA, r, F int32
	var aB, h, i, s, aC, G, aD, aE, c, aF, t, aG, aH, aI, H, aJ int32
	var aK, I, J, K, aL, aM, aN, aO, aP, aQ, j, aR, aS, aT, L, N int32
	var aU, O, aV, P, aW, aX, aY, aZ, a0, a1, u, a2, a3, a4 int32
	var a5, v, a6, e, k, w, d, a7, Q, x, y, a8, z, R float64
	var A int64
	S = m.G1
	if S == 2 {
		goto f
	}
	n = l0
	o = l1
	v = float64(0)
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	p = 0
i:
	ag = m.G1
	B = 0
	if base.B2i32(ag == B)|base.B2i32(p == B) != 0 {
		goto j
	}
	e = v
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	y = e
m:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	O = n
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	a5 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = X
	o = Y
	v = a5
	goto g
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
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
	p = af
	goto i
j:
	m.StepsLeft = b - 1
	a6 = Fn7647(m, o)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		R = v
		P = 0
		goto b
	}
	e = a6
	goto k
l:
	k = base.F64_copysign(float64(0.5), e)
	w = base.F64_abs(e)
	A = base.I64_reinterpret_f64(w)
	if uint64(A) <= 4649454526309335039 {
		goto q
	}
	m.StepsLeft = b - 1
	a7 = Fn12577(m, w)
	a = m.M
	b = m.StepsLeft
	Q = base.F64_mul(base.F64_add(k, k), a7)
r:
	x = Q
c:
	y = x
	goto m
q:
	m.StepsLeft = b - 1
	d = Fn12587(m, w)
	a = m.M
	b = m.StepsLeft
	if !(uint64(A) <= 4607182418800017407) {
		x = base.F64_mul(k, base.F64_add(d, base.F64_div(d, base.F64_add(d, float64(1)))))
		goto c
	}
	if uint64(A) < 4490088828488384512 {
		Q = e
		goto r
	}
	x = base.F64_mul(k, base.F64_sub(base.F64_add(d, d), base.F64_div(base.F64_mul(d, d), base.F64_add(d, float64(1)))))
	goto c
n:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto s
	}
	z = y
	C = f
	D = f
	E = f
t:
	as = m.G1
	if as == 2 {
		goto u
	}
	q = f
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	h = C
	i = D
	s = E
x:
	aC = m.G1
	G = 0
	if base.B2i32(aC == G)|base.B2i32(q == G) != 0 {
		goto y
	}
	c = h
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	t = i
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
D:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
a:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aU = m.G1
	if aU == N {
		R = y
		P = N
		goto b
	}
	O = L
	goto o
s:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	a8 = *(*float64)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = a8
	C = ar
	D = ap
	E = aq
	goto t
e:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	L = 0
	goto d
u:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	q = ay
	goto v
w:
	aA = m.G0
	r = aA - 16
	m.G0 = r
	m.StepsLeft = b - 1
	F = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	h = F
	i = aB
	s = r
	goto x
y:
	m.StepsLeft = b - 1
	aD = Fn5601(m, h, i, 4, 20)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = h
		J = i
		K = 0
		goto e
	}
	c = aD
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = z
	t = base.B2i32(c == 0)
	goto B
C:
	if t != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aH&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aJ = m.G1
	if aJ == H {
		I = c
		J = t
		K = H
		goto e
	}
	goto a
F:
	m.G0 = s + 16
	L = c
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn7335(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, l, U, V, n, o, W, X, Y, Z, aa, ab int32
	var ac, p, ad, z, ae, af, ag, e, q, ah, ai, f, aj, ak, al, am int32
	var an, g, ao, ap, aq, A, B, C, ar, as, at, au, av, aw, ax, r int32
	var ay, az, s, D, aA, h, i, t, aB, E, aC, aD, c, aE, u, aF int32
	var aG, aH, F, aI, aJ, G, H, I, aK, aL, aM, aN, aO, aP, j, aQ int32
	var aR, aS, J, K, aT, L, aU, N, aV, aW, aX, aY, aZ, a0, v, a1 int32
	var a2, a3 int32
	var a4, w, a5, d, a6, a7, a8, a9, k, x, ba, y, O float64
	P = m.G1
	if P == 2 {
		goto f
	}
	n = l0
	o = l1
	w = float64(0)
g:
	W = m.G1
	if W == 2 {
		goto h
	}
	p = 0
i:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(p == z) != 0 {
		goto j
	}
	d = w
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	x = d
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	L = n
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = U
	o = V
	w = a4
	goto g
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	m.StepsLeft = b
	return 0
h:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto i
j:
	m.StepsLeft = b - 1
	a5 = Fn7647(m, o)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		O = w
		N = 0
		goto c
	}
	d = a5
	goto k
l:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(q) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(q) {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn12574(m, d, e)
	a = m.M
	b = m.StepsLeft
	a7 = *(*float64)(unsafe.Add(a, uint32(e)))
	a8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	a9 = Fn12609(m, a7, a8, ah&1)
	a = m.M
	b = m.StepsLeft
	k = a9
b:
	m.G0 = e + 16
	x = k
	goto m
q:
	if uint32(q) < 1044381696 {
		k = d
		goto b
	}
	m.StepsLeft = b - 1
	a6 = Fn12609(m, d, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	k = a6
	goto b
r:
	k = base.F64_sub(d, d)
	goto b
n:
	f = 0
	aj = m.G1
	if aj == 2 {
		goto s
	}
	y = x
	A = f
	B = f
	C = f
t:
	ar = m.G1
	if ar == 2 {
		goto u
	}
	r = f
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	h = A
	i = B
	t = C
x:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(r == E) != 0 {
		goto y
	}
	c = h
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	u = i
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
D:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	aT = m.G1
	if aT == K {
		O = x
		N = K
		goto c
	}
	L = J
	goto o
s:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ba = *(*float64)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = ba
	A = aq
	B = ao
	C = ap
	goto t
e:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = I
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*float64)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	J = 0
	goto d
u:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto v
w:
	az = m.G0
	s = az - 16
	m.G0 = s
	m.StepsLeft = b - 1
	D = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	aA = *(*int32)(unsafe.Add(a, _consts[57]))
	h = D
	i = aA
	t = s
	goto x
y:
	m.StepsLeft = b - 1
	aC = Fn5601(m, h, i, 4, 20)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		G = h
		H = i
		I = 0
		goto e
	}
	c = aC
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = y
	u = base.B2i32(c == 0)
	goto B
C:
	if u != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&8 != 0 {
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aI = m.G1
	if aI == F {
		G = c
		H = u
		I = F
		goto e
	}
	goto a
F:
	m.G0 = t + 16
	J = c
	goto d
p:
	m.StepsLeft = b
	return L
}
func Fn7338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, p, af, ag, q, r, ah, ai, aj, ak, al, am int32
	var an, s, ao, E, ap, aq, h, i, F, ar, j, as, at, au, av, aw int32
	var k, ax, ay, az, G, H, I, aA, aB, aC, aD, aE, aF, aG, t, aH int32
	var aI, u, J, aJ, l, n, v, aK, K, aL, aM, f, aN, w, aO, aP int32
	var aQ, L, aR, aS, N, O, P, aT, aU, aV, aW, aX, aY, o, aZ, a0 int32
	var a1, Q, R, a2, S, a3, T, a4, a5, a6, a7, a8, a9, x, ba, bb int32
	var bc int32
	var bd, y, be, c, g, d, z, e, U, V, bf, bg, W, X, A, B float64
	var C, bh, D, Y float64
	var Z int64
	aa = m.G1
	if aa == 2 {
		goto h
	}
	q = l0
	r = l1
	y = float64(0)
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	s = 0
k:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(s == E) != 0 {
		goto l
	}
	c = y
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	C = c
o:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	S = q
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = *(*float64)(unsafe.Add(a, uint32(p)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = af
	r = ag
	y = bd
	goto i
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = T
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = Y
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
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
	s = an
	goto k
l:
	m.StepsLeft = b - 1
	be = Fn7647(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		Y = y
		T = 0
		goto c
	}
	c = be
	goto m
n:
	Z = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto s
	}
	if uint32(h) <= 1071382527 {
		goto t
	}
	g = base.F64_abs(c)
	if uint32(h) <= 1072889855 {
		goto u
	}
	if uint32(h) <= 1073971199 {
		goto v
	}
	d = base.F64_div(float64(-1), g)
	i = 3
a:
	z = base.F64_mul(d, d)
	e = base.F64_mul(z, z)
	U = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	V = base.F64_mul(z, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto w
	}
	F = i << 3
	bf = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	bg = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	W = base.F64_sub(bf, base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_add(U, V)), bg), d))
	if Z < 0 {
		goto x
	}
	X = W
y:
	A = X
d:
	B = A
e:
	C = B
	goto o
s:
	if base.F64_ne(c, c) != 0 {
		A = c
		goto d
	}
	B = base.F64_copysign(float64(1.5707963267948966), c)
	goto e
t:
	if 1044381696 <= uint32(h) {
		d = c
		i = -1
		goto a
	}
	A = c
	goto d
u:
	if !(uint32(h) <= 1072037887) {
		d = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		i = 1
		goto a
	}
	d = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	i = 0
	goto a
v:
	d = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	i = 2
	goto a
w:
	B = base.F64_sub(d, base.F64_mul(d, base.F64_add(U, V)))
	goto e
x:
	X = base.F64_neg(W)
	goto y
p:
	j = 0
	as = m.G1
	if as == 2 {
		goto z
	}
	D = C
	G = j
	H = j
	I = j
A:
	aA = m.G1
	if aA == 2 {
		goto B
	}
	t = j
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	l = G
	n = H
	v = I
E:
	aK = m.G1
	K = 0
	if base.B2i32(aK == K)|base.B2i32(t == K) != 0 {
		goto F
	}
	f = l
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	w = n
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
K:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto L
	}
b:
	aS = m.G1
	if aS == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = 1
	a2 = m.G1
	if a2 == R {
		Y = C
		T = R
		goto c
	}
	S = Q
	goto q
z:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = *(*float64)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = bh
	G = az
	H = ax
	I = ay
	goto A
g:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*float64)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	Q = 0
	goto f
B:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	t = aG
	goto C
D:
	aI = m.G0
	u = aI - 16
	m.G0 = u
	m.StepsLeft = b - 1
	J = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	aJ = *(*int32)(unsafe.Add(a, _consts[57]))
	l = J
	n = aJ
	v = u
	goto E
F:
	m.StepsLeft = b - 1
	aL = Fn5601(m, l, n, 4, 20)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		N = l
		O = n
		P = 0
		goto g
	}
	f = aL
	goto G
H:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = D
	w = base.B2i32(f == 0)
	goto I
J:
	if w != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aP&8 != 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn10560(m, f)
	a = m.M
	b = m.StepsLeft
	L = 1
	aR = m.G1
	if aR == L {
		N = f
		O = w
		P = L
		goto g
	}
	goto b
M:
	m.G0 = v + 16
	Q = f
	goto f
r:
	m.StepsLeft = b
	return S
}
func Fn7339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, n, Y, Z, o, p, aa, ab, ac, ad, ae, af int32
	var ag, q, ah, z, ai, aj, ak, f, al, am, an, ao, ap, g, aq, ar int32
	var as, A, B, C, at, au, av, aw, ax, ay, az, r, aA, aB, s, D int32
	var aC, h, i, t, aD, E, aE, aF, c, aG, u, aH, aI, aJ, F, aK int32
	var aL, G, H, I, aM, aN, aO, aP, aQ, aR, j, aS, aT, aU, J, K int32
	var aV, L, aW, N, aX, aY, aZ, a0, a1, a2, v, a3, a4, a5 int32
	var a6, w, a7, k, d, O, a8, P, Q, e, R, x, a9, y, S float64
	var l int64
	T = m.G1
	if T == 2 {
		goto f
	}
	o = l0
	p = l1
	w = float64(0)
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	q = 0
i:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(q == z) != 0 {
		goto j
	}
	k = w
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	x = k
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	L = o
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = Y
	p = Z
	w = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = N
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn7647(m, p)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		S = w
		N = 0
		goto c
	}
	k = a7
	goto k
l:
	d = base.F64_abs(k)
	l = base.I64_reinterpret_f64(d)
	if 4603122931675955200 <= uint64(l) {
		goto q
	}
	if 4598272728187797504 <= uint64(l) {
		goto r
	}
	if uint64(l) < 4503599627370496 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn12587(m, base.F64_mul(d, float64(-2)))
	a = m.M
	b = m.StepsLeft
	e = base.F64_div(base.F64_neg(Q), base.F64_add(Q, float64(2)))
a:
	if base.I64_reinterpret_f64(k) < 0 {
		goto s
	}
	R = e
t:
	x = R
	goto m
q:
	if !(4626322721511309312 <= uint64(l)) {
		O = float64(2)
		m.StepsLeft = b - 1
		a8 = Fn12587(m, base.F64_add(d, d))
		a = m.M
		b = m.StepsLeft
		e = base.F64_sub(float64(1), base.F64_div(O, base.F64_add(a8, O)))
		goto a
	}
	e = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), d), float64(1))
	goto a
r:
	m.StepsLeft = b - 1
	P = Fn12587(m, base.F64_add(d, d))
	a = m.M
	b = m.StepsLeft
	e = base.F64_div(P, base.F64_add(P, float64(2)))
	goto a
s:
	R = base.F64_neg(e)
	goto t
n:
	f = 0
	al = m.G1
	if al == 2 {
		goto u
	}
	y = x
	A = f
	B = f
	C = f
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	r = f
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	h = A
	i = B
	t = C
z:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(r == E) != 0 {
		goto A
	}
	c = h
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	u = i
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
b:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	aV = m.G1
	if aV == K {
		S = x
		N = K
		goto c
	}
	L = J
	goto o
u:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	a9 = *(*float64)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = a9
	A = as
	B = aq
	C = ar
	goto v
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = I
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	J = 0
	goto d
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = az
	goto x
y:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	m.StepsLeft = b - 1
	D = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	h = D
	i = aC
	t = s
	goto z
A:
	m.StepsLeft = b - 1
	aE = Fn5601(m, h, i, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		G = h
		H = i
		I = 0
		goto e
	}
	c = aE
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = y
	u = base.B2i32(c == 0)
	goto D
E:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&8 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aK = m.G1
	if aK == F {
		G = c
		H = u
		I = F
		goto e
	}
	goto b
H:
	m.G0 = t + 16
	J = c
	goto d
p:
	m.StepsLeft = b
	return L
}
func Fn7341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, l, Z, aa, n, o, ab, ac, ad, ae, af, ag int32
	var ah, p, ai, z, aj, ak, q, al, g, am, an, ao, ap, aq, h, ar int32
	var as, at, A, B, C, au, av, aw, ax, ay, az, aA, r, aB, aC, s int32
	var D, aD, i, j, t, aE, E, aF, aG, c, aH, u, aI, aJ, aK, F int32
	var aL, aM, G, H, I, aN, aO, aP, aQ, aR, aS, k, aT, aU, aV, J int32
	var K, aW, L, aX, N, aY, aZ, a0, a1, a2, a3, v, a4, a5, a6 int32
	var a7, w, a8, d, e, a9, O, ba, P, Q, bb, f, R, x, bc, y float64
	var S float64
	var T int64
	U = m.G1
	if U == 2 {
		goto f
	}
	n = l0
	o = l1
	w = float64(0)
g:
	ab = m.G1
	if ab == 2 {
		goto h
	}
	p = 0
i:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(p == z) != 0 {
		goto j
	}
	d = w
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	x = d
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	L = n
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = Z
	o = aa
	w = a7
	goto g
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = S
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = b
	return 0
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto i
j:
	m.StepsLeft = b - 1
	a8 = Fn7647(m, o)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		S = w
		N = 0
		goto c
	}
	d = a8
	goto k
l:
	e = base.F64_abs(d)
	T = base.I64_reinterpret_f64(d)
	q = base.I32_wrap_i64(int64(uint64(T)>>52)) & 2047
	if 1049 <= uint32(q) {
		goto q
	}
	if 1024 <= uint32(q) {
		goto r
	}
	if uint32(q) < 997 {
		f = e
		goto b
	}
	P = base.F64_mul(d, d)
	Q = float64(1)
	m.StepsLeft = b - 1
	bb = Fn12598(m, base.F64_add(e, base.F64_div(P, base.F64_add(base.F64_sqrt(base.F64_add(P, Q)), Q))))
	a = m.M
	b = m.StepsLeft
	f = bb
b:
	if T < 0 {
		goto s
	}
	R = f
t:
	x = R
	goto m
q:
	m.StepsLeft = b - 1
	a9 = Fn12596(m, e)
	a = m.M
	b = m.StepsLeft
	f = base.F64_add(a9, float64(0.6931471805599453))
	goto b
r:
	O = float64(1)
	m.StepsLeft = b - 1
	ba = Fn12596(m, base.F64_add(base.F64_add(e, e), base.F64_div(O, base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), O))))))
	a = m.M
	b = m.StepsLeft
	f = ba
	goto b
s:
	R = base.F64_neg(f)
	goto t
n:
	g = 0
	am = m.G1
	if am == 2 {
		goto u
	}
	y = x
	A = g
	B = g
	C = g
v:
	au = m.G1
	if au == 2 {
		goto w
	}
	r = g
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	i = A
	j = B
	t = C
z:
	aE = m.G1
	E = 0
	if base.B2i32(aE == E)|base.B2i32(r == E) != 0 {
		goto A
	}
	c = i
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	u = j
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
F:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
a:
	aM = m.G1
	if aM == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = 1
	aW = m.G1
	if aW == K {
		S = x
		N = K
		goto c
	}
	L = J
	goto o
u:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	bc = *(*float64)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = bc
	A = at
	B = ar
	C = as
	goto v
e:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*float64)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 20
	J = 0
	goto d
w:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	r = aA
	goto x
y:
	aC = m.G0
	s = aC - 16
	m.G0 = s
	m.StepsLeft = b - 1
	D = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	aD = *(*int32)(unsafe.Add(a, _consts[57]))
	i = D
	j = aD
	t = s
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn5601(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		G = i
		H = j
		I = 0
		goto e
	}
	c = aF
	goto B
C:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = y
	u = base.B2i32(c == 0)
	goto D
E:
	if u != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aJ&8 != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	F = 1
	aL = m.G1
	if aL == F {
		G = c
		H = u
		I = F
		goto e
	}
	goto a
H:
	m.G0 = t + 16
	J = c
	goto d
p:
	m.StepsLeft = b
	return L
}
func Fn7343(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var al, am, an, ao, ap, s, aq, ar, t, u, as, at, au, av, aw, ax int32
	var ay, v, az, J, aA, aB, j, K, w, e, aC, k, aD, aE, aF, aG int32
	var aH, l, aI, aJ, aK, L, N, O, aL, aM, aN, aO, aP, aQ, aR, x int32
	var aS, aT, y, P, aU, n, o, z, aV, Q, aW, aX, f, aY, A, aZ int32
	var a0, a1, R, a2, a3, S, T, U, a4, a5, a6, a7, a8, a9, p, ba int32
	var bb, bc, V, W, bd, X, be, Y, bf, bg, bh, bi, bj, bk, B, bl int32
	var bm, bn int32
	var bo, C, bp, b, Z, q, r, aa, c, D, ab, g, ac, ad, ae, i float64
	var af, ag, E, ah, ai, aj, F, h, G, bq, H, ak float64
	var I int64
	al = m.G1
	if al == 2 {
		goto i
	}
	t = l0
	u = l1
	C = float64(0)
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	v = 0
l:
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(v == J) != 0 {
		goto m
	}
	b = C
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	G = b
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
	X = t
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*float64)(unsafe.Add(a, uint32(s)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aq
	u = ar
	C = bo
	goto j
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(B))) = t
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u
	*(*float64)(unsafe.Add(a, uint32(B)+8)) = ak
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = d
	return 0
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	v = ay
	goto l
m:
	m.StepsLeft = d - 1
	bp = Fn7647(m, u)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		ak = C
		Y = 0
		goto c
	}
	b = bp
	goto n
o:
	I = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(I)>>32)) & 2147483647
	if 1078159482 <= uint32(j) {
		goto t
	}
	if uint32(j) < 1071001155 {
		goto u
	}
	if 1072734897 < uint32(j) {
		goto d
	}
	if 0 <= I {
		goto v
	}
	w = -1
	q = float64(-1.9082149292705877e-10)
	r = base.F64_add(b, float64(0.6931471803691238))
e:
	aa = base.F64_sub(r, q)
	c = aa
	e = w
	D = base.F64_sub(base.F64_sub(r, aa), q)
w:
	ab = base.F64_mul(c, float64(0.5))
	g = base.F64_mul(c, ab)
	ac = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ad = base.F64_sub(float64(3), base.F64_mul(ac, ab))
	ae = base.F64_mul(g, base.F64_div(base.F64_sub(ac, ad), base.F64_sub(float64(6), base.F64_mul(c, ad))))
	if e == 0 {
		goto x
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(ae, D)), D), g)
	switch e + 1 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	ag = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if 57 <= uint32(e) {
		goto A
	}
	ai = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-e) << 52)
	if uint32(e) <= 19 {
		goto B
	}
	aj = base.F64_add(base.F64_sub(c, base.F64_add(i, ai)), float64(1))
C:
	F = base.F64_mul(aj, ag)
f:
	h = F
a:
	G = h
	goto p
u:
	if uint32(j) < 1016070144 {
		F = b
		goto f
	}
	c = b
	e = 0
	D = float64(0)
	goto w
d:
	K = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	Z = base.F64_convert_i32_s(K)
	w = K
	q = base.F64_mul(Z, float64(1.9082149292705877e-10))
	r = base.F64_add(b, base.F64_mul(Z, float64(-0.6931471803691238)))
	goto e
t:
	if base.F64_ne(b, b) != 0 {
		F = b
		goto f
	}
	if I < 0 {
		goto D
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto d
	}
	h = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
D:
	h = float64(-1)
	goto a
v:
	w = 1
	q = float64(1.9082149292705877e-10)
	r = base.F64_add(b, float64(-0.6931471803691238))
	goto e
x:
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, ae), g))
	goto a
z:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto E
	}
	af = base.F64_sub(c, i)
	h = base.F64_add(base.F64_add(af, af), float64(1))
	goto a
y:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, i), float64(0.5)), float64(-0.5))
	goto a
E:
	h = base.F64_mul(base.F64_sub(i, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
A:
	E = base.F64_add(base.F64_sub(c, i), float64(1))
	if e == 1024 {
		goto F
	}
	ah = base.F64_mul(E, ag)
G:
	h = base.F64_add(ah, float64(-1))
	goto a
F:
	ah = base.F64_mul(base.F64_add(E, E), float64(8.98846567431158e+307))
	goto G
B:
	aj = base.F64_add(base.F64_sub(float64(1), ai), base.F64_sub(c, i))
	goto C
q:
	k = 0
	aD = m.G1
	if aD == 2 {
		goto H
	}
	H = G
	L = k
	N = k
	O = k
I:
	aL = m.G1
	if aL == 2 {
		goto J
	}
	x = k
K:
	aS = m.G1
	if aS == 0 {
		goto L
	}
	n = L
	o = N
	z = O
M:
	aV = m.G1
	Q = 0
	if base.B2i32(aV == Q)|base.B2i32(x == Q) != 0 {
		goto N
	}
	f = n
O:
	aY = m.G1
	if aY == 0 {
		goto P
	}
	A = o
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
S:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(x == 1) != 0 {
		goto T
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 1
	bd = m.G1
	if bd == W {
		ak = G
		Y = W
		goto c
	}
	X = V
	goto r
H:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	bq = *(*float64)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = bq
	L = aK
	N = aI
	O = aJ
	goto I
h:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	V = 0
	goto g
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	x = aR
	goto K
L:
	aT = m.G0
	y = aT - 16
	m.G0 = y
	m.StepsLeft = d - 1
	P = Fn11093(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	aU = *(*int32)(unsafe.Add(a, _consts[57]))
	n = P
	o = aU
	z = y
	goto M
N:
	m.StepsLeft = d - 1
	aW = Fn5601(m, n, o, 4, 20)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		S = n
		T = o
		U = 0
		goto h
	}
	f = aW
	goto O
P:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = H
	A = base.B2i32(f == 0)
	goto Q
R:
	if A != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a0&8 != 0 {
		goto b
	}
	goto S
T:
	m.StepsLeft = d - 1
	Fn10560(m, f)
	a = m.M
	d = m.StepsLeft
	R = 1
	a2 = m.G1
	if a2 == R {
		S = f
		T = A
		U = R
		goto h
	}
	goto b
U:
	m.G0 = z + 16
	V = f
	goto g
s:
	m.StepsLeft = d
	return X
}
func Fn7349(m *base.Module, l0 int32, l1 int32) int32 {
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
	bd = Fn7647(m, p)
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
	m.StepsLeft = b - 1
	H = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	aI = *(*int32)(unsafe.Add(a, _consts[57]))
	i = H
	j = aI
	u = t
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn5601(m, i, j, 4, 20)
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
	Fn10560(m, d)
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
func Fn7352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, W, X, n, Y, Z, o, p, aa, ab, ac, ad, ae, af int32
	var ag, q, ah, A, ai, aj, B, f, ak, g, al, am, an, ao, ap, h int32
	var aq, ar, as, C, D, E, at, au, av, aw, ax, ay, az, r, aA, aB int32
	var s, F, aC, i, j, t, aD, G, aE, aF, e, aG, u, aH, aI, aJ int32
	var H, aK, aL, I, J, K, aM, aN, aO, aP, aQ, aR, k, aS, aT, aU int32
	var L, N, aV, O, aW, P, aX, aY, aZ, a0, a1, a2, v, a3, a4, a5 int32
	var a6, w, a7, c, d, a8, x, Q, l, y, a9, z, R float64
	var S int64
	T = m.G1
	if T == 2 {
		goto f
	}
	o = l0
	p = l1
	w = float64(0)
g:
	aa = m.G1
	if aa == 2 {
		goto h
	}
	q = 0
i:
	ah = m.G1
	A = 0
	if base.B2i32(ah == A)|base.B2i32(q == A) != 0 {
		goto j
	}
	c = w
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	y = c
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	O = o
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = Y
	p = Z
	w = a6
	goto g
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*float64)(unsafe.Add(a, uint32(v)+8)) = R
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto i
j:
	m.StepsLeft = b - 1
	a7 = Fn7647(m, p)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		R = w
		P = 0
		goto c
	}
	c = a7
	goto k
l:
	S = base.I64_reinterpret_f64(c)
	B = base.I32_wrap_i64(int64(uint64(S) >> 32))
	f = B & 2147483647
	if 2146435072 <= uint32(f) {
		goto q
	}
	if uint32(f) <= 1072365567 {
		goto r
	}
	if uint32(f) <= 1075314687 {
		goto s
	}
	x = float64(1)
t:
	if S < 0 {
		goto u
	}
	Q = x
v:
	l = Q
b:
	y = l
	goto m
q:
	l = base.F64_add(base.F64_div(float64(1), c), base.F64_convert_i32_s(1-int32(uint32(B)>>30)&2))
	goto b
r:
	if !(uint32(f) <= 1043333119) {
		d = base.F64_mul(c, c)
		l = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))), c)
		goto b
	}
	l = base.F64_mul(base.F64_add(base.F64_mul(c, float64(8)), base.F64_mul(c, float64(1.0270333367641007))), float64(0.125))
	goto b
s:
	m.StepsLeft = b - 1
	a8 = Fn12580(m, f, c)
	a = m.M
	b = m.StepsLeft
	x = base.F64_sub(float64(1), a8)
	goto t
u:
	Q = base.F64_neg(x)
	goto v
n:
	g = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	z = y
	C = g
	D = g
	E = g
x:
	at = m.G1
	if at == 2 {
		goto y
	}
	r = g
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	i = C
	j = D
	t = E
B:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(r == G) != 0 {
		goto C
	}
	e = i
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
	u = j
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
H:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
a:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aV = m.G1
	if aV == N {
		R = y
		P = N
		goto c
	}
	O = L
	goto o
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	a9 = *(*float64)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = a9
	C = as
	D = aq
	E = ar
	goto x
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*float64)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	L = 0
	goto d
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = az
	goto z
A:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	m.StepsLeft = b - 1
	F = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	i = F
	j = aC
	t = s
	goto B
C:
	m.StepsLeft = b - 1
	aE = Fn5601(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		I = i
		J = j
		K = 0
		goto e
	}
	e = aE
	goto D
E:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = z
	u = base.B2i32(e == 0)
	goto F
G:
	if u != 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aI&8 != 0 {
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	aK = m.G1
	if aK == H {
		I = e
		J = u
		K = H
		goto e
	}
	goto a
J:
	m.G0 = t + 16
	L = e
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn7353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, Z, o, aa, ab, p, q, ac, ad, ae, af, ag, ah int32
	var ai, r, aj, A, ak, al, B, f, am, h, an, ao, ap, aq, ar, i int32
	var as, at, au, C, D, E, av, aw, ax, ay, az, aA, aB, s, aC, aD int32
	var t, F, aE, j, k, u, aF, G, aG, aH, e, aI, v, aJ, aK, aL int32
	var H, aM, aN, I, J, K, aO, aP, aQ, aR, aS, aT, l, aU, aV, aW int32
	var L, N, aX, O, aY, P, aZ, a0, a1, a2, a3, a4, w, a5, a6, a7 int32
	var a8, x, a9, c, d, Q, R, S, T, g, y, ba, z, U float64
	var n int64
	V = m.G1
	if V == 2 {
		goto f
	}
	p = l0
	q = l1
	x = float64(0)
g:
	ac = m.G1
	if ac == 2 {
		goto h
	}
	r = 0
i:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(r == A) != 0 {
		goto j
	}
	c = x
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	y = c
m:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	O = p
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aa
	q = ab
	x = a8
	goto g
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = U
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	m.StepsLeft = b
	return 0
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	r = ai
	goto i
j:
	m.StepsLeft = b - 1
	a9 = Fn7647(m, q)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		U = x
		P = 0
		goto c
	}
	c = a9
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
	T = float64(2)
u:
	g = T
a:
	y = g
	goto m
q:
	g = base.F64_add(base.F64_div(float64(1), c), base.F64_convert_i32_u(int32(uint32(B)>>30)&2))
	goto a
r:
	if uint32(f) <= 1013972991 {
		goto v
	}
	d = base.F64_mul(c, c)
	Q = base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))
	if base.B2i32(1070596095 < uint32(f))&base.B2i32(0 <= n) == 0 {
		goto w
	}
	g = base.F64_sub(float64(0.5), base.F64_add(base.F64_mul(c, Q), base.F64_add(c, float64(-0.5))))
	goto a
v:
	g = base.F64_sub(float64(1), c)
	goto a
w:
	g = base.F64_sub(float64(1), base.F64_add(base.F64_mul(c, Q), c))
	goto a
s:
	m.StepsLeft = b - 1
	R = Fn12580(m, f, c)
	a = m.M
	b = m.StepsLeft
	if 0 <= n {
		goto x
	}
	S = base.F64_sub(float64(2), R)
y:
	g = S
	goto a
x:
	S = R
	goto y
t:
	T = float64(0)
	goto u
n:
	h = 0
	an = m.G1
	if an == 2 {
		goto z
	}
	z = y
	C = h
	D = h
	E = h
A:
	av = m.G1
	if av == 2 {
		goto B
	}
	s = h
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	j = C
	k = D
	u = E
E:
	aF = m.G1
	G = 0
	if base.B2i32(aF == G)|base.B2i32(s == G) != 0 {
		goto F
	}
	e = j
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	v = k
I:
	aJ = m.G1
	if aJ == 0 {
		goto J
	}
K:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
b:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 1
	aX = m.G1
	if aX == N {
		U = y
		P = N
		goto c
	}
	O = L
	goto o
z:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ar)))
	ba = *(*float64)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = ba
	C = au
	D = as
	E = at
	goto A
e:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = K
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*float64)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	L = 0
	goto d
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	s = aB
	goto C
D:
	aD = m.G0
	t = aD - 16
	m.G0 = t
	m.StepsLeft = b - 1
	F = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	aE = *(*int32)(unsafe.Add(a, _consts[57]))
	j = F
	k = aE
	u = t
	goto E
F:
	m.StepsLeft = b - 1
	aG = Fn5601(m, j, k, 4, 20)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		I = j
		J = k
		K = 0
		goto e
	}
	e = aG
	goto G
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = z
	v = base.B2i32(e == 0)
	goto I
J:
	if v != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aK&8 != 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	H = 1
	aM = m.G1
	if aM == H {
		I = e
		J = v
		K = H
		goto e
	}
	goto b
M:
	m.G0 = u + 16
	L = e
	goto d
p:
	m.StepsLeft = b
	return O
}
func Fn7365(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, w, x, y, z, h, A, B, i, j, C, D, E, F, G int32
	var H, I, k, J, K, l, L, n, d, c, N, O, o, P, Q, R int32
	var S, T, p, U, V, g, e, W, X, Y, Z, aa, ab, ac, q, ad int32
	var ae, r, af, s, ag, ah, ai, aj, ak, al, am, an, t, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, u, aA, aB, aC int32
	f = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	i = f
	j = f
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	k = f
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	d = i
	c = j
f:
	N = m.G1
	if N == 0 {
		goto g
	}
h:
	O = m.G1
	o = 0
	if base.B2i32(O == o)|base.B2i32(k == o) != 0 {
		goto i
	}
j:
	as = m.G1
	if as == 0 {
		goto k
	}
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = B
	j = A
	goto b
n:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	m.StepsLeft = b
	return 0
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = I
	goto d
e:
	K = m.G0
	l = K - 16
	m.G0 = l
	if uint32(l0) <= 111 {
		goto o
	}
	n = 0
p:
	d = n
	c = l
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[70])))
	n = L
	goto p
g:
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto h
i:
	P = m.G1
	if P == 2 {
		goto q
	}
	g = 25296986
	e = c
r:
	W = m.G1
	if W == 2 {
		goto s
	}
	q = 0
t:
	ad = m.G1
	if ad == 0 {
		goto u
	}
v:
	af = m.G1
	s = 0
	if base.B2i32(af == s)|base.B2i32(q == s) != 0 {
		goto w
	}
x:
	ah = m.G1
	if ah == 0 {
		goto y
	}
z:
	ar = m.G1
	if ar == 1 {
		goto n
	}
	goto j
q:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 8
	T = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = U
	e = V
	goto r
A:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 8
	goto z
s:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	q = ac
	goto t
u:
	ae = m.G0
	r = ae - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	goto v
w:
	m.StepsLeft = b - 1
	Fn5064(m, g, e)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto A
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
}
func Fn7367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, f, t, u, v, g, c, j, w, d, x int32
	var y, z, A, B, C, D, E, k, F, G, e, H, I, l, J, n int32
	var K, L, N, O, P, Q, h, R, S, T int32
	i = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	g = l0
	c = l1
	j = i
b:
	w = m.G1
	if w != 0 {
		goto c
	}
	d = c<<2 + 8
d:
	x = m.G1
	y = m.G1
	if y == 2 {
		goto e
	}
	k = i
f:
	if base.B2i32(x == 0)|base.B2i32(k == 0) != 0 {
		goto g
	}
	e = d
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = t
	c = u
	j = v
	goto b
c:
	d = j
	goto d
e:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto f
g:
	m.StepsLeft = b - 1
	F = Fn5775(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	e = F
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	l = I + 8
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	n = e + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	m.StepsLeft = b
	return n
}
func Fn7431(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, I, J, K, L, N, t, O, P, g, u, Q, R, S, T, U int32
	var V, W, v, X, Y, l, h, Z, w, n, aa, ab, ac, ad, ae, e int32
	var af, ag, ah, ai, aj, ak, d, i, o, j, x, y, al, am, an, ao int32
	var ap, aq, ar, z, as, at, A, k, b, au, B, av, C, p, q, D int32
	var aw, E, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, f, aJ int32
	var aK, aL, aM, aN, F, G, aO, r, aP, aQ, aR, aS, aT, aU, aV, H int32
	var aW, aX, aY int32
	var aZ float64
	_ = ax
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	g = l0
	u = s
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	v = s
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	h = u
h:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(v == w) != 0 {
		goto i
	}
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = O
	u = P
	goto d
l:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	v = W
	goto f
g:
	Y = m.G0
	l = Y - 16
	m.G0 = l
	aZ = *(*float64)(unsafe.Add(a, uint32(l1+12)))
	*(*float64)(unsafe.Add(a, uint32(l))) = aZ
	h = l
	goto h
i:
	n = 0
	aa = m.G1
	if aa == 2 {
		goto m
	}
	d = g
	i = 24
	o = 25252813
	j = h
	x = n
	y = n
n:
	al = m.G1
	if al == 2 {
		goto o
	}
	z = n
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	k = x
	b = y
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	q = i
	D = k
t:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(z == E) != 0 {
		goto u
	}
v:
	az = m.G1
	if az == 0 {
		goto w
	}
a:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		goto l
	}
	goto j
m:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = af
	i = ag
	o = ah
	j = ai
	x = ak
	y = aj
	goto n
y:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 24
	goto b
o:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto p
q:
	at = m.G0
	A = at - 32
	m.G0 = A
	k = base.B2i32(d == 0)
	b = A
	goto r
s:
	if k == 0 {
		goto z
	}
	B = k
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	av = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4427
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if d != 0 {
		goto B
	}
	p = C
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = b + 4
	D = B
	goto t
z:
	if i <= 0 {
		goto a
	}
	B = -1
	goto A
B:
	p = i - 1
	goto C
u:
	m.StepsLeft = c - 1
	ax = Fn9360(m, q, o, j)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto y
	}
	goto v
w:
	if d == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	goto a
x:
	m.G0 = b + 32
	goto b
k:
	F = 32
	m.StepsLeft = c - 1
	G = Fn12668(m, g, F)
	a = m.M
	c = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO == F {
		goto D
	}
	r = 0
E:
	if r != 0 {
		goto F
	}
G:
	m.G0 = h + 16
	m.StepsLeft = c
	return g
D:
	r = G
	goto E
F:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aP)
	goto G
}
func Fn7439(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, S, T, y, z, k, l, A, n, o, U, V, f, g, B, C int64
	var W, X, Y, Z, aa, p, ab, h, ac, ad, ae, af, ag, ah, ai, D int32
	var aj, q, E, r, ak, F, s, al, am, an, ao, ap, i, aq, ar, t int32
	var G, as, at, au, av, aw, ax, ay, H, az, aA, u, aB, I, J, aC int32
	var aD, b, aE, K, L, aF, d, N, O, P, Q, e, aG, aH, aI, aJ int32
	var aK, aL, j, aM, aN, aO, v, aP, R, aQ, aR, aS, aT, aU, aV, aW int32
	var w, aX, aY, aZ int32
	x = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	h = l0
	y = x
	z = x
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	D = 0
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	r = h
	n = y
	o = z
h:
	ak = m.G1
	F = 0
	if base.B2i32(ak == F)|base.B2i32(D == F) != 0 {
		goto i
	}
	R = r
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int64)(unsafe.Add(a, uint32(p)+4))
	T = *(*int64)(unsafe.Add(a, uint32(p)+12))
	h = ab
	y = T
	z = S
	goto d
l:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = n
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	m.StepsLeft = c
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	D = ai
	goto f
g:
	k = *(*int64)(unsafe.Add(a, uint32(h)))
	l = *(*int64)(unsafe.Add(a, uint32(h)+8))
	A = 0
	if l == A {
		goto m
	}
	q = base.B2i32(l != A)
n:
	if q == 0 {
		goto o
	}
	r = q
	n = l
	o = k
	goto h
m:
	q = base.B2i32(1073741823 < uint64(k))
	goto n
o:
	E = 1
	m.StepsLeft = c
	return base.I32_wrap_i64(k)<<(uint(E)%32) | E
i:
	s = 0
	al = m.G1
	if al == 2 {
		goto p
	}
	f = o
	g = n
	t = s
	G = s
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	H = s
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	u = G
u:
	aB = m.G1
	I = 0
	if base.B2i32(aB == I)|base.B2i32(H == I) != 0 {
		goto v
	}
	b = t
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aP = m.G1
	if aP == 1 {
		goto l
	}
	R = v
	goto j
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ap)))
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	V = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+20))
	f = U
	g = V
	t = ar
	G = aq
	goto q
y:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(j))) = f
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 24
	v = 0
	goto a
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = ay
	goto s
t:
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	u = aA
	goto u
v:
	J = 1
	m.StepsLeft = c - 1
	aC = Fn4174(m, u, 4, J)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == J {
		goto y
	}
	b = aC
	goto w
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = K & 16384
	if L != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = aF
A:
	N = base.I32_wrap_i64(f)
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	B = 32
	C = int64(uint64(g) >> (uint(B) % 64))
	*(*uint32)(unsafe.Add(a, uint32(d+12))) = uint32(C)
	O = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(d+8))) = O
	P = 4
	Q = base.I32_wrap_i64(int64(uint64(f) >> (uint(B) % 64)))
	*(*int32)(unsafe.Add(a, uint32(d+P))) = Q
	if C != 0 {
		e = P
		goto b
	}
	if O != 0 {
		e = 3
		goto b
	}
	if Q != 0 {
		e = 2
		goto b
	}
	e = base.B2i32(N != 0)
b:
	if L != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	v = b
	goto a
z:
	d = b + 12
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-16744449 | e<<15
	v = b
	goto a
k:
	m.StepsLeft = c
	return R
}
func Fn7500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, k, v, w, c, e, x, y, z, A, B, C int32
	var D, f, E, l, F, G, d, H, I, n, J, g, K, L, N, o int32
	var O, h, i, j, P, Q, R, S, T, U, p, V, W, X int32
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	e = l1
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	f = 0
e:
	E = m.G1
	l = 0
	if base.B2i32(E == l)|base.B2i32(f == l) != 0 {
		goto f
	}
	d = e
g:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(f == 1) != 0 {
		goto h
	}
	g = c
i:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(f == 2) != 0 {
		goto j
	}
	o = g
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = v
	e = w
	goto c
a:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	f = D
	goto e
f:
	m.StepsLeft = b - 1
	F = Fn7627(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		h = c
		i = e
		j = 0
		goto a
	}
	d = F
	goto g
h:
	m.StepsLeft = b - 1
	I = Fn7468(m, c, d)
	a = m.M
	b = m.StepsLeft
	n = 1
	J = m.G1
	if J == n {
		h = c
		i = d
		j = n
		goto a
	}
	g = I
	goto i
j:
	m.StepsLeft = b - 1
	L = Fn7461(m, g, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		h = g
		i = d
		j = 2
		goto a
	}
	o = L
	goto k
l:
	m.StepsLeft = b
	return o
}
func Fn7546(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, o, p, q, r, s, g, t, u, h, b, v, w, x, y, z int32
	var A, B, i, C, d, j, D, E, F, k, G, H, l, e, I, J int32
	var K, L, N, O, P, n, Q, R, S int32
	f = 0
	o = m.G1
	if o == 2 {
		goto b
	}
	h = l0
	b = l1
c:
	v = m.G1
	if v == 2 {
		goto d
	}
	i = f
e:
	C = m.G1
	if C == 0 {
		goto f
	}
	d = h
	j = f
g:
	D = m.G1
	if D == 0 {
		goto h
	}
i:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(i == k) != 0 {
		goto j
	}
	l = d
k:
	e = l
a:
	I = m.G1
	if I == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = t
	b = u
	goto c
m:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = c
	return 0
d:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = B
	goto e
f:
	if b&1 == 0 {
		d = 2
		j = base.B2i32(b == 0)
		goto g
	}
	m.StepsLeft = c
	return 0 - b
h:
	if j != 0 {
		e = d
		goto a
	}
	if b&2 != 0 {
		e = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E&31 != 10 {
		e = d
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	G = Fn4247(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto m
	}
	l = G
	goto k
l:
	m.StepsLeft = c
	return e
}
func Fn7551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, I, J, K, L, N, r, O, P, s, c, Q, R, S, T, U int32
	var V, W, t, X, k, u, Y, g, Z, l, aa, v, w, ab, ac, ad int32
	var ae, af, x, ag, ah, h, n, ai, aj, ak, al, am, an, ao, o, ap int32
	var y, aq, ar, d, as, z, at, i, au, j, av, aw, e, ax, A, ay int32
	var B, C, D, E, az, aA, aB, aC, aD, aE, F, aF, aG, aH, p, aI int32
	var G, f, aJ, aK, aL, aM, aN, aO, aP, H, aQ, aR, aS int32
	q = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	s = l0
	c = l1
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	t = q
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	k = s
	u = q
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	l = k
k:
	aa = m.G1
	v = 0
	if base.B2i32(aa == v)|base.B2i32(t == v) != 0 {
		goto l
	}
	G = l
m:
	f = G
a:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 8
	N = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = O
	c = P
	goto e
o:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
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
	t = W
	goto g
h:
	k = 9
	u = c & 1
	goto i
j:
	if u != 0 {
		f = k
		goto a
	}
	g = 2
	if c == 0 {
		f = g
		goto a
	}
	if c&2 != 0 {
		f = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 10 {
		f = g
		goto a
	}
	l = g
	goto k
l:
	w = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	h = c
	n = w
q:
	ai = m.G1
	if ai == 2 {
		goto r
	}
	o = w
s:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(o == y) != 0 {
		goto t
	}
	d = h
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	i = n
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	e = i
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		goto o
	}
	G = p
	goto m
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = ag
	n = ah
	goto q
c:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	p = 0
	goto b
r:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto s
t:
	m.StepsLeft = b - 1
	aq = Fn4282(m, h)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		C = h
		D = n
		E = 0
		goto c
	}
	d = aq
	goto u
v:
	if !(uint32(d) <= 1073741823) {
		at = *(*int32)(unsafe.Add(a, _consts[10]))
		i = at
		goto w
	}
	z = 1
	p = d<<(uint(z)%32) | z
	goto b
x:
	j = 1
	m.StepsLeft = b - 1
	av = Fn4174(m, i, j, j)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == j {
		C = d
		D = i
		E = j
		goto c
	}
	e = av
	goto y
z:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A&16384 != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	B = 1
B:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = B
	p = e
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = A&-16744449 | 32768
	B = d
	goto B
n:
	m.StepsLeft = b
	return f
}
func Fn7577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, f, c, j, y, z, A int32
	var B, C, D, E, k, F, G, g, d, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	c = l1
	j = i
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = i
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	c = w
	j = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	I = Fn10834(m, f, 140, n, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == n {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = d + 16
	if o&-3 != 0 {
		goto k
	}
	p = 6
l:
	m.StepsLeft = b
	return p
k:
	p = 0
	goto l
}
func Fn7656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, f, c, j, y, z, A int32
	var B, C, D, E, k, F, G, g, d, H, l, n, I, J, o, K int32
	var p, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	c = l1
	j = i
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = i
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = j
f:
	H = m.G1
	l = 0
	if base.B2i32(H == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	c = w
	j = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto d
e:
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	d = g
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	I = Fn10834(m, f, 143, n, d)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == n {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = d + 16
	if o&-3 != 0 {
		goto k
	}
	p = 6
l:
	m.StepsLeft = b
	return p
k:
	p = 0
	goto l
}
func Fn7685(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, z, A, B, C, D, f, E, F, G, c, t, u, H, I, J int32
	var K, L, N, O, v, P, Q, g, h, R, i, w, S, T, d, j int32
	var U, k, V, x, W, X, Y, Z, aa, l, ab, ac, ad, n, o, p int32
	var ae, af, ag, ah, ai, aj, ak, al, y, q, am, an, ao, ap, aq, ar int32
	var as, at, au, r, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, s int32
	var aG, aH, aI int32
	_ = am
	e = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	t = e
	u = e
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	v = e
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	d = t
	j = u
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	k = j
j:
	V = m.G1
	x = 0
	if base.B2i32(V == x)|base.B2i32(v == x) != 0 {
		goto k
	}
a:
	az = m.G1
	if az == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = E
	t = G
	u = F
	goto d
m:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 12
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
	v = O
	goto f
g:
	Q = m.G0
	g = 16
	h = Q - g
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	R = m.G0
	i = R - g
	m.G0 = i
	m.StepsLeft = b - 1
	w = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	S = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b - 1
	T = Fn10781(m, S)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + g
	d = h
	j = base.B2i32(base.B2i32(T != 0) == 0)
	goto h
i:
	if j != 0 {
		goto a
	}
	k = d + 12
	goto j
k:
	W = m.G1
	if W == 2 {
		goto n
	}
	n = 1
	o = k
	p = c
o:
	ae = m.G1
	af = m.G1
	if af == 2 {
		goto p
	}
	y = 0
q:
	if base.B2i32(ae == 0)|base.B2i32(y == 0) != 0 {
		goto r
	}
s:
	ao = m.G1
	if ao == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		goto m
	}
	goto a
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = ab
	o = ac
	p = ad
	goto o
t:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = q
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	goto b
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	y = al
	goto q
r:
	q = 0
	m.StepsLeft = b - 1
	am = Fn11058(m, p, q, n, o, q)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto t
	}
	goto s
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn7937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var p, q, r, h, i, c, s, t, d, j, E, F, G, k, u, H int32
	var l, v, I, w, e, x, f, g, y, J, z, n, K, A, B, L int32
	var o, C, N, D int32
	p = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	r = *(*int32)(unsafe.Add(b, uint32(p+4)))
	if r == 0 {
		x = q
		goto b
	}
	h = q
	i = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(i+12)))
	if 2 <= uint32(c) {
		goto g
	}
	if c != 1 {
		f = h
		g = i
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+236)))
	d = 0
	if t == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(t+4)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j+86))))
	if E&32 != 0 {
		goto h
	}
	k = j
i:
	u = *(*int32)(unsafe.Add(b, uint32(k+8)))
	if u == 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(k+24)))
	l = H
	v = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(l)))
	if l1 != I {
		goto k
	}
	e = 1
a:
	m.StepsLeft = a
	return e
c:
	if uint32(f) < 2 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if y <= 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	z = y
	n = J
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(n)))
	if l1 == K {
		goto m
	}
	A = z - 1
	if A != 0 {
		z = A
		n = n + 4
		goto l
	}
d:
	if uint32(g) < 2 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if B <= 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(g)))
	o = L
	C = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(o)))
	if l1 == N {
		goto o
	}
	D = C - 1
	if D != 0 {
		o = o + 4
		C = D
		goto n
	}
e:
	m.StepsLeft = a
	return 0
b:
	f = x
	g = 0
	goto c
g:
	s = *(*int32)(unsafe.Add(b, uint32(h+12)))
	if c != 0 {
		h = s
		i = c
		goto f
	}
	x = s
	goto b
h:
	F = *(*int32)(unsafe.Add(b, uint32(j+108)))
	G = *(*int32)(unsafe.Add(b, uint32(F+4)))
	k = G
	goto i
k:
	w = v - 1
	if w != 0 {
		l = l + 4
		v = w
		goto j
	}
	e = d
	goto a
m:
	m.StepsLeft = a
	return 1
o:
	m.StepsLeft = a
	return 1
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, c, v, w, x, y, d, g, h, l, z int32
	var A, B, C, D, E, F, n, G, H, I, e, i, j, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, f, U, V, W int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	g = l1
	h = l2
	l = k
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = k
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	e = d
	i = h
	j = l
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = e
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v
	g = w
	h = x
	l = y
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(d+148)))
	I = *(*int32)(unsafe.Add(a, uint32(d+144)))
	e = I
	i = h & 255
	j = H
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn8766(m, g, i, j, e)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn8047(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, u, v, e, w, x, y, k, l, n, z, A, B int32
	var C, D, E, F, o, G, H, f, g, I, d, h, i, J, p, K int32
	var L, q, N, O, P, Q, R, S, T, j, U, V, W int32
	c = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	k = c
	l = c
	n = c
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = c
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	d = k
	h = l
	i = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = y
	l = w
	n = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = m.G0
	f = H - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	d = g
	h = f
	i = I
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn11112(m, d, i)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, A, k, f, g, h, i int32
	var B, C, D, E, F, G, H, l, I, J, n, j, o, K, L, e int32
	var N, p, O, P, q, Q, R, S, T, U, V, W, d, X, Y, Z int32
	r = m.G1
	if r == 2 {
		goto a
	}
	k = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = 0
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	e = k
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(l == p) != 0 {
		goto g
	}
	q = e
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 20
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = w
	f = x
	g = y
	h = z
	i = A
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = b
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	l = H
	goto d
e:
	J = m.G0
	n = 16
	j = J - n
	m.G0 = j
	m.StepsLeft = b - 1
	o = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	L = Fn10780(m, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + n
	e = base.B2i32(L != 0)
	goto f
g:
	m.StepsLeft = b - 1
	O = Fn8068(m, g, h, f, i, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	q = O
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn8140(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, T, U, V, W, X, A, Y, Z, n, B, aa, ab, ac, ad, ae int32
	var af, ag, C, ah, ai, h, aj, D, i, ak, al, am, an, ao, d, ap int32
	var aq, ar, as, at, au, o, j, p, f, q, E, av, aw, ax, ay, az int32
	var aA, aB, r, aC, aD, c, s, k, t, g, aE, F, u, aF, G, H int32
	var aG, aH, v, aI, I, w, x, aJ, aK, J, aL, K, aM, L, N, O int32
	var P, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV, Q, aW, l, aX, R int32
	var aY, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, S, a8, a9, ba int32
	z = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	n = l0
	B = z
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	C = z
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	h = B
h:
	aj = m.G1
	D = 0
	if base.B2i32(aj == D)|base.B2i32(C == D) != 0 {
		goto i
	}
	l = h
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = Y
	B = Z
	goto d
l:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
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
	C = ag
	goto f
g:
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	h = ai
	goto h
i:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto m
	}
	o = h
	j = 3201
	p = i
	f = 3817
	q = n
	E = i
n:
	av = m.G1
	if av == 2 {
		goto o
	}
	r = i
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	k = o
	t = p
	g = E
r:
	aE = m.G1
	if k != 0 {
		goto s
	}
	F = 1
t:
	u = 0
	aF = m.G1
	if base.B2i32(aF == u)|base.B2i32(r == u) != 0 {
		goto u
	}
	G = u
v:
	if G != 0 {
		goto w
	}
	v = t
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	w = k
	x = j
z:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	K = f
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aW = m.G1
	if aW == 1 {
		goto l
	}
	l = Q
	goto j
m:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = ap
	j = aq
	p = ar
	f = as
	q = at
	E = au
	goto n
b:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = P
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	Q = 0
	goto a
o:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	r = aB
	goto p
q:
	aD = m.G0
	c = aD - 32
	m.G0 = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	k = base.B2i32(f == s)
	t = s
	g = c
	goto r
s:
	F = aE
	goto t
u:
	G = F
	goto v
w:
	H = 0
	m.StepsLeft = b - 1
	aG = Fn8050(m, f, q, H, -1)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		L = k
		N = j
		O = t
		P = H
		goto b
	}
	v = aG
	goto x
y:
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = I
	w = g + 8
	x = I
	goto z
A:
	m.StepsLeft = b - 1
	aK = Fn11041(m, 5019, w, v, x)
	a = m.M
	b = m.StepsLeft
	J = 1
	aL = m.G1
	if aL == J {
		L = w
		N = x
		O = v
		P = J
		goto b
	}
	K = aK
	goto B
C:
	m.G0 = g + 32
	Q = K
	goto a
k:
	R = l + 20
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if aY&1 == 0 {
		goto D
	}
	y = R
E:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a1 = a0 | 256
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(a1)
	m.StepsLeft = b
	return l
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	y = aZ
	goto E
}
func Fn8169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, ai, aj, k, ak, al, am, an, ao, ap, aq, J int32
	var ar, K, as, at, l, au, L, av, z, aw, N, ax, ay, n, az, O int32
	var e, aA, aB, aC, aD, aE, f, aF, aG, aH, aI, aJ, A, B, P, C int32
	var D, aK, aL, aM, aN, aO, aP, aQ, g, aR, aS, Q, h, aT, R, aU int32
	var aV, c, aW, S, T, i, U, E, aX, F, aY, aZ, a0, o, p, d int32
	var a1, a2, V, a3, W, a4, G, a5, q, X, a6, H, Y, Z, r, s int32
	var t, a7, a8, a9, I, ba, bb, bc, bd, u, v, w, x, y, be, bf int32
	var bg, bh, bi, bj, j, bk, bl, bm, aa, bn, ab, bo, bp, bq, br, bs int32
	var bt, ac, bu, bv, bw, bx, by int32
	_ = bb
	ad = m.G1
	if ad == 2 {
		goto d
	}
	k = l0
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	J = 0
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	n = k
i:
	az = m.G1
	O = 0
	if base.B2i32(az == O)|base.B2i32(J == O) != 0 {
		goto j
	}
	ab = n
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = aj
	goto e
m:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ac
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = n
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ac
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
	J = aq
	goto g
h:
	K = k + 20
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if as&1 == 0 {
		goto n
	}
	l = K
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 3 {
		goto p
	}
	N = l
q:
	ax = *(*int32)(unsafe.Add(a, uint32(N+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	n = ay
	goto i
n:
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	l = at
	goto o
p:
	L = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(L+4)))
	z = *(*int32)(unsafe.Add(a, uint32(av+20)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aw == 3 {
		L = z
		goto r
	}
	N = z
	goto q
j:
	e = 0
	aA = m.G1
	if aA == 2 {
		goto s
	}
	A = n
	B = e
	P = e
	C = e
	D = e
t:
	aK = m.G1
	if aK == 2 {
		goto u
	}
	g = e
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	h = P
x:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(g == R) != 0 {
		goto y
	}
	c = B
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	T = C
B:
	i = A
	U = T
	E = D
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto D
	}
	o = i
	p = U
	d = E
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	W = o
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	Y = W
	Z = p
I:
	r = Y
	s = Z
	t = d
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	I = r
K:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bd = m.G1
	if bd == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		goto m
	}
	ab = aa
	goto k
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = aF
	B = aJ
	P = aG
	C = aH
	D = aI
	goto t
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = y
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	aa = 0
	goto c
u:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto v
w:
	aS = m.G0
	Q = aS - 16
	m.G0 = Q
	h = Q
	goto x
y:
	m.StepsLeft = b - 1
	aU = Fn6012(m)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		u = A
		v = B
		w = C
		x = D
		y = 0
		goto a
	}
	c = aU
	goto z
A:
	S = c + 4
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	T = S
	goto B
D:
	F = i + 8
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if aZ&16 != 0 {
		r = i
		s = F
		t = E
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	o = a0
	p = F
	d = h + 12
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn11088(m, o, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	a3 = m.G1
	if a3 == V {
		u = o
		v = c
		w = p
		x = d
		y = V
		goto a
	}
	W = a2
	goto G
H:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	q = a5 & 2
	if q != 0 {
		r = G
		s = q
		t = d
		goto b
	}
	X = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(G-X)))
	H = *(*int32)(unsafe.Add(a, uint32(a6&-4+X)))
	if H != 0 {
		i = H
		U = q
		E = d
		goto C
	}
	Y = H
	Z = q
	goto I
J:
	m.StepsLeft = b - 1
	a8 = Fn6001(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		u = r
		v = c
		w = s
		x = t
		y = 2
		goto a
	}
	I = a8
	goto K
L:
	m.StepsLeft = b - 1
	bb = Fn5987(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		u = I
		v = c
		w = s
		x = t
		y = 3
		goto a
	}
	goto M
N:
	m.G0 = h + 16
	aa = I
	goto c
l:
	m.StepsLeft = b
	return ab
}
func Fn8178(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, k, l, n, z, A, B int32
	var C, D, E, F, o, G, H, f, g, I, h, i, c, J, p, K int32
	var L, q, N, O, P, Q, R, S, T, j, U, V, W int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	k = l0
	l = d
	n = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	o = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = k
	i = l
	c = n
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = c
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = w
	l = y
	n = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = F
	goto d
e:
	H = m.G0
	f = H - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	h = f
	i = I
	c = g
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn11112(m, c, i)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	q = K
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, O, P, i, Q, R, S, u, j, f, T, U, V, W int32
	var X, Y, Z, k, aa, ab, l, ac, v, n, ad, ae, af, ag, ah, o int32
	var ai, aj, ak, d, w, x, al, am, an, ao, ap, aq, ar, p, as, y int32
	var at, z, au, g, e, av, A, aw, ax, c, ay, az, aA, B, q, aB int32
	var C, aC, aD, D, E, F, G, aE, aF, aG, aH, aI, aJ, r, aK, aL int32
	var aM, s, aN, h, aO, aP, aQ, H, aR, aS, I, J, aT, aU, aV, aW int32
	var aX, aY, t, aZ, a0, a1 int32
	_ = aQ
	K = m.G1
	if K == 2 {
		goto d
	}
	u = l0
	j = l1
	f = l3
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	k = 0
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	l = u
i:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(k == v) != 0 {
		goto j
	}
	h = f
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
m:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = Q
	j = S
	f = R
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = J
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = I
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = b
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	l = ab
	goto i
j:
	n = 0
	ad = m.G1
	if ad == 2 {
		goto q
	}
	d = l
	w = n
	x = n
r:
	al = m.G1
	if al == 2 {
		goto s
	}
	p = n
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	g = w
	e = x
v:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(p == A) != 0 {
		goto w
	}
	c = g
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	q = d
z:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aN = m.G1
	if aN == 1 {
		I = f
		J = 0
		goto b
	}
	h = s
	goto k
q:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ai
	w = ak
	x = aj
	goto r
c:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = G
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	s = 0
	goto a
s:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto t
u:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&8192 != 0 {
		goto D
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	z = at
E:
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	g = au
	e = z
	goto v
D:
	z = int32(uint32(y)>>15) & 127
	goto E
w:
	m.StepsLeft = b - 1
	aw = Fn3964(m, g, e)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		E = d
		F = g
		G = 0
		goto c
	}
	c = aw
	goto x
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if az&32 != 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+20)))
	B = aA
G:
	q = B
	goto z
F:
	B = d + 12
	goto G
A:
	m.StepsLeft = b - 1
	Fn3968(m, c, 0, e, q, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	aC = m.G1
	if aC == C {
		E = q
		F = c
		G = C
		goto c
	}
	goto B
C:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		s = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D&-4161537 | e<<15
	s = c
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	goto m
n:
	m.StepsLeft = b - 1
	aQ = Fn3984(m, j, h)
	a = m.M
	b = m.StepsLeft
	H = 1
	aR = m.G1
	if aR == H {
		I = h
		J = H
		goto b
	}
	goto o
p:
	m.StepsLeft = b
	return 2
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, h, L, N, O, f, i, v, P, Q, R int32
	var S, T, U, V, w, W, X, c, j, k, Y, x, l, Z, aa, ab int32
	var ac, ad, d, ae, af, ag, ah, ai, aj, n, o, p, g, y, z, ak int32
	var al, am, an, ao, ap, aq, A, ar, as, q, B, r, s, at, C, au int32
	var av, D, aw, ax, ay, az, aA, aB, aC, e, aD, aE, aF, E, aG, F int32
	var aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, aQ int32
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	f = l0
	i = l1
	v = u
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	w = u
e:
	W = m.G1
	if W == 0 {
		goto f
	}
	j = i
	k = v
g:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(w == x) != 0 {
		goto h
	}
	F = f
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = L
	i = N
	v = O
	goto c
k:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	m.StepsLeft = b
	return 0
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = V
	goto e
f:
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	j = c + 4
	k = c
	goto g
h:
	l = 0
	Z = m.G1
	if Z == 2 {
		goto l
	}
	n = 3914
	o = j
	p = 3915
	g = f
	y = l
	z = l
m:
	ak = m.G1
	if ak == 2 {
		goto n
	}
	A = l
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	r = y
	s = z
q:
	at = m.G1
	C = 0
	if base.B2i32(at == C)|base.B2i32(A == C) != 0 {
		goto r
	}
	D = g
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aG = m.G1
	if aG == 1 {
		goto k
	}
	F = E
	goto i
l:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = ae
	o = af
	p = ag
	g = ah
	y = aj
	z = ai
	goto m
u:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 24
	E = 0
	goto a
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	A = aq
	goto o
p:
	as = m.G0
	q = as - 16
	m.G0 = q
	m.StepsLeft = b - 1
	B = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	r = B
	s = q
	goto q
r:
	m.StepsLeft = b - 1
	au = Fn5253(m, r, n, o, p, g)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto u
	}
	D = au
	goto s
t:
	m.G0 = s + 16
	E = D
	goto a
j:
	m.G0 = k + 16
	m.StepsLeft = b
	return F
}
func Fn8363(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, D, E, F, G, H, h, I, J, K, c, d, s, L, N, O int32
	var P, Q, R, S, i, T, e, U, V, f, W, t, X, Y, Z, aa int32
	var ab, j, ac, ad, ae, g, k, l, af, ag, ah, ai, aj, ak, al, n int32
	var am, u, an, ao, ap, v, aq, ar, w, as, at, au, av, aw, ax, o int32
	var ay, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, aJ, p, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, y, aS, aT, aU, aV, aW, aX, aY, z, aZ int32
	var a0, a1, a2, a3, A, a4, a5, B, C, a6, a7, a8, a9, ba, bb, q int32
	var bc, bd, be int32
	_ = ap
	r = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	c = l0
	d = l1
	s = r
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = r
g:
	T = m.G1
	if T != 0 {
		goto h
	}
	e = base.B2i32(d == 2)
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	f = e
k:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(i == t) != 0 {
		goto l
	}
m:
	x = f
n:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = I
	d = J
	s = K
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = C
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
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
	i = S
	goto g
h:
	e = s
	goto i
j:
	if e != 0 {
		x = e
		goto n
	}
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	f = V
	goto k
l:
	X = m.G1
	if X == 2 {
		goto r
	}
	g = c
	k = f
	l = d
s:
	af = m.G1
	if af == 2 {
		goto t
	}
	n = 0
u:
	am = m.G1
	u = 0
	if base.B2i32(am == u)|base.B2i32(n == u) != 0 {
		goto v
	}
w:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	ar = m.G1
	if ar == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = m.G1
	if aB == 1 {
		B = f
		C = 0
		goto a
	}
	goto m
r:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = ac
	k = ad
	l = ae
	goto s
c:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
	goto b
t:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = al
	goto u
v:
	m.StepsLeft = b - 1
	Fn10658(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		w = 0
		goto c
	}
	goto w
x:
	m.StepsLeft = b - 1
	ap = Fn10662(m, g, k, l)
	a = m.M
	b = m.StepsLeft
	v = 1
	aq = m.G1
	if aq == v {
		w = v
		goto c
	}
	goto y
o:
	aD = m.G1
	if aD == 2 {
		goto z
	}
	p = c
A:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto B
	}
	y = 0
C:
	if base.B2i32(aK == 0)|base.B2i32(y == 0) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
G:
	A = 1
	a4 = m.G1
	if a4 == A {
		B = x
		C = A
		goto a
	}
	goto p
z:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	p = aJ
	goto A
H:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + z
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + z
	goto G
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = aR
	goto C
D:
	m.StepsLeft = b - 1
	Fn5234(m, p, 6, 10)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto H
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8371(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, P, Q, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac int32
	var f, ad, ae, af, y, z, ag, A, ah, ai, aj, i, ak, al, am, an int32
	var ao, j, ap, aq, ar, c, k, B, as, at, au, av, aw, ax, ay, l int32
	var az, aA, aB, aC, g, aD, n, C, aE, h, o, p, e, aF, D, aG int32
	var aH, q, aI, aJ, E, aK, r, s, F, G, H, t, u, aL, aM, I int32
	var aN, J, K, L, aO, aP, aQ, aR, aS, aT, v, aU, aV, aW, N, aX int32
	var aY, aZ, a0, w, a1, a2, a3, a4, a5, O, a6, a7, a8, a9, ba int32
	_ = aM
	x = 0
	P = m.G1
	if P == 2 {
		goto g
	}
	d = l0
h:
	W = m.G1
	if W == 2 {
		goto i
	}
	f = x
j:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	y = base.B2i32(af&31 != 7)
l:
	if y != 0 {
		goto m
	}
	z = 1
n:
	if z != 0 {
		goto o
	}
p:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
d:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto h
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + O
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + O
	m.StepsLeft = b
	return 0
i:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	f = ac
	goto j
k:
	y = x
	goto l
m:
	z = ad
	goto n
o:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(f == A) != 0 {
		goto u
	}
v:
	ai = m.G1
	if ai == 0 {
		goto d
	}
	goto p
u:
	m.StepsLeft = b - 1
	Fn3957(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		w = 0
		goto c
	}
	goto v
q:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto w
	}
	c = d
	k = i
	B = i
x:
	as = m.G1
	if as == 2 {
		goto y
	}
	l = i
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	g = B
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	p = k
	e = g
D:
	aF = m.G1
	D = 0
	if base.B2i32(aF == D)|base.B2i32(l == D) != 0 {
		goto E
	}
	q = p
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	G = q
	H = e
H:
	t = G
	u = H
e:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
a:
	N = 1
	aX = m.G1
	if aX == N {
		w = N
		goto c
	}
	goto d
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = ap
	k = ar
	B = aq
	goto x
f:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = L
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	goto a
y:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	l = ay
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 1 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aC = Fn5641(m, c)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(aC == 0)
	goto B
C:
	if g != 0 {
		t = k
		u = g
		goto e
	}
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&31 != 26 {
		goto b
	}
	if n&127002 == 53274 {
		goto b
	}
	if n&131072 != 0 {
		goto J
	}
	C = 1610612736
K:
	h = C
L:
	o = h & 335544320
	if o != 0 {
		t = o
		u = h
		goto e
	}
	p = o
	e = h
	goto D
b:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = aE
	goto L
J:
	C = 1879048193
	goto K
E:
	m.StepsLeft = b - 1
	aG = Fn9297(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		J = p
		K = e
		L = 0
		goto f
	}
	q = aG
	goto F
G:
	if q&67108864 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[73]))
	E = aJ + e&524287*20
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	r = int32(uint32(e)>>19) & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(E+17))))
	if uint32(s) < uint32(r) {
		goto M
	}
	F = s
N:
	if uint32(F) <= uint32(aK) {
		goto a
	}
	G = s
	H = r
	goto H
M:
	F = r
	goto N
I:
	m.StepsLeft = b - 1
	aM = Fn5626(m, c)
	a = m.M
	b = m.StepsLeft
	I = 1
	aN = m.G1
	if aN == I {
		J = t
		K = u
		L = I
		goto f
	}
	goto a
r:
	m.StepsLeft = b - 1
	Fn8316(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		w = 2
		goto c
	}
	goto s
t:
	m.StepsLeft = b
	return 0
}
func Fn8542(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, O, P, Q, R, S, T, U, g, V, W, X, Y, Z, aa, ab int32
	var e, ac, w, h, ad, ae, af, ag, ah, i, ai, aj, ak, c, x, y int32
	var al, am, an, ao, ap, aq, ar, z, as, at, au, j, k, av, A, B int32
	var aw, ax, C, ay, az, aA, aB, aC, aD, aE, l, aF, aG, aH, D, aI int32
	var f, aJ, aK, n, aL, aM, aN, aO, aP, o, aQ, aR, aS, d, E, F int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, a1, a2, p, q, a3, H, I int32
	var a4, a5, J, a6, a7, a8, a9, ba, bb, bc, r, bd, be, bf, K, L int32
	var bg, s, bh, bi, bj, t, u, bk, bl, bm, bn, bo, N, bp, bq, br int32
	var bs, bt int32
	v = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	g = v
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	e = v
h:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(e == w) != 0 {
		goto i
	}
	f = g
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
l:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	s = f
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
p:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 2) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	g = U
	goto f
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = u
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + N
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + N
	m.StepsLeft = b
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = ab
	goto h
i:
	h = 0
	ad = m.G1
	if ad == 2 {
		goto r
	}
	c = 25283190
	x = h
	y = h
s:
	al = m.G1
	if al == 2 {
		goto t
	}
	z = h
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	j = x
	k = y
w:
	av = m.G1
	A = 0
	if base.B2i32(av == A)|base.B2i32(z == A) != 0 {
		goto x
	}
	C = c
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G1
	if aI == 1 {
		t = g
		u = 0
		goto a
	}
	f = D
	goto j
r:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = ai
	x = ak
	y = aj
	goto s
A:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	D = 0
	goto c
t:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	z = ar
	goto u
v:
	m.StepsLeft = b - 1
	at = Fn12676(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	j = at
	k = au
	goto w
x:
	B = 0
	m.StepsLeft = b - 1
	aw = Fn9945(m, c, j, k, B)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto A
	}
	C = aw
	goto y
z:
	D = C
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[74])) = f
	goto l
m:
	n = 0
	aL = m.G1
	if aL == 2 {
		goto B
	}
	d = 25197557
	E = n
	F = n
C:
	aT = m.G1
	if aT == 2 {
		goto D
	}
	G = n
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	p = E
	q = F
G:
	a3 = m.G1
	H = 0
	if base.B2i32(a3 == H)|base.B2i32(G == H) != 0 {
		goto H
	}
	J = d
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = 1
	bg = m.G1
	if bg == L {
		t = f
		u = L
		goto a
	}
	s = K
	goto n
B:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = aQ
	E = aS
	F = aR
	goto C
K:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = I
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	K = 0
	goto d
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	G = aZ
	goto E
F:
	m.StepsLeft = b - 1
	a1 = Fn12676(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a2 = Fn4613(m)
	a = m.M
	b = m.StepsLeft
	p = a1
	q = a2
	goto G
H:
	I = 0
	m.StepsLeft = b - 1
	a4 = Fn9945(m, d, p, q, I)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto K
	}
	J = a4
	goto I
J:
	K = J
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[75])) = s
	goto p
q:
	m.StepsLeft = b - 1
	Fn8515(m)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		t = s
		u = 2
		goto a
	}
	goto b
	goto b
}
func Fn8549(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, F, G, H, p, I, J, q, r, K, L, N, O, P int32
	var Q, R, f, S, T, g, U, c, h, V, s, W, X, Y, Z, aa int32
	var i, ab, ac, ad, d, j, k, ae, af, ag, ah, ai, aj, ak, al, t int32
	var u, am, an, v, ao, ap, aq, ar, as, at, au, l, av, aw, ax, w int32
	var ay, n, az, aA, aB, aC, aD, aE, aF, aG, o, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, x, aP, aQ, aR, aS, aT, aU, aV, y, aW, aX, aY, aZ int32
	var a0, z, a1, a2, A, B, a3, a4, a5, a6, a7, a8, C, a9, ba, bb int32
	e = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	q = e
	r = e
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	f = e
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = q
	h = r
h:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(f == s) != 0 {
		goto i
	}
	n = c
j:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 1) != 0 {
		goto k
	}
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = I
	r = J
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = B
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
	goto f
g:
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 37
	U = *(*int32)(unsafe.Add(a, _consts[76]))
	c = g + 12
	h = U
	goto h
i:
	W = m.G1
	if W == 2 {
		goto n
	}
	d = 1
	j = c
	k = h
o:
	ae = m.G1
	af = m.G1
	if af == 2 {
		goto p
	}
	t = 0
q:
	if base.B2i32(ae == 0)|base.B2i32(t == 0) != 0 {
		goto r
	}
	v = d
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ay = m.G1
	if ay == 1 {
		A = c
		B = 0
		goto a
	}
	n = w
	goto j
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = ab
	j = ac
	k = ad
	goto o
u:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	w = 0
	goto b
p:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto q
r:
	u = 0
	m.StepsLeft = b - 1
	am = Fn7612(m, d, j, k, u)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto u
	}
	v = am
	goto s
t:
	w = v
	goto b
k:
	aA = m.G1
	if aA == 2 {
		goto v
	}
	o = n
w:
	aH = m.G1
	aI = m.G1
	if aI == 2 {
		goto x
	}
	x = 0
y:
	if base.B2i32(aH == 0)|base.B2i32(x == 0) != 0 {
		goto z
	}
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
C:
	z = 1
	a1 = m.G1
	if a1 == z {
		A = n
		B = z
		goto a
	}
	goto l
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto w
D:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + y
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = o
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + y
	goto C
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto y
z:
	m.StepsLeft = b - 1
	Fn5234(m, o, 6, 10)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto D
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8669(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, f, v, w, c, g, x, y, z, A, B int32
	var C, D, h, E, d, i, F, j, G, k, H, I, l, J, K, n int32
	var o, L, N, O, P, Q, R, S, p, T, U, V int32
	var W int64
	e = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	g = e
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	h = e
d:
	E = m.G1
	if E != 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(c+12)))
	d = 3
	i = base.B2i32(9218868437227405311 < uint64(W&9223372036854775807))
f:
	F = m.G1
	j = 0
	if i&base.B2i32(F == j) == j {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = v
	g = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	h = D
	goto d
e:
	d = g
	i = e
	goto f
g:
	G = m.G1
	k = 0
	if base.B2i32(G == k)|base.B2i32(h == k) != 0 {
		goto k
	}
	l = c
l:
	J = m.G1
	if J != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+16)))
	n = K
n:
	o = n
	goto h
k:
	m.StepsLeft = b - 1
	H = Fn8638(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	l = H
	goto l
m:
	n = d
	goto n
i:
	m.StepsLeft = b
	return o
}
func Fn8704(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, W, X, Y, Z, aa, ab, c, ac, ad, ae, af, ag, ah, ai int32
	var k, aj, r, ak, s, t, al, u, v, am, an, ao, ap, aq, w, ar int32
	var as, e, x, at, au, av, aw, ax, ay, az, l, aA, f, aB, y, z int32
	var A, B, C, n, g, aC, D, aD, aE, o, aF, h, E, aG, aH, F int32
	var aI, G, aJ, H, I, J, aK, aL, aM, aN, aO, aP, K, aQ, aR, aS int32
	var i, aT, p, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, j int32
	var a5, a6, a7, a8, a9, ba, bb, bc, L, bd, be, N, bf, bg, bh, bi int32
	var bj, bk, O, bl, bm, bn, bo, bp, P, Q, bq, R, br, S, T, bs int32
	var bt, bu, bv, bw, U, bx, by, bz, bA, bB int32
	q = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	c = l0
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	k = q
h:
	aj = m.G1
	r = 1
	ak = m.G1
	if ak != 0 {
		goto i
	}
	s = base.B2i32(c&r == 0)
j:
	if s != 0 {
		goto k
	}
	t = r
l:
	if t != 0 {
		goto m
	}
	d = c
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
p:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	R = d
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	c = ab
	goto f
b:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = T
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + U
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = S
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + U
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	k = ai
	goto h
i:
	s = q
	goto j
k:
	t = aj
	goto l
m:
	al = m.G1
	u = 0
	if base.B2i32(al == u)|base.B2i32(k == u) != 0 {
		goto t
	}
	p = c
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	d = p
	goto n
t:
	v = 0
	am = m.G1
	if am == 2 {
		goto w
	}
	e = c
	x = v
x:
	at = m.G1
	if at == 2 {
		goto y
	}
	l = v
z:
	aA = m.G1
	if aA != 0 {
		goto A
	}
	f = base.B2i32(e&1 == 0)
B:
	aB = m.G1
	if aB == 0 {
		goto C
	}
	n = e
	g = f
D:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(l == D) != 0 {
		goto E
	}
	o = n
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	h = o
	E = g
H:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 1) != 0 {
		goto I
	}
	G = h
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aT = m.G1
	if aT == 1 {
		S = c
		T = 0
		goto b
	}
	p = i
	goto u
w:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = ar
	x = as
	goto x
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = J
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	i = 0
	goto a
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = az
	goto z
A:
	f = x
	goto B
C:
	if f != 0 {
		h = e
		E = f
		goto H
	}
	y = 0
	z = e >> 1
	A = y - z
	B = base.B2i32(z == -1073741824)
	if B != y {
		n = B
		g = A
		goto D
	}
	C = 1
	i = A<<(uint(C)%32) | C
	goto a
E:
	m.StepsLeft = b - 1
	aD = Fn4195(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		H = n
		I = g
		J = 0
		goto c
	}
	o = aD
	goto F
G:
	i = o
	goto a
I:
	m.StepsLeft = b - 1
	aH = Fn4246(m, h)
	a = m.M
	b = m.StepsLeft
	F = 1
	aI = m.G1
	if aI == F {
		H = h
		I = E
		J = F
		goto c
	}
	G = aH
	goto J
K:
	i = G
	goto a
v:
	m.StepsLeft = b
	return p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW ^ 8192
	goto p
q:
	aY = m.G1
	if aY == 2 {
		goto L
	}
	j = d
M:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto N
	}
	L = 0
O:
	if base.B2i32(a5 == 0)|base.B2i32(L == 0) != 0 {
		goto P
	}
	N = j
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = 1
	bq = m.G1
	if bq == Q {
		S = d
		T = Q
		goto b
	}
	R = P
	goto r
L:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	j = a4
	goto M
S:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + O
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = j
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + O
	P = 0
	goto d
N:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	L = bc
	goto O
P:
	m.StepsLeft = b - 1
	bd = Fn4193(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto S
	}
	N = bd
	goto Q
R:
	P = N
	goto d
s:
	m.StepsLeft = b
	return R
}
func Fn8714(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ay, az, aA, aB, aC, t, aD, aE, aF, c, d, C, aG, aH, aI int32
	var aJ, aK, aL, aM, D, aN, E, aO, aP, g, F, G, H, I, J, K int32
	var L, e, N, O, P, aQ, Q, R, aR, k, aS, aT, u, S, l, aU int32
	var aV, aW, n, T, aX, U, aY, V, v, aZ, a0, a1, a2, a3, W, a4 int32
	var a5, X, Y, a6, a7, a8, a9, ba, bb, bc, Z, bd, be, aa, bf, w int32
	var o, bg, ab, x, y, ac, bh, h, bi, bj, p, bk, ad, z, bl, ae int32
	var i, af, bm, bn, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by int32
	var ah, bz, bA, j, ai, aj, ak, al, am, an, ao, f, ap, aq, ar, bB int32
	var as, at, bC, q, bD, bE, A, au, r, bF, bG, bH, av, aw, ax, bI int32
	var bJ, bK, bL, bM, bN, bO, B, bP, bQ, bR int32
	s = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	c = l0
	d = l1
	C = s
i:
	aG = m.G1
	if aG == 2 {
		goto j
	}
	D = s
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	n = C
	T = s
m:
	aX = m.G1
	if T != 0 {
		goto n
	}
	U = 1
o:
	if U != 0 {
		goto p
	}
	ax = n
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = aD
	d = aE
	C = aF
	goto i
s:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return 0
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	D = aM
	goto k
l:
	if c == d {
		goto b
	}
	E = d + 4
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	aP = Fn8951(m, c, aO)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g <= 0 {
		goto c
	}
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(c+F)))
	H = *(*int32)(unsafe.Add(a, uint32(d+F)))
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(c+I)))
	K = *(*int32)(unsafe.Add(a, uint32(d+I)))
	L = 0
	if g != 1 {
		goto t
	}
	S = L
u:
	l = S << 2
	aU = *(*int32)(unsafe.Add(a, uint32(l+K)))
	*(*int32)(unsafe.Add(a, uint32(J+l))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l+H)))
	*(*int32)(unsafe.Add(a, uint32(l+G))) = aV
c:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
b:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 0
	T = aW
	goto m
t:
	e = 0
	N = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = e + J
	P = e + K
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	Q = e + G
	R = e + H
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR
	k = 4
	aS = *(*int32)(unsafe.Add(a, uint32(P+k)))
	*(*int32)(unsafe.Add(a, uint32(O+k))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R+k)))
	*(*int32)(unsafe.Add(a, uint32(Q+k))) = aT
	u = N + 2
	if g&2147483646 != u {
		e = e + 8
		N = u
		goto v
	}
	if g&1 == 0 {
		goto c
	}
	S = u
	goto u
n:
	U = aX
	goto o
p:
	aY = m.G1
	V = 0
	if base.B2i32(aY == V)|base.B2i32(D == V) != 0 {
		goto w
	}
x:
	by = m.G1
	if by != 0 {
		goto y
	}
	if c == d {
		goto d
	}
	ah = d + 4
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	bA = Fn8951(m, c, bz)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	if j <= 0 {
		goto e
	}
	ai = 12
	aj = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+ai)))
	al = 8
	am = *(*int32)(unsafe.Add(a, uint32(c+al)))
	an = *(*int32)(unsafe.Add(a, uint32(d+al)))
	ao = 0
	if j != 1 {
		goto z
	}
	au = ao
A:
	r = au << 2
	bF = *(*int32)(unsafe.Add(a, uint32(r+an)))
	*(*int32)(unsafe.Add(a, uint32(am+r))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r+ak)))
	*(*int32)(unsafe.Add(a, uint32(r+aj))) = bG
e:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
d:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH != 0 {
		goto B
	}
	av = -5
C:
	aw = av
D:
	ax = aw
	goto q
w:
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto E
	}
	X = v
	Y = v
F:
	a6 = m.G1
	if a6 == 2 {
		goto G
	}
	Z = v
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	w = X
	o = Y
J:
	bg = m.G1
	if bg == 0 {
		goto K
	}
	z = w
L:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)|base.B2i32(Z == ae) != 0 {
		goto M
	}
f:
	bn = m.G1
	if bn == 0 {
		goto N
	}
g:
	bx = m.G1
	if bx == 1 {
		goto s
	}
	goto x
E:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = a4
	Y = a5
	goto F
O:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = o
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	goto g
G:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	Z = bc
	goto H
I:
	be = m.G0
	aa = be - 16
	m.G0 = aa
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	w = base.B2i32(bf == 0)
	o = aa
	goto J
K:
	if w != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	if ab == 0 {
		goto P
	}
	h = ab
Q:
	if h == 0 {
		p = h
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[23]))
	if bi != 0 {
		p = h
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+328)))
	ad = bj
R:
	z = ad
	goto L
a:
	m.StepsLeft = b - 1
	bk = Fn5582(m, p)
	a = m.M
	b = m.StepsLeft
	ad = bk
	goto R
P:
	m.StepsLeft = b - 1
	x = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	y = 0
	if x == y {
		p = y
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if ac == 0 {
		p = y
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	h = bh
	goto Q
M:
	i = 1
	af = 0
	m.StepsLeft = b - 1
	Fn5753(m, z, i, i, i, af, i)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == i {
		goto O
	}
	goto f
N:
	m.G0 = o + 16
	goto g
y:
	aw = n
	goto D
z:
	f = 0
	ap = ao
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = f + am
	ar = f + an
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB
	as = f + aj
	at = f + ak
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	q = 4
	bD = *(*int32)(unsafe.Add(a, uint32(ar+q)))
	*(*int32)(unsafe.Add(a, uint32(aq+q))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(at+q)))
	*(*int32)(unsafe.Add(a, uint32(as+q))) = bE
	A = ap + 2
	if j&2147483646 != A {
		f = f + 8
		ap = A
		goto S
	}
	if j&1 == 0 {
		goto e
	}
	au = A
	goto A
B:
	av = 0
	goto C
r:
	m.StepsLeft = b
	return ax
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, x, e, f, g, h int32
	var i, j, y, z, A, B, C, D, E, F, k, G, H, l, I, J int32
	var K, L, N, O, P, d, Q, R, S int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
	j = l5
b:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto c
	}
	k = 0
d:
	if base.B2i32(y == 0)|base.B2i32(k == 0) != 0 {
		goto e
	}
	l = e
f:
	I = m.G1
	if I == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 24
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = s
	f = t
	g = u
	h = v
	i = w
	j = x
	goto b
h:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 24
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto d
e:
	m.StepsLeft = b - 1
	G = Fn8741(m, e, f, g, h, i, j)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto h
	}
	l = G
	goto f
g:
	m.StepsLeft = b
	return l
}
func Fn8916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, y, d, f, g, h int32
	var k, z, A, B, C, D, E, F, l, G, H, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 20
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = u
	f = v
	g = w
	h = x
	k = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(d+56)))
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, g, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn8973(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, H, I, J, K, L, u, N, O, h, i, P, Q, R, S, T int32
	var U, V, v, W, X, w, x, d, j, y, z, Y, A, k, Z, aa int32
	var ab, ac, ad, e, ae, af, ag, ah, l, n, o, B, ai, aj, ak, al int32
	var am, an, ao, C, ap, aq, c, p, q, ar, D, r, as, at, au, av int32
	var aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, g, aG, s, aH, E int32
	var aI, F, aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR int32
	_ = as
	t = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	h = l0
	i = t
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	v = t
f:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto g
	}
	w = h + 68
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = w
	j = x
	y = base.B2i32(x == 0)
h:
	if y != 0 {
		goto i
	}
	z = 1
j:
	if z == 0 {
		goto a
	}
	Y = m.G1
	A = 0
	if base.B2i32(Y == A)|base.B2i32(v == A) != 0 {
		goto k
	}
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
a:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 8
	L = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = N
	i = O
	goto d
o:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 8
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
	v = V
	goto f
g:
	d = h
	j = i
	y = i
	goto h
i:
	z = W
	goto j
k:
	k = 0
	Z = m.G1
	if Z == 2 {
		goto p
	}
	l = j
	n = 4267
	o = k
	B = k
q:
	ai = m.G1
	if ai == 2 {
		goto r
	}
	C = k
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	p = n
	q = B
u:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(C == D) != 0 {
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
b:
	aE = m.G1
	if aE == 1 {
		goto o
	}
	goto l
p:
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
	l = ae
	n = af
	o = ag
	B = ah
	goto q
y:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = r
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	goto b
r:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	C = ao
	goto s
t:
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	p = c + 8
	q = c
	goto u
v:
	r = 0
	m.StepsLeft = b - 1
	as = Fn9403(m, l, 4430, r, p, r)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto y
	}
	goto w
x:
	m.G0 = q + 16
	goto b
m:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+20)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 5 <= uint32(s) {
		goto z
	}
	E = 0
A:
	m.StepsLeft = b - 1
	Fn5800(m, aG, int32(int64(E)+int64(int32(12)<<(uint(s)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, g, 24)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	aH = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[77])))
	E = aH << 2
	goto A
n:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b
	return F
}
func Fn9036(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, P, Q, R, S, T, U, g, V, W, X, Y, Z, aa, ab, u int32
	var ac, ad, ae, v, w, x, y, af, k, ag, ah, ai, z, A, aj, B int32
	var f, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, b, j int32
	var h, C, D, E, F, aw, ax, ay, az, aA, aB, aC, l, aD, aE, n int32
	var aF, aG, aH, o, i, p, q, aI, G, aJ, aK, aL, aM, aN, r, s int32
	var t, aO, H, aP, aQ, I, J, K, L, aR, aS, aT, aU, aV, aW, e int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, N, a6, a7, a8, a9, ba int32
	O = m.G1
	if O == 2 {
		goto e
	}
	g = l0
f:
	V = m.G1
	if V == 2 {
		goto g
	}
	u = 0
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
j:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(u == B) != 0 {
		goto k
	}
a:
	m.StepsLeft = c
	return
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	g = U
	goto f
l:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + N
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = g
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + N
	m.StepsLeft = c
	return
g:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = ab
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, _consts[78]))
	if ad == 4271 {
		goto a
	}
	ae = m.G0
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if v != 0 {
		k = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(ae-16)+12)) = w
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if y == x {
		k = x
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(y+12)))
	k = af
b:
	ag = *(*int32)(unsafe.Add(a, uint32(k+312)))
	if ag&-3 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+11))))
	if ai&4 == 0 {
		goto a
	}
	z = g + 116
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A&67108864 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A | 67108864
	goto j
k:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto m
	}
	b = g
	j = 25274333
	h = f
	C = f
	D = f
	E = f
	F = f
n:
	aw = m.G1
	if aw == 2 {
		goto o
	}
	l = f
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	o = C
	i = D
	p = E
	q = F
r:
	aI = m.G1
	G = 0
	if base.B2i32(aI == G)|base.B2i32(l == G) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK == 0 {
		goto u
	}
	r = b
	s = j
	t = h
v:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
c:
	a0 = m.G1
	if a0 == 1 {
		goto l
	}
	goto a
m:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = ap
	j = aq
	h = ar
	C = av
	D = as
	E = at
	F = au
	goto n
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = L
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 28
	goto c
o:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	l = aC
	goto p
q:
	aE = m.G0
	n = aE - 272
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+268)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(b+36)))
	o = aH
	i = n
	p = aG
	q = aF
	goto r
s:
	m.StepsLeft = c - 1
	Fn8947(m, i, 256, p, q, o, j, h)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = b
		J = j
		K = h
		L = 0
		goto d
	}
	goto t
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+120)))
	aN = *(*int32)(unsafe.Add(a, uint32(b+124)))
	r = aN
	s = aL
	t = aM
	goto v
w:
	m.StepsLeft = c - 1
	Fn8712(m, s, t, r, i)
	a = m.M
	c = m.StepsLeft
	H = 1
	aP = m.G1
	if aP == H {
		I = r
		J = s
		K = t
		L = H
		goto d
	}
	goto x
y:
	m.G0 = i + 272
	goto c
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var G, h, c, i, r, d, s, t, u, j, v, k, w, l, H, n int32
	var e, x, y, z, A, o, f, g, p, B, C, D, E, F, q int32
	if l2 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = l0
	c = l1
	i = l2
	r = G
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if uint32(d-91) < 4294967270 {
		goto f
	}
	s = d | 32
g:
	if base.I32_extend8_s(r) == s {
		goto h
	}
	y = h
	z = c
	A = i
	o = d
i:
	if o == 95 {
		goto b
	}
	if o&255 == 45 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return q
a:
	goto j
f:
	s = d
	goto g
h:
	t = h
	u = c
	j = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	if j == v {
		q = v
		goto a
	}
	k = 1
	w = j - k
	l = t + k
	H = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	n = u + k
	e = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	if uint32(e-91) < 4294967270 {
		goto l
	}
	x = e | 32
m:
	if H == x {
		t = l
		u = n
		j = w
		goto k
	}
	y = l
	z = n
	A = w
	o = e
	goto i
l:
	x = e
	goto m
b:
	f = y
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f + 1
	p = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 4294967269 < uint32(p&-33-91) {
		f = g
		goto c
	}
	if 4294967285 < uint32(p-58) {
		f = g
		goto c
	}
	B = p & 255
	if B == 95 {
		goto n
	}
	if B != 45 {
		m.StepsLeft = a
		return 0
	}
n:
	C = 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		q = C
		goto a
	}
	E = 1
	F = A - E
	if F != 0 {
		h = g
		c = z + E
		i = F
		r = D
		goto e
	}
	q = C
	goto a
}
func Fn9128(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, H, I, J, K, s, L, N, d, t, O, P, Q, R, S int32
	var T, U, n, V, W, f, X, u, v, Y, Z, aa, ab, ac, w, ad int32
	var ae, c, x, af, ag, ah, ai, aj, ak, al, e, am, an, g, ao, y int32
	var ap, aq, ar, h, as, z, at, au, av, i, aw, ax, ay, az, o, aA int32
	var aB, j, k, l, aC, aD, aE, aF, aG, aH, A, aI, aJ, aK, aL, aM int32
	var aN, p, aO, aP, q, aQ, B, aR, C, D, E, aS, aT, aU, aV, aW int32
	var aX, F, aY, aZ, a0 int32
	r = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	d = l0
	t = r
f:
	O = m.G1
	if O == 2 {
		goto g
	}
	n = r
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	f = t
j:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(n == u) != 0 {
		goto k
	}
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	p = f
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	q = d
p:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
b:
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = L
	t = N
	goto f
c:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = E
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	m.StepsLeft = b
	return
g:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	n = U
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	f = W
	goto j
k:
	v = 0
	Y = m.G1
	if Y == 2 {
		goto r
	}
	c = f
	x = v
s:
	af = m.G1
	if af == 2 {
		goto t
	}
	e = v
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	g = x
w:
	ao = m.G1
	y = 0
	if base.B2i32(ao == y)|base.B2i32(e == y) != 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 0 {
		goto z
	}
	h = g
A:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	au = m.G1
	if au == 0 {
		goto D
	}
	i = h
E:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	ay = m.G1
	if ay == 0 {
		goto H
	}
	o = c
I:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
d:
	aL = m.G1
	if aL == 1 {
		C = d
		D = f
		E = 0
		goto c
	}
	goto l
r:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 8
	ac = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ad
	x = ae
	goto s
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	goto d
t:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = al
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c+152)))
	g = an
	goto w
x:
	m.StepsLeft = b - 1
	Fn5669(m, g)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		j = c
		k = g
		l = 0
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c+260)))
	h = ar
	goto A
B:
	m.StepsLeft = b - 1
	Fn5669(m, h)
	a = m.M
	b = m.StepsLeft
	z = 1
	at = m.G1
	if at == z {
		j = c
		k = h
		l = z
		goto a
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, uint32(c+176)))
	i = av
	goto E
F:
	m.StepsLeft = b - 1
	Fn5669(m, i)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		j = c
		k = i
		l = 2
		goto a
	}
	goto G
H:
	az = *(*int32)(unsafe.Add(a, uint32(c+180)))
	o = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn5669(m, o)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		j = o
		k = i
		l = 3
		goto a
	}
	goto d
m:
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = base.B2i32(2 < uint32(aN))
	goto n
o:
	if p != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	q = aP
	goto p
q:
	m.StepsLeft = b - 1
	Fn5669(m, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	aR = m.G1
	if aR == B {
		C = q
		D = p
		E = B
		goto c
	}
	goto b
	goto b
}
func Fn9136(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, D, E, F, G, H, s, I, J, h, i, K, L, N, O, P int32
	var Q, R, S, t, j, T, U, V, W, X, c, Y, Z, aa, ab, ac int32
	var k, l, f, u, v, ad, ae, af, ag, ah, ai, aj, w, ak, al, n int32
	var x, am, an, ao, o, p, ap, y, aq, ar, z, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, A, aC, g, aD, B, aE, aF, e, aG, aH int32
	var aI, aJ, aK, aL, C, aM, aN, aO int32
	var q int64
	r = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	h = l0
	i = r
c:
	K = m.G1
	L = m.G1
	if L == 2 {
		goto d
	}
	t = r
e:
	if base.B2i32(K == 0)|base.B2i32(t == 0) != 0 {
		goto f
	}
	g = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = I
	i = J
	goto c
i:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	m.StepsLeft = b
	return 0
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = S
	goto e
f:
	j = 0
	T = m.G1
	if T == 2 {
		goto j
	}
	k = h
	l = 28
	f = 27862156
	u = j
	v = j
k:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	w = j
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = u
	p = v
o:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(w == y) != 0 {
		goto p
	}
	z = f
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aC = m.G1
	if aC == 1 {
		goto i
	}
	g = A
	goto g
j:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = Y
	l = Z
	f = aa
	u = ac
	v = ab
	goto k
s:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 20
	A = 0
	goto a
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = aj
	goto m
n:
	al = m.G0
	n = al - 16
	m.G0 = n
	m.StepsLeft = b - 1
	x = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	am = *(*int32)(unsafe.Add(a, uint32(x+28)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+328)))
	o = ao
	p = n
	goto o
p:
	m.StepsLeft = b - 1
	aq = Fn5613(m, o, k, l, f)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto s
	}
	z = aq
	goto q
r:
	m.G0 = p + 16
	A = z
	goto a
h:
	B = g + 20
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if aE&1 == 0 {
		goto t
	}
	e = B
u:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	m.StepsLeft = b
	return g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	e = aF
	goto u
}
func Fn9149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, e, v, w, x, f, g, k, y, z, A int32
	var B, C, D, E, l, F, G, h, H, c, d, I, n, o, J, K int32
	var p, L, N, O, P, Q, R, S, i, T, U, V int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	c = g
	d = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	p = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = v
	g = w
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	H = *(*int32)(unsafe.Add(a, _consts[79]))
	c = H
	d = h
	goto f
g:
	o = 1
	m.StepsLeft = b - 1
	J = Fn10834(m, f, c, o, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == o {
		goto j
	}
	p = J
	goto h
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return p
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, f, u, v, w, g, h, k, x, y, z int32
	var A, B, C, D, l, E, F, c, G, d, e, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	g = l0
	h = l1
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = h
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = u
	h = v
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	G = *(*int32)(unsafe.Add(a, _consts[80]))
	d = G
	e = c
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn10834(m, g, d, 2, e)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
}
func Fn9179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, c, u, v, w, x, y, e, f, g, h int32
	var k, z, A, B, C, D, E, F, l, G, H, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, d, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 20
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = u
	f = v
	g = w
	h = x
	k = y
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 20
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn11027(m, e, i, f, g, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, c, v, w, x, y, d, e, j, k, z int32
	var A, B, C, D, E, F, l, G, H, h, i, I, n, J, K, o int32
	var L, p, N, O, P, Q, R, S, f, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	e = l1
	j = g
	k = g
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = g
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v
	e = w
	j = y
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	h = H
	i = 0
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9430(m, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	if o != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	p = 1
l:
	m.StepsLeft = b
	return p
k:
	p = i
	goto l
}
func Fn9267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, r, s, t, u, v, c, w, x, y, z, d, g, j, k, A int32
	var B, C, D, E, F, G, l, H, I, h, i, J, n, K, L, o int32
	var N, p, q, O, P, Q, R, S, T, e, U, V, W int32
	f = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = f
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	h = j
	i = k
f:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = w
	g = x
	j = z
	k = y
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	h = I
	i = 0
	goto f
g:
	m.StepsLeft = b - 1
	K = Fn7598(m, d, h)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	o = K
	goto h
i:
	if o != 0 {
		goto k
	}
	q = i
l:
	m.StepsLeft = b
	return q
k:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(p)
	q = p
	goto l
}
func Fn9268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aM, aN, aO, aP, aQ, u, aR, aS, aT, j, k, K, aU, aV, aW int32
	var aX, aY, aZ, a0, L, a1, a2, N, c, a3, O, a4, a5, a6, a7, a8 int32
	var a9, ba, l, bb, bc, bd, be, bf, bg, bh, bi, P, bj, bk, Q, bl int32
	var R, bm, bn, bo, bp, bq, S, br, bs, bt, bu, bv, T, bw, U, bx int32
	var by, n, v, f, d, V, W, bz, X, bA, Y, bB, Z, h, w, aa int32
	var x, o, p, q, ab, ac, ad, ae, af, y, z, A, B, r, ag, ah int32
	var ai, C, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var D, g, s, e, E, ax, bC, i, bD, ay, bE, az, bF, aA, F, aB int32
	var t, G, aC, aD, bG, aE, bH, aF, bI, aG, H, aH, aI, aJ, aK, aL int32
	var bJ, bK, bL, bM, bN, bO, I, bP, bQ, bR int32
	_ = bC
	J = 0
	aM = m.G1
	if aM == 2 {
		goto j
	}
	j = l0
	k = l1
	K = J
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	L = J
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	c = K
o:
	a3 = m.G1
	O = 0
	if base.B2i32(a3 == O)|base.B2i32(L == O) != 0 {
		goto p
	}
	U = j
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	j = aR
	k = aS
	K = aT
	goto k
s:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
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
	L = a0
	goto m
n:
	a2 = m.G0
	N = a2 - 16
	m.G0 = N
	c = N
	goto o
p:
	a4 = m.G1
	if a4 == 2 {
		goto t
	}
	l = j
u:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto v
	}
	P = 0
w:
	if base.B2i32(bb == 0)|base.B2i32(P == 0) != 0 {
		goto x
	}
	Q = l
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bw = m.G1
	if bw == 1 {
		goto s
	}
	U = T
	goto q
t:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	l = ba
	goto u
A:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + S
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = l
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + S
	T = 0
	goto a
v:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	P = bi
	goto w
x:
	m.StepsLeft = b - 1
	bj = Fn5934(m, l, 2883)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto A
	}
	Q = bj
	goto y
z:
	R = 1
	T = Q<<(uint(R)%32) | R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	n = c + 12
	v = 4
	f = 0
	d = n & 3
	switch d - 1 {
	case 0:
		goto B
	case 1:
		X = f
		goto b
	case 2:
		Y = f
		goto c
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(uint32(V*-862048943)>>15) | V*1520566272 ^ f
	t = c + 16
	G = int32(uint32(W*461845907)>>21) | W*967612416
	aC = 0
C:
	aD = 0
	switch aC - 1 {
	case 0:
		aF = aD
		goto d
	case 1:
		aE = aD
		goto e
	case 2:
		goto D
	default:
		aH = G
	}
E:
	aI = v ^ aH
	aJ = 16
	aK = (int32(uint32(aI)>>(uint(aJ)%32)) ^ aI) * -2048144789
	aL = (int32(uint32(aK)>>13) ^ aK) * -1028477387
	*(*int32)(unsafe.Add(a, uint32(k))) = by ^ (int32(uint32(aL)>>(uint(aJ)%32)) ^ aL)
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
f:
	aH = (aG ^ H - base.I32_rotl(H, int32(7))) * 461845907
	goto E
c:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Z = 3
	h = d << (uint(Z) % 32)
	w = (Y | bB) << (uint(h) % 32)
	aa = 4
	x = aa - d
	o = x << (uint(Z) % 32)
	p = n + x
	q = v - x
	if uint32(q) < uint32(aa) {
		g = p
		s = f
		e = q
		E = w
		goto g
	}
	ab = v + d
	if ab&4 == 0 {
		goto F
	}
	y = p
	z = f
	A = q
	B = w
G:
	if ab&-4 == 8 {
		g = y
		s = z
		e = A
		E = B
		goto g
	}
	r = y
	ag = z
	ah = A
	ai = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = int32(int64(C<<(uint(o)%32)) | int64(int32(uint32(aj)>>(uint(h)%32))))
	al = -862048943
	am = 15
	an = 1520566272
	ao = int32(int64(int32(uint32(ai)>>(uint(h)%32))) | int64(aj<<(uint(o)%32)))
	ap = int32(uint32(ao*al)>>(uint(am)%32)) | ao*an ^ ag
	aq = 461845907
	ar = 21
	as = 967612416
	at = int32(uint32(ak*al)>>(uint(am)%32)) | ak*an ^ (int32(uint32(ap*aq)>>(uint(ar)%32)) | ap*as)
	au = int32(uint32(at*aq)>>(uint(ar)%32)) | at*as
	av = 8
	aw = r + av
	D = ah - av
	if 3 < uint32(D) {
		r = aw
		ag = au
		ah = D
		ai = C
		goto H
	}
	g = aw
	s = au
	e = D
	E = C
g:
	ax = 0
	bC = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto I
	}
	i = d
J:
	switch i - 1 {
	case 0:
		az = ax
		goto h
	case 1:
		ay = ax
		goto i
	case 2:
		goto K
	default:
		aA = i
	}
L:
	F = int32(int64(aA<<(uint(o)%32)) | int64(int32(uint32(E)>>(uint(h)%32))))
	if uint32(e) < uint32(d) {
		aG = s
		H = F
		goto f
	}
	aB = F*1520566272 | int32(uint32(F*-862048943)>>15) ^ s
	t = g + i
	G = int32(uint32(aB*461845907)>>21) | aB*967612416
	aC = e - i
	goto C
b:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	Y = bA<<8 | X
	goto c
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	X = bz << 16
	goto b
F:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = int32(int64(int32(uint32(w)>>(uint(h)%32))) | int64(ac<<(uint(o)%32)))
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ f
	af = 4
	y = p + af
	z = int32(uint32(ae*461845907)>>21) | ae*967612416
	A = q - af
	B = ac
	goto G
I:
	i = e
	goto J
h:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = az | bF
	goto L
i:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	az = bE<<8 | ay
	goto h
K:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	ay = bD << 16
	goto i
d:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aG = G
	H = aF | bI
	goto f
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	aF = bH<<8 | aE
	goto d
D:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	aE = bG << 16
	goto e
}
func Fn9315(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, I, J, K, L, N, O, P, g, Q, R, S, T, U, V, W int32
	var n, X, o, c, p, Y, Z, aa, q, e, ab, ac, ad, ae, af, r int32
	var ag, ah, s, t, ai, aj, ak, al, am, an, ao, u, ap, aq, h, ar int32
	var as, v, f, d, w, at, i, x, j, au, y, av, aw, z, ax, ay int32
	var az, aA, aB, aC, aD, aE, A, aF, aG, aH, B, aI, k, aJ, C, D int32
	var E, F, G, aK, aL, aM, aN, aO, aP, H, aQ, aR, aS, aT, aU int32
	l = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	g = l0
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	n = l
e:
	X = m.G1
	if X != 0 {
		goto f
	}
	o = g<<2 + 16
	c = o
	p = base.B2i32(uint32(o) < 513)
g:
	Y = m.G1
	if p|Y == 0 {
		goto h
	}
	aa = m.G1
	q = 0
	if base.B2i32(aa == q)|base.B2i32(n == q) != 0 {
		goto i
	}
	k = c
j:
	aJ = m.G1
	if aJ != 0 {
		goto k
	}
	C = int32(uint32(k-12) >> 2)
	D = 127
	if uint32(C) < uint32(D) {
		goto l
	}
	E = D
m:
	F = E
n:
	G = F
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	g = P
	goto c
q:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + H
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = c
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + H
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
	n = W
	goto e
f:
	c = g
	p = l
	goto g
h:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	G = Z
	goto o
i:
	e = 0
	ab = m.G1
	if ab == 2 {
		goto r
	}
	s = e
	t = e
s:
	ai = m.G1
	if ai == 2 {
		goto t
	}
	u = e
u:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	f = s
	d = t
	w = e
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	j = f
y:
	au = m.G1
	y = 0
	if base.B2i32(au == y)|base.B2i32(u == y) != 0 {
		goto z
	}
A:
	aw = m.G1
	if aw == 0 {
		goto B
	}
	z = j
C:
	ax = m.G1
	if ax == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aI = m.G1
	if aI == 1 {
		goto q
	}
	k = B
	goto j
r:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ah
	t = ag
	goto s
E:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 8
	B = 0
	goto a
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = ao
	goto u
v:
	aq = m.G0
	h = aq - 16
	m.G0 = h
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	if ar == 0 {
		goto F
	}
G:
	v = c + 7
	f = v
	d = h
	w = base.B2i32(519 < uint32(v))
	goto w
F:
	m.StepsLeft = b - 1
	as = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = as
	goto G
x:
	if w == 0 {
		goto H
	}
	x = f
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	j = x
	goto y
H:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>3))+uint32(_consts[84]))))
	if uint32(i) < 5 {
		z = i
		goto C
	}
	x = i
	goto I
z:
	m.StepsLeft = b - 1
	Fn5066(m, 25349737, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto E
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ay = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[85])))
	m.G0 = d + 16
	B = ay
	goto a
k:
	F = k
	goto n
l:
	E = C
	goto m
p:
	m.StepsLeft = b
	return G & 255
}
func Fn9353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, f, g, c, k, y int32
	var z, A, B, C, D, E, l, F, G, h, i, H, n, I, J, o int32
	var K, L, N, O, P, Q, R, e, S, T, U int32
	j = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	g = l1
	c = l2
	k = j
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = j
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	i = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = c
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = u
	g = v
	c = w
	k = x
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = h
	goto f
g:
	m.StepsLeft = b - 1
	I = Fn9357(m, f, g, c)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn9354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, V, W, X, Y, k, Z, aa, ab, ac, u, v, g, E, ad int32
	var ae, af, ag, ah, ai, aj, F, ak, al, w, x, am, G, l, an, ao int32
	var ap, aq, ar, e, as, at, au, av, aw, ax, c, y, z, H, I, A int32
	var ay, az, aA, aB, aC, aD, aE, h, aF, J, K, B, i, aG, L, aH int32
	var aI, d, aJ, j, aK, aL, aM, aN, aO, N, aP, O, P, aQ, Q, aR int32
	var aS, R, n, aT, aU, aV, o, aW, aX, aY, C, aZ, a0, a1, p, q int32
	var r, s, a2, a3, a4, a5, a6, a7, f, a8, a9, ba, S, bb, T, bc int32
	var bd, be, bf, bg, bh, bi, t, bj, bk, bl int32
	D = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	u = l0
	v = l1
	g = l2
	E = D
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	F = D
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	x = E
i:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(F == G) != 0 {
		goto j
	}
	T = g
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = Z
	v = aa
	g = ab
	E = ac
	goto e
m:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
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
	F = aj
	goto g
h:
	al = m.G0
	w = al - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	x = w
	goto i
j:
	l = 0
	an = m.G1
	if an == 2 {
		goto n
	}
	c = u
	y = v
	z = g
	H = l
	I = l
	A = l
o:
	ay = m.G1
	if ay == 2 {
		goto p
	}
	h = l
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	B = H
	i = I
s:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(h == L) != 0 {
		goto t
	}
	d = B
u:
	aJ = m.G1
	if aJ != 0 {
		goto v
	}
	j = base.B2i32(c == 0)
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
y:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	O = c
A:
	P = O
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	n = P
D:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	aV = m.G1
	if aV == 0 {
		goto G
	}
	o = n
b:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	C = o
I:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = m.G1
	if bb == 1 {
		goto m
	}
	T = S
	goto k
n:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = as
	y = ax
	z = at
	H = au
	I = av
	A = aw
	goto o
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = s
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	S = 0
	goto c
p:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	h = aE
	goto q
r:
	J = m.G0
	K = J - 16
	m.G0 = K
	B = J
	i = K
	goto s
t:
	m.StepsLeft = b - 1
	aH = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		p = c
		q = B
		r = A
		s = 0
		goto a
	}
	d = aH
	goto u
v:
	j = A
	goto w
x:
	if j != 0 {
		P = c
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL != 1 {
		o = c
		goto b
	}
	m.StepsLeft = b - 1
	aM = Fn4558(m, c)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		o = c
		goto b
	}
	goto y
z:
	m.StepsLeft = b - 1
	aO = Fn4594(m, d, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aP = m.G1
	if aP == N {
		p = c
		q = d
		r = j
		s = N
		goto a
	}
	O = aO
	goto A
C:
	Q = d + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aR&32 != 0 {
		goto M
	}
	R = Q
N:
	n = R
	goto D
M:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aS
	goto N
E:
	m.StepsLeft = b - 1
	Fn9362(m, d, n, y, z)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = n
		q = d
		r = j
		s = 2
		goto a
	}
	goto F
G:
	m.G0 = i + 16
	S = d
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	C = aY
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25205852, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		p = C
		q = d
		r = j
		s = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = x + 16
	m.StepsLeft = b
	return T
}
func Fn9372(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, i, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, j, E, F, h, G, H, k, I, c, J, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = f
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	c = e
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = u
	f = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = f
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	c = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 27863776
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9374(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, i, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, j, E, F, h, G, H, k, I, c, J, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = f
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	c = e
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = u
	f = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = f
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	c = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 27863784
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9376(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, i, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, j, E, F, h, G, H, k, I, c, J, l, n int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	j = 0
	if base.B2i32(D == j)|base.B2i32(g == j) != 0 {
		goto f
	}
	h = f
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	c = e
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = u
	f = v
	goto c
a:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5775(m, 48)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = f
		n = 0
		goto a
	}
	h = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn5775(m, 24)
	a = m.M
	b = m.StepsLeft
	k = 1
	I = m.G1
	if I == k {
		l = h
		n = k
		goto a
	}
	c = H
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 27863792
	*(*int64)(unsafe.Add(a, uint32(c))) = 770
	m.StepsLeft = b
	return c
}
func Fn9390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, c, f, g, h, A int32
	var B, C, D, E, F, G, l, H, I, J, K, i, n, o, j, L int32
	var p, N, O, q, P, Q, R, S, T, U, V, e, W, X, Y int32
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	f = l1
	g = l2
	h = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	l = k
d:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = -1
	n = base.B2i32(J == int32(1)<<(uint(K)%32))
f:
	if n != 0 {
		goto g
	}
	o = 1
h:
	j = 0
	L = m.G1
	if base.B2i32(L == j)|base.B2i32(l == j) != 0 {
		goto i
	}
	p = j
j:
	if p != 0 {
		goto k
	}
	q = i
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = w
	f = x
	g = y
	h = z
	goto b
n:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto d
e:
	i = h
	n = h
	goto f
g:
	o = H
	goto h
i:
	p = o
	goto j
k:
	m.StepsLeft = b - 1
	N = Fn9386(m, c, f, g)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto n
	}
	q = N
	goto l
m:
	m.StepsLeft = b
	return q
}
func Fn9491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, c, f, j, y, z, A int32
	var B, C, D, E, k, F, l, G, H, n, I, d, g, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, h, U, V, W int32
	i = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	f = l1
	j = i
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	k = i
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	d = c
	g = j
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(k == o) != 0 {
		goto g
	}
	p = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = v
	f = w
	j = x
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
	goto d
e:
	l = c + 16
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if G&32 != 0 {
		goto k
	}
	n = l
l:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = I
	g = n
	goto f
k:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	n = H
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn9492(m, g, d, f)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn9495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[87]))
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	h = G
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9473(m, h, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[87]))
	H = *(*int32)(unsafe.Add(a, _consts[89]))
	h = G
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9473(m, h, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, c, u, v, w, x, d, g, j, k, y int32
	var z, A, B, C, D, E, l, F, G, H, h, i, I, n, J, K int32
	var o, L, N, O, P, Q, R, S, e, T, U, V int32
	f = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	g = l1
	j = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = j
	i = k
f:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = u
	g = v
	j = x
	k = w
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[87]))
	H = *(*int32)(unsafe.Add(a, _consts[90]))
	h = G
	i = H
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn9473(m, h, d, g, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	o = J
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, c, v, w, x, y, d, g, e, k, z int32
	var A, B, C, D, E, F, l, G, H, I, n, h, i, J, o, K int32
	var L, p, N, O, P, Q, R, S, T, f, U, V, W int32
	j = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	d = l0
	g = l1
	e = l2
	k = j
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = j
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = e
	i = k
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	p = d
h:
	N = m.G1
	if N == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = v
	g = w
	e = x
	k = y
	goto b
j:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 4
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	if e == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+68)))
	n = I & 16777215
l:
	h = n
	i = H
	goto f
k:
	n = 0
	goto l
g:
	m.StepsLeft = b - 1
	K = Fn9504(m, i, d, g, h)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	p = K
	goto h
i:
	m.StepsLeft = b
	return p
}
func Fn9521(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, n, ai, aj, ak, c, C, o, al, am, an int32
	var ao, ap, aq, ar, p, as, at, f, au, g, av, D, h, aw, q, d int32
	var E, F, G, H, r, I, J, K, s, L, N, ax, e, O, t, ay int32
	var P, u, az, aA, aB, aC, aD, Q, aE, aF, R, S, aG, aH, aI, aJ int32
	var aK, aL, aM, T, aN, aO, i, aP, v, U, aQ, aR, w, x, j, aS int32
	var V, aT, aU, y, aV, W, aW, aX, X, k, aY, aZ, a0, a1, a2, a3 int32
	var a4, Y, a5, a6, a7, z, a8, A, a9, ba, Z, bb, aa, bc, ab, ac int32
	var bd, be, bf, bg, bh, bi, B, bj, bk, bl int32
	l = 0
	ad = m.G1
	if ad == 2 {
		goto f
	}
	c = l0
	C = l
	o = l
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	p = l
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	t = C
k:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(p == P) != 0 {
		goto l
	}
	A = o
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	aa = c
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ai
	C = ak
	o = aj
	goto g
e:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ab
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	m.StepsLeft = b
	return 0
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = ar
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 0 {
		goto q
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if av == 0 {
		e = g
		goto b
	}
	D = 3
	h = c + D
	if h&D == 0 {
		d = h
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aw == 0 {
		e = h
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		e = q
		goto b
	}
	d = q
a:
	E = d - 5
	F = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	r = F + G
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = r
		goto r
	}
	K = H
	s = r
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ax != 0 {
		K = N
		s = s + L
		goto s
	}
	e = N
b:
	O = e - c
t:
	t = O
	goto k
q:
	O = 0
	goto t
l:
	u = 0
	az = m.G1
	if az == 2 {
		goto u
	}
	R = u
	S = u
v:
	aG = m.G1
	if aG == 2 {
		goto w
	}
	T = u
x:
	aN = m.G1
	if aN == 0 {
		goto y
	}
	i = S
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	x = R
	j = i
B:
	aS = m.G1
	V = 0
	if base.B2i32(aS == V)|base.B2i32(T == V) != 0 {
		goto C
	}
	y = x
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	X = j
F:
	k = X
c:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		ab = o
		ac = 0
		goto e
	}
	A = z
	goto m
u:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 8
	aD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = aF
	S = aE
	goto v
H:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
	z = 0
	goto d
w:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = aM
	goto x
y:
	aO = *(*int32)(unsafe.Add(a, _consts[91]))
	i = aO
	goto z
A:
	if i != 0 {
		k = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	if !(0 <= v) {
		x = v
		j = 0
		goto B
	}
	U = v & 16777215
	aQ = *(*int32)(unsafe.Add(a, _consts[34]))
	if U < aQ {
		goto I
	}
	w = 0
J:
	*(*int32)(unsafe.Add(a, _consts[91])) = w
	z = w
	goto d
I:
	aR = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[35])))
	w = aR
	goto J
C:
	m.StepsLeft = b - 1
	aT = Fn4615(m)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto H
	}
	y = aT
	goto D
E:
	if y < 0 {
		k = j
		goto c
	}
	W = y & 16777215
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	if aW <= W {
		k = 0
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[35])))
	X = aX
	goto F
G:
	z = k
	goto d
n:
	m.StepsLeft = b - 1
	ba = Fn9520(m, c, t, A)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		ab = A
		ac = Z
		goto e
	}
	aa = ba
	goto o
p:
	m.StepsLeft = b
	return aa
}
func Fn9537(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, B, aA, aB, aC, c, C, Q, aD, aE, aF int32
	var aG, aH, aI, aJ, D, aK, aL, p, aM, q, aN, R, r, aO, E, d int32
	var S, T, U, V, F, W, X, Y, G, Z, aa, aP, g, ab, s, aQ int32
	var ac, h, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, t, ad, ae int32
	var af, ag, a1, a2, a3, a4, a5, a6, a7, u, a8, a9, ah, ai, aj, H int32
	var ba, bb, j, k, l, v, bc, ak, w, bd, al, be, bf, n, bg, am int32
	var e, an, bh, ao, x, bi, bj, ap, bk, f, bl, I, bm, y, bn, bo int32
	var J, bp, bq, aq, br, K, L, N, O, bs, bt, bu, bv, bw, bx, o int32
	var by, bz, bA, ar, bB, z, bC, bD, as, bE, bF, at, au, bG, bH, bI int32
	var bJ, bK, bL, P, bM, bN, bO int32
	_ = bD
	A = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	C = A
	Q = A
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	D = A
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	s = Q
k:
	aQ = m.G1
	ac = 0
	if base.B2i32(aQ == ac)|base.B2i32(D == ac) != 0 {
		goto l
	}
	z = C
m:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(D == 1) != 0 {
		goto n
	}
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = aA
	C = aC
	Q = aB
	goto g
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = au
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = at
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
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
	D = aJ
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL == 0 {
		goto q
	}
	p = c + 1
	if p&3 == 0 {
		d = p
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		g = p
		goto b
	}
	q = c + 2
	if q&3 == 0 {
		d = q
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN == 0 {
		g = q
		goto b
	}
	R = 3
	r = c + R
	if r&R == 0 {
		d = r
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		g = r
		goto b
	}
	E = c + 4
	if E&3 != 0 {
		g = E
		goto b
	}
	d = E
a:
	S = d - 5
	T = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	F = T + U
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = F
		goto r
	}
	Y = V
	G = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aP != 0 {
		Y = aa
		G = G + Z
		goto s
	}
	g = aa
b:
	ab = g - c
t:
	s = ab
	goto k
q:
	ab = 0
	goto t
l:
	h = 0
	aR = m.G1
	if aR == 2 {
		goto u
	}
	t = s
	ad = h
	ae = h
	af = h
	ag = h
v:
	a1 = m.G1
	if a1 == 2 {
		goto w
	}
	u = h
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	j = ad
	k = ae
	l = af
	v = ag
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	w = t
B:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(u == al) != 0 {
		goto C
	}
	n = j
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	e = w
	an = n
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	x = an
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	f = x
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	I = k
L:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
	J = e
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
P:
	aq = f
Q:
	br = m.G1
	if br == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = m.G1
	if bB == 1 {
		at = C
		au = 0
		goto d
	}
	z = ar
	goto m
u:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = aW
	ad = a0
	ae = aX
	af = aY
	ag = aZ
	goto v
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = O
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ar = 0
	goto e
w:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto x
y:
	a9 = m.G0
	ah = a9 - 16
	m.G0 = ah
	ai = t + 17
	aj = 24
	if uint32(aj) < uint32(ai) {
		goto S
	}
	H = aj
T:
	m.StepsLeft = b - 1
	ba = Fn5755(m, H)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, _consts[87]))
	j = base.B2i32(ba == 0)
	k = H
	l = ah
	v = bb
	goto z
S:
	H = ai
	goto T
A:
	if j != 0 {
		e = t
		an = j
		goto F
	}
	m.StepsLeft = b - 1
	ak = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	w = ak
	goto B
C:
	m.StepsLeft = b - 1
	be = Fn5601(m, w, v, 5, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		K = w
		L = j
		N = k
		O = 0
		goto c
	}
	n = be
	goto D
E:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(n+16))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(n+12))) = am
	aq = n
	goto Q
G:
	m.StepsLeft = b - 1
	ao = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	x = ao
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn5601(m, x, v, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bk = m.G1
	if bk == ap {
		K = e
		L = x
		N = k
		O = ap
		goto c
	}
	f = bj
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	I = f + 16
	goto L
M:
	y = 1
	m.StepsLeft = b - 1
	bn = Fn5803(m, y, e, y, y)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == y {
		K = e
		L = f
		N = I
		O = 2
		goto c
	}
	J = bn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bq)
	goto P
R:
	m.G0 = l + 16
	ar = aq
	goto e
n:
	m.StepsLeft = b - 1
	bD = Fn9518(m, z, c, s)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		at = z
		au = as
		goto d
	}
	goto o
p:
	m.StepsLeft = b
	return z
}
func Fn9657(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, F, G, H, I, J, r, K, L, d, h, N, O, P, Q, R int32
	var S, T, i, U, f, V, j, e, W, k, s, X, Y, l, t, Z int32
	var aa, n, u, ab, ac, v, g, ad, o, w, c, ae, x, af, ag, p int32
	var ah, y, ai, aj, z, ak, A, B, al, C, D, am, an, ao, ap, aq int32
	var ar, E, as, at, au int32
	q = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	d = l0
	h = q
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	i = q
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	c = d
i:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(i == x) != 0 {
		goto j
	}
	p = h
k:
	ah = m.G1
	if p != 0 {
		goto l
	}
	y = 1
m:
	if y != 0 {
		goto n
	}
	B = c
o:
	al = m.G1
	if al == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = K
	h = L
	goto e
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	m.StepsLeft = b
	return 0
f:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = T
	goto g
h:
	f = 0
	V = m.G0
	j = V - 16
	if 174 < uint32(d) {
		goto q
	}
	e = d
r:
	if e == 0 {
		o = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(W) <= uint32(e) {
		o = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	s = k + 20
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if X&1 == 0 {
		goto s
	}
	l = s
t:
	t = int32(uint32(e) >> 9)
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(Z) <= uint32(t) {
		g = f
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = *(*int32)(unsafe.Add(a, uint32(aa+t<<2)))
	if n == 0 {
		g = f
		goto c
	}
	u = n + 20
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if ab&1 == 0 {
		goto u
	}
	v = u
v:
	g = v + e&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	if g == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = ad
b:
	w = o
x:
	c = w
	goto i
q:
	e = int32(uint32(d) >> 4)
	goto r
s:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	l = Y
	goto t
u:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	v = ac
	goto v
w:
	w = 0
	goto x
j:
	m.StepsLeft = b - 1
	af = Fn9655(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		C = h
		D = 0
		goto a
	}
	p = af
	goto k
l:
	y = ah
	goto m
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	A = c
z:
	B = A
	goto o
y:
	m.StepsLeft = b - 1
	aj = Fn9640(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ak = m.G1
	if ak == z {
		C = p
		D = z
		goto a
	}
	A = aj
	goto z
p:
	m.StepsLeft = b
	return B
}
func Fn9711(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, b, k, D, E, F, G, H int32
	var I, J, l, K, f, L, n, o, d, e, N, p, g, O, q, r int32
	var h, P, s, Q, R, t, u, S, T, U, V, W, X, Y, v, Z int32
	var aa, ab int32
	i = 0
	w = m.G1
	if w == 2 {
		goto d
	}
	b = l0
	k = i
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	l = i
g:
	K = m.G1
	if K != 0 {
		goto h
	}
	f = base.B2i32(b == 0)
i:
	L = m.G1
	if L == 0 {
		goto j
	}
	h = f
k:
	P = m.G1
	s = 0
	if base.B2i32(P == s)|base.B2i32(l == s) != 0 {
		goto l
	}
	t = b
m:
	u = t
n:
	S = m.G1
	if S == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = B
	k = C
	goto e
p:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = c
	return 0
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	l = J
	goto g
h:
	f = k
	goto i
j:
	if f != 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&2048 != 0 {
		goto b
	}
	if n&16415 != 16389 {
		u = b
		goto n
	}
b:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	d = b + 4
a:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto q
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if N&8220 != 0 {
		goto r
	}
	q = e
s:
	r = q
t:
	h = r
	goto k
c:
	switch b {
	case 0:
		d = 28506244
		goto a
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	if b&1 != 0 {
		goto w
	}
	o = 28507740
x:
	d = o
	goto a
v:
	d = 28506240
	goto a
u:
	d = 28506236
	goto a
w:
	o = 28506172
	goto x
q:
	r = 0
	goto t
r:
	p = e
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = *(*int32)(unsafe.Add(a, uint32(p+20)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if O&8220 != 0 {
		p = g
		goto y
	}
	q = g
	goto s
l:
	m.StepsLeft = c - 1
	Q = Fn9510(m, h, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto p
	}
	t = Q
	goto m
o:
	m.StepsLeft = c
	return u
}
func Fn9746(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, k, u, v, c, g, w, x, y, z, A int32
	var B, C, d, D, l, E, F, e, G, H, n, I, f, J, K, L int32
	var h, i, N, O, P, Q, R, S, o, T, U, V int32
	j = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	g = j
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	d = j
e:
	D = m.G1
	l = 0
	if base.B2i32(D == l)|base.B2i32(d == l) != 0 {
		goto f
	}
	e = g
g:
	G = m.G1
	if base.B2i32(G == 0)|base.B2i32(d == 1) != 0 {
		goto h
	}
	f = e
i:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 2) != 0 {
		goto j
	}
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = u
	g = v
	goto c
a:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn9829(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		h = g
		i = 0
		goto a
	}
	e = E
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn9591(m, c, 0, e)
	a = m.M
	b = m.StepsLeft
	n = 1
	I = m.G1
	if I == n {
		h = e
		i = n
		goto a
	}
	f = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn9571(m, f, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		h = f
		i = 2
		goto a
	}
	goto k
l:
	m.StepsLeft = b
	return f
}
func Fn9794(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak, n int32
	var al, f, am, o, an, ao, z, h, ap, p, A, aq, ar, q, B, as int32
	var at, r, C, au, av, D, i, aw, s, t, j, ax, E, F, ay, az int32
	var e, aA, G, H, aB, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, g int32
	var I, J, aK, aL, aM, aN, aO, aP, aQ, K, aR, L, aS, k, l, aT int32
	var N, w, aU, aV, d, aW, x, O, aX, P, Q, aY, aZ, a0, a1, a2 int32
	var a3, y, a4, a5, a6, R, S, a7, T, a8, U, V, a9, ba, bb, bc int32
	var bd, W, be, bf, bg, bh, bi int32
	X = m.G1
	if X == 2 {
		goto g
	}
	c = l0
h:
	ae = m.G1
	if ae == 2 {
		goto i
	}
	n = 0
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	j = c
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(n == E) != 0 {
		goto m
	}
	e = j
n:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)&base.B2i32(G <= e+1073741824) != 0 {
		goto o
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	T = e
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto h
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = V
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + W
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = U
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + W
	m.StepsLeft = b
	return 0
i:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	n = ak
	goto j
k:
	f = 0
	am = m.G0
	o = am - 16
	if c == f {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 20 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = ao
c:
	j = t
	goto l
a:
	if 44799 < uint32(c) {
		goto s
	}
	z = 8
t:
	h = int32(uint32(c) >> (uint(z) % 32))
	if h == 0 {
		s = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(ap) <= uint32(h) {
		s = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	A = p + 20
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if aq&1 == 0 {
		goto u
	}
	q = A
v:
	B = int32(uint32(h) >> 9)
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(as) <= uint32(B) {
		i = f
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = *(*int32)(unsafe.Add(a, uint32(at+B<<2)))
	if r == 0 {
		i = f
		goto e
	}
	C = r + 20
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if au&1 == 0 {
		goto w
	}
	D = C
x:
	i = D + h&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	if i == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	s = aw
d:
	t = s
	goto c
s:
	z = 12
	goto t
u:
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	q = ar
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	D = av
	goto x
y:
	t = 0
	goto c
m:
	F = 0
	m.StepsLeft = b - 1
	ay = Fn9563(m, j, F)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		U = j
		V = F
		goto b
	}
	e = ay
	goto n
o:
	H = 1
	m.StepsLeft = b
	return e<<(uint(H)%32) | H
p:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto z
	}
	g = e
	I = u
	J = u
A:
	aK = m.G1
	if aK == 2 {
		goto B
	}
	K = u
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	k = I
	l = J
E:
	aT = m.G1
	N = 0
	if base.B2i32(aT == N)|base.B2i32(K == N) != 0 {
		goto F
	}
	d = k
G:
	aW = m.G1
	if aW == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = 1
	a7 = m.G1
	if a7 == S {
		U = e
		V = S
		goto b
	}
	T = R
	goto q
z:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	g = aH
	I = aI
	J = aJ
	goto A
I:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	R = 0
	goto f
B:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	K = aQ
	goto C
D:
	L = g >> 31
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aS
	l = L ^ g - L
	goto E
F:
	w = 1
	m.StepsLeft = b - 1
	aU = Fn4174(m, k, w, w)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == w {
		goto I
	}
	d = aU
	goto G
H:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&16384 != 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = l
	P = x
	Q = 1
K:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Q
	if g < 0 {
		goto L
	}
M:
	R = d
	goto f
J:
	O = x&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	P = O
	Q = l
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = P & -8193
	goto M
r:
	m.StepsLeft = b
	return T
}
func Fn9797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 == 0 {
		goto y
	}
	R = Q
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn9717(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn9451(m, 28472744, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn9798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 == 0 {
		goto y
	}
	R = Q
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn9718(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn9451(m, 28472744, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 == 0 {
		goto y
	}
	R = Q
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn9719(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn9451(m, 28472744, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, p, ah, ai, aj, h, q, c, ak, al, am, an int32
	var ao, ap, aq, r, ar, e, as, s, at, au, N, i, av, t, O, aw int32
	var ax, u, P, ay, az, v, Q, aA, aB, R, j, aC, w, x, y, aD int32
	var S, aE, aF, k, aG, z, aH, aI, aJ, aK, aL, A, aM, aN, aO, B int32
	var T, C, aP, aQ, aR, aS, aT, aU, aV, l, aW, aX, f, n, D, aY int32
	var U, V, aZ, a0, g, a1, o, a2, E, F, a3, W, a4, a5, d, a6 int32
	var a7, a8, a9, ba, G, bb, H, I, J, bc, bd, be, bf, bg, bh, K int32
	var bi, bj, bk, X, Y, bl, Z, bm, aa, ab, bn, bo, bp, bq, br, bs int32
	var L, bt, bu, bv int32
	ac = m.G1
	if ac == 2 {
		goto j
	}
	h = l0
	q = l1
	c = l2
k:
	ak = m.G1
	if ak == 2 {
		goto l
	}
	r = 0
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	y = c
o:
	aD = m.G1
	S = 0
	if base.B2i32(aD == S)|base.B2i32(r == S) != 0 {
		goto p
	}
	k = h
q:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	Z = k
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h = ah
	q = ai
	c = aj
	goto k
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ab
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	m.StepsLeft = b
	return 0
l:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto m
n:
	e = 0
	as = m.G0
	s = as - 16
	if c == e {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 20 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = au
d:
	y = x
	goto o
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	i = int32(uint32(c) >> (uint(N) % 32))
	if i == 0 {
		w = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(av) <= uint32(i) {
		w = e
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	O = t + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if aw&1 == 0 {
		goto w
	}
	u = O
x:
	P = int32(uint32(i) >> 9)
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ay) <= uint32(P) {
		j = e
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = *(*int32)(unsafe.Add(a, uint32(az+P<<2)))
	if v == 0 {
		j = e
		goto f
	}
	Q = v + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if aA&1 == 0 {
		goto y
	}
	R = Q
z:
	j = R + i&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	if j == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j+4)))
	w = aC
e:
	x = w
	goto d
u:
	N = 12
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	u = ax
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aB
	goto z
A:
	x = 0
	goto d
p:
	m.StepsLeft = b - 1
	aE = Fn9720(m, h, q, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		aa = h
		ab = 0
		goto c
	}
	k = aE
	goto q
r:
	z = 0
	aH = m.G1
	if aH == 2 {
		goto B
	}
	B = k
	T = z
	C = z
C:
	aP = m.G1
	if aP == 2 {
		goto D
	}
	l = z
E:
	aW = m.G1
	if aW == 0 {
		goto F
	}
	n = B
	D = T
G:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(l == U) != 0 {
		goto H
	}
	g = n
I:
	a1 = m.G1
	if a1 != 0 {
		goto J
	}
	o = base.B2i32(g&1 == 0)
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	F = g
M:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto N
	}
O:
	a5 = m.G1
	if a5 == 0 {
		goto P
	}
	d = F
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(l == 2) != 0 {
		goto T
	}
U:
	ba = m.G1
	if ba == 0 {
		goto V
	}
	G = d
g:
	bb = m.G1
	if bb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 1
	bl = m.G1
	if bl == Y {
		aa = k
		ab = Y
		goto c
	}
	Z = X
	goto s
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = aM
	T = aO
	C = aN
	goto C
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	X = 0
	goto h
D:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto E
F:
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	n = f + 8 | 1
	D = f
	goto G
H:
	V = 1
	m.StepsLeft = b - 1
	aZ = Fn9451(m, 28472744, n, V)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == V {
		H = n
		I = C
		J = 0
		goto b
	}
	g = aZ
	goto I
J:
	o = C
	goto K
L:
	if o != 0 {
		d = g
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	if E&255 == 14 {
		G = E
		goto g
	}
	F = E
	goto M
N:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		H = F
		I = o
		J = W
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if d == 0 {
		goto i
	}
	if d&2 != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&31 == 20 {
		G = d
		goto g
	}
i:
	goto S
T:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		H = d
		I = o
		J = 2
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = D + 16
	X = G
	goto h
t:
	m.StepsLeft = b
	return Z
}
func Fn9846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, c, w, x, y, z, j, g, d, h, A, B int32
	var C, D, E, F, G, k, H, l, n, o, e, i, I, p, J, K int32
	var q, L, N, O, P, Q, R, S, f, T, U, V int32
	r = m.G1
	if r == 2 {
		goto a
	}
	j = l0
	g = l1
	d = l2
	h = l4
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	k = 0
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	e = j
	i = d
f:
	I = m.G1
	p = 0
	if base.B2i32(I == p)|base.B2i32(k == p) != 0 {
		goto g
	}
	q = e
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = w
	g = x
	d = y
	h = z
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	if d == l {
		goto k
	}
	n = d
l:
	if l == l3 {
		goto m
	}
	o = l3
n:
	e = o
	i = n
	goto f
k:
	n = 10
	goto l
m:
	o = 10
	goto n
g:
	m.StepsLeft = b - 1
	J = Fn9556(m, g, i, e, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	q = J
	goto h
i:
	m.StepsLeft = b
	return q
}
func Fn9914(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, h, u, v, d, e, w, x, y, z, A, B int32
	var C, f, D, i, E, F, c, G, g, H, I, J, j, K, L, k int32
	var l, n, N, O, P, Q, R, S, o, T, U, V int32
	p = m.G1
	if p == 2 {
		goto c
	}
	d = l0
	e = l1
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	f = 0
f:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(f == i) != 0 {
		goto g
	}
	c = e
h:
	G = m.G1
	if G != 0 {
		goto i
	}
	g = base.B2i32(c == 0)
j:
	H = m.G1
	if H == 0 {
		goto k
	}
l:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(f == 1) != 0 {
		goto m
	}
a:
	L = m.G1
	if L == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = u
	e = v
	goto d
b:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto f
g:
	m.StepsLeft = b - 1
	E = Fn9887(m, d, e)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		k = d
		l = e
		n = 0
		goto b
	}
	c = E
	goto h
i:
	g = d
	goto j
k:
	if g != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if I&8 != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn10560(m, c)
	a = m.M
	b = m.StepsLeft
	j = 1
	K = m.G1
	if K == j {
		k = g
		l = c
		n = j
		goto b
	}
	goto a
n:
	m.StepsLeft = b
	return c
}
func Fn9954(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, d, h, p, e, i, j, q, r, f, s, t, g, k, u int32
	var v, l, c, w, n int32
	b = 0
	o = m.G0
	d = o - 16
	if base.B2i32(l0&1 == b)&base.B2i32(175 <= uint32(l0)) == b {
		goto b
	}
	h = int32(uint32(l0) >> 4)
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(h) < uint32(p) {
		goto c
	}
	n = b
d:
	return n
b:
	return l0<<8 | 14
c:
	e = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	i = int32(uint32(l0) >> 13)
	j = e + 20
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if q&1 == 0 {
		goto e
	}
	f = j
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(s) <= uint32(i) {
		c = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = *(*int32)(unsafe.Add(a, uint32(t+i<<2)))
	if g == 0 {
		c = b
		goto a
	}
	k = g + 20
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if u&1 == 0 {
		goto g
	}
	l = k
h:
	c = l + h&511<<3 + 8
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	if c == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = r
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	l = v
	goto h
i:
	return 0
}
func Fn10067(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var f, D, g, h, i, j, E, k, F, G, l, d, H, n, I, J int32
	var K, L, N, O, P, o, Q, R, S, T, U int32
	var V int64
	e = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	f = e
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	k = e
g:
	F = m.G1
	if F == 0 {
		goto h
	}
	d = c
i:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(f == n) != 0 {
		goto j
	}
a:
	J = m.G1
	if J == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto c
l:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(N))) = P + o
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + o
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	f = C
	goto e
f:
	g = 4
	h = *(*int32)(unsafe.Add(a, uint32(c+g)))
	i = *(*int32)(unsafe.Add(a, uint32(h+16)))
	j = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(j+g))) = i
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	k = E
	goto g
h:
	if k != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(G+4)))
	V = *(*int64)(unsafe.Add(a, uint32(l)))
	if V != 0 {
		goto a
	}
	d = l
	goto i
j:
	m.StepsLeft = b - 1
	Fn10074(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 2
}
func Fn10129(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, g, u, v, c, h, w, x, y, z, A int32
	var B, C, i, D, E, j, F, k, e, l, G, H, f, I, n, J int32
	var K, L, N, O, P, Q, o, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	h = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	i = d
e:
	D = m.G1
	if D == 0 {
		goto f
	}
	e = h
	l = d
g:
	G = m.G1
	if G == 0 {
		goto h
	}
	f = c
i:
	I = m.G1
	n = 0
	if base.B2i32(I == n)|base.B2i32(i == n) != 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
	h = v
	goto c
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 8
	m.StepsLeft = b
	return
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = C
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	j = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F | 2
	k = *(*int32)(unsafe.Add(a, uint32(c+192)))
	e = k
	l = base.B2i32(k == 0)
	goto g
h:
	if l != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+196)))
	f = H
	goto i
j:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto a
	goto a
}
func Fn10138(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, z, A, B, C, k, D, E, c, l, F, G, H, I, J int32
	var K, L, d, N, n, O, P, Q, e, R, o, S, T, f, U, V int32
	var W, X, Y, p, Z, aa, q, r, ab, ac, ad, ae, af, ag, ah, s int32
	var ai, aj, g, ak, al, am, h, i, an, t, ao, ap, aq, ar, as, at int32
	var au, av, u, aw, ax, ay, v, az, aA, w, aB, aC, aD, aE, aF, aG int32
	var x, aH, aI, aJ int32
	j = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	l = j
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	d = j
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	e = l
g:
	R = m.G1
	o = 0
	if base.B2i32(R == o)|base.B2i32(d == o) != 0 {
		goto h
	}
i:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	m.StepsLeft = b
	return
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = D
	l = E
	goto c
a:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = w
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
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
	d = L
	goto e
f:
	n = c + 160
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	P = O | 3
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = Q
	goto g
h:
	m.StepsLeft = b - 1
	Fn8333(m, e, c)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		w = 0
		goto a
	}
	goto i
j:
	f = 0
	U = m.G1
	if U == 2 {
		goto m
	}
	q = f
	r = f
n:
	ab = m.G1
	if ab == 2 {
		goto o
	}
	s = f
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	h = q
	i = r
r:
	an = m.G1
	t = 0
	if base.B2i32(an == t)|base.B2i32(s == t) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
v:
	v = 1
	az = m.G1
	if az == v {
		w = v
		goto a
	}
	goto k
m:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aa
	r = Z
	goto n
w:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 8
	goto v
o:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto p
q:
	aj = m.G0
	g = aj - 16
	m.G0 = g
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	al = Fn5255(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn9933(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	h = ak
	i = g
	goto r
s:
	m.StepsLeft = b - 1
	Fn5036(m, h, 25266641, i)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto w
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, i, R, S, T, j, c, k, U, V, W, X int32
	var Y, Z, aa, l, ab, d, ac, v, w, ad, ae, af, ag, ah, e, ai int32
	var aj, ak, al, f, n, o, x, am, an, ao, ap, aq, ar, as, y, at int32
	var au, p, av, z, aw, ax, A, ay, az, aA, aB, aC, aD, aE, g, aF int32
	var aG, aH, B, aI, q, aJ, aK, aL, aM, aN, aO, C, aP, aQ, h, r int32
	var aR, aS, aT, aU, aV, aW, aX, s, aY, D, aZ, a0, t, a1, E, a2 int32
	var a3, F, G, a4, a5, a6, a7, a8, a9, H, ba, bb, bc, I, bd, be int32
	var J, K, bf, bg, bh, bi, bj, bk, u, bl, bm, bn int32
	L = m.G1
	if L == 2 {
		goto d
	}
	j = l0
	c = l2
	k = l3
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = 0
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	d = j
i:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(l == v) != 0 {
		goto j
	}
	q = d
k:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
m:
	be = m.G1
	if be == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = R
	c = S
	k = T
	goto e
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = K
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto g
h:
	if j != 0 {
		goto o
	}
	d = l1 - c
	goto i
j:
	w = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	f = d
	n = c
	o = k
	x = w
q:
	am = m.G1
	if am == 2 {
		goto r
	}
	y = w
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	p = x
u:
	av = m.G1
	z = 0
	if base.B2i32(av == z)|base.B2i32(y == z) != 0 {
		goto v
	}
	A = f
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aI = m.G1
	if aI == 1 {
		J = d
		K = 0
		goto a
	}
	q = B
	goto k
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = ai
	n = aj
	o = ak
	x = al
	goto q
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	B = 0
	goto b
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = as
	goto s
t:
	au = *(*int32)(unsafe.Add(a, _consts[87]))
	p = au
	goto u
v:
	m.StepsLeft = b - 1
	aw = Fn9473(m, p, f, n, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	A = aw
	goto w
x:
	B = A
	goto b
l:
	aK = m.G1
	if aK == 2 {
		goto z
	}
	h = 68
	r = q
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	s = 0
C:
	aY = m.G1
	D = 0
	if base.B2i32(aY == D)|base.B2i32(s == D) != 0 {
		goto D
	}
	t = h
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
I:
	I = 1
	bd = m.G1
	if bd == I {
		J = q
		K = I
		goto a
	}
	goto m
z:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = aP
	r = aQ
	goto A
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = G
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	goto I
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	s = aX
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn5164(m, h, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		F = h
		G = 0
		goto c
	}
	t = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn5210(m, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	a2 = m.G1
	if a2 == E {
		F = t
		G = E
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, x, y, z, A, B, C, c, D, E, F, G, H, I, J int32
	var f, K, h, L, N, O, i, P, Q, R, S, T, U, V, d, W int32
	var X, Y, Z, aa, ab, ac, ad, j, k, l, ae, af, n, ag, ah, ai int32
	var aj, ak, al, o, am, an, ao, ap, aq, p, ar, q, e, as, at, r int32
	var au, s, av, t, u, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF int32
	g = 0
	w = m.G1
	if w == 2 {
		goto d
	}
	c = l0
e:
	D = m.G1
	if D == 2 {
		goto f
	}
	f = g
g:
	K = m.G1
	if K != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	L = m.G1
	if L == 0 {
		goto j
	}
k:
	O = m.G1
	i = 0
	if base.B2i32(O == i)|base.B2i32(f == i) != 0 {
		goto l
	}
	q = c
m:
	e = q
n:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	s = e
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	c = C
	goto e
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = u
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + v
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = t
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + v
	m.StepsLeft = b
	return 0
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	f = J
	goto g
h:
	h = g
	goto i
j:
	if h != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&31 == 10 {
		e = c
		goto n
	}
b:
	goto k
l:
	P = m.G1
	if P == 2 {
		goto r
	}
	d = c
s:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto t
	}
	j = 0
u:
	if base.B2i32(W == 0)|base.B2i32(j == 0) != 0 {
		goto v
	}
	n = d
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = m.G1
	if ar == 1 {
		t = c
		u = 0
		goto a
	}
	q = p
	goto m
r:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = V
	goto s
y:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = k
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + o
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + o
	p = 0
	goto c
t:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = ad
	goto u
v:
	k = 0
	l = 1
	m.StepsLeft = b - 1
	ae = Fn7630(m, d, k, l)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == l {
		goto y
	}
	n = ae
	goto w
x:
	p = n
	goto c
o:
	m.StepsLeft = b - 1
	at = Fn4224(m, e, 10)
	a = m.M
	b = m.StepsLeft
	r = 1
	au = m.G1
	if au == r {
		t = e
		u = r
		goto a
	}
	s = at
	goto p
q:
	m.StepsLeft = b
	return s
}
func Fn10334(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, e, t, u, v, d, f, i, w, x, y int32
	var z, A, B, C, j, D, E, k, c, F, l, n, G, H, I, J int32
	var K, L, N, O, P, Q, g, R, S, T int32
	var U int64
	h = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	d = l0
	f = l1
	i = h
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = h
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	c = i
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(j == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = t
	f = u
	i = v
	goto b
k:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = C
	goto d
e:
	E = m.G0
	k = E - 16
	m.G0 = k
	c = k
	goto f
g:
	n = 1
	m.StepsLeft = b - 1
	Fn10335(m, c, f, n)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == n {
		goto k
	}
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	J = base.I32_div_s(I, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(J)
	m.G0 = c + 16
	goto j
}
func Fn10393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ak, al, am, an, ao, x, ap, aq, ar, c, y, O, as, at, au int32
	var av, aw, ax, ay, z, az, P, f, s, aA, Q, A, aB, R, S, B int32
	var aC, T, g, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, d, i int32
	var j, U, V, aN, aO, aP, aQ, aR, aS, aT, t, aU, aV, W, e, k int32
	var aW, aX, X, Y, C, l, n, aY, u, D, E, aZ, Z, a0, a1, aa int32
	var a2, ab, a3, v, a4, o, p, q, a5, ac, a6, a7, ad, ae, af, a8 int32
	var a9, ba, F, bb, bc, bd, G, H, I, J, be, bf, bg, bh, bi, bj int32
	var r, bk, bl, bm, ag, bn, w, bo, K, bp, bq, ah, br, ai, aj, bs int32
	var bt, bu, bv, bw, bx, L, by, bz, bA int32
	N = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	y = l1
	O = N
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	z = N
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	B = O
l:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(z == T) != 0 {
		goto m
	}
	w = c
n:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(z == 1) != 0 {
		goto o
	}
	ah = w
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = ap
	y = ar
	O = aq
	goto h
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return 0
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = ay
	goto j
k:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	f = c + 4
a:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aA&8220 != 0 {
		goto s
	}
	R = s
t:
	S = R
u:
	B = S
	goto l
e:
	switch c {
	case 0:
		f = 28506244
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	P = 28507740
y:
	f = P
	goto a
w:
	f = 28506240
	goto a
v:
	f = 28506236
	goto a
x:
	P = 28506172
	goto y
r:
	S = 0
	goto u
s:
	Q = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aB&8220 != 0 {
		Q = A
		goto z
	}
	R = A
	goto t
m:
	g = 0
	aD = m.G1
	if aD == 2 {
		goto A
	}
	d = c
	i = g
	j = g
	U = g
	V = g
B:
	aN = m.G1
	if aN == 2 {
		goto C
	}
	t = g
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	e = U
	k = V
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	C = i
	l = j
	n = e
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	E = C
J:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(t == Z) != 0 {
		goto K
	}
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	aa = E
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
	o = aa
	p = l
	q = n
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	ad = o
	ae = p
	af = q
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	F = ad
U:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
W:
	bd = m.G1
	if bd == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		ai = c
		aj = 0
		goto d
	}
	w = ag
	goto n
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aI
	i = aJ
	j = aM
	U = aK
	V = aL
	goto B
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ag = 0
	goto f
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = aT
	goto D
E:
	aV = m.G0
	W = aV - 16
	m.G0 = W
	e = base.B2i32(d == 0)
	k = W
	goto F
G:
	if e != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	if d&3 != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 12 {
		o = i
		p = j
		q = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Y = X & -2
	C = Y
	l = X
	n = Y
	goto H
I:
	u = C
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27866816 {
		aa = u
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto Y
	}
	E = D
	goto J
K:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27866816)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = E
		H = l
		I = n
		J = 0
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ab = d + 20
	if l&1 == 0 {
		goto Z
	}
	v = ab
aa:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a4&14336 == 6144 {
		ad = v
		ae = l
		af = n
		goto S
	}
	m.G0 = k + 16
	ag = v
	goto f
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = a3
	goto aa
P:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25267078)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a6 = m.G1
	if a6 == ac {
		G = o
		H = p
		I = q
		J = ac
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ba = Fn7579(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	F = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25386320, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		G = F
		H = ae
		I = af
		J = 2
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	K = 1
	m.StepsLeft = b - 1
	bp = Fn10407(m, B, w, y, K)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == K {
		ai = w
		aj = K
		goto d
	}
	ah = bp
	goto p
q:
	m.StepsLeft = b
	return ah
}
func Fn10394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ak, al, am, an, ao, x, ap, aq, ar, c, y, N, as, at, au int32
	var av, aw, ax, ay, z, az, O, f, s, aA, P, A, aB, Q, R, B int32
	var aC, S, g, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, d, i int32
	var j, T, U, aN, aO, aP, aQ, aR, aS, aT, t, aU, aV, V, e, k int32
	var aW, aX, W, X, C, l, n, aY, u, D, E, aZ, Y, a0, a1, Z int32
	var a2, aa, a3, v, a4, o, p, q, a5, ab, a6, a7, ac, ad, ae, a8 int32
	var a9, ba, F, bb, bc, bd, G, H, I, J, be, bf, bg, bh, bi, bj int32
	var r, bk, bl, bm, af, bn, w, bo, bp, ag, bq, ah, br, ai, aj, bs int32
	var bt, bu, bv, bw, bx, K, by, bz, bA int32
	L = 0
	ak = m.G1
	if ak == 2 {
		goto g
	}
	c = l0
	y = l1
	N = L
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	z = L
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	B = N
l:
	aC = m.G1
	S = 0
	if base.B2i32(aC == S)|base.B2i32(z == S) != 0 {
		goto m
	}
	w = c
n:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(z == 1) != 0 {
		goto o
	}
	ah = w
p:
	br = m.G1
	if br == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = ap
	y = ar
	N = aq
	goto h
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = B
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	m.StepsLeft = b
	return 0
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	z = ay
	goto j
k:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	f = c + 4
a:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto r
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aA&8220 != 0 {
		goto s
	}
	Q = s
t:
	R = Q
u:
	B = R
	goto l
e:
	switch c {
	case 0:
		f = 28506244
		goto a
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	if c&1 != 0 {
		goto x
	}
	O = 28507740
y:
	f = O
	goto a
w:
	f = 28506240
	goto a
v:
	f = 28506236
	goto a
x:
	O = 28506172
	goto y
r:
	R = 0
	goto u
s:
	P = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(P+20)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aB&8220 != 0 {
		P = A
		goto z
	}
	Q = A
	goto t
m:
	g = 0
	aD = m.G1
	if aD == 2 {
		goto A
	}
	d = c
	i = g
	j = g
	T = g
	U = g
B:
	aN = m.G1
	if aN == 2 {
		goto C
	}
	t = g
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	e = T
	k = U
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	C = i
	l = j
	n = e
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	E = C
J:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(t == Y) != 0 {
		goto K
	}
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	Z = E
N:
	a2 = m.G1
	if a2 == 0 {
		goto O
	}
	o = Z
	p = l
	q = n
b:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
	ac = o
	ad = p
	ae = q
S:
	a8 = m.G1
	if a8 == 0 {
		goto T
	}
	F = ac
U:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
W:
	bd = m.G1
	if bd == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bn = m.G1
	if bn == 1 {
		ai = c
		aj = 0
		goto d
	}
	w = af
	goto n
A:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aI
	i = aJ
	j = aM
	T = aK
	U = aL
	goto B
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	af = 0
	goto f
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	t = aT
	goto D
E:
	aV = m.G0
	V = aV - 16
	m.G0 = V
	e = base.B2i32(d == 0)
	k = V
	goto F
G:
	if e != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	if d&3 != 0 {
		o = i
		p = j
		q = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 12 {
		o = i
		p = j
		q = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+16)))
	X = W & -2
	C = X
	l = W
	n = X
	goto H
I:
	u = C
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27866816 {
		Z = u
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if D != 0 {
		u = D
		goto Y
	}
	E = D
	goto J
K:
	m.StepsLeft = b - 1
	Fn5076(m, n, 27866816)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = E
		H = l
		I = n
		J = 0
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aa = d + 20
	if l&1 == 0 {
		goto Z
	}
	v = aa
aa:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a4&14336 == 6144 {
		ac = v
		ad = l
		ae = n
		goto S
	}
	m.G0 = k + 16
	af = v
	goto f
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = a3
	goto aa
P:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25267078)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a6 = m.G1
	if a6 == ab {
		G = o
		H = p
		I = q
		J = ab
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ba = Fn7579(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	F = a9
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25386320, k)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		G = F
		H = ad
		I = ae
		J = 2
		goto c
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	bp = Fn10407(m, B, w, y, -1)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		ai = w
		aj = ag
		goto d
	}
	ah = bp
	goto p
q:
	m.StepsLeft = b
	return ah
}
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, e, u, v, w, i, f, c, x, y, z, A int32
	var B, C, D, j, E, g, F, k, d, G, l, n, H, I, o, J int32
	var K, L, N, O, P, Q, h, R, S, T int32
	p = m.G1
	if p == 2 {
		goto a
	}
	i = l0
	f = l1
	c = l2
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	j = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	d = i
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(j == l) != 0 {
		goto g
	}
	o = d
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = u
	f = v
	c = w
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	j = D
	goto d
e:
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if g&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	F = Fn9954(m, g)
	a = m.M
	b = m.StepsLeft
	k = F
l:
	d = k
	goto f
k:
	k = g<<8 | 14
	goto l
g:
	n = 0
	m.StepsLeft = b - 1
	H = Fn10418(m, c, f, c, n, d, 2)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	o = H
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn10581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, aj, ak, al, H, am, an, j, I, ao, ap, aq, ar, as, at int32
	var au, q, av, aw, J, f, ax, K, L, ay, az, aA, aB, aC, N, aD int32
	var aE, r, s, aF, aG, aH, aI, aJ, aK, aL, t, aM, aN, d, aO, O int32
	var aP, aQ, u, aR, P, aS, aT, Q, aU, R, S, aV, T, U, aW, aX int32
	var aY, aZ, a0, a1, V, a2, a3, a4, W, a5, v, a6, a7, k, a8, a9 int32
	var ba, bb, bc, g, bd, be, bf, bg, bh, h, e, X, Y, w, bi, bj int32
	var bk, bl, bm, bn, bo, l, bp, bq, Z, br, bs, x, c, bt, n, bu int32
	var aa, bv, bw, o, bx, by, p, bz, bA, ab, bB, y, bC, bD, bE, z int32
	var A, B, bF, ac, bG, bH, bI, C, D, E, F, G, bJ, bK, bL, bM int32
	var bN, bO, i, bP, bQ, bR, ad, bS, bT, ae, af, bU, bV, bW, bX, bY int32
	var bZ, ag, b0, b1, b2 int32
	_ = bG
	ah = m.G1
	if ah == 2 {
		goto g
	}
	j = l0
	I = l1
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	q = 0
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	f = I
l:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(q == K) != 0 {
		goto m
	}
	v = j
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	an = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = am
	I = an
	goto h
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = af
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	m.StepsLeft = b
	return 0
i:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = au
	goto j
k:
	aw = m.G0
	J = aw - 16
	m.G0 = J
	f = J
	goto l
m:
	L = 0
	ay = m.G1
	if ay == 2 {
		goto t
	}
	r = j
	s = L
u:
	aF = m.G1
	if aF == 2 {
		goto v
	}
	t = L
w:
	aM = m.G1
	if aM == 0 {
		goto x
	}
	d = r
y:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(t == O) != 0 {
		goto z
	}
	u = s
A:
	aR = m.G1
	if u != 0 {
		goto B
	}
	P = 1
C:
	if P != 0 {
		goto D
	}
	S = d
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		ae = j
		af = 0
		goto b
	}
	v = W
	goto n
t:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r = aD
	s = aE
	goto u
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = U
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	W = 0
	goto c
v:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto w
x:
	m.StepsLeft = b - 1
	aN = Fn9933(m, r)
	a = m.M
	b = m.StepsLeft
	d = aN
	goto y
z:
	m.StepsLeft = b - 1
	aP = Fn9655(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		T = s
		U = 0
		goto d
	}
	u = aP
	goto A
B:
	P = aR
	goto C
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(t == 1) != 0 {
		goto G
	}
	R = d
H:
	S = R
	goto E
G:
	m.StepsLeft = b - 1
	aT = Fn9640(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aU = m.G1
	if aU == Q {
		T = u
		U = Q
		goto d
	}
	R = aT
	goto H
F:
	W = S
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	goto p
q:
	k = 0
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	h = 25285776
	e = f
	X = k
	Y = k
	w = k
J:
	bi = m.G1
	if bi == 2 {
		goto K
	}
	l = k
L:
	bp = m.G1
	if bp == 0 {
		goto M
	}
	x = X
	c = Y
N:
	bt = m.G1
	if bt == 0 {
		goto O
	}
	n = x
P:
	bu = m.G1
	aa = 0
	if base.B2i32(bu == aa)|base.B2i32(l == aa) != 0 {
		goto Q
	}
	o = n
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	p = w
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 1) != 0 {
		goto U
	}
	y = e
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	z = h
	A = y
	B = o
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 2) != 0 {
		goto Y
	}
e:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
f:
	ad = 1
	bS = m.G1
	if bS == ad {
		ae = v
		af = ad
		goto b
	}
	goto r
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bd
	e = bh
	X = be
	Y = bf
	w = bg
	goto J
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = G
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	goto f
K:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	l = bo
	goto L
M:
	bq = m.G0
	Z = bq - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	br = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	x = base.B2i32(bs&-3 == 0)
	c = Z
	goto N
O:
	if x != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	n = c + 8
	goto P
Q:
	m.StepsLeft = b - 1
	bv = Fn11098(m, n)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		C = h
		D = e
		E = n
		F = w
		G = 0
		goto a
	}
	o = bv
	goto R
S:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = by
	goto T
U:
	m.StepsLeft = b - 1
	bA = Fn5044(m, 0, o, p, h, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bB = m.G1
	if bB == ab {
		C = h
		D = e
		E = o
		F = p
		G = ab
		goto a
	}
	y = bA
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	bE = *(*int32)(unsafe.Add(a, _consts[99]))
	z = bD
	A = bE
	B = c + 12
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn10953(m, z, A, ac, B)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		C = z
		D = A
		E = B
		F = p
		G = 2
		goto a
	}
	goto e
Z:
	m.G0 = c + 16
	goto f
s:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn10593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, p, U, V, W, A, d, q, X, Y, Z, aa int32
	var ab, ac, ad, r, ae, af, B, e, ag, C, ah, ai, aj, ak, al, am int32
	var an, f, ao, ap, aq, ar, as, at, au, av, D, aw, ax, E, ay, az int32
	var aA, aB, aC, aD, F, aE, aF, aG, aH, aI, G, aJ, s, aK, aL, H int32
	var aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, h, i, j, I, aV, aW int32
	var aX, aY, aZ, a0, a1, k, a2, a3, t, c, a4, J, a5, a6, u, a7 int32
	var a8, a9, l, n, ba, bb, K, bc, v, bd, be, bf, w, x, y, bg int32
	var bh, bi, bj, bk, bl, o, bm, bn, bo, L, bp, bq, N, O, br, bs int32
	var bt, bu, bv, bw, z, bx, by, bz int32
	P = m.G1
	if P == 2 {
		goto d
	}
	A = l0
	d = l1
	q = l2
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	r = 0
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	e = A
i:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(r == C) != 0 {
		goto j
	}
	s = q
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	m.StepsLeft = b
	return
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	A = U
	d = V
	q = W
	goto e
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = O
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	m.StepsLeft = b
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto g
h:
	af = m.G0
	B = af - 16
	m.G0 = B
	e = B
	goto i
j:
	ah = m.G1
	if ah == 2 {
		goto q
	}
	f = d
r:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto s
	}
	D = 0
t:
	if base.B2i32(ao == 0)|base.B2i32(D == 0) != 0 {
		goto u
	}
	E = f
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G1
	if aJ == 1 {
		N = q
		O = 0
		goto b
	}
	s = G
	goto k
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	f = an
	goto r
x:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + F
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = f
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + F
	G = 0
	goto c
s:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	D = av
	goto t
u:
	m.StepsLeft = b - 1
	aw = Fn9657(m, f)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto x
	}
	E = aw
	goto v
w:
	G = E
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto m
n:
	H = 0
	aM = m.G1
	if aM == 2 {
		goto y
	}
	h = d
	i = 25271612
	j = e
	I = H
z:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	k = H
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	c = I
D:
	a4 = m.G1
	J = 0
	if base.B2i32(a4 == J)|base.B2i32(k == J) != 0 {
		goto E
	}
	u = i
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	l = h
	n = u
H:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto I
	}
	v = l
J:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto K
	}
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
N:
	L = 1
	bp = m.G1
	if bp == L {
		N = s
		O = L
		goto b
	}
	goto o
y:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aR
	i = aU
	j = aS
	I = aT
	goto z
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	goto N
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = a1
	goto B
C:
	a3 = m.G0
	t = a3 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	c = t
	goto D
E:
	m.StepsLeft = b - 1
	a5 = Fn9365(m, i, j)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		w = h
		x = i
		y = 0
		goto a
	}
	u = a5
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	m.StepsLeft = b - 1
	a8 = Fn5059(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[100]))
	l = c + 8
	n = a9
	goto H
I:
	m.StepsLeft = b - 1
	bb = Fn7613(m, 2, l, n)
	a = m.M
	b = m.StepsLeft
	K = 1
	bc = m.G1
	if bc == K {
		w = l
		x = n
		y = K
		goto a
	}
	v = bb
	goto J
K:
	m.StepsLeft = b - 1
	Fn5210(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = v
		x = n
		y = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10659(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var d, D, e, E, F, h, i, j, f, G, k, H, I, J, l, K int32
	var L, n, N, O, P, Q, R, o, S, T, U, V, W int32
	g = 0
	p = m.G1
	if p == 2 {
		goto c
	}
	c = l0
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	d = g
f:
	D = m.G1
	if D != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	E = m.G1
	F = m.G1
	if F != 0 {
		goto i
	}
	if e != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&2048 != 0 {
		goto a
	}
	i = base.B2i32(h&16415 != 16389)
j:
	if i != 0 {
		goto k
	}
	j = 1
l:
	f = 0
	G = m.G1
	if base.B2i32(G == f)|base.B2i32(d == f) != 0 {
		goto m
	}
	k = f
n:
	if k != 0 {
		goto o
	}
p:
	I = m.G1
	if I == 0 {
		goto q
	}
a:
	J = m.G1
	if base.B2i32(J == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
s:
	L = m.G1
	if L == 0 {
		goto t
	}
	m.StepsLeft = b
	return
c:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	c = v
	goto d
b:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(P))) = R + o
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + o
	m.StepsLeft = b
	return
e:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = C
	goto f
g:
	e = g
	goto h
i:
	i = e
	goto j
k:
	j = E
	goto l
m:
	k = j
	goto n
o:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		n = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	l = 1
	K = m.G1
	if K == l {
		n = l
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, p, q, r, s, e, t, u, v, f, g, j, w, x, y int32
	var z, A, B, C, k, D, l, h, n, E, c, F, G, H, I, J int32
	var K, L, N, O, i, P, Q, R int32
	d = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	f = l0
	g = l1
	j = d
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	k = d
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	h = j
	n = d
f:
	E = m.G1
	c = 0
	F = m.G1
	if base.B2i32(n&base.B2i32(E == c) == c)&(base.B2i32(F == c)|base.B2i32(k == c)) != 0 {
		goto g
	}
h:
	H = m.G1
	if H != 0 {
	}
i:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 12
	s = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = t
	g = u
	j = v
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 12
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	k = C
	goto d
e:
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	h = l
	n = base.B2i32(l == 0)
	goto f
g:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, h, g)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
	goto i
}
func Fn10684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, A, B, C, D, E, n, F, G, c, h, H, I, J, K, L int32
	var N, O, d, P, o, Q, R, e, S, p, T, U, V, W, X, q int32
	var Y, Z, f, r, aa, ab, ac, ad, ae, af, ag, s, ah, ai, i, aj int32
	var t, ak, al, u, am, an, ao, ap, aq, ar, as, v, at, au, av, w int32
	var x, aw, g, ax, y, ay, az, j, k, aA, aB, aC, aD, aE, aF, z int32
	var aG, aH, aI int32
	l = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	h = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	d = l
f:
	P = m.G1
	o = 0
	if base.B2i32(P == o)|base.B2i32(d == o) != 0 {
		goto g
	}
	e = h
h:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto i
	}
	g = e
j:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = F
	h = G
	goto d
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = k
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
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
	d = O
	goto f
g:
	m.StepsLeft = b - 1
	Q = Fn10676(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		j = h
		k = 0
		goto a
	}
	e = Q
	goto h
i:
	p = 0
	T = m.G1
	if T == 2 {
		goto n
	}
	f = e
	r = p
o:
	aa = m.G1
	if aa == 2 {
		goto p
	}
	s = p
q:
	ah = m.G1
	if ah == 0 {
		goto r
	}
	i = r
s:
	aj = m.G1
	t = 0
	if base.B2i32(aj == t)|base.B2i32(s == t) != 0 {
		goto t
	}
	u = f
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = 1
	aw = m.G1
	if aw == x {
		j = e
		k = x
		goto a
	}
	g = w
	goto j
n:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = Y
	r = Z
	goto o
w:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	w = 0
	goto b
p:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	s = ag
	goto q
r:
	ai = *(*int32)(unsafe.Add(a, _consts[50]))
	i = ai
	goto s
t:
	m.StepsLeft = b - 1
	ak = Fn3964(m, i, f)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto w
	}
	u = ak
	goto u
v:
	w = u
	goto b
k:
	y = 1
	m.StepsLeft = b - 1
	Fn10653(m, c, 4950, g, y)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == y {
		j = g
		k = 2
		goto a
	}
	goto l
m:
	m.StepsLeft = b
	return g
}
func Fn10689(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, C, D, h, E, F, G, i, j, r, H, I, J int32
	var K, L, N, O, s, P, Q, c, d, k, R, t, S, T, U, V int32
	var W, e, X, Y, Z, aa, f, l, n, o, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, v, aj, ak, w, al, am, an, ao, ap, aq, ar, g, as int32
	var at, au, x, av, y, aw, ax, ay, az, aA, aB, aC, aD, aE, p, aF int32
	var aG, aH int32
	_ = ax
	q = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	i = l0
	j = l1
	r = q
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	s = q
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = j
	k = r
g:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(s == t) != 0 {
		goto h
	}
	y = d
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = E
	j = F
	r = G
	goto c
k:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 12
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	s = O
	goto e
f:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = c + 12
	k = c
	goto g
h:
	S = m.G1
	if S == 2 {
		goto l
	}
	f = i
	l = 2945
	n = 1
	o = d
m:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto n
	}
	u = 0
o:
	if base.B2i32(ab == 0)|base.B2i32(u == 0) != 0 {
		goto p
	}
	w = f
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	av = m.G1
	if av == 1 {
		goto k
	}
	y = x
	goto i
l:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = X
	l = Y
	n = Z
	o = aa
	goto m
s:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
	x = 0
	goto a
n:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto o
p:
	v = 1
	m.StepsLeft = b - 1
	aj = Fn10867(m, f, l, n, o, v)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == v {
		goto s
	}
	w = aj
	goto q
r:
	x = w
	goto a
j:
	ax = 28509288
	ay = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = ay + 1
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn10699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, j, X, Y, Z, aa, B, k, l, n, ab, ac int32
	var ad, ae, af, ag, ah, ai, I, J, aj, ak, al, am, an, C, ao, ap int32
	var aq, o, p, K, ar, c, as, at, au, av, aw, ax, ay, g, az, L int32
	var aA, aB, h, aC, D, aD, aE, E, aF, F, q, aG, aH, N, aI, d int32
	var aJ, aK, r, aL, aM, aN, e, aO, aP, s, aQ, t, aR, G, i, aS int32
	var aT, aU, O, aV, aW, P, u, aX, Q, f, aY, v, w, x, y, aZ int32
	var a0, a1, a2, a3, a4, H, a5, a6, a7, R, a8, z, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, A, bi, bj, bk int32
	var bl, bm int64
	S = m.G1
	if S == 2 {
		goto e
	}
	B = l0
	k = l1
	l = l2
	n = l3
f:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto g
	}
	I = 0
h:
	if base.B2i32(ab == 0)|base.B2i32(I == 0) != 0 {
		goto i
	}
	z = k
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = X
	k = Y
	l = Z
	n = aa
	goto f
l:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	I = ai
	goto h
i:
	J = 0
	aj = m.G1
	if aj == 2 {
		goto m
	}
	o = B
	p = k
	K = J
n:
	ar = m.G1
	if ar != 0 {
		goto o
	}
	c = 0
p:
	as = m.G1
	if as == 2 {
		goto q
	}
	g = J
r:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(g == L) != 0 {
		goto s
	}
	h = p
t:
	aC = m.G1
	if aC != 0 {
		goto u
	}
	D = base.B2i32(h == 0)
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	F = D
	q = h
x:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	d = F
z:
	aJ = m.G1
	if aJ == 0 {
		goto A
	}
	r = q
B:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	e = r
D:
	aO = m.G1
	if aO == 0 {
		goto E
	}
	s = c
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	G = e
	i = s
H:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	O = G
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	P = i
L:
	u = P
c:
	aX = m.G1
	if aX != 0 {
		goto M
	}
	Q = 0
N:
	f = Q
a:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		goto l
	}
	z = R
	goto j
m:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = ao
	p = aq
	K = ap
	goto n
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = y
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	R = 0
	goto d
o:
	c = K
	goto p
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = ay
	goto r
s:
	m.StepsLeft = b - 1
	aA = Fn10693(m, o, p)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		v = o
		w = p
		x = c
		y = 0
		goto b
	}
	h = aA
	goto t
u:
	D = o
	goto v
w:
	if D != 0 {
		f = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE != 10 {
		f = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aF = base.B2i32(E == 0)
	if E == 0 {
		f = c
		goto a
	}
	F = aF
	q = E
	goto x
y:
	m.StepsLeft = b - 1
	aH = Fn5081(m, q, 27869688)
	a = m.M
	b = m.StepsLeft
	N = 1
	aI = m.G1
	if aI == N {
		v = F
		w = q
		x = c
		y = N
		goto b
	}
	d = aH
	goto z
A:
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	r = aK
	goto B
C:
	m.StepsLeft = b - 1
	aM = Fn5081(m, r, 27869752)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		v = d
		w = r
		x = c
		y = 2
		goto b
	}
	e = aM
	goto D
E:
	if e == 0 {
		f = c
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(e+8)))
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	bm = *(*int64)(unsafe.Add(a, uint32(aP+192)))
	s = base.B2i32(bl == bm)
	goto F
G:
	if s == 0 {
		goto P
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aR = base.B2i32(t == 2)
	if t == 2 {
		u = t
		goto c
	}
	G = aR
	i = t
	goto H
P:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 2
	u = s
	goto c
I:
	m.StepsLeft = b - 1
	aT = Fn10071(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		v = d
		w = G
		x = i
		y = 3
		goto b
	}
	O = aT
	goto J
K:
	if O == 0 {
		u = i
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aW != 10 {
		f = d
		goto a
	}
	P = d
	goto L
M:
	Q = u
	goto N
O:
	R = f
	goto d
k:
	if z == 0 {
		goto Q
	}
	if l != 0 {
		goto R
	}
S:
	if n != 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return 1
Q:
	m.StepsLeft = b
	return 0
R:
	ba = *(*int32)(unsafe.Add(a, uint32(z+28)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	goto S
T:
	bb = *(*int32)(unsafe.Add(a, uint32(z+32)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	goto U
}
func Fn10730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, g, s, t, c, d, u, v, w, x, y int32
	var z, A, h, B, i, C, D, E, j, e, F, k, G, H, I, J int32
	var K, L, N, O, P, l, Q, R, S int32
	_ = G
	f = 0
	n = m.G1
	if n == 2 {
		goto b
	}
	c = l0
	d = l2
c:
	u = m.G1
	if u == 2 {
		goto d
	}
	h = f
e:
	B = m.G1
	if B == 0 {
		goto f
	}
	i = f
g:
	C = m.G1
	if C == 0 {
		goto h
	}
	e = c
i:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(h == k) != 0 {
		goto j
	}
a:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 8
	r = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = s
	d = t
	goto c
l:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 8
	m.StepsLeft = b
	return 0
d:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto e
f:
	i = base.B2i32(base.B2i32(c&14 == 10)&base.B2i32(174 < uint32(c)) == 0)
	goto g
h:
	if i != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 1 {
		goto a
	}
	if c&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	E = Fn9954(m, c)
	a = m.M
	b = m.StepsLeft
	j = E
n:
	e = j
	goto i
m:
	j = c<<8 | 14
	goto n
j:
	m.StepsLeft = b - 1
	G = Fn3984(m, d, e)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn10750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, c, v, w, x, y, h, d, k, l, z int32
	var A, B, C, D, E, F, n, G, H, e, i, j, I, o, J, K int32
	var p, L, N, O, P, Q, R, S, f, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	h = l0
	d = l1
	k = g
	l = g
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	n = g
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	i = k
	j = l
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = d
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = v
	d = w
	k = y
	l = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 16
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	n = F
	goto d
e:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	i = e + 12
	j = e
	goto f
g:
	m.StepsLeft = b - 1
	J = Fn10749(m, h, d, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	p = J
	goto h
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return p
}
func Fn10829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, f, v, w, x, g, c, k, y, d, z int32
	var A, B, C, D, E, F, G, l, n, H, I, e, J, o, K, p int32
	var h, L, N, O, P, Q, R, i, S, T, U int32
	j = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	g = l0
	c = l1
	k = j
c:
	y = m.G1
	if y != 0 {
		goto d
	}
	d = 0
e:
	z = m.G1
	A = m.G1
	if A == 2 {
		goto f
	}
	l = j
g:
	if base.B2i32(z == 0)|base.B2i32(l == 0) != 0 {
		goto h
	}
	e = c
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = v
	c = w
	k = x
	goto c
d:
	d = k
	goto e
f:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	l = G
	goto g
h:
	n = 0
	m.StepsLeft = b - 1
	H = Fn10825(m, g, c, n)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto k
	}
	e = H
	goto i
j:
	if e == 0 {
		h = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o == 0 {
		h = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K&15 != 7 {
		goto l
	}
	p = 0
m:
	h = p
a:
	m.StepsLeft = b
	return h
l:
	p = e
	goto m
}
func Fn10922(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, v, w, x, y, z, A, B, e, C, D, E, F, G, H, I int32
	var o, J, f, p, q, g, r, K, L, s, N, O, P, Q, R, c int32
	var S, T, U, V, h, i, j, k, W, X, Y, Z, aa, ab, ac, ad int32
	var t, l, ae, af, ag, ah, ai, aj, ak, al, d, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, u, ax, ay, az, aA, aB int32
	n = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	o = n
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	g = e
	r = n
g:
	K = m.G1
	if K == 0 {
		goto h
	}
i:
	L = m.G1
	s = 0
	if base.B2i32(L == s)|base.B2i32(o == s) != 0 {
		goto j
	}
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto c
o:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + u
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + u
	m.StepsLeft = b
	return
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	o = I
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if f == 0 {
		goto a
	}
	p = f + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q - 1
	g = f
	r = q
	goto g
h:
	switch r {
	case 0:
	case 1:
		goto m
	default:
		goto a
	}
	goto i
j:
	N = m.G1
	if N == 2 {
		goto p
	}
	h = 25298859
	i = 1026
	j = 25262759
	k = 25342673
q:
	W = m.G1
	X = m.G1
	if X == 2 {
		goto r
	}
	t = 0
s:
	if base.B2i32(W == 0)|base.B2i32(t == 0) != 0 {
		goto t
	}
u:
	af = m.G1
	if af == 0 {
		goto v
	}
w:
	ap = m.G1
	if ap == 1 {
		goto o
	}
	goto k
p:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = S
	i = T
	j = U
	k = V
	goto q
x:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = l
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	goto w
r:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = ad
	goto s
t:
	l = 0
	m.StepsLeft = b - 1
	Fn5073(m, h, i, j, k, l, l)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto x
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn5800(m, g, 48)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn10948(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, o, p, f, q, r, b, d, s, t, u, v, w, x int32
	var y, g, z, e, h, A, i, B, C, D, E, F, G, H, j, I int32
	var J, K int32
	k = m.G1
	if k == 2 {
		goto b
	}
	b = l0
	d = l1
c:
	s = m.G1
	if s == 2 {
		goto d
	}
	g = 0
e:
	z = m.G1
	if z == 0 {
		goto f
	}
g:
	A = m.G1
	i = 0
	if base.B2i32(A == i)|base.B2i32(g == i) != 0 {
		goto h
	}
a:
	m.StepsLeft = c
	return
b:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = q
	d = r
	goto c
i:
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G + 4
	H = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 8
	m.StepsLeft = c
	return
d:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	g = y
	goto e
f:
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 2 {
		goto a
	}
	h = 8194
	if e&h == h {
		goto a
	}
	if e&131072 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+68))) = d
	goto g
h:
	m.StepsLeft = c - 1
	Fn4360(m, b, 4997, d)
	a = m.M
	c = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn10999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, c, B, C, D, E, g, h, d, i, F int32
	var G, H, I, J, K, L, j, N, o, O, P, Q, R, S, T, U int32
	var e, V, W, X, Y, Z, aa, ab, ac, p, q, ad, ae, r, af, ag int32
	var ah, ai, aj, ak, s, al, am, an, ao, ap, t, aq, k, ar, l, as int32
	var at, u, v, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	n = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	h = l1
	d = l2
	i = n
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	j = n
f:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(j == o) != 0 {
		goto g
	}
	k = i
h:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = B
	h = C
	d = D
	i = E
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	j = L
	goto f
g:
	O = m.G1
	if O == 2 {
		goto l
	}
	e = d
m:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto n
	}
	p = 0
o:
	if base.B2i32(V == 0)|base.B2i32(p == 0) != 0 {
		goto p
	}
	r = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = m.G1
	if aq == 1 {
		u = i
		v = 0
		goto a
	}
	k = t
	goto h
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	e = U
	goto m
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + s
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	t = 0
	goto b
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = ac
	goto o
p:
	q = 1
	m.StepsLeft = b - 1
	ad = Fn4402(m, e, q, 10)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == q {
		goto s
	}
	r = ad
	goto q
r:
	t = r
	goto b
i:
	l = 1
	m.StepsLeft = b - 1
	Fn11005(m, k, g, h, l)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == l {
		u = k
		v = l
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return d
}
func Fn11000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, x, y, z, A, c, B, C, D, E, g, h, d, i, F int32
	var G, H, I, J, K, L, j, N, n, O, P, Q, R, S, T, U int32
	var e, V, W, X, Y, Z, aa, ab, ac, o, p, ad, ae, q, af, ag int32
	var ah, ai, aj, ak, r, al, am, an, ao, ap, s, aq, k, ar, t, as int32
	var at, u, v, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	l = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	h = l1
	d = l2
	i = l
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	j = l
f:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(j == n) != 0 {
		goto g
	}
	k = i
h:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = B
	h = C
	d = D
	i = E
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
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
	j = L
	goto f
g:
	O = m.G1
	if O == 2 {
		goto l
	}
	e = d
m:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto n
	}
	o = 0
o:
	if base.B2i32(V == 0)|base.B2i32(o == 0) != 0 {
		goto p
	}
	q = e
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = m.G1
	if aq == 1 {
		u = i
		v = 0
		goto a
	}
	k = s
	goto h
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	e = U
	goto m
s:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + r
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + r
	s = 0
	goto b
n:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto o
p:
	p = 1
	m.StepsLeft = b - 1
	ad = Fn4402(m, e, p, 10)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == p {
		goto s
	}
	q = ad
	goto q
r:
	s = q
	goto b
i:
	m.StepsLeft = b - 1
	Fn11005(m, k, g, h, 2)
	a = m.M
	b = m.StepsLeft
	t = 1
	as = m.G1
	if as == t {
		u = k
		v = t
		goto a
	}
	goto j
k:
	m.StepsLeft = b
	return d
}
func Fn11063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, x, y, z, A, B, d, C, D, E, F, g, h, i, j, G int32
	var H, I, J, K, L, N, O, r, s, P, Q, R, S, T, k, U int32
	var V, W, l, n, o, X, Y, Z, aa, ab, ac, ad, t, ae, e, af int32
	var u, ag, ah, v, ai, aj, ak, al, am, an, ao, p, ap, aq, ar, w int32
	var as, c, at, au, av, aw, ax, ay, az, f, aA, aB, aC int32
	q = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	h = l1
	i = l2
	j = q
c:
	G = m.G1
	H = m.G1
	if H == 2 {
		goto d
	}
	r = q
e:
	if base.B2i32(G == 0)|base.B2i32(r == 0) != 0 {
		goto f
	}
	c = j
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = C
	h = D
	i = E
	j = F
	goto c
i:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 16
	m.StepsLeft = b
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	r = O
	goto e
f:
	s = 0
	P = m.G1
	if P == 2 {
		goto j
	}
	l = 3
	n = s
	o = 16
k:
	X = m.G1
	if X == 2 {
		goto l
	}
	t = s
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	e = l
o:
	af = m.G1
	u = 0
	if base.B2i32(af == u)|base.B2i32(t == u) != 0 {
		goto p
	}
	v = e
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	as = m.G1
	if as == 1 {
		goto i
	}
	c = w
	goto g
j:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = U
	n = V
	o = W
	goto k
s:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 12
	w = 0
	goto a
l:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = ad
	goto m
n:
	e = l<<12 | 0 | 26
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn5602(m, n, e, o)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto s
	}
	v = ag
	goto q
r:
	w = v
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	*(*int32)(unsafe.Add(a, uint32(c+4))) = g
	m.StepsLeft = b
	return c
}
func Fn11095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, y, z, A, e, B, C, D, c, f, g, E, F, G, H int32
	var I, J, K, h, L, k, N, l, n, O, P, Q, R, S, o, T int32
	var U, i, d, V, W, X, Y, Z, aa, ab, p, ac, ad, q, ae, r int32
	var af, ag, ah, ai, aj, ak, al, am, s, an, ao, ap, aq, ar, as, at int32
	var t, au, u, av, v, aw, ax, ay, az, aA, aB, j, aC, aD, aE int32
	w = m.G1
	if w == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	h = 0
e:
	L = m.G1
	if c != 0 {
		goto f
	}
	k = 1
g:
	if k != 0 {
		goto h
	}
i:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 1) != 0 {
		goto j
	}
	u = c
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 12
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = B
	f = C
	g = D
	goto c
a:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = v
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 12
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	h = K
	goto e
f:
	k = L
	goto g
h:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(h == l) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	goto i
m:
	n = 0
	O = m.G1
	if O == 2 {
		goto p
	}
	i = 25272528
	d = n
q:
	V = m.G1
	if V == 2 {
		goto r
	}
	p = n
s:
	ac = m.G1
	if ac == 0 {
		goto t
	}
u:
	ae = m.G1
	r = 0
	if base.B2i32(ae == r)|base.B2i32(p == r) != 0 {
		goto v
	}
w:
	ag = m.G1
	if ag == 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 1 {
		v = 0
		goto a
	}
	goto n
p:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = T
	d = U
	goto q
z:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	goto y
r:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto s
t:
	ad = m.G0
	q = ad - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	goto u
v:
	m.StepsLeft = b - 1
	Fn5064(m, i, d)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto z
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	at = Fn10844(m, c, f, g)
	a = m.M
	b = m.StepsLeft
	t = 1
	au = m.G1
	if au == t {
		v = t
		goto a
	}
	u = at
	goto k
l:
	m.StepsLeft = b
	return u
}
func Fn11223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, u, v, w, e, f, g, h, i int32
	var x, y, z, A, B, C, D, k, E, j, F, l, G, H, I, J int32
	var K, L, N, O, d, P, Q, R int32
	n = m.G1
	if n == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	h = l3
	i = l4
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	k = 0
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	j = i
f:
	F = m.G1
	l = 0
	if base.B2i32(F == l)|base.B2i32(k == l) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 20
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = s
	f = t
	g = u
	h = v
	i = w
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 20
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = D
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e+80))) = 0
	j = i | 32
	goto f
g:
	m.StepsLeft = b - 1
	Fn11090(m, e, f, g, h, j)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == 1 {
		goto j
	}
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, c, x, y, z, A, d, f, g, h, B, C int32
	var D, E, F, G, H, i, I, l, J, K, j, L, N, O, P, Q int32
	var R, S, T, k, U, V, W, X, Y, Z, aa, ab, n, ac, ad, ae int32
	var af, ag, ah, ai, o, aj, ak, al, am, an, p, ao, ap, q, r, aq int32
	var ar, as, at, au, av, e, aw, ax, ay int32
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
	f = l1
	g = l2
	h = l3
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	i = 0
e:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(i == l) != 0 {
		goto f
	}
	j = d
g:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(i == 1) != 0 {
		goto h
	}
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	m.StepsLeft = b
	return
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	f = y
	g = z
	h = A
	goto c
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
	m.StepsLeft = b
	return
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = H
	goto e
f:
	m.StepsLeft = b - 1
	J = Fn11263(m, d, f, g, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		q = d
		r = 0
		goto a
	}
	j = J
	goto g
h:
	N = m.G1
	if N == 2 {
		goto k
	}
	k = j
l:
	U = m.G1
	V = m.G1
	if V == 2 {
		goto m
	}
	n = 0
n:
	if base.B2i32(U == 0)|base.B2i32(n == 0) != 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
r:
	p = 1
	ao = m.G1
	if ao == p {
		q = j
		r = p
		goto a
	}
	goto i
k:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	k = T
	goto l
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + o
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = k
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + o
	goto r
m:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto n
o:
	m.StepsLeft = b - 1
	Fn5234(m, k, 6, 10)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, e, O, P, Q, R, f, g, n, o, S, T int32
	var U, V, W, X, Y, p, Z, w, q, aa, ab, ac, ad, ae, h, af int32
	var ag, ah, ai, d, i, x, r, aj, ak, al, am, an, ao, ap, s, aq int32
	var ar, j, as, y, at, au, c, av, t, aw, ax, z, ay, az, A, aA int32
	var B, C, D, aB, aC, aD, aE, aF, aG, k, aH, aI, aJ, u, aK, v int32
	var aL, aM, E, aN, F, aO, G, H, aP, aQ, aR, aS, aT, aU, l, aV int32
	var aW, aX int32
	I = m.G1
	if I == 2 {
		goto e
	}
	f = l0
	g = l1
	n = l2
	o = l3
f:
	S = m.G1
	if S == 2 {
		goto g
	}
	p = 0
h:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(p == w) != 0 {
		goto i
	}
	v = g
j:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(p == 1) != 0 {
		goto k
	}
	F = f
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = O
	g = P
	n = Q
	o = R
	goto f
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = b
	return 0
g:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	p = Y
	goto h
i:
	q = 0
	aa = m.G1
	if aa == 2 {
		goto n
	}
	d = g
	i = n
	x = q
	r = q
o:
	aj = m.G1
	if aj == 2 {
		goto p
	}
	s = q
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	j = x
s:
	as = m.G1
	y = 0
	if base.B2i32(as == y)|base.B2i32(s == y) != 0 {
		goto t
	}
	c = j
u:
	av = m.G1
	if av != 0 {
		goto v
	}
	t = base.B2i32(d <= 0)
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
y:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
A:
	az = m.G1
	if az == 0 {
		goto B
	}
a:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		G = g
		H = 0
		goto c
	}
	v = u
	goto j
n:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = af
	i = ai
	x = ag
	r = ah
	goto o
d:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = D
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	u = 0
	goto b
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	s = ap
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, _consts[50]))
	j = ar
	goto s
t:
	m.StepsLeft = b - 1
	at = Fn3964(m, j, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = j
		C = r
		D = 0
		goto d
	}
	c = at
	goto u
v:
	t = r
	goto w
x:
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn3968(m, c, 0, d, i, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ay = m.G1
	if ay == z {
		B = c
		C = t
		D = z
		goto d
	}
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A&-4161537 | d<<15
	u = c
	goto b
C:
	u = c
	goto b
k:
	m.StepsLeft = b - 1
	aM = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f, v)
	a = m.M
	b = m.StepsLeft
	E = 1
	aN = m.G1
	if aN == E {
		G = v
		H = E
		goto c
	}
	F = aM
	goto l
m:
	m.StepsLeft = b
	return F
}
func Fn11394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ak, al, am, G, an, ao, ap, o, H, I, aq, ar, as, at int32
	var au, av, aw, J, ax, Q, p, ay, az, q, aA, r, aB, aC, aD, aE int32
	var aF, s, aG, aH, aI, aJ, c, f, R, g, aK, aL, aM, aN, aO, aP int32
	var aQ, h, aR, e, aS, aT, S, T, K, t, u, aU, v, L, N, aV int32
	var U, aW, aX, V, aY, W, aZ, O, X, a0, i, j, k, a1, Y, a2 int32
	var a3, Z, a4, d, a5, a6, a7, a8, aa, a9, ab, ac, w, l, ba, n int32
	var x, y, z, bb, bc, bd, A, B, C, D, E, be, bf, bg, bh, bi int32
	var bj, F, bk, bl, bm, ad, ae, bn, af, bo, ag, ah, bp, bq, br, bs int32
	var bt, bu, P, bv, bw, bx int32
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = l0
	H = l1
	I = l2
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	J = 0
i:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(J == Q) != 0 {
		goto j
	}
	q = o
k:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(J == 1) != 0 {
		goto l
	}
	af = q
m:
	bo = m.G1
	if bo == 0 {
		goto n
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
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = an
	H = ao
	I = ap
	goto g
d:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = I
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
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
	J = aw
	goto i
j:
	p = 0
	m.StepsLeft = b - 1
	ay = Fn11387(m, o, H, I, p, p, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		ag = o
		ah = p
		goto d
	}
	q = ay
	goto k
l:
	r = 0
	aB = m.G1
	if aB == 2 {
		goto o
	}
	c = q
	f = r
	R = r
	g = r
p:
	aK = m.G1
	if aK == 2 {
		goto q
	}
	h = r
r:
	aR = m.G1
	if aR != 0 {
		goto s
	}
	e = base.B2i32(c == 0)
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	K = f
	t = e
	u = g
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	N = K
x:
	aV = m.G1
	U = 0
	if base.B2i32(aV == U)|base.B2i32(h == U) != 0 {
		goto y
	}
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	V = N
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	i = V
	j = t
	k = u
D:
	a1 = m.G1
	if i != 0 {
		goto E
	}
	Y = 1
F:
	if Y == 0 {
		w = c
		l = i
		goto b
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	d = i
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
J:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	ab = c
	ac = d
N:
	w = ab
	l = ac
b:
	ba = m.G1
	if ba == 0 {
		goto O
	}
	n = w
	x = l
	y = j
	z = k
c:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = 1
	bn = m.G1
	if bn == ae {
		ag = q
		ah = ae
		goto d
	}
	af = ad
	goto m
o:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aG
	f = aJ
	R = aH
	g = aI
	goto p
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = E
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	ad = 0
	goto e
q:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = aQ
	goto r
s:
	e = R
	goto t
u:
	if e != 0 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	if c&3 != 0 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 12 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	K = T
	t = T
	u = S
	goto v
w:
	v = K
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27872072 {
		V = v
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if L != 0 {
		v = L
		goto S
	}
	N = L
	goto x
y:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27872072)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		A = c
		B = N
		C = t
		D = u
		E = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	W = c + 20
	if u&1 == 0 {
		goto T
	}
	O = W
U:
	X = O + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	i = a0
	j = O
	k = X
	goto D
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	O = aZ
	goto U
E:
	Y = a1
	goto F
G:
	m.StepsLeft = b - 1
	a3 = Fn11389(m, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a4 = m.G1
	if a4 == Z {
		A = c
		B = i
		C = j
		D = k
		E = Z
		goto a
	}
	d = a3
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		w = c
		l = d
		goto b
	}
	if d&3 != 0 {
		w = c
		l = d
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		A = c
		B = d
		C = j
		D = k
		E = 2
		goto a
	}
	goto L
M:
	aa = j + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = a9
	goto N
O:
	ad = l
	goto e
P:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25280440)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		A = n
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return af
}
func Fn11395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, an, o, ao, ap, aq, ar, p, H, I, J, as, at int32
	var au, av, aw, ax, ay, K, az, R, L, aA, aB, q, aC, r, aD, aE int32
	var aF, aG, aH, s, aI, aJ, aK, aL, c, f, S, g, aM, aN, aO, aP int32
	var aQ, aR, aS, h, aT, e, aU, aV, T, U, N, t, u, aW, v, O int32
	var P, aX, V, aY, aZ, W, a0, X, a1, Q, Y, a2, i, j, k, a3 int32
	var Z, a4, a5, aa, a6, d, a7, a8, a9, ba, ab, bb, ac, ad, w, l int32
	var bc, n, x, y, z, bd, be, bf, A, B, C, D, E, bg, bh, bi int32
	var bj, bk, bl, F, bm, bn, bo, ae, af, bp, ag, bq, ah, ai, br, bs int32
	var bt, bu, bv, bw, G, bx, by, bz int32
	aj = m.G1
	if aj == 2 {
		goto f
	}
	p = l0
	H = l1
	I = l2
	J = l3
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	K = 0
i:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(K == R) != 0 {
		goto j
	}
	q = p
k:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(K == 1) != 0 {
		goto l
	}
	ag = q
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = ao
	H = ap
	I = aq
	J = ar
	goto g
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ai
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = J
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	m.StepsLeft = b
	return 0
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	K = ay
	goto i
j:
	L = 0
	m.StepsLeft = b - 1
	aA = Fn11387(m, p, H, I, L, J, L)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		ah = p
		ai = L
		goto d
	}
	q = aA
	goto k
l:
	r = 0
	aD = m.G1
	if aD == 2 {
		goto o
	}
	c = q
	f = r
	S = r
	g = r
p:
	aM = m.G1
	if aM == 2 {
		goto q
	}
	h = r
r:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	e = base.B2i32(c == 0)
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	N = f
	t = e
	u = g
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	P = N
x:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(h == V) != 0 {
		goto y
	}
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	W = P
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	i = W
	j = t
	k = u
D:
	a3 = m.G1
	if i != 0 {
		goto E
	}
	Z = 1
F:
	if Z == 0 {
		w = c
		l = i
		goto b
	}
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	d = i
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
J:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	ac = c
	ad = d
N:
	w = ac
	l = ad
b:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	n = w
	x = l
	y = j
	z = k
c:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	bf = m.G1
	if bf == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = 1
	bp = m.G1
	if bp == af {
		ah = q
		ai = af
		goto d
	}
	ag = ae
	goto m
o:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aI
	f = aL
	S = aJ
	g = aK
	goto p
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ae = 0
	goto e
q:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto r
s:
	e = S
	goto t
u:
	if e != 0 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	if c&3 != 0 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		n = c
		x = f
		y = e
		z = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	N = U
	t = U
	u = T
	goto v
w:
	v = N
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27872072 {
		W = v
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if O != 0 {
		v = O
		goto S
	}
	P = O
	goto x
y:
	m.StepsLeft = b - 1
	Fn5076(m, t, 27872072)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		A = c
		B = P
		C = t
		D = u
		E = 0
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	X = c + 20
	if u&1 == 0 {
		goto T
	}
	Q = X
U:
	Y = Q + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = a2
	j = Q
	k = Y
	goto D
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	Q = a1
	goto U
E:
	Z = a3
	goto F
G:
	m.StepsLeft = b - 1
	a5 = Fn11392(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a6 = m.G1
	if a6 == aa {
		A = c
		B = i
		C = j
		D = k
		E = aa
		goto a
	}
	d = a5
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	if d == 0 {
		w = c
		l = d
		goto b
	}
	if d&3 != 0 {
		w = c
		l = d
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5606(m, c, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		A = c
		B = d
		C = j
		D = k
		E = 2
		goto a
	}
	goto L
M:
	ab = j + 8
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ab
	ad = bb
	goto N
O:
	ae = l
	goto e
P:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25280440)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		A = n
		B = x
		C = y
		D = z
		E = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b
	return ag
}
func Fn11455(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, e, w, x, y, c, j, k, z, A, B int32
	var C, D, E, F, l, G, H, f, n, g, h, I, o, p, J, K int32
	var q, L, N, O, P, Q, R, S, i, T, U, V int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	c = l0
	j = d
	k = d
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = d
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	g = j
	h = k
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
		goto g
	}
	q = c
h:
	L = m.G1
	if L == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = w
	j = y
	k = x
	goto b
j:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = F
	goto d
e:
	H = m.G0
	f = H - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	g = n
	h = f
	goto f
g:
	p = 0
	m.StepsLeft = b - 1
	J = Fn11454(m, g, p, c, 10)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	q = J
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn11483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, l, O, P, Q, f, c, t, R, S, T int32
	var U, V, W, X, u, Y, Z, g, aa, ab, h, ac, i, ad, v, j int32
	var ae, n, d, w, x, y, z, o, A, B, C, p, D, E, af, e int32
	var F, k, ag, G, ah, ai, q, aj, H, ak, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	f = l0
	c = l1
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	u = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	g = t
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	k = g
j:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto k
	}
	q = k
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
n:
	H = q
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = O
	c = P
	t = Q
	goto d
q:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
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
	u = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	goto h
i:
	if g != 0 {
		H = g
		goto o
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto r
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		e = i
		goto b
	}
	v = 3
	j = c + v
	if j&v == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		e = j
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	w = d - 5
	x = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	o = x + y
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = o
		goto s
	}
	C = z
	p = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if af != 0 {
		C = E
		p = p + D
		goto t
	}
	e = E
b:
	F = e - c
u:
	k = F
	goto j
r:
	F = 0
	goto u
k:
	m.StepsLeft = b - 1
	ah = Fn9946(m, c, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto q
	}
	q = ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto n
p:
	m.StepsLeft = b
	return H
}
func Fn11570(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, h, u, v, e, f, w, x, y, z, A int32
	var B, C, g, D, i, E, F, c, G, H, I, j, J, k, K, l int32
	var n, L, N, O, P, Q, R, o, S, T, U int32
	d = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	e = d
	f = d
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	g = d
e:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(g == i) != 0 {
		goto f
	}
	c = e
g:
	G = m.G1
	if G == 0 {
		goto h
	}
i:
	H = m.G1
	if base.B2i32(H == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	k = f
k:
	K = m.G1
	if K == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 8
	t = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = u
	f = v
	goto c
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
	m.StepsLeft = b
	return 0
d:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 4
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	g = C
	goto e
f:
	m.StepsLeft = b - 1
	E = Fn5775(m, 12)
	a = m.M
	b = m.StepsLeft
	F = m.G1
	if F == 1 {
		l = e
		n = 0
		goto a
	}
	c = E
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = 4398046511104
	goto i
j:
	m.StepsLeft = b - 1
	I = Fn5775(m, 1024)
	a = m.M
	b = m.StepsLeft
	j = 1
	J = m.G1
	if J == j {
		l = c
		n = j
		goto a
	}
	k = I
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b
	return c
}
func Fn11616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, e, d, z, A, B, C, D int32
	var E, F, i, G, H, j, I, J, k, l, K, L, N, O, P, Q int32
	var R, n, S, T, U, V, W, X, Y, o, Z, aa, c, f, ab, p int32
	var ac, ad, ae, af, ag, ah, ai, aj, q, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, r, az, aA, aB int32
	_ = ac
	g = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	e = l0
	d = l1
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	i = g
d:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto e
	}
	j = base.B2i32(d == 0)
f:
	if G|j == 0 {
		goto g
	}
h:
	J = m.G1
	k = 0
	if base.B2i32(J == k)|base.B2i32(i == k) != 0 {
		goto i
	}
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = x
	d = y
	goto b
n:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	m.StepsLeft = b
	return 0
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	i = F
	goto d
e:
	j = g
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(d) <= uint32(I) {
		goto l
	}
	goto h
i:
	l = 0
	K = m.G1
	if K == 2 {
		goto o
	}
	n = l
p:
	S = m.G1
	if S == 2 {
		goto q
	}
	o = l
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
	f = n
t:
	ab = m.G1
	p = 0
	if base.B2i32(ab == p)|base.B2i32(o == p) != 0 {
		goto u
	}
v:
	ae = m.G1
	if ae == 0 {
		goto w
	}
x:
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto j
o:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = R
	goto p
y:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + q
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + q
	goto x
q:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto r
s:
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 310
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25182165
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25298760
	*(*int32)(unsafe.Add(a, uint32(c))) = 25254058
	f = c
	goto t
u:
	m.StepsLeft = b - 1
	ac = Fn12631(m, 28475104, 25402088, f)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b
	return as + d<<3 - 8
}
func Fn11893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, u, v, w, x, h, y, z, d, e, A, B, C, D, E int32
	var F, G, i, H, I, J, j, k, K, l, n, L, N, O, P, Q int32
	var R, S, o, T, U, V, W, X, Y, Z, p, aa, ab, c, f, ac int32
	var q, ad, ae, af, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, s, aA, aB, aC int32
	_ = ad
	g = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l0
	e = l1
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	i = g
d:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+372)))
	j = base.B2i32(uint32(e) < uint32(J))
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
	as = m.G1
	if as == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = y
	e = z
	goto b
l:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 8
	m.StepsLeft = b
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	i = G
	goto d
e:
	j = g
	goto f
g:
	k = H
	goto h
i:
	K = m.G1
	l = 0
	if base.B2i32(K == l)|base.B2i32(i == l) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	goto j
m:
	n = 0
	L = m.G1
	if L == 2 {
		goto p
	}
	o = n
q:
	T = m.G1
	if T == 2 {
		goto r
	}
	p = n
s:
	aa = m.G1
	if aa == 0 {
		goto t
	}
	f = o
u:
	ac = m.G1
	q = 0
	if base.B2i32(ac == q)|base.B2i32(p == q) != 0 {
		goto v
	}
w:
	af = m.G1
	if af == 0 {
		goto x
	}
y:
	aq = m.G1
	if aq == 1 {
		goto l
	}
	goto n
p:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	o = S
	goto q
z:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + r
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + r
	goto y
r:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
	goto s
t:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 375
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25188304
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25298605
	*(*int32)(unsafe.Add(a, uint32(c))) = 25254138
	f = c
	goto u
v:
	m.StepsLeft = b - 1
	ad = Fn12631(m, 28475104, 25402088, f)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto z
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(d+368)))
	m.StepsLeft = b
	return at + e<<3
}
func Fn11914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, p, q, r, s, d, t, u, v, w, g, h, i, k, x int32
	var y, z, A, B, C, D, l, E, F, e, c, G, n, H, I, J int32
	var K, L, N, O, P, Q, R, f, S, T, U int32
	j = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	g = l0
	h = l1
	i = l2
	k = j
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = j
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	c = k
f:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(l == n) != 0 {
		goto g
	}
h:
	I = m.G1
	if I == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 16
	s = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = t
	h = u
	i = v
	k = w
	goto b
k:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 16
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	c = e
	goto f
g:
	m.StepsLeft = b - 1
	Fn11915(m, g, h, i, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto k
	}
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn5800(m, J, K)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 16
	goto j
}
func Fn11924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, r, s, t, d, u, v, w, x, c, f, g, k, y int32
	var z, A, B, C, D, E, l, F, n, G, H, h, i, I, o, J int32
	var K, L, N, O, P, Q, e, R, S, T int32
	j = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
	k = j
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	l = j
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	h = c
	i = k
g:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(l == o) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 16
	t = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = u
	f = v
	g = w
	k = x
	goto c
i:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
	m.StepsLeft = b
	return
d:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto e
f:
	n = c + 490
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if G != 0 {
		goto a
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(H)
	h = c + 276
	i = c + 4
	goto g
h:
	m.StepsLeft = b - 1
	Fn11631(m, i, h, f, g, 265)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, g, y, z, A, e, d, f, B, C, D int32
	var E, F, G, H, k, I, J, l, K, n, o, L, N, O, P, Q int32
	var R, S, p, T, U, V, W, X, Y, Z, q, aa, ab, c, h, ac int32
	var r, ad, ae, af, ag, ah, ai, aj, ak, s, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, i, az, aA, aB int32
	_ = ad
	j = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	d = l1
	f = l2
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = j
d:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto e
	}
	l = base.B2i32(uint32(d) <= uint32(f))
f:
	if base.B2i32(I == 0)&l == 0 {
		goto g
	}
h:
	as = m.G1
	if as == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = y
	d = z
	f = A
	goto b
k:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	k = H
	goto d
e:
	l = j
	goto f
g:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto l
	}
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	goto h
l:
	o = 0
	L = m.G1
	if L == 2 {
		goto o
	}
	p = o
p:
	T = m.G1
	if T == 2 {
		goto q
	}
	q = o
r:
	aa = m.G1
	if aa == 0 {
		goto s
	}
	h = p
t:
	ac = m.G1
	r = 0
	if base.B2i32(ac == r)|base.B2i32(q == r) != 0 {
		goto u
	}
v:
	af = m.G1
	if af == 0 {
		goto w
	}
x:
	aq = m.G1
	if aq == 1 {
		goto k
	}
	goto m
o:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = S
	goto p
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + s
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + s
	goto x
q:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = Z
	goto r
s:
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25183036
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25298475
	*(*int32)(unsafe.Add(a, uint32(c))) = 25283088
	h = c
	goto t
u:
	m.StepsLeft = b - 1
	ad = Fn12631(m, 28475104, 25402088, h)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto y
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f - d
	goto j
}
func Fn12313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, g, p, q, d, h, i, r, s, e, j, k, l, n int32
	var t, u, v, o int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	if c < 0 {
		f = -1
		if c == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	if l1 == l0+1 {
		p = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[104])))
		return 0 - p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	d = int32(*(*int8)(unsafe.Add(a, uint32(q|c<<8)+uint32(_consts[103]))))
	if d < 0 {
		h = -1
		if d == h {
			i = 2
		} else {
			i = h
		}
		return i
	}
	if l1 == l0+2 {
		r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[104])))
		return 1 - r
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	e = int32(*(*int8)(unsafe.Add(a, uint32(s|d<<8)+uint32(_consts[103]))))
	if e < 0 {
		j = -1
		if e == j {
			k = 3
		} else {
			k = j
		}
		return k
	}
	l = l0 + 3
	if l1 == l {
		n = 2
		t = *(*int32)(unsafe.Add(a, uint32(b<<(uint(n)%32))+uint32(_consts[104])))
		return n - t
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u|e<<8)+uint32(_consts[103]))))
	if v == 255 {
		o = 4
	} else {
		o = -1
	}
	return o
}
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, g, h, i, j, d, e, k, l, c, n, o, p, f int32
	a = l0
	if uint32(a) <= 127 {
		goto d
	}
	if uint32(a) <= 2047 {
		goto e
	}
	if uint32(a) <= 65535 {
		goto f
	}
	if 1114111 < uint32(a) {
		goto g
	}
	j = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(j)
	d = 63
	e = 128
	k = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+2))) = uint8(k)
	l = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(l)
	c = l1 + 3
b:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
	return c - l1 + 1
c:
	return f
a:
	f = 1
	goto c
d:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	goto a
g:
	switch a + 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		f = -401
		goto c
	}
e:
	g = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(g)
	c = l1 + 1
	goto b
f:
	h = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(h)
	i = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(i)
	c = l1 + 2
	goto b
i:
	p = 255
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(p)
	goto a
h:
	o = 254
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(o)
	goto a
}
func Fn12394(m *base.Module) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, q, r, s, g, t, u, h, i, v, w, x, y, z int32
	var A, B, j, C, D, c, f, d, E, k, l, F, G, H, I, J int32
	var K, L, N, O, n, P, Q, R int32
	var S, T int64
	_ = F
	e = 0
	o = m.G1
	if o == 2 {
		goto a
	}
	h = e
	i = e
b:
	v = m.G1
	if v == 2 {
		goto c
	}
	j = e
d:
	C = m.G1
	if C == 0 {
		goto e
	}
	f = h
	d = i
f:
	E = m.G1
	k = 0
	if base.B2i32(E == k)|base.B2i32(j == k) != 0 {
		goto g
	}
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = u
	i = t
	goto b
j:
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N + 4
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 8
	m.StepsLeft = b
	return 0
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = B
	goto d
e:
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	f = c + 8
	d = c
	goto f
g:
	l = 1
	m.StepsLeft = b - 1
	F = Fn12451(m, l, 0, f)
	a = m.M
	b = m.StepsLeft
	G = m.G1
	if G == l {
		goto j
	}
	goto h
i:
	S = *(*int64)(unsafe.Add(a, _consts[105]))
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return T - S
}
func Fn12419(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, c, s, t, d, h, u, v, w, x, y, z int32
	var A, j, B, i, C, k, D, E, l, F, G, H, I, J, K, L int32
	var e, N, O, P int32
	var Q, R, f, g int64
	n = m.G1
	if n == 2 {
		goto a
	}
	d = l0
	f = l1
	g = l2
	h = l3
b:
	u = m.G1
	if u == 2 {
		goto c
	}
	j = 0
d:
	B = m.G1
	if B == 0 {
		goto e
	}
	i = h
f:
	C = m.G1
	k = 0
	if base.B2i32(C == k)|base.B2i32(j == k) != 0 {
		goto g
	}
	l = d
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 24
	r = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int64)(unsafe.Add(a, uint32(c)+4))
	R = *(*int64)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = s
	f = Q
	g = R
	h = t
	goto b
j:
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K + 4
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 24
	m.StepsLeft = b
	return 0
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	j = A
	goto d
e:
	if !(f|g < 0) {
		i = h & 255
		goto f
	}
	m.StepsLeft = b
	return 28
g:
	m.StepsLeft = b - 1
	D = Fn12452(m, d, f, g, i)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		goto j
	}
	l = D
	goto h
i:
	m.StepsLeft = b
	return l
}
func Fn12442(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, s, t, u, g, v, w, x, c, h, k, y, z, A int32
	var B, C, D, E, l, F, G, d, e, H, n, i, I, J, o, K int32
	var p, L, N, O, P, Q, R, j, S, T, U int32
	f = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	h = f
	k = f
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	l = f
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	e = k
f:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = h
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = v
	h = x
	k = w
	goto b
j:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	l = E
	goto d
e:
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(c)
	e = d
	goto f
g:
	i = 0
	m.StepsLeft = b - 1
	I = Fn12432(m, 28445844, i, e, i)
	a = m.M
	b = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	o = I
	goto h
i:
	m.G0 = e + 16
	if o != 0 {
		goto k
	}
	p = 0
l:
	m.StepsLeft = b
	return p
k:
	p = c
	goto l
}
func Fn12443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, u, ab, ac, c, h, ad, ae, af, ag, ah, ai int32
	var aj, l, ak, al, v, w, am, x, y, an, ao, ap, aq, ar, z, as int32
	var at, d, e, au, av, aw, ax, ay, az, aA, n, aB, aC, A, aD, aE int32
	var B, aF, aG, o, aH, i, aI, aJ, C, aK, D, aL, E, F, aM, aN int32
	var aO, aP, aQ, aR, G, aS, aT, aU, p, aV, q, aW, j, aX, H, aY int32
	var aZ, a0, a1, a2, I, a3, a4, f, g, a5, a6, a7, a8, a9, ba, bb int32
	var r, bc, bd, J, be, bf, K, bg, bh, s, bi, k, bj, bk, L, bl int32
	var N, bm, O, P, bn, bo, bp, bq, br, bs, Q, bt, bu, bv, t, R int32
	var bw, S, bx, T, U, by, bz, bA, bB, bC, bD, V, bE, bF, bG int32
	W = m.G1
	if W == 2 {
		goto f
	}
	c = l0
	h = l1
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	l = 0
i:
	ak = m.G1
	al = m.G1
	if al != 0 {
		goto j
	}
	v = base.B2i32(l2&4 == 0)
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	if w != 0 {
		goto n
	}
	j = c
o:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	S = j
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 8
	aa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = ab
	h = ac
	goto g
c:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = U
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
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
	l = aj
	goto i
j:
	v = l2
	goto k
l:
	w = ak
	goto m
n:
	am = m.G1
	x = 0
	if base.B2i32(am == x)|base.B2i32(l == x) != 0 {
		goto s
	}
	q = c
t:
	aW = m.G1
	if aW == 0 {
		goto u
	}
	j = q
	goto o
s:
	y = 0
	an = m.G1
	if an == 2 {
		goto v
	}
	d = c
	e = h
w:
	au = m.G1
	if au == 2 {
		goto x
	}
	n = y
y:
	aB = m.G1
	aC = m.G1
	if aC != 0 {
		goto z
	}
	A = base.B2i32(d == -2)
A:
	if aB|A == 0 {
		goto B
	}
C:
	aE = m.G1
	B = 0
	if base.B2i32(aE == B)|base.B2i32(n == B) != 0 {
		goto D
	}
	o = d
E:
	aH = m.G1
	if aH == 0 {
		goto F
	}
	i = o
G:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	D = i
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		T = c
		U = 0
		goto c
	}
	q = p
	goto t
v:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	at = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = as
	e = at
	goto w
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = F
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	p = 0
	goto a
x:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	n = aA
	goto y
z:
	A = y
	goto A
B:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aD != 47 {
		i = d
		goto G
	}
	goto C
D:
	m.StepsLeft = b - 1
	aF = Fn12519(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		E = d
		F = 0
		goto d
	}
	o = aF
	goto E
F:
	p = o
	goto a
H:
	m.StepsLeft = b - 1
	aJ = Fn12496(m, i, e)
	a = m.M
	b = m.StepsLeft
	C = 1
	aK = m.G1
	if aK == C {
		E = i
		F = C
		goto d
	}
	D = aJ
	goto I
J:
	p = D
	goto a
u:
	m.StepsLeft = b
	return q
p:
	H = 0
	aY = m.G1
	if aY == 2 {
		goto K
	}
	f = j
	g = h
L:
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	r = H
N:
	bc = m.G1
	bd = m.G1
	if bd != 0 {
		goto O
	}
	J = base.B2i32(f == -2)
P:
	if bc|J == 0 {
		goto Q
	}
R:
	bf = m.G1
	K = 0
	if base.B2i32(bf == K)|base.B2i32(r == K) != 0 {
		goto S
	}
	s = f
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	k = s
V:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(r == 1) != 0 {
		goto W
	}
	N = k
X:
	bm = m.G1
	if bm == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = 1
	bw = m.G1
	if bw == R {
		T = j
		U = R
		goto c
	}
	S = t
	goto q
K:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f = a3
	g = a4
	goto L
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = P
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	t = 0
	goto b
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = bb
	goto N
O:
	J = H
	goto P
Q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if be != 47 {
		k = f
		goto V
	}
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn12518(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		O = f
		P = 0
		goto e
	}
	s = bg
	goto T
U:
	t = s
	goto b
W:
	m.StepsLeft = b - 1
	bk = Fn12495(m, k, g)
	a = m.M
	b = m.StepsLeft
	L = 1
	bl = m.G1
	if bl == L {
		O = k
		P = L
		goto e
	}
	N = bk
	goto X
Y:
	t = N
	goto b
r:
	m.StepsLeft = b
	return S
}
func Fn12471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, e, O, P, Q, R, S, h, l, c, n int32
	var t, T, U, V, W, X, Y, Z, u, aa, ab, i, ac, j, ad, v int32
	var k, ae, o, d, w, x, y, z, p, A, B, C, q, D, E, af int32
	var f, F, r, ag, G, ah, ai, H, aj, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	s = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	h = l0
	l = l1
	c = l2
	n = l3
	t = s
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	u = s
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	r = t
h:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(u == G) != 0 {
		goto i
	}
	H = h
j:
	aj = m.G1
	if aj == 0 {
		goto k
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
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = O
	l = P
	c = Q
	n = R
	t = S
	goto d
l:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	u = Z
	goto f
g:
	if c&3 == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab == 0 {
		goto m
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == 0 {
		f = j
		goto b
	}
	v = 3
	k = c + v
	if k&v == 0 {
		d = k
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		f = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		f = o
		goto b
	}
	d = o
a:
	w = d - 5
	x = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	p = x + y
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = p
		goto n
	}
	C = z
	q = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af != 0 {
		C = E
		q = q + D
		goto o
	}
	f = E
b:
	F = f - c
p:
	r = F
	goto h
m:
	F = 0
	goto p
i:
	m.StepsLeft = b - 1
	ah = m.Wasi_snapshot_preview1.Path_filestat_get(m, h, l, c, r, n)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto l
	}
	H = ah
	goto j
k:
	m.StepsLeft = b
	return H & 65535
}
func Fn12509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, g, u, v, w, h, c, k, x, y, z int32
	var A, B, C, D, l, E, d, n, F, G, o, H, I, e, J, i int32
	var K, L, N, O, P, Q, R, j, S, T, U int32
	f = 0
	p = m.G1
	if p == 2 {
		goto b
	}
	h = l0
	c = l1
	k = f
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	l = f
e:
	E = m.G1
	if E != 0 {
		goto f
	}
	d = 29
	n = base.B2i32(256 < uint32(c))
g:
	F = m.G1
	if n&base.B2i32(F == 0) != 0 {
		i = d
		goto a
	}
	G = m.G1
	o = 0
	if base.B2i32(G == o)|base.B2i32(l == o) != 0 {
		goto h
	}
	e = d
i:
	J = m.G1
	if J == 0 {
		goto j
	}
	i = e
a:
	K = m.G1
	if K == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = u
	c = v
	k = w
	goto c
l:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = b
	return 0
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto e
f:
	d = k
	n = f
	goto g
h:
	m.StepsLeft = b - 1
	H = Fn12482(m, h, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto l
	}
	e = H
	goto i
j:
	if e != 0 {
		i = e
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, _consts[6])) = i
	m.StepsLeft = b
	return -1
}
func Fn12562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, t, h, u, e, v, w, f, j, c, x, O, k, P, l, Q int32
	var y, n, R, p, g, z, A, B, C, q, D, E, F, r, G, H int32
	var S, i, I, J, K, L, s, o, T, U, V, d int32
	if l0 == 14 {
		goto g
	}
	h = l0 >> 16
	u = 65535
	e = l0 & u
	if e != u {
		goto e
	}
	if 5 < h {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1+h<<2)))
	if v != 0 {
		goto h
	}
	w = 25327841
i:
	m.StepsLeft = a
	return w
g:
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	if N != 0 {
		goto j
	}
	t = 25317293
k:
	m.StepsLeft = a
	return t
j:
	t = 25336778
	goto k
e:
	f = 25404065
	switch h - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		d = f
	case 3:
		goto n
	case 4:
		goto o
	}
a:
	m.StepsLeft = a
	return d
h:
	w = v + 8
	goto i
f:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if T == 0 {
		d = o
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1+h<<2)))
	m.StepsLeft = a - 1
	V = Fn12559(m, o, U)
	b = m.M
	a = m.StepsLeft
	d = V
	goto a
d:
	if e != 0 {
		goto p
	}
	s = j
q:
	if h == 1 {
		d = s
		goto a
	}
	o = s
	goto f
o:
	if 3 < uint32(e) {
		d = f
		goto a
	}
	j = 28448528
	goto d
n:
	if e == 0 {
		o = f
		goto f
	}
	d = f
	goto a
m:
	if 49 < uint32(e) {
		d = f
		goto a
	}
	j = 28448208
	goto d
l:
	if 1 < uint32(e) {
		d = f
		goto a
	}
	j = 28448198
	goto d
p:
	c = j
	x = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto s
	}
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		i = l
		goto c
	}
	y = 3
	n = c + y
	if n&y == 0 {
		g = n
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if R == 0 {
		i = n
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		i = p
		goto c
	}
	g = p
b:
	z = g - 5
	A = g - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto t
	}
	F = C
	r = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	S = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if S != 0 {
		F = H
		r = r + G
		goto u
	}
	i = H
c:
	I = i - c
v:
	J = 1
	K = I + c + J
	L = x - J
	if L != 0 {
		c = K
		x = L
		goto r
	}
	s = K
	goto q
s:
	I = 0
	goto v
}
func Fn12571(m *base.Module, l0 float64) float64 {
	var d, e, f, g, l int32
	var h, i, c, b, a, j, k float64
	d = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 2146435072 <= uint32(d) {
		goto a
	}
	if 1048575 < uint32(d) {
		goto b
	}
	h = base.F64_mul(l0, float64(1.8014398509481984e+16))
	e = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if e == 0 {
		k = l0
		goto c
	}
	i = h
	f = e
	g = 696219795
d:
	l = base.I32_div_u_s(f, int32(3))
	c = base.F64_copysign(base.F64_reinterpret_i64(base.I64_extend_i32_u(g+l)<<32), i)
	b = base.F64_mul(base.F64_mul(c, c), base.F64_div(c, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(c, base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177)))))&-1073741824 + 2147483648)
	j = base.F64_div(l0, base.F64_mul(a, a))
	k = base.F64_add(base.F64_mul(a, base.F64_div(base.F64_sub(j, a), base.F64_add(base.F64_add(a, a), j))), a)
c:
	return k
a:
	return base.F64_add(l0, l0)
b:
	i = l0
	f = d
	g = 715094163
	goto d
}
func Fn12677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	g := m.M
	var l, n, h, b, i, a, e, o, p, j, q, r, s, f, c, t int32
	var k, u int32
	if l2 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if l != 0 {
		goto c
	}
	s = l1
d:
	f = s
	c = 0
a:
	if uint32(c-65) < 26 {
		goto e
	}
	t = c
f:
	k = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(k-65) < 26 {
		goto g
	}
	u = k
h:
	m.StepsLeft = d
	return t - u
b:
	m.StepsLeft = d
	return 0
c:
	n = 1
	h = l0 + n
	b = l1
	i = l2 - n
	a = l
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	if e == 0 {
		f = b
		c = a
		goto a
	}
	if i == 0 {
		f = b
		c = a
		goto a
	}
	if a != e {
		goto j
	}
k:
	j = 1
	q = b + j
	r = int32(*(*uint8)(unsafe.Add(g, uint32(h))))
	if r != 0 {
		h = h + j
		b = q
		i = i - j
		a = r
		goto i
	}
	s = q
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	o = a
m:
	if uint32(e-65) < 26 {
		goto n
	}
	p = e
o:
	if o != p {
		f = b
		c = a
		goto a
	}
	goto k
l:
	o = a | 32
	goto m
n:
	p = e | 32
	goto o
e:
	t = c | 32
	goto f
g:
	u = k | 32
	goto h
}
