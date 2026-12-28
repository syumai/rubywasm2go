package p143

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p133"
	"unsafe"
)

func Fn148(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, l, at, K, au, av int32
	var aw, ax, ay, L, az, aA, n, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, o, aK, P, u, aL, aM, e, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17197248 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17197248)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	n = l
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	o = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn3245(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	e = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16868558)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn159(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, l, at, K, au, av int32
	var aw, ax, ay, L, az, aA, n, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, o, aK, P, u, aL, aM, e, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17197248 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17197248)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	n = l
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	o = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn3245(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	e = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16868558)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn161(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, l, at, K, au, av int32
	var aw, ax, ay, L, az, aA, n, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, o, aK, P, u, aL, aM, e, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17197248 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17197248)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	n = l
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	o = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn3245(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	e = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16868558)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn178(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, v, w, x, y, z, q, A, B, c, r, C, D, E, F, G int32
	var H, I, d, J, K, h, L, s, N, O, P, i, Q, t, R, S int32
	var T, j, U, V, W, X, k, Y, Z, aa, ab, l, ac, ad, ae, af int32
	var n, ag, ah, ai, aj, o, ak, al, e, f, g, am, an, ao, ap, aq int32
	var ar, u, as, at, au int32
	p = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	c = l0
	r = p
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	d = p
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	h = r
h:
	L = m.G1
	s = 0
	if base.B2i32(L == s)|base.B2i32(d == s) != 0 {
		goto i
	}
j:
	O = m.G1
	if O == 0 {
		goto k
	}
	i = h
l:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	S = m.G1
	if S == 0 {
		goto o
	}
	j = i
p:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	W = m.G1
	if W == 0 {
		goto s
	}
	k = j
t:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	aa = m.G1
	if aa == 0 {
		goto w
	}
	l = k
x:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	ae = m.G1
	if ae == 0 {
		goto A
	}
	n = l
B:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	ai = m.G1
	if ai == 0 {
		goto E
	}
	o = c
F:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
b:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = A
	r = B
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = g
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	m.StepsLeft = b
	return
e:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	h = K
	goto h
i:
	m.StepsLeft = b - 1
	Fn4504(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = P
	goto l
m:
	m.StepsLeft = b - 1
	Fn4504(m, i)
	a = m.M
	b = m.StepsLeft
	t = 1
	R = m.G1
	if R == t {
		e = c
		f = i
		g = t
		goto a
	}
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = T
	goto p
q:
	m.StepsLeft = b - 1
	Fn4504(m, j)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = X
	goto t
u:
	m.StepsLeft = b - 1
	Fn4504(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = ab
	goto x
y:
	m.StepsLeft = b - 1
	Fn4504(m, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = af
	goto B
C:
	m.StepsLeft = b - 1
	Fn4504(m, n)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	goto D
E:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	o = aj
	goto F
G:
	m.StepsLeft = b - 1
	Fn4504(m, o)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		e = o
		f = n
		g = 6
		goto a
	}
	goto b
	goto b
}
func Fn212(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, I, J, j, K, k, L, l, g, N, e, n int32
	var o, p, O, P, h, q, r, s, t, u, v, w, f, Q, x, y int32
	var R, S, T, U, V, W, X, z, Y, Z, aa, ab, ac, ad, ae, A int32
	var af, ag, d, i, ah, B, ai, aj, ak, al, am, an, ao, ap, C, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var c int64
	_ = ai
	D = m.G1
	if D == 2 {
		goto d
	}
	j = 0
e:
	K = m.G1
	if l0 != 0 {
		goto f
	}
	k = 1
g:
	if k == 0 {
		goto h
	}
	Q = m.G1
	x = 0
	if base.B2i32(Q == x)|base.B2i32(j == x) != 0 {
		goto i
	}
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	m.StepsLeft = b
	return
l:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = J
	goto e
f:
	k = K
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch L - 3 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 6:
		goto q
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9842(m, f)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto a
	}
	f = w
	goto b
q:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9842(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9842(m, u)
	a = m.M
	b = m.StepsLeft
	goto c
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto t
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		f = t
		goto b
	}
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		f = q
		goto b
	}
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto v
	}
w:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != N {
		goto x
	}
	h = g
y:
	if h != 0 {
		f = h
		goto b
	}
	goto a
v:
	m.StepsLeft = b - 1
	Fn9842(m, l)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	e = g
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		goto A
	}
B:
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if o != 0 {
		goto C
	}
D:
	p = e + 8
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != O {
		e = p
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = P
	goto y
A:
	m.StepsLeft = b - 1
	Fn9842(m, n)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn9842(m, o)
	a = m.M
	b = m.StepsLeft
	goto D
r:
	m.StepsLeft = b - 1
	Fn9842(m, r)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn9842(m, s)
	a = m.M
	b = m.StepsLeft
	goto u
i:
	y = 0
	R = m.G1
	if R == 2 {
		goto E
	}
	z = y
F:
	Y = m.G1
	if Y == 2 {
		goto G
	}
	A = y
H:
	af = m.G1
	if af == 0 {
		goto I
	}
	i = z
J:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(A == B) != 0 {
		goto K
	}
L:
	ak = m.G1
	if ak == 0 {
		goto M
	}
N:
	av = m.G1
	if av == 1 {
		goto l
	}
	goto j
E:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	z = X
	goto F
O:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + C
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = i
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + C
	goto N
G:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = ae
	goto H
I:
	ag = m.G0
	d = ag - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 989
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16868208
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16908527
	*(*int32)(unsafe.Add(a, uint32(d))) = 16789877
	i = d
	goto J
K:
	m.StepsLeft = b - 1
	ai = Fn9802(m, 18692752, 17010676, i)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto O
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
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
	d = w
	goto h
i:
	if d != 0 {
		i = c
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		i = c
		n = e
		o = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199780 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, g, 17199780)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = c
		s = f
		t = g
		u = 0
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
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	G = 1
	m.StepsLeft = b
	return F<<(uint(G)%32) | G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
v:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16871255)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn262(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, I, J, K, L, p, N, O, P, c, e, w, Q, R, S int32
	var T, U, V, W, k, X, d, Y, Z, x, y, z, f, g, aa, q int32
	var A, ab, B, ac, ad, ae, C, af, D, l, ag, ah, E, ai, h, aj int32
	var ak, al, F, G, i, n, o, am, an, ao, r, s, t, u, ap, aq int32
	var ar, as, at, au, v, av, aw, ax int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = j
	w = j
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
	z = j
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(k == B) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	h = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	i = h
	n = f
	o = g
a:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	ao = m.G1
	if ao == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = N
	e = P
	w = O
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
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
	d = w
	goto h
i:
	if d != 0 {
		i = c
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		i = c
		n = e
		o = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		i = c
		n = e
		o = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	q = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17199780 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if A != 0 {
		q = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, g, 17199780)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = c
		s = f
		t = g
		u = 0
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
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af
A:
	l = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn356(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = l
		s = f
		t = g
		u = E
		goto b
	}
	h = ah
	goto t
u:
	if h <= -2 {
		goto B
	}
	al = base.I32_rem_u_s(h+1, int32(7))
	F = al
C:
	if F != 0 {
		goto D
	}
	G = 6
E:
	m.StepsLeft = b
	return G
B:
	ak = base.I32_rem_u_s(-2-h, int32(7))
	F = 6 - ak
	goto C
D:
	G = 0
	goto E
v:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16871255)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		r = i
		s = n
		t = o
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn635(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ax, ay, az, aA, aB, O, aC, aD, P, s, aE, aF, aG, aH, aI int32
	var aJ, aK, l, aL, aM, Q, aN, t, R, S, T, U, u, aO, V, v int32
	var aP, aQ, aR, aS, aT, W, aU, aV, w, X, aW, aX, aY, aZ, a0, a1 int32
	var a2, e, a3, a4, f, a5, Y, a6, Z, aa, a7, a8, c, a9, ab, ba int32
	var bb, x, y, bc, ac, bd, be, n, ad, bf, z, bg, bh, bi, o, bj int32
	var bk, bl, bm, bn, A, bo, bp, bq, br, bs, bt, ae, af, bu, g, h int32
	var i, bv, bw, bx, by, bz, bA, ag, bB, bC, bD, ah, bE, d, bF, ai int32
	var B, bG, bH, j, bI, aj, bJ, ak, bK, bL, bM, bN, bO, p, bP, bQ int32
	var bR, bS, C, k, D, E, bT, bU, bV, bW, bX, bY, bZ, F, al, b0 int32
	var b1, am, an, G, b2, ao, b3, b4, ap, b5, b6, q, b7, b8, aq, b9 int32
	var ar, ca, as, at, cb, cc, cd, ce, cf, cg, r, ch, ci, cj, au, av int32
	var ck, H, cl, I, cm, cn, co, cp, J, K, L, cq, cr, cs, ct, cu int32
	var cv, aw, cw, cx, cy int32
	_ = cn
	N = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	P = l0
	s = N
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	l = N
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	u = P
l:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(l == V) != 0 {
		goto m
	}
	d = s
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	B = u
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	j = B
r:
	bI = m.G1
	if j != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
	I = j
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
c:
	cp = m.G1
	if cp == 0 {
		goto x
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
	O = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = aC
	s = aD
	goto h
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = L
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = J
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = K
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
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
	l = aK
	goto j
k:
	aM = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(aM)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if Q != 0 {
		goto y
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[2])) = uint8(aN)
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if t <= 255 {
		goto z
	}
	T = 0
A:
	U = T
B:
	u = U
	goto l
y:
	U = Q
	goto B
z:
	R = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = t + R
	S = t << 3
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))) = 464
	T = R
	goto A
m:
	v = 0
	aP = m.G1
	if aP == 2 {
		goto C
	}
	w = v
	X = v
D:
	aW = m.G1
	if aW == 2 {
		goto E
	}
	e = v
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	f = X
H:
	a5 = m.G1
	if f != 0 {
		goto I
	}
	Y = 1
J:
	if Y != 0 {
		goto K
	}
	af = f
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		J = u
		K = s
		L = 0
		goto b
	}
	d = ah
	goto n
C:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 8
	aT = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	w = aV
	X = aU
	goto D
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = i
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = h
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = g
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ah = 0
	goto d
E:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e = a2
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	f = a4
	goto H
I:
	Y = a5
	goto J
K:
	a6 = m.G1
	Z = 0
	if base.B2i32(a6 == Z)|base.B2i32(e == Z) != 0 {
		goto N
	}
	c = f
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	y = w
Q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
S:
	be = m.G1
	if be == 0 {
		goto T
	}
	z = y
U:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(e == 2) != 0 {
		goto V
	}
	o = z
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
Y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 3) != 0 {
		goto Z
	}
	A = o
aa:
	bo = m.G1
	if bo == 0 {
		goto ab
	}
ac:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 4) != 0 {
		goto ad
	}
ae:
	bs = m.G1
	if bs != 0 {
		goto af
	}
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = bt
ag:
	af = ae
	goto L
N:
	aa = 0
	m.StepsLeft = b - 1
	a7 = Fn4466(m, aa, 24, 17216716)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		g = w
		h = f
		i = aa
		goto a
	}
	c = a7
	goto O
P:
	ab = c + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ba&1 == 0 {
		goto ah
	}
	x = ab
ai:
	*(*int32)(unsafe.Add(a, _consts[6])) = x
	y = x
	goto Q
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = bb
	goto ai
R:
	m.StepsLeft = b - 1
	Fn4544(m, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bd = m.G1
	if bd == ac {
		g = y
		h = c
		i = ac
		goto a
	}
	goto S
T:
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ad
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bf
	z = n
	goto U
V:
	m.StepsLeft = b - 1
	bh = Fn7447(m)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = z
		h = c
		i = 2
		goto a
	}
	o = bh
	goto W
X:
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = o
	goto Y
Z:
	m.StepsLeft = b - 1
	bm = Fn7449(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = o
		h = c
		i = 3
		goto a
	}
	A = bm
	goto aa
ab:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = A
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4470(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = A
		h = c
		i = 4
		goto a
	}
	goto ae
af:
	ae = c
	goto ag
M:
	ah = af
	goto d
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	B = base.B2i32(0 < ai)
	goto p
q:
	if B != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = bH
	goto r
s:
	aj = bI
	goto t
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto aj
	}
	H = j
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
am:
	I = H
	goto v
aj:
	ak = 0
	bK = m.G1
	if bK == 2 {
		goto an
	}
	C = d
	k = ak
	D = 461
	E = 4194304
ao:
	bT = m.G1
	if bT == 2 {
		goto ap
	}
	F = ak
aq:
	al = 1
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto ar
	}
	am = k & -3
as:
	if am != 0 {
		goto at
	}
	an = b0
au:
	G = 0
	b2 = m.G1
	if base.B2i32(b2 == G)|base.B2i32(F == G) != 0 {
		goto av
	}
	ao = G
aw:
	if ao != 0 {
		goto ax
	}
	ap = k
ay:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
	q = ap
aA:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(F == 1) != 0 {
		goto aB
	}
	ar = q
aC:
	ca = m.G1
	if ca == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = 1
	ck = m.G1
	if ck == av {
		J = j
		K = d
		L = av
		goto b
	}
	H = au
	goto ak
an:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = bS
	k = bP
	D = bR
	E = bQ
	goto ao
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = at
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	au = 0
	goto e
ap:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	F = bZ
	goto aq
ar:
	am = al
	goto as
at:
	an = al
	goto au
av:
	ao = an
	goto aw
ax:
	m.StepsLeft = b - 1
	b3 = Fn4014(m, k, 18088032)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		as = k
		at = 0
		goto f
	}
	ap = b3
	goto ay
az:
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	q = b6
	goto aA
aB:
	m.StepsLeft = b - 1
	b8 = Fn9104(m, q, E, D, C, 10)
	a = m.M
	b = m.StepsLeft
	aq = 1
	b9 = m.G1
	if b9 == aq {
		as = q
		at = aq
		goto f
	}
	ar = b8
	goto aC
aD:
	au = ar
	goto e
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	goto am
w:
	m.StepsLeft = b - 1
	cn = Fn9098(m, I)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		J = I
		K = d
		L = 2
		goto b
	}
	goto c
x:
	m.StepsLeft = b
	return 2
}
func Fn663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aS, aT, aU, aV, aW, D, aX, aY, aZ, ag, c, ah, a0, a1, a2 int32
	var a3, a4, a5, a6, p, a7, a8, ai, q, e, aj, a9, ak, ba, bb, r int32
	var E, bc, F, G, H, I, bd, al, J, be, bf, bg, bh, bi, am, bj int32
	var bk, an, K, bl, bm, bn, bo, bp, bq, br, L, bs, bt, s, bu, ao int32
	var bv, bw, d, bx, by, N, bz, bA, ap, bB, bC, bD, aq, ar, as, bE int32
	var bF, bG, bH, bI, bJ, at, bK, bL, bM, au, bN, f, bO, bP, g, bQ int32
	var bR, bS, bT, bU, h, bV, bW, bX, bY, bZ, av, aw, ax, O, t, b0 int32
	var b1, b2, b3, b4, b5, b6, u, b7, b8, ay, b9, ca, i, v, w, cb int32
	var az, cc, aA, cd, ce, P, cf, x, cg, aB, y, ch, ci, aC, cj, j int32
	var ck, aD, aE, Q, R, cl, cm, cn, aF, co, aG, cp, S, T, U, V int32
	var cq, cr, cs, ct, cu, cv, k, cw, cx, cy, aH, aI, cz, W, cA, z int32
	var cB, X, cC, cD, cE, cF, cG, l, cH, cI, cJ, cK, cL, Y, Z, aa int32
	var aJ, aK, cM, cN, cO, cP, cQ, cR, cS, ab, cT, cU, aL, cV, n, A int32
	var cW, B, cX, aM, cY, aN, cZ, aO, c0, c1, c2, aP, aQ, c3, c4, c5 int32
	var c6, c7, c8, o, c9, da, db, dc, dd, de, aR, ac, df, ad, ae, dg int32
	var dh, di, dj, dk, dl, af, dm, dn, do int32
	_ = bA
	C = 0
	aS = m.G1
	if aS == 2 {
		goto k
	}
	ag = l0
	c = l1
	ah = C
l:
	a0 = m.G1
	if a0 == 2 {
		goto m
	}
	p = C
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	q = ag
	e = ah
	aj = C
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	H = q
	I = c
r:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(p == al) != 0 {
		goto s
	}
	f = H
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	W = f
x:
	cA = m.G1
	if cA == 0 {
		goto y
	}
	z = W
z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 2) != 0 {
		goto A
	}
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	aR = z
D:
	ac = aR
c:
	df = m.G1
	if df == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ag = aX
	c = aY
	ah = aZ
	goto l
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ae
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = e
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	m.StepsLeft = b
	return 0
m:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	p = a6
	goto n
o:
	a8 = m.G0
	ai = a8 - 16
	m.G0 = ai
	q = 2
	e = ai
	aj = base.B2i32(c == 0)
	goto p
q:
	if aj != 0 {
		ac = q
		goto c
	}
	if c&3 != 0 {
		ac = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = base.B2i32(ak&31 != 12)
	if ak&31 != 12 {
		F = ba
		G = c
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = bb & -2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17216780 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if E != 0 {
		r = E
		goto F
	}
	F = E
	G = c
d:
	H = F
	I = G
	goto r
G:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = r
	G = bc
	goto d
s:
	J = 0
	be = m.G1
	if be == 2 {
		goto H
	}
	an = J
	K = J
I:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	L = J
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	s = an
M:
	bu = m.G1
	ao = 0
	if base.B2i32(bu == ao)|base.B2i32(L == ao) != 0 {
		goto N
	}
	d = s
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	N = K
Q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(L == 1) != 0 {
		goto R
	}
S:
	bC = m.G1
	if bC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bN = m.G1
	if bN == 1 {
		ad = H
		ae = 0
		goto a
	}
	f = au
	goto t
H:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = bj
	K = bk
	goto I
f:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = as
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	au = 0
	goto e
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	L = br
	goto K
L:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	s = bt
	goto M
N:
	m.StepsLeft = b - 1
	bv = Fn4456(m, s, 8, 40)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		aq = s
		ar = K
		as = 0
		goto f
	}
	d = bv
	goto O
P:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = by | 16777216
	N = d + 16
	goto Q
R:
	m.StepsLeft = b - 1
	bA = Fn7443(m, N, 17967296, 0)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bB = m.G1
	if bB == ap {
		aq = d
		ar = N
		as = ap
		goto f
	}
	goto S
T:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bD | 32768
	m.StepsLeft = b - 1
	Fn4462(m)
	a = m.M
	b = m.StepsLeft
	au = d
	goto e
u:
	if f == 0 {
		goto g
	}
	if f&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	goto v
w:
	g = 0
	bQ = m.G1
	if bQ == 2 {
		goto U
	}
	av = g
	aw = g
	ax = g
	O = g
	t = g
V:
	b0 = m.G1
	if b0 == 2 {
		goto W
	}
	u = g
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
	i = av
	v = aw
	w = ax
Z:
	cb = m.G1
	if v != 0 {
		goto aa
	}
	az = 1
ab:
	if az != 0 {
		goto ac
	}
	x = i
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	y = v
af:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 1) != 0 {
		goto ag
	}
	j = x
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
	Q = y
	R = t
aj:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(u == 2) != 0 {
		goto ak
	}
	aF = O
al:
	co = m.G1
	if co == 0 {
		goto am
	}
an:
	aG = j
ao:
	cp = m.G1
	if cp == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = 1
	cz = m.G1
	if cz == aI {
		ad = f
		ae = aI
		goto a
	}
	W = aH
	goto x
U:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 20
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = bV
	aw = bW
	ax = bX
	O = bZ
	t = bY
	goto V
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = V
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aH = 0
	goto h
W:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	u = b6
	goto X
Y:
	b8 = m.G0
	ay = b8 - 16
	m.G0 = ay
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ca = Fn4572(m, 24)
	a = m.M
	b = m.StepsLeft
	i = b9
	v = base.B2i32(ca == 0)
	w = ay
	goto Z
aa:
	az = cb
	goto ab
ac:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(u == aA) != 0 {
		goto aq
	}
	P = i
ar:
	cf = m.G1
	if cf == 0 {
		aG = P
		goto ao
	}
	x = P
	goto ad
aq:
	m.StepsLeft = b - 1
	cd = Fn4456(m, i, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		S = i
		T = v
		U = t
		V = 0
		goto b
	}
	P = cd
	goto ar
ae:
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aB
	y = aB
	goto af
ag:
	m.StepsLeft = b - 1
	ci = Fn4455(m, y, x, 7, 24)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cj = m.G1
	if cj == aC {
		S = x
		T = y
		U = t
		V = aC
		goto b
	}
	j = ci
	goto ah
ai:
	aD = j + 20
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = j + 12
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	Q = aD
	R = aE
	goto aj
ak:
	m.StepsLeft = b - 1
	cm = Fn4530(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		S = j
		T = Q
		U = R
		V = 2
		goto b
	}
	aF = cm
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	goto an
ap:
	m.G0 = w + 16
	aH = aG
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	z = e + 8
	goto z
A:
	X = 0
	cC = m.G1
	if cC == 2 {
		goto as
	}
	Y = I
	Z = 493
	aa = z
	aJ = X
	aK = X
at:
	cM = m.G1
	if cM == 2 {
		goto au
	}
	ab = X
av:
	cT = m.G1
	if cT == 0 {
		goto aw
	}
	n = aJ
	A = aK
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	B = A
az:
	cX = m.G1
	aM = 0
	if base.B2i32(cX == aM)|base.B2i32(ab == aM) != 0 {
		goto aA
	}
aB:
	aN = B
aC:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(ab == 1) != 0 {
		goto aD
	}
aE:
	c1 = m.G1
	if c1 == 0 {
		goto aF
	}
i:
	dc = m.G1
	if dc == 1 {
		ad = z
		ae = 2
		goto a
	}
	goto B
as:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Y = cH
	Z = cI
	aa = cJ
	aJ = cL
	aK = cK
	goto at
j:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = n
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	goto i
au:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ab = cS
	goto av
aw:
	cU = m.G0
	aL = cU - 16
	m.G0 = aL
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	n = aL
	A = cV
	goto ax
ay:
	if A != 0 {
		aN = A
		goto aC
	}
	B = n + 12
	goto az
aA:
	m.StepsLeft = b - 1
	Fn9078(m, B)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		aP = B
		aQ = 0
		goto j
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn4584(m, Y, Z, aa, 0)
	a = m.M
	b = m.StepsLeft
	aO = 1
	c0 = m.G1
	if c0 == aO {
		aP = aN
		aQ = aO
		goto j
	}
	goto aE
aF:
	c2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c2 == 0 {
		goto aG
	}
aH:
	m.G0 = n + 16
	goto i
aG:
	m.StepsLeft = b - 1
	Fn9081(m, n+12)
	a = m.M
	b = m.StepsLeft
	goto aH
C:
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = de
	goto D
E:
	m.G0 = e + 16
	m.StepsLeft = b
	return ac
}
func Fn730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17217000 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17217000)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16825936)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn732(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17217000 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17217000)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16825936)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, u, v, w, x, y, c, z, A, B, C, D, E, F, G, f int32
	var k, l, n, g, h, i, p, H, I, J, K, L, N, O, q, P int32
	var Q, j, R, r, S, T, b, U, s, V, W, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af int32
	var t, ag, ah, ai, aj, ak, al int64
	o = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	f = l0
	k = l1
	l = l2
	n = l3
	g = l4
	h = l5
	i = l6
	p = o
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	q = o
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	j = p
f:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(q == r) != 0 {
		goto g
	}
	b = j
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 32
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = z
	k = A
	l = B
	n = C
	g = D
	h = E
	i = F
	p = G
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 32
	m.StepsLeft = e
	return 0
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	q = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+204))
	j = Q
	goto f
g:
	m.StepsLeft = e - 1
	S = Fn5861(m, j, 9, 68)
	a = m.M
	e = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto j
	}
	b = S
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2304
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	s = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = s + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V&32767 | W<<15
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = al
	m.StepsLeft = e
	return b
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, u, v, w, x, y, c, z, A, B, C, D, E, F, G, f int32
	var k, l, n, g, h, i, p, H, I, J, K, L, N, O, q, P int32
	var Q, j, R, r, S, T, b, U, s, V, W, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af int32
	var t, ag, ah, ai, aj, ak, al int64
	o = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	f = l0
	k = l1
	l = l2
	n = l3
	g = l4
	h = l5
	i = l6
	p = o
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	q = o
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	j = p
f:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(q == r) != 0 {
		goto g
	}
	b = j
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 32
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = z
	k = A
	l = B
	n = C
	g = D
	h = E
	i = F
	p = G
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 32
	m.StepsLeft = e
	return 0
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	q = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+204))
	j = Q
	goto f
g:
	m.StepsLeft = e - 1
	S = Fn5861(m, j, 10, 68)
	a = m.M
	e = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto j
	}
	b = S
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2560
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	s = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = s + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V&32767 | W<<15
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = al
	m.StepsLeft = e
	return b
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, l int32
	var g, h, i, j, o, F, G, H, I, J, K, L, p, N, O, k int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af, ag, ah, ai, aj, ak, al int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	l = l1
	g = l2
	h = l3
	i = l4
	j = l5
	o = n
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	p = n
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	k = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = k
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 28
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = y
	l = z
	g = A
	h = B
	i = C
	j = D
	o = E
	goto b
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 28
	m.StepsLeft = e
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(f)+204))
	k = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn5861(m, k, 41, 76)
	a = m.M
	e = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 10496
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = al
	m.StepsLeft = e
	return b
}
func Fn880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, V, W, X, Y, Z, j, aa, ab, ac, ad, ae, k, d, z, e int32
	var H, af, ag, ah, ai, aj, ak, al, s, am, an, I, ao, l, J, ap int32
	var K, aq, L, ar, as, A, at, au, av, aw, ax, f, ay, az, aA, aB int32
	var aC, aD, n, B, t, c, N, O, aE, aF, aG, aH, aI, aJ, aK, g int32
	var aL, aM, o, P, aN, C, h, aO, Q, aP, aQ, aR, R, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, p, a0, a1, a2, a3, a4, a5, i, a6, a7, a8 int32
	var S, a9, ba, bb, bc, u, bd, be, v, bf, bg, w, bh, D, bi, T int32
	var E, F, U, bj, q, bk, bl, x, bm, G, bn, bo, bp, bq, br, bs int32
	var r, bt, bu, bv int32
	var bw, bx int64
	y = 0
	V = m.G1
	if V == 2 {
		goto h
	}
	k = l1
	d = l2
	z = l3
	e = l4
	H = y
i:
	af = m.G1
	if af == 2 {
		goto j
	}
	s = y
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	l = H
	J = y
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
o:
	aq = m.G1
	L = 0
	if base.B2i32(aq == L)|base.B2i32(s == L) != 0 {
		goto p
	}
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
s:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 2) != 0 {
		goto t
	}
f:
	bc = m.G1
	if bc == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = aa
	d = ab
	z = ac
	e = ad
	H = ae
	goto i
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
j:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	s = al
	goto k
l:
	an = m.G0
	I = an - 16
	m.G0 = I
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+241)))
	l = I
	J = base.B2i32(ao&1 == 0)
	goto m
n:
	if J != 0 {
		goto f
	}
	if l0 != 0 {
		goto w
	}
	K = 16859041
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	goto o
w:
	K = l0
	goto x
p:
	m.StepsLeft = b - 1
	Fn6197(m, e, 16986323, l)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		G = 0
		goto d
	}
	goto q
r:
	A = 0
	at = m.G1
	if at == 2 {
		goto y
	}
	n = k
	B = d
	t = z
	c = e
	N = A
	O = A
z:
	aE = m.G1
	if aE == 2 {
		goto A
	}
	g = A
B:
	aL = m.G1
	if aL == 0 {
		goto C
	}
	C = N
	h = O
D:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(g == Q) != 0 {
		goto E
	}
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
H:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
J:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
L:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
g:
	S = 1
	a9 = m.G1
	if a9 == S {
		G = S
		goto d
	}
	goto s
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = ay
	B = az
	t = aA
	c = aB
	N = aD
	O = aC
	goto z
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = p
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 24
	goto g
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g = aK
	goto B
C:
	aM = m.G0
	o = aM - 32
	m.G0 = o
	if n < 162 {
		goto R
	}
	P = 16847232
S:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aN
	C = o + 16
	h = o
	goto D
R:
	P = 16846517
	goto S
E:
	m.StepsLeft = b - 1
	Fn6197(m, c, 16975634, C)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = 0
		goto a
	}
	goto F
G:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bx = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(h))) = bw
	goto H
I:
	m.StepsLeft = b - 1
	Fn6197(m, c, 16904426, h)
	a = m.M
	b = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		p = R
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn6197(m, c, 16992742, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = 2
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn881(m, n, B, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		p = 3
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn6197(m, c, 16975602, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		p = 4
		goto a
	}
	goto P
Q:
	m.G0 = h + 32
	goto g
t:
	m.StepsLeft = b - 1
	Fn6197(m, e, 17012650, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		G = 2
		goto d
	}
	goto f
u:
	switch k - 259 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	if k != 325 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = m.G0
	D = bh - 16
	m.G0 = D
	if w == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, _consts[12]))
	if bi != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn9842(m, w)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = D + 16
b:
	m.G0 = l + 16
	goto v
U:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < 2 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v+20)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if !(5 <= uint32(bg)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, v)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < 2 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u+20)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if !(5 <= uint32(be)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	if T == 0 {
		goto W
	}
	q = T
X:
	if q == 0 {
		x = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[14]))
	if bk != 0 {
		x = q
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q+328)))
	m.StepsLeft = b - 1
	Fn4531(m, bl, w)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	bm = Fn4441(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, bm, w)
	a = m.M
	b = m.StepsLeft
	goto e
W:
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	F = 0
	if E == F {
		x = F
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+28)))
	if U == 0 {
		x = F
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U+12)))
	q = bj
	goto X
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, t, h, G, H int32
	var I, aj, ak, al, am, an, ao, ap, i, aq, ar, J, as, e, j, k int32
	var at, K, u, au, av, aw, ax, ay, l, az, aA, aB, aC, n, v, w int32
	var x, aD, aE, aF, aG, aH, aI, aJ, aK, L, N, aL, aM, O, aN, aO int32
	var aP, aQ, aR, aS, aT, o, aU, aV, aW, P, aX, c, aY, p, aZ, a0 int32
	var Q, R, S, y, a1, a2, T, a3, U, z, a4, q, a5, a6, V, f int32
	var r, a7, W, A, a8, X, Y, B, a9, ba, bb, C, D, E, F, bc int32
	var bd, be, bf, bg, bh, g, bi, bj, bk int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	t = l0
	h = l1
	G = l2
	H = s
	I = s
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = s
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	e = G
	j = H
	k = I
k:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(i == K) != 0 {
		goto l
	}
	c = h
m:
	aY = m.G1
	if aY != 0 {
		goto n
	}
	p = base.B2i32(c == 2)
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	y = j
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	U = y
s:
	z = U
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	q = z
b:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	B = q
w:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = ae
	h = ai
	G = af
	H = ag
	I = ah
	goto g
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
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
	i = ap
	goto i
j:
	ar = m.G0
	J = ar - 16
	m.G0 = J
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	e = J
	j = 0
	k = as
	goto k
l:
	u = 0
	au = m.G1
	if au == 2 {
		goto A
	}
	n = h
	v = k
	w = u
	x = u
B:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto C
	}
	L = u
D:
	if base.B2i32(aD == 0)|base.B2i32(L == 0) != 0 {
		goto E
	}
	O = n
F:
	aN = m.G1
	if aN == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G1
	if aX == 1 {
		C = h
		D = j
		E = k
		F = 0
		goto c
	}
	c = P
	goto m
A:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = az
	v = aA
	w = aB
	x = aC
	goto B
H:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	P = 0
	goto d
C:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	L = aK
	goto D
E:
	N = 0
	m.StepsLeft = b - 1
	aL = Fn8642(m, n, v, w, x, N)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto H
	}
	O = aL
	goto F
G:
	P = O
	goto d
n:
	p = k
	goto o
p:
	if p != 0 {
		z = j
		goto t
	}
	a0 = base.B2i32(c == 0)
	if c == 0 {
		q = a0
		goto b
	}
	Q = c & 3
	if Q != 0 {
		q = Q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = base.B2i32(R&31 != 5)
	if R&31 != 5 {
		q = S
		goto b
	}
	y = S
	goto q
r:
	m.StepsLeft = b - 1
	a2 = Fn6195(m, t, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	a3 = m.G1
	if a3 == T {
		C = c
		D = y
		E = p
		F = T
		goto c
	}
	U = a2
	goto s
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return z
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[16]))
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	f = c + 4
a:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto I
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if a7&8220 != 0 {
		goto J
	}
	X = r
K:
	Y = X
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	B = a6
	goto w
e:
	switch c {
	case 0:
		f = 18723716
		goto a
	default:
	case 2:
		goto M
	case 6:
		goto N
	}
	if c&1 != 0 {
		goto O
	}
	V = 18725212
P:
	f = V
	goto a
N:
	f = 18723712
	goto a
M:
	f = 18723708
	goto a
O:
	V = 18723644
	goto P
I:
	Y = 0
	goto L
J:
	W = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(W+20)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if a8&8220 != 0 {
		W = A
		goto Q
	}
	X = A
	goto K
x:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16964263, e)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		C = c
		D = B
		E = p
		F = 2
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aq, ar, as, at, au, h, av, aw, ax, ay, c, i, A, P, az int32
	var aA, aB, aC, aD, aE, aF, f, aG, j, aH, aI, aJ, Q, B, R, aK int32
	var aL, d, S, aM, aN, T, C, aO, aP, aQ, aR, aS, U, aT, aU, e int32
	var V, aV, aW, aX, aY, aZ, a0, a1, D, a2, W, k, X, a3, l, a4 int32
	var Y, a5, a6, Z, a7, n, aa, a8, a9, E, ba, bb, ab, bc, bd, ac int32
	var ad, ae, be, bf, bg, bh, bi, bj, af, bk, bl, bm, bn, bo, F, G int32
	var bp, o, bq, br, g, bs, p, H, bt, I, bu, bv, ag, ah, bw, bx int32
	var q, by, J, bz, bA, bB, bC, bD, r, bE, bF, bG, bH, K, L, ai int32
	var aj, bI, bJ, bK, bL, bM, bN, bO, ak, bP, bQ, s, bR, t, N, O int32
	var bS, al, am, bT, bU, an, bV, bW, bX, bY, bZ, b0, b1, u, b2, b3 int32
	var b4, ao, b5, ap, b6, v, w, x, b7, b8, b9, ca, cb, cc, y, cd int32
	var ce, cf int32
	_ = bb
	z = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	c = l0
	i = l1
	A = l2
	P = z
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	f = z
i:
	aG = m.G1
	if aG != 0 {
		goto j
	}
	j = base.B2i32(c <= 0)
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	d = j
	S = z
m:
	aM = m.G1
	if S&base.B2i32(aM == 0) != 0 {
		g = c
		goto c
	}
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	G = c
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	g = G
c:
	bs = m.G1
	if base.B2i32(bs == 0)&base.B2i32(g == 1) != 0 {
		ag = g
		ah = d
		goto u
	}
	p = g
	H = d
v:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	ag = p
	ah = H
u:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	q = ag
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	ap = q
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = av
	i = aw
	A = ax
	P = ay
	goto g
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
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
	f = aF
	goto i
j:
	j = P
	goto k
l:
	if j != 0 {
		p = c
		H = j
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c<<2+i-4)))
	aJ = m.G0
	Q = 16
	B = aJ - Q
	m.G0 = B
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aK = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aL = Fn8580(m, aK)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + Q
	d = aI
	S = base.B2i32(aL == 0)
	goto m
n:
	C = 0
	aO = m.G1
	if aO == 2 {
		goto E
	}
	e = d
	V = C
F:
	aV = m.G1
	if aV == 2 {
		goto G
	}
	D = C
H:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	k = V
	X = C
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	l = k
L:
	a4 = m.G1
	Y = 0
	if base.B2i32(a4 == Y)|base.B2i32(D == Y) != 0 {
		goto M
	}
	Z = e
N:
	a7 = m.G1
	if a7 == 0 {
		goto b
	}
	n = Z
	aa = l
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	E = aa
Q:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(D == 1) != 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bn = m.G1
	if bn == 1 {
		v = c
		w = d
		x = 0
		goto a
	}
	goto o
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e = aT
	V = aU
	goto F
d:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ae
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	goto b
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	D = a1
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	k = W
	X = W & 32768
	goto J
K:
	if X != 0 {
		n = e
		aa = k
		goto O
	}
	l = int32(uint32(k)>>16) & 15
	goto L
M:
	m.StepsLeft = b - 1
	a5 = Fn4738(m, e, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ac = e
		ad = l
		ae = 0
		goto d
	}
	Z = a5
	goto N
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	E = a9
	goto Q
R:
	m.StepsLeft = b - 1
	bb = Fn4738(m, n, E)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		ac = n
		ad = E
		ae = ab
		goto d
	}
	goto S
p:
	F = c - 1
	if F != 0 {
		g = F
		goto c
	}
	G = F
	goto q
r:
	o = 1
	m.StepsLeft = b - 1
	Fn8594(m, 0, o, o)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == o {
		v = G
		w = d
		x = o
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	I = 1
	m.StepsLeft = b - 1
	Fn8594(m, p, I, I)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == I {
		v = p
		w = H
		x = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	q = bx
	goto A
B:
	J = 0
	bz = m.G1
	if bz == 2 {
		goto T
	}
	K = A
	L = q
	ai = J
	aj = J
U:
	bI = m.G1
	if bI == 2 {
		goto V
	}
	ak = J
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	t = L
	N = ai
	O = aj
Y:
	bS = m.G1
	al = 0
	if base.B2i32(bS == al)|base.B2i32(ak == al) != 0 {
		goto Z
	}
	an = t
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		v = q
		w = ah
		x = 3
		goto a
	}
	ap = ao
	goto C
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = bE
	L = bF
	ai = bH
	aj = bG
	goto U
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	ao = 0
	goto e
V:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto W
X:
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	bR = *(*int32)(unsafe.Add(a, _consts[17]))
	t = bR
	N = s + 12
	O = s
	goto Y
Z:
	am = 1
	m.StepsLeft = b - 1
	bT = Fn8705(m, K, t, am, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == am {
		goto ac
	}
	an = bT
	goto aa
ab:
	m.G0 = O + 16
	ao = an
	goto e
D:
	m.StepsLeft = b
	return ap
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, j, ax, ay, az, aA, aB, o, p, B, Q int32
	var q, aC, aD, aE, aF, aG, aH, aI, r, aJ, aK, C, g, aL, R, s int32
	var aM, aN, aO, aP, aQ, t, aR, aS, aT, aU, c, h, k, S, aV, aW int32
	var aX, aY, aZ, a0, a1, D, a2, i, a3, a4, T, U, V, u, v, a5 int32
	var E, W, a6, X, a7, a8, a9, Y, ba, Z, w, x, bb, bc, F, bd int32
	var aa, be, bf, ab, ac, ad, ae, bg, bh, bi, bj, bk, bl, y, bm, bn int32
	var bo, af, bp, d, bq, z, br, G, bs, bt, bu, bv, bw, ag, bx, by int32
	var A, ah, bz, bA, bB, bC, bD, bE, bF, ai, bG, aj, e, ak, bH, bI int32
	var bJ, al, bK, bL, H, bM, am, bN, bO, bP, bQ, bR, bS, bT, an, bU int32
	var bV, bW, ao, ap, bX, aq, bY, I, f, J, bZ, b0, b1, b2, b3, ar int32
	var K, b4, b5, L, N, O, P, b6, b7, b8, b9, ca, cb, l, cc, cd int32
	var ce int32
	n = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	o = l0
	p = l1
	B = n
	Q = n
	q = n
i:
	aC = m.G1
	if aC == 2 {
		goto j
	}
	r = n
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	g = Q
m:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(r == R) != 0 {
		goto n
	}
	d = p
o:
	bq = m.G1
	if bq != 0 {
		goto p
	}
	z = g + 12
q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	aq = z
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	f = aq
	J = q
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
w:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	ar = f
A:
	K = ar
c:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = ax
	p = aB
	B = ay
	Q = az
	q = aA
	goto i
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = P
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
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
	r = aI
	goto k
l:
	aK = m.G0
	C = aK - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	g = C
	goto m
n:
	s = 0
	aM = m.G1
	if aM == 2 {
		goto C
	}
	c = o
	h = 17316044
	k = s
	S = s
D:
	aV = m.G1
	if aV == 2 {
		goto E
	}
	D = s
F:
	a2 = m.G1
	if a2 != 0 {
		goto G
	}
	i = base.B2i32(c == 0)
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
	V = s
	u = k
	v = i
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
L:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(D == X) != 0 {
		goto M
	}
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	w = u
	x = v
b:
	bb = m.G1
	if bb == 0 {
		goto R
	}
	F = h
S:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(D == 1) != 0 {
		goto T
	}
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		L = p
		N = B
		O = q
		P = 0
		goto a
	}
	d = af
	goto o
C:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = aR
	h = aS
	k = aU
	S = aT
	goto D
e:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ac
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	af = 0
	goto d
E:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	D = a1
	goto F
G:
	i = S
	goto H
I:
	if i != 0 {
		w = k
		x = i
		goto b
	}
	if c&3 != 0 {
		w = k
		x = i
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 != 12 {
		w = k
		x = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	V = U
	u = T
	v = U
	goto J
K:
	E = V
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == E {
		goto P
	}
	W = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if W != 0 {
		E = W
		goto W
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4012(m, v, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		ab = h
		ac = u
		ad = v
		ae = 0
		goto e
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Y = c + 20
	if u&1 != 0 {
		goto X
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ba
Y:
	af = Z
	goto d
X:
	Z = Y
	goto Y
R:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	F = bc
	goto S
T:
	m.StepsLeft = b - 1
	Fn4013(m, c, F)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		ab = F
		ac = w
		ad = x
		ae = aa
		goto e
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	z = B
	goto q
r:
	G = 0
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	A = z
	ah = G
aa:
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	ai = G
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
	e = ah
	ak = G
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
ag:
	bJ = m.G1
	al = 0
	if base.B2i32(bJ == al)|base.B2i32(ai == al) != 0 {
		goto ah
	}
	H = e
ai:
	bM = m.G1
	if bM == 0 {
		goto aj
	}
ak:
	am = H
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	bX = m.G1
	if bX == ap {
		L = d
		N = z
		O = q
		P = ap
		goto a
	}
	aq = ao
	goto s
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	by = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	A = bx
	ah = by
	goto aa
an:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = A
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = e
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	ao = 0
	goto f
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ai = bF
	goto ac
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	e = aj
	ak = base.B2i32(aj == 0)
	goto ae
af:
	if ak != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI&31 == 5 {
		am = e
		goto al
	}
g:
	goto ag
ah:
	m.StepsLeft = b - 1
	bK = Fn6087(m, e, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto an
	}
	H = bK
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(A))) = H
	goto ak
am:
	ao = am
	goto f
t:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	f = I
	J = base.B2i32(I == 0)
	goto u
v:
	if J != 0 {
		K = f
		goto c
	}
	if f&3 != 0 {
		K = f
		goto c
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4460(m, o, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		L = d
		N = f
		O = J
		P = 2
		goto a
	}
	goto y
z:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = b3
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 & -2
	m.G0 = g + 16
	m.StepsLeft = b
	return K
}
func Fn1086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP, i, o, I, aa, aQ int32
	var aR, aS, aT, aU, aV, aW, j, aX, aY, J, k, aZ, ab, p, a0, a1 int32
	var a2, a3, a4, q, a5, a6, a7, a8, d, f, l, ac, a9, ba, bb, bc int32
	var bd, be, bf, K, bg, g, bh, bi, ad, ae, af, r, s, bj, L, ag int32
	var bk, ah, bl, bm, bn, ai, bo, aj, t, u, bp, bq, N, br, ak, bs int32
	var bt, al, am, an, ao, bu, bv, bw, bx, by, bz, v, bA, bB, bC, ap int32
	var bD, h, bE, bF, w, bG, bH, x, bI, aq, bJ, bK, y, bL, z, bM int32
	var O, bN, bO, bP, bQ, bR, ar, bS, bT, A, as, bU, bV, bW, bX, bY int32
	var bZ, b0, at, b1, au, e, av, b2, b3, b4, aw, b5, b6, P, b7, ax int32
	var b8, b9, ca, cb, cc, cd, ce, ay, cf, cg, ch, az, ci, aA, cj, ck int32
	var cl, Q, R, cm, S, cn, co, cp, cq, cr, T, cs, ct, cu, U, c int32
	var aB, cv, cw, cx, cy, cz, cA, cB, V, cC, cD, W, aC, B, cE, cF int32
	var cG, aD, cH, cI, X, cJ, Y, cK, cL, aE, cM, cN, aF, aG, cO, cP int32
	var cQ, cR, cS, cT, Z, cU, cV, cW, cX, cY, C, D, E, F, cZ, c0 int32
	var c1, c2, c3, c4, G, c5, c6, c7 int32
	_ = cL
	H = 0
	aH = m.G1
	if aH == 2 {
		goto j
	}
	i = l0
	o = l1
	I = H
	aa = H
k:
	aQ = m.G1
	if aQ == 2 {
		goto l
	}
	j = H
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	k = aa
o:
	aZ = m.G1
	ab = 0
	if base.B2i32(aZ == ab)|base.B2i32(j == ab) != 0 {
		goto p
	}
	h = o
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	w = I
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	x = i
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	y = x
y:
	bL = m.G1
	if bL != 0 {
		goto z
	}
	z = k + 12
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aA = z
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	Q = h
	R = aA
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = aM
	o = aP
	I = aN
	aa = aO
	goto k
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = F
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	m.StepsLeft = b
	return 0
l:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	j = aW
	goto m
n:
	aY = m.G0
	J = aY - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	k = J
	goto o
p:
	p = 0
	a0 = m.G1
	if a0 == 2 {
		goto I
	}
	d = i
	f = 17316044
	l = p
	ac = p
J:
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	K = p
L:
	bg = m.G1
	if bg != 0 {
		goto M
	}
	g = base.B2i32(d == 0)
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	af = p
	r = l
	s = g
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
R:
	bk = m.G1
	ah = 0
	if base.B2i32(bk == ah)|base.B2i32(K == ah) != 0 {
		goto S
	}
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	t = r
	u = s
b:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	N = f
Y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(K == 1) != 0 {
		goto Z
	}
aa:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		C = i
		D = o
		E = I
		F = 0
		goto a
	}
	h = ap
	goto q
I:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = a5
	f = a6
	l = a8
	ac = a7
	goto J
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ap = 0
	goto c
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	K = bf
	goto L
M:
	g = ac
	goto N
O:
	if g != 0 {
		t = l
		u = g
		goto b
	}
	if d&3 != 0 {
		t = l
		u = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi&31 != 12 {
		t = l
		u = g
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ae = ad & -2
	af = ae
	r = ad
	s = ae
	goto P
Q:
	L = af
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == L {
		goto V
	}
	ag = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ag != 0 {
		L = ag
		goto ac
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4012(m, s, f)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		al = f
		am = r
		an = s
		ao = 0
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ai = d + 20
	if r&1 != 0 {
		goto ad
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bo
ae:
	ap = aj
	goto c
ad:
	aj = ai
	goto ae
X:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	N = bq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4013(m, d, N)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bs = m.G1
	if bs == ak {
		al = N
		am = t
		an = u
		ao = ak
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = base.B2i32(bF != 2)
	goto s
t:
	if w != 0 {
		y = i
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, _consts[18]))
	x = bH
	goto u
v:
	m.StepsLeft = b - 1
	Fn3986(m, x, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bJ = m.G1
	if bJ == aq {
		C = x
		D = h
		E = w
		F = aq
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	z = w
	goto A
B:
	O = 0
	bN = m.G1
	if bN == 2 {
		goto af
	}
	A = z
	as = O
ag:
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	at = O
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	e = as
	av = O
ak:
	b2 = m.G1
	if b2 == 0 {
		goto al
	}
am:
	b4 = m.G1
	aw = 0
	if base.B2i32(b4 == aw)|base.B2i32(at == aw) != 0 {
		goto an
	}
	P = e
ao:
	b7 = m.G1
	if b7 == 0 {
		goto ap
	}
aq:
	ax = P
ar:
	b8 = m.G1
	if b8 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G1
	if ci == 1 {
		C = y
		D = h
		E = z
		F = 2
		goto a
	}
	aA = az
	goto C
af:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	A = bS
	as = bT
	goto ag
at:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = A
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = e
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	az = 0
	goto e
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto ai
aj:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	e = au
	av = base.B2i32(au == 0)
	goto ak
al:
	if av != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3&31 == 5 {
		ax = e
		goto ar
	}
f:
	goto am
an:
	m.StepsLeft = b - 1
	b5 = Fn6087(m, e, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto at
	}
	P = b5
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	goto aq
as:
	az = ax
	goto e
D:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = cl
	R = ck
	goto E
F:
	S = 0
	cn = m.G1
	if cn == 2 {
		goto au
	}
	U = Q
	c = R
	aB = S
av:
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	V = S
ax:
	cC = m.G1
	if cC == 0 {
		goto ay
	}
	aC = S
	B = aB
az:
	cE = m.G1
	if cE == 0 {
		goto aA
	}
aB:
	cG = m.G1
	aD = 0
	if base.B2i32(cG == aD)|base.B2i32(V == aD) != 0 {
		goto aC
	}
	X = c
aD:
	cJ = m.G1
	if cJ == 0 {
		goto aE
	}
aF:
	Y = X
aG:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(V == 1) != 0 {
		goto aH
	}
aI:
	cN = m.G1
	if cN == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		C = y
		D = Q
		E = R
		F = 3
		goto a
	}
	goto G
au:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = cs
	c = ct
	aB = cu
	goto av
h:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aG
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = U
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = B
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	goto g
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	V = cB
	goto ax
ay:
	cD = m.G0
	W = cD - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = c
	aC = base.B2i32(c == 0)
	B = W
	goto az
aA:
	if aC != 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if cF&31 == 5 {
		Y = c
		goto aG
	}
i:
	goto aB
aC:
	m.StepsLeft = b - 1
	cH = Fn6087(m, c, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aF = c
		aG = 0
		goto h
	}
	X = cH
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = X
	goto aF
aH:
	m.StepsLeft = b - 1
	cL = Fn7626(m, U, Y)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cM = m.G1
	if cM == aE {
		aF = Y
		aG = aE
		goto h
	}
	goto aI
aJ:
	m.G0 = B + 16
	goto g
H:
	m.G0 = k + 16
	m.StepsLeft = b
	return y
}
func Fn1158(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ei, ej, ek, el, em, en, eo, c, ep, cI, D, eq, er, es, et, eu int32
	var E, ev, ew, ex, ey, ez, r, cJ, cK, cL, cM, eA, eB, eC, eD, eE int32
	var eF, eG, ao, eH, eI, cN, eJ, eK, eL, ap, e, aq, ar, eM, as, eN int32
	var cO, eO, bm, eP, eQ, cP, eR, bn, eS, bo, eT, eU, eV, bp, cQ, eW int32
	var eX, eY, bq, br, bs, eZ, e0, e1, e2, e3, e4, F, e5, e6, e7, e8 int32
	var e9, G, fa, fb, fc, fd, fe, H, ff, fg, fh, fi, fj, s, cR, cS int32
	var cT, cU, fk, fl, fm, fn, fo, fp, fq, at, fr, fs, cV, ft, fu, fv int32
	var au, f, av, aw, fw, ax, fx, cW, fy, bt, fz, fA, cX, fB, bu, fC int32
	var bv, fD, fE, fF, bw, cY, fG, fH, fI, bx, by, bz, fJ, fK, fL, fM int32
	var fN, fO, I, fP, fQ, fR, cZ, fS, fT, J, fU, fV, fW, fX, fY, K int32
	var fZ, f0, f1, f2, f3, t, c0, c1, c2, c3, f4, f5, f6, f7, f8, f9 int32
	var ga, ay, gb, gc, c4, gd, ge, gf, az, g, aA, aB, gg, aC, gh, c5 int32
	var gi, bA, gj, gk, c6, gl, bB, gm, bC, gn, gp, gq, bD, c7, gr, gs int32
	var gt, bE, bF, bG, gu, gv, gw, gx, gy, gz, L, gA, gB, gC, gD, gE int32
	var N, gF, gG, gH, gI, gJ, O, gK, gL, gM, gN, gO, u, c8, c9, da int32
	var db, gP, gQ, gR, gS, gT, gU, gV, aD, gW, gX, dc, gY, gZ, g0, aE int32
	var h, aF, aG, g1, aH, g2, dd, g3, bH, g4, g5, de, g6, bI, g7, bJ int32
	var g8, g9, ha, bK, df, hb, hc, hd, bL, bM, bN, he, hf, hg, hh, hi int32
	var hj, P, hk, hl, hm, hn, ho, Q, hp, hq, hr, hs, ht, R, hu, hv int32
	var hw, hx, hy, v, dg, dh, di, dj, hz, hA, hB, hC, hD, hE, hF, aI int32
	var hG, hH, dk, hI, hJ, hK, aJ, i, aK, aL, hL, aM, hM, dl, hN, bO int32
	var hO, hP, dm, hQ, bP, hR, bQ, hS, hT, hU, bR, dn, hV, hW, hX, bS int32
	var bT, bU, hY, hZ, h0, h1, h2, h3, S, h4, h5, h6, h7, h8, T, h9 int32
	var ia, ib, ic, id, U, ie, ig, ih, ii, ij, w, do, dp, dq, dr, ik int32
	var il, im, in, io, ip, iq, aN, ir, is, ds, it, iu, iv, aO, j, aP int32
	var aQ, iw, aR, ix, dt, iy, bV, iz, iA, du, iB, bW, iC, bX, iD, iE int32
	var iF, bY, dv, iG, iH, iI, bZ, b0, b1, iJ, iK, iL, iM, iN, iO, V int32
	var iP, iQ, iR, iS, iT, W, iU, iV, iW, iX, iY, X, iZ, i0, i1, i2 int32
	var i3, x, dw, dx, dy, dz, i4, i5, i6, i7, i8, i9, ja, aS, jb, jc int32
	var dA, jd, je, jf, aT, k, aU, aV, jg, aW, jh, dB, ji, b2, jj, jk int32
	var dC, jl, b3, jm, b4, jn, jo, jp, b5, dD, jq, jr, js, b6, b7, b8 int32
	var jt, ju, jv, jw, jx, jy, Y, jz, jA, jB, jC, jD, Z, jE, jF, jG int32
	var jH, jI, aa, jJ, jK, jL, jM, jN, y, dE, dF, dG, dH, jO, jP, jQ int32
	var jR, jS, jT, jU, aX, jV, jW, dI, jX, jY, jZ, aY, l, aZ, a0, j0 int32
	var a1, j1, dJ, j2, b9, j3, j4, dK, j5, ca, j6, cb, j7, j8, j9, cc int32
	var dL, ka, kb, kc, cd, ce, cf, kd, ke, kf, kg, kh, ki, ab, kj, kk int32
	var kl, km, kn, ac, ko, kp, kq, kr, ks, ad, kt, ku, kv, kw, kx, z int32
	var dM, dN, dO, dP, ky, kz, kA, kB, kC, kD, kE, a2, kF, kG, dQ, kH int32
	var kI, kJ, a3, n, a4, a5, kK, a6, kL, dR, kM, cg, kN, kO, dS, kP int32
	var ch, kQ, ci, kR, kS, kT, cj, dT, kU, kV, kW, ck, cl, cm, kX, kY int32
	var kZ, k0, k1, k2, ae, k3, k4, k5, k6, k7, af, k8, k9, la, lb, lc int32
	var ag, ld, le, lf, lg, lh, A, dU, dV, dW, dX, li, lj, lk, ll, lm int32
	var ln, lo, a7, lp, lq, dY, lr, ls, lt, a8, o, a9, ba, lu, bb, lv int32
	var dZ, lw, cn, lx, ly, d0, lz, co, lA, cp, lB, lC, lD, cq, d1, lE int32
	var lF, lG, cr, cs, ct, lH, lI, lJ, lK, lL, lM, ah, lN, lO, lP, lQ int32
	var lR, ai, lS, lT, lU, lV, lW, aj, lX, lY, lZ, l0, l1, B, d2, d3 int32
	var d4, d5, l2, l3, l4, l5, l6, l7, l8, bc, l9, ma, d6, mb, mc, md int32
	var bd, p, be, bf, me, bg, mf, d7, mg, cu, mh, mi, d8, mj, cv, mk int32
	var cw, ml, mm, mn, cx, d9, mo, mp, mq, cy, cz, cA, mr, ms, mt, mu int32
	var mv, mw, ak, mx, my, mz, mA, mB, al, mC, mD, mE, mF, mG, am, mH int32
	var mI, mJ, mK, mL, C, ea, eb, ec, ed, mM, mN, mO, mP, mQ, mR, mS int32
	var bh, mT, mU, ee, mV, mW, mX, bi, q, bj, bk, mY, bl, mZ, ef, m0 int32
	var cB, m1, m2, eg, m3, cC, m4, cD, m5, m6, m7, cE, eh, m8, m9, na int32
	var cF, cG, cH, nb, nc, nd, ne, nf, ng, an, nh, ni, nj, nk, d, nl int32
	var nm, nn, no, np int32
	ei = m.G1
	if ei == 2 {
		goto z
	}
	c = 0
A:
	ep = m.G1
	cI = 0
	if base.B2i32(ep == cI)|base.B2i32(c == cI) != 0 {
		goto B
	}
C:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(c == 1) != 0 {
		goto D
	}
E:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(c == 2) != 0 {
		goto F
	}
G:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
I:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 5) != 0 {
		goto L
	}
M:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(c == 6) != 0 {
		goto N
	}
O:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 7) != 0 {
		goto P
	}
Q:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(c == 8) != 0 {
		goto R
	}
S:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(c == 9) != 0 {
		goto T
	}
U:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(c == 10) != 0 {
		goto V
	}
W:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(c == 11) != 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
a:
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = d
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 4
	m.StepsLeft = b
	return
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	c = eo
	goto A
B:
	D = 0
	eq = m.G1
	if eq == 2 {
		goto Z
	}
	r = 17905288
	cJ = D
	cK = D
	cL = D
	cM = D
aa:
	eA = m.G1
	if eA == 2 {
		goto ab
	}
	ao = D
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	ap = cJ
	e = cK
	aq = cL
	ar = cM
ae:
	eM = m.G1
	if eM == 0 {
		goto af
	}
	as = ap
ag:
	eN = m.G1
	cO = 0
	if base.B2i32(eN == cO)|base.B2i32(ao == cO) != 0 {
		goto ah
	}
ai:
	bm = as
aj:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ao == 1) != 0 {
		goto ak
	}
	bn = bm
al:
	eS = m.G1
	if eS == 0 {
		goto am
	}
	bp = r
	cQ = bn
an:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(ao == 2) != 0 {
		goto ao
	}
ap:
	eY = m.G1
	if eY == 0 {
		goto aq
	}
n:
	e8 = m.G1
	if e8 == 1 {
		d = 0
		goto a
	}
	goto C
Z:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 20
	eu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	ew = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(E)+4))
	r = ev
	cJ = ez
	cK = ew
	cL = ex
	cM = ey
	goto aa
b:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bs
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ar
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	goto n
ab:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ao = eG
	goto ac
ad:
	eI = m.G0
	cN = eI - 16
	m.G0 = cN
	eJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	eL = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = eL
	e = cN
	aq = eJ
	ar = eK
	goto ae
af:
	if ap != 0 {
		bm = ap
		goto aj
	}
	as = e + 12
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn9078(m, as)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bq = r
		br = as
		bs = 0
		goto b
	}
	goto ai
ak:
	m.StepsLeft = b - 1
	eQ = Fn8325(m, ar, aq)
	a = m.M
	b = m.StepsLeft
	cP = 1
	eR = m.G1
	if eR == cP {
		bq = r
		br = bm
		bs = cP
		goto b
	}
	bn = eQ
	goto al
am:
	bo = bn + 12
	eT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if eT != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = ar
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
		eV = *(*int32)(unsafe.Add(a, _consts[18]))
		bp = eV
		cQ = bo
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = r
	eU = *(*int32)(unsafe.Add(a, _consts[11]))
	if eU == 0 {
		goto ar
	}
as:
	m.G0 = e + 16
	goto n
ar:
	m.StepsLeft = b - 1
	Fn9081(m, e+12)
	a = m.M
	b = m.StepsLeft
	goto as
ao:
	m.StepsLeft = b - 1
	Fn3986(m, bp, 16899389, e)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		bq = bp
		br = cQ
		bs = 2
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	G = 0
	fa = m.G1
	if fa == 2 {
		goto at
	}
	s = 17905380
	cR = G
	cS = G
	cT = G
	cU = G
au:
	fk = m.G1
	if fk == 2 {
		goto av
	}
	at = G
aw:
	fr = m.G1
	if fr == 0 {
		goto ax
	}
	au = cR
	f = cS
	av = cT
	aw = cU
ay:
	fw = m.G1
	if fw == 0 {
		goto az
	}
	ax = au
aA:
	fx = m.G1
	cW = 0
	if base.B2i32(fx == cW)|base.B2i32(at == cW) != 0 {
		goto aB
	}
aC:
	bt = ax
aD:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(at == 1) != 0 {
		goto aE
	}
	bu = bt
aF:
	fC = m.G1
	if fC == 0 {
		goto aG
	}
	bw = s
	cY = bu
aH:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(at == 2) != 0 {
		goto aI
	}
aJ:
	fI = m.G1
	if fI == 0 {
		goto aK
	}
o:
	cZ = 1
	fS = m.G1
	if fS == cZ {
		d = cZ
		goto a
	}
	goto E
at:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 20
	fe = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	fg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = ff
	cR = fj
	cS = fg
	cT = fh
	cU = fi
	goto au
c:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = bz
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aw
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto o
av:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	at = fq
	goto aw
ax:
	fs = m.G0
	cV = fs - 16
	m.G0 = cV
	ft = *(*int32)(unsafe.Add(a, uint32(s+4)))
	fu = *(*int32)(unsafe.Add(a, uint32(s)))
	fv = *(*int32)(unsafe.Add(a, _consts[11]))
	au = fv
	f = cV
	av = ft
	aw = fu
	goto ay
az:
	if au != 0 {
		bt = au
		goto aD
	}
	ax = f + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn9078(m, ax)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bx = s
		by = ax
		bz = 0
		goto c
	}
	goto aC
aE:
	m.StepsLeft = b - 1
	fA = Fn8325(m, aw, av)
	a = m.M
	b = m.StepsLeft
	cX = 1
	fB = m.G1
	if fB == cX {
		bx = s
		by = bt
		bz = cX
		goto c
	}
	bu = fA
	goto aF
aG:
	bv = bu + 12
	fD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fD != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = aw
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
		fF = *(*int32)(unsafe.Add(a, _consts[18]))
		bw = fF
		cY = bv
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = s
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	if fE == 0 {
		goto aL
	}
aM:
	m.G0 = f + 16
	goto o
aL:
	m.StepsLeft = b - 1
	Fn9081(m, f+12)
	a = m.M
	b = m.StepsLeft
	goto aM
aI:
	m.StepsLeft = b - 1
	Fn3986(m, bw, 16899389, f)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		bx = bw
		by = cY
		bz = 2
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	J = 0
	fU = m.G1
	if fU == 2 {
		goto aN
	}
	t = 17905472
	c0 = J
	c1 = J
	c2 = J
	c3 = J
aO:
	f4 = m.G1
	if f4 == 2 {
		goto aP
	}
	ay = J
aQ:
	gb = m.G1
	if gb == 0 {
		goto aR
	}
	az = c0
	g = c1
	aA = c2
	aB = c3
aS:
	gg = m.G1
	if gg == 0 {
		goto aT
	}
	aC = az
aU:
	gh = m.G1
	c5 = 0
	if base.B2i32(gh == c5)|base.B2i32(ay == c5) != 0 {
		goto aV
	}
aW:
	bA = aC
aX:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ay == 1) != 0 {
		goto aY
	}
	bB = bA
aZ:
	gm = m.G1
	if gm == 0 {
		goto a0
	}
	bD = t
	c7 = bB
a1:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(ay == 2) != 0 {
		goto a2
	}
a3:
	gt = m.G1
	if gt == 0 {
		goto a4
	}
p:
	gD = m.G1
	if gD == 1 {
		d = 2
		goto a
	}
	goto G
aN:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	f0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	t = fZ
	c0 = f3
	c1 = f0
	c2 = f1
	c3 = f2
	goto aO
d:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bG
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aB
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 20
	goto p
aP:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	ay = ga
	goto aQ
aR:
	gc = m.G0
	c4 = gc - 16
	m.G0 = c4
	gd = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	gf = *(*int32)(unsafe.Add(a, _consts[11]))
	az = gf
	g = c4
	aA = gd
	aB = ge
	goto aS
aT:
	if az != 0 {
		bA = az
		goto aX
	}
	aC = g + 12
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn9078(m, aC)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bE = t
		bF = aC
		bG = 0
		goto d
	}
	goto aW
aY:
	m.StepsLeft = b - 1
	gk = Fn8325(m, aB, aA)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gl = m.G1
	if gl == c6 {
		bE = t
		bF = bA
		bG = c6
		goto d
	}
	bB = gk
	goto aZ
a0:
	bC = bB + 12
	gn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gn != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = aB
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
		gq = *(*int32)(unsafe.Add(a, _consts[18]))
		bD = gq
		c7 = bC
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = t
	gp = *(*int32)(unsafe.Add(a, _consts[11]))
	if gp == 0 {
		goto a5
	}
a6:
	m.G0 = g + 16
	goto p
a5:
	m.StepsLeft = b - 1
	Fn9081(m, g+12)
	a = m.M
	b = m.StepsLeft
	goto a6
a2:
	m.StepsLeft = b - 1
	Fn3986(m, bD, 16899389, g)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		bE = bD
		bF = c7
		bG = 2
		goto d
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	N = 0
	gF = m.G1
	if gF == 2 {
		goto a7
	}
	u = 17905564
	c8 = N
	c9 = N
	da = N
	db = N
a8:
	gP = m.G1
	if gP == 2 {
		goto a9
	}
	aD = N
ba:
	gW = m.G1
	if gW == 0 {
		goto bb
	}
	aE = c8
	h = c9
	aF = da
	aG = db
bc:
	g1 = m.G1
	if g1 == 0 {
		goto bd
	}
	aH = aE
be:
	g2 = m.G1
	dd = 0
	if base.B2i32(g2 == dd)|base.B2i32(aD == dd) != 0 {
		goto bf
	}
bg:
	bH = aH
bh:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(aD == 1) != 0 {
		goto bi
	}
	bI = bH
bj:
	g7 = m.G1
	if g7 == 0 {
		goto bk
	}
	bK = u
	df = bI
bl:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aD == 2) != 0 {
		goto bm
	}
bn:
	hd = m.G1
	if hd == 0 {
		goto bo
	}
q:
	hn = m.G1
	if hn == 1 {
		d = 3
		goto a
	}
	goto I
a7:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 20
	gJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	gL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	u = gK
	c8 = gO
	c9 = gL
	da = gM
	db = gN
	goto a8
e:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bN
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aG
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 20
	goto q
a9:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	aD = gV
	goto ba
bb:
	gX = m.G0
	dc = gX - 16
	m.G0 = dc
	gY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	gZ = *(*int32)(unsafe.Add(a, uint32(u)))
	g0 = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = g0
	h = dc
	aF = gY
	aG = gZ
	goto bc
bd:
	if aE != 0 {
		bH = aE
		goto bh
	}
	aH = h + 12
	goto be
bf:
	m.StepsLeft = b - 1
	Fn9078(m, aH)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		bL = u
		bM = aH
		bN = 0
		goto e
	}
	goto bg
bi:
	m.StepsLeft = b - 1
	g5 = Fn8325(m, aG, aF)
	a = m.M
	b = m.StepsLeft
	de = 1
	g6 = m.G1
	if g6 == de {
		bL = u
		bM = bH
		bN = de
		goto e
	}
	bI = g5
	goto bj
bk:
	bJ = bI + 12
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if g8 != 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = aG
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
		ha = *(*int32)(unsafe.Add(a, _consts[18]))
		bK = ha
		df = bJ
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = u
	g9 = *(*int32)(unsafe.Add(a, _consts[11]))
	if g9 == 0 {
		goto bp
	}
bq:
	m.G0 = h + 16
	goto q
bp:
	m.StepsLeft = b - 1
	Fn9081(m, h+12)
	a = m.M
	b = m.StepsLeft
	goto bq
bm:
	m.StepsLeft = b - 1
	Fn3986(m, bK, 16899389, h)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		bL = bK
		bM = df
		bN = 2
		goto e
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Q = 0
	hp = m.G1
	if hp == 2 {
		goto br
	}
	v = 17905656
	dg = Q
	dh = Q
	di = Q
	dj = Q
bs:
	hz = m.G1
	if hz == 2 {
		goto bt
	}
	aI = Q
bu:
	hG = m.G1
	if hG == 0 {
		goto bv
	}
	aJ = dg
	i = dh
	aK = di
	aL = dj
bw:
	hL = m.G1
	if hL == 0 {
		goto bx
	}
	aM = aJ
by:
	hM = m.G1
	dl = 0
	if base.B2i32(hM == dl)|base.B2i32(aI == dl) != 0 {
		goto bz
	}
bA:
	bO = aM
bB:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(aI == 1) != 0 {
		goto bC
	}
	bP = bO
bD:
	hR = m.G1
	if hR == 0 {
		goto bE
	}
	bR = v
	dn = bP
bF:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(aI == 2) != 0 {
		goto bG
	}
bH:
	hX = m.G1
	if hX == 0 {
		goto bI
	}
r:
	h7 = m.G1
	if h7 == 1 {
		d = 4
		goto a
	}
	goto K
br:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 20
	ht = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(R)))
	hv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(R)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v = hu
	dg = hy
	dh = hv
	di = hw
	dj = hx
	goto bs
f:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bU
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aL
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 20
	goto r
bt:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	aI = hF
	goto bu
bv:
	hH = m.G0
	dk = hH - 16
	m.G0 = dk
	hI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)))
	hK = *(*int32)(unsafe.Add(a, _consts[11]))
	aJ = hK
	i = dk
	aK = hI
	aL = hJ
	goto bw
bx:
	if aJ != 0 {
		bO = aJ
		goto bB
	}
	aM = i + 12
	goto by
bz:
	m.StepsLeft = b - 1
	Fn9078(m, aM)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		bS = v
		bT = aM
		bU = 0
		goto f
	}
	goto bA
bC:
	m.StepsLeft = b - 1
	hP = Fn8325(m, aL, aK)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hQ = m.G1
	if hQ == dm {
		bS = v
		bT = bO
		bU = dm
		goto f
	}
	bP = hP
	goto bD
bE:
	bQ = bP + 12
	hS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hS != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = aL
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = aK
		hU = *(*int32)(unsafe.Add(a, _consts[18]))
		bR = hU
		dn = bQ
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = v
	hT = *(*int32)(unsafe.Add(a, _consts[11]))
	if hT == 0 {
		goto bJ
	}
bK:
	m.G0 = i + 16
	goto r
bJ:
	m.StepsLeft = b - 1
	Fn9081(m, i+12)
	a = m.M
	b = m.StepsLeft
	goto bK
bG:
	m.StepsLeft = b - 1
	Fn3986(m, bR, 16899389, i)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bS = bR
		bT = dn
		bU = 2
		goto f
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	T = 0
	h9 = m.G1
	if h9 == 2 {
		goto bL
	}
	w = 17905748
	do = T
	dp = T
	dq = T
	dr = T
bM:
	ik = m.G1
	if ik == 2 {
		goto bN
	}
	aN = T
bO:
	ir = m.G1
	if ir == 0 {
		goto bP
	}
	aO = do
	j = dp
	aP = dq
	aQ = dr
bQ:
	iw = m.G1
	if iw == 0 {
		goto bR
	}
	aR = aO
bS:
	ix = m.G1
	dt = 0
	if base.B2i32(ix == dt)|base.B2i32(aN == dt) != 0 {
		goto bT
	}
bU:
	bV = aR
bV:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(aN == 1) != 0 {
		goto bW
	}
	bW = bV
bX:
	iC = m.G1
	if iC == 0 {
		goto bY
	}
	bY = w
	dv = bW
bZ:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(aN == 2) != 0 {
		goto b0
	}
b1:
	iI = m.G1
	if iI == 0 {
		goto b2
	}
s:
	iS = m.G1
	if iS == 1 {
		d = 5
		goto a
	}
	goto M
bL:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	ig = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = ie
	do = ij
	dp = ig
	dq = ih
	dr = ii
	goto bM
g:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = b1
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aQ
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	goto s
bN:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	aN = iq
	goto bO
bP:
	is = m.G0
	ds = is - 16
	m.G0 = ds
	it = *(*int32)(unsafe.Add(a, uint32(w+4)))
	iu = *(*int32)(unsafe.Add(a, uint32(w)))
	iv = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = iv
	j = ds
	aP = it
	aQ = iu
	goto bQ
bR:
	if aO != 0 {
		bV = aO
		goto bV
	}
	aR = j + 12
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn9078(m, aR)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		bZ = w
		b0 = aR
		b1 = 0
		goto g
	}
	goto bU
bW:
	m.StepsLeft = b - 1
	iA = Fn8325(m, aQ, aP)
	a = m.M
	b = m.StepsLeft
	du = 1
	iB = m.G1
	if iB == du {
		bZ = w
		b0 = bV
		b1 = du
		goto g
	}
	bW = iA
	goto bX
bY:
	bX = bW + 12
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if iD != 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = aQ
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP
		iF = *(*int32)(unsafe.Add(a, _consts[18]))
		bY = iF
		dv = bX
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = w
	iE = *(*int32)(unsafe.Add(a, _consts[11]))
	if iE == 0 {
		goto b3
	}
b4:
	m.G0 = j + 16
	goto s
b3:
	m.StepsLeft = b - 1
	Fn9081(m, j+12)
	a = m.M
	b = m.StepsLeft
	goto b4
b0:
	m.StepsLeft = b - 1
	Fn3986(m, bY, 16899389, j)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		bZ = bY
		b0 = dv
		b1 = 2
		goto g
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	W = 0
	iU = m.G1
	if iU == 2 {
		goto b5
	}
	x = 17905840
	dw = W
	dx = W
	dy = W
	dz = W
b6:
	i4 = m.G1
	if i4 == 2 {
		goto b7
	}
	aS = W
b8:
	jb = m.G1
	if jb == 0 {
		goto b9
	}
	aT = dw
	k = dx
	aU = dy
	aV = dz
ca:
	jg = m.G1
	if jg == 0 {
		goto cb
	}
	aW = aT
cc:
	jh = m.G1
	dB = 0
	if base.B2i32(jh == dB)|base.B2i32(aS == dB) != 0 {
		goto cd
	}
ce:
	b2 = aW
cf:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(aS == 1) != 0 {
		goto cg
	}
	b3 = b2
ch:
	jm = m.G1
	if jm == 0 {
		goto ci
	}
	b5 = x
	dD = b3
cj:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(aS == 2) != 0 {
		goto ck
	}
cl:
	js = m.G1
	if js == 0 {
		goto cm
	}
t:
	jC = m.G1
	if jC == 1 {
		d = 6
		goto a
	}
	goto O
b5:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 20
	iY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(X)))
	i0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i2 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	x = iZ
	dw = i3
	dx = i0
	dy = i1
	dz = i2
	goto b6
h:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = b8
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = aV
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 20
	goto t
b7:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	aS = ja
	goto b8
b9:
	jc = m.G0
	dA = jc - 16
	m.G0 = dA
	jd = *(*int32)(unsafe.Add(a, uint32(x+4)))
	je = *(*int32)(unsafe.Add(a, uint32(x)))
	jf = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = jf
	k = dA
	aU = jd
	aV = je
	goto ca
cb:
	if aT != 0 {
		b2 = aT
		goto cf
	}
	aW = k + 12
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn9078(m, aW)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		b6 = x
		b7 = aW
		b8 = 0
		goto h
	}
	goto ce
cg:
	m.StepsLeft = b - 1
	jk = Fn8325(m, aV, aU)
	a = m.M
	b = m.StepsLeft
	dC = 1
	jl = m.G1
	if jl == dC {
		b6 = x
		b7 = b2
		b8 = dC
		goto h
	}
	b3 = jk
	goto ch
ci:
	b4 = b3 + 12
	jn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jn != 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = aV
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = aU
		jp = *(*int32)(unsafe.Add(a, _consts[18]))
		b5 = jp
		dD = b4
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = x
	jo = *(*int32)(unsafe.Add(a, _consts[11]))
	if jo == 0 {
		goto cn
	}
co:
	m.G0 = k + 16
	goto t
cn:
	m.StepsLeft = b - 1
	Fn9081(m, k+12)
	a = m.M
	b = m.StepsLeft
	goto co
ck:
	m.StepsLeft = b - 1
	Fn3986(m, b5, 16899389, k)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		b6 = b5
		b7 = dD
		b8 = 2
		goto h
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Z = 0
	jE = m.G1
	if jE == 2 {
		goto cp
	}
	y = 17905932
	dE = Z
	dF = Z
	dG = Z
	dH = Z
cq:
	jO = m.G1
	if jO == 2 {
		goto cr
	}
	aX = Z
cs:
	jV = m.G1
	if jV == 0 {
		goto ct
	}
	aY = dE
	l = dF
	aZ = dG
	a0 = dH
cu:
	j0 = m.G1
	if j0 == 0 {
		goto cv
	}
	a1 = aY
cw:
	j1 = m.G1
	dJ = 0
	if base.B2i32(j1 == dJ)|base.B2i32(aX == dJ) != 0 {
		goto cx
	}
cy:
	b9 = a1
cz:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(aX == 1) != 0 {
		goto cA
	}
	ca = b9
cB:
	j6 = m.G1
	if j6 == 0 {
		goto cC
	}
	cc = y
	dL = ca
cD:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(aX == 2) != 0 {
		goto cE
	}
cF:
	kc = m.G1
	if kc == 0 {
		goto cG
	}
u:
	km = m.G1
	if km == 1 {
		d = 7
		goto a
	}
	goto Q
cp:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 20
	jI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	jK = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	y = jJ
	dE = jN
	dF = jK
	dG = jL
	dH = jM
	goto cq
i:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = cf
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = a0
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 20
	goto u
cr:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	aX = jU
	goto cs
ct:
	jW = m.G0
	dI = jW - 16
	m.G0 = dI
	jX = *(*int32)(unsafe.Add(a, uint32(y+4)))
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	jZ = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = jZ
	l = dI
	aZ = jX
	a0 = jY
	goto cu
cv:
	if aY != 0 {
		b9 = aY
		goto cz
	}
	a1 = l + 12
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn9078(m, a1)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		cd = y
		ce = a1
		cf = 0
		goto i
	}
	goto cy
cA:
	m.StepsLeft = b - 1
	j4 = Fn8325(m, a0, aZ)
	a = m.M
	b = m.StepsLeft
	dK = 1
	j5 = m.G1
	if j5 == dK {
		cd = y
		ce = b9
		cf = dK
		goto i
	}
	ca = j4
	goto cB
cC:
	cb = ca + 12
	j7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if j7 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l))) = a0
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = aZ
		j9 = *(*int32)(unsafe.Add(a, _consts[18]))
		cc = j9
		dL = cb
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	j8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if j8 == 0 {
		goto cH
	}
cI:
	m.G0 = l + 16
	goto u
cH:
	m.StepsLeft = b - 1
	Fn9081(m, l+12)
	a = m.M
	b = m.StepsLeft
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn3986(m, cc, 16899389, l)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		cd = cc
		ce = dL
		cf = 2
		goto i
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ac = 0
	ko = m.G1
	if ko == 2 {
		goto cJ
	}
	z = 17906024
	dM = ac
	dN = ac
	dO = ac
	dP = ac
cK:
	ky = m.G1
	if ky == 2 {
		goto cL
	}
	a2 = ac
cM:
	kF = m.G1
	if kF == 0 {
		goto cN
	}
	a3 = dM
	n = dN
	a4 = dO
	a5 = dP
cO:
	kK = m.G1
	if kK == 0 {
		goto cP
	}
	a6 = a3
cQ:
	kL = m.G1
	dR = 0
	if base.B2i32(kL == dR)|base.B2i32(a2 == dR) != 0 {
		goto cR
	}
cS:
	cg = a6
cT:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(a2 == 1) != 0 {
		goto cU
	}
	ch = cg
cV:
	kQ = m.G1
	if kQ == 0 {
		goto cW
	}
	cj = z
	dT = ch
cX:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(a2 == 2) != 0 {
		goto cY
	}
cZ:
	kW = m.G1
	if kW == 0 {
		goto c0
	}
v:
	k6 = m.G1
	if k6 == 1 {
		d = 8
		goto a
	}
	goto S
cJ:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 20
	ks = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(ad)))
	ku = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	z = kt
	dM = kx
	dN = ku
	dO = kv
	dP = kw
	goto cK
j:
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = cm
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 4
	k2 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ck
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a5
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 20
	goto v
cL:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	a2 = kE
	goto cM
cN:
	kG = m.G0
	dQ = kG - 16
	m.G0 = dQ
	kH = *(*int32)(unsafe.Add(a, uint32(z+4)))
	kI = *(*int32)(unsafe.Add(a, uint32(z)))
	kJ = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = kJ
	n = dQ
	a4 = kH
	a5 = kI
	goto cO
cP:
	if a3 != 0 {
		cg = a3
		goto cT
	}
	a6 = n + 12
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn9078(m, a6)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		ck = z
		cl = a6
		cm = 0
		goto j
	}
	goto cS
cU:
	m.StepsLeft = b - 1
	kO = Fn8325(m, a5, a4)
	a = m.M
	b = m.StepsLeft
	dS = 1
	kP = m.G1
	if kP == dS {
		ck = z
		cl = cg
		cm = dS
		goto j
	}
	ch = kO
	goto cV
cW:
	ci = ch + 12
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if kR != 0 {
		*(*int32)(unsafe.Add(a, uint32(n))) = a5
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = a4
		kT = *(*int32)(unsafe.Add(a, _consts[18]))
		cj = kT
		dT = ci
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = z
	kS = *(*int32)(unsafe.Add(a, _consts[11]))
	if kS == 0 {
		goto c1
	}
c2:
	m.G0 = n + 16
	goto v
c1:
	m.StepsLeft = b - 1
	Fn9081(m, n+12)
	a = m.M
	b = m.StepsLeft
	goto c2
cY:
	m.StepsLeft = b - 1
	Fn3986(m, cj, 16899389, n)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		ck = cj
		cl = dT
		cm = 2
		goto j
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	af = 0
	k8 = m.G1
	if k8 == 2 {
		goto c3
	}
	A = 17906116
	dU = af
	dV = af
	dW = af
	dX = af
c4:
	li = m.G1
	if li == 2 {
		goto c5
	}
	a7 = af
c6:
	lp = m.G1
	if lp == 0 {
		goto c7
	}
	a8 = dU
	o = dV
	a9 = dW
	ba = dX
c8:
	lu = m.G1
	if lu == 0 {
		goto c9
	}
	bb = a8
da:
	lv = m.G1
	dZ = 0
	if base.B2i32(lv == dZ)|base.B2i32(a7 == dZ) != 0 {
		goto db
	}
dc:
	cn = bb
dd:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(a7 == 1) != 0 {
		goto de
	}
	co = cn
df:
	lA = m.G1
	if lA == 0 {
		goto dg
	}
	cq = A
	d1 = co
dh:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(a7 == 2) != 0 {
		goto di
	}
dj:
	lG = m.G1
	if lG == 0 {
		goto dk
	}
w:
	lQ = m.G1
	if lQ == 1 {
		d = 9
		goto a
	}
	goto U
c3:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 20
	lc = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(ag)))
	le = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	lh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	A = ld
	dU = lh
	dV = le
	dW = lf
	dX = lg
	goto c4
k:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = ct
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = cr
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ba
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 20
	goto w
c5:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 4
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	a7 = lo
	goto c6
c7:
	lq = m.G0
	dY = lq - 16
	m.G0 = dY
	lr = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ls = *(*int32)(unsafe.Add(a, uint32(A)))
	lt = *(*int32)(unsafe.Add(a, _consts[11]))
	a8 = lt
	o = dY
	a9 = lr
	ba = ls
	goto c8
c9:
	if a8 != 0 {
		cn = a8
		goto dd
	}
	bb = o + 12
	goto da
db:
	m.StepsLeft = b - 1
	Fn9078(m, bb)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		cr = A
		cs = bb
		ct = 0
		goto k
	}
	goto dc
de:
	m.StepsLeft = b - 1
	ly = Fn8325(m, ba, a9)
	a = m.M
	b = m.StepsLeft
	d0 = 1
	lz = m.G1
	if lz == d0 {
		cr = A
		cs = cn
		ct = d0
		goto k
	}
	co = ly
	goto df
dg:
	cp = co + 12
	lB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if lB != 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = ba
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
		lD = *(*int32)(unsafe.Add(a, _consts[18]))
		cq = lD
		d1 = cp
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = A
	lC = *(*int32)(unsafe.Add(a, _consts[11]))
	if lC == 0 {
		goto dl
	}
dm:
	m.G0 = o + 16
	goto w
dl:
	m.StepsLeft = b - 1
	Fn9081(m, o+12)
	a = m.M
	b = m.StepsLeft
	goto dm
di:
	m.StepsLeft = b - 1
	Fn3986(m, cq, 16899389, o)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		cr = cq
		cs = d1
		ct = 2
		goto k
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ai = 0
	lS = m.G1
	if lS == 2 {
		goto dn
	}
	B = 17906208
	d2 = ai
	d3 = ai
	d4 = ai
	d5 = ai
do:
	l2 = m.G1
	if l2 == 2 {
		goto dp
	}
	bc = ai
dq:
	l9 = m.G1
	if l9 == 0 {
		goto dr
	}
	bd = d2
	p = d3
	be = d4
	bf = d5
ds:
	me = m.G1
	if me == 0 {
		goto dt
	}
	bg = bd
du:
	mf = m.G1
	d7 = 0
	if base.B2i32(mf == d7)|base.B2i32(bc == d7) != 0 {
		goto dv
	}
dw:
	cu = bg
dx:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(bc == 1) != 0 {
		goto dy
	}
	cv = cu
dz:
	mk = m.G1
	if mk == 0 {
		goto dA
	}
	cx = B
	d9 = cv
dB:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(bc == 2) != 0 {
		goto dC
	}
dD:
	mq = m.G1
	if mq == 0 {
		goto dE
	}
x:
	mA = m.G1
	if mA == 1 {
		d = 10
		goto a
	}
	goto W
dn:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 20
	lW = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(lW)))
	lX = *(*int32)(unsafe.Add(a, uint32(aj)))
	lY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	l0 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	l1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	B = lX
	d2 = l1
	d3 = lY
	d4 = lZ
	d5 = l0
	goto do
l:
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = cA
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 4
	mw = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bf
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz + 20
	goto x
dp:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 4
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	bc = l8
	goto dq
dr:
	ma = m.G0
	d6 = ma - 16
	m.G0 = d6
	mb = *(*int32)(unsafe.Add(a, uint32(B+4)))
	mc = *(*int32)(unsafe.Add(a, uint32(B)))
	md = *(*int32)(unsafe.Add(a, _consts[11]))
	bd = md
	p = d6
	be = mb
	bf = mc
	goto ds
dt:
	if bd != 0 {
		cu = bd
		goto dx
	}
	bg = p + 12
	goto du
dv:
	m.StepsLeft = b - 1
	Fn9078(m, bg)
	a = m.M
	b = m.StepsLeft
	mg = m.G1
	if mg == 1 {
		cy = B
		cz = bg
		cA = 0
		goto l
	}
	goto dw
dy:
	m.StepsLeft = b - 1
	mi = Fn8325(m, bf, be)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	mj = m.G1
	if mj == d8 {
		cy = B
		cz = cu
		cA = d8
		goto l
	}
	cv = mi
	goto dz
dA:
	cw = cv + 12
	ml = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ml != 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = bf
		*(*int32)(unsafe.Add(a, uint32(p)+4)) = be
		mn = *(*int32)(unsafe.Add(a, _consts[18]))
		cx = mn
		d9 = cw
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = B
	mm = *(*int32)(unsafe.Add(a, _consts[11]))
	if mm == 0 {
		goto dF
	}
dG:
	m.G0 = p + 16
	goto x
dF:
	m.StepsLeft = b - 1
	Fn9081(m, p+12)
	a = m.M
	b = m.StepsLeft
	goto dG
dC:
	m.StepsLeft = b - 1
	Fn3986(m, cx, 16899389, p)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		cy = cx
		cz = d9
		cA = 2
		goto l
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	al = 0
	mC = m.G1
	if mC == 2 {
		goto dH
	}
	C = 17906300
	ea = al
	eb = al
	ec = al
	ed = al
dI:
	mM = m.G1
	if mM == 2 {
		goto dJ
	}
	bh = al
dK:
	mT = m.G1
	if mT == 0 {
		goto dL
	}
	bi = ea
	q = eb
	bj = ec
	bk = ed
dM:
	mY = m.G1
	if mY == 0 {
		goto dN
	}
	bl = bi
dO:
	mZ = m.G1
	ef = 0
	if base.B2i32(mZ == ef)|base.B2i32(bh == ef) != 0 {
		goto dP
	}
dQ:
	cB = bl
dR:
	m1 = m.G1
	if base.B2i32(m1 == 0)|base.B2i32(bh == 1) != 0 {
		goto dS
	}
	cC = cB
dT:
	m4 = m.G1
	if m4 == 0 {
		goto dU
	}
	cE = C
	eh = cC
dV:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(bh == 2) != 0 {
		goto dW
	}
dX:
	na = m.G1
	if na == 0 {
		goto dY
	}
y:
	nk = m.G1
	if nk == 1 {
		d = 11
		goto a
	}
	goto Y
dH:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 20
	mG = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(mG)))
	mH = *(*int32)(unsafe.Add(a, uint32(am)))
	mI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	mK = *(*int32)(unsafe.Add(a, uint32(am)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = mH
	ea = mL
	eb = mI
	ec = mJ
	ed = mK
	goto dI
m:
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = cH
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + 4
	ng = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cF
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bk
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj + 20
	goto y
dJ:
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP - 4
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	bh = mS
	goto dK
dL:
	mU = m.G0
	ee = mU - 16
	m.G0 = ee
	mV = *(*int32)(unsafe.Add(a, uint32(C+4)))
	mW = *(*int32)(unsafe.Add(a, uint32(C)))
	mX = *(*int32)(unsafe.Add(a, _consts[11]))
	bi = mX
	q = ee
	bj = mV
	bk = mW
	goto dM
dN:
	if bi != 0 {
		cB = bi
		goto dR
	}
	bl = q + 12
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn9078(m, bl)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		cF = C
		cG = bl
		cH = 0
		goto m
	}
	goto dQ
dS:
	m.StepsLeft = b - 1
	m2 = Fn8325(m, bk, bj)
	a = m.M
	b = m.StepsLeft
	eg = 1
	m3 = m.G1
	if m3 == eg {
		cF = C
		cG = cB
		cH = eg
		goto m
	}
	cC = m2
	goto dT
dU:
	cD = cC + 12
	m5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if m5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = bk
		*(*int32)(unsafe.Add(a, uint32(q)+4)) = bj
		m7 = *(*int32)(unsafe.Add(a, _consts[18]))
		cE = m7
		eh = cD
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = C
	m6 = *(*int32)(unsafe.Add(a, _consts[11]))
	if m6 == 0 {
		goto dZ
	}
d0:
	m.G0 = q + 16
	goto y
dZ:
	m.StepsLeft = b - 1
	Fn9081(m, q+12)
	a = m.M
	b = m.StepsLeft
	goto d0
dW:
	m.StepsLeft = b - 1
	Fn3986(m, cE, 16899389, q)
	a = m.M
	b = m.StepsLeft
	m9 = m.G1
	if m9 == 1 {
		cF = cE
		cG = eh
		cH = 2
		goto m
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	f := m.M
	var n, q, b, o, a, c, r, s, t, u, v, A, w, x, p, y int32
	var e, g, d, i, j, z, k, l int32
	n = *(*int32)(unsafe.Add(f, uint32(l0)))
	q = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(q) {
		goto e
	}
	if l4-l3 < 2 {
		goto f
	}
	b = l3
	o = q
	a = n
g:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = o + 1
	c = int32(*(*uint8)(unsafe.Add(f, uint32(o))))
	if c == 223 {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(f, uint32(c<<1)+uint32(_consts[19]))))
	if v&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(f, uint32(c)+uint32(_consts[20]))))
	e = b
	g = A
	d = a | 262144
a:
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(g)
	if d&32768 != 0 {
		goto i
	}
	i = d
j:
	j = e + 1
	z = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(z) {
		k = j
		l = i
		goto b
	}
	if 1 < l4-j {
		b = j
		o = z
		a = i
		goto g
	}
	k = j
	l = i
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = l
	m.StepsLeft = h
	return k - l3
e:
	k = l3
	l = n
	goto b
f:
	k = l3
	l = n
	goto b
h:
	if a&8192 != 0 {
		goto k
	}
	if a&524288 == 0 {
		goto l
	}
	t = 115
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(t)
	u = t
m:
	e = b + 1
	g = u
	d = a | 262144
	goto a
k:
	r = 83
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(r)
	if a&32768 != 0 {
		goto n
	}
	s = r
o:
	u = s
	goto m
n:
	s = 115
	goto o
l:
	e = b
	g = 223
	d = a
	goto a
c:
	w = c - 170
	if int32(1)<<(uint(w)%32)&67585 != 0 {
		goto p
	}
	x = 0
q:
	if x != 0 {
		e = b
		g = c
		d = a
		goto a
	}
	if c == 131 {
		e = b
		g = c
		d = a
		goto a
	}
	if v&64 == 0 {
		e = b
		g = c
		d = a
		goto a
	}
	if a&8192 == 0 {
		e = b
		g = c
		d = a
		goto a
	}
	p = a | 262144
	y = c - 154
	if 4 < uint32(y) {
		goto d
	}
	if int32(1)<<(uint(y)%32)&21 == 0 {
		goto d
	}
	e = b
	g = c - 16
	d = p
	goto a
p:
	x = base.B2i32(uint32(w) <= 16)
	goto q
d:
	if c != 255 {
		e = b
		g = c - 32
		d = p
		goto a
	}
	e = b
	g = 159
	d = p
	goto a
i:
	i = d ^ 57344
	goto j
}
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, q, b2, b3, b4, b5, b6, f, g, e, af int32
	var ag, b7, b8, b9, ca, cb, cc, cd, ah, ce, B, h, cf, cg, ch, k int32
	var ci, u, cj, ck, ai, j, l, cl, C, D, aj, ak, al, E, am, an int32
	var ao, ap, aq, F, d, cm, ar, cn, as, co, at, cp, au, cq, av, cr int32
	var aw, cs, ax, ct, ay, cu, az, cv, aA, cw, aB, cx, aC, cy, aD, cz int32
	var aE, cA, aF, cB, G, aG, aH, aI, v, w, aJ, H, n, aK, aL, aM int32
	var aN, c, aO, aP, aQ, cC, aR, cD, aS, cE, aT, cF, aU, cG, aV, cH int32
	var aW, cI, aX, cJ, aY, cK, aZ, cL, a0, cM, a1, cN, a2, cO, a3, cP int32
	var a4, cQ, a5, a6, cR, x, I, a7, a8, y, J, r, K, L, a9, ba int32
	var bb, N, bc, bd, be, O, bf, bg, cS, P, bh, bi, bj, bk, Q, R int32
	var bl, o, bm, bn, cT, bo, cU, bp, cV, bq, cW, S, br, bs, bt, s int32
	var T, bu, cX, bv, bw, U, bx, by, bz, V, bA, bB, cY, W, bC, bD int32
	var bE, bF, X, Y, bG, p, bH, bI, cZ, bJ, c0, bK, c1, bL, c2, Z int32
	var bM, bN, bO, aa, ab, bP, c3, c4, bQ, bR, bS, ac, c5, bT, ad, z int32
	var ae, c6, bU, c7, c8, bV, c9, bW, i, da, db, dc, dd, de, df, dg int32
	var t, dh, di, dj int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto g
	}
	f = l0
	g = l1
	e = l2
	af = A
	ag = A
h:
	b7 = m.G1
	if b7 == 2 {
		goto i
	}
	ah = A
j:
	ce = m.G1
	if ce == 0 {
		goto k
	}
	B = af
	h = ag
l:
	cf = m.G1
	if cf == 0 {
		goto m
	}
	ad = g
	z = B
	ae = h
n:
	c6 = m.G1
	bU = 0
	if base.B2i32(c6 == bU)|base.B2i32(ah == bU) != 0 {
		goto o
	}
	bV = f
p:
	c9 = m.G1
	if c9 == 0 {
		goto q
	}
	bW = ae
r:
	i = bW
a:
	da = m.G1
	if da == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = b2
	g = b6
	e = b3
	af = b4
	ag = b5
	goto h
t:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ae
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 20
	m.StepsLeft = b
	return 0
i:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ah = cd
	goto j
k:
	B = base.B2i32(f == 0)
	h = -2
	goto l
m:
	if B != 0 {
		i = h
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cg == 0 {
		i = h
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ch == 0 {
		i = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if k == 0 {
		i = h
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if ci != f {
		i = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 31 < uint32(u-16180) {
		i = h
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cj != 0 {
		goto u
	}
	ck = base.B2i32(u != 16190)
	if u != 16190 {
		bT = ck
		goto v
	}
w:
	ai = -3
	j = 1
	l = 0
	if e == j {
		goto x
	}
	if g != 0 {
		goto y
	}
	bS = j
z:
	ac = bS
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if ac != c5 {
		i = ai
		goto a
	}
	bT = ai
v:
	ad = g + e
	z = k
	ae = bT
	goto n
u:
	if u == 16190 {
		goto w
	}
	i = h
	goto a
x:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = j + cl
	if 65520 < uint32(C) {
		goto A
	}
	D = C
B:
	aj = D + l
	ak = aj << 16
	if 65520 < uint32(aj) {
		goto C
	}
	al = ak
D:
	ac = al | D
	goto c
A:
	D = C - 65521
	goto B
C:
	al = ak + 983040
	goto D
y:
	if 16 <= uint32(e) {
		goto E
	}
	if e == 0 {
		s = j
		T = l
		goto d
	}
	ba = e & 3
	if ba == 0 {
		goto F
	}
	bb = e
	N = g
	bc = j
	bd = l
	be = ba
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	bf = N + O
	bg = bb - O
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = bc + cS
	bh = P + bd
	bi = be - O
	if bi != 0 {
		bb = bg
		N = bf
		bc = P
		bd = bh
		be = bi
		goto G
	}
	bj = bg
	bk = bf
	Q = P
	R = bh
H:
	if uint32(e) < 4 {
		s = Q
		T = R
		goto d
	}
	bl = bj
	o = bk
	bm = Q
	bn = R
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bo = bm + cT
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	bp = bo + cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	bq = bp + cV
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	S = bq + cW
	br = S + (bq + (bp + (bn + bo)))
	bs = 4
	bt = bl - bs
	if bt != 0 {
		bl = bt
		o = o + bs
		bm = S
		bn = br
		goto I
	}
	s = S
	T = br
d:
	bu = 65521
	cX = base.I32_rem_u_s(T, bu)
	if 65520 < uint32(s) {
		goto J
	}
	bv = s
K:
	ac = cX<<16 | bv
	goto c
e:
	bS = bR<<16 | bQ
	goto z
b:
	bP = 65521
	c3 = base.I32_rem_u_s(ab, bP)
	c4 = base.I32_rem_u_s(aa, bP)
	bQ = c4
	bR = c3
	goto e
f:
	if uint32(r) < 4 {
		aa = X
		ab = Y
		goto b
	}
	bG = bE
	p = bF
	bH = X
	bI = Y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bJ = bH + cZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	bK = bJ + c0
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	bL = bK + c1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	Z = bL + c2
	bM = Z + (bL + (bK + (bI + bJ)))
	bN = 4
	bO = bG - bN
	if bO != 0 {
		bG = bO
		p = p + bN
		bH = Z
		bI = bM
		goto L
	}
	aa = Z
	ab = bM
	goto b
M:
	bw = r
	U = J
	bx = K
	by = L
	bz = a9
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	bA = U + V
	bB = bw - V
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	W = bx + cY
	bC = W + by
	bD = bz - V
	if bD != 0 {
		bw = bB
		U = bA
		bx = W
		by = bC
		bz = bD
		goto N
	}
	bE = bB
	bF = bA
	X = W
	Y = bC
	goto f
E:
	if 5552 <= uint32(e) {
		goto O
	}
	aK = g
	aL = e
	aM = j
	aN = l
P:
	c = aK
	aO = aL
	aP = aM
	aQ = aN
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aR = aP + cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aS = aR + cD
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aT = aS + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aU = aT + cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aV = aU + cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aW = aV + cH
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aX = aW + cI
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aY = aX + cJ
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aZ = aY + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	a0 = aZ + cL
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	a1 = a0 + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	a2 = a1 + cN
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	a3 = a2 + cO
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	a4 = a3 + cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	a5 = a4 + cQ
	a6 = 15
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c+a6))))
	x = a5 + cR
	I = aR + aQ + aS + aT + aU + aV + aW + aX + aY + aZ + a0 + a1 + a2 + a3 + a4 + a5 + x
	a7 = 16
	a8 = c + a7
	y = aO - a7
	if uint32(a6) < uint32(y) {
		c = a8
		aO = y
		aP = x
		aQ = I
		goto Q
	}
	if y == 0 {
		aa = x
		ab = I
		goto b
	}
	J = a8
	r = y
	K = x
	L = I
R:
	a9 = r & 3
	if a9 != 0 {
		goto M
	}
	bE = r
	bF = J
	X = K
	Y = L
	goto f
O:
	E = g
	am = e
	an = j
	ao = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = an
	aq = ao
	F = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = E + F
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ar = ap + cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	as = ar + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	at = as + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	au = at + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	av = au + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aw = av + cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ax = aw + cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ay = ax + ct
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	az = ay + cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	aA = az + cv
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	aB = aA + cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	aC = aB + cx
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	aD = aC + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	aE = aD + cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	aF = aE + cA
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	G = aF + cB
	aG = ar + aq + as + at + au + av + aw + ax + ay + az + aA + aB + aC + aD + aE + aF + G
	aH = F + 16
	if aH != 5552 {
		ap = G
		aq = aG
		F = aH
		goto T
	}
	aI = 65521
	v = base.I32_rem_u_s(aG, aI)
	w = base.I32_rem_u_s(G, aI)
	aJ = 5552
	H = E + aJ
	n = am - aJ
	if 5551 < uint32(n) {
		E = H
		am = n
		an = w
		ao = v
		goto S
	}
	if n == 0 {
		bQ = w
		bR = v
		goto e
	}
	if uint32(n) < 16 {
		J = H
		r = n
		K = w
		L = v
		goto R
	}
	aK = H
	aL = n
	aM = w
	aN = v
	goto P
F:
	bj = e
	bk = g
	Q = j
	R = l
	goto H
J:
	bv = s - bu
	goto K
o:
	m.StepsLeft = b - 1
	c7 = Fn1238(m, f, ad, e)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto t
	}
	bV = c7
	goto p
q:
	if bV == 0 {
		*(*int32)(unsafe.Add(a, uint32(z)+16)) = 1
		bW = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16210
	m.StepsLeft = b
	return -4
s:
	m.StepsLeft = b
	return i
}
func Fn1318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ar, as, at, au, av, o, aw, ax, ay, az, p, c, P, Q, aA int32
	var aB, aC, aD, aE, aF, aG, q, aH, R, S, B, h, aI, T, r, aJ int32
	var aK, aL, aM, aN, C, aO, aP, aQ, d, i, U, aR, aS, aT, aU, aV int32
	var aW, aX, j, aY, e, aZ, a0, V, W, X, f, g, a1, D, Y, a2 int32
	var Z, a3, a4, a5, aa, a6, k, ab, l, n, a7, ac, a8, a9, ad, E int32
	var F, ba, bb, s, bc, bd, be, ae, af, ag, bf, bg, G, bh, bi, bj int32
	var t, u, v, w, bk, bl, bm, bn, bo, bp, H, bq, br, bs, ah, bt int32
	var x, bu, I, bv, ai, bw, aj, bx, ak, by, al, am, an, J, bz, bA int32
	var ao, bB, ap, y, bC, K, bD, aq, bE, bF, L, N, O, bG, bH, bI int32
	var bJ, bK, bL, z, bM, bN, bO int32
	A = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	p = l0
	c = l1
	P = A
	Q = A
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	q = A
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	B = P
	h = Q
l:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(q == T) != 0 {
		goto m
	}
	x = p
n:
	bu = m.G1
	if bu != 0 {
		goto o
	}
	I = base.B2i32(c == 0)
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	J = I
r:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	ap = J
t:
	y = ap
e:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	K = y
v:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aw
	c = az
	P = ax
	Q = ay
	goto h
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = O
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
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
	q = aG
	goto j
k:
	R = m.G0
	S = R - 16
	m.G0 = S
	B = R
	h = S
	goto l
m:
	r = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	d = p
	i = r
	U = r
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	j = r
C:
	aY = m.G1
	if aY != 0 {
		goto D
	}
	e = base.B2i32(d == 0)
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	X = r
	f = i
	g = e
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
I:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(j == Z) != 0 {
		goto J
	}
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	l = f
	n = g
d:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 1) != 0 {
		goto O
	}
P:
	a9 = m.G1
	if a9 == 0 {
		goto Q
	}
	ad = d
	E = l
	F = n
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	s = ad
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	ae = s
	af = E
	ag = F
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	G = ae
Z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 3) != 0 {
		goto aa
	}
ab:
	bj = m.G1
	if bj == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = m.G1
	if bt == 1 {
		L = p
		N = B
		O = 0
		goto c
	}
	x = ah
	goto n
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d = aO
	i = aQ
	U = aP
	goto A
a:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = w
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	ah = 0
	goto f
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	j = aX
	goto C
D:
	e = U
	goto E
F:
	if e != 0 {
		l = i
		n = e
		goto d
	}
	if d&3 != 0 {
		l = i
		n = e
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		l = i
		n = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = V & -2
	X = W
	f = V
	g = W
	goto G
H:
	D = X
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17923296 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if Y != 0 {
		D = Y
		goto ad
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn4012(m, g, 17923296)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		t = d
		u = f
		v = g
		w = 0
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aa = d + 20
	if f&1 == 0 {
		goto ae
	}
	k = aa
af:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab&1 == 0 {
		ad = k
		E = f
		F = g
		goto R
	}
	if ab&64 != 0 {
		ae = k
		af = f
		ag = g
		goto X
	}
	ah = k
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = a6
	goto af
O:
	m.StepsLeft = b - 1
	Fn4013(m, d, 16879057)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a8 = m.G1
	if a8 == ac {
		t = d
		u = l
		v = n
		w = ac
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bb = *(*int32)(unsafe.Add(a, _consts[21]))
	s = bb
	goto T
U:
	m.StepsLeft = b - 1
	Fn3986(m, s, 16848222, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = s
		u = E
		v = F
		w = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bg = *(*int32)(unsafe.Add(a, _consts[22]))
	G = bg
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3986(m, G, 16802556, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = G
		u = af
		v = ag
		w = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = B
	goto p
q:
	if I != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 5 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw <= 0 {
		goto b
	}
	aj = c + 16
	if ai&8192 != 0 {
		goto ag
	}
	ak = aj
ah:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	y = by
	goto e
b:
	al = 1
	am = 0
	an = base.B2i32(c&al == am)
	if an == am {
		y = c >> (uint(al) % 32)
		goto e
	}
	J = an
	goto r
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bx
	goto ah
s:
	m.StepsLeft = b - 1
	bA = Fn5894(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bB = m.G1
	if bB == ao {
		L = x
		N = J
		O = ao
		goto c
	}
	ap = bA
	goto t
u:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(y)
	K = h + 15
	goto v
w:
	aq = 1
	m.StepsLeft = b - 1
	Fn1367(m, x, K, aq)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aq {
		L = x
		N = K
		O = 2
		goto c
	}
	goto x
y:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
}
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, U, V, W, X, Y, e, Z, aa, ab, ac, ad, d, H, I, t int32
	var u, ae, af, ag, ah, ai, aj, ak, h, al, am, J, v, K, an, ao int32
	var i, j, ap, L, aq, ar, w, as, x, at, au, av, N, k, l, n int32
	var o, p, aw, ax, ay, az, aA, aB, q, aC, aD, aE, aF, r, y, z int32
	var A, aG, aH, aI, aJ, aK, aL, aM, aN, O, P, aO, aP, Q, aQ, aR int32
	var aS, aT, aU, aV, aW, s, aX, aY, aZ, R, S, a0, c, a1, a2, T int32
	var a3, a4, a5, B, C, D, E, F, G, a6, a7, a8, a9, ba, bb, f int32
	var bc, bd, be int32
	g = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	d = l0
	H = l1
	I = g
	t = g
	u = g
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	h = g
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	i = H
	j = I
i:
	ap = m.G1
	L = 0
	if base.B2i32(ap == L)|base.B2i32(h == L) != 0 {
		goto j
	}
	w = i
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	k = d
	l = w
	n = j
	o = t
	p = u
m:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	c = k
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = Z
	H = ad
	I = aa
	t = ab
	u = ac
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = G
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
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
	h = ak
	goto g
h:
	am = m.G0
	J = 16
	v = am - J
	m.G0 = v
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	an = *(*int32)(unsafe.Add(a, uint32(K+76)))
	m.G0 = v + J
	ao = *(*int32)(unsafe.Add(a, _consts[23]))
	i = an
	j = ao
	goto i
j:
	m.StepsLeft = b - 1
	aq = Fn6068(m, i, j)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		B = d
		C = i
		D = j
		E = t
		F = u
		G = 0
		goto a
	}
	w = aq
	goto k
l:
	if w == 0 {
		goto u
	}
	x = 2
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av == x {
		goto v
	}
	N = x
w:
	k = d + 4
	l = x
	n = at
	o = au
	p = N
	goto m
u:
	m.StepsLeft = b
	return 2
v:
	N = 1
	goto w
n:
	ax = m.G1
	if ax == 2 {
		goto x
	}
	r = n
	y = o
	z = p
	A = k
y:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto z
	}
	O = 0
A:
	if base.B2i32(aG == 0)|base.B2i32(O == 0) != 0 {
		goto B
	}
	Q = r
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	a0 = m.G1
	if a0 == S {
		B = k
		C = l
		D = n
		E = o
		F = p
		G = S
		goto a
	}
	c = R
	goto o
x:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = aC
	y = aD
	z = aE
	A = aF
	goto y
E:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	R = 0
	goto c
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	O = aN
	goto A
B:
	P = 1
	m.StepsLeft = b - 1
	aO = Fn8642(m, r, y, z, A, P)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == P {
		goto E
	}
	Q = aO
	goto C
D:
	R = Q
	goto c
p:
	if c != 2 {
		goto F
	}
	T = l
G:
	m.StepsLeft = b
	return T
b:
	goto q
F:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 5 {
		goto b
	}
	T = c
	goto G
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 5)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = c
		C = l
		D = n
		E = o
		F = p
		G = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1409(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, E, F, G, H, p, I, J, e, q, K, L, N, O, P int32
	var Q, R, r, S, s, j, c, T, U, t, V, W, u, X, Y, v int32
	var Z, g, d, aa, w, ab, x, ac, k, ad, ae, af, ag, ah, y, z int32
	var ai, aj, ak, al, l, am, A, n, o, B, an, f, ao, ap, h, aq int32
	var ar, as, at, au, av, aw, ax, C, ay, az, aA int32
	var aB, aC, aD int64
	_, _ = X, ac
	i = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	e = l0
	q = i
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	r = i
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	j = i
	c = q
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	t = j
k:
	V = m.G1
	if V == 0 {
		goto l
	}
m:
	ah = m.G1
	y = 0
	if base.B2i32(ah == y)|base.B2i32(r == y) != 0 {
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
a:
	ar = m.G1
	if ar == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 8
	H = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = I
	q = J
	goto e
u:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = z
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 8
	m.StepsLeft = b
	return
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = base.B2i32(s == 0)
	c = s
	goto i
j:
	if j != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	t = base.B2i32(U != 1)
	goto k
l:
	if t != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	u = c - W
	if uint32(u) <= 131071 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	g = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == v {
		goto m
	}
	d = g - 8
	aa = *(*int32)(unsafe.Add(a, uint32(g-4)))
	w = c - aa
	if 131071 < uint32(w) {
		g = d
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(int64(ab) | int64(int32(1)<<(uint(int32(uint32(w)>>12))%32)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if d == v {
		goto a
	}
	if x != -1 {
		goto a
	}
	ac = 18697552
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad == -1 {
		goto x
	}
	aC = *(*int64)(unsafe.Add(a, uint32(k)))
	aD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aD
	*(*int64)(unsafe.Add(a, uint32(d))) = aC
y:
	goto a
v:
	X = 18697552
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = int32(int64(Y) | int64(int32(1)<<(uint(int32(uint32(u)>>12))%32)))
	goto a
x:
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ae - 8
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn4534(m, af)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	aB = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
	goto y
n:
	z = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16938177, z)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		goto u
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = m.G0
	l = al - 16
	m.G0 = l
	if c == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	if am != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn9842(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = l + 16
	goto a
z:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	if A == 0 {
		goto A
	}
	f = A
B:
	if f == 0 {
		h = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if ao != 0 {
		h = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+328)))
	m.StepsLeft = b - 1
	Fn4531(m, ap, c)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	aq = Fn4441(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, aq, c)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	o = 0
	if n == o {
		h = o
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if B == 0 {
		h = o
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(B+12)))
	f = an
	goto B
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto t
}
func Fn1465(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aq, ar, as, at, au, av, aw, d, ax, ay, az, aA, aB, aC, aD int32
	var i, aE, L, j, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, c, N int32
	var O, P, aO, aP, aQ, aR, aS, aT, aU, e, aV, Q, R, z, l, n int32
	var aW, S, f, T, aX, aY, o, aZ, U, a0, a1, p, V, W, X, A int32
	var q, a2, a3, r, a4, Y, a5, a6, a7, s, a8, a9, ba, bb, B, bc int32
	var bd, t, u, v, w, be, bf, bg, bh, bi, bj, x, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, Z, bu, bv, aa, g, bw, bx, by, bz, bA int32
	var bB, bC, C, bD, bE, D, bF, ab, bG, bH, bI, E, bJ, ac, bK, ad int32
	var ae, bL, bM, bN, bO, bP, bQ, af, bR, bS, bT, ag, bU, bV, F, bW int32
	var ah, bX, bY, bZ, b0, b1, ai, b2, b3, h, aj, b4, b5, b6, b7, b8 int32
	var b9, ca, G, cb, cc, H, cd, ak, ce, cf, cg, I, ch, al, ci, am int32
	var an, cj, ck, cl, cm, cn, co, ao, cp, cq, cr, cs, J, K, ct, cu int32
	var cv, cw, cx, ap, cy, cz, cA, cB, cC int32
	y = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	d = l0
i:
	ax = m.G1
	if ax == 2 {
		goto j
	}
	i = y
k:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(i == L) != 0 {
		goto l
	}
m:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
o:
	bV = m.G1
	if bV != 0 {
		goto p
	}
	F = d + 96
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	d = aw
	goto i
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = K
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + ap
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = J
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + ap
	m.StepsLeft = b
	return
j:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	i = aD
	goto k
l:
	j = 0
	aF = m.G1
	if aF == 2 {
		goto t
	}
	c = d
	N = j
	O = j
	P = j
u:
	aO = m.G1
	if aO == 2 {
		goto v
	}
	e = j
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	z = N
	l = O
	n = P
y:
	aW = m.G1
	if n != 0 {
		goto z
	}
	S = 1
A:
	if S != 0 {
		goto B
	}
	A = z
	q = n
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	r = A
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	a6 = m.G1
	if a6 == 0 {
		goto H
	}
	s = r
I:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	B = c
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
d:
	bn = m.G1
	if bn == 1 {
		J = d
		K = 0
		goto b
	}
	goto m
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = aK
	N = aL
	O = aN
	P = aM
	goto u
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = w
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	goto d
v:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	e = aU
	goto w
x:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	R = c + 8
	z = Q
	l = R
	n = base.B2i32(Q == R)
	goto y
z:
	S = aW
	goto A
B:
	f = z
	T = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto P
	}
	o = T
Q:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(e == U) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	W = f
	X = o
U:
	A = W
	q = X
	goto C
P:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = aY
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4507(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		t = c
		u = f
		v = o
		w = 0
		goto a
	}
	goto S
T:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = base.B2i32(l != p)
	if l != p {
		f = p
		T = V
		goto O
	}
	W = p
	X = V
	goto U
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	r = a3
	goto E
F:
	m.StepsLeft = b - 1
	Fn4507(m, r)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a5 = m.G1
	if a5 == Y {
		t = c
		u = r
		v = q
		w = Y
		goto a
	}
	goto G
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	s = a7
	goto I
J:
	m.StepsLeft = b - 1
	Fn4507(m, s)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = c
		u = s
		v = q
		w = 2
		goto a
	}
	goto K
L:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = bb
	goto M
N:
	m.StepsLeft = b - 1
	Fn4507(m, B)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		t = B
		u = s
		v = q
		w = 3
		goto a
	}
	goto d
n:
	bp = m.G1
	if bp == 2 {
		goto V
	}
	aa = y
	g = d
W:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	C = y
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	D = aa
aa:
	bF = m.G1
	ab = 0
	if base.B2i32(bF == ab)|base.B2i32(C == ab) != 0 {
		goto ab
	}
ac:
	bH = m.G1
	if bH == 0 {
		goto ad
	}
	E = g
ae:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(C == 1) != 0 {
		goto af
	}
e:
	ag = 1
	bU = m.G1
	if bU == ag {
		J = d
		K = ag
		goto b
	}
	goto o
V:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = bv
	g = bu
	goto W
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = D
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	goto e
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	C = bC
	goto Y
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+88))
	D = bE
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4507(m, D)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ad = g
		ae = 0
		goto f
	}
	goto ac
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+84))
	E = bI
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4507(m, E)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bK = m.G1
	if bK == ac {
		ad = E
		ae = ac
		goto f
	}
	goto e
p:
	F = d
	goto q
r:
	ah = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	h = F
	aj = ah
ah:
	b4 = m.G1
	if b4 == 2 {
		goto ai
	}
	G = ah
aj:
	cb = m.G1
	if cb == 0 {
		goto ak
	}
	H = aj
al:
	cd = m.G1
	ak = 0
	if base.B2i32(cd == ak)|base.B2i32(G == ak) != 0 {
		goto am
	}
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	I = h
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(G == 1) != 0 {
		goto aq
	}
c:
	cs = m.G1
	if cs == 1 {
		J = F
		K = 2
		goto b
	}
	goto s
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h = b2
	aj = b3
	goto ah
g:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = an
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = H
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto c
ai:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	G = ca
	goto aj
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	H = cc
	goto al
am:
	m.StepsLeft = b - 1
	Fn4507(m, H)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		am = h
		an = 0
		goto g
	}
	goto an
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = cg
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4507(m, I)
	a = m.M
	b = m.StepsLeft
	al = 1
	ci = m.G1
	if ci == al {
		am = I
		an = al
		goto g
	}
	goto c
	goto c
}
func Fn1471(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, K, L, N, l, O, P, Q, c, e, v, R, S, T int32
	var U, V, W, X, k, Y, d, Z, aa, w, x, f, g, y, ab, n int32
	var z, ac, A, ad, ae, af, B, o, C, ag, D, h, i, ah, E, ai int32
	var aj, F, G, H, ak, al, p, am, an, ao, q, r, s, t, ap, aq int32
	var ar, as, at, au, u, av, aw, ax int32
	j = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = j
	v = j
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = j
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
	f = e
	g = d
	y = j
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(k == A) != 0 {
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
	F = c
	G = h
	H = i
u:
	ak = m.G1
	if ak == 0 {
		goto v
	}
	p = F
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
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = O
	e = Q
	v = P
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
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	k = X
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		h = e
		i = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = w & -2
	f = w
	g = x
	y = x
	goto j
k:
	n = y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17923556 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if z != 0 {
		n = z
		goto A
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, g, 17923556)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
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
	C = B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+92)))
	if ag != 0 {
		goto D
	}
	D = 0
E:
	m.StepsLeft = b
	return D
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	if o == 0 {
		F = o
		G = f
		H = g
		goto u
	}
	C = o
	goto C
D:
	D = 6
	goto E
r:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16828654)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		q = c
		r = h
		s = i
		t = E
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	p = al
	goto w
x:
	m.StepsLeft = b - 1
	Fn3986(m, p, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		q = p
		r = G
		s = H
		t = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1618(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, f, C, D, E int32
	var r, aj, ak, al, am, an, ao, ap, l, aq, ar, F, as, at, g, h int32
	var s, au, G, av, H, aw, ax, t, ay, n, az, I, i, J, aA, K int32
	var aB, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, j, L, N, aK, aL int32
	var aM, aN, aO, aP, aQ, O, aR, P, aS, o, p, aT, Q, w, aU, aV int32
	var c, aW, x, R, aX, S, T, aY, aZ, a0, a1, a2, a3, y, a4, a5 int32
	var a6, U, V, a7, W, q, a8, a9, X, ba, bb, Y, bc, z, A, B int32
	var bd, be, bf, bg, bh, bi, k, bj, bk, bl int32
	d = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	f = l0
	C = d
	D = d
	E = d
	r = d
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	l = d
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	g = C
	h = D
	s = E
h:
	au = m.G1
	if g != 0 {
		goto i
	}
	G = 1
j:
	if G != 0 {
		goto k
	}
	n = g
l:
	az = m.G1
	if az != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = I
	J = base.B2i32(I+1073741824 < 0)
n:
	aA = m.G1
	if J|aA == 0 {
		goto o
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	W = i
q:
	q = W
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
	Y = q
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	f = ae
	C = ai
	D = af
	E = ag
	r = ah
	goto d
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = B
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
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
	l = ap
	goto f
g:
	ar = m.G0
	F = ar - 16
	m.G0 = F
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	g = at
	h = F
	s = as
	goto h
i:
	G = au
	goto j
k:
	av = m.G1
	H = 0
	if base.B2i32(av == H)|base.B2i32(l == H) != 0 {
		goto x
	}
	t = g
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
A:
	n = t
	goto l
x:
	m.StepsLeft = b - 1
	aw = Fn7932(m, 16849542, 4)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		z = f
		A = g
		B = 0
		goto a
	}
	t = aw
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[29])) = t
	goto A
m:
	i = f
	J = r
	goto n
o:
	K = 1
	q = i<<(uint(K)%32) | K
	goto r
p:
	u = 0
	aC = m.G1
	if aC == 2 {
		goto B
	}
	j = i
	L = u
	N = u
C:
	aK = m.G1
	if aK == 2 {
		goto D
	}
	O = u
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	o = L
	p = N
G:
	aT = m.G1
	Q = 0
	if base.B2i32(aT == Q)|base.B2i32(O == Q) != 0 {
		goto H
	}
	c = o
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	a7 = m.G1
	if a7 == V {
		z = i
		A = n
		B = V
		goto a
	}
	W = U
	goto q
B:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = aH
	L = aI
	N = aJ
	goto C
K:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = p
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	U = 0
	goto b
D:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto E
F:
	P = j >> 31
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aS
	p = P ^ j - P
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aU = Fn3245(m, o, w, w)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == w {
		goto K
	}
	c = aU
	goto I
J:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&16384 != 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = p
	S = x
	T = 1
M:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	if j < 0 {
		goto N
	}
O:
	U = c
	goto b
L:
	R = x&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	T = p
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -8193
	goto O
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto t
u:
	X = 1
	m.StepsLeft = b - 1
	ba = Fn8618(m, s, n, X, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == X {
		z = q
		A = n
		B = 2
		goto a
	}
	Y = ba
	goto v
w:
	m.G0 = h + 16
	m.StepsLeft = b
	return Y
}
func Fn1759(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, G, H, I, J, h, K, L, N, O, i, t, u, v, P int32
	var Q, R, S, T, U, V, w, W, p, X, x, y, z, A, c, Y int32
	var e, d, Z, j, aa, ab, ac, f, k, ad, B, ae, af, ag, ah, l int32
	var n, q, ai, C, D, aj, r, s, ak, E, al, am, an, ao, ap, aq int32
	var o, ar, as, at int32
	var au int64
	g = 0
	F = m.G1
	if F == 2 {
		goto e
	}
	i = l0
	t = g
	u = g
	v = g
f:
	P = m.G1
	if P == 2 {
		goto g
	}
	w = g
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	x = t
	y = v
j:
	z = x
	A = u
	c = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = m.G1
	if Y == 0 {
		goto l
	}
	f = z
	k = A
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	l = f
	n = k
	q = c
o:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(w == C) != 0 {
		goto p
	}
q:
	r = l
	s = n
b:
	ak = m.G1
	if ak == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 16
	J = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = K
	t = O
	u = L
	v = N
	goto f
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = D
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = b
	return
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = V
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	X = base.B2i32(p == 0)
	if p == 0 {
		goto a
	}
	x = X
	y = p
	goto j
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == Z {
		goto t
	}
u:
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = e
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
d:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	ac = ab&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ac)
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	f = d
	k = base.B2i32(au != 0)
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = j
	goto d
w:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+41)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	if e == 0 {
		goto w
	}
	goto c
n:
	if k != 0 {
		r = f
		s = k
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	ae = base.B2i32(B == 0)
	if B == 0 {
		r = f
		s = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+52))
	l = ah
	n = ag
	q = af
	goto o
p:
	D = 0
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32, int32))(m, l, q, D)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto s
	}
	goto q
r:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		z = r
		A = s
		c = E
		goto k
	}
	goto a
	goto a
}
func Fn1766(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, H, I, J, K, L, l, N, O, P, c, v, n, Q, R, S int32
	var T, U, V, W, e, X, Y, f, Z, w, d, x, aa, ab, g, ac int32
	var y, ad, ae, h, z, A, B, C, o, af, ag, i, ah, ai, j, aj int32
	var ak, D, al, p, am, an, ao, ap, aq, E, F, G, ar, as, q, at int32
	var au, r, s, t, av, aw, ax, ay, az, aA, u, aB, aC, aD int32
	_, _ = an, ap
	k = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	v = k
	n = k
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	e = k
f:
	X = m.G1
	if X == 0 {
		goto g
	}
	f = v
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	w = f
j:
	d = w
	x = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = m.G1
	if aa == 0 {
		goto l
	}
	g = x
m:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(e == y) != 0 {
		goto n
	}
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	A = d
	B = g
q:
	C = A
	o = B
r:
	af = m.G1
	if af == 0 {
		goto s
	}
	i = C
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	j = i
v:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	p = j
x:
	am = m.G1
	if am == 0 {
		goto y
	}
	F = p
z:
	G = F
A:
	ar = m.G1
	if ar == 0 {
		goto B
	}
	q = G
C:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
a:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = N
	v = P
	n = O
	goto d
b:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = t
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 12
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
	goto f
g:
	if c == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = base.B2i32(Y == 0)
	goto h
i:
	if f != 0 {
		C = f
		o = n
		goto r
	}
	w = 12
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c+d)))
	g = ab
	goto m
n:
	m.StepsLeft = b - 1
	Fn1766(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		r = d
		s = g
		t = 0
		goto b
	}
	goto o
p:
	h = d + 4
	z = base.B2i32(h != 512)
	if h != 512 {
		d = h
		x = z
		goto k
	}
	A = h
	B = z
	goto q
s:
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	i = base.B2i32(ag == 0)
	goto t
u:
	if i != 0 {
		G = i
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, _consts[32]))
	j = ai
	goto v
w:
	m.StepsLeft = b - 1
	ak = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	D = 1
	al = m.G1
	if al == D {
		r = j
		s = o
		t = D
		goto b
	}
	p = ak
	goto x
y:
	an = 18697960
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ao - p
	ap = 18697996
	aq = *(*int32)(unsafe.Add(a, _consts[34]))
	E = aq - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = E
	F = E
	goto z
B:
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	q = as
	goto C
D:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		r = q
		s = o
		t = 2
		goto b
	}
	goto a
	goto a
}
func Fn1807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, I, J, K, L, N, i, O, P, Q, c, e, j, R, S, T int32
	var U, V, W, X, k, Y, q, Z, aa, f, ab, r, s, ac, g, ad int32
	var ae, af, t, ag, u, ah, ai, aj, v, w, x, h, l, ak, al, y int32
	var am, d, an, z, A, ao, B, C, ap, D, aq, E, n, ar, F, G int32
	var H, as, at, au, av, aw, ax, o, ay, az, aA int32
	p = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	e = l1
	j = p
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = p
f:
	Y = m.G1
	q = 0
	if base.B2i32(Y == q)|base.B2i32(k == q) != 0 {
		goto g
	}
	f = j
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
j:
	r = e
	s = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	if ac == 0 {
		goto l
	}
	h = r
	l = s
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	d = l
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	A = h
q:
	ao = m.G1
	if ao == 0 {
		n = d
		goto a
	}
	B = A
	C = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
t:
	D = C
u:
	aq = m.G1
	if aq != 0 {
		goto v
	}
	E = 0
w:
	n = E
a:
	ar = m.G1
	if ar == 0 {
		goto x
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
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = O
	e = Q
	j = P
	goto d
b:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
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
	k = X
	goto f
g:
	m.StepsLeft = b - 1
	Z = Fn2065(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		F = e
		G = j
		H = 0
		goto b
	}
	f = Z
	goto h
i:
	switch f {
	case 0:
	default:
		n = f
		goto a
	case 16:
		B = e
		C = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto j
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ad != 0 {
		D = g
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+64))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	t = ae + af<<1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 8
	ah = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	v = *(*int32)(unsafe.Add(a, uint32(ah+ai&(ag<<(uint(u)%32)|aj))))
	w = 16711935
	x = base.I32_rotr(v, int32(24)) & w
	h = base.I32_rotr(v&w, u) | x
	l = x
	goto m
n:
	m.StepsLeft = b - 1
	al = Fn2081(m, c, h)
	a = m.M
	b = m.StepsLeft
	y = 1
	am = m.G1
	if am == y {
		F = h
		G = l
		H = y
		goto b
	}
	d = al
	goto o
p:
	z = base.B2i32(d == 0)
	if d == 0 {
		r = z
		s = d
		goto k
	}
	A = z
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto t
v:
	E = D
	goto w
x:
	m.StepsLeft = b
	return n
}
func Fn1894(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, B, C, D, E, l, F, G, H, d, q, r, I, J, K int32
	var L, N, O, P, n, Q, R, s, f, b, o, S, t, u, v, T int32
	var h, i, U, w, V, W, X, x, Y, Z, g, j, aa, ab, ac, ad int32
	var y, k, ae, z, af, ag, ah, ai, aj, ak, p, al, am, an int32
	e = 0
	A = m.G1
	if A == 2 {
		goto d
	}
	d = l0
	q = e
	r = e
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	n = e
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	f = q
	b = r
	o = e
i:
	S = m.G1
	if S == 0 {
		goto j
	}
	u = o
	v = e
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	h = d
	i = f
m:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(n == w) != 0 {
		goto n
	}
o:
	W = m.G1
	if W == 0 {
		goto p
	}
q:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	Z = m.G1
	if Z == 0 {
		k = i
		goto a
	}
	g = h
	j = i
b:
	aa = m.G1
	if aa == 0 {
		goto t
	}
	y = j
u:
	k = y
a:
	ae = m.G1
	if ae == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 12
	E = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = F
	q = H
	r = G
	goto e
c:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
	m.StepsLeft = c
	return 0
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = P
	goto g
h:
	R = m.G0
	s = R - 32
	m.G0 = s
	f = 7
	b = s
	o = base.B2i32(d == 0)
	goto i
j:
	if o != 0 {
		k = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+93)))
	u = t
	v = t - 109
	goto k
l:
	switch v {
	case 0, 9:
		g = d
		j = f
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto w
	default:
	}
	if u == 186 {
		g = d
		j = f
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16894853
	h = b + 16
	i = 21
	goto m
n:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16826169, h)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		z = 0
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16946083
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(b))) = 16871287
	goto q
r:
	m.StepsLeft = c - 1
	Fn1651(m, 21, 16912702, b)
	a = m.M
	c = m.StepsLeft
	x = 1
	Y = m.G1
	if Y == x {
		z = x
		goto c
	}
	goto s
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if ab != 0 {
		k = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+72))
	y = ac & ad
	goto u
v:
	m.G0 = b + 32
	m.StepsLeft = c
	return k
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, D, E, F, G, H, d, I, J, K, L, b, e, f, q, N int32
	var O, P, Q, R, S, T, g, U, V, h, W, r, X, Y, Z, s int32
	var t, aa, ab, k, ac, ad, u, i, ae, v, af, ag, ah, ai, aj, l int32
	var w, x, y, z, ak, al, am, A, B, an, C, ao, ap, n, o, aq int32
	var ar, as, at, au, av, j, aw, ax, ay int32
	p = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	b = l0
	e = l1
	f = l2
	q = p
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	g = p
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	h = q
g:
	W = m.G1
	if W|h == 0 {
		goto h
	}
	Z = m.G1
	s = 0
	if base.B2i32(Z == s)|base.B2i32(g == s) != 0 {
		goto i
	}
	k = h
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	u = k
l:
	i = u
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto p
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ai)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	l = aj | 514
	if f != 0 {
		goto q
	}
	w = l
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(w)
	x = l
	y = base.B2i32(e == 1)
s:
	if y != 0 {
		goto t
	}
	z = 1
u:
	if z != 0 {
		goto v
	}
	B = b
w:
	an = m.G1
	if an == 0 {
		goto x
	}
	C = B
y:
	ao = m.G1
	if ao == 0 {
		goto z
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
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = I
	e = L
	f = J
	q = K
	goto c
a:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = o
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = n
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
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
	g = T
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(V < 32)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	Y = X & 45
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(Y)
	i = r
	goto m
i:
	t = 0
	m.StepsLeft = c - 1
	aa = Fn1719(m, b, 32, t)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		n = h
		o = t
		goto a
	}
	k = aa
	goto j
k:
	if k != 0 {
		C = b
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = ad
	goto l
n:
	m.StepsLeft = c - 1
	Fn2030(m, i, b)
	a = m.M
	c = m.StepsLeft
	v = 1
	af = m.G1
	if af == v {
		n = i
		o = v
		goto a
	}
	goto o
p:
	x = i
	y = f
	goto s
q:
	w = l & 65491
	goto r
t:
	z = ag
	goto u
v:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	A = b
B:
	B = A
	goto w
A:
	m.StepsLeft = c - 1
	al = Fn1796(m, b, e)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		n = x
		o = 2
		goto a
	}
	A = al
	goto B
x:
	m.StepsLeft = c
	return 0
z:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+18)) = uint8(ap)
	m.StepsLeft = c
	return 7
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, D, E, F, G, d, H, I, J, K, L, N, c, i, o int32
	var j, s, t, O, P, Q, R, S, T, U, u, V, W, v, f, p int32
	var X, Y, w, Z, k, l, x, n, aa, y, ab, z, ac, ad, A, ae int32
	var q, af, ag, g, ah, ai, aj, ak, al, am, an, e, ao, ap, aq int32
	var B, r int64
	_ = Y
	h = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	c = l0
	i = l1
	o = l2
	j = l3
	s = h
	t = h
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	u = h
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	f = s
	p = t
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	k = i
	l = o
	x = h
	n = p
i:
	aa = m.G1
	y = 0
	if x&base.B2i32(aa == y) == y {
		goto j
	}
	q = c
k:
	af = m.G1
	if af == 0 {
		goto l
	}
a:
	ah = m.G1
	if ah == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 24
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = H
	i = I
	o = J
	j = K
	s = N
	t = L
	goto c
o:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 24
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	u = U
	goto e
f:
	W = m.G0
	v = W - 16
	m.G0 = v
	f = v
	p = base.B2i32(i == 0)
	goto g
h:
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn1912(m, i, f+8)
	a = m.M
	b = m.StepsLeft
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if o != 0 {
		goto p
	}
	r = B
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = base.I32_wrap_i64(r)
	l = base.I32_wrap_i64(int64(uint64(r) >> 32))
	x = base.B2i32(w < Z)
	n = w
	goto i
p:
	r = B ^ int64(-9223372036854775807-1)
	goto q
j:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(u == z) != 0 {
		goto r
	}
	A = c
s:
	ae = m.G1
	if ae == 0 {
		goto a
	}
	q = A
	goto k
r:
	m.StepsLeft = b - 1
	ac = Fn1851(m, c, 154, k, j, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto o
	}
	A = ac
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(q)+108)) = n + 1
	ag = *(*int32)(unsafe.Add(a, uint32(q)+104))
	g = ag + n*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto a
m:
	m.G0 = f + 16
	goto n
}
func Fn2504(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, O, P, Q, R, S, c, T, U, V, W, X, Y, Z, l, g int32
	var v, w, x, y, z, aa, ab, ac, ad, ae, af, ag, A, ah, B, n int32
	var C, ai, D, o, E, F, p, G, f, i, q, H, aj, I, ak, r int32
	var j, al, J, K, am, an, k, s, ao, L, ap, aq, ar, N, h, t int32
	var as, u, at, au, av, aw, ax, ay, az, d, aA, aB, aC int32
	e = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	l = l0
	g = l1
	v = e
	w = e
	x = e
	y = e
	z = e
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	A = e
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	D = g
	o = v
	E = w
	F = x
	p = z
h:
	G = l
	f = D
	i = E
	q = F
	H = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto j
	}
	r = G
	j = H
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	k = i
	s = j
m:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(A == L) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	N = k
q:
	h = N
	t = s
b:
	as = m.G1
	if as == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 28
	S = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = T
	g = U
	v = Z
	w = V
	x = W
	y = X
	z = Y
	goto d
s:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 28
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	A = ag
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B&128 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B | 128
	n = *(*int32)(unsafe.Add(a, uint32(g)+24))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C <= 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	D = n + 52
	o = ai
	E = C
	F = 0
	p = n
	goto h
j:
	I = *(*int32)(unsafe.Add(a, uint32(f-36)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+29)))
	r = I
	j = base.B2i32(ak&64 == 0)
	goto k
l:
	if j != 0 {
		h = i
		t = j
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	K = base.B2i32(J&4 == 0)
	if J&4 == 0 {
		h = i
		t = K
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	s = K
	goto m
n:
	m.StepsLeft = b - 1
	Fn2488(m, o, r, k, 64)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto s
	}
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	N = ar
	goto q
r:
	u = q + 1
	at = base.B2i32(u < h)
	if u < h {
		G = at
		f = f + 48
		i = h
		q = u
		H = t
		goto i
	}
	goto a
	goto a
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, B, C, p, q, r, D, i, s, E, j, t, F, f, u int32
	var h, v, w, k, x, e, y, G, g, H, l, I, J, K, z, A int32
	var n, c int32
	var L int64
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o != B {
		c = d
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if C&130 == 0 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if p&88 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r&3 == 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if D != o {
		c = d
		goto a
	}
	if p&24 == 0 {
		goto d
	}
	if r&2 != 0 {
		c = d
		goto a
	}
d:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if L&l2 != 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = int32(*(*int8)(unsafe.Add(a, uint32(E+i*12)+5)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	f = Fn2385(m, F)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u != 0 {
		goto g
	}
	if f == 0 {
		goto b
	}
	k = f
h:
	if k < 66 {
		goto b
	}
	if k != 66 {
		goto i
	}
	if j != 66 {
		c = d
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if x != 0 {
		goto j
	}
k:
	n = 1
e:
	c = n
a:
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	h = Fn2385(m, u)
	a = m.M
	b = m.StepsLeft
	if f < 65 {
		goto f
	}
	if h < 65 {
		goto f
	}
	v = 67
	if base.B2i32(uint32(f) < uint32(v))&base.B2i32(uint32(h) < uint32(v)) != 0 {
		goto b
	}
	if 66 < j {
		goto b
	}
	c = d
	goto a
f:
	if h < 65 {
		goto l
	}
	w = h
m:
	k = w | 64
	goto h
l:
	w = f
	goto m
i:
	if 66 < j {
		goto b
	}
	c = d
	goto a
j:
	e = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if y == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*int16)(unsafe.Add(a, uint32(g+G))))
	if H == i {
		goto p
	}
	z = g + 2
	if y<<1 != z {
		g = z
		goto o
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A != 0 {
		e = A
		goto n
	}
	goto k
p:
	l = 0
	if g == l {
		n = l
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	if I&128 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(J+g+2))))
	if K <= 20 {
		goto c
	}
	n = l
	goto e
}
func Fn2559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, x, l, n, y, o, z, A, B, C, p, D, E, f, g int32
	var q, c, r, s, h, d, i, F, t, u, G, j, v, H, I, w int32
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	e = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 176 {
		goto j
	}
	l = k
k:
	n = l & 255
	if n != 177 {
		goto l
	}
	o = l0
m:
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < 2 {
		f = l0
		goto d
	}
	if k != 139 {
		goto n
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = C
p:
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D+e<<4)+8))
	f = E
d:
	m.StepsLeft = b - 1
	g = Fn2385(m, f)
	a = m.M
	b = m.StepsLeft
	q = l2 + e
	c = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if c < 65 {
		goto e
	}
	if g < 65 {
		goto e
	}
	if c == 65 {
		goto a
	}
	r = 67
	if base.B2i32(uint32(c) < uint32(r))&base.B2i32(uint32(g) < uint32(r)) == 0 {
		goto f
	}
a:
	I = 65
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
b:
	w = e + 1
	if w != l1 {
		e = w
		goto i
	}
	goto h
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	l = x
	goto k
l:
	if n != 139 {
		f = l0
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = y
	goto m
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if B != 139 {
		p = l0
		goto p
	}
	goto o
f:
	h = 0
	d = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(i-173) {
		goto r
	}
	if i == 174 {
		goto s
	}
	v = h
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = v
	d = H
	goto q
e:
	if g < 65 {
		goto u
	}
	s = g
v:
	if s&-65 == 1 {
		goto a
	}
	if c == 65 {
		goto a
	}
	goto f
u:
	s = c
	goto v
r:
	if i == 176 {
		goto w
	}
	t = i
x:
	u = t & 255
	switch u - 154 {
	case 0, 2:
		goto y
	case 1:
		goto z
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto b
	case 14:
		goto A
	default:
	}
	if u != 118 {
		goto b
	}
	j = base.B2i32(h == 0) & base.B2i32(c == 66)
c:
	if j == 0 {
		goto b
	}
	goto a
A:
	if c < 67 {
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	j = int32(uint32(G) >> 15)
	goto c
z:
	j = h ^ 1
	goto c
y:
	j = base.B2i32(66 < c)
	goto c
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	t = F
	goto x
s:
	v = 1
	goto t
}
func Fn2706(m *base.Module, l0 int32) {
	a := m.M
	var t, u, d, g, v, w, h, x, y, b, e, f, i, z, A, B int32
	var j, k, C, l, n, D, o, E, F, G, H, I, p, q, J int32
	var c, r, s int64
	var K float64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if u == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h-10000) < 4294952583 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = x
	e = h
	f = y
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if i&1 == 0 {
		goto e
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	return
a:
	return
e:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(A)
	B = base.B2i32(b < 3)
	if b < 3 {
		goto f
	}
	j = b
g:
	k = 306001
	C = base.I32_div_s(j*k+k, int32(10000))
	l = e - B
	n = 100
	D = base.I32_div_u_s(l*36525+172251900, n)
	o = (l + 4800) & 65535
	E = base.I32_div_u_s(o, n)
	F = base.I32_div_u_s(o, int32(400))
	r = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(f+C+D-E+F+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = base.I64_extend_i32_s(H*60000+I*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(K, float64(1000)), float64(0.5))) + r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	J = i&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(l0))) = s - base.I64_extend_i32_s(p*60000)
	goto a
c:
	d = 1
	g = 2000
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if v == 0 {
		b = d
		e = g
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 24 {
		b = d
		e = g
		f = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	b = d
	e = g
	f = 2
	goto b
f:
	j = b + 12
	goto g
}
func Fn2905(m *base.Module, l0 int32) int32 {
	t := m.StepsLeft
	a := m.M
	var aS, k, A, l, P, aT, n, b, aU, Q, o, R, B, S, T, U int32
	var c, d, C, V, W, X, D, Y, p, Z, u, aa, E, ab, ac, F int32
	var v, ad, ae, af, ag, ah, ai, aV, aj, e, aW, q, f, g, G, ak int32
	var al, am, H, an, r, ao, w, ap, I, aq, ar, J, x, as, at, au int32
	var av, aw, ax, aX, ay, h, aY, az, i, K, aA, aB, aC, L, aD, s int32
	var aE, y, aF, N, aG, aH, O, z, aI, aJ, aK, aL, aM, aN, aZ, aO int32
	var j, a0 int32
	var aP, a1, aQ, aR, a2, a3 int64
	aS = m.G0
	k = aS - 16
	m.G0 = k
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	B = R & 255
	if 0 <= R {
		goto g
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	T = S & 255
	if 0 <= S {
		goto h
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if 0 <= U {
		goto i
	}
	c = o + 1
	d = k + 8
	C = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= C {
		goto j
	}
	V = 255
	W = C & V
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	D = X & V
	if 0 <= X {
		goto k
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	p = (Y&127 | W<<14) & 2080895
	if 0 <= Y {
		goto l
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	u = (D<<14 | Z&127) & 2080895
	if 0 <= Z {
		goto m
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	E = aa | p<<14
	ab = base.I32_extend8_s(aa)
	if 0 <= ab {
		goto n
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	F = ac&255 | u<<14
	v = u | p<<7
	if 0 <= ac {
		goto o
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ae = ad&255 | E<<14
	if 0 <= ad {
		goto p
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ah = ag&255 | F<<14
	ai = ae & 2080895
	if 0 <= ag {
		goto q
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ah<<8&532709120|(aV|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|v<<4)<<32
	e = 9
a:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aW & 2147483647
	q = (e + 1) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	f = q + o
	g = l0 + 24
	G = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= G {
		goto r
	}
	ak = 255
	al = G & ak
	am = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	H = am & ak
	if 0 <= am {
		goto s
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	r = (an&127 | al<<14) & 2080895
	if 0 <= an {
		goto t
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	w = (H<<14 | ao&127) & 2080895
	if 0 <= ao {
		goto u
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	I = ap | r<<14
	aq = base.I32_extend8_s(ap)
	if 0 <= aq {
		goto v
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	J = ar&255 | w<<14
	x = w | r<<7
	if 0 <= ar {
		goto w
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	at = as&255 | I<<14
	if 0 <= as {
		goto x
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	aw = av&255 | J<<14
	ax = at & 2080895
	if 0 <= av {
		goto y
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ay = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aw<<8&532709120|(aX|ax<<(uint(ay)%32))) | base.I64_extend_i32_u(int32(uint32(aq)>>3)&ay|x<<4)<<32
	h = 9
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = h + aY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.G0 = k + 16
	m.StepsLeft = t
	return a0
z:
	aP = 2147483393
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	aQ = a1 + base.I64_extend_i32_s(n+1)
	if aP <= aQ {
		goto A
	}
	aR = aQ
B:
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(aR)
	i = k + 8
	K = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= K {
		goto C
	}
	aA = 255
	aB = K & aA
	aC = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	L = aC & aA
	if 0 <= aC {
		goto D
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	s = (aD&127 | aB<<14) & 2080895
	if 0 <= aD {
		goto E
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	y = (L<<14 | aE&127) & 2080895
	if 0 <= aE {
		goto F
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	N = aF | s<<14
	aG = base.I32_extend8_s(aF)
	if 0 <= aG {
		goto G
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	O = aH&255 | y<<14
	z = y | s<<7
	if 0 <= aH {
		goto H
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	aJ = aI&255 | N<<14
	if 0 <= aI {
		goto I
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	aM = aL&255 | O<<14
	aN = aJ & 2080895
	if 0 <= aL {
		goto J
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aO = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<8&532709120|(aZ|aN<<(uint(aO)%32))) | base.I64_extend_i32_u(int32(uint32(aG)>>3)&aO|z<<4)<<32
	j = 9
c:
	a2 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	a3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2 + a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + l + n
	goto e
f:
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if l < P {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto e
K:
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	n = 0
M:
	t--
	if t < 0 {
		t = base.StepsOut(m, t)
	}
	b = n + (aT + l)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aU != 0 {
		goto z
	}
	Q = n + 1
	if l-P+Q != 0 {
		n = Q
		goto M
	}
	goto L
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	q = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B<<7&16256 | T
	q = 3
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T<<7&16256 | B<<14&2080768 | U
	q = 4
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C) & 255
	e = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(W<<7&16256 | D)
	e = 2
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | D<<7&16256)
	e = 3
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(u | p<<7)
	e = 4
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(E|u<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	e = 5
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
	e = 6
	goto a
p:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae&-266354561|F<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
	e = af
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
	e = 8
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(G) & 255
	h = 1
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(al<<7&16256 | H)
	h = 2
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(r | H<<7&16256)
	h = 3
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(w | r<<7)
	h = 4
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|w<<7) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	h = 5
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|I<<7&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	h = 6
	goto b
x:
	au = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(at&-266354561|J<<(uint(au)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>11))<<32
	h = au
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aw&-266354561|ax<<7) | base.I64_extend_i32_u(int32(uint32(x)>>4))<<32
	h = 8
	goto b
A:
	aR = aP
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(K) & 255
	j = 1
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aB<<7&16256 | L)
	j = 2
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(s | L<<7&16256)
	j = 3
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(y | s<<7)
	j = 4
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|y<<7) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	j = 5
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O|N<<7&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
	j = 6
	goto c
I:
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aJ&-266354561|O<<(uint(aK)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(z)>>11))<<32
	j = aK
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM&-266354561|aN<<7) | base.I64_extend_i32_u(int32(uint32(z)>>4))<<32
	j = 8
	goto c
}
func Fn3074(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, P, Q, R, S, T, i, U, V, W, b, z, A, X, Y, Z int32
	var aa, ab, ac, ad, e, ae, B, j, d, af, C, D, ag, k, l, E int32
	var F, n, o, ah, G, ai, aj, H, I, ak, J, K, f, al, am, p int32
	var an, q, ao, ap, L, N, r, O, aq, g, s, t, ar, as, at, u int32
	var v, w, x, au, av, aw, ax, ay, az, y, aA, aB, aC int32
	h = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	b = l0
	z = h
	A = h
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	e = h
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	j = z
	d = A
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	n = j
	o = d
j:
	ah = m.G1
	G = 0
	if base.B2i32(ah == G)|base.B2i32(e == G) != 0 {
		goto k
	}
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	H = n
	I = o
n:
	ak = m.G1
	if ak != 0 {
		goto o
	}
	J = b + 12
p:
	K = H
	f = J
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	p = K
s:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	L = b
u:
	N = L
	r = p
	O = f
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	g = N
	s = r
	t = O
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(e == 2) != 0 {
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
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = U
	z = V
	A = W
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 12
	m.StepsLeft = c
	return 0
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	e = ad
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B & 8192
	d = B
	goto h
i:
	if j == 0 {
		goto A
	}
	k = d & 4161536
	if k != 0 {
		H = k
		I = d
		goto n
	}
	l = k
B:
	if b == 0 {
		g = b
		s = l
		t = d
		goto b
	}
	if d&2048|b&3 != 0 {
		g = b
		s = l
		t = d
		goto b
	}
	E = 2
	F = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		N = b
		r = E
		O = F
		goto v
	}
	n = E
	o = F
	goto j
A:
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = base.B2i32(C == 0)
	if C == 0 {
		l = D
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	K = D
	f = ag
	goto q
k:
	m.StepsLeft = c - 1
	Fn7557(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = b
		v = n
		w = o
		x = 0
		goto a
	}
	goto l
m:
	m.StepsLeft = c
	return 2
o:
	J = I
	goto p
r:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	p = am
	goto s
t:
	q = 1
	m.StepsLeft = c - 1
	ao = Fn3075(m, b, q)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == q {
		u = b
		v = p
		w = f
		x = q
		goto a
	}
	L = ao
	goto u
w:
	m.StepsLeft = c
	return r
x:
	m.StepsLeft = c - 1
	Fn4096(m, g)
	a = m.M
	c = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = g
		v = s
		w = t
		x = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, G, H, I, J, K, p, L, N, O, d, g, c, P, Q, R int32
	var S, T, U, V, e, W, X, t, u, Y, v, Z, w, x, aa, ab int32
	var y, ac, z, ad, A, k, f, ae, l, af, ag, B, ah, C, ai, n int32
	var aj, ak, al, o, am, an, ao, D, ap, q, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, r, az, aA, aB int32
	s = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	d = l0
	g = l1
	c = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	e = s
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	t = base.B2i32(2 <= uint32(d))
g:
	if t != 0 {
		goto h
	}
	u = 1
i:
	if u != 0 {
		goto j
	}
	q = d
	E = g
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(e == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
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
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = L
	g = N
	c = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	e = V
	goto e
f:
	t = s
	goto g
h:
	u = W
	goto i
j:
	Y = m.G1
	if d != 0 {
		goto o
	}
	v = 1
p:
	if v != 0 {
		goto q
	}
	z = d
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = z
	f = g
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	C = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = C
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	D = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	q = D
	E = f
	goto k
o:
	v = Y
	goto p
q:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(e == w) != 0 {
		goto F
	}
	y = d
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	z = y
	goto r
F:
	x = 1
	m.StepsLeft = b - 1
	aa = Fn3107(m, c, x)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == x {
		h = d
		i = g
		j = 0
		goto a
	}
	y = aa
	goto G
H:
	m.StepsLeft = b
	return c
s:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	k = A
	f = base.B2i32(A&1 == 0)
	goto t
u:
	if f != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn3107(m, c, l)
	a = m.M
	b = m.StepsLeft
	B = 1
	ah = m.G1
	if ah == B {
		h = l
		i = f
		j = B
		goto a
	}
	C = ag
	goto x
y:
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	ak = Fn5894(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = f
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn3107(m, c, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = f
		j = 3
		goto a
	}
	D = an
	goto D
E:
	m.StepsLeft = b
	return c
l:
	F = 1
	m.StepsLeft = b - 1
	Fn8594(m, q, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = q
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3203(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, F, G, H, I, J, j, K, L, N, d, k, l, O, P, Q int32
	var R, S, T, U, n, V, s, W, X, b, Y, g, Z, t, aa, o int32
	var ab, ac, u, ad, p, ae, v, af, w, f, ag, x, ah, ai, y, h int32
	var q, z, A, aj, B, e, ak, C, D, E, al, am, an, ao, ap, aq int32
	var r, ar, as, at int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	d = l0
	k = i
	l = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	n = i
f:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(n == s) != 0 {
		goto g
	}
	b = k
h:
	Y = m.G1
	if Y != 0 {
		goto i
	}
	g = b & 1
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	o = g
l:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	p = o
n:
	ae = m.G1
	if ae == 0 {
		f = p
		goto o
	}
	v = p
p:
	af = m.G1
	if af != 0 {
		goto q
	}
	w = b >> 1
r:
	f = w
o:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	B = b
t:
	e = B
a:
	ak = m.G1
	if ak == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = c
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = K
	k = L
	l = N
	goto d
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	n = U
	goto f
g:
	m.StepsLeft = c - 1
	W = Fn3204(m, d)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		C = k
		D = l
		E = 0
		goto b
	}
	b = W
	goto h
i:
	g = l
	goto j
k:
	if g != 0 {
		v = g
		goto p
	}
	if b == 0 {
		e = b
		goto a
	}
	if b&2 != 0 {
		e = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = base.B2i32(t&31 != 10)
	if t&31 != 10 {
		e = b
		goto a
	}
	o = aa
	goto l
m:
	m.StepsLeft = c - 1
	ac = Fn5894(m, b)
	a = m.M
	c = m.StepsLeft
	u = 1
	ad = m.G1
	if ad == u {
		C = b
		D = o
		E = u
		goto b
	}
	p = ac
	goto n
q:
	w = v
	goto r
s:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&8192 != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	y = ah
	h = ai
w:
	q = 2
	if h == 0 {
		e = q
		goto a
	}
	if f < 0 {
		goto x
	}
	if h <= f {
		e = q
		goto a
	}
	A = f
y:
	aj = *(*int32)(unsafe.Add(a, uint32(y+A<<2)))
	B = aj
	goto t
v:
	y = d + 12
	h = int32(uint32(x)>>15) & 127
	goto w
x:
	z = h + f
	if 0 <= z {
		A = z
		goto y
	}
	e = q
	goto a
u:
	m.StepsLeft = c
	return e
}
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, x, f, y, z, g, A, B, C, D, E, F, G, h, H, I int32
	var J int32
	i = m.G1
	if i == 2 {
		goto a
	}
	c = l0
	d = l1
b:
	q = m.G1
	r = m.G1
	if r == 2 {
		goto c
	}
	f = 0
d:
	if base.B2i32(q == 0)|base.B2i32(f == 0) != 0 {
		goto e
	}
	g = c
f:
	A = m.G1
	if A == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = m.G2
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l - 8
	n = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = o
	d = p
	goto b
h:
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F + 4
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 8
	m.StepsLeft = b
	return 0
c:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = x
	goto d
e:
	m.StepsLeft = b - 1
	y = Fn3312(m, c, d, 3697)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto h
	}
	g = y
	goto f
g:
	m.StepsLeft = b
	return g
}
func Fn3371(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aG, aH, aI, aJ, aK, k, aL, aM, aN, aO, c, ab, ac, z, aP int32
	var aQ, aR, aS, aT, aU, aV, l, aW, ad, n, o, aX, ae, A, aY, af int32
	var ag, aZ, a0, a1, a2, a3, p, a4, a5, a6, a7, B, C, q, ah, a8 int32
	var a9, ba, bb, bc, bd, be, ai, bf, bg, d, D, E, bh, aj, F, bi int32
	var bj, ak, bk, bl, bm, bn, bo, bp, bq, r, br, bs, bt, al, bu, am int32
	var bv, an, ao, e, f, g, bw, ap, bx, G, by, bz, bA, bB, bC, s int32
	var bD, bE, bF, bG, H, I, t, aq, bH, bI, bJ, bK, bL, bM, bN, ar int32
	var bO, bP, h, J, K, bQ, as, L, bR, bS, at, bT, bU, bV, bW, bX int32
	var bY, bZ, u, b0, b1, b2, au, av, b3, aw, b4, v, b5, b6, ax, ay int32
	var b7, b8, az, aA, N, O, aB, aC, b9, P, ca, cb, cc, cd, ce, w int32
	var cf, cg, ch, ci, Q, R, S, aD, cj, ck, cl, cm, cn, co, cp, aE int32
	var cq, cr, i, T, U, cs, aF, V, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, x, cC, cD, cE, cF, cG, W, cH, cI, cJ, X, Y, Z, aa, cK int32
	var cL, cM, cN, cO, cP, y, cQ, cR, cS int32
	_ = ct
	j = 0
	aG = m.G1
	if aG == 2 {
		goto e
	}
	c = l0
	ab = j
	ac = j
	z = j
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	l = j
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	n = ab
	o = ac
j:
	aX = m.G1
	if n != 0 {
		goto k
	}
	ae = 1
l:
	A = 0
	aY = m.G1
	if base.B2i32(aY == A)|base.B2i32(l == A) != 0 {
		goto m
	}
	af = A
n:
	if af != 0 {
		goto o
	}
	am = o
p:
	bv = m.G1
	if bv == 0 {
		goto q
	}
	e = n
	f = am
	g = z
r:
	bw = m.G1
	ap = 0
	if g&base.B2i32(bw == ap) == ap {
		goto s
	}
	ay = e
t:
	b7 = m.G1
	b8 = m.G1
	if b8 != 0 {
		goto u
	}
	az = c + 48
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	N = aA
	O = az
	aB = base.B2i32(aA == 0)
v:
	if aB != 0 {
		goto w
	}
	aC = 1
x:
	if aC != 0 {
		goto y
	}
z:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = aL
	ab = aO
	ac = aN
	z = aM
	goto f
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aa
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	m.StepsLeft = b
	return
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	l = aV
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, uint32(c+68)))
	n = base.B2i32(ad == 0)
	o = ad
	goto j
k:
	ae = aX
	goto l
m:
	af = ae
	goto n
o:
	ag = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	B = o
	C = 1799
	q = c
	ah = ag
D:
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	ai = ag
F:
	bf = m.G1
	if bf == 0 {
		goto G
	}
	D = C
	E = ah
H:
	bh = m.G1
	aj = 0
	if base.B2i32(bh == aj)|base.B2i32(ai == aj) != 0 {
		goto I
	}
	ak = q
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		X = n
		Y = o
		Z = z
		aa = 0
		goto a
	}
	am = al
	goto p
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = a4
	C = a5
	q = a6
	ah = a7
	goto D
L:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	al = 0
	goto b
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ai = be
	goto F
G:
	bg = m.G0
	d = bg - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	D = d + 8
	E = d
	goto H
I:
	F = 0
	m.StepsLeft = b - 1
	bi = Fn7472(m, B, 4151, F, D, F)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto L
	}
	ak = bi
	goto J
K:
	m.G0 = E + 16
	al = ak
	goto b
q:
	an = c + 52
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	f = an
	g = base.B2i32(ao == 0)
	goto r
s:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
	aw = e
N:
	b4 = m.G1
	if b4 == 0 {
		goto O
	}
	ax = aw
P:
	ay = ax
	goto t
M:
	G = 0
	by = m.G1
	if by == 2 {
		goto Q
	}
	H = e
	I = 1800
	t = G
	aq = G
R:
	bH = m.G1
	if bH == 2 {
		goto S
	}
	ar = G
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	J = I
	K = aq
V:
	bQ = m.G1
	as = 0
	if base.B2i32(bQ == as)|base.B2i32(ar == as) != 0 {
		goto W
	}
	at = t
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	av = 1
	b3 = m.G1
	if b3 == av {
		X = e
		Y = f
		Z = g
		aa = av
		goto a
	}
	aw = au
	goto N
Q:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bD
	I = bE
	t = bF
	aq = bG
	goto R
Z:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = L
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = K
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	au = 0
	goto c
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ar = bN
	goto T
U:
	bP = m.G0
	h = bP - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	J = h + 8
	K = h
	goto V
W:
	L = 0
	m.StepsLeft = b - 1
	bR = Fn7472(m, H, 4151, L, J, L)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Z
	}
	at = bR
	goto X
Y:
	m.G0 = K + 16
	au = at
	goto c
O:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v+20)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if !(5 <= uint32(b6)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ax = v
	goto P
u:
	N = ay
	O = f
	aB = g
	goto v
w:
	aC = b7
	goto x
y:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 2) != 0 {
		goto aa
	}
ab:
	cG = m.G1
	if cG == 0 {
		goto ac
	}
ad:
	goto z
aa:
	P = 0
	ca = m.G1
	if ca == 2 {
		goto ae
	}
	Q = N
	R = 1801
	S = P
	aD = P
af:
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	aE = P
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
	T = R
	U = aD
aj:
	cs = m.G1
	aF = 0
	if base.B2i32(cs == aF)|base.B2i32(aE == aF) != 0 {
		goto ak
	}
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cF = m.G1
	if cF == 1 {
		X = N
		Y = O
		Z = g
		aa = 2
		goto a
	}
	goto ab
ae:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Q = cf
	R = cg
	S = ch
	aD = ci
	goto af
an:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = V
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	goto d
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aE = cp
	goto ah
ai:
	cr = m.G0
	i = cr - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	T = i + 8
	U = i
	goto aj
ak:
	V = 0
	m.StepsLeft = b - 1
	ct = Fn7472(m, Q, 4151, V, T, V)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto an
	}
	goto al
am:
	m.G0 = U + 16
	goto d
ac:
	W = *(*int32)(unsafe.Add(a, uint32(O)))
	cH = *(*int32)(unsafe.Add(a, uint32(W+20)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if !(5 <= uint32(cI)) {
	}
	m.StepsLeft = b - 1
	Fn4608(m, cH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, W)
	a = m.M
	b = m.StepsLeft
	goto ad
A:
	m.StepsLeft = b - 1
	Fn4608(m, c)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn3618(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aB, aC, aD, aE, aF, A, aG, aH, aI, h, S, d, aJ, aK, aL int32
	var aM, aN, aO, aP, e, aQ, aR, T, c, aS, U, aT, aU, i, aV, aW int32
	var B, aX, aY, aZ, a0, a1, V, a2, a3, j, W, a4, a5, a6, a7, a8 int32
	var a9, ba, X, bb, bc, C, bd, Y, be, bf, Z, bg, bh, bi, bj, bk int32
	var bl, bm, aa, bn, bo, bp, ab, ac, bq, D, br, bs, k, bt, l, bu int32
	var f, bv, bw, bx, by, bz, n, bA, bB, bC, bD, o, ad, ae, af, bE int32
	var bF, bG, bH, bI, bJ, bK, ag, bL, bM, E, ah, ai, aj, ak, al, bN int32
	var p, bO, am, q, an, r, bP, ao, bQ, ap, aq, ar, as, at, bR, F int32
	var G, bS, au, bT, bU, bV, bW, bX, bY, bZ, b0, s, b1, b2, b3, b4 int32
	var av, b5, b6, H, I, b7, aw, b8, b9, ca, cb, cc, t, cd, ce, cf int32
	var cg, J, K, L, ax, ch, ci, cj, ck, cl, cm, cn, ay, co, cp, g int32
	var N, O, cq, az, P, cr, cs, ct, cu, cv, cw, cx, cy, cz, u, cA int32
	var cB, cC, cD, cE, cF, v, cG, cH, Q, cI, aA, cJ, cK, w, x, y int32
	var cL, cM, cN, cO, cP, cQ, R, cR, cS, cT int32
	_ = cr
	z = 0
	aB = m.G1
	if aB == 2 {
		goto h
	}
	h = l0
	S = z
	d = z
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	e = z
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	c = S
m:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(e == U) != 0 {
		goto n
	}
	i = h
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	D = i
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	k = D
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	l = k
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	av = l
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	H = av
	I = d
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	cE = m.G1
	if cE == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = aG
	S = aI
	d = aH
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = x
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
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
	e = aP
	goto k
l:
	aR = m.G0
	T = aR - 16
	m.G0 = T
	c = T
	goto m
n:
	m.StepsLeft = b - 1
	aT = Fn3559(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		w = h
		x = d
		y = 0
		goto a
	}
	i = aT
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	goto q
r:
	B = 0
	aX = m.G1
	if aX == 2 {
		goto F
	}
	j = B
	W = B
G:
	a4 = m.G1
	if a4 == 2 {
		goto H
	}
	X = B
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	C = W
K:
	bd = m.G1
	Y = 0
	if base.B2i32(bd == Y)|base.B2i32(X == Y) != 0 {
		goto L
	}
	Z = j
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = 1
	bq = m.G1
	if bq == ac {
		w = i
		x = d
		y = ac
		goto a
	}
	D = ab
	goto s
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	j = a2
	W = a3
	goto G
O:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = j
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = C
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ab = 0
	goto b
H:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	X = ba
	goto I
J:
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	C = bc
	goto K
L:
	m.StepsLeft = b - 1
	be = Fn3056(m, C, j)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto O
	}
	Z = be
	goto M
N:
	ab = Z
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	k = bs
	goto u
v:
	if k != 0 {
		av = k
		goto z
	}
	l = c + 4
	goto w
x:
	f = 0
	bv = m.G1
	if bv == 2 {
		goto P
	}
	o = l
	ad = f
	ae = f
	af = f
Q:
	bE = m.G1
	if bE == 2 {
		goto R
	}
	ag = f
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	am = f
	q = ad
	an = ae
	r = af
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	G = an
W:
	bS = m.G1
	au = 0
	if base.B2i32(bS == au)|base.B2i32(ag == au) != 0 {
		goto X
	}
c:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
d:
	b4 = m.G1
	if b4 == 1 {
		w = l
		x = d
		y = 2
		goto a
	}
	goto y
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = bA
	ad = bD
	ae = bB
	af = bC
	goto Q
Z:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	goto d
R:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ag = bK
	goto S
T:
	bM = m.G0
	E = bM - 16
	m.G0 = E
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if ai != 0 {
		p = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		p = ak
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(al+12)))
	p = bN
e:
	bO = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	am = base.B2i32(p != bO)
	q = E
	an = p
	r = ah
	goto U
V:
	if am == 0 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	if aq != 0 {
		F = aq
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		F = as
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(at+12)))
	F = bR
f:
	G = F
	goto W
aa:
	ao = r + 48
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	goto c
X:
	m.StepsLeft = b - 1
	Fn9079(m, G, r, o)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto Z
	}
	goto c
Y:
	m.G0 = q + 16
	goto d
A:
	b6 = *(*int32)(unsafe.Add(a, _consts[36]))
	H = b6
	I = c + 8
	goto B
C:
	aw = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	J = H
	K = 1910
	L = I
	ax = aw
ac:
	ch = m.G1
	if ch == 2 {
		goto ad
	}
	ay = aw
ae:
	co = m.G1
	if co == 0 {
		goto af
	}
	N = K
	O = ax
ag:
	cq = m.G1
	az = 0
	if base.B2i32(cq == az)|base.B2i32(ay == az) != 0 {
		goto ah
	}
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		w = H
		x = I
		y = 3
		goto a
	}
	goto D
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = cd
	K = ce
	L = cf
	ax = cg
	goto ac
ak:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = P
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	goto g
ad:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ay = cn
	goto ae
af:
	cp = m.G0
	g = cp - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	N = g + 8
	O = g
	goto ag
ah:
	P = 0
	m.StepsLeft = b - 1
	cr = Fn7472(m, J, 4151, P, N, P)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ak
	}
	goto ai
aj:
	m.G0 = O + 16
	goto g
E:
	cF = *(*int32)(unsafe.Add(a, _consts[11]))
	if cF == 0 {
		goto al
	}
am:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return cK
al:
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	cG = *(*int32)(unsafe.Add(a, uint32(v+184)))
	cH = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if cG == cH {
	}
	Q = v + 48
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = cI - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aA
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cJ == 0 {
		goto an
	}
ao:
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto ao
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, P, k, g, h, Q int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, R, d, n, aI, aJ, aK int32
	var S, x, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, e, p, T, y int32
	var aU, aV, aW, aX, aY, aZ, a0, z, a1, a2, q, a3, U, a4, a5, c int32
	var a6, A, a7, a8, V, a9, ba, W, bb, X, Y, Z, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, B, bl, aa, i, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, C, D, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, ab, ac, bG, bH, ad, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, ae, af, bS, F, bT, G, bU, ag, H, bV, ah int32
	var bW, bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, aj int32
	var ca, cb, ak, al, I, cc, am, cd, ce, cf, cg, ch, ci, cj, an, ck int32
	var cl, cm, cn, co, cp, cq, ao, cr, J, K, L, N, O, cs, ct, cu int32
	var cv, cw, cx, j, cy, cz, cA int32
	ap = m.G1
	if ap == 2 {
		goto g
	}
	P = l0
	k = l1
	g = l2
	h = l3
	Q = l4
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = 0
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	d = P
	n = Q
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(l == S) != 0 {
		goto o
	}
	aa = n
p:
	i = aa
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	s = g
	t = h
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	F = s
t:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	G = F & -3
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = d
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = H
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = au
	k = av
	g = aw
	h = ax
	Q = ay
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto j
k:
	aH = m.G0
	R = aH - 16
	m.G0 = R
	d = R
	n = 2
	goto l
m:
	switch g {
	case 0:
		i = n
		goto d
	case 1:
		goto D
	default:
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aJ
	goto d
o:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	e = g
	p = h
	T = x
	y = x
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	z = x
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	q = T
J:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	c = q
L:
	a6 = m.G1
	if a6 != 0 {
		goto M
	}
	A = base.B2i32(e <= 0)
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
b:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		J = d
		K = g
		L = h
		N = n
		O = 0
		goto a
	}
	aa = B
	goto p
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aQ
	p = aT
	T = aR
	y = aS
	goto F
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	B = 0
	goto c
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	q = a2
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn3056(m, q, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		X = q
		Y = y
		Z = 0
		goto e
	}
	c = a4
	goto L
M:
	A = y
	goto N
O:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3060(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		X = c
		Y = A
		Z = V
		goto e
	}
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
T:
	B = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = bn
	t = d + 12
	goto r
s:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	v = s
	C = 141
	D = 1
	E = t
V:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ab = 0
X:
	if base.B2i32(by == 0)|base.B2i32(ab == 0) != 0 {
		goto Y
	}
	ad = v
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 1
	bS = m.G1
	if bS == af {
		J = d
		K = s
		L = t
		N = i
		O = af
		goto a
	}
	F = ae
	goto t
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bu
	C = bv
	D = bw
	E = bx
	goto V
ab:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ae = 0
	goto f
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ab = bF
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn8642(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		goto ab
	}
	ad = bG
	goto Z
aa:
	ae = ad
	goto f
u:
	G = F
	goto v
w:
	if G != 0 {
		ao = d
		goto B
	}
	ag = k + 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	H = ag
	goto x
y:
	ah = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ai = ah
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	aj = ah
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	I = ai
ah:
	cc = m.G1
	am = 0
	if base.B2i32(cc == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 1 {
		J = H
		K = G
		L = t
		N = i
		O = 2
		goto a
	}
	goto z
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ai = b2
	goto ad
am:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + an
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	goto al
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto af
ag:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	I = al
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8849(m, I, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = ao + 16
	m.StepsLeft = b
	return 2
}
func Fn3726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, P, k, g, h, Q int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, R, d, n, aI, aJ, aK int32
	var S, x, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, e, p, T, y int32
	var aU, aV, aW, aX, aY, aZ, a0, z, a1, a2, q, a3, U, a4, a5, c int32
	var a6, A, a7, a8, V, a9, ba, W, bb, X, Y, Z, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, B, bl, aa, i, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, C, D, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, ab, ac, bG, bH, ad, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, ae, af, bS, F, bT, G, bU, ag, H, bV, ah int32
	var bW, bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, aj int32
	var ca, cb, ak, al, I, cc, am, cd, ce, cf, cg, ch, ci, cj, an, ck int32
	var cl, cm, cn, co, cp, cq, ao, cr, J, K, L, N, O, cs, ct, cu int32
	var cv, cw, cx, j, cy, cz, cA int32
	ap = m.G1
	if ap == 2 {
		goto g
	}
	P = l0
	k = l1
	g = l2
	h = l3
	Q = l4
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = 0
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	d = P
	n = Q
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(l == S) != 0 {
		goto o
	}
	aa = n
p:
	i = aa
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	s = g
	t = h
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	F = s
t:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	G = base.B2i32(F&-3 == 0)
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = d
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = H
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = au
	k = av
	g = aw
	h = ax
	Q = ay
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto j
k:
	aH = m.G0
	R = aH - 16
	m.G0 = R
	d = R
	n = 2
	goto l
m:
	switch g {
	case 0:
		i = n
		goto d
	case 1:
		goto D
	default:
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aJ
	goto d
o:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	e = g
	p = h
	T = x
	y = x
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	z = x
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	q = T
J:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	c = q
L:
	a6 = m.G1
	if a6 != 0 {
		goto M
	}
	A = base.B2i32(e <= 0)
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
b:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		J = d
		K = g
		L = h
		N = n
		O = 0
		goto a
	}
	aa = B
	goto p
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aQ
	p = aT
	T = aR
	y = aS
	goto F
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	B = 0
	goto c
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	q = a2
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn3056(m, q, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		X = q
		Y = y
		Z = 0
		goto e
	}
	c = a4
	goto L
M:
	A = y
	goto N
O:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3060(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		X = c
		Y = A
		Z = V
		goto e
	}
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
T:
	B = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = bn
	t = d + 12
	goto r
s:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	v = s
	C = 141
	D = 1
	E = t
V:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ab = 0
X:
	if base.B2i32(by == 0)|base.B2i32(ab == 0) != 0 {
		goto Y
	}
	ad = v
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 1
	bS = m.G1
	if bS == af {
		J = d
		K = s
		L = t
		N = i
		O = af
		goto a
	}
	F = ae
	goto t
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bu
	C = bv
	D = bw
	E = bx
	goto V
ab:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ae = 0
	goto f
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ab = bF
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn8642(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		goto ab
	}
	ad = bG
	goto Z
aa:
	ae = ad
	goto f
u:
	G = F
	goto v
w:
	if G != 0 {
		ao = d
		goto B
	}
	ag = k + 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 6
	H = ag
	goto x
y:
	ah = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ai = ah
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	aj = ah
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	I = ai
ah:
	cc = m.G1
	am = 0
	if base.B2i32(cc == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 1 {
		J = H
		K = G
		L = t
		N = i
		O = 2
		goto a
	}
	goto z
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ai = b2
	goto ad
am:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + an
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	goto al
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto af
ag:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	I = al
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8849(m, I, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = ao + 16
	m.StepsLeft = b
	return 2
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aq, ar, as, at, f, au, av, aw, ax, ay, P, k, g, h, Q int32
	var az, aA, aB, aC, aD, aE, aF, l, aG, aH, R, d, n, aI, aJ, aK int32
	var S, x, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, e, p, T, y int32
	var aU, aV, aW, aX, aY, aZ, a0, z, a1, a2, q, a3, U, a4, a5, c int32
	var a6, A, a7, a8, V, a9, ba, W, bb, X, Y, Z, bc, bd, be, bf int32
	var bg, bh, r, bi, bj, bk, B, bl, aa, i, bm, bn, s, t, bo, bp int32
	var bq, br, bs, bt, u, bu, bv, bw, bx, v, C, D, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, ab, ac, bG, bH, ad, bI, bJ, bK, bL, bM, bN int32
	var bO, w, bP, bQ, bR, ae, af, bS, F, bT, G, bU, ag, H, bV, ah int32
	var bW, bX, bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, aj int32
	var ca, cb, ak, al, I, cc, am, cd, ce, cf, cg, ch, ci, cj, an, ck int32
	var cl, cm, cn, co, cp, cq, ao, cr, J, K, L, N, O, cs, ct, cu int32
	var cv, cw, cx, j, cy, cz, cA int32
	ap = m.G1
	if ap == 2 {
		goto g
	}
	P = l0
	k = l1
	g = l2
	h = l3
	Q = l4
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	l = 0
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	d = P
	n = Q
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
n:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(l == S) != 0 {
		goto o
	}
	aa = n
p:
	i = aa
d:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	s = g
	t = h
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	F = s
t:
	bT = m.G1
	if bT != 0 {
		goto u
	}
	G = base.B2i32(F&-3 == 0)
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = d
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ao = H
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = au
	k = av
	g = aw
	h = ax
	Q = ay
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = O
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	l = aF
	goto j
k:
	aH = m.G0
	R = aH - 16
	m.G0 = R
	d = R
	n = 2
	goto l
m:
	switch g {
	case 0:
		i = n
		goto d
	case 1:
		goto D
	default:
	}
	goto n
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	i = aJ
	goto d
o:
	x = 0
	aL = m.G1
	if aL == 2 {
		goto E
	}
	e = g
	p = h
	T = x
	y = x
F:
	aU = m.G1
	if aU == 2 {
		goto G
	}
	z = x
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	q = T
J:
	a3 = m.G1
	U = 0
	if base.B2i32(a3 == U)|base.B2i32(z == U) != 0 {
		goto K
	}
	c = q
L:
	a6 = m.G1
	if a6 != 0 {
		goto M
	}
	A = base.B2i32(e <= 0)
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
P:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(z == 1) != 0 {
		goto Q
	}
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
b:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		J = d
		K = g
		L = h
		N = n
		O = 0
		goto a
	}
	aa = B
	goto p
E:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aQ
	p = aT
	T = aR
	y = aS
	goto F
e:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	B = 0
	goto c
G:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto H
I:
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	q = a2
	goto J
K:
	m.StepsLeft = b - 1
	a4 = Fn3056(m, q, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		X = q
		Y = y
		Z = 0
		goto e
	}
	c = a4
	goto L
M:
	A = y
	goto N
O:
	if A != 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3060(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		X = c
		Y = A
		Z = V
		goto e
	}
	goto R
S:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W&-4161537 | e<<15
	B = c
	goto c
T:
	B = c
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	s = bn
	t = d + 12
	goto r
s:
	bp = m.G1
	if bp == 2 {
		goto U
	}
	v = s
	C = 141
	D = 1
	E = t
V:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto W
	}
	ab = 0
X:
	if base.B2i32(by == 0)|base.B2i32(ab == 0) != 0 {
		goto Y
	}
	ad = v
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = 1
	bS = m.G1
	if bS == af {
		J = d
		K = s
		L = t
		N = i
		O = af
		goto a
	}
	F = ae
	goto t
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = bu
	C = bv
	D = bw
	E = bx
	goto V
ab:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	ae = 0
	goto f
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ab = bF
	goto X
Y:
	ac = 1
	m.StepsLeft = b - 1
	bG = Fn8642(m, v, C, D, E, ac)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == ac {
		goto ab
	}
	ad = bG
	goto Z
aa:
	ae = ad
	goto f
u:
	G = F
	goto v
w:
	if G != 0 {
		ao = d
		goto B
	}
	ag = k + 4
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	H = ag
	goto x
y:
	ah = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	ai = ah
ad:
	b3 = m.G1
	if b3 == 2 {
		goto ae
	}
	aj = ah
af:
	ca = m.G1
	if ca == 0 {
		goto ag
	}
	I = ai
ah:
	cc = m.G1
	am = 0
	if base.B2i32(cc == am)|base.B2i32(aj == am) != 0 {
		goto ai
	}
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
al:
	cp = m.G1
	if cp == 1 {
		J = H
		K = G
		L = t
		N = i
		O = 2
		goto a
	}
	goto z
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ai = b2
	goto ad
am:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + an
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = I
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + an
	goto al
ae:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto af
ag:
	cb = m.G0
	ak = cb - 16
	m.G0 = ak
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	I = al
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8849(m, I, 2)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = ao + 16
	m.StepsLeft = b
	return 2
}
func Fn3998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, d, aE, aF, aG, aH, aI, aJ, i, j, e int32
	var X, Y, A, aK, aL, aM, aN, aO, aP, aQ, q, aR, aS, Z, aa, aT int32
	var ab, ac, ad, ae, aU, B, aV, C, c, aW, r, aX, af, f, aY, aZ int32
	var a0, a1, a2, k, a3, a4, a5, a6, a7, g, ag, ah, ai, aj, a8, a9 int32
	var ba, bb, bc, bd, be, ak, bf, bg, D, s, bh, bi, al, am, E, F int32
	var l, G, an, bj, t, bk, bl, ao, ap, u, v, bm, aq, bn, ar, bo int32
	var bp, as, bq, br, bs, H, at, bt, bu, au, n, bv, bw, bx, by, bz int32
	var bA, bB, o, bC, bD, bE, av, bF, w, bG, bH, x, bI, bJ, aw, bK int32
	var I, bL, bM, bN, J, K, L, bO, bP, bQ, bR, bS, bT, y, bU, bV int32
	var bW, bX, N, O, P, Q, bY, bZ, b0, b1, b2, b3, b4, b5, ax, ay int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, z, cf, cg, ch, ci, cj, R int32
	var S, T, U, V, W, ck, cl, cm, cn, co, cp, h, cq, cr, cs int32
	_ = b6
	p = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	i = l0
	j = l1
	e = l2
	X = p
	Y = p
	A = p
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	q = p
j:
	aR = m.G1
	if aR == 0 {
		goto k
	}
	C = X
	c = Y
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	r = C
n:
	aX = m.G1
	af = 0
	if base.B2i32(aX == af)|base.B2i32(q == af) != 0 {
		goto o
	}
	w = r
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
	x = A
r:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	I = e
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	J = i
	K = j
	L = I
v:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
c:
	cj = m.G1
	if cj == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aE
	j = aJ
	e = aF
	X = aG
	Y = aH
	A = aI
	goto h
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto j
k:
	aS = m.G0
	Z = 16
	aa = aS - Z
	m.G0 = aa
	aT = m.G0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab != 0 {
		B = ab
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aT-Z)+12)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		B = ad
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	B = aU
d:
	aV = *(*int32)(unsafe.Add(a, uint32(B+312)))
	C = base.B2i32(aV == 2)
	c = aa
	goto l
m:
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	r = c + 8
	goto n
o:
	f = 0
	aY = m.G1
	if aY == 2 {
		goto z
	}
	g = r
	ag = f
	ah = f
	ai = f
	aj = f
A:
	a8 = m.G1
	if a8 == 2 {
		goto B
	}
	ak = f
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	E = ag
	F = ah
	l = ai
	G = aj
	an = f
E:
	bj = m.G1
	if bj == 0 {
		goto F
	}
	u = E
	v = F
G:
	bm = m.G1
	if v != 0 {
		goto H
	}
	aq = 1
I:
	if aq != 0 {
		goto J
	}
K:
	br = m.G1
	if br == 0 {
		goto L
	}
	au = l
M:
	n = au
a:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		R = i
		S = j
		T = e
		U = r
		V = A
		W = 0
		goto b
	}
	w = av
	goto p
z:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = a3
	ag = a4
	ah = a7
	ai = a5
	aj = a6
	goto A
O:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = G
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	av = 0
	goto e
B:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ak = be
	goto C
D:
	bg = m.G0
	D = bg - 16
	m.G0 = D
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = *(*int32)(unsafe.Add(a, uint32(s+4)))
	al = bh + bi<<2
	am = *(*int32)(unsafe.Add(a, uint32(s+8)))
	E = am
	F = al
	l = 0
	G = D
	an = base.B2i32(uint32(al) <= uint32(am))
	goto E
F:
	if an == 0 {
		goto P
	}
Q:
	if g == 0 {
		n = l
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	n = ap
	goto a
R:
	u = t
	v = base.B2i32(g == 0)
	goto G
P:
	t = E
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bl&128 == 0 {
		goto R
	}
	ao = t + 28
	if uint32(ao) < uint32(F) {
		t = ao
		goto S
	}
	goto Q
H:
	aq = bm
	goto I
J:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(ak == ar) != 0 {
		goto T
	}
	as = v
U:
	bq = m.G1
	if bq == 0 {
		goto V
	}
W:
	goto K
T:
	m.StepsLeft = b - 1
	bo = Fn9038(m, u)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto O
	}
	as = bo
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	goto W
L:
	bs = *(*int32)(unsafe.Add(a, uint32(u+8)))
	m.StepsLeft = b - 1
	H = Fn5660(m, bs)
	a = m.M
	b = m.StepsLeft
	if H == 2 {
		n = l
		goto a
	}
	at = H + 16
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if bt&32 == 0 {
		n = at
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bu
	goto M
N:
	m.G0 = G + 16
	av = n
	goto e
q:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = bH
	goto r
s:
	m.StepsLeft = b - 1
	bJ = Fn3993(m, i, w, x, j, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bK = m.G1
	if bK == aw {
		R = i
		S = j
		T = e
		U = w
		V = x
		W = aw
		goto b
	}
	I = bJ
	goto t
u:
	bM = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	bN = *(*int32)(unsafe.Add(a, _consts[38]))
	J = bN
	K = bM
	L = c + 12
	goto v
w:
	bP = m.G1
	if bP == 2 {
		goto X
	}
	N = K
	O = J
	P = 1
	Q = L
Y:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto Z
	}
	ax = 0
aa:
	if base.B2i32(bY == 0)|base.B2i32(ax == 0) != 0 {
		goto ab
	}
ac:
	b8 = m.G1
	if b8 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		R = J
		S = K
		T = L
		U = w
		V = x
		W = 2
		goto b
	}
	goto c
X:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	N = bU
	O = bV
	P = bW
	Q = bX
	goto Y
ad:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Q
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	goto f
Z:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ax = b5
	goto aa
ab:
	ay = 1
	m.StepsLeft = b - 1
	b6 = Fn8642(m, N, O, P, Q, ay)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == ay {
		goto ad
	}
	goto ac
x:
	m.G0 = c + 16
	goto y
}
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, am, an, ao, ap, aq, t, ar, as, at, u, g, v, au, av, aw int32
	var ax, ay, az, aA, w, aB, K, x, aC, aD, aE, aF, aG, h, aH, aI int32
	var aJ, aK, c, y, L, N, aL, aM, aN, aO, aP, aQ, aR, e, aS, aT int32
	var i, aU, j, d, z, aV, O, aW, aX, k, aY, l, aZ, a0, P, a1 int32
	var Q, a2, f, a3, a4, a5, A, a6, R, S, a7, a8, T, n, U, a9 int32
	var B, ba, V, bb, bc, W, bd, o, p, q, be, bf, bg, bh, bi, bj int32
	var r, bk, bl, bm, X, bn, C, bo, bp, bq, br, bs, bt, Y, bu, bv int32
	var D, s, bw, bx, by, bz, bA, bB, bC, E, bD, Z, bE, bF, bG, bH int32
	var bI, aa, bJ, bK, F, G, bL, bM, bN, bO, bP, bQ, bR, bS, ab, ac int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, ad, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, H, cd, ce, cf, cg, ch, ci, cj, ck, ae, cl int32
	var cm, cn, co, cp, cq, cr, af, cs, ct, cu, cv, cw, ag, cx, cy, ah int32
	var cz, cA, cB, cC, cD, cE, ai, cF, cG, cH, aj, cI, cJ, ak, al, cK int32
	var cL, cM, cN, cO, cP, I, cQ, cR, cS int32
	_ = bT
	J = 0
	am = m.G1
	if am == 2 {
		goto f
	}
	u = l0
	g = l1
	v = l2
g:
	au = m.G1
	if au == 2 {
		goto h
	}
	w = J
i:
	aB = m.G1
	K = 0
	if base.B2i32(aB == K)|base.B2i32(w == K) != 0 {
		goto j
	}
	C = g
k:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(w == 1) != 0 {
		goto l
	}
m:
	cJ = m.G1
	if cJ == 0 {
		goto n
	}
	m.StepsLeft = b
	return
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = ar
	g = as
	v = at
	goto g
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = al
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = v
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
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
	w = aA
	goto i
j:
	x = 0
	aC = m.G1
	if aC == 2 {
		goto o
	}
	c = g
	y = v
	L = x
	N = x
p:
	aL = m.G1
	if aL == 2 {
		goto q
	}
	e = x
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	j = y
	d = L
	z = N
t:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(e == O) != 0 {
		goto u
	}
	k = j
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	l = k
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	Q = l
z:
	a2 = m.G1
	if a2 != 0 {
		goto A
	}
	f = d + 15
B:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	A = c
D:
	a6 = m.G1
	if a6 == 0 {
		n = A
		U = f
		goto E
	}
	R = A
	S = f
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	T = R
H:
	n = T
	U = S
E:
	a9 = m.G1
	if a9 != 0 {
		goto I
	}
	B = d + 8
J:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	W = n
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
		ak = g
		al = 0
		goto b
	}
	C = X
	goto k
o:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aH
	y = aK
	L = aI
	N = aJ
	goto p
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = q
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	X = 0
	goto c
q:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = aR
	goto r
s:
	aT = m.G0
	i = aT - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	aU = *(*int32)(unsafe.Add(a, _consts[39]))
	j = aU
	d = i
	z = i + 28
	goto t
u:
	m.StepsLeft = b - 1
	aW = Fn7457(m, j, c, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		o = c
		p = j
		q = 0
		goto a
	}
	k = aW
	goto v
w:
	if k != 0 {
		R = c
		S = k
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	l = d + 15
	goto x
y:
	m.StepsLeft = b - 1
	a0 = Fn7437(m, l, 13, 16903771, d)
	a = m.M
	b = m.StepsLeft
	P = 1
	a1 = m.G1
	if a1 == P {
		o = c
		p = l
		q = P
		goto a
	}
	Q = a0
	goto z
A:
	f = Q
	goto B
C:
	m.StepsLeft = b - 1
	a4 = Fn4086(m, c, f)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		o = c
		p = f
		q = 2
		goto a
	}
	A = a4
	goto D
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	T = a8
	goto H
I:
	B = U
	goto J
K:
	V = 1
	m.StepsLeft = b - 1
	bb = Fn6080(m, V, B, n)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == V {
		o = n
		p = B
		q = 3
		goto a
	}
	W = bb
	goto L
M:
	m.G0 = d + 32
	X = W
	goto c
l:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	D = u
	s = C
O:
	bw = m.G1
	if bw == 2 {
		goto P
	}
	E = J
Q:
	bD = m.G1
	Z = 0
	if base.B2i32(bD == Z)|base.B2i32(E == Z) != 0 {
		goto R
	}
S:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(E == 1) != 0 {
		goto T
	}
U:
	cy = m.G1
	if cy == 0 {
		goto V
	}
W:
	aj = 1
	cI = m.G1
	if cI == aj {
		ak = C
		al = aj
		goto b
	}
	goto m
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	bv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	D = bv
	s = bu
	goto O
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ah
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = D
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	goto W
P:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	E = bC
	goto Q
R:
	bE = m.G1
	if bE == 2 {
		goto X
	}
	F = s
	G = D
Y:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto Z
	}
	ab = 0
aa:
	if base.B2i32(bL == 0)|base.B2i32(ab == 0) != 0 {
		goto ab
	}
e:
	b4 = m.G1
	if b4 == 1 {
		ah = 0
		goto d
	}
	goto S
X:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	bK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	F = bJ
	G = bK
	goto Y
ac:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = G
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	goto e
Z:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ab = bS
	goto aa
ab:
	ac = 1
	m.StepsLeft = b - 1
	bT = Fn3426(m, F, ac, G)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == ac {
		goto ac
	}
	goto e
T:
	b6 = m.G1
	if b6 == 2 {
		goto ad
	}
	H = s
ae:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto af
	}
	ae = 0
ag:
	if base.B2i32(cd == 0)|base.B2i32(ae == 0) != 0 {
		goto ah
	}
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
ak:
	ag = 1
	cx = m.G1
	if cx == ag {
		ah = ag
		goto d
	}
	goto U
ad:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	H = cc
	goto ae
al:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + af
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = H
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + af
	goto ak
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ae = ck
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4127(m, H, 6, 10)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aU, aV, aW, aX, aY, l, aZ, a0, a1, a2, a3, f, I, aj, J int32
	var ak, a4, a5, a6, a7, a8, a9, ba, n, bb, bc, bd, o, K, be, al int32
	var bf, am, bg, bh, L, bi, s, bj, bk, an, N, ao, bl, bm, p, bn int32
	var t, bo, bp, bq, br, bs, c, bt, bu, bv, bw, bx, by, bz, bA, O int32
	var P, Q, R, S, ap, aq, ar, bB, bC, bD, bE, bF, bG, bH, as, bI int32
	var bJ, T, U, bK, bL, at, u, V, W, X, bM, au, bN, bO, av, bP int32
	var bQ, bR, bS, bT, bU, bV, d, bW, bX, bY, aw, ax, bZ, g, b0, v int32
	var b1, b2, b3, b4, b5, w, b6, b7, b8, b9, e, h, q, ay, ca, cb int32
	var cc, cd, ce, cf, cg, Y, ch, i, ci, cj, az, aA, aB, x, y, ck int32
	var Z, aC, cl, aD, cm, cn, co, aE, cp, aF, z, A, cq, cr, aa, cs int32
	var aG, ct, cu, aH, aI, aJ, aK, cv, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, aL, cE, ab, cF, ac, cG, cH, cI, cJ, cK, j, cL, cM, cN, cO int32
	var cP, cQ, ad, ae, af, C, aM, aN, cR, cS, cT, cU, cV, cW, cX, aO int32
	var cY, cZ, ag, aP, ah, ai, c0, aQ, c1, c2, aR, c3, c4, c5, c6, c7 int32
	var c8, c9, k, da, db, dc, aS, dd, aT, de, D, E, F, G, df, dg int32
	var dh, di, dj, dk, r, dl, dm, dn int32
	H = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	f = l0
	I = l1
	aj = l2
	J = H
	ak = H
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	n = H
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	o = aj
	K = ak
l:
	be = m.G1
	if o != 0 {
		goto m
	}
	al = 1
n:
	if al != 0 {
		goto o
	}
	s = o
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	p = J
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	g = s
t:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ab = f
v:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	aT = ab
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aZ
	I = a3
	aj = a0
	J = a1
	ak = a2
	goto h
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = G
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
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
	n = ba
	goto j
k:
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	bd = *(*int32)(unsafe.Add(a, _consts[41]))
	o = bd
	K = bc
	goto l
m:
	al = be
	goto n
o:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(n == am) != 0 {
		goto z
	}
	L = o
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
C:
	s = L
	goto p
z:
	m.StepsLeft = b - 1
	bg = Fn7932(m, 16846343, 4)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = f
		E = o
		F = J
		G = 0
		goto a
	}
	L = bg
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[41])) = L
	goto C
q:
	bk = m.G0
	an = 16
	N = bk - an
	m.G0 = N
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bm = Fn8580(m, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + an
	p = base.B2i32(bm != 0)
	goto r
s:
	t = 0
	bo = m.G1
	if bo == 2 {
		goto D
	}
	O = K
	P = s
	Q = f
	R = I
	S = p
	ap = t
	aq = t
	ar = t
E:
	bB = m.G1
	if bB == 2 {
		goto F
	}
	as = t
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	u = S
	V = ap
	W = aq
	X = ar
I:
	bM = m.G1
	au = 0
	if base.B2i32(bM == au)|base.B2i32(as == au) != 0 {
		goto J
	}
	av = u
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 1
	bZ = m.G1
	if bZ == ax {
		D = f
		E = s
		F = p
		G = ax
		goto a
	}
	g = aw
	goto t
D:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = bt
	P = bu
	Q = bv
	R = bw
	S = bx
	ap = bA
	aq = by
	ar = bz
	goto E
M:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 32
	aw = 0
	goto c
F:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto G
H:
	bJ = m.G0
	T = bJ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	bK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	if S != 0 {
		goto N
	}
	at = 1
O:
	u = at
	V = bL
	W = T
	X = U
	goto I
N:
	at = 4
	goto O
J:
	m.StepsLeft = b - 1
	bN = Fn8761(m, X, O, P, Q, R, u, V)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto M
	}
	av = bN
	goto K
L:
	m.G0 = W + 16
	aw = av
	goto c
u:
	v = 0
	b1 = m.G1
	if b1 == 2 {
		goto P
	}
	e = g
	h = 17966560
	q = v
	ay = v
Q:
	ca = m.G1
	if ca == 2 {
		goto R
	}
	Y = v
S:
	ch = m.G1
	if ch != 0 {
		goto T
	}
	i = base.B2i32(e == 0)
U:
	ci = m.G1
	if ci == 0 {
		goto V
	}
	aB = v
	x = q
	y = i
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
Y:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(Y == aD) != 0 {
		goto Z
	}
aa:
	cn = m.G1
	if cn == 0 {
		goto ab
	}
ac:
	co = m.G1
	if co == 0 {
		goto ad
	}
	z = x
	A = y
b:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	aa = h
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
ah:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		D = f
		E = g
		F = p
		G = 2
		goto a
	}
	ab = aL
	goto v
P:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = b6
	h = b7
	q = b9
	ay = b8
	goto Q
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	aL = 0
	goto d
R:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	Y = cg
	goto S
T:
	i = ay
	goto U
V:
	if i != 0 {
		z = q
		A = i
		goto b
	}
	if e&3 != 0 {
		z = q
		A = i
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if cj&31 != 12 {
		z = q
		A = i
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aA = az & -2
	aB = aA
	x = az
	y = aA
	goto W
X:
	Z = aB
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == Z {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aC != 0 {
		Z = aC
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4012(m, y, h)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aH = h
		aI = x
		aJ = y
		aK = 0
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aE = e + 20
	if x&1 != 0 {
		goto ak
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cp
al:
	aL = aF
	goto d
ak:
	aF = aE
	goto al
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = cr
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4013(m, e, aa)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = aa
		aI = z
		aJ = A
		aK = aG
		goto e
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ac = 0
	cG = m.G1
	if cG == 2 {
		goto am
	}
	ad = 2351
	ae = g
	af = 2342
	C = g
	aM = ac
	aN = ac
an:
	cR = m.G1
	if cR == 2 {
		goto ao
	}
	aO = ac
ap:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
	ah = aM
	ai = aN
ar:
	c0 = m.G1
	aQ = 0
	if base.B2i32(c0 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto as
	}
	aR = C
at:
	c3 = m.G1
	if c3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		D = ab
		E = g
		F = p
		G = 3
		goto a
	}
	aT = aS
	goto x
am:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = cL
	ae = cM
	af = cN
	C = cO
	aM = cQ
	aN = cP
	goto an
av:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	aS = 0
	goto f
ao:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aO = cX
	goto ap
aq:
	cZ = m.G0
	ag = cZ - 16
	m.G0 = ag
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	ah = aP
	ai = ag
	goto ar
as:
	m.StepsLeft = b - 1
	c1 = Fn4142(m, ah, ad, ae, af, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto av
	}
	aR = c1
	goto at
au:
	m.G0 = ai + 16
	aS = aR
	goto f
y:
	m.StepsLeft = b
	return aT
}
func Fn4200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aU, aV, aW, aX, aY, l, aZ, a0, a1, a2, a3, f, I, aj, J int32
	var ak, a4, a5, a6, a7, a8, a9, ba, n, bb, bc, bd, o, K, be, al int32
	var bf, am, bg, bh, L, bi, s, bj, bk, an, N, ao, bl, bm, p, bn int32
	var t, bo, bp, bq, br, bs, c, bt, bu, bv, bw, bx, by, bz, bA, O int32
	var P, Q, R, S, ap, aq, ar, bB, bC, bD, bE, bF, bG, bH, as, bI int32
	var bJ, T, U, bK, bL, at, u, V, W, X, bM, au, bN, bO, av, bP int32
	var bQ, bR, bS, bT, bU, bV, d, bW, bX, bY, aw, ax, bZ, g, b0, v int32
	var b1, b2, b3, b4, b5, w, b6, b7, b8, b9, e, h, q, ay, ca, cb int32
	var cc, cd, ce, cf, cg, Y, ch, i, ci, cj, az, aA, aB, x, y, ck int32
	var Z, aC, cl, aD, cm, cn, co, aE, cp, aF, z, A, cq, cr, aa, cs int32
	var aG, ct, cu, aH, aI, aJ, aK, cv, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, aL, cE, ab, cF, ac, cG, cH, cI, cJ, cK, j, cL, cM, cN, cO int32
	var cP, cQ, ad, ae, af, C, aM, aN, cR, cS, cT, cU, cV, cW, cX, aO int32
	var cY, cZ, ag, aP, ah, ai, c0, aQ, c1, c2, aR, c3, c4, c5, c6, c7 int32
	var c8, c9, k, da, db, dc, aS, dd, aT, de, D, E, F, G, df, dg int32
	var dh, di, dj, dk, r, dl, dm, dn int32
	H = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	f = l0
	I = l1
	aj = l2
	J = H
	ak = H
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	n = H
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	o = aj
	K = ak
l:
	be = m.G1
	if o != 0 {
		goto m
	}
	al = 1
n:
	if al != 0 {
		goto o
	}
	s = o
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	p = J
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	g = s
t:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ab = f
v:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	aT = ab
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aZ
	I = a3
	aj = a0
	J = a1
	ak = a2
	goto h
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = G
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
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
	n = ba
	goto j
k:
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	bd = *(*int32)(unsafe.Add(a, _consts[41]))
	o = bd
	K = bc
	goto l
m:
	al = be
	goto n
o:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(n == am) != 0 {
		goto z
	}
	L = o
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
C:
	s = L
	goto p
z:
	m.StepsLeft = b - 1
	bg = Fn7932(m, 16846343, 4)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = f
		E = o
		F = J
		G = 0
		goto a
	}
	L = bg
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[41])) = L
	goto C
q:
	bk = m.G0
	an = 16
	N = bk - an
	m.G0 = N
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bm = Fn8580(m, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + an
	p = base.B2i32(bm != 0)
	goto r
s:
	t = 0
	bo = m.G1
	if bo == 2 {
		goto D
	}
	O = K
	P = s
	Q = f
	R = I
	S = p
	ap = t
	aq = t
	ar = t
E:
	bB = m.G1
	if bB == 2 {
		goto F
	}
	as = t
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	u = S
	V = ap
	W = aq
	X = ar
I:
	bM = m.G1
	au = 0
	if base.B2i32(bM == au)|base.B2i32(as == au) != 0 {
		goto J
	}
	av = u
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 1
	bZ = m.G1
	if bZ == ax {
		D = f
		E = s
		F = p
		G = ax
		goto a
	}
	g = aw
	goto t
D:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = bt
	P = bu
	Q = bv
	R = bw
	S = bx
	ap = bA
	aq = by
	ar = bz
	goto E
M:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 32
	aw = 0
	goto c
F:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto G
H:
	bJ = m.G0
	T = bJ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	bK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	if S != 0 {
		goto N
	}
	at = 1
O:
	u = at
	V = bL
	W = T
	X = U
	goto I
N:
	at = 4
	goto O
J:
	m.StepsLeft = b - 1
	bN = Fn8761(m, X, O, P, Q, R, u, V)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto M
	}
	av = bN
	goto K
L:
	m.G0 = W + 16
	aw = av
	goto c
u:
	v = 0
	b1 = m.G1
	if b1 == 2 {
		goto P
	}
	e = g
	h = 17966560
	q = v
	ay = v
Q:
	ca = m.G1
	if ca == 2 {
		goto R
	}
	Y = v
S:
	ch = m.G1
	if ch != 0 {
		goto T
	}
	i = base.B2i32(e == 0)
U:
	ci = m.G1
	if ci == 0 {
		goto V
	}
	aB = v
	x = q
	y = i
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
Y:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(Y == aD) != 0 {
		goto Z
	}
aa:
	cn = m.G1
	if cn == 0 {
		goto ab
	}
ac:
	co = m.G1
	if co == 0 {
		goto ad
	}
	z = x
	A = y
b:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	aa = h
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
ah:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		D = f
		E = g
		F = p
		G = 2
		goto a
	}
	ab = aL
	goto v
P:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = b6
	h = b7
	q = b9
	ay = b8
	goto Q
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	aL = 0
	goto d
R:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	Y = cg
	goto S
T:
	i = ay
	goto U
V:
	if i != 0 {
		z = q
		A = i
		goto b
	}
	if e&3 != 0 {
		z = q
		A = i
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if cj&31 != 12 {
		z = q
		A = i
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aA = az & -2
	aB = aA
	x = az
	y = aA
	goto W
X:
	Z = aB
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == Z {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aC != 0 {
		Z = aC
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4012(m, y, h)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aH = h
		aI = x
		aJ = y
		aK = 0
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aE = e + 20
	if x&1 != 0 {
		goto ak
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cp
al:
	aL = aF
	goto d
ak:
	aF = aE
	goto al
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = cr
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4013(m, e, aa)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = aa
		aI = z
		aJ = A
		aK = aG
		goto e
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ac = 0
	cG = m.G1
	if cG == 2 {
		goto am
	}
	ad = 2336
	ae = g
	af = 2342
	C = g
	aM = ac
	aN = ac
an:
	cR = m.G1
	if cR == 2 {
		goto ao
	}
	aO = ac
ap:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
	ah = aM
	ai = aN
ar:
	c0 = m.G1
	aQ = 0
	if base.B2i32(c0 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto as
	}
	aR = C
at:
	c3 = m.G1
	if c3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		D = ab
		E = g
		F = p
		G = 3
		goto a
	}
	aT = aS
	goto x
am:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = cL
	ae = cM
	af = cN
	C = cO
	aM = cQ
	aN = cP
	goto an
av:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	aS = 0
	goto f
ao:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aO = cX
	goto ap
aq:
	cZ = m.G0
	ag = cZ - 16
	m.G0 = ag
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	ah = aP
	ai = ag
	goto ar
as:
	m.StepsLeft = b - 1
	c1 = Fn4142(m, ah, ad, ae, af, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto av
	}
	aR = c1
	goto at
au:
	m.G0 = ai + 16
	aS = aR
	goto f
y:
	m.StepsLeft = b
	return aT
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aU, aV, aW, aX, aY, l, aZ, a0, a1, a2, a3, f, I, aj, J int32
	var ak, a4, a5, a6, a7, a8, a9, ba, n, bb, bc, bd, o, K, be, al int32
	var bf, am, bg, bh, L, bi, s, bj, bk, an, N, ao, bl, bm, p, bn int32
	var t, bo, bp, bq, br, bs, c, bt, bu, bv, bw, bx, by, bz, bA, O int32
	var P, Q, R, S, ap, aq, ar, bB, bC, bD, bE, bF, bG, bH, as, bI int32
	var bJ, T, U, bK, bL, at, u, V, W, X, bM, au, bN, bO, av, bP int32
	var bQ, bR, bS, bT, bU, bV, d, bW, bX, bY, aw, ax, bZ, g, b0, v int32
	var b1, b2, b3, b4, b5, w, b6, b7, b8, b9, e, h, q, ay, ca, cb int32
	var cc, cd, ce, cf, cg, Y, ch, i, ci, cj, az, aA, aB, x, y, ck int32
	var Z, aC, cl, aD, cm, cn, co, aE, cp, aF, z, A, cq, cr, aa, cs int32
	var aG, ct, cu, aH, aI, aJ, aK, cv, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, aL, cE, ab, cF, ac, cG, cH, cI, cJ, cK, j, cL, cM, cN, cO int32
	var cP, cQ, ad, ae, af, C, aM, aN, cR, cS, cT, cU, cV, cW, cX, aO int32
	var cY, cZ, ag, aP, ah, ai, c0, aQ, c1, c2, aR, c3, c4, c5, c6, c7 int32
	var c8, c9, k, da, db, dc, aS, dd, aT, de, D, E, F, G, df, dg int32
	var dh, di, dj, dk, r, dl, dm, dn int32
	H = 0
	aU = m.G1
	if aU == 2 {
		goto g
	}
	f = l0
	I = l1
	aj = l2
	J = H
	ak = H
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	n = H
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	o = aj
	K = ak
l:
	be = m.G1
	if o != 0 {
		goto m
	}
	al = 1
n:
	if al != 0 {
		goto o
	}
	s = o
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	p = J
r:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	g = s
t:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ab = f
v:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 3) != 0 {
		goto w
	}
	aT = ab
x:
	de = m.G1
	if de == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aZ
	I = a3
	aj = a0
	J = a1
	ak = a2
	goto h
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = G
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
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
	n = ba
	goto j
k:
	bc = *(*int32)(unsafe.Add(a, _consts[40]))
	bd = *(*int32)(unsafe.Add(a, _consts[41]))
	o = bd
	K = bc
	goto l
m:
	al = be
	goto n
o:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(n == am) != 0 {
		goto z
	}
	L = o
A:
	bi = m.G1
	if bi == 0 {
		goto B
	}
C:
	s = L
	goto p
z:
	m.StepsLeft = b - 1
	bg = Fn7932(m, 16846343, 4)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		D = f
		E = o
		F = J
		G = 0
		goto a
	}
	L = bg
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[41])) = L
	goto C
q:
	bk = m.G0
	an = 16
	N = bk - an
	m.G0 = N
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bm = Fn8580(m, bl)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + an
	p = base.B2i32(bm != 0)
	goto r
s:
	t = 0
	bo = m.G1
	if bo == 2 {
		goto D
	}
	O = K
	P = s
	Q = f
	R = I
	S = p
	ap = t
	aq = t
	ar = t
E:
	bB = m.G1
	if bB == 2 {
		goto F
	}
	as = t
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
	u = S
	V = ap
	W = aq
	X = ar
I:
	bM = m.G1
	au = 0
	if base.B2i32(bM == au)|base.B2i32(as == au) != 0 {
		goto J
	}
	av = u
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 1
	bZ = m.G1
	if bZ == ax {
		D = f
		E = s
		F = p
		G = ax
		goto a
	}
	g = aw
	goto t
D:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = bt
	P = bu
	Q = bv
	R = bw
	S = bx
	ap = bA
	aq = by
	ar = bz
	goto E
M:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 32
	aw = 0
	goto c
F:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto G
H:
	bJ = m.G0
	T = bJ - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	bK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	if S != 0 {
		goto N
	}
	at = 1
O:
	u = at
	V = bL
	W = T
	X = U
	goto I
N:
	at = 4
	goto O
J:
	m.StepsLeft = b - 1
	bN = Fn8761(m, X, O, P, Q, R, u, V)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto M
	}
	av = bN
	goto K
L:
	m.G0 = W + 16
	aw = av
	goto c
u:
	v = 0
	b1 = m.G1
	if b1 == 2 {
		goto P
	}
	e = g
	h = 17966560
	q = v
	ay = v
Q:
	ca = m.G1
	if ca == 2 {
		goto R
	}
	Y = v
S:
	ch = m.G1
	if ch != 0 {
		goto T
	}
	i = base.B2i32(e == 0)
U:
	ci = m.G1
	if ci == 0 {
		goto V
	}
	aB = v
	x = q
	y = i
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
Y:
	cl = m.G1
	aD = 0
	if base.B2i32(cl == aD)|base.B2i32(Y == aD) != 0 {
		goto Z
	}
aa:
	cn = m.G1
	if cn == 0 {
		goto ab
	}
ac:
	co = m.G1
	if co == 0 {
		goto ad
	}
	z = x
	A = y
b:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	aa = h
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
ah:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cE = m.G1
	if cE == 1 {
		D = f
		E = g
		F = p
		G = 2
		goto a
	}
	ab = aL
	goto v
P:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e = b6
	h = b7
	q = b9
	ay = b8
	goto Q
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aI
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	aL = 0
	goto d
R:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	Y = cg
	goto S
T:
	i = ay
	goto U
V:
	if i != 0 {
		z = q
		A = i
		goto b
	}
	if e&3 != 0 {
		z = q
		A = i
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if cj&31 != 12 {
		z = q
		A = i
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aA = az & -2
	aB = aA
	x = az
	y = aA
	goto W
X:
	Z = aB
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == Z {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aC != 0 {
		Z = aC
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4012(m, y, h)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aH = h
		aI = x
		aJ = y
		aK = 0
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aE = e + 20
	if x&1 != 0 {
		goto ak
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = cp
al:
	aL = aF
	goto d
ak:
	aF = aE
	goto al
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = cr
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4013(m, e, aa)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = aa
		aI = z
		aJ = A
		aK = aG
		goto e
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ac = 0
	cG = m.G1
	if cG == 2 {
		goto am
	}
	ad = 2337
	ae = g
	af = 2342
	C = g
	aM = ac
	aN = ac
an:
	cR = m.G1
	if cR == 2 {
		goto ao
	}
	aO = ac
ap:
	cY = m.G1
	if cY == 0 {
		goto aq
	}
	ah = aM
	ai = aN
ar:
	c0 = m.G1
	aQ = 0
	if base.B2i32(c0 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto as
	}
	aR = C
at:
	c3 = m.G1
	if c3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dd = m.G1
	if dd == 1 {
		D = ab
		E = g
		F = p
		G = 3
		goto a
	}
	aT = aS
	goto x
am:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ad = cL
	ae = cM
	af = cN
	C = cO
	aM = cQ
	aN = cP
	goto an
av:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ah
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	aS = 0
	goto f
ao:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aO = cX
	goto ap
aq:
	cZ = m.G0
	ag = cZ - 16
	m.G0 = ag
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	ah = aP
	ai = ag
	goto ar
as:
	m.StepsLeft = b - 1
	c1 = Fn4142(m, ah, ad, ae, af, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto av
	}
	aR = c1
	goto at
au:
	m.G0 = ai + 16
	aS = aR
	goto f
y:
	m.StepsLeft = b
	return aT
}
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, L, N, O, P, d, Q, R, S, T, U, V, W, l, e int32
	var n, w, x, y, o, X, Y, Z, aa, ab, ac, ad, z, ae, p, q int32
	var af, A, c, B, h, C, ag, ah, r, ai, i, D, E, aj, s, j int32
	var ak, F, t, al, G, am, an, H, ao, I, u, J, k, ap, aq, v int32
	var ar, as, at, au, av, aw, ax, f, ay, az, aA int32
	g = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	l = l0
	e = l1
	n = l2
	w = g
	x = g
	y = g
	o = 1
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	z = g
e:
	ae = m.G1
	if ae == 0 {
		goto f
	}
	p = w
	q = x
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	A = q
i:
	c = l
	B = p
	h = A
	C = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto k
	}
	r = B
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	s = r
	j = C
n:
	ak = m.G1
	if j != 0 {
		goto o
	}
	F = 1
p:
	t = 0
	al = m.G1
	if base.B2i32(al == t)|base.B2i32(z == t) != 0 {
		goto q
	}
	G = t
r:
	if G != 0 {
		goto s
	}
	H = s
t:
	ao = m.G1
	if ao != 0 {
		goto u
	}
	I = H + c
v:
	u = h
	J = j
	k = I
w:
	ap = m.G1
	if ap == 0 {
		goto x
	}
y:
	v = u
a:
	ar = m.G1
	if ar == 0 {
		goto z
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
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = Q
	e = W
	n = S
	w = T
	x = U
	y = V
	o = R
	goto c
A:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 28
	m.StepsLeft = b
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = ad
	goto e
f:
	p = base.B2i32(uint32(e) <= uint32(l))
	q = 0
	goto g
h:
	if p != 0 {
		v = q
		goto a
	}
	A = 0
	goto i
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	r = base.B2i32(ah != 47)
	goto l
m:
	if r != 0 {
		s = 1
		j = base.B2i32(o == 0)
		goto n
	}
	i = c + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(i) {
		v = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = i + 1
	aj = base.B2i32(D == 47)
	if D == 47 {
		i = E
		goto B
	}
	u = c
	J = aj
	k = E - 1
	goto w
o:
	F = ak
	goto p
q:
	G = F
	goto r
s:
	m.StepsLeft = b - 1
	am = Fn3601(m, c, e, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto A
	}
	H = am
	goto t
u:
	I = c
	goto v
x:
	aq = base.B2i32(uint32(k) < uint32(e))
	if uint32(k) < uint32(e) {
		c = k
		B = aq
		h = u
		C = J
		goto j
	}
	goto y
z:
	m.StepsLeft = b
	return v
}
func Fn4509(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, G, H, I, J, K, h, L, N, O, d, q, r, P, Q, R int32
	var S, T, U, V, s, W, X, t, i, b, Y, j, u, k, v, w int32
	var Z, e, x, aa, f, l, ab, ac, y, ad, ae, af, ag, z, ah, A int32
	var ai, n, B, C, aj, D, E, ak, o, al, F, am, an, ao, ap, aq int32
	var ar, as, at, p, au, av, aw int32
	g = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	q = g
	r = g
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	s = g
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	i = q
	b = r
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	o = i
j:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(s == F) != 0 {
		goto k
	}
a:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	m.StepsLeft = c
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = L
	q = O
	r = N
	goto d
n:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
	m.StepsLeft = c
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	s = V
	goto f
g:
	X = m.G0
	t = X - 16
	m.G0 = t
	i = base.B2i32(d == 0)
	b = t
	goto h
i:
	if i != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	if u == j {
		goto o
	}
	e = u
p:
	x = e + 156
	if e != 0 {
		goto q
	}
r:
	f = e
	l = x
b:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ab == 1 {
		goto s
	}
t:
	if f == 0 {
		goto u
	}
	z = f + 328
v:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah
w:
	n = l
	B = A
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		goto y
	}
	D = 0
z:
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	ak = D & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ak)
	o = b + 4
	goto j
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e+328)))
	n = x
	B = ai
	goto x
o:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	v = 156
	if k == 0 {
		f = j
		l = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if w == 0 {
		f = j
		l = v
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+12)))
	e = Z
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	if aa == 0 {
		goto A
	}
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	y = ac + 616
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad != 0 {
		z = y
		goto v
	}
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+32)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+328)))
	A = ag
	goto w
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	D = aj
	goto z
k:
	m.StepsLeft = c - 1
	Fn4510(m, o, d)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto n
	}
	goto a
l:
	m.G0 = b + 16
	goto m
}
func Fn4518(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, f, z, A, ac, ad, ae int32
	var af, ag, ah, ai, B, aj, ak, C, l, b, al, n, D, o, E, F int32
	var am, d, G, an, g, p, ao, ap, H, aq, ar, as, at, I, au, J int32
	var av, q, K, L, aw, N, O, ax, r, ay, P, Q, az, aA, aB, aC int32
	var aD, h, aE, aF, aG, aH, s, t, u, R, aI, aJ, aK, aL, aM, aN int32
	var aO, S, aP, aQ, e, v, w, aR, T, x, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, y int32
	var bc, bd, be int32
	_ = aS
	j = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = l0
	z = j
	A = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	B = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	l = z
	b = A
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	r = l
k:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(B == P) != 0 {
		goto l
	}
a:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = Z
	z = ab
	A = aa
	goto e
o:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = c
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = ai
	goto g
h:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	l = base.B2i32(f == 0)
	b = C
	goto i
j:
	if l != 0 {
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == n {
		goto p
	}
	d = D
q:
	G = d + 156
	if d != 0 {
		goto r
	}
s:
	g = d
	p = G
b:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ao == 1 {
		goto t
	}
u:
	if g == 0 {
		goto v
	}
	I = g + 328
w:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	J = au
x:
	q = p
	K = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if L != 0 {
		goto z
	}
	N = 0
A:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(O)
	ax = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ax)
	r = b + 4
	goto k
B:
	av = *(*int32)(unsafe.Add(a, uint32(d+328)))
	q = G
	K = av
	goto y
p:
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	E = 156
	if o == 0 {
		g = n
		p = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if F == 0 {
		g = n
		p = E
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(F+12)))
	d = am
	goto q
r:
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	if an == 0 {
		goto B
	}
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	H = ap + 616
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if aq != 0 {
		I = H
		goto w
	}
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	J = at
	goto x
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	N = aw
	goto A
l:
	Q = 0
	az = m.G1
	if az == 2 {
		goto C
	}
	s = f
	t = 2527
	u = r
	R = Q
D:
	aI = m.G1
	if aI == 2 {
		goto E
	}
	S = Q
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	v = t
	w = R
H:
	aR = m.G1
	T = 0
	if base.B2i32(aR == T)|base.B2i32(S == T) != 0 {
		goto I
	}
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto o
	}
	goto a
C:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = aE
	t = aF
	u = aG
	R = aH
	goto D
L:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = x
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	goto c
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto F
G:
	aQ = m.G0
	e = aQ - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	v = e + 8
	w = e
	goto H
I:
	x = 0
	m.StepsLeft = c - 1
	aS = Fn7472(m, s, 4151, x, v, x)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto L
	}
	goto J
K:
	m.G0 = w + 16
	goto c
m:
	m.G0 = b + 16
	goto n
}
func Fn4520(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, f, z, A, ac, ad, ae int32
	var af, ag, ah, ai, B, aj, ak, C, l, b, al, n, D, o, E, F int32
	var am, d, G, an, g, p, ao, ap, H, aq, ar, as, at, I, au, J int32
	var av, q, K, L, aw, N, O, ax, r, ay, P, Q, az, aA, aB, aC int32
	var aD, h, aE, aF, aG, aH, s, t, u, R, aI, aJ, aK, aL, aM, aN int32
	var aO, S, aP, aQ, e, v, w, aR, T, x, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, y int32
	var bc, bd, be int32
	_ = aS
	j = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	f = l0
	z = j
	A = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	B = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	l = z
	b = A
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	r = l
k:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(B == P) != 0 {
		goto l
	}
a:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = Z
	z = ab
	A = aa
	goto e
o:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	m.StepsLeft = c
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = ai
	goto g
h:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	l = base.B2i32(f == 0)
	b = C
	goto i
j:
	if l != 0 {
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == n {
		goto p
	}
	d = D
q:
	G = d + 156
	if d != 0 {
		goto r
	}
s:
	g = d
	p = G
b:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ao == 1 {
		goto t
	}
u:
	if g == 0 {
		goto v
	}
	I = g + 328
w:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	J = au
x:
	q = p
	K = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	if L != 0 {
		goto z
	}
	N = 0
A:
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(O)
	ax = N & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ax)
	r = b + 4
	goto k
B:
	av = *(*int32)(unsafe.Add(a, uint32(d+328)))
	q = G
	K = av
	goto y
p:
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	E = 156
	if o == 0 {
		g = n
		p = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if F == 0 {
		g = n
		p = E
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(F+12)))
	d = am
	goto q
r:
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	if an == 0 {
		goto B
	}
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	H = ap + 616
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	if aq != 0 {
		I = H
		goto w
	}
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	J = at
	goto x
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	N = aw
	goto A
l:
	Q = 0
	az = m.G1
	if az == 2 {
		goto C
	}
	s = f
	t = 2528
	u = r
	R = Q
D:
	aI = m.G1
	if aI == 2 {
		goto E
	}
	S = Q
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
	v = t
	w = R
H:
	aR = m.G1
	T = 0
	if base.B2i32(aR == T)|base.B2i32(S == T) != 0 {
		goto I
	}
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		goto o
	}
	goto a
C:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = aE
	t = aF
	u = aG
	R = aH
	goto D
L:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = x
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	goto c
E:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = aO
	goto F
G:
	aQ = m.G0
	e = aQ - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	v = e + 8
	w = e
	goto H
I:
	x = 0
	m.StepsLeft = c - 1
	aS = Fn7472(m, s, 4151, x, v, x)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto L
	}
	goto J
K:
	m.G0 = w + 16
	goto c
m:
	m.G0 = b + 16
	goto n
}
func Fn4600(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, j, G, H, I, d, r, s, J, K, L int32
	var N, O, P, Q, g, R, S, t, T, c, k, U, V, W, X, Y int32
	var Z, aa, u, v, l, w, ab, n, h, x, ac, i, ad, y, ae, af int32
	var z, ag, e, ah, A, ai, aj, ak, al, o, p, am, an, ao, ap, aq int32
	var ar, q, as, at, au int32
	f = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	d = l0
	r = f
	s = f
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	g = f
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	c = r
	k = s
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	h = k
	x = f
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	i = d
m:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(g == y) != 0 {
		goto n
	}
	z = i
o:
	ag = m.G1
	if ag == 0 {
		goto a
	}
	e = z
p:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
a:
	al = m.G1
	if al == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
d:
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
	r = I
	s = H
	goto e
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = p
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return
f:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto g
h:
	S = m.G0
	t = S - 16
	m.G0 = t
	T = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	c = t
	k = base.B2i32(T != 1)
	goto i
j:
	if k != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[44]))
	if base.B2i32(V != 0) == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[45]))
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+608)))
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if Z&8 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	if base.B2i32(aa != 0) == 0 {
		goto a
	}
	u = 9
	if W&u == u {
		goto v
	}
	v = 45568
w:
	l = 0
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	if w == l {
		n = l
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w+168)))
	if ab != 0 {
		n = l
		goto c
	}
	n = 1
c:
	h = v
	x = n
	goto k
v:
	v = 111104
	goto w
l:
	if x != 0 {
		e = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	ae = Fn8098(m, 2552, i)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		o = i
		p = 0
		goto b
	}
	z = ae
	goto o
q:
	m.StepsLeft = b - 1
	Fn4490(m, e)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		o = e
		p = A
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4551(m, e, h)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		o = e
		p = 2
		goto b
	}
	goto a
t:
	m.G0 = c + 16
	goto u
}
func Fn4628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, H, g, I, J, K, q, c, r, L, N, O int32
	var P, Q, R, S, h, T, U, i, j, s, k, t, V, d, W, e int32
	var X, Y, u, Z, aa, ab, ac, v, ad, w, ae, x, f, y, l, af int32
	var ag, ah, z, ai, aj, ak, al, n, am, A, an, ao, B, C, ap, aq int32
	var ar, as, at, au, o, av, aw, ax int32
	p = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	q = l0
	c = l2
	r = p
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	h = p
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	f = q
	y = l1
	l = r
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(h == z) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
a:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	n = f
p:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = I
	c = J
	r = K
	goto e
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = C
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = l
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 12
	m.StepsLeft = b
	return 0
f:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	h = S
	goto g
h:
	U = m.G0
	i = U - 16
	m.G0 = i
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	if s == j {
		goto t
	}
	d = s
u:
	if d != 0 {
		goto v
	}
w:
	e = d
c:
	X = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if X == 1 {
		goto x
	}
y:
	if e == 0 {
		goto z
	}
	v = e + 328
A:
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad
B:
	x = w
C:
	f = x
	y = base.B2i32(c == 0)
	l = i
	goto i
D:
	ae = *(*int32)(unsafe.Add(a, uint32(d+328)))
	x = ae
	goto C
t:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	if k == 0 {
		e = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if t == 0 {
		e = j
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+12)))
	d = V
	goto u
v:
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	if W == 0 {
		goto D
	}
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	u = Y + 616
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if Z != 0 {
		v = u
		goto A
	}
	goto y
z:
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+32)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	w = ac
	goto B
j:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 8 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn4727(m, c, 2558, f)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		B = f
		C = 0
		goto b
	}
	goto m
n:
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
o:
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	n = al
	goto p
q:
	m.StepsLeft = b - 1
	Fn3986(m, n, 16800782, 0)
	a = m.M
	b = m.StepsLeft
	A = 1
	an = m.G1
	if an == A {
		B = n
		C = A
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, e, i, q, r int32
	var k, R, S, T, U, V, W, X, l, Y, s, t, n, c, Z, u int32
	var aa, ab, f, ac, v, ad, w, x, ae, y, j, o, af, p, ag, z int32
	var ah, ai, aj, A, B, ak, C, D, E, F, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	q = h
	r = h
	k = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	l = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = q
	c = r
g:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = n
	o = k
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	p = f
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	ak = m.G1
	if ak == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = L
	i = Q
	q = N
	r = O
	k = P
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	l = X
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn6087(m, i, 8, 16857462, 3409)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = i
		D = n
		E = k
		F = 0
		goto a
	}
	f = aa
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&32768 == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+28)))
	w = ad
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = ae
w:
	j = 0
	o = base.B2i32(uint32(y) < uint32(w))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn4727(m, e, 2762, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		C = p
		D = j
		E = o
		F = z
		goto a
	}
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aj
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn4845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, e, i, q, r int32
	var k, R, S, T, U, V, W, X, l, Y, s, t, n, c, Z, u int32
	var aa, ab, f, ac, v, ad, w, x, ae, y, j, o, af, p, ag, z int32
	var ah, ai, aj, A, B, ak, C, D, E, F, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	e = l0
	i = l1
	q = h
	r = h
	k = h
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	l = h
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = q
	c = r
g:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	if ac == 0 {
		goto j
	}
	j = n
	o = k
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	p = f
m:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	ak = m.G1
	if ak == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = L
	i = Q
	q = N
	r = O
	k = P
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = F
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = E
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	l = X
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	aa = Fn6087(m, i, 8, 16857462, 3409)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = i
		D = n
		E = k
		F = 0
		goto a
	}
	f = aa
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v&32768 == 0 {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+28)))
	w = ad
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = ae
w:
	j = 0
	o = base.B2i32(uint32(y) <= uint32(w))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn4727(m, e, 2762, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		C = p
		D = j
		E = o
		F = z
		goto a
	}
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aj
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn4846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, e, N, O, P, Q, R, d, i, q, r int32
	var k, S, T, U, V, W, X, Y, l, Z, s, t, n, c, aa, u int32
	var ab, ac, f, ad, v, ae, w, x, af, y, j, o, ag, p, ah, z int32
	var ai, aj, ak, A, B, al, C, D, E, F, G, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	i = l1
	q = h
	r = h
	k = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	l = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	n = q
	c = r
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	j = n
	o = k
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	p = d
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = N
	i = R
	q = O
	r = P
	k = Q
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn6087(m, i, 8, 16857462, 3409)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = d
		D = i
		E = n
		F = k
		G = 0
		goto a
	}
	f = ab
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&32768 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = af
w:
	j = 0
	o = base.B2i32(uint32(w) < uint32(y))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn4727(m, f, 2762, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		C = p
		D = f
		E = j
		F = o
		G = z
		goto a
	}
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn4847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, H, I, J, K, L, e, N, O, P, Q, R, d, i, q, r int32
	var k, S, T, U, V, W, X, Y, l, Z, s, t, n, c, aa, u int32
	var ab, ac, f, ad, v, ae, w, x, af, y, j, o, ag, p, ah, z int32
	var ai, aj, ak, A, B, al, C, D, E, F, G, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	h = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	i = l1
	q = h
	r = h
	k = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	l = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	n = q
	c = r
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(l == u) != 0 {
		goto h
	}
	f = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	j = n
	o = k
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	p = d
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	A = j
q:
	B = A
r:
	al = m.G1
	if al == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = N
	i = R
	q = O
	r = P
	k = Q
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = G
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
	m.StepsLeft = b
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	l = Y
	goto e
f:
	s = m.G0
	t = s - 16
	m.G0 = t
	n = s
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	ab = Fn6087(m, i, 8, 16857462, 3409)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = d
		D = i
		E = n
		F = k
		G = 0
		goto a
	}
	f = ab
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v&32768 == 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+28)))
	w = ae
u:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x&32768 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+28)))
	y = af
w:
	j = 0
	o = base.B2i32(uint32(w) <= uint32(y))
	goto k
t:
	w = int32(uint32(v)>>16) & 15
	goto u
v:
	y = int32(uint32(x)>>16) & 15
	goto w
l:
	if o != 0 {
		B = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = c + 8
	goto m
n:
	m.StepsLeft = b - 1
	Fn4727(m, f, 2762, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		C = p
		D = f
		E = j
		F = o
		G = z
		goto a
	}
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = ak
	goto q
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return B
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, c, J, K, L, N, O, P, Q, f, n int32
	var g, w, x, y, z, R, S, T, U, V, W, X, h, Y, Z, o int32
	var aa, ab, i, j, p, q, ac, A, ad, ae, r, af, k, ag, s, B int32
	var ah, t, ai, aj, C, ak, D, l, al, am, an, ao, u, v, ap, aq int32
	var ar, as, at, au, d, av, aw, ax int32
	_ = am
	e = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	f = l0
	n = l1
	g = l2
	w = e
	x = e
	y = e
	z = e
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	h = e
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	i = w
	j = x
	p = y
	q = z
h:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(h == A) != 0 {
		goto i
	}
	r = i
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	k = base.B2i32(r == 0)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	t = k
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	D = t
p:
	l = D
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 28
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = J
	n = Q
	g = K
	w = L
	x = N
	y = O
	z = P
	goto d
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = v
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 28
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
	h = X
	goto f
g:
	Z = m.G0
	o = Z - 16
	m.G0 = o
	aa = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ab
	j = o
	p = aa
	q = o + 12
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn4752(m, i, f, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = i
		v = 0
		goto a
	}
	r = ad
	goto j
k:
	k = r
	goto l
m:
	if k == 0 {
		goto t
	}
	B = k
u:
	ah = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ah == 0 {
		goto v
	}
	t = B
	goto n
t:
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s != 10 {
		l = s
		goto b
	}
	B = s
	goto u
v:
	l = f
	goto b
o:
	m.StepsLeft = b - 1
	aj = Fn8770(m, f)
	a = m.M
	b = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		u = t
		v = C
		goto a
	}
	D = aj
	goto p
q:
	m.StepsLeft = b - 1
	am = Fn4768(m, p, l, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		u = l
		v = 2
		goto a
	}
	goto r
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return 0
}
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, h, F, G, H, I, v, c, d, u, J, K int32
	var L, N, O, P, Q, g, R, S, i, T, w, U, V, e, W, f int32
	var X, Y, j, k, x, y, Z, z, aa, ab, l, ac, ad, ae, af, n int32
	var o, ag, ah, ai, p, q, r, s, aj, ak, al, am, an, ao, t, ap int32
	var aq, ar int32
	A = m.G1
	if A == 2 {
		goto d
	}
	v = l0
	c = l1
	d = l2
	u = l3
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	g = 0
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	i = v
i:
	T = m.G1
	w = 0
	if base.B2i32(T == w)|base.B2i32(g == w) != 0 {
		goto j
	}
	e = i
k:
	W = m.G1
	if W != 0 {
		goto l
	}
	f = base.B2i32(d == 0)
m:
	X = m.G1
	Y = m.G1
	if Y != 0 {
		goto n
	}
	if f != 0 {
		n = c
		o = f
		goto b
	}
	if d&3 != 0 {
		n = c
		o = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j&2048 != 0 {
		n = c
		o = j
		goto b
	}
	k = j
	x = base.B2i32(j&16415 != 16389)
o:
	if x != 0 {
		goto p
	}
	y = 1
q:
	if y != 0 {
		goto r
	}
s:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	l = c
u:
	ac = m.G1
	if ac == 0 {
		goto v
	}
w:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
c:
	af = m.G1
	if af == 0 {
		goto y
	}
	n = l
	o = k
b:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	ai = m.G1
	if ai == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = F
	c = G
	d = H
	u = I
	goto e
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return 0
f:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = Q
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	i = S
	goto i
j:
	m.StepsLeft = b - 1
	U = Fn8770(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		p = i
		q = c
		r = u
		s = 0
		goto a
	}
	e = U
	goto k
l:
	f = u
	goto m
n:
	k = f
	x = f
	goto o
p:
	y = X
	goto q
r:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	goto s
C:
	m.StepsLeft = b - 1
	Fn7557(m, d)
	a = m.M
	b = m.StepsLeft
	z = 1
	aa = m.G1
	if aa == z {
		p = e
		q = c
		r = k
		s = z
		goto a
	}
	goto D
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	l = base.B2i32(e == 0)
	goto u
v:
	if l != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4460(m, d, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		p = e
		q = l
		r = k
		s = 2
		goto a
	}
	goto c
y:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		p = e
		q = n
		r = o
		s = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, P, Q, R, S, T, f, U, V, W, X, Y, d, c, q, A int32
	var B, Z, aa, ab, ac, ad, ae, af, i, ag, ah, C, j, k, ai, D int32
	var r, aj, E, F, ak, al, am, an, ao, s, ap, aq, ar, l, t, G int32
	var as, at, au, av, aw, ax, ay, H, az, aA, I, e, aB, J, K, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, u, aM, aN, aO, aP, aQ, L int32
	var n, o, aR, p, aS, aT, N, aU, aV, O, aW, aX, v, aY, aZ, a0 int32
	var w, x, y, z, a1, a2, a3, a4, a5, a6, g, a7, a8, a9 int32
	var ba int64
	h = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	d = l0
	c = l1
	q = h
	A = h
	B = h
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	i = h
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	j = A
	k = B
i:
	ai = m.G1
	if j != 0 {
		goto j
	}
	D = 1
k:
	r = 0
	aj = m.G1
	if base.B2i32(aj == r)|base.B2i32(i == r) != 0 {
		goto l
	}
	E = r
m:
	if E != 0 {
		goto n
	}
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	n = q
	o = j
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	p = o
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
u:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
a:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	O = p
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	v = d
z:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = U
	c = V
	q = Y
	A = W
	B = X
	goto e
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = z
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = b
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	i = af
	goto g
h:
	ah = m.G0
	C = ah - 16
	m.G0 = C
	j = base.B2i32(c&-3 == 0)
	k = C
	goto i
j:
	D = ai
	goto k
l:
	E = D
	goto m
n:
	F = 0
	ak = m.G1
	if ak == 2 {
		goto D
	}
	l = k
	t = c
	G = F
E:
	as = m.G1
	if as == 2 {
		goto F
	}
	H = F
G:
	az = m.G1
	if az == 0 {
		goto H
	}
	e = G
I:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(H == J) != 0 {
		goto J
	}
K:
	aD = m.G1
	if aD == 0 {
		goto L
	}
c:
	aP = m.G1
	if aP == 1 {
		w = d
		x = q
		y = j
		z = 0
		goto b
	}
	goto o
D:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	l = ap
	t = aq
	G = ar
	goto E
M:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	goto c
F:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	H = ay
	goto G
H:
	aA = m.G0
	I = aA - 16
	m.G0 = I
	e = I
	goto I
J:
	K = 1
	m.StepsLeft = b - 1
	Fn8221(m, e, t, K)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == K {
		goto M
	}
	goto K
L:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ba
	aF = base.I32_div_s(aE, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_s(aF)
	m.G0 = e + 16
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = base.B2i32(L == 0)
	o = L
	goto q
r:
	if n != 0 {
		O = o
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o+128))) = c
	p = base.B2i32(c == 0)
	goto s
t:
	if p != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn4460(m, d, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aU = m.G1
	if aU == N {
		w = d
		x = n
		y = p
		z = N
		goto b
	}
	goto a
w:
	m.G0 = k + 16
	m.StepsLeft = b
	return d
y:
	aX = *(*int32)(unsafe.Add(a, _consts[46]))
	v = aX
	goto z
A:
	m.StepsLeft = b - 1
	Fn3986(m, v, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		w = v
		x = n
		y = O
		z = 2
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5014(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, G, H, I, J, K, L, N, c, O, P, Q, R, S, T, U int32
	var d, V, i, W, X, Y, Z, aa, s, t, j, ab, u, v, ac, ad int32
	var ae, af, g, ag, w, ah, ai, k, aj, l, ak, al, am, an, ao, x int32
	var ap, aq, y, z, ar, as, at, au, av, aw, ax, A, ay, az, n, B int32
	var o, p, aA, C, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL int32
	var aM, aN, aO, h, aP, aQ, aR, E, aS, aT, q, aU, aV, aW, e, f int32
	var aX, aY, aZ, a0, a1, F, a2, a3, a4, a5, a6 int32
	r = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	d = r
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	i = base.B2i32(c == 0)
h:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto i
	}
	if i != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Y < 0 {
		k = c
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if Z&2 == 0 {
		E = c
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+56)))
	s = base.B2i32(aa == 0)
m:
	if s != 0 {
		goto n
	}
	t = 1
o:
	j = 0
	ab = m.G1
	if base.B2i32(ab == j)|base.B2i32(d == j) != 0 {
		goto p
	}
	u = j
q:
	if u != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
j:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	g = c
v:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	k = g
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	h = k
C:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	E = h
l:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	q = E
H:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	m.StepsLeft = b
	return
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	c = N
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + F
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = e
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + F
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
	d = U
	goto f
g:
	i = r
	goto h
i:
	s = i
	goto m
n:
	t = W
	goto o
p:
	u = t
	goto q
r:
	v = 1
	m.StepsLeft = b - 1
	Fn5015(m, c, v)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == v {
		e = c
		f = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return
u:
	af = *(*int32)(unsafe.Add(a, _consts[46]))
	g = af
	goto v
w:
	m.StepsLeft = b - 1
	Fn3986(m, g, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	ah = m.G1
	if ah == w {
		e = g
		f = w
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = 0
	ak = m.G1
	if ak == 2 {
		goto L
	}
	y = l
	z = l
M:
	ar = m.G1
	if ar == 2 {
		goto N
	}
	A = l
O:
	ay = m.G1
	if ay == 0 {
		goto P
	}
	o = y
	p = z
Q:
	aA = m.G1
	C = 0
	if base.B2i32(aA == C)|base.B2i32(A == C) != 0 {
		goto R
	}
S:
	aC = m.G1
	if aC == 0 {
		goto T
	}
b:
	aM = m.G1
	if aM == 1 {
		e = k
		f = 2
		goto a
	}
	goto A
L:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aq
	z = ap
	goto M
U:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	goto b
N:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	A = ax
	goto O
P:
	az = m.G0
	n = az - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	o = B
	p = n
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8080(m, o)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto U
	}
	goto S
T:
	m.G0 = p + 16
	goto b
B:
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	h = aO
	goto C
D:
	m.StepsLeft = b - 1
	Fn3986(m, h, 17968032, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		e = h
		f = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aT = *(*int32)(unsafe.Add(a, _consts[46]))
	q = aT
	goto H
I:
	m.StepsLeft = b - 1
	Fn3986(m, q, 16858975, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		e = q
		f = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5021(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, B, C, D, E, F, h, G, H, I, J, d, n, o, p, K int32
	var L, N, O, P, Q, R, q, S, T, j, U, r, s, b, g, e int32
	var t, u, V, v, W, X, k, Y, l, Z, aa, w, x, ab, y, z int32
	var ac, A, ad, ae, af, ag, ah, ai, aj, ak, i, al, am, an int32
	f = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	d = l0
	n = f
	o = f
	p = f
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	q = f
d:
	S = m.G1
	T = m.G1
	if T != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(j+44)))
	r = *(*int32)(unsafe.Add(a, uint32(j+40)))
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = j
	g = s
	e = r
	t = base.B2i32(r+s < U)
f:
	if t != 0 {
		goto g
	}
	u = 1
h:
	if u != 0 {
		goto i
	}
	l = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = G
	n = H
	o = J
	p = I
	goto b
l:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = c
	return 0
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	q = R
	goto d
e:
	b = n
	g = o
	e = p
	t = f
	goto f
g:
	u = S
	goto h
i:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(q == v) != 0 {
		goto m
	}
	k = d
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
	l = k
	goto j
m:
	m.StepsLeft = c - 1
	W = Fn5020(m, d)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto l
	}
	k = W
	goto n
o:
	m.StepsLeft = c
	return k
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	w = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if w == 0 {
		goto p
	}
	if e != 0 {
		goto q
	}
	y = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
	z = y
s:
	if g != 0 {
		goto t
	}
u:
	A = b + 40
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g + ad
	ae = *(*int32)(unsafe.Add(a, uint32(l+8)))
	m.StepsLeft = c
	return ae
p:
	z = e
	goto s
q:
	if e != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b+40)))
	y = ab
	goto r
v:
	x = *(*int32)(unsafe.Add(a, uint32(b+32)))
	base.MemoryCopy(m, x, w+x, e)
	goto w
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b+32)))
	base.MemoryCopy(m, ac+z, aa, g)
	goto u
}
func Fn5096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, am, an, ao, ap, aq, h, ar, as, at, au, d, e, Q, R, av int32
	var aw, ax, ay, az, aA, aB, i, aC, aD, S, w, f, aE, T, c, U int32
	var aF, aG, aH, V, aI, aJ, x, aK, j, aL, W, X, k, l, n, aM int32
	var Y, aN, aO, aP, aQ, aR, y, aS, aT, aU, o, g, Z, aV, aW, aX int32
	var aY, aZ, a0, a1, z, a2, p, a3, a4, q, a5, aa, ab, a6, a7, A int32
	var a8, a9, r, B, C, ba, bb, ac, bc, ad, bd, ae, af, ag, ah, be int32
	var bf, bg, bh, bi, bj, D, bk, bl, bm, ai, aj, bn, E, bo, bp, F int32
	var G, bq, br, bs, bt, bu, bv, s, bw, bx, by, bz, H, I, J, K int32
	var bA, bB, bC, bD, bE, bF, bG, bH, ak, al, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, t, bR, bS, bT, bU, bV, L, N, O, P, bW, bX, bY int32
	var bZ, b0, b1, u, b2, b3, b4 int32
	_ = bI
	v = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	d = l0
	e = l1
	Q = l2
	R = v
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	i = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	w = Q
	f = R
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	c = w
	U = v
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
p:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(i == V) != 0 {
		goto q
	}
	x = c
r:
	aK = m.G1
	if aK == 0 {
		k = d
		l = e
		n = x
		goto s
	}
	j = x
a:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	W = d
	X = e
u:
	k = W
	l = X
	n = j
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	E = k
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	F = E
	G = l
y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
c:
	bV = m.G1
	if bV == 0 {
		goto A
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
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = ar
	e = as
	Q = at
	R = au
	goto h
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = P
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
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
	i = aB
	goto j
k:
	aD = m.G0
	S = aD - 16
	m.G0 = S
	w = base.B2i32(d == 0)
	f = S
	goto l
m:
	if w != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	c = T
	U = base.B2i32(T == 0)
	goto n
o:
	if U != 0 {
		j = c
		goto a
	}
	if c&3 != 0 {
		j = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 5 {
		j = c
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	aI = Fn6640(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		L = d
		N = e
		O = c
		P = 0
		goto b
	}
	x = aI
	goto r
t:
	W = d - 1
	X = e + 4
	goto u
v:
	Y = 0
	aN = m.G1
	if aN == 2 {
		goto B
	}
	o = k
	g = l
	Z = Y
C:
	aV = m.G1
	if aV == 2 {
		goto D
	}
	z = Y
E:
	a2 = m.G1
	if a2 != 0 {
		goto F
	}
	p = base.B2i32(0 < o)
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
	q = o
I:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(z == aa) != 0 {
		goto J
	}
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	A = q
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
	r = A
	B = g
	C = p
O:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(z == 1) != 0 {
		goto P
	}
	ad = r
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 1
	bn = m.G1
	if bn == aj {
		L = k
		N = l
		O = n
		P = aj
		goto b
	}
	E = ai
	goto w
B:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	o = aS
	g = aT
	Z = aU
	goto C
e:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ah
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ag
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 12
	ai = 0
	goto d
D:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	z = a1
	goto E
F:
	p = Z
	goto G
H:
	if p != 0 {
		A = o
		goto M
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	q = a4
	goto I
J:
	ab = 0
	m.StepsLeft = b - 1
	Fn3986(m, q, 16800500, ab)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		ae = q
		af = g
		ag = p
		ah = ab
		goto e
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	r = A - 1
	B = a9
	C = g + 4
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn7428(m, r, C, B, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bc = m.G1
	if bc == ac {
		ae = r
		af = B
		ag = C
		ah = ac
		goto e
	}
	ad = bb
	goto Q
R:
	ai = ad
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	bp = *(*int32)(unsafe.Add(a, _consts[17]))
	F = bp
	G = f + 12
	goto y
z:
	br = m.G1
	if br == 2 {
		goto S
	}
	H = n
	I = F
	J = 1
	K = G
T:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto U
	}
	ak = 0
V:
	if base.B2i32(bA == 0)|base.B2i32(ak == 0) != 0 {
		goto W
	}
X:
	bK = m.G1
	if bK == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		L = F
		N = G
		O = n
		P = 2
		goto b
	}
	goto c
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	by = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bw
	I = bx
	J = by
	K = bz
	goto T
Y:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	goto f
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ak = bH
	goto V
W:
	al = 1
	m.StepsLeft = b - 1
	bI = Fn8642(m, H, I, J, K, al)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == al {
		goto Y
	}
	goto X
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn5099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ae, af, ag, ah, ai, h, aj, ak, al, am, an, e, o, f, x int32
	var y, ao, ap, aq, ar, as, at, au, i, av, O, aw, ax, g, ay, az int32
	var j, P, aA, aB, Q, aC, R, aD, k, aE, aF, l, aG, S, aH, aI int32
	var aJ, z, aK, A, aL, aM, T, B, U, aN, aO, C, aP, p, aQ, aR int32
	var aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, D, E, F, G int32
	var H, V, W, X, a3, a4, a5, a6, a7, a8, a9, Y, ba, bb, I, J int32
	var bc, bd, Z, q, K, L, N, be, aa, bf, bg, ab, bh, bi, bj, bk int32
	var bl, bm, bn, d, bo, bp, bq, ac, br, ad, bs, r, s, t, u, v int32
	var bt, bu, bv, bw, bx, by, n, bz, bA, bB int32
	w = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	e = l0
	o = l1
	f = l2
	x = w
	y = w
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	i = w
f:
	av = m.G1
	O = 0
	if base.B2i32(av == O)|base.B2i32(i == O) != 0 {
		goto g
	}
	g = y
h:
	ay = m.G1
	az = m.G1
	if az != 0 {
		goto i
	}
	j = base.B2i32(f != g)
j:
	if j != 0 {
		goto k
	}
	P = 1
l:
	if P != 0 {
		goto m
	}
	k = e
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	l = f
p:
	aG = m.G1
	if l != 0 {
		goto q
	}
	S = 1
r:
	if S != 0 {
		goto s
	}
	A = l
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	C = j
v:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(i == 3) != 0 {
		goto w
	}
	ad = k
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	e = aj
	o = an
	f = ak
	x = al
	y = am
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = v
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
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
	m.StepsLeft = b - 1
	aw = Fn6640(m)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		r = e
		s = f
		t = x
		u = y
		v = 0
		goto a
	}
	g = aw
	goto h
i:
	j = x
	goto j
k:
	P = ay
	goto l
m:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	R = e
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	k = R
	goto n
z:
	m.StepsLeft = b - 1
	aB = Fn5071(m, e, o, f)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aC = m.G1
	if aC == Q {
		r = e
		s = f
		t = j
		u = g
		v = Q
		goto a
	}
	R = aB
	goto A
B:
	m.StepsLeft = b
	return 2
o:
	aF = *(*int32)(unsafe.Add(a, _consts[47]))
	l = aF
	goto p
q:
	S = aG
	goto r
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	z = l
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	A = z
	goto t
C:
	m.StepsLeft = b - 1
	aI = Fn7932(m, 16800003, 4)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = k
		s = l
		t = j
		u = g
		v = 2
		goto a
	}
	z = aI
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[47])) = z
	goto F
u:
	aM = m.G0
	T = 16
	B = aM - T
	m.G0 = B
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = U
	aN = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aO = Fn8580(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + T
	C = base.B2i32(aO != 0)
	goto v
w:
	p = 0
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	D = g
	E = A
	F = k
	G = o
	H = C
	V = p
	W = p
	X = p
H:
	a3 = m.G1
	if a3 == 2 {
		goto I
	}
	Y = p
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	q = H
	K = V
	L = W
	N = X
L:
	be = m.G1
	aa = 0
	if base.B2i32(be == aa)|base.B2i32(Y == aa) != 0 {
		goto M
	}
	ab = q
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	br = m.G1
	if br == 1 {
		r = k
		s = A
		t = C
		u = g
		v = 3
		goto a
	}
	ad = ac
	goto x
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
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
	D = aV
	E = aW
	F = aX
	G = aY
	H = aZ
	V = a2
	W = a0
	X = a1
	goto H
P:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
	ac = 0
	goto b
I:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Y = a9
	goto J
K:
	bb = m.G0
	I = bb - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	bc = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if H != 0 {
		goto Q
	}
	Z = 1
R:
	q = Z
	K = bd
	L = I
	N = J
	goto L
Q:
	Z = 4
	goto R
M:
	m.StepsLeft = b - 1
	bf = Fn8761(m, N, D, E, F, G, q, K)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto P
	}
	ab = bf
	goto N
O:
	m.G0 = L + 16
	ac = ab
	goto b
y:
	m.StepsLeft = b
	return ad
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, K, L, N, O, i, P, Q, R, S, e, f, q, y, T int32
	var U, V, W, X, Y, Z, j, aa, k, ab, ac, h, z, ad, A, c int32
	var ae, af, ag, B, C, D, r, l, ah, E, ai, aj, F, g, d, ak int32
	var G, al, am, n, s, t, an, H, I, ao, ap, u, v, w, x, aq int32
	var ar, as, at, au, av, o, aw, ax, ay int32
	var az int64
	_ = az
	p = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	e = l0
	f = l1
	q = l2
	y = p
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	j = p
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	k = base.B2i32(e <= 0)
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	h = k
	z = p
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	r = e
	l = f
m:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(j == E) != 0 {
		goto n
	}
	F = r
o:
	g = l
	d = F
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	n = d
	s = g
	t = h
c:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = P
	f = Q
	q = R
	y = S
	goto e
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 16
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
	j = Z
	goto g
h:
	k = y
	goto i
j:
	if k != 0 {
		n = e
		s = f
		t = k
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	h = ac
	z = base.B2i32(e != 1)
	goto k
l:
	A = 0
	if z == A {
		g = f
		d = A
		goto a
	}
	if e != 2 {
		n = e
		s = f
		t = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = *(*int32)(unsafe.Add(a, _consts[48]))
	if c == ae {
		g = c
		d = 0
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	if af == c {
		g = c
		d = 1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[50]))
	if ag == c {
		g = c
		d = 2
		goto a
	}
	B = 1
	C = 0
	D = base.B2i32(c&B == C)
	if D == C {
		g = c
		d = c >> (uint(B) % 32)
		goto a
	}
	r = D
	l = c
	goto m
n:
	m.StepsLeft = b - 1
	ai = Fn5894(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		u = r
		v = l
		w = h
		x = 0
		goto b
	}
	F = ai
	goto o
p:
	m.StepsLeft = b - 1
	az = Fn5260(m, q, h, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	al = m.G1
	if al == G {
		u = d
		v = g
		w = h
		x = G
		goto b
	}
	goto q
r:
	m.StepsLeft = b
	return 1
s:
	H = 1
	I = 2
	m.StepsLeft = b - 1
	Fn8594(m, n, H, I)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == H {
		u = n
		v = s
		w = t
		x = I
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5155(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ak, al, am, an, ao, l, ap, aq, ar, as, d, L, N, O, at int32
	var au, av, aw, ax, ay, az, n, aA, aB, P, Q, o, c, p, aC, aD int32
	var e, aE, R, aF, S, aG, aH, h, aI, q, aJ, aK, T, D, U, aL int32
	var aM, r, s, t, aN, i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW int32
	var aX, aY, u, v, w, V, E, W, aZ, a0, a1, a2, a3, a4, a5, F int32
	var a6, a7, X, Y, x, a8, Z, a9, ba, j, bb, bc, aa, ab, bd, be int32
	var ac, bf, y, bg, bh, bi, bj, ad, bk, bl, ae, af, bm, bn, bo, bp int32
	var bq, br, g, bs, bt, bu, ag, bv, bw, z, A, B, bx, ah, ai, aj int32
	var by, bz, G, bA, bB, bC, H, I, J, K, bD, bE, bF, bG, bH, bI int32
	var C, bJ, bK, bL int32
	k = 0
	ak = m.G1
	if ak == 2 {
		goto f
	}
	d = l0
	L = k
	N = k
	O = k
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	n = k
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	o = L
	c = N
	p = O
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	e = o
m:
	aE = m.G1
	if e != 0 {
		goto n
	}
	R = 1
o:
	if R == 0 {
		z = d
		A = e
		B = c
		goto a
	}
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(n == S) != 0 {
		goto p
	}
	h = d
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	r = h
	s = e
	t = c
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
w:
	z = r
	A = s
	B = t
a:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	ah = z
	ai = A
	aj = B
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	G = ah
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ap
	L = as
	N = aq
	O = ar
	goto g
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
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
	n = az
	goto i
j:
	aB = m.G0
	P = aB - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	o = Q
	c = base.B2i32(Q == 0)
	p = P
	goto k
l:
	if c != 0 {
		ah = d
		ai = o
		aj = c
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+8)))
	e = base.B2i32(aD < 0)
	goto m
n:
	R = aE
	goto o
p:
	m.StepsLeft = b - 1
	aG = Fn5050(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = d
		I = e
		J = c
		K = 0
		goto b
	}
	h = aG
	goto q
r:
	if h == 0 {
		z = h
		A = e
		B = c
		goto a
	}
	q = h + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ == 0 {
		z = q
		A = e
		B = c
		goto a
	}
	aK = m.G0
	T = 16
	D = aK - T
	m.G0 = D
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	aL = *(*int32)(unsafe.Add(a, uint32(U+28)))
	*(*int32)(unsafe.Add(a, uint32(aL+144))) = 2
	m.G0 = D + T
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	r = q
	s = aM
	t = p + 12
	goto s
t:
	i = 0
	aO = m.G1
	if aO == 2 {
		goto E
	}
	u = s
	v = t
	w = i
	V = i
	E = i
	W = i
F:
	aZ = m.G1
	if aZ == 2 {
		goto G
	}
	F = i
H:
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	Y = V
	x = W
J:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(F == Z) != 0 {
		goto K
	}
	j = w
L:
	bb = m.G1
	bc = m.G1
	if bc != 0 {
		goto M
	}
	aa = base.B2i32(j == 2)
N:
	if aa != 0 {
		goto O
	}
	ab = 1
P:
	if ab == 0 {
		goto c
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(F == 1) != 0 {
		goto Q
	}
	y = E
R:
	bg = m.G1
	if bg == 0 {
		goto S
	}
c:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bv = m.G1
	if bv == ag {
		H = r
		I = s
		J = t
		K = ag
		goto b
	}
	goto u
E:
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
	u = aT
	v = aY
	w = aU
	V = aV
	E = aX
	W = aW
	goto F
e:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = af
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 24
	goto d
G:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	F = a5
	goto H
I:
	a7 = m.G0
	X = a7 - 16
	m.G0 = X
	Y = 0
	x = X
	goto J
K:
	m.StepsLeft = b - 1
	a9 = Fn6527(m, u, w)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ae = w
		af = 0
		goto e
	}
	j = a9
	goto L
M:
	aa = u
	goto N
O:
	ab = bb
	goto P
Q:
	m.StepsLeft = b - 1
	be = Fn4014(m, j, 18073532)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bf = m.G1
	if bf == ac {
		ae = j
		af = ac
		goto e
	}
	y = be
	goto R
S:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if v != 0 {
		goto U
	}
V:
	if bh == -1 {
		goto W
	}
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ad
	bk = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	*(*int32)(unsafe.Add(a, uint32(bk+144))) = j
	goto c
U:
	bi = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	goto V
W:
	bj = *(*int32)(unsafe.Add(a, uint32(y+8)))
	*(*int32)(unsafe.Add(a, _consts[51])) = bj
	goto c
T:
	m.G0 = x + 16
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto w
x:
	m.G0 = p + 16
	m.StepsLeft = b
	return 2
z:
	bz = *(*int32)(unsafe.Add(a, _consts[46]))
	G = bz
	goto A
B:
	m.StepsLeft = b - 1
	Fn3986(m, G, 16848282, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		H = G
		I = ai
		J = aj
		K = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5203(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ak, al, am, an, ao, v, ap, aq, ar, f, w, h, as, at, au int32
	var av, aw, ax, ay, i, az, R, aA, aB, x, aC, j, aD, aE, S, e int32
	var k, aF, aG, aH, y, T, aI, U, aJ, aK, V, aL, W, z, X, aM int32
	var aN, l, n, aO, g, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, A, B, C, D, E, Y, Z, aa, a2, a3, a4, a5, a6 int32
	var a7, a8, ab, a9, ba, F, G, bb, bc, ac, o, H, I, J, bd, ad int32
	var be, bf, ae, bg, bh, bi, bj, bk, bl, bm, d, bn, bo, bp, af, ag int32
	var bq, K, br, p, L, N, bs, bt, bu, O, bv, ah, ai, aj, bw, bx int32
	var P, by, bz, bA, q, r, s, t, bB, bC, bD, bE, bF, bG, Q, bH int32
	var bI, bJ int32
	u = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	f = l0
	w = u
	h = u
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	i = u
g:
	az = m.G1
	R = 0
	if base.B2i32(az == R)|base.B2i32(i == R) != 0 {
		goto h
	}
	x = w
i:
	aC = m.G1
	if aC != 0 {
		goto j
	}
	j = base.B2i32(x == 0)
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	e = f
	k = j
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	l = k
	n = h
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	K = e
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	p = K
	L = l
	N = n
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	O = p
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = O
	ai = L
	aj = N
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	P = ah
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = ap
	w = ar
	h = aq
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = t
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = s
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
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
	i = ay
	goto g
h:
	m.StepsLeft = b - 1
	aA = Fn5086(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		q = f
		r = w
		s = h
		t = 0
		goto a
	}
	x = aA
	goto i
j:
	j = x
	goto k
l:
	if j != 0 {
		ah = f
		ai = j
		aj = h
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	S = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	e = S
	k = base.B2i32(S == 0)
	goto m
n:
	if k != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG&31 == 11 {
		p = e
		L = k
		N = h
		goto s
	}
b:
	aH = m.G0
	y = aH - 16
	m.G0 = y
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = T
	aI = *(*int32)(unsafe.Add(a, uint32(T+8)))
	m.StepsLeft = b - 1
	U = Fn8598(m, aI)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto C
	}
	V = 0
D:
	m.G0 = y + 16
	aL = m.G0
	W = 16
	z = aL - W
	m.G0 = z
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = X
	aM = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	aN = Fn8580(m, aM)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + W
	l = V
	n = base.B2i32(aN != 0)
	goto o
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(U+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+32)))
	V = aK
	goto D
p:
	g = 0
	aP = m.G1
	if aP == 2 {
		goto E
	}
	A = e
	B = l
	C = g
	D = g
	E = n
	Y = g
	Z = g
	aa = g
F:
	a2 = m.G1
	if a2 == 2 {
		goto G
	}
	ab = g
H:
	a9 = m.G1
	if a9 == 0 {
		goto I
	}
	o = E
	H = Y
	I = Z
	J = aa
J:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(ab == ad) != 0 {
		goto K
	}
	ae = o
L:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bq = m.G1
	if bq == ag {
		q = e
		r = l
		s = n
		t = ag
		goto a
	}
	K = af
	goto q
E:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 32
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = aU
	B = aV
	C = aW
	D = aX
	E = aY
	Y = a1
	Z = aZ
	aa = a0
	goto F
N:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 32
	af = 0
	goto c
G:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto H
I:
	ba = m.G0
	F = ba - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	bb = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	if E != 0 {
		goto O
	}
	ac = 0
P:
	o = ac
	H = bc
	I = F
	J = G
	goto J
O:
	ac = 3
	goto P
K:
	m.StepsLeft = b - 1
	be = Fn8761(m, J, A, B, C, D, o, H)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto N
	}
	ae = be
	goto L
M:
	m.G0 = I + 16
	af = ae
	goto c
r:
	m.StepsLeft = b
	return K
t:
	m.StepsLeft = b - 1
	bt = Fn5149(m, p)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		q = p
		r = L
		s = N
		t = 2
		goto a
	}
	O = bt
	goto u
v:
	m.StepsLeft = b
	return O
x:
	bx = *(*int32)(unsafe.Add(a, _consts[18]))
	P = bx
	goto y
z:
	m.StepsLeft = b - 1
	Fn3986(m, P, 16849249, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		q = P
		r = ai
		s = aj
		t = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bb, bc, bd, be, bf, V, bg, bh, bi, d, n, at, bj, bk, bl int32
	var bm, bn, bo, bp, o, bq, g, br, bs, au, av, aw, h, i, bt, W int32
	var ax, bu, ay, bv, bw, bx, az, by, aA, w, bz, x, bA, bB, bC, bD int32
	var bE, y, bF, bG, bH, bI, z, X, aB, Y, bJ, bK, bL, bM, bN, bO int32
	var bP, A, bQ, bR, B, bS, aC, Z, j, k, l, bT, e, bU, aD, aE int32
	var C, p, D, aa, bV, E, ab, ac, bW, aF, bX, bY, ad, bZ, aG, b0 int32
	var F, b1, ae, aH, aI, af, aJ, aK, aL, b2, aM, ag, ah, ai, b3, b4 int32
	var G, b5, aN, b6, b7, q, H, I, J, b8, b9, ca, aj, ak, al, am int32
	var an, cb, cc, cd, ce, cf, cg, K, ch, ci, cj, aO, aP, ck, L, cl int32
	var N, cm, cn, co, cp, cq, aQ, cr, cs, c, aR, ct, cu, cv, cw, cx int32
	var cy, cz, ao, cA, aS, aT, ap, r, aU, cB, aV, aW, cC, f, cD, aX int32
	var aY, aZ, cE, a0, cF, cG, a1, aq, O, cH, a2, cI, cJ, a3, s, t int32
	var cK, a4, a5, cL, cM, ar, cN, a6, cO, cP, a7, a8, a9, cQ, cR, cS int32
	var cT, cU, cV, ba, cW, cX, cY, cZ, c0, u, P, Q, c1, c2, c3, R int32
	var S, T, U, c4, c5, c6, c7, c8, c9, as, da, db, dc int32
	v = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	d = l0
	n = v
	at = v
k:
	bj = m.G1
	if bj == 2 {
		goto l
	}
	o = v
m:
	bq = m.G1
	if bq != 0 {
		goto n
	}
	g = base.B2i32(d == 0)
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	aw = v
	h = n
	i = g
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
s:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(o == ay) != 0 {
		goto t
	}
u:
	bw = m.G1
	if bw == 0 {
		goto v
	}
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	w = d
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	L = w
A:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
C:
	c0 = m.G1
	if c0 == 0 {
		goto D
	}
	u = L
	P = h
	Q = i
c:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	bh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = bg
	n = bi
	at = bh
	goto k
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = U
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(as))) = R
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = S
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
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
	o = bp
	goto m
n:
	g = at
	goto o
p:
	if g != 0 {
		u = d
		P = n
		Q = g
		goto c
	}
	if d&3 != 0 {
		u = d
		P = n
		Q = g
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		u = d
		P = n
		Q = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = au & -2
	aw = av
	h = au
	i = av
	goto q
r:
	W = aw
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17968256 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ax != 0 {
		W = ax
		goto H
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4012(m, i, 17968256)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		R = d
		S = h
		T = i
		U = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	az = d + 20
	if h&1 != 0 {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = by
J:
	w = aA
	goto y
I:
	aA = az
	goto J
z:
	x = 0
	bA = m.G1
	if bA == 2 {
		goto K
	}
	z = w
	X = x
	aB = x
	Y = x
L:
	bJ = m.G1
	if bJ == 2 {
		goto M
	}
	A = x
N:
	bQ = m.G1
	if bQ == 0 {
		goto O
	}
	B = aB
P:
	bS = m.G1
	if B != 0 {
		goto Q
	}
	aC = 1
R:
	if aC != 0 {
		goto S
	}
	af = z
	aJ = X
	aK = B
	aL = Y
T:
	b2 = m.G1
	if b2 == 0 {
		goto U
	}
	aM = af
	ag = aJ
	ah = aK
	ai = aL
V:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
	G = aM
X:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(A == 1) != 0 {
		goto Y
	}
Z:
	b7 = m.G1
	if b7 == 0 {
		goto aa
	}
	q = G
	H = ag
	I = ah
	J = ai
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(A == 2) != 0 {
		goto ab
	}
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = 1
	ck = m.G1
	if ck == aP {
		R = w
		S = h
		T = i
		U = aP
		goto a
	}
	L = aO
	goto A
K:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = bF
	X = bI
	aB = bG
	Y = bH
	goto L
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = an
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aO = 0
	goto f
M:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	A = bP
	goto N
O:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	B = base.B2i32(bR&2 == 0)
	goto P
Q:
	aC = bS
	goto R
S:
	Z = z
	j = X
	k = B
	l = Y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto af
	}
	C = Z
	p = j
	D = k
	aa = l
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	ac = aa
ai:
	bW = m.G1
	aF = 0
	if base.B2i32(bW == aF)|base.B2i32(A == aF) != 0 {
		goto aj
	}
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
	ad = ac
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	aH = C
	aI = D
ao:
	af = aH
	aJ = p
	aK = aI
	aL = ad
	goto T
af:
	e = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if e == 2 {
		aM = e
		ag = j
		ah = k
		ai = l
		goto V
	}
	if e == 0 {
		q = e
		H = j
		I = k
		J = l
		goto d
	}
	if e&3 != 0 {
		q = e
		H = j
		I = k
		J = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if bU&31 != 12 {
		q = e
		H = j
		I = k
		J = l
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aE = aD & -2
	C = e
	p = aD
	D = aE
	aa = aE
	goto ag
ah:
	E = aa
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17968256 {
		ad = E
		goto am
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if ab != 0 {
		E = ab
		goto ap
	}
	ac = ab
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4012(m, D, 17968256)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aj = C
		ak = p
		al = D
		am = ac
		an = 0
		goto e
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	aG = C + 20
	if p&1 == 0 {
		goto aq
	}
	F = aG
ar:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(F+9))))
	ae = b1 & 2
	if ae != 0 {
		Z = F
		j = p
		k = ae
		l = ad
		goto ae
	}
	aH = F
	aI = ae
	goto ao
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = b0
	goto ar
U:
	aO = af
	goto f
W:
	b4 = *(*int32)(unsafe.Add(a, _consts[52]))
	G = b4
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3986(m, G, 16985207, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b6 = m.G1
	if b6 == aN {
		aj = G
		ak = ag
		al = ah
		am = ai
		an = aN
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn4013(m, q, 16829731)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aj = q
		ak = H
		al = I
		am = J
		an = 2
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	N = 0
	cm = m.G1
	if cm == 2 {
		goto as
	}
	c = L
	aR = N
at:
	ct = m.G1
	if ct == 2 {
		goto au
	}
	ao = N
av:
	cA = m.G1
	if cA == 0 {
		goto aw
	}
	ap = N
	r = aR
	aU = N
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	aW = ap
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
	aq = c
	O = r
aB:
	cH = m.G1
	a2 = 0
	if base.B2i32(cH == a2)|base.B2i32(ao == a2) != 0 {
		goto aC
	}
	a3 = aq
aD:
	s = a3
	t = O
b:
	cK = m.G1
	if cK == 0 {
		goto g
	}
	a4 = s
	a5 = t
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	ar = a4
aG:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ao == 1) != 0 {
		goto aH
	}
aI:
	cP = m.G1
	if cP == 0 {
		goto aJ
	}
g:
	cZ = m.G1
	if cZ == 1 {
		R = L
		S = h
		T = i
		U = 2
		goto a
	}
	goto C
as:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c = cr
	aR = cs
	goto at
h:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = a9
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a7
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	goto g
au:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ao = cz
	goto av
aw:
	aS = c + 16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	ap = aT
	r = aS
	aU = base.B2i32(aT == 0)
	goto ax
ay:
	if aU != 0 {
		a4 = c
		a5 = r
		goto aE
	}
	aV = ap - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	aW = aV
	goto az
aA:
	if aW != 0 {
		s = c
		t = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		s = c
		t = f
		goto b
	}
	if f&3 != 0 {
		s = c
		t = f
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD&2079 != 5 {
		s = c
		t = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX == 0 {
		goto i
	}
	aY = c + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ&2 != 0 {
		goto aK
	}
	a0 = aZ
aL:
	if a0&4 == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn9660(m, cF, cG)
	a = m.M
	b = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	a1 = c + 8
	*(*int64)(unsafe.Add(a, uint32(a1))) = 8589934592
	aq = a1
	O = f
	goto aB
aK:
	m.StepsLeft = b - 1
	Fn9842(m, aX)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = cE
	goto aL
aC:
	m.StepsLeft = b - 1
	cI = Fn7619(m, O)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a7 = aq
		a8 = O
		a9 = 0
		goto h
	}
	a3 = cI
	goto aD
aF:
	cM = *(*int32)(unsafe.Add(a, _consts[53]))
	ar = cM
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3986(m, ar, 16985425, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cO = m.G1
	if cO == a6 {
		a7 = ar
		a8 = a5
		a9 = a6
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return 2
E:
	m.StepsLeft = b - 1
	Fn4013(m, u, 16829731)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		R = u
		S = P
		T = Q
		U = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5322(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, l, at, K, au, av int32
	var aw, ax, ay, L, az, aA, n, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, o, aK, P, u, aL, aM, e, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17968256 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 17968256)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	n = l
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	o = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn3245(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	e = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16829731)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5323(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ah, ai, aj, ak, al, A, am, an, c, B, ao, ap, aq, ar, as int32
	var at, au, r, av, C, D, s, f, E, aw, F, G, ax, e, ay, H int32
	var I, J, az, K, L, aA, aB, N, t, n, aC, O, u, aD, aE, aF int32
	var aG, aH, P, aI, aJ, d, Q, aK, aL, aM, aN, aO, aP, aQ, o, aR int32
	var g, aS, aT, p, q, R, S, aU, T, aV, aW, aX, U, h, aY, i int32
	var aZ, V, a0, a1, W, a2, a3, v, a4, a5, a6, w, x, y, a7, a8 int32
	var a9, ba, bb, bc, X, bd, be, bf, Y, bg, Z, j, k, bh, aa, ab int32
	var bi, bj, z, bk, ac, bl, bm, ad, ae, af, bn, bo, bp, bq, br, bs int32
	var ag, bt, bu, bv int32
	l = 0
	ah = m.G1
	if ah == 2 {
		goto g
	}
	c = l0
	B = l
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	r = l
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	s = l
	f = B
	E = l
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	G = s
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	t = c
	n = f
p:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(r == O) != 0 {
		goto q
	}
	Z = t
r:
	j = Z
	k = n
a:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	aa = j
	ab = k
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	z = aa
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
x:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = am
	B = an
	goto h
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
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
	r = au
	goto j
k:
	C = c + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	s = D
	f = C
	E = base.B2i32(D == 0)
	goto l
m:
	if E != 0 {
		aa = c
		ab = f
		goto t
	}
	F = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = F
	goto n
o:
	if G != 0 {
		j = c
		k = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		j = c
		k = e
		goto a
	}
	if e&3 != 0 {
		j = c
		k = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay&2079 != 5 {
		j = c
		k = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto b
	}
	I = c + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J&2 != 0 {
		goto z
	}
	K = J
A:
	if K&4 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(L-8)))
	if aA != aB {
		goto B
	}
	m.StepsLeft = b - 1
	Fn9842(m, L-24)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	N = c + 8
	*(*int64)(unsafe.Add(a, uint32(N))) = 8589934592
	t = N
	n = e
	goto p
z:
	m.StepsLeft = b - 1
	Fn9842(m, H)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	K = az
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[51])) = 28
	goto b
q:
	u = 0
	aD = m.G1
	if aD == 2 {
		goto C
	}
	d = n
	Q = u
D:
	aK = m.G1
	if aK == 2 {
		goto E
	}
	o = u
F:
	aR = m.G1
	if aR != 0 {
		goto G
	}
	g = base.B2i32(d == 0)
H:
	aS = m.G1
	aT = m.G1
	if aT != 0 {
		goto I
	}
	if g != 0 {
		i = g
		goto c
	}
	if d&3 != 0 {
		i = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&2048 != 0 {
		i = p
		goto c
	}
	q = p
	R = base.B2i32(p&16415 != 16389)
J:
	if R != 0 {
		goto K
	}
	S = 1
L:
	if S != 0 {
		goto M
	}
	h = q
N:
	aY = m.G1
	if aY == 0 {
		goto O
	}
	i = h
c:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 1) != 0 {
		goto P
	}
Q:
	a1 = m.G1
	if a1 == 0 {
		goto R
	}
	W = i
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
	v = d
U:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 2) != 0 {
		goto V
	}
W:
	a6 = m.G1
	if a6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = m.G1
	if bg == 1 {
		ad = t
		ae = n
		af = 0
		goto e
	}
	Z = Y
	goto r
C:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = aI
	Q = aJ
	goto D
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = y
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = x
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	Y = 0
	goto f
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto F
G:
	g = Q
	goto H
I:
	q = g
	R = u
	goto J
K:
	S = aS
	goto L
M:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(o == T) != 0 {
		goto Y
	}
Z:
	aW = m.G1
	if aW != 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aX
ab:
	h = U
	goto N
Y:
	m.StepsLeft = b - 1
	Fn7557(m, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		w = d
		x = q
		y = 0
		goto d
	}
	goto Z
aa:
	U = q
	goto ab
O:
	if h&524288 == 0 {
		W = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h & -524289
	Y = d
	goto f
P:
	m.StepsLeft = b - 1
	Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	a0 = m.G1
	if a0 == V {
		w = d
		x = i
		y = V
		goto d
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a3 = *(*int32)(unsafe.Add(a, _consts[54]))
	v = a3
	goto U
V:
	m.StepsLeft = b - 1
	Fn3986(m, v, 16860396, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		w = v
		x = W
		y = 2
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return
u:
	bj = *(*int32)(unsafe.Add(a, _consts[53]))
	z = bj
	goto v
w:
	m.StepsLeft = b - 1
	Fn3986(m, z, 16985425, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bl = m.G1
	if bl == ac {
		ad = z
		ae = ab
		af = ac
		goto e
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, k, e, l, ap int32
	var aq, a4, a5, a6, a7, a8, a9, ba, v, bb, bc, P, ar, bd, Q, as int32
	var be, bf, w, d, bg, bh, R, at, bi, au, bj, bk, x, bl, av, y int32
	var bm, aw, S, bn, bo, T, bp, f, U, bq, z, br, A, bs, bt, bu int32
	var bv, bw, B, bx, by, bz, bA, c, n, ax, o, bB, bC, bD, bE, bF int32
	var bG, bH, p, bI, g, bJ, bK, ay, az, V, C, q, bL, D, W, X int32
	var bM, aA, bN, bO, aB, bP, aC, aD, bQ, aE, E, Y, bR, bS, aF, bT int32
	var F, bU, Z, aa, r, s, t, bV, bW, bX, aG, aH, aI, bY, bZ, ab int32
	var b0, b1, b2, G, H, I, J, K, b3, b4, b5, b6, b7, b8, L, b9 int32
	var ca, cb, aJ, aK, cc, ac, cd, ad, ce, cf, cg, ch, ci, h, cj, ck int32
	var cl, cm, cn, co, ae, af, ag, N, aL, aM, cp, cq, cr, cs, ct, cu int32
	var cv, aN, cw, cx, ah, aO, ai, aj, cy, aP, cz, cA, aQ, cB, cC, cD int32
	var cE, cF, cG, cH, i, cI, cJ, cK, aR, cL, aS, aT, cM, ak, al, am int32
	var an, ao, cN, cO, cP, cQ, cR, cS, u, cT, cU, cV int32
	O = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	k = l0
	e = l1
	l = l2
	ap = O
	aq = O
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	v = O
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	w = ap
	d = aq
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	y = w
m:
	bm = m.G1
	aw = 0
	if base.B2i32(bm == aw)|base.B2i32(v == aw) != 0 {
		goto n
	}
	T = l
o:
	bp = m.G1
	if bp == 0 {
		aT = T
		goto p
	}
	f = T
	U = y
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	z = k
s:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	ac = e
u:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(v == 2) != 0 {
		goto v
	}
	aS = f
w:
	aT = aS
p:
	cM = m.G1
	if cM == 0 {
		goto x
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
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aZ
	e = a3
	l = a0
	ap = a1
	aq = a2
	goto g
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ao
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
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
	v = ba
	goto i
j:
	bc = m.G0
	P = 16
	ar = bc - P
	m.G0 = ar
	bd = m.G0
	Q = bd - P
	m.G0 = Q
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = as
	be = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bf = Fn8581(m, be)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + P
	w = base.B2i32(bf != 0)
	d = ar
	goto k
l:
	if w != 0 {
		f = l
		U = w
		goto q
	}
	bh = m.G0
	R = bh - 16
	m.G0 = R
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	bi = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	au = Fn8598(m, bi)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto y
	}
	x = 0
z:
	m.G0 = R + 16
	if x&1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bl = Fn7938(m, x)
	a = m.M
	b = m.StepsLeft
	av = bl
B:
	y = av
	goto m
y:
	bj = *(*int32)(unsafe.Add(a, uint32(au+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	x = bk
	goto z
A:
	av = x<<8 | 14
	goto B
n:
	S = 0
	m.StepsLeft = b - 1
	bn = Fn3836(m, l, y, k, e, S, S)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = k
		al = e
		am = l
		an = y
		ao = S
		goto b
	}
	T = bn
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	z = d + 4
	goto s
t:
	A = 0
	bs = m.G1
	if bs == 2 {
		goto C
	}
	c = f
	n = A
	ax = A
	o = A
D:
	bB = m.G1
	if bB == 2 {
		goto E
	}
	p = A
F:
	bI = m.G1
	if bI != 0 {
		goto G
	}
	g = base.B2i32(c == 0)
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	V = n
	C = g
	q = o
J:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	X = V
L:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(p == aA) != 0 {
		goto M
	}
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	aB = X
P:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	E = aB
	Y = C
R:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	F = Y
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	r = E
	s = F
	t = q
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(p == 2) != 0 {
		goto V
	}
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	aG = r
	aH = s
	aI = t
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
	ab = c
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 1
	cc = m.G1
	if cc == aK {
		ak = z
		al = e
		am = f
		an = U
		ao = aK
		goto b
	}
	ac = aJ
	goto u
C:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = bx
	n = by
	ax = bA
	o = bz
	goto D
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(L))) = G
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aJ = 0
	goto d
E:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	p = bH
	goto F
G:
	g = ax
	goto H
I:
	if g != 0 {
		r = n
		s = g
		t = o
		goto c
	}
	if c&3 != 0 {
		r = n
		s = g
		t = o
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		r = n
		s = g
		t = o
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = ay & -2
	V = az
	C = az
	q = ay
	goto J
K:
	D = V
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17968256 {
		aB = D
		goto P
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if W != 0 {
		D = W
		goto ae
	}
	X = W
	goto L
M:
	m.StepsLeft = b - 1
	Fn4012(m, C, 17968256)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		G = c
		H = X
		I = C
		J = q
		K = 0
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aC = c + 20
	aD = q & 1
	if aD != 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = bQ
ag:
	E = aE
	Y = aD
	goto R
af:
	aE = aC
	goto ag
S:
	m.StepsLeft = b - 1
	bS = Fn5314(m, E)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bT = m.G1
	if bT == aF {
		G = c
		H = E
		I = Y
		J = q
		K = aF
		goto a
	}
	F = bS
	goto T
U:
	Z = F + 16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		aG = Z
		aH = F
		aI = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	aJ = c
	goto d
V:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16829731)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		G = c
		H = r
		I = s
		J = t
		K = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bZ = *(*int32)(unsafe.Add(a, _consts[53]))
	ab = bZ
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3986(m, ab, 16984115, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = ab
		H = aG
		I = aH
		J = aI
		K = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = 0
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	ae = 3094
	af = z
	ag = 3028
	N = ac
	aL = ad
	aM = ad
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	aN = ad
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	ai = aL
	aj = aM
am:
	cy = m.G1
	aP = 0
	if base.B2i32(cy == aP)|base.B2i32(aN == aP) != 0 {
		goto an
	}
	aQ = N
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		ak = z
		al = ac
		am = f
		an = U
		ao = 2
		goto b
	}
	aS = aR
	goto w
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 24
	ci = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ae = cj
	af = ck
	ag = cl
	N = cm
	aL = co
	aM = cn
	goto ai
aq:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aR = 0
	goto e
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aN = cv
	goto ak
al:
	cx = m.G0
	ah = cx - 16
	m.G0 = ah
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aO
	ai = aO
	aj = ah
	goto am
an:
	m.StepsLeft = b - 1
	cz = Fn4142(m, ai, ae, af, ag, N)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aq
	}
	aQ = cz
	goto ao
ap:
	m.G0 = aj + 16
	aR = aQ
	goto e
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return aT
}
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, k, e, l, ap int32
	var aq, a4, a5, a6, a7, a8, a9, ba, v, bb, bc, P, ar, bd, Q, as int32
	var be, bf, w, d, bg, bh, R, at, bi, au, bj, bk, x, bl, av, y int32
	var bm, aw, S, bn, bo, T, bp, f, U, bq, z, br, A, bs, bt, bu int32
	var bv, bw, B, bx, by, bz, bA, c, n, ax, o, bB, bC, bD, bE, bF int32
	var bG, bH, p, bI, g, bJ, bK, ay, az, V, C, q, bL, D, W, X int32
	var bM, aA, bN, bO, aB, bP, aC, aD, bQ, aE, E, Y, bR, bS, aF, bT int32
	var F, bU, Z, aa, r, s, t, bV, bW, bX, aG, aH, aI, bY, bZ, ab int32
	var b0, b1, b2, G, H, I, J, K, b3, b4, b5, b6, b7, b8, L, b9 int32
	var ca, cb, aJ, aK, cc, ac, cd, ad, ce, cf, cg, ch, ci, h, cj, ck int32
	var cl, cm, cn, co, ae, af, ag, N, aL, aM, cp, cq, cr, cs, ct, cu int32
	var cv, aN, cw, cx, ah, aO, ai, aj, cy, aP, cz, cA, aQ, cB, cC, cD int32
	var cE, cF, cG, cH, i, cI, cJ, cK, aR, cL, aS, aT, cM, ak, al, am int32
	var an, ao, cN, cO, cP, cQ, cR, cS, u, cT, cU, cV int32
	O = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	k = l0
	e = l1
	l = l2
	ap = O
	aq = O
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	v = O
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	w = ap
	d = aq
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	y = w
m:
	bm = m.G1
	aw = 0
	if base.B2i32(bm == aw)|base.B2i32(v == aw) != 0 {
		goto n
	}
	T = l
o:
	bp = m.G1
	if bp == 0 {
		aT = T
		goto p
	}
	f = T
	U = y
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	z = k
s:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	ac = e
u:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(v == 2) != 0 {
		goto v
	}
	aS = f
w:
	aT = aS
p:
	cM = m.G1
	if cM == 0 {
		goto x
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
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = aZ
	e = a3
	l = a0
	ap = a1
	aq = a2
	goto g
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ao
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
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
	v = ba
	goto i
j:
	bc = m.G0
	P = 16
	ar = bc - P
	m.G0 = ar
	bd = m.G0
	Q = bd - P
	m.G0 = Q
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = as
	be = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bf = Fn8581(m, be)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + P
	w = base.B2i32(bf != 0)
	d = ar
	goto k
l:
	if w != 0 {
		f = l
		U = w
		goto q
	}
	bh = m.G0
	R = bh - 16
	m.G0 = R
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = at
	bi = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	au = Fn8598(m, bi)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		goto y
	}
	x = 0
z:
	m.G0 = R + 16
	if x&1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bl = Fn7938(m, x)
	a = m.M
	b = m.StepsLeft
	av = bl
B:
	y = av
	goto m
y:
	bj = *(*int32)(unsafe.Add(a, uint32(au+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	x = bk
	goto z
A:
	av = x<<8 | 14
	goto B
n:
	S = 0
	m.StepsLeft = b - 1
	bn = Fn3836(m, l, y, k, e, S, S)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ak = k
		al = e
		am = l
		an = y
		ao = S
		goto b
	}
	T = bn
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	z = d + 4
	goto s
t:
	A = 0
	bs = m.G1
	if bs == 2 {
		goto C
	}
	c = f
	n = A
	ax = A
	o = A
D:
	bB = m.G1
	if bB == 2 {
		goto E
	}
	p = A
F:
	bI = m.G1
	if bI != 0 {
		goto G
	}
	g = base.B2i32(c == 0)
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
	V = n
	C = g
	q = o
J:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	X = V
L:
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(p == aA) != 0 {
		goto M
	}
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	aB = X
P:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	E = aB
	Y = C
R:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	F = Y
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	r = E
	s = F
	t = q
c:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(p == 2) != 0 {
		goto V
	}
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
	aG = r
	aH = s
	aI = t
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
	ab = c
aa:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = 1
	cc = m.G1
	if cc == aK {
		ak = z
		al = e
		am = f
		an = U
		ao = aK
		goto b
	}
	ac = aJ
	goto u
C:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = bx
	n = by
	ax = bA
	o = bz
	goto D
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(L))) = G
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aJ = 0
	goto d
E:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	p = bH
	goto F
G:
	g = ax
	goto H
I:
	if g != 0 {
		r = n
		s = g
		t = o
		goto c
	}
	if c&3 != 0 {
		r = n
		s = g
		t = o
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		r = n
		s = g
		t = o
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = ay & -2
	V = az
	C = az
	q = ay
	goto J
K:
	D = V
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17968256 {
		aB = D
		goto P
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if W != 0 {
		D = W
		goto ae
	}
	X = W
	goto L
M:
	m.StepsLeft = b - 1
	Fn4012(m, C, 17968256)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		G = c
		H = X
		I = C
		J = q
		K = 0
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aC = c + 20
	aD = q & 1
	if aD != 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = bQ
ag:
	E = aE
	Y = aD
	goto R
af:
	aE = aC
	goto ag
S:
	m.StepsLeft = b - 1
	bS = Fn5314(m, E)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bT = m.G1
	if bT == aF {
		G = c
		H = E
		I = Y
		J = q
		K = aF
		goto a
	}
	F = bS
	goto T
U:
	Z = F + 16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		aG = Z
		aH = F
		aI = aa
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	aJ = c
	goto d
V:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16829731)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		G = c
		H = r
		I = s
		J = t
		K = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bZ = *(*int32)(unsafe.Add(a, _consts[53]))
	ab = bZ
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3986(m, ab, 16984115, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = ab
		H = aG
		I = aH
		J = aI
		K = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ad = 0
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	ae = 3095
	af = z
	ag = 3028
	N = ac
	aL = ad
	aM = ad
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	aN = ad
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	ai = aL
	aj = aM
am:
	cy = m.G1
	aP = 0
	if base.B2i32(cy == aP)|base.B2i32(aN == aP) != 0 {
		goto an
	}
	aQ = N
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		ak = z
		al = ac
		am = f
		an = U
		ao = 2
		goto b
	}
	aS = aR
	goto w
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 24
	ci = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ae = cj
	af = ck
	ag = cl
	N = cm
	aL = co
	aM = cn
	goto ai
aq:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aR = 0
	goto e
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aN = cv
	goto ak
al:
	cx = m.G0
	ah = cx - 16
	m.G0 = ah
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aO
	ai = aO
	aj = ah
	goto am
an:
	m.StepsLeft = b - 1
	cz = Fn4142(m, ai, ae, af, ag, N)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aq
	}
	aQ = cz
	goto ao
ap:
	m.G0 = aj + 16
	aR = aQ
	goto e
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return aT
}
func Fn5479(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, X, Y, Z, aa, ab, p, ac, ad, ae, c, B, C, af, ag, ah int32
	var ai, aj, ak, al, q, am, an, ao, ap, h, aq, r, ar, D, s, t int32
	var E, as, d, at, au, i, av, e, f, F, u, G, H, v, I, g int32
	var aw, ax, ay, j, J, K, az, w, L, aA, aB, N, aC, aD, O, k int32
	var l, aE, aF, n, aG, P, aH, Q, aI, R, x, y, aJ, aK, z, aL int32
	var S, aM, T, U, V, W, aN, aO, aP, aQ, aR, aS, A, aT, aU, aV int32
	o = 0
	X = m.G1
	if X == 2 {
		goto g
	}
	c = l0
	B = o
	C = o
h:
	af = m.G1
	if af == 2 {
		goto i
	}
	q = o
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	k = B
	l = C
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	n = l
n:
	aG = m.G1
	P = 0
	if base.B2i32(aG == P)|base.B2i32(q == P) != 0 {
		goto o
	}
p:
	Q = n
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	x = k
	y = Q
s:
	aJ = m.G1
	if aJ == 0 {
		goto t
	}
	z = c
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
b:
	m.StepsLeft = b
	return
g:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = ac
	B = ae
	C = ad
	goto h
d:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = W
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = T
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	m.StepsLeft = b
	return
i:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	q = al
	goto j
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if an != 1 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+116)))
	m.StepsLeft = b - 1
	Fn4608(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if ap != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+120)))
	aq = m.G0
	r = aq - 16
	m.G0 = r
	if h == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	if ar != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn9842(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = r + 16
e:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if e != 0 {
		goto x
	}
y:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F != 0 {
		goto z
	}
A:
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if H != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g != 0 {
		goto D
	}
E:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	J = 0
	K = j + 32
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if az != 0 {
		goto F
	}
G:
	aD = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn4608(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, j)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c+28)))
	k = O
	l = base.B2i32(O == 0)
	goto l
w:
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if D == 0 {
		goto H
	}
	d = D
I:
	if d == 0 {
		i = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	if at != 0 {
		i = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn4531(m, au, h)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	av = Fn4441(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4531(m, av, h)
	a = m.M
	b = m.StepsLeft
	goto c
H:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	t = 0
	if s == t {
		i = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if E == 0 {
		i = t
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(E+12)))
	d = as
	goto I
x:
	m.StepsLeft = b - 1
	Fn9197(m, e+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9177(m, e+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9177(m, e+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4608(m, e)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	u = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4608(m, u)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		u = G
		goto J
	}
	goto A
B:
	v = H
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4608(m, v)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		v = I
		goto K
	}
	goto C
D:
	aw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	switch aw - 2 {
	case 0:
		goto L
	default:
	case 2:
		goto M
	}
f:
	m.StepsLeft = b - 1
	Fn4608(m, g)
	a = m.M
	b = m.StepsLeft
	goto E
M:
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	m.StepsLeft = b - 1
	Fn9198(m, ay)
	a = m.M
	b = m.StepsLeft
	goto f
L:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4608(m, ax)
	a = m.M
	b = m.StepsLeft
	goto f
F:
	w = J
	L = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+w+4)))
	m.StepsLeft = b - 1
	Fn4608(m, aB)
	a = m.M
	b = m.StepsLeft
	N = L + 1
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(N) < uint32(aC) {
		w = w + 12
		L = N
		goto N
	}
	goto G
m:
	if l != 0 {
		Q = l
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = aF
	goto n
o:
	m.StepsLeft = b - 1
	Fn7571(m, n, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		T = c
		U = k
		V = n
		W = 0
		goto d
	}
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(c+20)))
	x = R
	y = base.B2i32(R == 0)
	goto s
t:
	if y != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = aK
	goto u
v:
	m.StepsLeft = b - 1
	Fn7571(m, z, x)
	a = m.M
	b = m.StepsLeft
	S = 1
	aM = m.G1
	if aM == S {
		T = z
		U = x
		V = y
		W = S
		goto d
	}
	goto b
	goto b
}
func Fn5508(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aF, aG, aH, aI, aJ, w, aK, aL, aM, c, R, S, aN, aO, aP int32
	var aQ, aR, aS, aT, d, aU, aV, T, aW, U, x, e, f, aX, aY, V int32
	var W, aZ, X, y, a0, a1, a2, a3, a4, z, a5, a6, a7, A, Y, Z int32
	var a8, a9, ba, bb, bc, bd, be, B, bf, C, bg, bh, bi, n, o, D int32
	var bj, aa, bk, bl, g, bm, bn, bo, ab, ac, bp, bq, ad, br, bs, ae int32
	var af, bt, bu, bv, bw, bx, by, E, bz, bA, bB, ag, bC, F, bD, G int32
	var bE, H, bF, bG, bH, bI, bJ, ah, bK, bL, ai, aj, bM, bN, bO, bP int32
	var bQ, bR, bS, ak, bT, bU, al, bV, am, p, h, bW, bX, an, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, ao, b7, b8, b9, ap, aq, ca, q, cb int32
	var cc, cd, ce, r, cf, I, cg, ch, ci, cj, ck, J, cl, cm, cn, K int32
	var ar, as, co, cp, cq, cr, cs, ct, cu, L, cv, N, cw, cx, cy, s int32
	var t, O, cz, at, cA, cB, i, cC, cD, cE, au, av, cF, cG, aw, cH int32
	var cI, ax, ay, cJ, cK, cL, cM, cN, cO, P, cP, cQ, cR, az, cS, aA int32
	var u, cT, cU, cV, cW, cX, cY, cZ, c0, v, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, aB, c9, da, db, dc, dd, de, df, aC, dg, dh, di, dj, dk int32
	var aD, dl, aE, dm, j, k, dn, do, dp, dq, dr, ds, Q, dt, du, dv int32
	_, _ = bq, cG
	l = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	c = l0
	R = l
	S = l
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	d = l
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	x = l
	e = R
	f = S
m:
	aX = m.G1
	aY = m.G1
	if aY != 0 {
		goto n
	}
	if x != 0 {
		r = c
		goto o
	}
	V = base.B2i32(e != 63)
p:
	if V != 0 {
		goto q
	}
	W = 1
r:
	if W != 0 {
		goto s
	}
	G = c
t:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	q = G
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	r = q
o:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
	aA = r
C:
	u = aA
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	aE = u
F:
	dm = m.G1
	if dm == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = aK
	R = aM
	S = aL
	goto i
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = k
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto k
l:
	aV = m.G0
	T = aV - 16
	m.G0 = T
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(uint32(aW)>>8) & 127
	x = base.B2i32(U == 110)
	e = U
	f = T
	goto m
n:
	V = x
	goto p
q:
	W = aX
	goto r
s:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(d == X) != 0 {
		goto H
	}
	F = c
I:
	bD = m.G1
	if bD == 0 {
		u = F
		goto D
	}
	G = F
	goto t
H:
	y = 0
	a0 = m.G1
	if a0 == 2 {
		goto J
	}
	A = c
	Y = y
	Z = y
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	B = y
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	n = A
	o = Y
	D = Z
O:
	bj = m.G1
	aa = 0
	if base.B2i32(bj == aa)|base.B2i32(B == aa) != 0 {
		goto P
	}
	g = n
Q:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto R
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ab = bo & 48
S:
	if ab != 0 {
		goto T
	}
	ac = 1
U:
	if ac != 0 {
		goto V
	}
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bC = m.G1
	if bC == 1 {
		j = c
		k = 0
		goto a
	}
	F = ag
	goto I
J:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = a5
	Y = a7
	Z = a6
	goto K
c:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = af
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	ag = 0
	goto b
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	B = be
	goto M
N:
	C = *(*int32)(unsafe.Add(a, uint32(A+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(C+12)))
	bh = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(C+4)))
	n = bi
	o = bg
	D = bh
	goto O
P:
	m.StepsLeft = b - 1
	bk = Fn7675(m, o, D, n)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ae = n
		af = 0
		goto c
	}
	g = bk
	goto Q
R:
	ab = o
	goto S
T:
	ac = bm
	goto U
V:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(B == 1) != 0 {
		goto Y
	}
Z:
	goto W
Y:
	m.StepsLeft = b - 1
	bq = Fn7534(m, g)
	a = m.M
	b = m.StepsLeft
	ad = 1
	br = m.G1
	if br == ad {
		ae = g
		af = ad
		goto c
	}
	goto Z
X:
	ag = g
	goto b
u:
	H = 0
	bF = m.G1
	if bF == 2 {
		goto aa
	}
	ai = H
	aj = H
ab:
	bM = m.G1
	if bM == 2 {
		goto ac
	}
	ak = H
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	p = ai
	h = aj
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
ah:
	bX = m.G1
	an = 0
	if base.B2i32(bX == an)|base.B2i32(ak == an) != 0 {
		goto ai
	}
aj:
	bZ = m.G1
	if bZ == 0 {
		goto ak
	}
al:
	b0 = m.G1
	if b0 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = 1
	ca = m.G1
	if ca == aq {
		j = G
		k = aq
		goto a
	}
	q = ap
	goto v
aa:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ah)))
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bL
	aj = bK
	goto ab
an:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = p
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	ap = 0
	goto d
ac:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ak = bS
	goto ad
ae:
	bU = m.G0
	al = bU - 16
	m.G0 = al
	if uint32(e) <= 111 {
		goto ao
	}
	am = 0
ap:
	p = am
	h = al
	goto af
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[55])))
	am = bV
	goto ap
ag:
	if p != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4006(m, 16906719, h)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto an
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.G0 = h + 16
	ap = p
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	goto x
y:
	m.StepsLeft = b - 1
	Fn4006(m, 16818105, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = q
		k = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	I = 0
	cg = m.G1
	if cg == 2 {
		goto aq
	}
	K = r
	ar = I
	as = I
ar:
	co = m.G1
	if co == 2 {
		goto as
	}
	L = I
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	s = K
	t = ar
	O = as
av:
	cz = m.G1
	at = 0
	if base.B2i32(cz == at)|base.B2i32(L == at) != 0 {
		goto aw
	}
	i = s
ax:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto ay
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	au = cE & 48
az:
	if au != 0 {
		goto aA
	}
	av = 1
aB:
	if av != 0 {
		goto aC
	}
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		j = r
		k = 3
		goto a
	}
	aA = az
	goto C
aq:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	cm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = cl
	ar = cn
	as = cm
	goto ar
f:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ay
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	az = 0
	goto e
as:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	L = cu
	goto at
au:
	N = *(*int32)(unsafe.Add(a, uint32(K+24)))
	cw = *(*int32)(unsafe.Add(a, uint32(N+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(N+4)))
	s = cy
	t = cw
	O = cx
	goto av
aw:
	m.StepsLeft = b - 1
	cA = Fn7675(m, t, O, s)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ax = s
		ay = 0
		goto f
	}
	i = cA
	goto ax
ay:
	au = t
	goto az
aA:
	av = cC
	goto aB
aC:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(L == 1) != 0 {
		goto aF
	}
aG:
	goto aD
aF:
	m.StepsLeft = b - 1
	cG = Fn7534(m, i)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cH = m.G1
	if cH == aw {
		ax = i
		ay = aw
		goto f
	}
	goto aG
aE:
	az = i
	goto e
E:
	cU = m.G1
	if cU == 2 {
		goto aH
	}
	v = u
aI:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto aJ
	}
	aB = 0
aK:
	if base.B2i32(c1 == 0)|base.B2i32(aB == 0) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		j = u
		k = 4
		goto a
	}
	aE = aD
	goto F
aH:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	v = c0
	goto aI
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + aC
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = v
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + aC
	aD = 0
	goto g
aJ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aB = c8
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6623(m, v)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto aM
aN:
	aD = v
	goto g
G:
	m.G0 = f + 16
	m.StepsLeft = b
	return aE
}
func Fn5526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, N, O, P, Q, h, R, S, T, U, d, p, q, r, V int32
	var W, X, Y, Z, aa, ab, n, ac, ad, s, ae, t, u, e, i, f int32
	var af, ag, v, o, ah, ai, aj, ak, al, w, am, an, x, y, ao, ap int32
	var aq, ar, as, at, au, z, av, aw, A, ax, B, j, g, ay, az, C int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, E, aM, k int32
	var aN, aO, F, aP, aQ, G, aR, aS, H, I, aT, J, K, aU, aV, aW int32
	var aX, aY, aZ, l, a0, a1, a2 int32
	c = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	d = l0
	p = c
	q = c
	r = c
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	n = c
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	u = c
	e = p
	i = q
	f = r
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	ag = m.G1
	v = 0
	if base.B2i32(ag == v)|base.B2i32(n == v) != 0 {
		goto k
	}
	k = d
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
n:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	G = k
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	H = i
t:
	I = H
u:
	aT = m.G1
	if aT == 0 {
		goto v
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
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = R
	p = U
	q = S
	r = T
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	s = ad - 16
	m.G0 = s
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(uint32(ae)>>8) & 127
	u = t - 31
	e = t
	i = 0
	f = s
	goto h
i:
	switch u {
	case 0, 1, 5, 6, 9, 72:
		G = d
		goto r
	default:
	case 7, 8:
		I = i
		goto u
	}
	goto j
k:
	o = 0
	ah = m.G1
	if ah == 2 {
		goto w
	}
	x = o
	y = o
x:
	ao = m.G1
	if ao == 2 {
		goto y
	}
	z = o
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	j = x
	g = y
B:
	ay = m.G1
	if ay == 0 {
		goto C
	}
D:
	az = m.G1
	C = 0
	if base.B2i32(az == C)|base.B2i32(z == C) != 0 {
		goto E
	}
F:
	aB = m.G1
	if aB == 0 {
		goto G
	}
H:
	aC = m.G1
	if aC == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = m.G1
	if aM == 1 {
		J = d
		K = 0
		goto a
	}
	k = E
	goto l
w:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = an
	y = am
	goto x
J:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	E = 0
	goto b
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto z
A:
	aw = m.G0
	A = aw - 16
	m.G0 = A
	if uint32(e) <= 111 {
		goto K
	}
	B = 0
L:
	j = B
	g = A
	goto B
K:
	ax = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[55])))
	B = ax
	goto L
C:
	if j != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	goto D
E:
	m.StepsLeft = b - 1
	Fn4006(m, 16906719, g)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto J
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = g + 16
	E = j
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto n
o:
	m.StepsLeft = b - 1
	Fn4006(m, 16818105, f)
	a = m.M
	b = m.StepsLeft
	F = 1
	aP = m.G1
	if aP == F {
		J = k
		K = F
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aS = *(*int32)(unsafe.Add(a, uint32(G+24)))
	H = aS
	goto t
v:
	m.G0 = f + 16
	m.StepsLeft = b
	return I
}
func Fn5654(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var c, C, D, E, F, G, d, H, I, J, K, L, N, O, P, Q int32
	var R, b, q, r, s, t, u, v, w, x, y, S, T, U, V, W int32
	var X, Y, z, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, h, g, i int32
	var j, k, l, n, o, p, aj, A, ak, al, B, am, an, ao, ap, aq int32
	var ar, as, e, at, au, av int32
	c = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	b = l0
	q = c
	r = c
	s = c
	t = c
	u = c
	v = c
	w = c
	x = c
	y = c
b:
	S = m.G1
	if S == 2 {
		goto c
	}
	z = c
d:
	Z = m.G1
	if Z == 0 {
		goto e
	}
	h = q
	g = r
	i = s
	j = t
	k = u
	l = v
	n = w
	o = x
	p = y
f:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(z == A) != 0 {
		goto g
	}
	B = g
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 40
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	P = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b = H
	q = R
	r = I
	s = J
	t = K
	u = L
	v = N
	w = O
	x = P
	y = Q
	goto b
j:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = h
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 40
	m.StepsLeft = f
	return 0
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	z = Y
	goto d
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+28)))
	af = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ah = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h = ah
	g = ai
	i = aa
	j = ab
	k = ac
	l = ad
	n = ae
	o = af
	p = ag
	goto f
g:
	m.StepsLeft = f - 1
	ak = Fn5657(m, g, i, j, k, l, n, o, p, h)
	a = m.M
	f = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto j
	}
	B = ak
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	m.StepsLeft = f
	return 10
}
func Fn5715(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ay, az, aA, aB, aC, s, aD, aE, aF, b, O, P, aG, aH, aI int32
	var aJ, aK, aL, aM, t, aN, aO, Q, R, u, v, aP, aQ, S, aR, aS int32
	var T, aT, aU, U, w, f, aV, aW, aX, x, aY, y, aZ, h, a0, V int32
	var g, a1, a2, a3, a4, a5, i, a6, a7, a8, a9, j, W, X, Y, ba int32
	var bb, bc, bd, be, bf, bg, Z, bh, bi, z, aa, ab, ac, ad, ae, bj int32
	var k, bk, af, l, ag, n, bl, ah, bm, ai, aj, ak, al, am, bn, A int32
	var B, bo, an, bp, bq, br, bs, bt, bu, bv, bw, o, bx, by, bz, bA int32
	var bB, p, bC, bD, q, bE, bF, C, bG, ao, bH, ap, D, bI, E, bJ int32
	var bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT, F, G, H, I, aq int32
	var ar, bU, bV, bW, bX, bY, bZ, b0, as, b1, b2, J, at, K, L, b3 int32
	var au, b4, b5, b6, b7, b8, b9, ca, cb, cc, e, cd, ce, cf, av, cg int32
	var ch, ci, aw, ax, cj, ck, cl, cm, cn, co, N, cp, cq, cr int32
	_ = b4
	r = 0
	ay = m.G1
	if ay == 2 {
		goto j
	}
	b = l0
	O = r
	P = r
k:
	aG = m.G1
	if aG == 2 {
		goto l
	}
	t = r
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	w = O
	f = P
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	x = w
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	h = x
s:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(t == V) != 0 {
		goto t
	}
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	ap = h
w:
	D = ap
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
c:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = aD
	O = aE
	P = aF
	goto k
d:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ax
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	m.StepsLeft = c
	return 0
l:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	t = aM
	goto m
n:
	aO = m.G0
	Q = 16
	R = aO - Q
	m.G0 = R
	u = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if aP&12288 != 4096 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aQ&12288 != 4096 {
		goto a
	}
	S = 16
	aR = *(*int32)(unsafe.Add(a, uint32(u+S)))
	aS = *(*int32)(unsafe.Add(a, uint32(v+S)))
	if aR != aS {
		goto a
	}
	T = 12
	aT = *(*int32)(unsafe.Add(a, uint32(u+T)))
	aU = *(*int32)(unsafe.Add(a, uint32(v+T)))
	if aT == aU {
		U = 6
		goto z
	}
a:
	U = 0
z:
	w = base.B2i32(U&-3 == 0)
	f = R
	goto o
p:
	if w == 0 {
		goto A
	}
B:
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	x = base.B2i32(aX == 0)
	goto q
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aW == 0 {
		goto c
	}
	goto B
r:
	if x != 0 {
		h = f + 12
		goto s
	}
	y = b + 56
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	D = y
	goto b
t:
	g = 0
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	j = h
	W = g
	X = g
	Y = g
D:
	ba = m.G1
	if ba == 2 {
		goto E
	}
	Z = g
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	af = g
	l = W
	ag = X
	n = Y
H:
	bl = m.G1
	if bl == 0 {
		goto I
	}
	B = ag
J:
	bo = m.G1
	an = 0
	if base.B2i32(bo == an)|base.B2i32(Z == an) != 0 {
		goto K
	}
e:
	bq = m.G1
	if bq == 0 {
		goto L
	}
f:
	bA = m.G1
	if bA == 1 {
		aw = h
		ax = 0
		goto d
	}
	goto u
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = a6
	W = a9
	X = a7
	Y = a8
	goto D
M:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	goto f
E:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	Z = bg
	goto F
G:
	bi = m.G0
	z = bi - 16
	m.G0 = z
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	if ab != 0 {
		k = ab
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		k = ad
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	k = bj
g:
	bk = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	af = base.B2i32(k != bk)
	l = z
	ag = k
	n = aa
	goto H
I:
	if af == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	if aj != 0 {
		A = aj
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if am == al {
		A = al
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(am+12)))
	A = bn
h:
	B = A
	goto J
N:
	ah = n + 48
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	goto e
K:
	m.StepsLeft = c - 1
	Fn9079(m, B, n, j)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto M
	}
	goto e
L:
	m.G0 = l + 16
	goto f
v:
	p = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	if bD != 0 {
		D = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	bE = *(*int32)(unsafe.Add(a, uint32(q+184)))
	bF = *(*int32)(unsafe.Add(a, uint32(q+44)))
	if bE == bF {
	}
	C = q + 48
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = bG - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ao
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ao
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if bH == 0 {
		goto O
	}
P:
	ap = p
	goto w
O:
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	goto P
x:
	E = 0
	bJ = m.G1
	if bJ == 2 {
		goto Q
	}
	F = 3199
	G = b
	H = 3200
	I = b
	aq = E
	ar = E
R:
	bU = m.G1
	if bU == 2 {
		goto S
	}
	as = E
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
	K = aq
	L = ar
V:
	b3 = m.G1
	au = 0
	if base.B2i32(b3 == au)|base.B2i32(as == au) != 0 {
		goto W
	}
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	av = 1
	cg = m.G1
	if cg == av {
		aw = D
		ax = av
		goto d
	}
	goto c
Q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = bO
	G = bP
	H = bQ
	I = bR
	aq = bT
	ar = bS
	goto R
Z:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	goto i
S:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	as = b0
	goto T
U:
	b2 = m.G0
	J = b2 - 16
	m.G0 = J
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = at
	K = at
	L = J
	goto V
W:
	m.StepsLeft = c - 1
	b4 = Fn4142(m, K, F, G, H, I)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = L + 16
	goto i
y:
	ci = *(*int32)(unsafe.Add(a, uint32(b+24)))
	m.G0 = f + 16
	m.StepsLeft = c
	return ci
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, aG, aH, o, J, aI, c, aJ, h, ae, p, aK, K, d, aL, aM float64
	var aN, i, aO, L, e, N, aP, O, q, r float64
	var aQ, aR, aS, aT, aU, j, aV, aW, aX, s, P, Q, aY, aZ, a0, a1 int32
	var a2, a3, a4, k, a5, af, a6, a7, ag, a8, a9, t, ba, ah, bb, R int32
	var bc, u, bd, be, bf, bg, bh, v, bi, bj, bk, ai, aj, ak, bl, bm int32
	var bn, bo, bp, bq, br, S, bs, bt, T, al, bu, w, x, U, bv, am int32
	var bw, bx, f, by, V, bz, bA, bB, an, bC, bD, ao, ap, aq, bE, bF int32
	var bG, bH, bI, bJ, y, bK, bL, bM, ar, bN, W, bO, z, bP, X, as int32
	var at, A, l, B, bQ, C, bR, bS, bT, bU, bV, D, bW, bX, bY, au int32
	var av, aw, bZ, b0, b1, b2, b3, b4, b5, Y, b6, b7, Z, ax, b8, E int32
	var F, aa, b9, ay, ca, cb, g, cc, ab, cd, ce, cf, az, cg, ch, aA int32
	var aB, aC, ci, cj, ck, cl, cm, cn, G, co, cp, cq, aD, cr, aE, cs int32
	var H, I, ct, cu, cv, cw, cx, cy, n, cz, cA, cB int32
	var aF, ac int64
	ad = float64(0)
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	s = l0
	P = l1
	Q = l2
	o = ad
	J = ad
l:
	aY = m.G1
	if aY == 2 {
		goto m
	}
	k = 0
n:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(k == af) != 0 {
		goto o
	}
	c = J
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	h = o
r:
	a9 = m.G1
	if a9 != 0 {
		goto s
	}
	t = base.F64_ne(c, float64(0))
t:
	ba = m.G1
	if ba == 0 {
		goto u
	}
	R = t
	p = h
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	W = R
x:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	z = W
	d = p
e:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	N = d
A:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	aE = z
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(j)+12))
	aH = *(*float64)(unsafe.Add(a, uint32(j)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = aV
	P = aX
	Q = aW
	o = aG
	J = aH
	goto l
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = I
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = q
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = r
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 28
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
	k = a4
	goto n
o:
	m.StepsLeft = b - 1
	aI = Fn6110(m, Q)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		H = s
		q = o
		r = J
		I = 0
		goto b
	}
	c = aI
	goto p
q:
	m.StepsLeft = b - 1
	aJ = Fn6110(m, P)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a8 = m.G1
	if a8 == ag {
		H = s
		q = o
		r = c
		I = ag
		goto b
	}
	h = aJ
	goto r
s:
	t = s
	goto t
u:
	if t != 0 {
		z = t
		d = h
		goto e
	}
	ah = base.F64_ne(h, float64(0))
	if ah != 0 {
		z = ah
		d = h
		goto e
	}
	bb = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		goto E
	}
	ae = h
F:
	R = bb
	p = ae
	goto v
E:
	ae = base.F64_copysign(float64(3.141592653589793), h)
	goto F
w:
	u = 0
	bd = m.G1
	if bd == 2 {
		goto G
	}
	K = p
	ai = u
	aj = u
	ak = u
H:
	bl = m.G1
	if bl == 2 {
		goto I
	}
	S = u
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	w = ai
	x = aj
	U = ak
L:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(S == am) != 0 {
		goto M
	}
	f = w
N:
	by = m.G1
	if by == 0 {
		goto O
	}
	V = x
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
R:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
c:
	bD = m.G1
	if bD == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = m.G1
	if bN == 1 {
		H = R
		q = p
		r = c
		I = 2
		goto b
	}
	W = ar
	goto x
G:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bh)))
	aK = *(*float64)(unsafe.Add(a, uint32(v)))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	K = aK
	ai = bk
	aj = bi
	ak = bj
	goto H
g:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*float64)(unsafe.Add(a, uint32(y))) = K
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	ar = 0
	goto f
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	S = br
	goto J
K:
	bt = m.G0
	T = bt - 16
	m.G0 = T
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = al
	bu = *(*int32)(unsafe.Add(a, _consts[56]))
	w = al
	x = bu
	U = T
	goto L
M:
	m.StepsLeft = b - 1
	bw = Fn4455(m, w, x, 4, 20)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ao = w
		ap = x
		aq = 0
		goto g
	}
	f = bw
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = K
	V = base.B2i32(f == 0)
	goto P
Q:
	if V != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bA&8 != 0 {
		goto c
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn8424(m, f)
	a = m.M
	b = m.StepsLeft
	an = 1
	bC = m.G1
	if bC == an {
		ao = f
		ap = V
		aq = an
		goto g
	}
	goto c
T:
	m.G0 = U + 16
	ar = f
	goto f
y:
	m.StepsLeft = b
	return W
z:
	if base.F64_eq(c, c)&base.F64_eq(d, d) == 0 {
		goto U
	}
	aF = base.I64_reinterpret_f64(c)
	X = base.I32_wrap_i64(int64(uint64(aF) >> 32))
	as = base.I32_wrap_i64(aF)
	if X-1072693248|as == 0 {
		goto V
	}
	at = int32(uint32(X)>>30) & 2
	ac = base.I64_reinterpret_f64(d)
	A = at | base.I32_wrap_i64(int64(uint64(ac)>>63))
	l = base.I32_wrap_i64(int64(uint64(ac)>>32)) & 2147483647
	if l|base.I32_wrap_i64(ac) == 0 {
		goto W
	}
	B = X & 2147483647
	if B|as == 0 {
		goto X
	}
	if B == 2146435072 {
		goto Y
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(B+67108864)) == 0 {
		goto Z
	}
	if at != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	aN = Fn9758(m, base.F64_abs(base.F64_div(d, c)))
	a = m.M
	b = m.StepsLeft
	i = aN
ac:
	switch A - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		L = i
	}
h:
	e = L
a:
	N = e
	goto A
U:
	e = base.F64_add(d, c)
	goto a
V:
	m.StepsLeft = b - 1
	aL = Fn9758(m, d)
	a = m.M
	b = m.StepsLeft
	e = aL
	goto a
W:
	switch A - 2 {
	case 0:
		goto ag
	case 1:
	default:
		L = d
		goto h
	}
	e = float64(-3.141592653589793)
	goto a
ag:
	e = float64(3.141592653589793)
	goto a
X:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
ah:
	aO = *(*float64)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[57])))
	L = aO
	goto h
Y:
	if l != 2146435072 {
		goto ah
	}
	aM = *(*float64)(unsafe.Add(a, uint32(A<<3)+uint32(_consts[58])))
	e = aM
	goto a
Z:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
aa:
	if uint32(l+67108864) < uint32(B) {
		i = float64(0)
		goto ac
	}
	goto ab
af:
	e = base.F64_add(base.F64_add(i, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ae:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(i, float64(-1.2246467991473532e-16)))
	goto a
ad:
	e = base.F64_neg(i)
	goto a
B:
	C = 0
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	O = N
	au = C
	av = C
	aw = C
aj:
	bZ = m.G1
	if bZ == 2 {
		goto ak
	}
	Y = C
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
	E = au
	F = av
	aa = aw
an:
	b9 = m.G1
	ay = 0
	if base.B2i32(b9 == ay)|base.B2i32(Y == ay) != 0 {
		goto ao
	}
	g = E
ap:
	cc = m.G1
	if cc == 0 {
		goto aq
	}
	ab = F
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
at:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Y == 1) != 0 {
		goto au
	}
d:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cr = m.G1
	if cr == 1 {
		H = z
		q = N
		r = c
		I = 3
		goto b
	}
	aE = aD
	goto C
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bV)))
	aP = *(*float64)(unsafe.Add(a, uint32(D)))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	O = aP
	au = bY
	av = bW
	aw = bX
	goto aj
j:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*float64)(unsafe.Add(a, uint32(G))) = O
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aa
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aD = 0
	goto i
ak:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	Y = b5
	goto al
am:
	b7 = m.G0
	Z = b7 - 16
	m.G0 = Z
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	b8 = *(*int32)(unsafe.Add(a, _consts[56]))
	E = ax
	F = b8
	aa = Z
	goto an
ao:
	m.StepsLeft = b - 1
	ca = Fn4455(m, E, F, 4, 20)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aA = E
		aB = F
		aC = 0
		goto j
	}
	g = ca
	goto ap
aq:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = O
	ab = base.B2i32(g == 0)
	goto ar
as:
	if ab != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ce&8 != 0 {
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn8424(m, g)
	a = m.M
	b = m.StepsLeft
	az = 1
	cg = m.G1
	if cg == az {
		aA = g
		aB = ab
		aC = az
		goto j
	}
	goto d
av:
	m.G0 = aa + 16
	aD = g
	goto i
D:
	m.StepsLeft = b
	return aE
}
func Fn5850(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, X, h, Y, F, aV int32
	var aW, aX, aY, aZ, a0, a1, i, a2, Z, aa, G, j, a3, ab, a4, a5 int32
	var f, ac, H, a6, I, a7, q, a8, a9, ba, bb, bc, r, bd, be, bf int32
	var ad, ae, af, bg, bh, bi, bj, bk, bl, bm, J, bn, bo, K, ag, bp int32
	var s, t, L, bq, ah, br, bs, c, bt, N, bu, bv, bw, ai, bx, by int32
	var aj, ak, al, bz, bA, bB, bC, bD, bE, u, bF, bG, bH, am, an, bI int32
	var k, bJ, ao, l, ap, bK, aq, bL, O, bM, bN, bO, bP, bQ, P, bR int32
	var bS, bT, n, ar, as, bU, bV, bW, bX, bY, bZ, b0, at, b1, au, b2 int32
	var v, w, b3, av, Q, b4, b5, d, b6, R, aw, b7, ax, ay, b8, b9 int32
	var ca, cb, cc, cd, S, ce, cf, cg, az, ch, aA, T, ci, aB, cj, ck int32
	var cl, cm, cn, aC, co, cp, x, aD, cq, cr, cs, ct, cu, cv, cw, aE int32
	var cx, cy, y, z, cz, aF, cA, cB, aG, cC, cD, cE, cF, cG, cH, cI int32
	var aH, cJ, cK, cL, aI, cM, aJ, cN, A, B, C, cO, cP, cQ, cR, cS int32
	var cT, o, cU, cV, cW int32
	var cX, U, cY, e, cZ, aK, V, p, c0, W, D float64
	var aL int64
	E = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	X = l0
	h = l1
	Y = E
	F = E
	U = float64(0)
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	i = E
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	G = X
	j = Y
m:
	a3 = m.G1
	ab = 0
	if base.B2i32(a3 == ab)|base.B2i32(i == ab) != 0 {
		goto n
	}
	e = U
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	I = G
	p = e
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	k = h
s:
	bJ = m.G1
	if bJ != 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = ao
	ap = base.B2i32(ao+1073741824 < 0)
u:
	bK = m.G1
	if ap|bK == 0 {
		goto v
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	aA = l
x:
	T = aA
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
	aJ = k
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	cX = *(*float64)(unsafe.Add(a, uint32(g)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = aR
	h = aU
	Y = aS
	F = aT
	U = cX
	goto i
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = C
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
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
	Z = m.G0
	aa = Z - 16
	m.G0 = aa
	G = Z
	j = aa
	goto m
n:
	m.StepsLeft = b - 1
	cY = Fn6110(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		A = G
		B = h
		D = U
		C = 0
		goto a
	}
	e = cY
	goto o
p:
	f = j + 12
	aL = base.I64_reinterpret_f64(e)
	ac = 2047
	H = base.I32_wrap_i64(int64(uint64(aL)>>52)) & ac
	if H != ac {
		goto C
	}
	aK = e
D:
	V = aK
c:
	I = f
	p = V
	goto q
C:
	if H != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = H - 1022
		aK = base.F64_reinterpret_i64(aL&-9218868437227405313 | 4602678819172646912)
		goto D
	}
	if base.F64_eq(e, float64(0)) == 0 {
		m.StepsLeft = b - 1
		cZ = Fn9773(m, base.F64_mul(e, float64(1.8446744073709552e+19)), f)
		a = m.M
		b = m.StepsLeft
		a6 = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = a6 + -64
		V = cZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	V = e
	goto c
r:
	q = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	W = p
	ad = q
	ae = q
	af = q
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	J = q
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	s = ad
	t = ae
	L = af
J:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(J == ah) != 0 {
		goto K
	}
	c = s
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	N = t
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
P:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(J == 1) != 0 {
		goto Q
	}
b:
	by = m.G1
	if by == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bI = m.G1
	if bI == an {
		A = I
		B = h
		D = p
		C = an
		goto a
	}
	k = am
	goto s
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*float64)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	W = c0
	ad = bf
	ae = bd
	af = be
	goto F
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = al
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*float64)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = L
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	am = 0
	goto d
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	J = bm
	goto H
I:
	bo = m.G0
	K = bo - 16
	m.G0 = K
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ag
	bp = *(*int32)(unsafe.Add(a, _consts[56]))
	s = ag
	t = bp
	L = K
	goto J
K:
	m.StepsLeft = b - 1
	br = Fn4455(m, s, t, 4, 20)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		aj = s
		ak = t
		al = 0
		goto e
	}
	c = br
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = W
	N = base.B2i32(c == 0)
	goto N
O:
	if N != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bv&8 != 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn8424(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bx = m.G1
	if bx == ai {
		aj = c
		ak = N
		al = ai
		goto e
	}
	goto b
R:
	m.G0 = L + 16
	am = c
	goto d
t:
	l = I
	ap = F
	goto u
v:
	aq = 1
	T = l<<(uint(aq)%32) | aq
	goto y
w:
	O = 0
	bM = m.G1
	if bM == 2 {
		goto S
	}
	n = l
	ar = O
	as = O
T:
	bU = m.G1
	if bU == 2 {
		goto U
	}
	at = O
V:
	b1 = m.G1
	if b1 == 0 {
		goto W
	}
	v = ar
	w = as
X:
	b3 = m.G1
	av = 0
	if base.B2i32(b3 == av)|base.B2i32(at == av) != 0 {
		goto Y
	}
	d = v
Z:
	b6 = m.G1
	if b6 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		A = l
		B = k
		D = p
		C = 2
		goto a
	}
	aA = az
	goto x
S:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	bS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	n = bR
	ar = bS
	as = bT
	goto T
ab:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = w
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	az = 0
	goto f
U:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	at = b0
	goto V
W:
	au = n >> 31
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = b2
	w = au ^ n - au
	goto X
Y:
	Q = 1
	m.StepsLeft = b - 1
	b4 = Fn3245(m, v, Q, Q)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == Q {
		goto ab
	}
	d = b4
	goto Z
aa:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&16384 != 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = w
	ax = R
	ay = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ay
	if n < 0 {
		goto ae
	}
af:
	az = d
	goto f
ac:
	aw = R&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	ax = aw
	ay = w
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax & -8193
	goto af
z:
	aB = 0
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	x = T
	aD = aB
ah:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	aE = aB
aj:
	cx = m.G1
	if cx == 0 {
		goto ak
	}
	z = aD
al:
	cz = m.G1
	aF = 0
	if base.B2i32(cz == aF)|base.B2i32(aE == aF) != 0 {
		goto am
	}
	aG = x
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cM = m.G1
	if cM == 1 {
		A = T
		B = k
		D = p
		C = 3
		goto a
	}
	aJ = aI
	goto A
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aC)))
	cp = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	x = co
	aD = cp
	goto ah
ap:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = z
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aI = 0
	goto g
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aE = cw
	goto aj
ak:
	cy = m.G0
	y = cy - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	z = y
	goto al
am:
	m.StepsLeft = b - 1
	cA = Fn3058(m, 2, z)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ap
	}
	aG = cA
	goto an
ao:
	m.G0 = z + 16
	aI = aG
	goto g
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return aJ
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ax, ay, az, aA, aB, e, aC, aD, aE, aF, aG, aH, n, o, C int32
	var X, Y, D, aI, aJ, aK, aL, aM, aN, aO, p, aP, aQ, d, q, f int32
	var r, aR, Z, aS, aT, aU, aV, s, h, t, aW, aa, aX, aY, aZ, a0 int32
	var a1, i, a2, a3, a4, a5, a6, u, E, v, F, G, a7, a8, a9, ba int32
	var bb, bc, bd, H, be, ab, bf, bg, I, bh, bi, J, bj, bk, ac, bl int32
	var ad, bm, ae, af, ag, bn, bo, bp, bq, br, bs, j, bt, bu, bv, ah int32
	var ai, bw, w, bx, by, aj, ak, bz, K, bA, bB, bC, bD, bE, x, bF int32
	var bG, bH, bI, L, c, al, am, bJ, bK, bL, bM, bN, bO, bP, N, bQ int32
	var bR, an, y, k, bS, bT, ao, bU, O, z, A, bV, ap, bW, bX, P int32
	var bY, Q, aq, bZ, b0, ar, R, as, b1, b2, b3, S, b4, at, b5, b6 int32
	var au, av, aw, b7, b8, b9, ca, cb, cc, B, cd, ce, cf, cg, ch, ci int32
	var T, U, V, W, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	l = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = l0
	o = l1
	C = l2
	X = l
	Y = l
	D = l
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	p = l
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	q = C
	f = X
	r = Y
k:
	aR = m.G1
	Z = 0
	if base.B2i32(aR == Z)|base.B2i32(p == Z) != 0 {
		goto l
	}
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	s = q
	h = r
	t = D
o:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	w = s
q:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto r
	}
	aj = base.B2i32(w != 10)
s:
	if aj != 0 {
		goto t
	}
	ak = 1
u:
	if ak != 0 {
		goto v
	}
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = aC
	o = aH
	C = aD
	X = aE
	Y = aF
	D = aG
	goto g
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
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
	p = aO
	goto i
j:
	aQ = m.G0
	d = aQ - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	q = d + 8
	f = d
	r = d + 12
	goto k
l:
	m.StepsLeft = b - 1
	Fn5876(m, q, r)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		T = q
		U = r
		V = D
		W = 0
		goto a
	}
	goto m
n:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = aV
	h = aU
	t = f + 4
	goto o
p:
	aa = 0
	aX = m.G1
	if aX == 2 {
		goto y
	}
	u = 3278
	E = s
	v = h
	F = t
	G = aa
z:
	a7 = m.G1
	if a7 == 2 {
		goto A
	}
	H = aa
B:
	be = m.G1
	ab = 0
	if base.B2i32(be == ab)|base.B2i32(H == ab) != 0 {
		goto C
	}
	I = v
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	J = G
F:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(H == 1) != 0 {
		goto G
	}
	ad = u
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bw = m.G1
	if bw == ai {
		T = s
		U = h
		V = t
		W = ai
		goto a
	}
	w = ah
	goto q
y:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = a2
	E = a6
	v = a3
	F = a4
	G = a5
	goto z
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ag
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	ah = 0
	goto c
A:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = bd
	goto B
C:
	m.StepsLeft = b - 1
	bf = Fn4493(m, v)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ae = v
		af = G
		ag = 0
		goto d
	}
	I = bf
	goto D
E:
	m.StepsLeft = b - 1
	bi = Fn4146(m)
	a = m.M
	b = m.StepsLeft
	J = bi
	goto F
G:
	m.StepsLeft = b - 1
	bk = Fn8120(m, u, E, I, F, 0, J)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bl = m.G1
	if bl == ac {
		ae = I
		af = J
		ag = ac
		goto d
	}
	ad = bk
	goto H
I:
	ah = ad
	goto c
r:
	aj = h
	goto s
t:
	ak = bx
	goto u
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto J
	}
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	goto w
J:
	K = 0
	bA = m.G1
	if bA == 2 {
		goto M
	}
	L = n
	c = o
	al = K
	am = K
N:
	bJ = m.G1
	if bJ == 2 {
		goto O
	}
	N = K
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
	y = al
	k = am
R:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	A = y
T:
	bV = m.G1
	ap = 0
	if base.B2i32(bV == ap)|base.B2i32(N == ap) != 0 {
		goto U
	}
	P = c
V:
	bY = m.G1
	if bY == 0 {
		R = P
		as = A
		goto W
	}
	Q = P
	aq = A
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	ar = Q
Z:
	R = ar
	as = aq
W:
	b1 = m.G1
	if b1 == 0 {
		goto aa
	}
	S = as
ab:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(N == 1) != 0 {
		goto ac
	}
ad:
	b6 = m.G1
	if b6 == 0 {
		goto ae
	}
af:
	cg = m.G1
	if cg == 1 {
		T = w
		U = h
		V = t
		W = 2
		goto a
	}
	goto K
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	L = bF
	c = bI
	al = bG
	am = bH
	goto N
e:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aw
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	goto af
O:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	N = bP
	goto P
Q:
	bR = m.G0
	an = bR - 16
	m.G0 = an
	y = base.B2i32(c&255 == 14)
	k = an
	goto R
S:
	if y != 0 {
		z = y
		goto b
	}
	bT = base.B2i32(c == 0)
	if c == 0 {
		z = bT
		goto b
	}
	ao = c & 3
	if ao != 0 {
		z = ao
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bU&31 - 4
	switch O {
	case 0, 16:
		z = O
	default:
		Q = c
		aq = O
		goto X
	}
b:
	A = z
	goto T
U:
	m.StepsLeft = b - 1
	bW = Fn6066(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		au = c
		av = A
		aw = 0
		goto e
	}
	P = bW
	goto V
Y:
	m.StepsLeft = b - 1
	b0 = Fn6050(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = b0
	goto Z
aa:
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	b3 = Fn6050(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	S = b2
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3986(m, S, 16994462, k)
	a = m.M
	b = m.StepsLeft
	at = 1
	b5 = m.G1
	if b5 == at {
		au = R
		av = S
		aw = at
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = f + 16
	m.StepsLeft = b
	return w
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, p, L, N, O, c, f, g, P, Q, R int32
	var S, T, U, V, d, W, X, w, x, Y, y, Z, z, A, aa, ab int32
	var q, ac, B, ad, C, k, e, ae, l, af, ag, D, ah, r, ai, n int32
	var aj, ak, al, o, am, an, ao, s, ap, t, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	d = v
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	E = f
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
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
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	f = N
	g = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	d = V
	goto e
f:
	w = v
	goto g
h:
	x = W
	goto i
j:
	Y = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	B = c
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = B
	e = f
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = r
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	t = s
	E = e
	goto k
o:
	y = Y
	goto p
q:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	B = q
	goto r
F:
	A = 0
	m.StepsLeft = b - 1
	aa = Fn5900(m, g, A)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = c
		i = f
		j = A
		goto a
	}
	q = aa
	goto G
H:
	m.StepsLeft = b
	return q
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	e = base.B2i32(C&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn5900(m, g, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		h = l
		i = e
		j = D
		goto a
	}
	r = ag
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	ak = Fn5894(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn5900(m, g, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = an
	goto D
E:
	m.StepsLeft = b
	return s
l:
	F = 1
	m.StepsLeft = b - 1
	Fn8594(m, t, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = t
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, G, H, I, J, K, p, L, N, O, c, f, g, P, Q, R int32
	var S, T, U, V, d, W, X, w, x, Y, y, Z, z, A, aa, ab int32
	var q, ac, B, ad, C, k, e, ae, l, af, ag, D, ah, r, ai, n int32
	var aj, ak, al, o, am, an, ao, s, ap, t, E, aq, F, ar, as, h int32
	var i, j, at, au, av, aw, ax, ay, u, az, aA, aB int32
	v = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	d = v
e:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto f
	}
	w = base.B2i32(2 <= uint32(c))
g:
	if w != 0 {
		goto h
	}
	x = 1
i:
	if x != 0 {
		goto j
	}
	t = c
	E = f
k:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 4) != 0 {
		goto l
	}
m:
	as = m.G1
	if as == 0 {
		goto n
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
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	f = N
	g = O
	goto c
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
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
	d = V
	goto e
f:
	w = v
	goto g
h:
	x = W
	goto i
j:
	Y = m.G1
	if c != 0 {
		goto o
	}
	y = 1
p:
	if y != 0 {
		goto q
	}
	B = c
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	k = B
	e = f
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
	l = k
v:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	r = l
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	n = r
z:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	o = n
B:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	s = o
D:
	ap = m.G1
	if ap == 0 {
		goto E
	}
	t = s
	E = e
	goto k
o:
	y = Y
	goto p
q:
	Z = m.G1
	z = 0
	if base.B2i32(Z == z)|base.B2i32(d == z) != 0 {
		goto F
	}
	q = c
G:
	ac = m.G1
	if ac == 0 {
		goto H
	}
	B = q
	goto r
F:
	A = 0
	m.StepsLeft = b - 1
	aa = Fn5907(m, g, A)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		h = c
		i = f
		j = A
		goto a
	}
	q = aa
	goto G
H:
	m.StepsLeft = b
	return q
s:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	k = C
	e = base.B2i32(C&1 == 0)
	goto t
u:
	if e != 0 {
		n = k
		goto z
	}
	l = k >> 1
	goto v
w:
	m.StepsLeft = b - 1
	ag = Fn5907(m, g, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	ah = m.G1
	if ah == D {
		h = l
		i = e
		j = D
		goto a
	}
	r = ag
	goto x
y:
	m.StepsLeft = b
	return r
A:
	m.StepsLeft = b - 1
	ak = Fn5894(m, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = n
		i = e
		j = 2
		goto a
	}
	o = ak
	goto B
C:
	m.StepsLeft = b - 1
	an = Fn5907(m, g, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		h = o
		i = e
		j = 3
		goto a
	}
	s = an
	goto D
E:
	m.StepsLeft = b
	return s
l:
	F = 1
	m.StepsLeft = b - 1
	Fn8594(m, t, 0, F)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == F {
		h = t
		i = E
		j = 4
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, R, S, T, U, V, f, W, X, Y, Z, aa, g, v, k, w int32
	var x, ab, ac, ad, ae, af, ag, ah, h, ai, B, C, aj, ak, al, am int32
	var an, D, ao, ap, l, E, aq, ar, as, at, au, av, aw, F, ax, ay int32
	var y, az, G, aA, aB, H, aC, aD, aE, aF, aG, aH, aI, I, aJ, aK int32
	var aL, J, aM, d, aN, aO, z, K, i, e, L, aP, aQ, n, aR, aS int32
	var N, aT, c, aU, A, aV, aW, aX, O, o, aY, aZ, a0, P, a1, Q int32
	var a2, p, q, r, s, t, a3, a4, a5, a6, a7, a8, j, a9, ba, bb int32
	u = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	g = l0
	v = l1
	k = l2
	w = u
	x = u
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	h = u
f:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(h == B) != 0 {
		goto g
	}
	d = x
h:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto i
	}
	z = base.B2i32(g <= 0)
j:
	if z != 0 {
		goto k
	}
	K = 1
l:
	if K != 0 {
		goto m
	}
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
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
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = W
	v = aa
	k = X
	w = Y
	x = Z
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = t
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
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
	h = ah
	goto f
g:
	C = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	l = g
	E = C
q:
	aq = m.G1
	if aq == 2 {
		goto r
	}
	F = C
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	y = E
u:
	az = m.G1
	G = 0
	if base.B2i32(az == G)|base.B2i32(F == G) != 0 {
		goto v
	}
	H = l
w:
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
		p = g
		q = v
		r = w
		s = x
		t = 0
		goto a
	}
	d = J
	goto h
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = ao
	E = ap
	goto q
y:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = y
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 8
	J = 0
	goto b
r:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	F = aw
	goto s
t:
	ay = *(*int32)(unsafe.Add(a, _consts[9]))
	y = ay
	goto u
v:
	m.StepsLeft = b - 1
	aA = Fn3056(m, y, l)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto y
	}
	H = aA
	goto w
x:
	J = H
	goto b
i:
	z = w
	goto j
k:
	K = aN
	goto l
m:
	i = g
	e = v
	L = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto A
	}
	n = L
B:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
	c = n
D:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	o = c
H:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	P = o
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
L:
	goto n
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aQ
	goto B
C:
	m.StepsLeft = b - 1
	aS = Fn6083(m, k, n)
	a = m.M
	b = m.StepsLeft
	N = 1
	aT = m.G1
	if aT == N {
		p = i
		q = e
		r = n
		s = d
		t = N
		goto a
	}
	c = aS
	goto D
E:
	A = 1
	m.StepsLeft = b - 1
	Fn8715(m, k, c, A, 0, A)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == A {
		p = i
		q = e
		r = c
		s = d
		t = 2
		goto a
	}
	goto F
G:
	if c&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aX = Fn7938(m, c)
	a = m.M
	b = m.StepsLeft
	O = aX
N:
	o = O
	goto H
M:
	O = c<<8 | 14
	goto N
I:
	m.StepsLeft = b - 1
	aZ = Fn3070(m, d, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		p = i
		q = e
		r = o
		s = d
		t = 3
		goto a
	}
	P = aZ
	goto J
K:
	Q = i - 1
	if Q != 0 {
		i = Q
		e = e + 4
		L = P
		goto z
	}
	goto L
o:
	m.StepsLeft = b
	return d
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, e, G, H, I, J, K, r, s, n, c, f int32
	var L, N, O, P, Q, R, S, h, T, U, t, d, i, V, W, j int32
	var X, u, Y, Z, v, aa, w, k, ab, ac, x, ad, ae, y, af, z int32
	var l, ag, ah, ai, A, aj, o, p, q, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	B = m.G1
	if B == 2 {
		goto b
	}
	r = l0
	s = l1
	n = l2
	c = l3
	f = l4
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	h = 0
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	d = r
	i = s
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	j = i
i:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(h == u) != 0 {
		goto j
	}
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	v = j
m:
	aa = m.G1
	if aa != 0 {
		goto n
	}
	w = 0
o:
	k = w
p:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto q
	}
	x = base.B2i32(c&1 == 0)
r:
	if ab|x != 0 {
		goto s
	}
	l = c >> 1
t:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	A = l
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 20
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = G
	s = H
	n = I
	c = J
	f = K
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = q
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	h = S
	goto e
f:
	U = m.G0
	t = U - 16
	m.G0 = t
	d = t
	i = 1
	goto g
h:
	switch f {
	case 0:
		v = i
		goto m
	default:
	case 6:
		k = i
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16838366
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	j = W
	goto i
j:
	m.StepsLeft = b - 1
	Fn3986(m, j, 17976144, d)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		o = j
		p = c
		q = 0
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	w = v
	goto o
q:
	x = f
	goto r
s:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	z = c
y:
	l = z
	goto t
x:
	m.StepsLeft = b - 1
	ae = Fn5894(m, c)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		o = k
		p = c
		q = y
		goto a
	}
	z = ae
	goto y
u:
	m.StepsLeft = b - 1
	ah = Fn6094(m, n, l, k)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		o = k
		p = l
		q = 2
		goto a
	}
	A = ah
	goto v
w:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
}
func Fn6173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, i, af, ag, ah, ai, aj, j, f, u, K int32
	var L, ak, al, am, an, ao, ap, aq, l, ar, as, N, c, n, at, au int32
	var o, p, av, O, v, aw, ax, ay, az, aA, g, aB, aC, aD, aE, aF int32
	var aG, e, q, w, r, P, Q, aH, aI, aJ, aK, aL, aM, aN, R, aO int32
	var aP, S, s, b, aQ, T, U, aR, V, x, y, z, aS, W, aT, aU int32
	var A, aV, aW, aX, B, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7 int32
	var X, a8, Y, C, D, a9, ba, Z, bb, E, bc, bd, F, be, bf, bg int32
	var G, H, I, J, bh, bi, bj, bk, bl, bm, k, bn, bo, bp int32
	t = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	j = l0
	f = l1
	u = l2
	K = t
	L = t
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	l = t
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	c = K
	n = L
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	o = f
	p = n
k:
	av = m.G1
	O = 0
	if base.B2i32(av == O)|base.B2i32(l == O) != 0 {
		goto l
	}
	Y = o
m:
	C = Y
	D = p
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	E = C
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	F = j
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 2) != 0 {
		goto s
	}
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	m.StepsLeft = d
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = af
	f = aj
	u = ag
	K = ah
	L = ai
	goto e
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = J
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = I
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = d
	return
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = aq
	goto g
h:
	as = m.G0
	N = as - 32
	m.G0 = N
	c = N
	n = base.B2i32(uint32(f-127) < 4294967201)
	goto i
j:
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = f & 255
		o = c + 27
		p = c + 16
		goto k
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = f
	D = n
	goto n
l:
	v = 0
	aw = m.G1
	if aw == 2 {
		goto v
	}
	e = o
	q = 5
	w = 16783019
	r = p
	P = v
	Q = v
w:
	aH = m.G1
	if aH == 2 {
		goto x
	}
	R = v
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	s = P
	b = Q
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	y = q
	z = s
C:
	aS = m.G1
	W = 0
	if base.B2i32(aS == W)|base.B2i32(R == W) != 0 {
		goto D
	}
	A = z
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
G:
	B = A
b:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		G = j
		H = o
		I = p
		J = 0
		goto a
	}
	Y = X
	goto m
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e = aB
	q = aC
	w = aD
	r = aE
	P = aG
	Q = aF
	goto w
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	X = 0
	goto c
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = aN
	goto y
z:
	aP = m.G0
	S = aP - 32
	m.G0 = S
	s = base.B2i32(e == 0)
	b = S
	goto A
B:
	if s == 0 {
		goto J
	}
	U = s
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	aR = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4148
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if e != 0 {
		goto L
	}
	x = V
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = b + 4
	z = U
	goto C
J:
	T = -1
	if q <= 0 {
		B = T
		goto b
	}
	U = T
	goto K
L:
	x = q - 1
	goto M
D:
	m.StepsLeft = d - 1
	aT = Fn7436(m, y, w, r)
	a = m.M
	d = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	A = aT
	goto E
F:
	if e == 0 {
		B = A
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aX)
	goto G
H:
	m.G0 = b + 32
	X = B
	goto c
o:
	m.StepsLeft = d - 1
	ba = Fn7666(m, u)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bb = m.G1
	if bb == Z {
		G = j
		H = C
		I = D
		J = Z
		goto a
	}
	E = ba
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	bd = *(*int32)(unsafe.Add(a, _consts[18]))
	F = bd
	goto r
s:
	m.StepsLeft = d - 1
	Fn3986(m, F, 16979342, c)
	a = m.M
	d = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = F
		H = E
		I = D
		J = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, bB, bC, bD, bE, an, bF, bG, bH, aP, f, g, bI, bJ, bK, bL int32
	var bM, bN, bO, i, bP, r, bQ, aQ, aR, ao, bR, aS, O, bS, bT, bU int32
	var bV, bW, P, bX, bY, bZ, b0, d, aT, aU, Q, b1, b2, b3, b4, b5 int32
	var b6, b7, j, b8, b9, aV, ca, s, k, cb, aW, cc, aX, cd, ce, l int32
	var cf, aY, cg, ap, aZ, aq, R, ch, ci, a0, cj, S, ck, T, ar, cl int32
	var cm, cn, t, u, co, cp, cq, U, cr, cs, ct, cu, a1, a2, a3, cv int32
	var cw, as, cx, cy, cz, v, w, x, y, cA, cB, cC, cD, cE, cF, V int32
	var cG, cH, cI, a4, cJ, W, cK, a5, a6, at, cL, X, cM, cN, cO, cP int32
	var cQ, Y, cR, cS, cT, cU, e, a7, a8, Z, cV, cW, cX, cY, cZ, c0 int32
	var c1, n, c2, c3, a9, c4, z, o, c5, ba, c6, bb, c7, c8, p, c9 int32
	var bc, da, au, bd, av, aa, db, dc, be, dd, ab, de, ac, aw, df, dg int32
	var dh, A, B, di, dj, dk, ad, dl, dm, dn, do, bf, bg, bh, dp, dq int32
	var ax, dr, ds, dt, C, D, E, F, du, dv, dw, dx, dy, dz, ae, dA int32
	var dB, dC, bi, bj, dD, ay, dE, af, dF, dG, dH, dI, dJ, G, dK, dL int32
	var dM, dN, dO, h, c, bk, bl, ag, dP, dQ, dR, dS, dT, dU, dV, ah int32
	var dW, az, H, dX, ai, dY, bm, bn, bo, aA, aB, dZ, bp, d0, d1, aj int32
	var d2, d3, d4, bq, d5, aC, d6, q, br, d7, bs, bt, aD, bu, d8, ak int32
	var aE, aF, d9, ea, eb, bv, ec, bw, ed, ee, aG, bx, ef, eg, aH, eh int32
	var by, bz, I, ei, aI, aJ, aK, aL, aM, ej, ek, el, em, en, eo, J int32
	var ep, eq, er, al, es, aN, et, K, eu, ev, ew, am, ex, ey, ez, L int32
	var N, eA, eB, eC, eD, eE, eF, aO, eG, eH, eI int32
	bA = m.G1
	if bA == 2 {
		goto n
	}
	aP = l0
	f = l1
	g = l2
o:
	bI = m.G1
	if bI == 2 {
		goto p
	}
	i = 0
q:
	bP = m.G1
	if bP != 0 {
		goto r
	}
	r = base.B2i32(f == 0)
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	ao = r
u:
	bR = m.G1
	aS = 0
	if base.B2i32(bR == aS)|base.B2i32(i == aS) != 0 {
		goto v
	}
	W = ao
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	at = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	ay = at
A:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aN = ay
C:
	et = m.G1
	if et == 0 {
		goto D
	}
	K = aN
f:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	am = K
g:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	ez = m.G1
	if ez == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	bG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aP = bF
	f = bG
	g = bH
	goto o
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = N
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = L
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = g
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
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
	i = bO
	goto q
r:
	r = aP
	goto s
t:
	if r != 0 {
		K = r
		goto f
	}
	if f&3 != 0 {
		K = r
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = base.B2i32(aQ&31 != 5)
	if aQ&31 != 5 {
		K = aR
		goto f
	}
	ao = aR
	goto u
v:
	O = 0
	bS = m.G1
	if bS == 2 {
		goto K
	}
	d = f
	aT = O
	aU = O
	Q = O
L:
	b1 = m.G1
	if b1 == 2 {
		goto M
	}
	j = O
N:
	b8 = m.G1
	if b8 == 0 {
		goto O
	}
	s = aT
	k = aU
P:
	cb = m.G1
	if s != 0 {
		goto Q
	}
	aW = 1
R:
	if aW != 0 {
		goto S
	}
	aq = s
	R = Q
T:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	S = aq
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	T = S
	ar = R
i:
	cl = m.G1
	if cl == 0 {
		goto X
	}
	t = T
	u = ar
Y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 2) != 0 {
		goto Z
	}
	U = d
aa:
	cr = m.G1
	if cr == 0 {
		goto ab
	}
ac:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 3) != 0 {
		goto ad
	}
ae:
	cu = m.G1
	if cu == 0 {
		goto af
	}
	a1 = U
	a2 = t
	a3 = u
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	as = a1
ai:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 4) != 0 {
		goto aj
	}
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cJ = m.G1
	if cJ == 1 {
		L = ao
		N = 0
		goto a
	}
	W = a4
	goto w
K:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	bY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = bX
	aT = b0
	aU = bY
	Q = bZ
	goto L
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = y
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = x
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a4 = 0
	goto j
M:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	j = b7
	goto N
O:
	b9 = m.G0
	aV = b9 - 16
	m.G0 = aV
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	s = base.B2i32(uint32(ca&532676608) < 12582912)
	k = aV
	goto P
Q:
	aW = cb
	goto R
S:
	cc = m.G1
	aX = 0
	if base.B2i32(cc == aX)|base.B2i32(j == aX) != 0 {
		goto am
	}
	l = s
an:
	cf = m.G1
	if cf == 0 {
		goto ao
	}
	aZ = Q
ap:
	aq = l
	R = aZ
	goto T
am:
	m.StepsLeft = b - 1
	cd = Fn4278(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		v = d
		w = s
		x = Q
		y = 0
		goto b
	}
	l = cd
	goto an
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cg = base.B2i32(aY != 1)
	if aY != 1 {
		T = l
		ar = cg
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn3558(m, l)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		T = l
		ar = ap
		goto i
	}
	aZ = ap
	goto ap
U:
	m.StepsLeft = b - 1
	ci = Fn7608(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cj = m.G1
	if cj == a0 {
		v = d
		w = aq
		x = R
		y = a0
		goto b
	}
	S = ci
	goto V
W:
	if S == 0 {
		a1 = d
		a2 = S
		a3 = R
		goto ag
	}
	m.G0 = k + 16
	a4 = d
	goto j
X:
	cm = *(*int32)(unsafe.Add(a, _consts[59]))
	cn = *(*int32)(unsafe.Add(a, uint32(T+4)))
	t = cn
	u = cm
	goto Y
Z:
	m.StepsLeft = b - 1
	cp = Fn7653(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		v = d
		w = t
		x = u
		y = 2
		goto b
	}
	U = cp
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3986(m, u, 16996134, k)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		v = U
		w = t
		x = u
		y = 3
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cw = *(*int32)(unsafe.Add(a, _consts[18]))
	as = cw
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3986(m, as, 16867819, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		v = as
		w = a2
		x = a3
		y = 4
		goto b
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if g == 0 {
		am = W
		goto g
	}
	if g&3 != 0 {
		am = W
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = base.B2i32(a5&31 != 5)
	if a5&31 != 5 {
		am = a6
		goto g
	}
	at = a6
	goto y
z:
	X = 0
	cM = m.G1
	if cM == 2 {
		goto aq
	}
	e = g
	a7 = X
	a8 = X
	Z = X
ar:
	cV = m.G1
	if cV == 2 {
		goto as
	}
	n = X
at:
	c2 = m.G1
	if c2 == 0 {
		goto au
	}
	z = a7
	o = a8
av:
	c5 = m.G1
	if z != 0 {
		goto aw
	}
	ba = 1
ax:
	if ba != 0 {
		goto ay
	}
	av = z
	aa = Z
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(n == 1) != 0 {
		goto aA
	}
	ab = av
aB:
	de = m.G1
	if de == 0 {
		goto aC
	}
	ac = ab
	aw = aa
k:
	df = m.G1
	if df == 0 {
		goto aD
	}
	A = ac
	B = aw
aE:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(n == 2) != 0 {
		goto aF
	}
	ad = e
aG:
	dl = m.G1
	if dl == 0 {
		goto aH
	}
aI:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(n == 3) != 0 {
		goto aJ
	}
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	bf = ad
	bg = A
	bh = B
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	ax = bf
aO:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(n == 4) != 0 {
		goto aP
	}
aQ:
	dt = m.G1
	if dt == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bj = 1
	dD = m.G1
	if dD == bj {
		L = at
		N = bj
		goto a
	}
	ay = bi
	goto A
aq:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e = cR
	a7 = cU
	a8 = cS
	Z = cT
	goto ar
c:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = F
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = E
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	bi = 0
	goto l
as:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	n = c1
	goto at
au:
	c3 = m.G0
	a9 = c3 - 16
	m.G0 = a9
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	z = base.B2i32(uint32(c4&532676608) < 12582912)
	o = a9
	goto av
aw:
	ba = c5
	goto ax
ay:
	c6 = m.G1
	bb = 0
	if base.B2i32(c6 == bb)|base.B2i32(n == bb) != 0 {
		goto aS
	}
	p = z
aT:
	c9 = m.G1
	if c9 == 0 {
		goto aU
	}
	bd = Z
aV:
	av = p
	aa = bd
	goto az
aS:
	m.StepsLeft = b - 1
	c7 = Fn4278(m, e)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		C = e
		D = z
		E = Z
		F = 0
		goto c
	}
	p = c7
	goto aT
aU:
	bc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	da = base.B2i32(bc != 1)
	if bc != 1 {
		ac = p
		aw = da
		goto k
	}
	m.StepsLeft = b - 1
	au = Fn3558(m, p)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		ac = p
		aw = au
		goto k
	}
	bd = au
	goto aV
aA:
	m.StepsLeft = b - 1
	dc = Fn7608(m, e)
	a = m.M
	b = m.StepsLeft
	be = 1
	dd = m.G1
	if dd == be {
		C = e
		D = av
		E = aa
		F = be
		goto c
	}
	ab = dc
	goto aB
aC:
	if ab == 0 {
		bf = e
		bg = ab
		bh = aa
		goto aM
	}
	m.G0 = o + 16
	bi = e
	goto l
aD:
	dg = *(*int32)(unsafe.Add(a, _consts[59]))
	dh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	A = dh
	B = dg
	goto aE
aF:
	m.StepsLeft = b - 1
	dj = Fn7653(m, e)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		C = e
		D = A
		E = B
		F = 2
		goto c
	}
	ad = dj
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3986(m, B, 16996134, o)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		C = ad
		D = A
		E = B
		F = 3
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dq = *(*int32)(unsafe.Add(a, _consts[18]))
	ax = dq
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3986(m, ax, 16867819, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		C = ax
		D = bg
		E = bh
		F = 4
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	af = 0
	dF = m.G1
	if dF == 2 {
		goto aW
	}
	h = f
	c = g
	bk = af
	bl = af
	ag = af
aX:
	dP = m.G1
	if dP == 2 {
		goto aY
	}
	ah = af
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	az = bk
	H = bl
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
	ai = az
a3:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	aB = ai
a5:
	dZ = m.G1
	bp = 0
	if base.B2i32(dZ == bp)|base.B2i32(ah == bp) != 0 {
		goto a6
	}
	aj = aB
a7:
	d2 = m.G1
	if d2|aj == 0 {
		goto a8
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ah == 1) != 0 {
		goto a9
	}
	aC = h
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	q = aC
	br = aj
bc:
	d7 = m.G1
	if d7 == 0 {
		goto bd
	}
	ak = br
	aE = H
	aF = ag
be:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ah == 2) != 0 {
		goto bf
	}
	bv = aE
bg:
	ec = m.G1
	if ec == 0 {
		goto bh
	}
	bz = ak
bi:
	I = bz
d:
	ei = m.G1
	if ei == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	es = m.G1
	if es == 1 {
		L = ay
		N = 2
		goto a
	}
	aN = al
	goto C
aW:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 20
	dJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	dL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = dK
	c = dO
	bk = dL
	bl = dM
	ag = dN
	goto aX
h:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aM
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aL
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	al = 0
	goto e
aY:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ah = dV
	goto aZ
a0:
	az = 6
	H = base.B2i32(h == c)
	goto a1
a2:
	if H != 0 {
		I = az
		goto d
	}
	ai = base.B2i32(c == 0)
	goto a3
a4:
	if ai != 0 {
		aA = ai
		goto m
	}
	bm = c & 3
	if bm != 0 {
		aA = bm
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(bn&31 == 5)
	if bn&31 == 5 {
		q = h
		br = bo
		goto bc
	}
	aA = bo
m:
	aB = aA
	goto a5
a6:
	m.StepsLeft = b - 1
	d0 = Fn8727(m, c, 3377)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aI = h
		aJ = aB
		aK = H
		aL = ag
		aM = 0
		goto h
	}
	aj = d0
	goto a7
a8:
	al = 0
	goto e
a9:
	m.StepsLeft = b - 1
	d4 = Fn3116(m, c, h)
	a = m.M
	b = m.StepsLeft
	bq = 1
	d5 = m.G1
	if d5 == bq {
		aI = h
		aJ = aj
		aK = H
		aL = ag
		aM = bq
		goto h
	}
	aC = d4
	goto ba
bb:
	al = aC
	goto e
bd:
	bs = 0
	bt = 12
	aD = *(*int32)(unsafe.Add(a, uint32(q+bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(c+bt)))
	d8 = base.B2i32(aD != bu)
	if aD != bu {
		I = bs
		goto d
	}
	ak = bs
	aE = d8
	aF = aD
	goto be
bf:
	m.StepsLeft = b - 1
	ea = Fn7632(m, q, c)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aI = q
		aJ = ak
		aK = aE
		aL = aF
		aM = 2
		goto h
	}
	bv = ea
	goto bg
bh:
	if bv == 0 {
		I = ak
		goto d
	}
	bw = q + 16
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ed&32 != 0 {
		goto bk
	}
	aG = bw
bl:
	bx = c + 16
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ef&32 != 0 {
		goto bm
	}
	aH = bx
bn:
	if aH == aG {
		I = 6
		goto d
	}
	m.StepsLeft = b - 1
	eh = Fn9650(m, aG, aH, aF)
	a = m.M
	b = m.StepsLeft
	if eh != 0 {
		goto bo
	}
	by = 6
bp:
	bz = by
	goto bi
bk:
	ee = *(*int32)(unsafe.Add(a, uint32(bw)))
	aG = ee
	goto bl
bm:
	eg = *(*int32)(unsafe.Add(a, uint32(bx)))
	aH = eg
	goto bn
bo:
	by = 0
	goto bp
bj:
	al = I
	goto e
D:
	m.StepsLeft = b
	return aN
E:
	m.StepsLeft = b - 1
	Fn3989(m, f, 5)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		L = K
		N = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn3989(m, g, 5)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		L = am
		N = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, A, B, C, D, d, E, F, G, H, I, g, k, l, h, e int32
	var J, K, L, N, O, P, Q, n, R, S, i, q, o, T, r, U int32
	var V, p, W, X, j, Y, Z, s, aa, b, ab, t, u, ac, ad, v int32
	var w, x, ae, af, ag, ah, ai, aj, f, ak, al, am int32
	var y, an, ao int64
	z = m.G1
	if z == 2 {
		goto b
	}
	g = l0
	k = l1
	l = l2
	h = l3
	e = l4
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	n = 0
e:
	R = m.G1
	S = m.G1
	if S != 0 {
		goto f
	}
	i = base.B2i32(l == 150)
g:
	if i != 0 {
		goto h
	}
	q = 1
i:
	o = 0
	T = m.G1
	if base.B2i32(T == o)|base.B2i32(n == o) != 0 {
		goto j
	}
	r = o
k:
	if r != 0 {
		goto l
	}
	p = h
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	j = i
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	b = j
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 20
	D = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = E
	k = F
	l = G
	h = H
	e = I
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 20
	m.StepsLeft = c
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	n = Q
	goto e
f:
	i = l
	goto g
h:
	q = R
	goto i
j:
	r = q
	goto k
l:
	m.StepsLeft = c - 1
	U = Fn7922(m, h)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		v = i
		w = h
		x = 0
		goto a
	}
	p = U
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = X
	goto o
p:
	m.StepsLeft = c - 1
	Z = Fn5861(m, j, 103, 36)
	a = m.M
	c = m.StepsLeft
	s = 1
	aa = m.G1
	if aa == s {
		v = j
		w = p
		x = s
		goto a
	}
	b = Z
	goto q
r:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = y
	*(*int64)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	t = g + 208
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac&32767 | ad<<15
	m.StepsLeft = c
	return b
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, u, v, w, x, y, d, z, A, B, C, D, E, g, j, f int32
	var h, k, n, F, G, H, I, J, K, L, o, N, O, l, P, p int32
	var Q, R, b, S, q, r, T, U, s, V, W, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, af int32
	var t, ag, ah, ai, aj int64
	i = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	j = l1
	f = l2
	h = l3
	k = i
	n = i
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	o = i
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	l = n
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = k
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	g = z
	j = A
	f = B
	h = C
	k = D
	n = E
	goto b
j:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 24
	m.StepsLeft = c
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	o = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(g+204)))
	l = O
	goto f
g:
	m.StepsLeft = c - 1
	Q = Fn5861(m, l, 79, 52)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	b = Q
	goto h
i:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 20224
	ag = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ah
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	s = b + 32
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = V & 254
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(W)
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = aj
	m.StepsLeft = c
	return b
}
func Fn6303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, w, x, y, z, A, c, B, C, D, E, F, G, H, g, j int32
	var k, h, l, f, o, I, J, K, L, N, O, P, p, Q, R, i int32
	var S, q, T, U, b, V, r, s, t, u, W, X, Y, Z, aa, ab int32
	var ac, ad, d, ae, af, ag int32
	var v, ah, ai int64
	n = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	h = l3
	l = l4
	f = l5
	o = n
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	p = n
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	i = o
f:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = i
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 28
	A = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = B
	j = C
	k = D
	h = E
	l = F
	f = G
	o = H
	goto b
j:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 28
	m.StepsLeft = e
	return 0
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	p = P
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = R
	goto f
g:
	m.StepsLeft = e - 1
	T = Fn5861(m, i, 105, 40)
	a = m.M
	e = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto j
	}
	b = T
	goto h
i:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26880
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l
	if h != 0 {
		goto k
	}
	r = -1
l:
	if k != 0 {
		goto m
	}
	s = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = s
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	t = g + 208
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	m.StepsLeft = e
	return b
k:
	r = h
	goto l
m:
	s = r
	goto n
}
func Fn6305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ce, a8, ab, r, ac, B, cf, ad, t, cg, ae, a9, ch, ci, af int32
	var ba, cj, ck, ag, bb, cl, cm, bc, C, cn, ah, D, bd, co, s, ai int32
	var E, cp, aj, u, cq, ak, be, cr, cs, al, bf, ct, cu, am, bg, cv int32
	var cw, bh, F, cx, an, G, bi, cy, bj, cz, ao, cA, ap, bk, k, cB int32
	var bl, aq, H, ar, as, bm, cC, I, at, au, bn, cD, bo, cE, av, cF int32
	var aw, cG, cH, bp, bq, cI, cJ, cK, cL, br, cM, cN, cO, cP, cQ, cR int32
	var c, J, bs, v, bt, ax, bu, l, cS, bv, ay, K, az, aA, bw, cT int32
	var L, aB, aC, bx, cU, by, cV, aD, cW, aE, cX, cY, bz, bA, cZ, c0 int32
	var c1, c2, bB, c3, c4, c5, c6, c7, c8, d, N, bC, w, bD, n, c9 int32
	var bE, aF, O, aG, aH, bF, da, P, aI, aJ, bG, db, bH, dc, aK, dd int32
	var aL, de, df, bI, bJ, dg, dh, di, dj, bK, dk, dl, dm, dn, do, dp int32
	var e, Q, bL, x, aM, bM, o, dq, bN, aN, R, aO, aP, bO, dr, S int32
	var aQ, aR, bP, ds, bQ, dt, aS, du, aT, dv, dw, bR, bS, dx, dy, dz int32
	var dA, bT, dB, dC, dD, dE, dF, dG, f, T, bU, y, bV, p, dH, bW int32
	var aU, U, aV, aW, bX, dI, V, aX, aY, bY, dJ, bZ, dK, aZ, dL, a0 int32
	var dM, dN, b0, b1, dO, dP, dQ, dR, b2, dS, dT, dU, dV, dW, dX, g int32
	var W, b3, z, b4, q, dY, b5, a1, X, a2, a3, b6, dZ, Y, a4, a5 int32
	var b7, d0, b8, d1, a6, d2, a7, d3, d4, b9, ca, d5, d6, d7, d8, cb int32
	var d9, ea, eb, ec, ed, ee, h, Z, cc, A, i, aa, cd int32
	if 4294967293 < uint32(l0-1) {
		goto T
	}
	j = l0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = int32(uint32(ce)>>8) & 127
	switch a8 - 105 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	ab = 0
	switch a8 - 25 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		i = ab
	case 18:
		goto aa
	case 20:
		aa = 24
		goto h
	}
a:
	m.StepsLeft = b
	return i
T:
	m.StepsLeft = b
	return 0
ab:
	m.StepsLeft = b
	return 0
h:
	cd = *(*int32)(unsafe.Add(a, uint32(j+aa)))
	if uint32(cd-1) < 4294967294 {
		j = cd
		goto U
	}
	goto ab
ac:
	aa = 32
	goto h
B:
	i = 1
	goto a
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if 4294967293 < uint32(b4-1) {
		goto ad
	}
	q = b4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	b5 = int32(uint32(dY)>>8) & 127
	switch b5 - 105 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	a1 = 0
	switch b5 - 25 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
		h = a1
	case 18:
		goto ak
	case 20:
		Z = 24
		goto i
	}
b:
	A = h
j:
	if A == 0 {
		goto ac
	}
	goto B
X:
	aM = 1
	bM = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if 4294967293 < uint32(bM-aM) {
		goto al
	}
	o = bM
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = int32(uint32(dq)>>8) & 127
	switch bN - 105 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	aN = 0
	switch bN - 25 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
		f = aN
	case 18:
		goto as
	case 20:
		T = 24
		goto k
	}
c:
	y = f
l:
	if y != 0 {
		i = aM
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if 4294967293 < uint32(bV-1) {
		goto at
	}
	p = bV
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	bW = int32(uint32(dH)>>8) & 127
	switch bW - 105 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	default:
	}
	aU = 0
	switch bW - 25 {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		g = aU
	case 18:
		goto aA
	case 20:
		W = 24
		goto m
	}
d:
	z = g
n:
	if z != 0 {
		i = aM
		goto a
	}
	aa = 36
	goto h
V:
	ax = 1
	bu = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if 4294967293 < uint32(bu-ax) {
		goto aB
	}
	l = bu
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	bv = int32(uint32(cS)>>8) & 127
	switch bv - 105 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	ay = 0
	switch bv - 25 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		d = ay
	case 18:
		goto aI
	case 20:
		N = 24
		goto o
	}
e:
	w = d
p:
	if w != 0 {
		i = ax
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if 4294967293 < uint32(bD-1) {
		goto aJ
	}
	n = bD
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = int32(uint32(c9)>>8) & 127
	switch bE - 105 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	aF = 0
	switch bE - 25 {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
		e = aF
	case 18:
		goto aQ
	case 20:
		Q = 24
		goto q
	}
f:
	x = e
r:
	if x != 0 {
		i = ax
		goto a
	}
	aa = 36
	goto h
aa:
	ap = j
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ap+24)))
	if 4294967293 < uint32(bk-1) {
		goto aS
	}
	k = bk
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = int32(uint32(cB)>>8) & 127
	switch bl - 105 {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	default:
	}
	aq = 0
	switch bl - 25 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		c = aq
	case 18:
		goto aZ
	case 20:
		J = 24
		goto s
	}
g:
	v = c
t:
	if v != 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	if bt != 0 {
		ap = bt
		goto aR
	}
	m.StepsLeft = b
	return 0
u:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	m.StepsLeft = b
	return base.B2i32(cA != 95)
C:
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = cz
	goto u
Z:
	s = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if s == 3889 {
		i = ab
		goto a
	}
	ai = 1
	if uint32(s) < 175 {
		i = ai
		goto a
	}
	if s&14 != 0 {
		i = ai
		goto a
	}
	E = 0
	cp = m.G0
	aj = cp - 16
	if 174 < uint32(s) {
		goto a0
	}
	u = s
a1:
	if u == 0 {
		an = E
		goto D
	}
	cq = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(cq) <= uint32(u) {
		an = E
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	be = ak + 20
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if cr&1 == 0 {
		goto a2
	}
	al = be
a3:
	bf = int32(uint32(u) >> 9)
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(ct) <= uint32(bf) {
		F = E
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = *(*int32)(unsafe.Add(a, uint32(cu+bf<<2)))
	if am == 0 {
		F = E
		goto E
	}
	bg = am + 20
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cv&1 != 0 {
		goto a4
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = cw
a5:
	F = bh + u&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aj + 12
	if F == 0 {
		goto a6
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F+4)))
	an = cx
D:
	G = an
a7:
	if G == 0 {
		i = ai
		goto a
	}
	bi = G + 16
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if cy&32 == 0 {
		ao = bi
		goto u
	}
	bj = bi
	goto C
Y:
	r = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if r == 3889 {
		i = ab
		goto a
	}
	ac = 1
	if uint32(r) < 175 {
		i = ac
		goto a
	}
	if r&14 != 0 {
		i = ac
		goto a
	}
	B = 0
	cf = m.G0
	ad = cf - 16
	if 174 < uint32(r) {
		goto a8
	}
	t = r
a9:
	if t == 0 {
		ah = B
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(cg) <= uint32(t) {
		ah = B
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	a9 = ae + 20
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if ch&1 == 0 {
		goto ba
	}
	af = a9
bb:
	ba = int32(uint32(t) >> 9)
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(cj) <= uint32(ba) {
		C = B
		goto G
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(ck+ba<<2)))
	if ag == 0 {
		C = B
		goto G
	}
	bb = ag + 20
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if cl&1 != 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cm
bd:
	C = bc + t&511<<3 + 8
G:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	if C == 0 {
		goto be
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ah = cn
F:
	D = ah
bf:
	if D == 0 {
		i = ac
		goto a
	}
	bd = D + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if co&32 != 0 {
		bj = bd
		goto C
	}
	ao = bd
	goto u
a8:
	t = int32(uint32(r) >> 4)
	goto a9
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = ci
	goto bb
bc:
	bc = bb
	goto bd
be:
	D = 0
	goto bf
a0:
	u = int32(uint32(s) >> 4)
	goto a1
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	al = cs
	goto a3
a4:
	bh = bg
	goto a5
a6:
	G = 0
	goto a7
aS:
	v = 0
	goto t
bg:
	v = 0
	goto t
s:
	bs = *(*int32)(unsafe.Add(a, uint32(k+J)))
	if uint32(bs-1) < 4294967294 {
		k = bs
		goto aT
	}
	goto bg
bh:
	J = 32
	goto s
H:
	c = 1
	goto g
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(k+28)))
	m.StepsLeft = b - 1
	cR = Fn6305(m, cQ)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto bh
	}
	goto H
aW:
	br = 1
	cM = *(*int32)(unsafe.Add(a, uint32(k+28)))
	m.StepsLeft = b - 1
	cN = Fn6305(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		c = br
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k+32)))
	m.StepsLeft = b - 1
	cP = Fn6305(m, cO)
	a = m.M
	b = m.StepsLeft
	if cP != 0 {
		c = br
		goto g
	}
	J = 36
	goto s
aU:
	bq = 1
	cI = *(*int32)(unsafe.Add(a, uint32(k+28)))
	m.StepsLeft = b - 1
	cJ = Fn6305(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		c = bq
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k+32)))
	m.StepsLeft = b - 1
	cL = Fn6305(m, cK)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		c = bq
		goto g
	}
	J = 36
	goto s
aZ:
	aw = k
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	m.StepsLeft = b - 1
	cH = Fn6305(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	if bp != 0 {
		aw = bp
		goto bi
	}
	v = 0
	goto t
v:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	v = base.B2i32(cF != 95)
	goto t
I:
	cE = *(*int32)(unsafe.Add(a, uint32(bo)))
	av = cE
	goto v
aY:
	I = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if I == 3889 {
		c = aq
		goto g
	}
	at = 1
	if uint32(I) < 175 {
		c = at
		goto g
	}
	if I&14 != 0 {
		c = at
		goto g
	}
	m.StepsLeft = b - 1
	au = Fn7923(m, I)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		c = at
		goto g
	}
	bn = au + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if cD&32 == 0 {
		av = bn
		goto v
	}
	bo = bn
	goto I
aX:
	H = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if H == 3889 {
		c = aq
		goto g
	}
	ar = 1
	if uint32(H) < 175 {
		c = ar
		goto g
	}
	if H&14 != 0 {
		c = ar
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn7923(m, H)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		c = ar
		goto g
	}
	bm = as + 16
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if cC&32 != 0 {
		bo = bm
		goto I
	}
	av = bm
	goto v
aB:
	w = 0
	goto p
bj:
	w = 0
	goto p
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l+N)))
	if uint32(bC-1) < 4294967294 {
		l = bC
		goto aC
	}
	goto bj
bk:
	N = 32
	goto o
J:
	d = 1
	goto e
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	m.StepsLeft = b - 1
	c8 = Fn6305(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto bk
	}
	goto J
aF:
	bB = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(l+28)))
	m.StepsLeft = b - 1
	c4 = Fn6305(m, c3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		d = bB
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l+32)))
	m.StepsLeft = b - 1
	c6 = Fn6305(m, c5)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		d = bB
		goto e
	}
	N = 36
	goto o
aD:
	bA = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	m.StepsLeft = b - 1
	c0 = Fn6305(m, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		d = bA
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l+32)))
	m.StepsLeft = b - 1
	c2 = Fn6305(m, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		d = bA
		goto e
	}
	N = 36
	goto o
aI:
	aE = l
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aE+24)))
	m.StepsLeft = b - 1
	cY = Fn6305(m, cX)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	if bz != 0 {
		aE = bz
		goto bl
	}
	w = 0
	goto p
w:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	w = base.B2i32(cW != 95)
	goto p
K:
	cV = *(*int32)(unsafe.Add(a, uint32(by)))
	aD = cV
	goto w
aH:
	L = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if L == 3889 {
		d = ay
		goto e
	}
	aB = 1
	if uint32(L) < 175 {
		d = aB
		goto e
	}
	if L&14 != 0 {
		d = aB
		goto e
	}
	m.StepsLeft = b - 1
	aC = Fn7923(m, L)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		d = aB
		goto e
	}
	bx = aC + 16
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if cU&32 == 0 {
		aD = bx
		goto w
	}
	by = bx
	goto K
aG:
	K = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if K == 3889 {
		d = ay
		goto e
	}
	az = 1
	if uint32(K) < 175 {
		d = az
		goto e
	}
	if K&14 != 0 {
		d = az
		goto e
	}
	m.StepsLeft = b - 1
	aA = Fn7923(m, K)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		d = az
		goto e
	}
	bw = aA + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if cT&32 != 0 {
		by = bw
		goto K
	}
	aD = bw
	goto w
aJ:
	x = 0
	goto r
bm:
	x = 0
	goto r
q:
	bL = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	if uint32(bL-1) < 4294967294 {
		n = bL
		goto aK
	}
	goto bm
bn:
	Q = 32
	goto q
L:
	e = 1
	goto f
aM:
	do = *(*int32)(unsafe.Add(a, uint32(n+28)))
	m.StepsLeft = b - 1
	dp = Fn6305(m, do)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto bn
	}
	goto L
aN:
	bK = 1
	dk = *(*int32)(unsafe.Add(a, uint32(n+28)))
	m.StepsLeft = b - 1
	dl = Fn6305(m, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		e = bK
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n+32)))
	m.StepsLeft = b - 1
	dn = Fn6305(m, dm)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		e = bK
		goto f
	}
	Q = 36
	goto q
aL:
	bJ = 1
	dg = *(*int32)(unsafe.Add(a, uint32(n+28)))
	m.StepsLeft = b - 1
	dh = Fn6305(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		e = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(n+32)))
	m.StepsLeft = b - 1
	dj = Fn6305(m, di)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		e = bJ
		goto f
	}
	Q = 36
	goto q
aQ:
	aL = n
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(aL+24)))
	m.StepsLeft = b - 1
	df = Fn6305(m, de)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL+32)))
	if bI != 0 {
		aL = bI
		goto bo
	}
	x = 0
	goto r
x:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	x = base.B2i32(dd != 95)
	goto r
M:
	dc = *(*int32)(unsafe.Add(a, uint32(bH)))
	aK = dc
	goto x
aP:
	P = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if P == 3889 {
		e = aF
		goto f
	}
	aI = 1
	if uint32(P) < 175 {
		e = aI
		goto f
	}
	if P&14 != 0 {
		e = aI
		goto f
	}
	m.StepsLeft = b - 1
	aJ = Fn7923(m, P)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		e = aI
		goto f
	}
	bG = aJ + 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if db&32 == 0 {
		aK = bG
		goto x
	}
	bH = bG
	goto M
aO:
	O = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if O == 3889 {
		e = aF
		goto f
	}
	aG = 1
	if uint32(O) < 175 {
		e = aG
		goto f
	}
	if O&14 != 0 {
		e = aG
		goto f
	}
	m.StepsLeft = b - 1
	aH = Fn7923(m, O)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		e = aG
		goto f
	}
	bF = aH + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if da&32 != 0 {
		bH = bF
		goto M
	}
	aK = bF
	goto x
al:
	y = 0
	goto l
bp:
	y = 0
	goto l
k:
	bU = *(*int32)(unsafe.Add(a, uint32(o+T)))
	if uint32(bU-1) < 4294967294 {
		o = bU
		goto am
	}
	goto bp
bq:
	T = 32
	goto k
N:
	f = 1
	goto c
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(o+28)))
	m.StepsLeft = b - 1
	dG = Fn6305(m, dF)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto bq
	}
	goto N
ap:
	bT = 1
	dB = *(*int32)(unsafe.Add(a, uint32(o+28)))
	m.StepsLeft = b - 1
	dC = Fn6305(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		f = bT
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o+32)))
	m.StepsLeft = b - 1
	dE = Fn6305(m, dD)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		f = bT
		goto c
	}
	T = 36
	goto k
an:
	bS = 1
	dx = *(*int32)(unsafe.Add(a, uint32(o+28)))
	m.StepsLeft = b - 1
	dy = Fn6305(m, dx)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		f = bS
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o+32)))
	m.StepsLeft = b - 1
	dA = Fn6305(m, dz)
	a = m.M
	b = m.StepsLeft
	if dA != 0 {
		f = bS
		goto c
	}
	T = 36
	goto k
as:
	aT = o
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	m.StepsLeft = b - 1
	dw = Fn6305(m, dv)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aT+32)))
	if bR != 0 {
		aT = bR
		goto br
	}
	y = 0
	goto l
y:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	y = base.B2i32(du != 95)
	goto l
O:
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aS = dt
	goto y
ar:
	S = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if S == 3889 {
		f = aN
		goto c
	}
	aQ = 1
	if uint32(S) < 175 {
		f = aQ
		goto c
	}
	if S&14 != 0 {
		f = aQ
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn7923(m, S)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		f = aQ
		goto c
	}
	bP = aR + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	if ds&32 == 0 {
		aS = bP
		goto y
	}
	bQ = bP
	goto O
aq:
	R = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if R == 3889 {
		f = aN
		goto c
	}
	aO = 1
	if uint32(R) < 175 {
		f = aO
		goto c
	}
	if R&14 != 0 {
		f = aO
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn7923(m, R)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		f = aO
		goto c
	}
	bO = aP + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if dr&32 != 0 {
		bQ = bO
		goto O
	}
	aS = bO
	goto y
at:
	z = 0
	goto n
bs:
	z = 0
	goto n
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if uint32(b3-1) < 4294967294 {
		p = b3
		goto au
	}
	goto bs
bt:
	W = 32
	goto m
P:
	g = 1
	goto d
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(p+28)))
	m.StepsLeft = b - 1
	dX = Fn6305(m, dW)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto bt
	}
	goto P
ax:
	b2 = 1
	dS = *(*int32)(unsafe.Add(a, uint32(p+28)))
	m.StepsLeft = b - 1
	dT = Fn6305(m, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		g = b2
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p+32)))
	m.StepsLeft = b - 1
	dV = Fn6305(m, dU)
	a = m.M
	b = m.StepsLeft
	if dV != 0 {
		g = b2
		goto d
	}
	W = 36
	goto m
av:
	b1 = 1
	dO = *(*int32)(unsafe.Add(a, uint32(p+28)))
	m.StepsLeft = b - 1
	dP = Fn6305(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		g = b1
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p+32)))
	m.StepsLeft = b - 1
	dR = Fn6305(m, dQ)
	a = m.M
	b = m.StepsLeft
	if dR != 0 {
		g = b1
		goto d
	}
	W = 36
	goto m
aA:
	a0 = p
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	m.StepsLeft = b - 1
	dN = Fn6305(m, dM)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	if b0 != 0 {
		a0 = b0
		goto bu
	}
	z = 0
	goto n
z:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	z = base.B2i32(dL != 95)
	goto n
Q:
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aZ = dK
	goto z
az:
	V = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if V == 3889 {
		g = aU
		goto d
	}
	aX = 1
	if uint32(V) < 175 {
		g = aX
		goto d
	}
	if V&14 != 0 {
		g = aX
		goto d
	}
	m.StepsLeft = b - 1
	aY = Fn7923(m, V)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		g = aX
		goto d
	}
	bY = aY + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if dJ&32 == 0 {
		aZ = bY
		goto z
	}
	bZ = bY
	goto Q
ay:
	U = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if U == 3889 {
		g = aU
		goto d
	}
	aV = 1
	if uint32(U) < 175 {
		g = aV
		goto d
	}
	if U&14 != 0 {
		g = aV
		goto d
	}
	m.StepsLeft = b - 1
	aW = Fn7923(m, U)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		g = aV
		goto d
	}
	bX = aW + 16
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+1)))
	if dI&32 != 0 {
		bZ = bX
		goto Q
	}
	aZ = bX
	goto z
ad:
	A = 0
	goto j
bv:
	A = 0
	goto j
i:
	cc = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if uint32(cc-1) < 4294967294 {
		q = cc
		goto ae
	}
	goto bv
bw:
	Z = 32
	goto i
R:
	h = 1
	goto b
ag:
	ed = *(*int32)(unsafe.Add(a, uint32(q+28)))
	m.StepsLeft = b - 1
	ee = Fn6305(m, ed)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto bw
	}
	goto R
ah:
	cb = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	m.StepsLeft = b - 1
	ea = Fn6305(m, d9)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = cb
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q+32)))
	m.StepsLeft = b - 1
	ec = Fn6305(m, eb)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		h = cb
		goto b
	}
	Z = 36
	goto i
af:
	ca = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	m.StepsLeft = b - 1
	d6 = Fn6305(m, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = ca
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q+32)))
	m.StepsLeft = b - 1
	d8 = Fn6305(m, d7)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		h = ca
		goto b
	}
	Z = 36
	goto i
ak:
	a7 = q
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	m.StepsLeft = b - 1
	d4 = Fn6305(m, d3)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a7+32)))
	if b9 != 0 {
		a7 = b9
		goto bx
	}
	A = 0
	goto j
A:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	A = base.B2i32(d2 != 95)
	goto j
S:
	d1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	a6 = d1
	goto A
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if Y == 3889 {
		h = a1
		goto b
	}
	a4 = 1
	if uint32(Y) < 175 {
		h = a4
		goto b
	}
	if Y&14 != 0 {
		h = a4
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn7923(m, Y)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		h = a4
		goto b
	}
	b7 = a5 + 16
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if d0&32 == 0 {
		a6 = b7
		goto A
	}
	b8 = b7
	goto S
ai:
	X = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if X == 3889 {
		h = a1
		goto b
	}
	a2 = 1
	if uint32(X) < 175 {
		h = a2
		goto b
	}
	if X&14 != 0 {
		h = a2
		goto b
	}
	m.StepsLeft = b - 1
	a3 = Fn7923(m, X)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		h = a2
		goto b
	}
	b6 = a3 + 16
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	if dZ&32 != 0 {
		b8 = b6
		goto S
	}
	a6 = b6
	goto A
}
func Fn6382(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, as, at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, j, K int32
	var L, N, O, P, Q, aE, aF, aG, aH, aI, aJ, aK, v, aL, aM, R int32
	var aN, S, aO, T, aP, n, o, k, p, w, x, aQ, U, aR, aS, q int32
	var aT, y, aU, aV, V, z, aW, h, aX, aY, aZ, a0, a1, d, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, b, l, A, r, B, W, X, Y, C int32
	var bb, bc, bd, be, bf, bg, bh, D, bi, bj, Z, bk, bl, bm, aa, ab int32
	var bn, bo, s, t, E, F, bp, ac, bq, br, ad, bs, ae, bt, bu, af int32
	var bv, bw, bx, u, G, H, I, by, bz, ag, bA, ah, bB, ai, aj, ak int32
	var al, am, bC, bD, bE, bF, bG, bH, e, bI, bJ, bK, an, bL, bM, J int32
	var bN, bO, bP, ao, ap, aq, ar, bQ, bR, bS, bT, bU, bV, i, bW, bX int32
	var bY int32
	f = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	j = l0
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	v = f
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	n = K
	o = L
	k = N
	p = O
	w = P
	x = Q
j:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(v == U) != 0 {
		goto k
	}
	q = n
l:
	aT = m.G1
	if aT != 0 {
		goto m
	}
	y = base.B2i32(0 < q)
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	z = p
p:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bM = m.G1
	if bM == 0 {
		goto a
	}
	J = z
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
a:
	bP = m.G1
	if bP == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ax
	K = aD
	L = ay
	N = az
	O = aA
	P = aB
	Q = aC
	goto f
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 28
	m.StepsLeft = c
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto h
i:
	aM = m.G0
	R = aM - 16
	m.G0 = R
	aN = *(*int32)(unsafe.Add(a, uint32(j+44)))
	S = j + 156
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	T = j + 40
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	n = aP - 1
	o = aN
	k = R
	p = T
	w = S
	x = aO
	goto j
k:
	m.StepsLeft = c - 1
	aR = Fn3602(m, n, o, x)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ao = n
		ap = o
		aq = p
		ar = 0
		goto b
	}
	q = aR
	goto l
m:
	y = o
	goto n
o:
	if y != 0 {
		J = p
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	z = V
	goto p
q:
	h = 0
	aX = m.G1
	if aX == 2 {
		goto w
	}
	b = j
	l = h
	A = 16961373
	r = k
	B = h
	W = h
	X = h
	Y = h
	C = h
x:
	bb = m.G1
	if bb == 2 {
		goto y
	}
	D = h
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	s = l
	t = W
	E = X
	F = Y
B:
	bp = m.G1
	ac = 0
	if base.B2i32(bp == ac)|base.B2i32(D == ac) != 0 {
		goto C
	}
	ad = s
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	u = b
	G = ad
	H = B
	I = C
F:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(D == 1) != 0 {
		goto G
	}
	ah = u
H:
	bB = m.G1
	if bB == 0 {
		goto I
	}
c:
	an = 1
	bL = m.G1
	if bL == an {
		ao = q
		ap = y
		aq = z
		ar = an
		goto b
	}
	goto r
w:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 36
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = a2
	l = ba
	A = a3
	r = a4
	B = a5
	W = a6
	X = a7
	Y = a8
	C = a9
	goto x
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = am
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 36
	goto c
y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	D = bh
	goto z
A:
	bj = m.G0
	Z = bj - 16
	m.G0 = Z
	if l != 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aa = bl - bm
	ab = b + 144
K:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+180)))
	s = bo
	t = Z
	E = aa
	F = bn
	goto B
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aa = bk
	ab = l + 8
	goto K
C:
	m.StepsLeft = c - 1
	bq = Fn5025(m, s)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		ai = b
		aj = s
		ak = B
		al = C
		am = 0
		goto d
	}
	ad = bq
	goto D
E:
	ae = b + 240
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bu = bt | 4096
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	af = b + 260
	bv = *(*int32)(unsafe.Add(a, uint32(af)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+152)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+156)))
	u = bx
	G = af
	H = bv
	I = bw
	goto F
G:
	m.StepsLeft = c - 1
	bz = Fn3985(m, H, I, F, E, u, A, r)
	a = m.M
	c = m.StepsLeft
	ag = 1
	bA = m.G1
	if bA == ag {
		ai = u
		aj = G
		ak = H
		al = I
		am = ag
		goto d
	}
	ah = bz
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	m.G0 = t + 16
	goto c
t:
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q + bO - 1
	goto a
u:
	m.G0 = k + 16
	goto v
}
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ax, ay, az, aA, aB, s, aC, aD, aE, e, o, O, aF, aG, aH int32
	var aI, aJ, aK, aL, P, aM, aN, Q, R, c, S, T, aO, t, u, U int32
	var f, g, V, W, X, v, w, x, Y, Z, aa, ab, y, z, ac, h int32
	var i, ad, ae, af, A, B, C, ag, ah, ai, aj, ak, al, aP, aQ, aR int32
	var aS, D, E, aT, am, F, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2 int32
	var a3, p, q, r, k, an, a4, a5, a6, a7, a8, a9, ba, G, bb, bc int32
	var ao, bd, be, d, ap, bf, bg, aq, ar, bh, bi, H, bj, bk, bl, I int32
	var J, K, bm, L, bn, bo, bp, as, at, au, av, aw, bq, br, bs, bt int32
	var bu, bv, l, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, N, bH int32
	var bI, bJ int32
	_ = bn
	n = 0
	ax = m.G1
	if ax == 2 {
		goto i
	}
	e = l0
	o = l3
	O = n
j:
	aF = m.G1
	if aF == 2 {
		goto k
	}
	P = n
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	c = O
	S = n
	T = n
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	D = e
	E = o
p:
	aT = m.G1
	am = 0
	if base.B2i32(aT == am)|base.B2i32(P == am) != 0 {
		goto q
	}
b:
	bA = m.G1
	if bA == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = aC
	o = aD
	O = aE
	goto j
t:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(N))) = D
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	m.StepsLeft = b
	return
k:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto l
m:
	aN = m.G0
	Q = aN - 16
	m.G0 = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	c = Q
	S = R - 70
	T = R
	goto n
o:
	switch S {
	case 0:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	case 14:
		goto d
	default:
	}
	switch T - 102 {
	case 0:
		goto c
	default:
	case 14:
		goto d
	}
a:
	aR = *(*int32)(unsafe.Add(a, uint32(e+144)))
	aS = *(*int32)(unsafe.Add(a, uint32(e+148)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	D = aS
	E = aR
	goto p
e:
	al = e + 240
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	aQ = ak | aP&63487
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(aQ)
	goto b
c:
	if o != 5 {
		goto a
	}
	y = l2
	z = 16872611
	ac = 5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if i != 0 {
		goto v
	}
	ad = 0
w:
	if ad == 0 {
		goto x
	}
	if uint32((h-65)&255) < 26 {
		goto y
	}
	A = h
z:
	if uint32((i-65)&255) < 26 {
		goto A
	}
	B = i
B:
	if A == B&255 {
		goto C
	}
	if base.I32_extend8_s(B) < base.I32_extend8_s(A) {
		goto D
	}
	ah = -1
E:
	ai = ah
F:
	aj = ai
G:
	if aj != 0 {
		goto a
	}
	ak = 0
	goto e
d:
	if o != 4 {
		goto a
	}
	t = l2
	u = 16866442
	U = 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if g != 0 {
		goto I
	}
	V = 0
J:
	if V == 0 {
		goto K
	}
	if uint32((f-65)&255) < 26 {
		goto L
	}
	v = f
M:
	if uint32((g-65)&255) < 26 {
		goto N
	}
	w = g
O:
	if v == w&255 {
		goto P
	}
	if base.I32_extend8_s(w) < base.I32_extend8_s(v) {
		goto Q
	}
	Z = -1
R:
	aa = Z
S:
	ab = aa
T:
	if ab != 0 {
		goto a
	}
	ak = 2048
	goto e
I:
	V = f
	goto J
K:
	if g&255 != 0 {
		goto U
	}
	W = 0
V:
	if f != 0 {
		goto W
	}
	X = W
X:
	ab = X
	goto T
U:
	W = -1
	goto V
W:
	X = 1
	goto X
L:
	v = f | 32
	goto M
N:
	w = g | 32
	goto O
P:
	x = 1
	Y = U - x
	if Y == 0 {
		aa = 0
		goto S
	}
	t = t + x
	u = u + x
	U = Y
	goto H
Q:
	Z = 1
	goto R
v:
	ad = h
	goto w
x:
	if i&255 != 0 {
		goto Y
	}
	ae = 0
Z:
	if h != 0 {
		goto aa
	}
	af = ae
ab:
	aj = af
	goto G
Y:
	ae = -1
	goto Z
aa:
	af = 1
	goto ab
y:
	A = h | 32
	goto z
A:
	B = i | 32
	goto B
C:
	C = 1
	ag = ac - C
	if ag == 0 {
		ai = 0
		goto F
	}
	y = y + C
	z = z + C
	ac = ag
	goto u
D:
	ah = 1
	goto E
q:
	F = 0
	aU = m.G1
	if aU == 2 {
		goto ac
	}
	p = D
	q = E
	r = 16815817
	k = c
	an = F
ad:
	a4 = m.G1
	if a4 == 2 {
		goto ae
	}
	G = F
af:
	bb = m.G1
	if bb == 0 {
		goto ag
	}
	d = an
	ap = F
ah:
	bf = m.G1
	if bf == 0 {
		goto ai
	}
aj:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(G == aq) != 0 {
		goto ak
	}
	H = k
al:
	bj = m.G1
	if bj == 0 {
		goto am
	}
	I = p
	J = q
	K = r
an:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(G == 1) != 0 {
		goto ao
	}
f:
	bp = m.G1
	if bp == 0 {
		goto ap
	}
g:
	bz = m.G1
	if bz == 1 {
		goto t
	}
	goto b
ac:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = aZ
	q = a0
	r = a1
	k = a2
	an = a3
	goto ad
h:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aw
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	goto g
ae:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = ba
	goto af
ag:
	bc = m.G0
	ao = bc - 16
	m.G0 = ao
	m.StepsLeft = b - 1
	bd = Fn8721(m)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	d = ao
	ap = base.B2i32(be&-3 == 0)
	goto ah
ai:
	if ap != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	goto aj
ak:
	ar = 0
	m.StepsLeft = b - 1
	bh = Fn3993(m, ar, p, q, r, k)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		as = p
		at = q
		au = r
		av = k
		aw = ar
		goto h
	}
	H = bh
	goto al
am:
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	bl = *(*int32)(unsafe.Add(a, _consts[38]))
	I = bl
	J = d + 12
	K = bk
	goto an
ao:
	L = 1
	m.StepsLeft = b - 1
	bn = Fn8705(m, K, I, L, J)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == L {
		as = I
		at = J
		au = K
		av = H
		aw = L
		goto h
	}
	goto f
ap:
	m.G0 = d + 16
	goto g
r:
	m.G0 = c + 16
	goto s
}
func Fn6450(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18073136 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18073136)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16883201)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18073136 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18073136)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16883201)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18073136 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18073136)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16883201)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6453(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18073136 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18073136)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+20)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16883201)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ag, ah, ai, aj, ak, d, al, am, an, ao, ap, aq, k, l, n int32
	var E, y, F, ar, as, at, au, av, aw, ax, z, ay, az, G, o, p int32
	var aA, H, aB, aC, i, aD, aE, I, J, aF, q, aG, aH, aI, aJ, aK int32
	var r, aL, aM, aN, aO, c, e, j, K, aP, aQ, aR, aS, aT, aU, aV int32
	var A, aW, f, aX, aY, L, N, O, s, t, aZ, B, P, a0, Q, a1 int32
	var a2, a3, R, a4, S, u, v, a5, a6, C, a7, T, a8, a9, U, V int32
	var W, X, ba, bb, bc, bd, be, bf, w, bg, bh, bi, Y, Z, bj, x int32
	var bk, aa, bl, ab, bm, ac, bn, ad, D, bo, ae, af, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	h = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = l0
	l = l1
	n = h
	E = h
	y = h
	F = h
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	z = h
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	o = E
	p = F
k:
	aA = m.G1
	H = 0
	if base.B2i32(aA == H)|base.B2i32(z == H) != 0 {
		goto l
	}
	i = n
m:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto n
	}
	I = base.B2i32(i == 2)
o:
	if I != 0 {
		goto p
	}
	J = 1
q:
	if J == 0 {
		D = o
		goto b
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(z == 1) != 0 {
		goto r
	}
	x = y
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	ad = o
u:
	D = ad
b:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	k = al
	l = aq
	n = am
	E = an
	y = ap
	F = ao
	goto g
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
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
	z = ax
	goto i
j:
	az = m.G0
	G = az - 16
	m.G0 = G
	o = 0
	p = G
	goto k
l:
	m.StepsLeft = b - 1
	aB = Fn6527(m, k, n)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		ae = n
		af = 0
		goto c
	}
	i = aB
	goto m
n:
	I = k
	goto o
p:
	J = aD
	goto q
r:
	q = 0
	aG = m.G1
	if aG == 2 {
		goto w
	}
	c = i
	e = 18073532
	j = q
	K = q
x:
	aP = m.G1
	if aP == 2 {
		goto y
	}
	A = q
z:
	aW = m.G1
	if aW != 0 {
		goto A
	}
	f = base.B2i32(c == 0)
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	O = q
	s = j
	t = f
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
F:
	a0 = m.G1
	Q = 0
	if base.B2i32(a0 == Q)|base.B2i32(A == Q) != 0 {
		goto G
	}
H:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	u = s
	v = t
a:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	C = e
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(A == 1) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = 1
	bj = m.G1
	if bj == Z {
		ae = i
		af = Z
		goto c
	}
	x = Y
	goto s
w:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c = aL
	e = aM
	j = aO
	K = aN
	goto x
e:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = V
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	Y = 0
	goto d
y:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	A = aV
	goto z
A:
	f = K
	goto B
C:
	if f != 0 {
		u = j
		v = f
		goto a
	}
	if c&3 != 0 {
		u = j
		v = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		u = j
		v = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	s = L
	t = N
	goto D
E:
	B = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == B {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if P != 0 {
		B = P
		goto Q
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4012(m, t, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		U = e
		V = s
		W = t
		X = 0
		goto e
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	R = c + 20
	if s&1 != 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a4
S:
	Y = S
	goto d
R:
	S = R
	goto S
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	C = a6
	goto M
N:
	m.StepsLeft = b - 1
	Fn4013(m, c, C)
	a = m.M
	b = m.StepsLeft
	T = 1
	a8 = m.G1
	if a8 == T {
		U = C
		V = u
		W = v
		X = T
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if l != 0 {
		goto T
	}
U:
	ab = -1
	if aa == ab {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ac
	bn = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	*(*int32)(unsafe.Add(a, uint32(bn+144))) = i
	ad = aa
	goto u
T:
	bl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	goto U
V:
	bm = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, _consts[51])) = bm
	D = ab
	goto b
v:
	m.G0 = p + 16
	m.StepsLeft = b
	return D
}
func Fn6580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18073532 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18073532)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16799862)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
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
	var k, aa, ab, ac, ad, ae, s, af, ag, ah, c, f, G, ai, aj, ak int32
	var al, am, an, ao, l, ap, e, aq, ar, H, I, J, g, h, as, t int32
	var K, at, L, au, av, aw, N, ax, O, u, P, n, ay, v, az, aA int32
	var aB, aC, aD, w, aE, aF, aG, i, Q, R, aH, aI, aJ, aK, aL, aM int32
	var aN, S, aO, T, aP, o, p, aQ, U, x, aR, aS, d, aT, y, V int32
	var aU, W, X, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3, Y, Z, a4 int32
	var A, a5, j, q, r, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, F, bf, bg, bh int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	c = l0
	f = k
	G = k
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	l = k
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	J = k
	g = f
	h = e
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(l == L) != 0 {
		goto n
	}
o:
	av = m.G1
	if av == 0 {
		goto p
	}
q:
	aw = m.G1
	if aw == 0 {
		goto r
	}
	n = c
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	A = n
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	j = A
	q = g
	r = h
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 2) != 0 {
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
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = af
	f = ah
	G = ag
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = E
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	l = ao
	goto g
h:
	e = G
	goto i
j:
	if e != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	if c&3 != 0 {
		j = c
		q = f
		r = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		j = c
		q = f
		r = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	J = I
	g = H
	h = I
	goto k
l:
	t = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 18073532 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if K != 0 {
		t = K
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18073532)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = c
		C = g
		D = h
		E = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	N = c + 20
	if g&1 != 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax
B:
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= u+1073741824 {
		goto C
	}
	n = u
	goto s
A:
	O = N
	goto B
C:
	P = 1
	m.StepsLeft = b
	return u<<(uint(P)%32) | P
t:
	v = 0
	az = m.G1
	if az == 2 {
		goto D
	}
	i = n
	Q = v
	R = v
E:
	aH = m.G1
	if aH == 2 {
		goto F
	}
	S = v
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	o = Q
	p = R
I:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(S == U) != 0 {
		goto J
	}
	d = o
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	a4 = m.G1
	if a4 == Z {
		B = n
		C = g
		D = h
		E = Z
		goto b
	}
	A = Y
	goto u
D:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = aE
	Q = aF
	R = aG
	goto E
M:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	Y = 0
	goto c
F:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	S = aN
	goto G
H:
	T = i >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aP
	p = T ^ i - T
	goto I
J:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3245(m, o, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto M
	}
	d = aR
	goto K
L:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&16384 != 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	W = y
	X = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = X
	if i < 0 {
		goto P
	}
Q:
	Y = d
	goto c
N:
	V = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = V
	X = p
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = W & -8193
	goto Q
v:
	m.StepsLeft = b
	return A
w:
	m.StepsLeft = b - 1
	Fn4013(m, j, 16799862)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = j
		C = q
		D = r
		E = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, as, at, au, av, aw, N, ax, ay, az, c, ae, p, aA, aB, aC int32
	var aD, aE, aF, aG, w, aH, g, aI, aJ, af, ag, ah, x, q, aK, O int32
	var ai, aL, aj, aM, aN, aO, ak, aP, P, aQ, aR, y, z, aS, A, aT int32
	var aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, B, C, Q, D, h, a3 int32
	var a4, a5, a6, a7, a8, a9, f, ba, al, bb, bc, i, bd, be, E, bf int32
	var R, S, bg, T, bh, bi, U, bj, e, F, bk, d, bl, bm, bn, G int32
	var bo, am, bp, bq, an, H, s, br, bs, bt, I, bu, J, V, W, bv int32
	var bw, bx, ao, ap, aq, by, bz, bA, j, k, l, n, o, bB, bC, bD int32
	var bE, bF, bG, t, bH, bI, bJ, X, ar, bK, Y, bL, u, K, L, bM int32
	var bN, bO, Z, aa, ab, ac, bP, bQ, bR, bS, bT, bU, ad, bV, bW, bX int32
	v = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	c = l0
	ae = v
	p = v
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	w = v
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	g = base.B2i32(c == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	ah = v
	x = g
	q = p
m:
	aK = m.G1
	if aK == 0 {
		goto n
	}
o:
	aL = m.G1
	aj = 0
	if base.B2i32(aL == aj)|base.B2i32(w == aj) != 0 {
		goto p
	}
q:
	aN = m.G1
	if aN == 0 {
		goto r
	}
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	y = c
	z = x
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
	Y = y
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	u = Y
	K = z
	L = q
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)+4))
	az = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = ax
	ae = ay
	p = az
	goto g
c:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ac
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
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
	w = aG
	goto i
j:
	g = ae
	goto k
l:
	if g != 0 {
		u = c
		K = g
		L = p
		goto b
	}
	if c&3 != 0 {
		u = c
		K = g
		L = p
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		u = c
		K = g
		L = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	ah = ag
	x = ag
	q = af
	goto m
n:
	O = ah
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18074000 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ai != 0 {
		O = ai
		goto B
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4012(m, x, 18074000)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		Z = c
		aa = x
		ab = q
		ac = 0
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ak = c + 20
	if q&1 == 0 {
		goto C
	}
	P = ak
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(P+20)))
	y = aR
	z = aQ
	goto u
C:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = aP
	goto D
v:
	A = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	B = z
	C = y
	Q = A
	D = A
	h = A
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	f = A
H:
	ba = m.G1
	al = 0
	if base.B2i32(ba == al)|base.B2i32(f == al) != 0 {
		goto I
	}
	i = B
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	E = Q
L:
	bf = m.G1
	if bf == 0 {
		goto M
	}
	S = E
N:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 1) != 0 {
		goto O
	}
	U = i
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	e = U
	F = S
e:
	bk = m.G1
	if bk != 0 {
		goto R
	}
	d = e
S:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	G = F
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	H = G
	s = h
W:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 3) != 0 {
		goto X
	}
	I = d
Y:
	bu = m.G1
	if bu|I == 0 {
		ao = H
		ap = I
		aq = s
		goto Z
	}
	J = H
	V = I
	W = s
aa:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 4) != 0 {
		goto ab
	}
ac:
	bx = m.G1
	if bx == 0 {
		goto ad
	}
	ao = J
	ap = V
	aq = W
Z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
af:
	bA = m.G1
	if bA == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bK = m.G1
	if bK == ar {
		Z = y
		aa = z
		ab = q
		ac = ar
		goto c
	}
	Y = X
	goto w
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B = aY
	C = a2
	Q = aZ
	D = a0
	h = a1
	goto F
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	X = 0
	goto d
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	f = a9
	goto H
I:
	m.StepsLeft = b - 1
	bb = Fn4275(m, B)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		j = B
		k = Q
		l = D
		n = h
		o = 0
		goto a
	}
	i = bb
	goto J
K:
	be = *(*int32)(unsafe.Add(a, _consts[11]))
	E = be
	goto L
M:
	if E != 0 {
		e = i
		F = E
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn6631(m)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		e = i
		F = R
		goto e
	}
	S = R
	goto N
O:
	T = 1
	m.StepsLeft = b - 1
	bh = Fn6690(m, i, C, T)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == T {
		j = i
		k = S
		l = D
		n = h
		o = T
		goto a
	}
	U = bh
	goto P
Q:
	X = U
	goto d
R:
	d = D
	goto S
T:
	m.StepsLeft = b - 1
	bm = Fn4313(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = e
		k = F
		l = d
		n = h
		o = 2
		goto a
	}
	G = bm
	goto U
V:
	if G != 0 {
		J = G
		V = d
		W = h
		goto aa
	}
	am = d + 16
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bp&32 != 0 {
		goto ah
	}
	an = am
ai:
	H = d
	s = an
	goto W
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bq
	goto ai
X:
	m.StepsLeft = b - 1
	bs = Fn4309(m, s)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = e
		k = H
		l = d
		n = s
		o = 3
		goto a
	}
	I = bs
	goto Y
ab:
	m.StepsLeft = b - 1
	Fn5727(m, J, C)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = e
		k = J
		l = V
		n = W
		o = 4
		goto a
	}
	goto ac
ad:
	X = 6
	goto d
ae:
	m.StepsLeft = b - 1
	Fn5728(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = e
		k = ao
		l = ap
		n = aq
		o = 5
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return Y
y:
	m.StepsLeft = b - 1
	Fn4013(m, u, 16874097)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Z = u
		aa = K
		ab = L
		ac = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6705(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, p, L, N, O, c, y, e, P, Q, R int32
	var S, T, U, V, i, W, d, X, Y, z, A, B, j, f, Z, q int32
	var C, aa, D, ab, ac, ad, E, ae, r, af, ag, k, l, ah, ai, F int32
	var aj, s, ak, g, n, o, al, am, an, t, u, v, w, ao, ap, aq int32
	var ar, as, at, x, au, av, aw int32
	h = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	y = h
	e = h
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	i = h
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
	B = h
	j = d
	f = e
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	D = 0
	if base.B2i32(aa == D)|base.B2i32(i == D) != 0 {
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
	k = c
	l = j
r:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	s = k
t:
	ak = m.G1
	if ak == 0 {
		goto u
	}
	g = s
	n = l
	o = f
a:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	an = m.G1
	if an == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = L
	y = N
	e = O
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	d = y
	goto h
i:
	if d != 0 {
		g = c
		n = d
		o = e
		goto a
	}
	if c&3 != 0 {
		g = c
		n = d
		o = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		g = c
		n = d
		o = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = z & -2
	B = A
	j = A
	f = z
	goto j
k:
	q = B
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18074000 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if C != 0 {
		q = C
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, j, 18074000)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		t = c
		u = j
		v = f
		w = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = c + 20
	if f&1 == 0 {
		goto z
	}
	r = E
A:
	af = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(r+16)))
	k = ag
	l = af
	goto r
z:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	r = ae
	goto A
s:
	m.StepsLeft = b - 1
	ai = Fn8521(m, l, k)
	a = m.M
	b = m.StepsLeft
	F = 1
	aj = m.G1
	if aj == F {
		t = k
		u = l
		v = f
		w = F
		goto b
	}
	s = ai
	goto t
u:
	m.StepsLeft = b
	return s
v:
	m.StepsLeft = b - 1
	Fn4013(m, g, 16874097)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		t = g
		u = n
		v = o
		w = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, al, am, an, ao, ap, D, aq, ar, as, o, p, q, at, au, av int32
	var aw, ax, ay, az, f, aA, K, r, aB, aC, aD, aE, aF, s, aG, aH int32
	var aI, aJ, e, g, n, L, aK, aL, aM, aN, aO, aP, aQ, E, aR, h int32
	var aS, aT, N, O, P, t, u, aU, F, Q, aV, R, aW, aX, aY, S int32
	var aZ, T, v, w, a0, a1, G, a2, U, a3, a4, V, W, X, Y, a5 int32
	var a6, a7, a8, a9, ba, x, bb, bc, bd, Z, be, c, bf, aa, bg, bh int32
	var bi, bj, bk, ab, bl, bm, y, ac, bn, bo, bp, bq, br, bs, bt, ad int32
	var bu, bv, H, bw, ae, bx, by, af, bz, bA, bB, bC, bD, bE, bF, ag int32
	var bG, bH, bI, ah, ai, bJ, d, bK, z, bL, bM, bN, A, bO, bP, bQ int32
	var aj, bR, bS, ak, B, bT, bU, bV, bW, bX, I, bY, bZ, b0, b1, i int32
	var j, k, l, b2, b3, b4, b5, b6, b7, J, b8, b9, ca int32
	_, _ = bU, bZ
	C = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	o = l0
	p = C
	q = C
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	f = C
i:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(f == K) != 0 {
		goto j
	}
	c = o
k:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	d = q
m:
	bK = m.G1
	if bK != 0 {
		goto n
	}
	z = c + 4
o:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
	A = z
q:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto r
	}
	aj = A
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	B = aj
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto v
	}
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	I = c
y:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 5) != 0 {
		goto z
	}
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+8))
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = aq
	p = as
	q = ar
	goto g
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = l
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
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
	f = az
	goto i
j:
	r = 0
	aB = m.G1
	if aB == 2 {
		goto C
	}
	e = o
	g = 18074840
	n = r
	L = r
D:
	aK = m.G1
	if aK == 2 {
		goto E
	}
	E = r
F:
	aR = m.G1
	if aR != 0 {
		goto G
	}
	h = base.B2i32(e == 0)
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
	P = r
	t = n
	u = h
J:
	aU = m.G1
	if aU == 0 {
		goto K
	}
L:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(E == R) != 0 {
		goto M
	}
N:
	aX = m.G1
	if aX == 0 {
		goto O
	}
P:
	aY = m.G1
	if aY == 0 {
		goto Q
	}
	v = t
	w = u
b:
	a0 = m.G1
	if a0 == 0 {
		goto R
	}
	G = g
S:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(E == 1) != 0 {
		goto T
	}
U:
	a4 = m.G1
	if a4 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	c = Z
	goto k
C:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = aG
	g = aH
	n = aJ
	L = aI
	goto D
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	Z = 0
	goto c
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	E = aQ
	goto F
G:
	h = L
	goto H
I:
	if h != 0 {
		v = n
		w = h
		goto b
	}
	if e&3 != 0 {
		v = n
		w = h
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 != 12 {
		v = n
		w = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16)))
	O = N & -2
	P = O
	t = N
	u = O
	goto J
K:
	F = P
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == F {
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if Q != 0 {
		F = Q
		goto W
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4012(m, u, g)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		V = g
		W = t
		X = u
		Y = 0
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	S = e + 20
	if t&1 != 0 {
		goto X
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aZ
Y:
	Z = T
	goto c
X:
	T = S
	goto Y
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	G = a1
	goto S
T:
	m.StepsLeft = b - 1
	Fn4013(m, e, G)
	a = m.M
	b = m.StepsLeft
	U = 1
	a3 = m.G1
	if a3 == U {
		V = G
		W = v
		X = w
		Y = U
		goto d
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aa = 0
	bg = m.G1
	if bg == 2 {
		goto Z
	}
	y = 3
	ac = aa
aa:
	bn = m.G1
	if bn == 2 {
		goto ab
	}
	ad = aa
ac:
	bu = m.G1
	if bu == 0 {
		goto ad
	}
	H = ac
ae:
	bw = m.G1
	ae = 0
	if base.B2i32(bw == ae)|base.B2i32(ad == ae) != 0 {
		goto af
	}
	af = y
ag:
	bz = m.G1
	if bz == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = 1
	bJ = m.G1
	if bJ == ai {
		i = c
		j = p
		k = q
		l = ai
		goto a
	}
	d = ah
	goto m
Z:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	y = bl
	ac = bm
	goto aa
ai:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = H
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	ah = 0
	goto e
ab:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ad = bt
	goto ac
ad:
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	H = bv
	goto ae
af:
	m.StepsLeft = b - 1
	bx = Fn3056(m, H, y)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ai
	}
	af = bx
	goto ag
ah:
	ah = af
	goto e
n:
	z = p
	goto o
p:
	m.StepsLeft = b - 1
	bM = Fn3267(m, z, 624, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		i = c
		j = z
		k = d
		l = 2
		goto a
	}
	A = bM
	goto q
r:
	m.StepsLeft = b - 1
	bP = Fn3070(m, d, A)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = c
		j = A
		k = d
		l = 3
		goto a
	}
	aj = bP
	goto s
t:
	bS = *(*int32)(unsafe.Add(a, uint32(c+2504)))
	ak = 1
	B = bS<<(uint(ak)%32) | ak
	goto u
v:
	m.StepsLeft = b - 1
	bU = Fn3070(m, d, B)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = c
		j = B
		k = d
		l = 4
		goto a
	}
	goto w
x:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bX
	goto y
z:
	m.StepsLeft = b - 1
	bZ = Fn3070(m, d, I)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		i = I
		j = B
		k = d
		l = 5
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return d
}
func Fn6901(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, z, af, ag, b, A, ah, ai, aj, ak, al int32
	var am, an, B, ao, t, ap, aq, C, c, D, ar, E, as, at, au, av int32
	var F, G, aw, ax, ay, H, l, az, aA, aB, aC, aD, h, aE, aF, aG int32
	var aH, aI, g, n, I, J, K, aJ, aK, aL, aM, aN, aO, aP, u, aQ int32
	var aR, f, L, i, o, p, aS, N, aT, aU, j, aV, v, aW, w, q int32
	var aX, aY, O, r, P, aZ, x, a0, a1, y, a2, Q, R, S, a3, T int32
	var U, V, a4, a5, a6, a7, a8, a9, k, ba, bb, bc, W, bd, X, be int32
	var bf, bg, Y, d, bh, bi, bj, bk, bl, bm, bn, Z, bo, bp, bq int32
	s = 0
	aa = m.G1
	if aa == 2 {
		goto i
	}
	b = l0
	A = s
j:
	ah = m.G1
	if ah == 2 {
		goto k
	}
	B = s
l:
	ao = m.G1
	if ao != 0 {
		goto m
	}
	t = base.B2i32(b == 0)
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	c = t
	D = s
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(B == H) != 0 {
		goto s
	}
	X = c
t:
	be = m.G1
	if X|be == 0 {
		d = b
		goto a
	}
c:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	Y = b
v:
	d = Y
a:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b = af
	A = ag
	goto j
x:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	m.StepsLeft = e
	return 0
k:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	B = an
	goto l
m:
	t = A
	goto n
o:
	if t != 0 {
		d = b
		goto a
	}
	if b&3 != 0 {
		d = b
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq&31 != 15 {
		d = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c = C
	D = C & 1
	goto p
q:
	if D != 0 {
		goto d
	}
	E = c & 2
	if c == 0 {
		goto e
	}
	if E != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	switch as&31 - 10 {
	case 0:
		goto d
	default:
	case 5:
		goto y
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if av&32 != 0 {
		goto f
	}
	F = 0
	if base.B2i32(E == F) == base.B2i32(c == F) {
		d = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, _consts[63]))
	if G == aw {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[64]))
	if ax == G {
		d = b
		goto a
	}
f:
	goto r
y:
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at != 3 {
		d = b
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if au == 3 {
		goto c
	}
	d = b
	goto a
d:
	if c == 3 {
		goto c
	}
	d = b
	goto a
s:
	l = 0
	az = m.G1
	if az == 2 {
		goto z
	}
	g = c
	n = 3
	I = l
	J = l
	K = l
A:
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	u = l
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	i = I
	o = J
	p = K
E:
	aS = m.G1
	N = 0
	if base.B2i32(aS == N)|base.B2i32(u == N) != 0 {
		goto F
	}
	j = o
G:
	aV = m.G1
	if aV != 0 {
		goto H
	}
	v = base.B2i32(j == 0)
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	P = j
K:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(u == 1) != 0 {
		goto L
	}
	y = g
M:
	a2 = m.G1
	if a2 != 0 {
		goto N
	}
	if y&-3 != 0 {
		goto O
	}
	Q = 0
P:
	R = Q
Q:
	S = R
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = m.G1
	if bd == 1 {
		goto x
	}
	X = W
	goto t
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = aE
	n = aI
	I = aF
	J = aG
	K = aH
	goto A
h:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	W = 0
	goto g
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	u = aP
	goto C
D:
	aR = m.G0
	f = aR - 32
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 303130
	i = f
	o = L
	p = f + 8
	goto E
F:
	m.StepsLeft = e - 1
	aT = Fn8617(m, o, g, 140, p)
	a = m.M
	e = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		T = o
		U = p
		V = 0
		goto h
	}
	j = aT
	goto G
H:
	v = p
	goto I
J:
	if v != 0 {
		r = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if w == 0 {
		r = w
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aX&15 != 1 {
		r = q
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aY != 3399 {
		r = q
		goto b
	}
	if g == n {
		goto T
	}
	O = 0
U:
	S = O
	goto R
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	P = r
	goto K
T:
	O = 6
	goto U
L:
	x = 1
	m.StepsLeft = e - 1
	a0 = Fn8618(m, g, 140, x, i)
	a = m.M
	e = m.StepsLeft
	a1 = m.G1
	if a1 == x {
		T = P
		U = v
		V = x
		goto h
	}
	y = a0
	goto M
N:
	R = y
	goto Q
O:
	Q = 6
	goto P
S:
	m.G0 = i + 32
	W = S
	goto g
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = bg
	goto v
w:
	m.StepsLeft = e
	return d
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var s, G, H, I, J, K, g, L, N, O, P, Q, c, j, h, d int32
	var t, R, S, T, U, V, W, X, n, Y, Z, k, aa, u, ab, ac int32
	var b, ad, o, ae, v, af, p, q, ag, w, ah, r, ai, aj, x, ak int32
	var f, al, y, z, l, am, A, B, an, C, D, E, F, ao, ap, aq int32
	var ar, as, at, i, au, av, aw int32
	s = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	j = l1
	h = l2
	d = l3
	t = s
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	n = s
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	k = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(n == u) != 0 {
		goto i
	}
	b = j
j:
	ad = m.G1
	if ad != 0 {
		goto k
	}
	o = base.B2i32(uint32(h) <= uint32(b))
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	p = o
	q = k
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
	r = p
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	f = c
r:
	al = m.G1
	if al != 0 {
		goto s
	}
	if uint32(d) < uint32(f+b) {
		goto t
	}
	y = f
u:
	if 0 < f {
		l = y
		goto a
	}
	if f <= -2 {
		l = d - b
		goto a
	}
	z = base.B2i32(uint32(b) < uint32(d))
v:
	l = z
a:
	am = m.G1
	if am != 0 {
		goto w
	}
	A = l + b
x:
	B = A
y:
	an = m.G1
	if an == 0 {
		goto z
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
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = L
	j = Q
	h = N
	d = O
	t = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	n = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c+56)))
	k = Z
	goto h
i:
	m.StepsLeft = e - 1
	ab = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, h, d, c)
	a = m.M
	e = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = j
		D = h
		E = k
		F = 0
		goto b
	}
	b = ab
	goto j
k:
	o = h
	goto l
m:
	if o != 0 {
		B = b
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = v
	q = base.B2i32(v != af)
	goto n
o:
	if uint32(b) < uint32(d) {
		goto A
	}
	w = 0
B:
	if q == 0 {
		l = w
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ah
	goto p
A:
	w = p
	goto B
q:
	m.StepsLeft = e - 1
	aj = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, d, c)
	a = m.M
	e = m.StepsLeft
	x = 1
	ak = m.G1
	if ak == x {
		C = b
		D = r
		E = q
		F = x
		goto b
	}
	f = aj
	goto r
s:
	z = f
	goto v
t:
	y = d - b
	goto u
w:
	A = b
	goto x
z:
	m.StepsLeft = e
	return B
}
func Fn7197(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, T, U, V, W, X, g, Y, Z, aa, ab, h, f, z, n, ac int32
	var ad, ae, af, ag, ah, ai, o, aj, ak, A, b, al, B, am, an, p int32
	var ao, C, q, D, ap, aq, E, r, i, ar, s, as, at, au, av, aw int32
	var d, ax, ay, az, aA, aB, aC, t, u, v, j, F, G, aD, aE, aF int32
	var aG, aH, aI, aJ, H, aK, aL, w, I, x, y, aM, J, aN, aO, K int32
	var aP, aQ, aR, aS, aT, aU, aV, e, aW, aX, aY, L, N, aZ, O, a0 int32
	var P, Q, R, S, a1, a2, a3, a4, a5, a6, k, a7, a8, a9 int32
	l = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	h = l0
	f = l1
	z = l
	n = l
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	o = l
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	b = z
h:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(o == B) != 0 {
		goto i
	}
	p = n
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	r = h
	i = f
l:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
	O = i
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = Y
	f = ab
	z = Z
	n = aa
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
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
	o = ai
	goto f
g:
	ak = m.G0
	A = ak - 96
	m.G0 = A
	b = A
	goto h
i:
	m.StepsLeft = c - 1
	am = Fn7194(m, f)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		P = h
		Q = f
		R = n
		S = 0
		goto a
	}
	p = am
	goto j
k:
	C = b + 4
	q = 0
	base.MemoryFill(m, C, q, int32(72))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -9223372036854775800
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 30
	D = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+540)))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	E = b + 76
	r = E
	i = E
	goto l
m:
	s = 0
	as = m.G1
	if as == 2 {
		goto p
	}
	t = 3996
	u = r
	v = 3997
	j = i
	F = s
	G = s
q:
	aD = m.G1
	if aD == 2 {
		goto r
	}
	H = s
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	x = F
	y = G
u:
	aM = m.G1
	J = 0
	if base.B2i32(aM == J)|base.B2i32(H == J) != 0 {
		goto v
	}
	K = j
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = 1
	aZ = m.G1
	if aZ == N {
		P = r
		Q = i
		R = p
		S = N
		goto a
	}
	O = L
	goto n
p:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = ax
	u = ay
	v = az
	j = aA
	F = aC
	G = aB
	goto q
y:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	L = 0
	goto b
r:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	H = aJ
	goto s
t:
	aL = m.G0
	w = aL - 16
	m.G0 = w
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	x = I
	y = w
	goto u
v:
	m.StepsLeft = c - 1
	aN = Fn4142(m, x, t, u, v, j)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto y
	}
	K = aN
	goto w
x:
	m.G0 = y + 16
	L = K
	goto b
o:
	m.G0 = b + 96
	m.StepsLeft = c
	return O
}
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, F, G, H, I, J, e, K, L, N, O, P, c, n, o, f int32
	var r, Q, R, S, T, U, V, W, p, X, d, Y, Z, s, t, u int32
	var i, j, aa, q, v, ab, w, ac, ad, ae, x, af, y, z, A, k int32
	var l, ag, B, ah, ai, C, D, E, aj, ak, al, am, an, ao, g, ap int32
	var aq, ar int32
	h = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	n = l1
	o = l2
	f = h
	r = h
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	p = h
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
	u = h
	i = f
	j = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(p == w) != 0 {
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
	k = i
	l = j
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 20
	J = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = K
	n = L
	o = N
	f = P
	r = O
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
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
	p = W
	goto f
g:
	d = r
	goto h
i:
	if d != 0 {
		k = f
		l = d
		goto a
	}
	if c&3 != 0 {
		k = f
		l = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		k = f
		l = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = s & -2
	u = t
	i = s
	j = t
	goto j
k:
	q = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18079628 {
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
	Fn4012(m, j, 18079628)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		C = i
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
	x = c + 20
	if i&1 != 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af
w:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z+236))) = n
	if o != 0 {
		goto x
	}
	A = 2
y:
	*(*int32)(unsafe.Add(a, uint32(z+260))) = A
	m.StepsLeft = b
	return c
v:
	y = x
	goto w
x:
	A = 0
	goto y
r:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16828101)
	a = m.M
	b = m.StepsLeft
	B = 1
	ah = m.G1
	if ah == B {
		C = k
		D = l
		E = B
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, j, L, N, O, P, c, q, e, x, Q int32
	var R, S, T, U, V, W, k, X, d, Y, Z, y, z, A, f, g int32
	var aa, r, B, ab, C, ac, ad, ae, D, af, E, l, ag, ah, F, ai int32
	var s, aj, h, n, o, ak, al, am, t, u, v, w, an, ao, ap, aq int32
	var ar, as, p, at, au, av int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	q = l1
	e = i
	x = i
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	k = i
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
	A = i
	f = e
	g = d
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	C = 0
	if base.B2i32(ab == C)|base.B2i32(k == C) != 0 {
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
	l = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	s = l
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	h = s
	n = f
	o = g
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	am = m.G1
	if am == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = L
	q = N
	e = P
	x = O
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = w
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	d = x
	goto h
i:
	if d != 0 {
		h = c
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		h = c
		n = e
		o = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		h = c
		n = e
		o = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	A = z
	f = y
	g = z
	goto j
k:
	r = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18079884 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if B != 0 {
		r = B
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, g, 18079884)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		t = c
		u = f
		v = g
		w = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = c + 20
	if f&1 != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	E = af
A:
	l = E
	goto r
z:
	E = D
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn7491(m, l, q)
	a = m.M
	b = m.StepsLeft
	F = 1
	ai = m.G1
	if ai == F {
		t = l
		u = f
		v = g
		w = F
		goto b
	}
	s = ah
	goto t
u:
	m.StepsLeft = b
	return base.B2i32(s != 0)
v:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16796388)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		t = h
		u = n
		v = o
		w = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, L, j, N, O, P, Q, c, q, e, x, R int32
	var S, T, U, V, W, X, k, Y, d, Z, aa, y, z, A, f, g int32
	var ab, r, B, ac, C, ad, ae, af, D, ag, E, l, ah, ai, F, aj int32
	var s, ak, G, h, n, o, al, am, an, t, u, v, w, ao, ap, aq int32
	var ar, as, at, p, au, av, aw int32
	i = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	q = l1
	e = i
	x = i
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = i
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
	A = i
	f = e
	g = d
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
l:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(k == C) != 0 {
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
	l = c
r:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	s = l
t:
	ak = m.G1
	if ak == 0 {
		goto u
	}
	h = s
	n = f
	o = g
a:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	an = m.G1
	if an == 0 {
		goto x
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
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = N
	q = O
	e = Q
	x = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 16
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
	k = X
	goto f
g:
	d = x
	goto h
i:
	if d != 0 {
		h = c
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		h = c
		n = e
		o = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		h = c
		n = e
		o = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	z = y & -2
	A = z
	f = y
	g = z
	goto j
k:
	r = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18079884 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if B != 0 {
		r = B
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4012(m, g, 18079884)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		t = c
		u = f
		v = g
		w = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	D = c + 20
	if f&1 != 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ag
A:
	l = E
	goto r
z:
	E = D
	goto A
s:
	m.StepsLeft = b - 1
	ai = Fn7491(m, l, q)
	a = m.M
	b = m.StepsLeft
	F = 1
	aj = m.G1
	if aj == F {
		t = l
		u = f
		v = g
		w = F
		goto b
	}
	s = ai
	goto t
u:
	if s != 0 {
		goto B
	}
	G = 0
C:
	m.StepsLeft = b
	return G
B:
	G = 6
	goto C
v:
	m.StepsLeft = b - 1
	Fn4013(m, h, 16796388)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		t = h
		u = n
		v = o
		w = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7345(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, l, at, K, au, av int32
	var aw, ax, ay, L, az, aA, n, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, o, aK, P, u, aL, aM, e, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18079884 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18079884)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	n = l
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	o = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn3245(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	e = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16796388)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, V, W, X, Y, Z, q, aa, ab, ac, c, e, f, ad, ae, af int32
	var ag, ah, ai, aj, j, ak, r, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, t, J, k, at, K, au, av int32
	var aw, ax, ay, L, az, aA, l, N, aB, aC, aD, aE, aF, aG, aH, O int32
	var aI, aJ, n, aK, P, u, aL, aM, d, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, T, U, aY, v, aZ, i, o, p, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	B = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	e = l2
	f = B
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	j = B
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	r = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = r
	g = e
	h = f
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(j == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	k = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	v = k
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	i = v
	o = g
	p = h
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = aa
	e = ab
	f = ac
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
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
	j = aj
	goto g
h:
	r = l1
	goto i
j:
	if r != 0 {
		i = c
		o = e
		p = f
		goto a
	}
	if c&3 != 0 {
		i = c
		o = e
		p = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		o = e
		p = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	g = D
	h = C
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18079884 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, g, 18079884)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if h&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	t = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if uint32(t) <= 1073741823 {
		goto C
	}
	k = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	au = m.G1
	if au == 2 {
		goto D
	}
	l = k
	N = K
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	O = K
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	n = N
I:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	d = n
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aY = m.G1
	if aY == U {
		w = k
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = az
	N = aA
	goto E
M:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	T = 0
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = aH
	goto G
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aJ
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aL = Fn3245(m, n, u, u)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == u {
		goto M
	}
	d = aL
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&16384 != 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = l
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = R
	T = d
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q&-16744449 | 32768
	R = l
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16796388)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = i
		x = o
		y = p
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, at, au, av, aw, ax, g, ay, az, aA, aB, aC, e, c, O, P int32
	var Q, aD, aE, aF, aG, aH, aI, aJ, B, aK, aL, R, S, T, aM, C int32
	var l, n, aN, aO, aP, o, p, aQ, U, q, aR, aS, aT, aU, aV, h int32
	var aW, aX, aY, aZ, a0, f, d, V, W, X, a1, a2, a3, a4, a5, a6 int32
	var a7, D, a8, a9, Y, Z, aa, ba, E, r, s, bb, bc, bd, t, u int32
	var be, ab, bf, bg, F, bh, bi, ac, v, G, ad, bj, bk, H, w, bl int32
	var x, bm, bn, ae, I, bo, af, ag, ah, ai, aj, bp, bq, br, bs, bt int32
	var bu, i, bv, bw, bx, ak, by, J, bz, bA, al, y, K, am, bB, bC int32
	var L, z, bD, A, bE, bF, an, N, bG, ao, ap, aq, ar, as, bH, bI int32
	var bJ, bK, bL, bM, j, bN, bO, bP int32
	k = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	e = l0
	c = l1
	O = k
	P = k
	Q = k
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	B = k
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	C = O
	l = P
	n = Q
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	o = C
	p = l
m:
	aQ = m.G1
	U = 0
	if base.B2i32(aQ == U)|base.B2i32(B == U) != 0 {
		goto n
	}
	J = e
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	al = o
q:
	y = J
	K = al
	am = p
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	L = c
	z = K
t:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(B == 1) != 0 {
		goto u
	}
	an = z
v:
	N = an
a:
	bG = m.G1
	if bG == 0 {
		goto w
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
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = ay
	c = aC
	O = az
	P = aA
	Q = aB
	goto g
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = as
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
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
	B = aJ
	goto i
j:
	aL = m.G0
	R = aL - 16
	m.G0 = R
	S = 18
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+S))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+S))))
	C = T
	l = base.B2i32(T == aM)
	n = R
	goto k
l:
	if l != 0 {
		y = e
		K = C
		am = l
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, _consts[65]))
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = 0
	p = aO + aP&524287*20
	goto m
n:
	q = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	f = e
	d = p
	V = q
	W = q
	X = q
y:
	a1 = m.G1
	if a1 == 2 {
		goto z
	}
	D = q
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	E = V
	r = W
	s = X
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	t = E
	u = r
E:
	be = m.G1
	ab = 0
	if base.B2i32(be == ab)|base.B2i32(D == ab) != 0 {
		goto F
	}
	F = f
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	ac = t
I:
	v = F
	G = ac
	ad = u
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	H = d
	w = G
L:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(D == 1) != 0 {
		goto M
	}
	ae = w
N:
	I = ae
c:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		ao = e
		ap = c
		aq = o
		ar = p
		as = 0
		goto b
	}
	J = ak
	goto o
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aW
	d = a0
	V = aX
	W = aY
	X = aZ
	goto y
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 20
	ak = 0
	goto d
z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	D = a7
	goto A
B:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	Z = 18
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+Z))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f+Z))))
	E = aa
	r = base.B2i32(aa == ba)
	s = Y
	goto C
D:
	if r != 0 {
		v = f
		G = E
		ad = r
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, _consts[65]))
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = 0
	u = bc + bd&524287*20
	goto E
F:
	m.StepsLeft = b - 1
	bf = Fn7403(m, f, u)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		af = f
		ag = d
		ah = t
		ai = u
		aj = 0
		goto e
	}
	F = bf
	goto G
H:
	if F == 0 {
		I = t
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	ac = bi
	goto I
K:
	if G&255 == 1 {
		bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
		H = bk
		w = s + 15
		goto L
	}
	I = v
	goto c
M:
	x = 1
	m.StepsLeft = b - 1
	bm = Fn7394(m, v, H, x, w, x)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == x {
		af = v
		ag = H
		ah = w
		ai = ad
		aj = x
		goto e
	}
	ae = bm
	goto N
O:
	m.G0 = s + 16
	ak = I
	goto d
p:
	if J == 0 {
		N = o
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	al = bA
	goto q
s:
	if K&255 == 1 {
		bC = *(*int32)(unsafe.Add(a, uint32(c+4)))
		L = bC
		z = n + 15
		goto t
	}
	N = y
	goto a
u:
	A = 1
	m.StepsLeft = b - 1
	bE = Fn7394(m, y, L, A, z, A)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == A {
		ao = y
		ap = L
		aq = z
		ar = am
		as = A
		goto b
	}
	an = bE
	goto v
w:
	m.G0 = n + 16
	m.StepsLeft = b
	return N
}
func Fn7467(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, C, D, E, F, G, h, H, I, J, K, L, c, q, r, s int32
	var t, N, O, P, Q, R, S, T, n, U, V, i, W, k, u, v int32
	var w, x, o, d, e, p, X, y, Y, Z, l, aa, ab, z, ac, f int32
	var ad, ae, af, A, B, ag, ah, ai, aj, ak, al, j, am, an, ao int32
	var ap, aq, ar, as int64
	g = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	q = g
	r = g
	s = g
	t = g
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = g
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	o = q
	d = r
	e = s
	p = t
h:
	X = m.G1
	y = 0
	if base.B2i32(X == y)|base.B2i32(n == y) != 0 {
		goto i
	}
	l = p
j:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(n == 1) != 0 {
		goto k
	}
	f = o
l:
	ad = m.G1
	if ad == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = H
	q = L
	r = I
	s = J
	t = K
	goto d
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	n = T
	goto f
g:
	V = m.G0
	i = V - 32
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = W
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aq
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = int32(12) << (uint(k) % 32)
	if 5 <= uint32(k) {
		goto n
	}
	w = k
	x = 0
o:
	o = w
	d = i
	e = int32(int64(x) + int64(u))
	p = u
	goto h
n:
	v = *(*int32)(unsafe.Add(a, uint32(k<<3)+uint32(_consts[66])))
	w = v
	x = v << 2
	goto o
i:
	m.StepsLeft = b - 1
	Y = Fn4585(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = p
		B = 0
		goto a
	}
	l = Y
	goto j
k:
	m.StepsLeft = b - 1
	ab = Fn4585(m, 24)
	a = m.M
	b = m.StepsLeft
	z = 1
	ac = m.G1
	if ac == z {
		A = l
		B = z
		goto a
	}
	f = ab
	goto l
m:
	if e == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+20)))
	base.MemoryCopy(m, l, ae, e)
b:
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	ar = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	m.G0 = d + 32
	m.StepsLeft = b
	return f
}
func Fn7630(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, c, o, w, x int32
	var p, ak, al, am, an, ao, ap, aq, q, ar, y, h, d, as, z, at int32
	var A, au, B, i, j, r, av, C, D, s, k, aw, E, t, ax, F int32
	var ay, az, l, aA, G, H, aB, aC, u, I, aD, J, K, L, N, v int32
	var aE, aF, n, O, P, Q, R, aG, aH, S, aI, T, aJ, U, V, W int32
	var X, Y, Z, aK, aL, aM, aN, aO, aP, g, aQ, aR, aS int32
	e = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	c = l0
	o = e
	w = e
	x = e
	p = e
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	q = e
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	h = w
	d = x
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	B = e
	i = o
	j = h
	r = p
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	s = d
	k = r
l:
	aw = m.G1
	if k != 0 {
		goto m
	}
	E = 1
n:
	t = 0
	ax = m.G1
	if base.B2i32(ax == t)|base.B2i32(q == t) != 0 {
		goto o
	}
	F = t
p:
	if F != 0 {
		goto q
	}
	l = s
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	J = c
	K = k
t:
	L = J
	N = l
	v = K
u:
	aE = m.G1
	if aE == 0 {
		goto v
	}
	n = L
	O = i
	P = j
	Q = N
	R = v
w:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	T = n
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = af
	o = aj
	w = ag
	x = ah
	p = ai
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Z
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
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
	q = aq
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.B2i32(y&65536 == 0)
	d = y
	goto h
i:
	if h != 0 {
		n = c
		O = o
		P = h
		Q = d
		R = p
		goto w
	}
	z = c + 16
	if d&8192 != 0 {
		goto A
	}
	A = z
B:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	B = base.B2i32(uint32(d&532676608) < 12582912)
	i = au
	j = A
	r = 1
	goto j
A:
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	A = at
	goto B
k:
	if B != 0 {
		L = c
		N = d
		v = r
		goto u
	}
	C = 127
	D = int32(uint32(d)>>22) & C
	s = D
	k = base.B2i32(D != C)
	goto l
m:
	E = aw
	goto n
o:
	F = E
	goto p
q:
	m.StepsLeft = b - 1
	ay = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		U = c
		V = i
		W = j
		X = s
		Y = k
		Z = 0
		goto a
	}
	l = ay
	goto r
s:
	G = 0
	if l < G {
		u = G
		goto b
	}
	H = l & 16777215
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	if aB <= H {
		u = 0
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[68])))
	u = aC
b:
	I = u + 12
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = I
	K = aD
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(v+(i+j))))
	m.StepsLeft = b
	return aF
x:
	m.StepsLeft = b - 1
	aH = Fn7522(m, n)
	a = m.M
	b = m.StepsLeft
	S = 1
	aI = m.G1
	if aI == S {
		U = n
		V = O
		W = P
		X = Q
		Y = R
		Z = S
		goto a
	}
	T = aH
	goto y
z:
	m.StepsLeft = b
	return T
}
func Fn7638(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, J, K, L, N, e, O, P, Q, R, S, c, u, v, w int32
	var x, T, U, V, W, X, Y, Z, f, aa, y, z, ab, A, ac, ad int32
	var B, C, g, q, r, s, D, ae, k, af, ag, ah, l, ai, E, F int32
	var aj, ak, t, h, al, am, G, an, i, ao, ap, aq, ar, as, H, at int32
	var n, o, p, au, av, aw, ax, ay, az, j, aA, aB, aC int32
	d = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	u = d
	v = d
	w = d
	x = d
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	f = d
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	y = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&8192 != 0 {
		goto h
	}
	A = y
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = *(*int32)(unsafe.Add(a, _consts[63]))
	B = 127
	C = int32(uint32(z)>>22) & B
	g = A
	q = C
	r = ac
	s = ad
	D = base.B2i32(C != B)
j:
	ae = m.G1
	k = 0
	af = m.G1
	if base.B2i32(D&base.B2i32(ae == k) == k)&(base.B2i32(af == k)|base.B2i32(f == k)) != 0 {
		goto k
	}
	l = q
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	h = l
n:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	i = g
p:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(f == 2) != 0 {
		goto q
	}
r:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 3) != 0 {
		goto s
	}
	H = c
t:
	at = m.G1
	if at == 0 {
		goto u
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
	c = O
	u = P
	v = Q
	w = S
	x = R
	goto d
a:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 4
	az = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 20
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
	f = Z
	goto f
g:
	g = u
	q = v
	r = w
	s = x
	D = d
	goto j
h:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	A = ab
	goto i
k:
	m.StepsLeft = b - 1
	ag = Fn3561(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		n = g
		o = q
		p = 0
		goto a
	}
	l = ag
	goto l
m:
	E = 0
	if l < E {
		t = E
		goto b
	}
	F = l & 16777215
	aj = *(*int32)(unsafe.Add(a, _consts[67]))
	if aj <= F {
		t = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F<<4)+uint32(_consts[68])))
	t = ak
b:
	h = t
	goto n
o:
	m.StepsLeft = b - 1
	am = Fn7520(m, s, g, r, h)
	a = m.M
	b = m.StepsLeft
	G = 1
	an = m.G1
	if an == G {
		n = g
		o = h
		p = G
		goto a
	}
	i = am
	goto p
q:
	m.StepsLeft = b - 1
	Fn7601(m, i, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		n = i
		o = h
		p = 2
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	ar = Fn7639(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		n = i
		o = h
		p = 3
		goto a
	}
	H = ar
	goto t
u:
	m.StepsLeft = b
	return H
}
func Fn7670(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aE, aF, aG, aH, aI, A, aJ, aK, aL, c, ag, ah, aM, aN, aO int32
	var aP, aQ, aR, aS, n, aT, aU, ai, o, h, aV, p, aW, B, aX, aj int32
	var aY, C, D, aZ, ak, E, a0, a1, a2, a3, a4, f, a5, a6, a7, a8 int32
	var a9, ba, q, r, F, s, G, al, bb, i, bc, bd, be, bf, bg, bh int32
	var bi, H, bj, am, I, bk, bl, d, bm, bn, an, j, bo, J, K, ao int32
	var bp, L, ap, bq, aq, br, bs, ar, as, at, au, bt, bu, bv, bw, bx int32
	var by, g, bz, bA, bB, av, bC, t, bD, u, bE, N, bF, bG, bH, bI int32
	var bJ, O, bK, bL, bM, P, aw, Q, bN, bO, bP, bQ, bR, bS, bT, v int32
	var bU, bV, k, w, R, bW, ax, ay, bX, bY, l, bZ, x, b0, S, T int32
	var b1, az, b2, b3, e, b4, b5, b6, b7, b8, U, b9, V, W, X, ca int32
	var cb, cc, cd, ce, cf, Y, cg, ch, ci, aA, aB, cj, aC, y, Z, ck int32
	var aa, aD, cl, cm, ab, cn, co, cp, ac, ad, ae, cq, cr, cs, ct, cu int32
	var cv, af, cw, cx, cy int32
	z = 0
	aE = m.G1
	if aE == 2 {
		goto l
	}
	c = l0
	ag = z
	ah = z
m:
	aM = m.G1
	if aM == 2 {
		goto n
	}
	n = z
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	o = ag
	h = ah
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	p = o
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	D = p
u:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(n == ak) != 0 {
		goto v
	}
	t = D
w:
	bD = m.G1
	if base.B2i32(bD == 0)&base.B2i32(t == 2) != 0 {
		aa = c
		aD = t
		goto x
	}
	u = t
y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	aC = c
A:
	y = aC
	Z = u
d:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	aa = y
	aD = Z
x:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	ab = aa
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 12
	aI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = aJ
	ag = aL
	ah = aK
	goto m
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ae
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = h
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	m.StepsLeft = b
	return 0
n:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	n = aS
	goto o
p:
	aU = m.G0
	ai = aU - 16
	m.G0 = ai
	o = base.B2i32(c&255 == 14)
	h = ai
	goto q
r:
	if o != 0 {
		y = c
		Z = o
		goto d
	}
	p = base.B2i32(c == 0)
	goto s
t:
	if p != 0 {
		C = p
		goto b
	}
	B = c & 3
	if B != 0 {
		C = B
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 == 20 {
		y = c
		Z = B
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(aj&31 != 5)
	if aj&31 != 5 {
		C = aY
		goto b
	}
	u = c
	goto y
b:
	D = C
	goto u
v:
	E = 0
	a0 = m.G1
	if a0 == 2 {
		goto H
	}
	q = c
	r = 5
	F = 16860535
	s = 3377
	G = E
	al = E
I:
	bb = m.G1
	if bb != 0 {
		goto J
	}
	i = 2
K:
	bc = m.G1
	if bc == 2 {
		goto L
	}
	H = E
M:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)|base.B2i32(H == am) != 0 {
		goto N
	}
	d = G
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	L = r
	ap = i
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(H == 1) != 0 {
		goto R
	}
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		ac = c
		ad = D
		ae = 0
		goto a
	}
	t = av
	goto w
f:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = au
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = as
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	av = 0
	goto e
H:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 24
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = a5
	r = a6
	F = a7
	s = a8
	G = a9
	al = ba
	goto I
J:
	i = al
	goto K
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	H = bi
	goto M
N:
	I = 0
	m.StepsLeft = b - 1
	bk = Fn8755(m, q, s, I, I)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ar = r
		as = i
		at = G
		au = I
		goto f
	}
	d = bk
	goto O
P:
	switch d - 2 {
	case 0, 8:
		ao = i
		goto U
	default:
	}
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	J = i
	K = bn & 31
h:
	if K != r {
		goto V
	}
	ao = d
U:
	av = ao
	goto e
V:
	m.StepsLeft = b - 1
	bp = Fn7940(m, s)
	a = m.M
	b = m.StepsLeft
	L = bp
	ap = J
	goto Q
g:
	an = 1
	j = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(j) <= 5)&(int32(base.Ui32(int32(43))>>(uint(j)%32))&an) == 0 {
		J = j
		K = d&an | 20
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[69])))
	J = j
	K = bo
	goto h
R:
	m.StepsLeft = b - 1
	Fn4033(m, q, F, L, d)
	a = m.M
	b = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		ar = L
		as = ap
		at = d
		au = aq
		goto f
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	N = 0
	bF = m.G1
	if bF == 2 {
		goto W
	}
	P = u
	aw = N
	Q = N
X:
	bN = m.G1
	if bN == 2 {
		goto Y
	}
	v = N
Z:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	w = P
	R = aw
ab:
	bW = m.G1
	ax = 0
	if base.B2i32(bW == ax)|base.B2i32(v == ax) != 0 {
		goto ac
	}
	l = w
ad:
	bZ = m.G1
	if bZ != 0 {
		goto ae
	}
	x = base.B2i32(l&1 == 0)
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	T = l
ah:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(v == 1) != 0 {
		goto ai
	}
aj:
	b3 = m.G1
	if b3 == 0 {
		goto ak
	}
	e = T
al:
	b4 = m.G1
	if b4 == 0 {
		goto am
	}
an:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 2) != 0 {
		goto ao
	}
ap:
	b8 = m.G1
	if b8 == 0 {
		goto aq
	}
	U = e
i:
	b9 = m.G1
	if b9 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = 1
	cj = m.G1
	if cj == aB {
		ac = c
		ad = u
		ae = aB
		goto a
	}
	aC = aA
	goto A
W:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = bK
	aw = bM
	Q = bL
	goto X
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = X
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = W
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	aA = 0
	goto j
Y:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = bT
	goto Z
aa:
	bV = m.G0
	k = bV - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	w = k + 8 | 1
	R = k
	goto ab
ac:
	ay = 1
	m.StepsLeft = b - 1
	bX = Fn7506(m, 18690392, w, ay)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == ay {
		V = w
		W = Q
		X = 0
		goto c
	}
	l = bX
	goto ad
ae:
	x = Q
	goto af
ag:
	if x != 0 {
		e = l
		goto al
	}
	S = *(*int32)(unsafe.Add(a, uint32(l&-2)))
	if S&255 == 14 {
		U = S
		goto i
	}
	T = S
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	b2 = m.G1
	if b2 == az {
		V = T
		W = x
		X = az
		goto c
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if e == 0 {
		goto k
	}
	if e&2 != 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b5&31 == 20 {
		U = e
		goto i
	}
k:
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4006(m, 16846897, 0)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		V = e
		W = x
		X = 2
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.G0 = R + 16
	aA = U
	goto j
B:
	m.G0 = h + 16
	m.StepsLeft = b
	return y
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	cm = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = cm
	goto D
E:
	m.StepsLeft = b - 1
	Fn3986(m, ab, 16860478, h)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ac = ab
		ad = aD
		ae = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7679(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, ai, aj, ak, al, am, q, an, ao, ap, g, E, F, aq, ar, as int32
	var at, au, av, aw, G, ax, ay, r, H, s, t, az, I, u, aA, aB int32
	var aC, aD, aE, e, aF, aG, aH, aI, aJ, aK, v, h, i, j, J, K int32
	var aL, aM, aN, aO, aP, aQ, aR, w, aS, aT, x, L, aU, aV, aW, k int32
	var l, y, aX, N, O, aY, aZ, d, a0, a1, P, n, o, z, a2, Q int32
	var R, S, a3, T, U, V, W, a4, X, a5, a6, Y, Z, aa, ab, a7 int32
	var a8, a9, ba, bb, bc, f, bd, be, bf, ac, bg, b, bh, ad, A, B int32
	var ae, bi, C, af, bj, bk, ag, ah, bl, bm, bn, bo, bp, bq, br, D int32
	var bs, bt, bu int32
	p = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	g = l0
	E = p
	F = p
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	G = p
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	s = E
	t = F
j:
	az = m.G1
	I = 0
	if base.B2i32(az == I)|base.B2i32(G == I) != 0 {
		goto k
	}
	b = g
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = an
	E = ao
	F = ap
	goto f
n:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = c
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	G = aw
	goto h
i:
	ay = m.G0
	r = ay - 16
	m.G0 = r
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	s = H
	t = r
	goto j
k:
	u = 0
	aA = m.G1
	if aA == 2 {
		goto o
	}
	v = s
	h = g
	i = 5
	j = 24
	J = u
	K = u
p:
	aL = m.G1
	if aL == 2 {
		goto q
	}
	w = u
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	k = v
	l = J
	y = K
t:
	aX = m.G1
	N = 0
	if base.B2i32(aX == N)|base.B2i32(w == N) != 0 {
		goto u
	}
	d = k
v:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if d&3 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n&31 != 26 {
		goto b
	}
	if n&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n & -131078
	R = n
	S = P
x:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	T = R
	U = S
	V = base.B2i32(a3&64 == 0)
y:
	if V != 0 {
		goto z
	}
	W = 1
A:
	if W != 0 {
		goto B
	}
C:
	a6 = m.G1
	if a6 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		goto n
	}
	b = ac
	goto l
o:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = aF
	h = aK
	i = aG
	j = aH
	J = aI
	K = aJ
	goto p
d:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ab
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	ac = 0
	goto c
q:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto r
s:
	aT = m.G0
	x = aT - 16
	m.G0 = x
	L = 12
	aU = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+L)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	k = aW
	l = x
	y = x + L
	goto t
u:
	O = 1
	m.StepsLeft = c - 1
	aY = Fn4453(m, k, h, i, O, j, y)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == O {
		Y = k
		Z = i
		aa = j
		ab = 0
		goto d
	}
	d = aY
	goto v
w:
	T = i
	U = j
	V = h
	goto y
b:
	o = int32(uint32(P-12) >> 2)
	z = 127
	a2 = base.B2i32(uint32(o) < uint32(z))
	if uint32(o) < uint32(z) {
		goto E
	}
	Q = z
F:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = Q<<19 | 1610612736
	R = a2
	S = o
	goto x
E:
	Q = o
	goto F
z:
	W = a0
	goto A
B:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(w == 1) != 0 {
		goto G
	}
H:
	goto C
G:
	m.StepsLeft = c - 1
	Fn4454(m, d)
	a = m.M
	c = m.StepsLeft
	X = 1
	a5 = m.G1
	if a5 == X {
		Y = d
		Z = T
		aa = U
		ab = X
		goto d
	}
	goto H
D:
	m.G0 = l + 16
	ac = d
	goto c
m:
	ad = b + 16
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if b == A {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B&31 != 26 {
		goto a
	}
	if B&127002 == 53274 {
		goto a
	}
	if B&131072 != 0 {
		goto I
	}
	ae = 1610612736
J:
	C = ae
K:
	af = 66584576
	if C&af != af {
		goto L
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+16))))
	ag = bk
M:
	ah = ag - 16
	if ah != 0 {
		goto N
	}
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl&-3145729 | 1048576
	m.G0 = t + 16
	m.StepsLeft = c
	return b
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b+8)))
	C = bi
	goto K
I:
	ae = 1879048193
	goto J
L:
	ag = int32(uint32(C)>>17)&508 + 12
	goto M
N:
	base.MemoryFill(m, ad, int32(0), ah)
	goto O
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, F, G, H, I, J, i, K, L, N, O, d, j, f, v, P int32
	var Q, R, S, T, U, V, g, W, k, X, Y, l, Z, w, aa, ab int32
	var c, ac, ad, h, e, ae, x, af, ag, y, ah, z, ai, A, aj, ak int32
	var n, al, am, an, B, ao, t, C, D, ap, E, aq, ar, o, p, q int32
	var r, as, at, au, av, aw, ax, s, ay, az, aA int32
	u = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	d = l0
	j = l1
	f = l2
	v = u
c:
	P = m.G1
	if P == 2 {
		goto d
	}
	g = u
e:
	W = m.G1
	if W != 0 {
		goto f
	}
	k = base.B2i32(uint32(d-3) <= 4294967293)
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	l = k
i:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(g == w) != 0 {
		goto j
	}
	c = f
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	h = d
	e = l
m:
	ae = m.G1
	if h != 0 {
		goto n
	}
	x = 1
o:
	if x != 0 {
		goto p
	}
	A = h
q:
	aj = m.G1
	if aj == 0 {
		goto r
	}
	n = A
s:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	B = n
u:
	ao = m.G1
	if ao == 0 {
		goto v
	}
	t = B
	C = c
	D = e
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(g == 3) != 0 {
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
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 16
	J = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = K
	j = O
	f = L
	v = N
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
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
	g = V
	goto e
f:
	k = v
	goto g
h:
	if k != 0 {
		t = d
		C = f
		D = k
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, _consts[63]))
	l = Y
	goto i
j:
	m.StepsLeft = b - 1
	aa = Fn7550(m, l, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		o = d
		p = f
		q = l
		r = 0
		goto a
	}
	c = aa
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	h = base.B2i32(d != 1)
	e = ad
	goto m
n:
	x = ae
	goto o
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	z = h
B:
	ai = m.G1
	if ai == 0 {
		goto C
	}
	A = z
	goto q
A:
	m.StepsLeft = b - 1
	ag = Fn7844(m, c, e)
	a = m.M
	b = m.StepsLeft
	y = 1
	ah = m.G1
	if ah == y {
		o = h
		p = c
		q = e
		r = y
		goto a
	}
	z = ag
	goto B
C:
	m.StepsLeft = b
	return c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = ak
	goto s
t:
	m.StepsLeft = b - 1
	am = Fn7845(m, c, e, n, 0)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		o = n
		p = c
		q = e
		r = 2
		goto a
	}
	B = am
	goto u
v:
	m.StepsLeft = b
	return c
x:
	E = 1
	m.StepsLeft = b - 1
	Fn8594(m, t, E, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == E {
		o = t
		p = C
		q = D
		r = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, N, O, P, Q, r, R, S, T, c, y, z, U, V, W int32
	var X, Y, Z, aa, f, ab, o, s, ac, h, A, ad, i, t, ae, B int32
	var af, ag, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, C int32
	var at, D, au, u, av, E, F, aw, ax, ay, az, aA, aB, aC, G, aD int32
	var aE, aF, aG, aH, v, aI, g, aJ, H, aK, aL, I, aM, p, aN, aO int32
	var aP, j, aQ, aR, aS, w, aT, aU, aV, J, aW, K, e, aX, k, l int32
	var n, aY, aZ, a0, a1, a2, a3, x, a4, a5, a6 int32
	q = 0
	L = m.G1
	if L == 2 {
		goto e
	}
	c = l0
	y = q
	z = q
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	f = q
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	o = y
	s = z
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	i = o
	t = s
l:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(f == B) != 0 {
		goto m
	}
	g = t
n:
	aJ = m.G1
	if g != 0 {
		goto o
	}
	H = 1
p:
	if H == 0 {
		e = i
		goto a
	}
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	p = i
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	j = p
t:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 3) != 0 {
		goto u
	}
	w = g
v:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 4) != 0 {
		goto w
	}
	J = c
x:
	aW = m.G1
	if aW != 0 {
		goto y
	}
	K = base.B2i32(J <= 0)
z:
	e = K
a:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = R
	y = T
	z = S
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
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
	f = aa
	goto h
i:
	o = 1
	s = base.B2i32(c == 2)
	goto j
k:
	if s != 0 {
		e = o
		goto a
	}
	if c&1 != 0 {
		e = o
		goto a
	}
	h = 0
	if c == h {
		e = h
		goto a
	}
	if c&2 != 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(A&31 != 10)
	if A&31 != 10 {
		e = h
		goto a
	}
	i = h
	t = ad
	goto l
m:
	af = m.G1
	if af == 2 {
		goto B
	}
	d = c
C:
	am = m.G1
	if am == 2 {
		goto D
	}
	C = 0
E:
	at = m.G1
	if at == 0 {
		goto F
	}
	u = d
G:
	av = m.G1
	E = 0
	if base.B2i32(av == E)|base.B2i32(C == E) != 0 {
		goto H
	}
I:
	ax = m.G1
	if ax == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G1
	if aI == 1 {
		k = i
		l = t
		n = 0
		goto b
	}
	g = v
	goto n
B:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = al
	goto C
K:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = F
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + G
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + G
	v = 0
	goto c
D:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = as
	goto E
F:
	if d&1 != 0 {
		goto L
	}
	if d == 0 {
		goto d
	}
	if d&2 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 10 {
		goto d
	}
	v = base.B2i32(D&8192 == 0)
	goto c
L:
	v = int32(uint32(d) >> 31)
	goto c
d:
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	u = au
	goto G
H:
	F = 0
	m.StepsLeft = b - 1
	Fn3986(m, u, 16829538, F)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto K
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = aJ
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn3281(m, -1)
	a = m.M
	b = m.StepsLeft
	I = 1
	aM = m.G1
	if aM == I {
		k = i
		l = g
		n = I
		goto b
	}
	p = aL
	goto r
s:
	m.StepsLeft = b - 1
	aO = Fn5947(m, c, p)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		k = p
		l = g
		n = 2
		goto b
	}
	j = aO
	goto t
u:
	m.StepsLeft = b - 1
	aR = Fn3281(m, -1)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		k = j
		l = g
		n = 3
		goto b
	}
	w = aR
	goto v
w:
	m.StepsLeft = b - 1
	aU = Fn3256(m, j, c, w)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		k = j
		l = w
		n = 4
		goto b
	}
	J = aU
	goto x
y:
	K = j
	goto z
A:
	m.StepsLeft = b
	return e
}
func Fn7867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, al, am, an, ao, g, ap, aq, ar, as, at, c, D, t, E int32
	var u, au, av, aw, ax, ay, az, aA, v, aB, aC, F, G, h, l, aD int32
	var H, w, aE, I, J, n, e, aF, K, L, aG, aH, aI, aJ, aK, aL int32
	var aM, d, aN, aO, aP, aQ, aR, aS, aT, x, aU, N, aV, O, aW, o int32
	var aX, p, aY, aZ, P, Q, R, q, a0, S, a1, a2, r, y, a3, T int32
	var a4, a5, i, a6, a7, z, a8, U, a9, ba, V, W, bb, bc, bd, be int32
	var bf, X, bg, bh, bi, bj, bk, Y, bl, j, bm, Z, bn, aa, ab, bo int32
	var A, B, C, bp, bq, ac, br, ad, s, bs, ae, bt, bu, af, bv, ag int32
	var ah, ai, aj, bw, bx, by, bz, bA, bB, k, bC, bD, bE int32
	f = 0
	ak = m.G1
	if ak == 2 {
		goto h
	}
	c = l0
	D = f
	t = f
	E = f
	u = f
i:
	au = m.G1
	if au == 2 {
		goto j
	}
	v = f
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	n = D
	e = E
m:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(v == K) != 0 {
		goto n
	}
	j = t
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	B = n
	C = u
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	s = j
s:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	af = s
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = ap
	D = aq
	t = at
	E = ar
	u = as
	goto i
d:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = b
	return 0
j:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	v = aA
	goto k
l:
	aC = m.G0
	F = aC - 16
	m.G0 = F
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	h = c + 4
a:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto y
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aD&8220 != 0 {
		goto z
	}
	I = l
A:
	J = I
B:
	n = J
	e = F
	goto m
e:
	switch c {
	case 0:
		h = 18723716
		goto a
	default:
	case 2:
		goto C
	case 6:
		goto D
	}
	if c&1 != 0 {
		goto E
	}
	G = 18725212
F:
	h = G
	goto a
D:
	h = 18723712
	goto a
C:
	h = 18723708
	goto a
E:
	G = 18723644
	goto F
y:
	J = 0
	goto B
z:
	H = l
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(H+20)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aE&8220 != 0 {
		H = w
		goto G
	}
	I = w
	goto A
n:
	L = 0
	aG = m.G1
	if aG == 2 {
		goto H
	}
	d = n
I:
	aN = m.G1
	if aN == 2 {
		goto J
	}
	x = L
K:
	aU = m.G1
	if aU != 0 {
		goto L
	}
	N = base.B2i32(d == 0)
M:
	aV = m.G1
	if aV == 0 {
		goto N
	}
O:
	a3 = m.G1
	T = 0
	if base.B2i32(a3 == T)|base.B2i32(x == T) != 0 {
		goto P
	}
Q:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	i = d
b:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	z = i
T:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(x == 1) != 0 {
		goto U
	}
V:
	ba = m.G1
	if ba == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = m.G1
	if bl == 1 {
		ag = n
		ah = t
		ai = u
		aj = 0
		goto d
	}
	j = Y
	goto o
H:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	d = aM
	goto I
g:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = W
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + X
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = V
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + X
	Y = 0
	goto f
J:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	x = aT
	goto K
L:
	N = L
	goto M
N:
	if N != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O&31 != 2 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+94))))
	if aW&32 == 0 {
		goto X
	}
	P = d
	Q = O
Y:
	if Q&65536 != 0 {
		goto Z
	}
	R = 96
aa:
	q = *(*int32)(unsafe.Add(a, uint32(R+P)))
	a0 = base.B2i32(q == 2)
	if q == 2 {
		i = a0
		goto b
	}
	S = q + 20
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if a1&1 == 0 {
		goto ab
	}
	r = S
ac:
	if r == 0 {
		i = r
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if y == 2 {
		i = y
		goto b
	}
	Y = y
	goto f
c:
	goto O
X:
	o = d
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if aX&8223 != 8194 {
		i = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn6049(m, o)
	a = m.M
	b = m.StepsLeft
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+94))))
	if aY&32 == 0 {
		o = p
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	P = p
	Q = aZ
	goto Y
Z:
	R = 104
	goto aa
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	r = a2
	goto ac
P:
	m.StepsLeft = b - 1
	Fn3989(m, d, 2)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		V = d
		W = 0
		goto g
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	z = a7
	goto T
U:
	m.StepsLeft = b - 1
	Fn3986(m, z, 16797055, 0)
	a = m.M
	b = m.StepsLeft
	U = 1
	a9 = m.G1
	if a9 == U {
		V = z
		W = U
		goto g
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&1040384 != 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = bn
af:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab&8192 != 0 {
		goto ag
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	A = bo
ah:
	B = A
	C = base.B2i32(aa == A)
	goto q
ae:
	aa = int32(uint32(Z)>>13) & 127
	goto af
ag:
	A = int32(uint32(ab)>>15) & 127
	goto ah
r:
	if C != 0 {
		af = j
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&1040384 != 0 {
		goto ai
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = br
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	s = bq
	goto s
ai:
	ad = int32(uint32(ac)>>13) & 127
	goto aj
t:
	m.StepsLeft = b - 1
	Fn3986(m, s, 16963825, e)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bt = m.G1
	if bt == ae {
		ag = B
		ah = s
		ai = C
		aj = ae
		goto d
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = e + 16
	m.StepsLeft = b
	return af
}
func Fn8078(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, ag, ah, ai, aj, d, ak, al, j, B, am, an, ao, ap, aq int32
	var ar, as, p, at, au, c, C, D, av, q, e, aw, E, ax, ay, az int32
	var aA, F, aB, aC, G, aD, aE, aF, aG, aH, aI, f, aJ, aK, aL int32
	var r, aM, aN, aO, H, s, I, t, k, J, g, K, u, L, N, O int64
	var P, v, l, Q, h, R, w, S, T, U, V, aP, aQ, i, n, aR int64
	var o, x, W, X, y, Y, aS, Z, aT, aa, z, ab, ac, ad, ae int64
	_ = aA
	A = 0
	r = 0
	af = m.G1
	if af == 2 {
		goto b
	}
	j = l0
	B = A
	H = r
	s = r
	I = r
c:
	am = m.G1
	if am == 2 {
		goto d
	}
	p = A
e:
	at = m.G1
	if at == 0 {
		goto f
	}
	q = j
	e = B
	i = H
	n = I
g:
	aw = m.G1
	E = 0
	if base.B2i32(aw == E)|base.B2i32(p == E) != 0 {
		goto h
	}
	o = s
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	z = i
	ab = n
k:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 32
	aj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	j = ak
	B = al
	H = aM
	s = aO
	I = aN
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = G
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ad
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 32
	m.StepsLeft = b
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto e
f:
	au = m.G0
	c = au - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	D = c + 16
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 0
	J = 1000000000
	g = 32
	K = int64(uint64(t) >> (uint(g) % 64))
	u = 4294967295
	L = t & u
	N = J * L
	O = int64(uint64(N)>>(uint(g)%64)) + J*K
	P = L*k + O&u
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = t*k + k + k*K + int64(uint64(O)>>(uint(g)%64)) + int64(uint64(P)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(D))) = N&u | P<<(uint(g)%64)
	v = *(*int64)(unsafe.Add(a, uint32(j)+8))
	l = 0
	Q = 1000
	h = 32
	R = int64(uint64(v) >> (uint(h) % 64))
	w = 4294967295
	S = v & w
	T = Q * S
	U = int64(uint64(T)>>(uint(h)%64)) + Q*R
	V = S*l + U&w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v*l + l + l*R + int64(uint64(U)>>(uint(h)%64)) + int64(uint64(V)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = T&w | V<<(uint(h)%64)
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(C+28)))
	q = av
	e = c
	i = aQ
	n = aP
	goto g
h:
	m.StepsLeft = b - 1
	aR = Fn8046(m)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		ac = i
		ad = s
		ae = n
		G = 0
		goto a
	}
	o = aR
	goto i
j:
	x = i + n
	if uint64(x) < uint64(i) {
		goto p
	}
	W = x
q:
	X = o + W
	y = -1
	if uint64(X) < uint64(o) {
		goto r
	}
	Y = X
s:
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto t
	}
	Z = Y
u:
	aT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aT != 0 {
		goto v
	}
	aa = Z
w:
	z = aa
	ab = x
	goto k
p:
	W = -1
	goto q
r:
	Y = y
	goto s
t:
	Z = y
	goto u
v:
	aa = y
	goto w
l:
	m.StepsLeft = b - 1
	aA = Fn8079(m, q, z, 2)
	a = m.M
	b = m.StepsLeft
	F = 1
	aB = m.G1
	if aB == F {
		ac = z
		ad = o
		ae = ab
		G = F
		goto a
	}
	goto m
n:
	m.G0 = e + 48
	goto o
}
func Fn8080(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Z, aa, ab, ac, ad, l, ae, af, ag, c, C, D, ah, ai, aj int32
	var ak, al, am, an, n, ao, E, F, G, ap, H, o, d, aq, ar, as int32
	var I, J, at, au, p, av, K, q, aw, L, N, ax, ay, r, az, aA int32
	var aB, aC, aD, s, t, aE, f, aF, aG, aH, aI, aJ, g, aK, aL, aM int32
	var aN, h, O, P, u, aO, aP, aQ, aR, aS, aT, aU, v, aV, aW, Q int32
	var aX, i, e, aY, R, w, aZ, a0, x, a1, y, a2, a3, z, a4, A int32
	var a5, a6, a7, S, T, U, a8, a9, ba, bb, bc, bd, j, be, bf, bg int32
	var V, bh, W, X, Y, bi, bj, bk, bl, bm, bn, B, bo, bp, bq int32
	_ = a5
	k = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	c = l0
	C = k
	D = k
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	n = k
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	o = C
	d = D
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	q = o
m:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(n == L) != 0 {
		goto n
	}
	r = q
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	t = c
q:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 12
	ad = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = ae
	C = ag
	D = af
	goto g
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Y
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	m.StepsLeft = b
	return
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	n = an
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(c+28)))
	F = *(*int32)(unsafe.Add(a, uint32(E+180)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G&8192 != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F+12)))
	H = ap
t:
	o = H
	d = E
	goto k
s:
	H = int32(uint32(G)>>15) & 127
	goto t
l:
	if o == 0 {
		goto u
	}
	J = d + 160
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	au = at & 127
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(au)
	p = c + 16
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = av | 2
	K = p
v:
	q = K
	goto m
u:
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = *(*int32)(unsafe.Add(a, uint32(c+20)))
	I = ar & (as ^ -1)
	if I != 0 {
		K = I
		goto v
	}
	goto a
n:
	N = 1
	m.StepsLeft = b - 1
	ax = Fn8006(m, d, N)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == N {
		W = c
		X = q
		Y = 0
		goto b
	}
	r = ax
	goto o
p:
	if r == 0 {
		goto w
	}
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d+248)))
	if aC != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+244)))
	s = aD
z:
	if s == 2 {
		goto a
	}
	t = s
	goto q
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aA&(aB^-1)&10 == 0 {
		goto a
	}
	goto x
y:
	s = 2
	goto z
r:
	f = 0
	aF = m.G1
	if aF == 2 {
		goto A
	}
	h = t
	O = f
	P = f
	u = f
B:
	aO = m.G1
	if aO == 2 {
		goto C
	}
	v = f
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	i = O
	e = P
F:
	aY = m.G1
	R = 0
	if base.B2i32(aY == R)|base.B2i32(v == R) != 0 {
		goto G
	}
	x = i
H:
	a1 = m.G1
	if a1 != 0 {
		goto I
	}
	y = base.B2i32(x != 10)
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	z = x
L:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(v == 1) != 0 {
		goto M
	}
c:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	bh = m.G1
	if bh == V {
		W = t
		X = r
		Y = V
		goto b
	}
	goto a
A:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aK
	O = aN
	P = aL
	u = aM
	goto B
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	goto d
C:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	v = aU
	goto D
E:
	aW = m.G0
	Q = aW - 16
	m.G0 = Q
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	i = aX
	e = Q
	goto F
G:
	w = 0
	m.StepsLeft = b - 1
	aZ = Fn8755(m, h, i, w, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		S = i
		T = u
		U = w
		goto e
	}
	x = aZ
	goto H
I:
	y = u
	goto J
K:
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	a3 = *(*int32)(unsafe.Add(a, _consts[72]))
	z = a3
	goto L
M:
	A = 1
	m.StepsLeft = b - 1
	a5 = Fn8618(m, h, z, A, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == A {
		S = z
		T = y
		U = A
		goto e
	}
	goto c
N:
	m.G0 = e + 16
	goto d
}
func Fn8092(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, k, F, G, H int32
	var I, aq, ar, as, at, au, av, aw, v, ax, ay, J, w, K, L, az int32
	var l, h, x, N, e, n, aA, o, aB, p, aC, aD, aE, aF, aG, y int32
	var aH, aI, aJ, c, i, O, aK, aL, aM, aN, aO, aP, aQ, z, aR, f int32
	var aS, aT, P, Q, R, q, r, aU, A, S, aV, T, aW, aX, aY, U int32
	var aZ, B, a0, s, t, a1, V, a2, a3, W, X, Y, a4, a5, a6, a7 int32
	var a8, a9, C, ba, bb, bc, bd, be, D, bf, u, bg, bh, Z, bi, bj int32
	var E, bk, aa, ab, ac, bl, ad, ae, af, bm, bn, bo, bp, bq, br, j int32
	var bs, bt, bu int32
	_ = bh
	d = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = l0
	F = d
	G = d
	H = d
	I = d
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	v = d
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	l = k
	h = F
	x = G
	N = d
	e = H
	n = I
k:
	aA = m.G1
	o = 0
	aB = m.G1
	if base.B2i32(N&base.B2i32(aA == o) == o)&(base.B2i32(aB == o)|base.B2i32(v == o)) != 0 {
		goto l
	}
m:
	be = m.G1
	if be != 0 {
		goto n
	}
	D = base.B2i32(l&-3 == 0)
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	u = h
q:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto b
	}
	E = u
t:
	bk = m.G1
	if bk == 0 {
		goto u
	}
b:
	bl = m.G1
	if bl == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = al
	F = am
	G = ap
	H = an
	I = ao
	goto g
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = af
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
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
	v = aw
	goto i
j:
	ay = m.G0
	J = ay - 16
	m.G0 = J
	w = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(w+12)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(L+144)))
	l = az
	h = w
	x = L
	N = base.B2i32(K == 2)
	e = J
	n = K
	goto k
l:
	p = 0
	aC = m.G1
	if aC == 2 {
		goto w
	}
	c = n
	i = p
	O = p
x:
	aK = m.G1
	if aK == 2 {
		goto y
	}
	z = p
z:
	aR = m.G1
	if aR != 0 {
		goto A
	}
	f = base.B2i32(c == 0)
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	R = p
	q = i
	r = f
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
F:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(z == T) != 0 {
		goto G
	}
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	s = q
	t = r
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
d:
	bd = m.G1
	if bd == 1 {
		ad = h
		ae = n
		af = 0
		goto c
	}
	goto m
w:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = aH
	i = aJ
	O = aI
	goto x
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	goto d
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	z = aQ
	goto z
A:
	f = O
	goto B
C:
	if f != 0 {
		s = i
		t = f
		goto a
	}
	if c&3 != 0 {
		s = i
		t = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 12 {
		s = i
		t = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	R = Q
	q = P
	r = Q
	goto D
E:
	A = R
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18079756 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if S != 0 {
		A = S
		goto O
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn4012(m, r, 18079756)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		W = q
		X = r
		Y = 0
		goto e
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	U = c + 20
	if q&1 == 0 {
		goto P
	}
	B = U
Q:
	*(*int64)(unsafe.Add(a, uint32(B))) = 8589934594
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+8))) = uint8(a0)
	goto d
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	B = aZ
	goto Q
L:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16796625)
	a = m.M
	b = m.StepsLeft
	V = 1
	a2 = m.G1
	if a2 == V {
		W = s
		X = t
		Y = V
		goto e
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = n
	goto o
p:
	if D != 0 {
		E = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	u = e + 8
	goto q
r:
	m.StepsLeft = b - 1
	bh = Fn8026(m, l, 4412, u)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bi = m.G1
	if bi == Z {
		ad = u
		ae = D
		af = Z
		goto c
	}
	goto s
u:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = 4
	ac = *(*int32)(unsafe.Add(a, uint32(E+ab)))
	*(*int32)(unsafe.Add(a, uint32(aa+ab))) = ac
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa
	goto b
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return 2
}
func Fn8236(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, a2, a3, a4, a5, ae, a6, y, a7, a8, a9, ba, bb, bc, bd, h int32
	var be, af, j, bf, bg, bh, bi, bj, k, bk, bl, bm, bn, bo, c, l int32
	var n, ag, ah, bp, bq, br, bs, bt, bu, bv, z, bw, bx, ai, i, o int32
	var by, bz, aj, ak, N, p, q, bA, A, O, P, bB, al, bC, bD, am int32
	var bE, an, bF, B, bG, r, s, t, bH, ao, bI, bJ, ap, aq, ar, bK int32
	var bL, bM, Q, bN, bO, bP, R, S, T, U, bQ, bR, bS, bT, bU, bV int32
	var u, bW, bX, bY, as, bZ, V, b0, C, b1, D, b2, at, E, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, F, cb, cc, cd, ce, cf, cg, ch, ci, au int32
	var cj, ck, av, cl, aw, cm, cn, co, cp, cq, ax, cr, cs, ct, cu, cv int32
	var ay, az, cw, W, cx, X, cy, aA, cz, cA, cB, cC, cD, Y, cE, aB int32
	var cF, cG, cH, cI, cJ, cK, cL, aC, cM, aD, cN, G, cO, aE, aF, cP int32
	var cQ, d, cR, aG, aH, aI, cS, aJ, cT, cU, cV, cW, cX, cY, cZ, Z int32
	var c0, c1, c2, aa, c3, H, c4, c5, c6, c7, c8, c9, da, db, I, dc int32
	var dd, de, df, dg, dh, di, dj, aK, dk, dl, aL, dm, aM, dn, do, dp int32
	var dq, dr, aN, ds, dt, du, dv, dw, aO, dx, ab, dy, aP, dz, J, dA int32
	var dB, dC, dD, dE, dF, dG, dH, K, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var aQ, dQ, dR, aR, dS, aS, dT, dU, dV, dW, dX, aT, dY, dZ, d0, d1 int32
	var d2, aU, d3, aV, d4, v, w, d5, d6, d7, d8, d9, ea, aW, eb, ec int32
	var ed int32
	var ee, ac, aX, L, aY, f, ef, eg, g, aZ, a0, e, ad, x int64
	a1 = m.G1
	if a1 == 2 {
		goto i
	}
	y = l0
	ac = 0
j:
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	h = 0
l:
	be = m.G1
	af = 0
	if base.B2i32(be == af)|base.B2i32(h == af) != 0 {
		goto m
	}
	V = y
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	C = V
	L = ac
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	D = C
	f = L
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	E = D
t:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	W = E
v:
	cx = m.G1
	if cx == 0 {
		goto w
	}
	X = W
x:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	H = X
z:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	ab = H
B:
	dy = m.G1
	if dy == 0 {
		goto C
	}
	aP = ab
	ad = f
D:
	dz = m.G1
	if dz != 0 {
		goto E
	}
	J = base.I32_wrap_i64(ad)
F:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
	aV = J
H:
	d4 = m.G1
	if d4 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ee = *(*int64)(unsafe.Add(a, uint32(ae)+4))
	y = a6
	ac = ee
	goto j
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = w
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = v
	*(*int64)(unsafe.Add(a, uint32(aW)+4)) = x
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	m.StepsLeft = b
	return 0
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = bd
	goto l
m:
	j = 0
	bf = m.G1
	if bf == 2 {
		goto J
	}
	c = y
	l = j
	n = j
	ag = j
	ah = j
K:
	bp = m.G1
	if bp == 2 {
		goto L
	}
	z = j
M:
	bw = m.G1
	if bw == 0 {
		goto N
	}
	i = ag
	o = ah
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	N = l
	p = n
	q = i
Q:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	P = N
S:
	bB = m.G1
	al = 0
	if base.B2i32(bB == al)|base.B2i32(z == al) != 0 {
		goto T
	}
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	am = P
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
	r = am
	s = p
	t = q
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(z == 1) != 0 {
		goto Y
	}
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	ap = r
	aq = s
	ar = t
ab:
	bK = m.G1
	if bK == 0 {
		goto ac
	}
	Q = ap
ad:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 2) != 0 {
		goto ae
	}
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G1
	if bZ == 1 {
		v = y
		x = ac
		w = 0
		goto a
	}
	V = as
	goto n
J:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 20
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = bk
	l = bl
	n = bo
	ag = bm
	ah = bn
	goto K
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = U
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = S
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	as = 0
	goto e
L:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	z = bv
	goto M
N:
	bx = m.G0
	ai = bx - 16
	m.G0 = ai
	i = base.B2i32(c == 0)
	o = ai
	goto O
P:
	if i != 0 {
		r = l
		s = n
		t = i
		goto b
	}
	if c&3 != 0 {
		r = l
		s = n
		t = i
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&31 != 12 {
		r = l
		s = n
		t = i
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	N = ak
	p = aj
	q = ak
	goto Q
R:
	A = N
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 18084480 {
		am = A
		goto W
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if O != 0 {
		A = O
		goto ah
	}
	P = O
	goto S
T:
	m.StepsLeft = b - 1
	Fn4012(m, q, 18084480)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		R = P
		S = p
		T = q
		U = 0
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	an = c + 20
	if p&1 == 0 {
		goto ai
	}
	B = an
aj:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(B+28))))
	if bG&14336 == 6144 {
		ap = B
		aq = p
		ar = q
		goto ab
	}
	m.G0 = o + 16
	as = B
	goto e
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	B = bF
	goto aj
Y:
	m.StepsLeft = b - 1
	Fn4013(m, c, 16877040)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bI = m.G1
	if bI == ao {
		R = r
		S = s
		T = t
		U = ao
		goto c
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bL = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	bM = Fn6050(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	Q = bL
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3986(m, Q, 16994953, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		R = Q
		S = aq
		T = ar
		U = 2
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aX = *(*int64)(unsafe.Add(a, uint32(V)))
	C = base.B2i32(aX&1 == 0)
	L = aX
	goto p
q:
	if C != 0 {
		aP = C
		ad = L
		goto D
	}
	aY = L >> 1
	D = base.B2i32(2147483647 < uint64(aY+1073741824))
	f = aY
	goto r
s:
	if D != 0 {
		X = D
		goto x
	}
	at = 1
	E = base.I32_wrap_i64(f)<<(uint(at)%32) | at
	goto t
u:
	b4 = m.G1
	if b4 == 2 {
		goto ak
	}
	F = E
al:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto am
	}
	au = 0
an:
	if base.B2i32(cb == 0)|base.B2i32(au == 0) != 0 {
		goto ao
	}
	av = F
ap:
	cl = m.G1
	if cl == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = 1
	cw = m.G1
	if cw == az {
		v = E
		x = f
		w = az
		goto a
	}
	W = ay
	goto v
ak:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	F = ca
	goto al
ar:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + ax
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = F
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + ax
	ay = 0
	goto f
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	au = ci
	goto an
ao:
	m.StepsLeft = b - 1
	cj = Fn4718(m, F, 2605)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ar
	}
	av = cj
	goto ap
aq:
	aw = 1
	ay = av<<(uint(aw)%32) | aw
	goto f
w:
	m.StepsLeft = b
	return W
y:
	aA = 0
	cz = m.G1
	if cz == 2 {
		goto as
	}
	g = f
	aB = aA
	aZ = 0
at:
	cF = m.G1
	if cF == 2 {
		goto au
	}
	aC = aA
av:
	cM = m.G1
	if cM == 0 {
		goto aw
	}
	G = aB
	e = aZ
ax:
	cO = m.G1
	aE = 0
	if base.B2i32(cO == aE)|base.B2i32(aC == aE) != 0 {
		goto ay
	}
	d = G
az:
	cR = m.G1
	if cR == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c3 = m.G1
	if c3 == 1 {
		v = X
		x = f
		w = 2
		goto a
	}
	H = aa
	goto z
as:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cD)))
	ef = *(*int64)(unsafe.Add(a, uint32(Y)))
	eg = *(*int64)(unsafe.Add(a, uint32(Y)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	g = ef
	aB = cE
	aZ = eg
	goto at
aB:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = e
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	aa = 0
	goto d
au:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aC = cL
	goto av
aw:
	if !(uint64(g+1073741824) <= 2147483647) {
		a0 = g >> 63
		cN = *(*int32)(unsafe.Add(a, _consts[0]))
		G = cN
		e = a0 ^ g - a0
		goto ax
	}
	aD = 1
	aa = base.I32_wrap_i64(g)<<(uint(aD)%32) | aD
	goto d
ay:
	aF = 1
	m.StepsLeft = b - 1
	cP = Fn3245(m, G, 2, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == aF {
		goto aB
	}
	d = cP
	goto az
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG&16384 != 0 {
		goto aC
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cS))) = e
	if 4294967296 <= uint64(e) {
		goto aD
	}
	aJ = base.B2i32(base.I32_wrap_i64(e) != 0)
aE:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aJ
aF:
	if g < 0 {
		goto aG
	}
aH:
	aa = d
	goto d
aC:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = e
	if base.I32_wrap_i64(e) != 0 {
		goto aI
	}
	aH = 0
aJ:
	if 4294967296 <= uint64(e) {
		goto aK
	}
	aI = aH
aL:
	*(*int32)(unsafe.Add(a, uint32(d))) = aG&-16744449 | aI
	goto aF
aI:
	aH = 32768
	goto aJ
aK:
	aI = 65536
	goto aL
aD:
	aJ = 2
	goto aE
aG:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cT & -8193
	goto aH
A:
	c5 = m.G1
	if c5 == 2 {
		goto aM
	}
	I = H
aN:
	dc = m.G1
	dd = m.G1
	if dd == 2 {
		goto aO
	}
	aK = 0
aP:
	if base.B2i32(dc == 0)|base.B2i32(aK == 0) != 0 {
		goto aQ
	}
	aL = I
aR:
	dm = m.G1
	if dm == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		v = H
		x = f
		w = 3
		goto a
	}
	ab = aO
	goto B
aM:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	I = db
	goto aN
aT:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + aN
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = I
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + aN
	aO = 0
	goto g
aO:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	aK = dj
	goto aP
aQ:
	m.StepsLeft = b - 1
	dk = Fn4718(m, I, 2605)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aT
	}
	aL = dk
	goto aR
aS:
	aM = 1
	aO = aL<<(uint(aM)%32) | aM
	goto g
C:
	m.StepsLeft = b
	return ab
E:
	J = aP
	goto F
G:
	dB = m.G1
	if dB == 2 {
		goto aU
	}
	K = J
aV:
	dI = m.G1
	dJ = m.G1
	if dJ == 2 {
		goto aW
	}
	aQ = 0
aX:
	if base.B2i32(dI == 0)|base.B2i32(aQ == 0) != 0 {
		goto aY
	}
	aR = K
aZ:
	dS = m.G1
	if dS == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d3 = m.G1
	if d3 == 1 {
		v = J
		x = ad
		w = 4
		goto a
	}
	aV = aU
	goto H
aU:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	K = dH
	goto aV
a1:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + aT
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = K
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + aT
	aU = 0
	goto h
aW:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aQ = dP
	goto aX
aY:
	m.StepsLeft = b - 1
	dQ = Fn4718(m, K, 2605)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto a1
	}
	aR = dQ
	goto aZ
a0:
	aS = 1
	aU = aR<<(uint(aS)%32) | aS
	goto h
I:
	m.StepsLeft = b
	return aV
}
func Fn8307(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, E, F, G, H, I, h, J, K, L, N, b, d, w, x, O int32
	var P, Q, R, S, T, U, i, V, W, y, p, f, X, j, Y, z int32
	var A, B, q, Z, C, aa, ab, r, ac, e, g, ad, ae, s, af, ag int32
	var k, ah, ai, aj, D, l, ak, t, u, v, al, am, an, ao, ap, aq int32
	var n, ar, as, at int32
	o = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	d = l1
	w = o
	x = o
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	i = o
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	p = w
	f = x
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	j = p
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	q = j
m:
	Z = m.G1
	C = 0
	if base.B2i32(Z == C)|base.B2i32(i == C) != 0 {
		goto n
	}
	r = b
o:
	ac = m.G1
	if ac == 0 {
		l = r >> 1
		goto a
	}
	e = r
	g = q
b:
	ad = m.G1
	if ad == 0 {
		goto p
	}
q:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	k = g
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	D = k
u:
	l = D
a:
	ak = m.G1
	if ak == 0 {
		goto v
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
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = J
	d = N
	w = K
	x = L
	goto e
c:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = v
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = c
	return 0
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i = U
	goto g
h:
	W = m.G0
	y = W - 16
	m.G0 = y
	p = base.B2i32(b&d&1 == 0)
	f = y
	goto i
j:
	if p != 0 {
		j = base.B2i32(b == 0)
		goto k
	}
	if b < d {
		l = -1
		goto a
	}
	l = base.B2i32(d < b)
	goto a
l:
	if j != 0 {
		e = b
		g = j
		goto b
	}
	z = b & 3
	if z != 0 {
		e = b
		g = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = base.B2i32(A&31 != 10)
	if A&31 != 10 {
		e = b
		g = B
		goto b
	}
	q = B
	goto m
n:
	m.StepsLeft = c - 1
	aa = Fn3296(m, b, d)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		t = b
		u = q
		v = 0
		goto c
	}
	r = aa
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto q
r:
	s = 1
	m.StepsLeft = c - 1
	af = Fn8618(m, e, 135, s, f)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == s {
		t = e
		u = g
		v = s
		goto c
	}
	k = af
	goto s
t:
	m.StepsLeft = c - 1
	ai = Fn3256(m, k, e, d)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		t = e
		u = k
		v = 2
		goto c
	}
	D = ai
	goto u
v:
	m.G0 = f + 16
	m.StepsLeft = c
	return l
}
func Fn8324(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, d, G, H, I int32
	var J, as, at, au, av, aw, ax, ay, i, az, aA, K, aB, aC, aD, j int32
	var c, k, l, aE, n, aF, L, g, aG, aH, aI, aJ, aK, o, aL, aM int32
	var aN, aO, p, N, O, P, aP, aQ, aR, aS, aT, aU, aV, Q, aW, aX int32
	var v, R, S, T, U, V, aY, q, aZ, W, r, X, s, a0, Y, a1 int32
	var Z, aa, ab, ac, ad, a2, w, x, a3, ae, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, t, bc, bd, be, bf, y, bg, bh, af, bi, z, bj, A, bk int32
	var bl, u, bm, bn, B, bo, ag, bp, bq, C, ah, br, bs, bt, D, E int32
	var F, bu, bv, bw, bx, by, bz, h, bA, bB, bC int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	d = l0
	G = e
	H = e
	I = e
	J = e
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	i = e
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	j = G
	c = H
	k = I
	l = J
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	n = j
m:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(i == L) != 0 {
		goto n
	}
o:
	y = n
p:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	z = y
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	C = d
	ah = z
t:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	m.StepsLeft = b
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = an
	G = ar
	H = ao
	I = ap
	J = aq
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = ay
	goto i
j:
	aA = m.G0
	K = aA - 16
	m.G0 = K
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	j = aD
	c = K
	k = aB
	l = aC
	goto k
l:
	if j != 0 {
		y = j
		goto p
	}
	n = c + 12
	goto m
n:
	g = 0
	aG = m.G1
	if aG == 2 {
		goto x
	}
	p = n
	N = g
	O = g
	P = g
y:
	aP = m.G1
	if aP == 2 {
		goto z
	}
	Q = g
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	W = g
	r = N
	X = O
	s = P
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	x = X
E:
	a3 = m.G1
	ae = 0
	if base.B2i32(a3 == ae)|base.B2i32(Q == ae) != 0 {
		goto F
	}
b:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
c:
	bf = m.G1
	if bf == 1 {
		D = d
		E = n
		F = 0
		goto a
	}
	goto o
x:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aL
	N = aO
	O = aM
	P = aN
	goto y
H:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	goto c
z:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Q = aV
	goto A
B:
	aX = m.G0
	v = aX - 16
	m.G0 = v
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	if S != 0 {
		q = S
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		q = U
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+12)))
	q = aY
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(R+44)))
	W = base.B2i32(q != aZ)
	r = v
	X = q
	s = R
	goto C
D:
	if W == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if aa != 0 {
		w = aa
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if ad == ac {
		w = ac
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	w = a2
e:
	x = w
	goto E
I:
	Y = s + 48
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	goto b
F:
	m.StepsLeft = b - 1
	Fn9079(m, x, s, p)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto H
	}
	goto b
G:
	m.G0 = r + 16
	goto c
q:
	m.StepsLeft = b - 1
	bh = Fn8325(m, l, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	bi = m.G1
	if bi == af {
		D = d
		E = y
		F = af
		goto a
	}
	z = bh
	goto r
s:
	A = z + 12
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
		bq = *(*int32)(unsafe.Add(a, _consts[18]))
		C = bq
		ah = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	if bl == 0 {
		goto J
	}
K:
	m.G0 = c + 16
	m.StepsLeft = b
	return
J:
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	bm = *(*int32)(unsafe.Add(a, uint32(u+184)))
	bn = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if bm == bn {
	}
	B = u + 48
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = bo - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if bp == 0 {
		goto L
	}
M:
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	goto M
u:
	m.StepsLeft = b - 1
	Fn3986(m, C, 16899389, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		D = C
		E = ah
		F = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, q, r, s, c, t, u, v, w, x, y, z, g, A int32
	var B, Q, C, R, k, e, D, E, S, l, h int32
	var f, F, G, T, H, U, i, I, V, J, W, K, n, L, N, X int64
	var O, P, o int64
	p = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d <= p {
		goto b
	}
	j = d
c:
	q = j & 3
	r = l0 + 20
	f = base.I64_extend_i32_s(l1)
	F = base.I64_extend_i32_s(l2)
	if 4 <= d {
		goto d
	}
	z = r
	L = F
e:
	g = z
	A = q
	N = L
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	O = X*f + N
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(O)
	P = int64(uint64(O) >> 32)
	B = A - 1
	if B != 0 {
		g = g + 4
		A = B
		N = P
		goto f
	}
	o = P
g:
	if o == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < Q {
		goto i
	}
	C = 4
	R = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	k = R + 1
	m.StepsLeft = b - 1
	e = Fn9841(m, int32(int64(C<<(uint(k)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto j
	}
	D = 8
	*(*int32)(unsafe.Add(a, uint32(e+D))) = int32(1) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(e+4))) = k
	E = e + 12
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = S<<2 + D
	if l == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	base.MemoryCopy(m, E, l0+12, l)
a:
	m.StepsLeft = b - 1
	Fn9842(m, l0)
	a = m.M
	b = m.StepsLeft
	h = e
k:
	*(*uint32)(unsafe.Add(a, uint32(h+d<<2+20))) = uint32(o)
	*(*int32)(unsafe.Add(a, uint32(h+16))) = d + 1
	m.StepsLeft = b
	return h
b:
	j = p
	goto c
d:
	s = j & 2147483644
	c = r
	G = F
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	H = T*f + G
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(H)
	t = 4
	u = c + t
	U = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	i = 32
	I = U*f + int64(uint64(H)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(I)
	v = c + 8
	V = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	J = V*f + int64(uint64(I)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(J)
	w = c + 12
	W = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	K = W*f + int64(uint64(J)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(K)
	n = int64(uint64(K) >> (uint(i) % 64))
	x = c + 16
	y = s - t
	if y != 0 {
		s = y
		c = x
		G = n
		goto l
	}
	if q == 0 {
		o = n
		goto g
	}
	z = x
	L = n
	goto e
h:
	m.StepsLeft = b
	return l0
i:
	h = l0
	goto k
j:
	m.StepsLeft = b - 1
	Fn9842(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn8483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, g, aE, aF, aG, aH, d, c, S, T, aI int32
	var aJ, aK, aL, aM, aN, aO, h, aP, aQ, U, x, e, aR, V, aS, y int32
	var z, W, X, Y, aT, Z, aU, aV, A, aa, ab, aW, aX, ac, aY, B int32
	var C, aZ, ad, a0, i, a1, ae, a2, a3, j, a4, D, f, a5, E, af int32
	var a6, a7, F, ag, a8, a9, G, ah, ba, bb, ai, k, bc, H, aj, l int32
	var n, bd, o, be, bf, bg, bh, bi, p, bj, bk, bl, bm, q, ak, al int32
	var am, bn, bo, bp, bq, br, bs, bt, I, bu, bv, J, r, s, K, bw int32
	var an, bx, by, t, bz, bA, ao, ap, bB, bC, aq, bD, ar, as, bE, at int32
	var au, bF, bG, bH, bI, bJ, bK, u, bL, bM, bN, av, aw, bO, L, bP int32
	var bQ, bR, bS, N, O, P, Q, bT, bU, bV, bW, bX, bY, v, bZ, b0 int32
	var b1 int32
	var ax, R, ay int64
	w = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	d = l0
	c = l1
	S = w
	T = w
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	h = w
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	x = S
	e = T
	R = 0
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	C = x
n:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(h == ad) != 0 {
		goto o
	}
p:
	i = C
a:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	ae = i
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	l = c
	n = ae
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	L = d
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	m.StepsLeft = b
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aE
	c = aH
	S = aF
	T = aG
	goto h
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = Q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	m.StepsLeft = b
	return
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
	aQ = m.G0
	U = aQ - 16
	m.G0 = U
	ax = *(*int64)(unsafe.Add(a, uint32(d+80)))
	x = base.B2i32(ax != 0)
	e = U
	R = ax
	goto l
m:
	if x == 0 {
		goto B
	}
	aV = m.G0
	A = aV - 16
	m.G0 = A
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if aa != 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	aW = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ac = aX
D:
	ay = *(*int64)(unsafe.Add(a, uint32(ac+8)))
	m.G0 = A + 16
	aY = base.B2i32(R == ay)
	if R == ay {
		i = aY
		goto a
	}
E:
	B = base.B2i32(c&14 == 2) & base.B2i32(174 < uint32(c))
	if B != 0 {
		ae = B
		goto r
	}
	C = B
	goto n
B:
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	if V != 0 {
		i = V
		goto a
	}
	aS = m.G0
	y = 16
	z = aS - y
	m.G0 = z
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(X+y)))
	Z = *(*int32)(unsafe.Add(a, uint32(aT+32)))
	m.G0 = z + y
	aU = base.B2i32(Z == Y)
	if Z == Y {
		i = aU
		goto a
	}
	goto E
C:
	ac = aa
	goto D
o:
	m.StepsLeft = b - 1
	Fn3394(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		N = d
		O = c
		P = C
		Q = 0
		goto b
	}
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = b
	return
s:
	a3 = *(*int32)(unsafe.Add(a, _consts[73]))
	j = 0
	a4 = m.G0
	D = a4 - 16
	if 174 < uint32(c) {
		goto F
	}
	f = c
G:
	if f == 0 {
		H = j
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(a5) <= uint32(f) {
		H = j
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	af = E + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if a6&1 == 0 {
		goto H
	}
	F = af
I:
	ag = int32(uint32(f) >> 9)
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(a8) <= uint32(ag) {
		k = j
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = *(*int32)(unsafe.Add(a, uint32(a9+ag<<2)))
	if G == 0 {
		k = j
		goto d
	}
	ah = G + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G+16))))
	if ba&1 != 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bb
K:
	k = ai + f&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	if k == 0 {
		goto L
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	H = bc
c:
	aj = H
M:
	l = aj
	n = a3
	goto t
F:
	f = int32(uint32(c) >> 4)
	goto G
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	F = a7
	goto I
J:
	ai = ah
	goto K
L:
	aj = 0
	goto M
u:
	o = 0
	be = m.G1
	if be == 2 {
		goto N
	}
	q = d
	ak = o
	al = o
	am = o
O:
	bn = m.G1
	if bn == 2 {
		goto P
	}
	I = o
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	r = ak
	s = al
	K = am
S:
	bw = m.G1
	an = 0
	if base.B2i32(bw == an)|base.B2i32(I == an) != 0 {
		goto T
	}
	t = q
U:
	bz = m.G1
	bA = m.G1
	if bA != 0 {
		goto V
	}
	ao = base.B2i32(t == 2)
W:
	if ao != 0 {
		goto X
	}
	ap = 1
Y:
	if ap != 0 {
		goto Z
	}
	as = r
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	bO = m.G1
	if bO == aw {
		N = d
		O = l
		P = n
		Q = aw
		goto b
	}
	L = av
	goto v
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = bj
	ak = bm
	al = bk
	am = bl
	goto O
f:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = au
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	av = 0
	goto e
P:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	I = bt
	goto Q
R:
	bv = m.G0
	J = bv - 16
	m.G0 = J
	r = 2
	s = J + 15
	K = J
	goto S
T:
	m.StepsLeft = b - 1
	bx = Fn8423(m, q, s, 4637)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		at = q
		au = 0
		goto f
	}
	t = bx
	goto U
V:
	ao = s
	goto W
X:
	ap = bz
	goto Y
Z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(I == 1) != 0 {
		goto ac
	}
	ar = r
ad:
	as = ar
	goto aa
ac:
	m.StepsLeft = b - 1
	bC = Fn7553(m, t)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bD = m.G1
	if bD == aq {
		at = t
		au = aq
		goto f
	}
	ar = bC
	goto ad
ab:
	m.G0 = K + 16
	av = as
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	goto x
y:
	m.StepsLeft = b - 1
	Fn3986(m, n, 16975130, e)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		N = L
		O = l
		P = n
		Q = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ac, ad, ae, af, ag, i, ah, ai, aj, ak, c, d, F, G, al int32
	var am, an, ao, ap, aq, ar, s, as, H, at, t, I, au, J, av, K int32
	var L, N, j, u, v, aw, O, w, ax, ay, az, aA, aB, f, aC, aD int32
	var aE, aF, aG, aH, x, k, l, n, P, Q, aI, aJ, aK, aL, aM, aN int32
	var aO, y, aP, aQ, z, e, A, aR, R, aS, aT, S, aU, T, U, B int32
	var o, C, aV, D, aW, aX, h, aY, V, W, X, Y, aZ, a0, a1, a2 int32
	var a3, a4, g, a5, a6, a7, Z, a8, p, a9, E, ba, bb, aa, ab, bc int32
	var bd, be, bf, bg, bh, q, bi, bj, bk int32
	var bl, bm, bn int64
	r = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	c = l0
	d = l1
	F = r
	G = r
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	s = r
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	u = F
	v = G
k:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(s == O) != 0 {
		goto l
	}
	p = c
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ah
	d = ak
	F = ai
	G = aj
	goto g
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ab
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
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
	s = ar
	goto i
j:
	H = 0
	if d != 0 {
		goto q
	}
	K = H
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&256 == 0 {
		j = H
		goto a
	}
	N = 1
	if c == 0 {
		j = N
		goto a
	}
	if c&3 != 0 {
		j = N
		goto a
	}
	j = base.B2i32(L&30 != 2)
a:
	u = K
	v = j
	goto k
q:
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	if d&3 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t&31 != 26 {
		goto b
	}
	if t&127002 == 53274 {
		goto b
	}
	if t&131072 != 0 {
		goto s
	}
	I = 1610612736
t:
	J = I
u:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+J&524287*20+16))))
	K = av
	goto r
b:
	au = *(*int32)(unsafe.Add(a, uint32(d+8)))
	J = au
	goto u
s:
	I = 1879048193
	goto t
l:
	w = 0
	ax = m.G1
	if ax == 2 {
		goto v
	}
	x = c
	k = 67108864
	l = u
	n = v
	P = w
	Q = w
w:
	aI = m.G1
	if aI == 2 {
		goto x
	}
	y = w
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	e = P
	A = Q
A:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(y == R) != 0 {
		goto B
	}
	S = l
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	B = k
	o = S
	C = n
E:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(y == 1) != 0 {
		goto F
	}
	h = o
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a8 = m.G1
	if a8 == 1 {
		aa = c
		ab = 0
		goto c
	}
	p = Z
	goto m
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = aC
	k = aH
	l = aD
	n = aE
	P = aF
	Q = aG
	goto w
e:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = Y
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	Z = 0
	goto d
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	y = aO
	goto y
z:
	aQ = m.G0
	z = aQ - 32
	m.G0 = z
	e = z
	A = z + 4
	goto A
B:
	m.StepsLeft = b - 1
	aS = Fn7444(m, A, l)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		V = k
		W = l
		X = n
		Y = 0
		goto e
	}
	S = aS
	goto C
D:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	if n != 0 {
		goto I
	}
	U = 53274
J:
	B = k & -1610612737
	o = T
	C = U
	goto E
I:
	U = 53530
	goto J
F:
	D = 1
	m.StepsLeft = b - 1
	aW = Fn4452(m, o, x, C, B, D, 36)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == D {
		V = B
		W = o
		X = C
		Y = D
		goto e
	}
	h = aW
	goto G
H:
	bl = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(h+28))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(h+20))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(h+12))) = bn
	m.G0 = e + 32
	Z = h
	goto d
n:
	E = 1
	m.StepsLeft = b - 1
	Fn8486(m, d, 4661, p, E)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == E {
		aa = p
		ab = E
		goto c
	}
	goto o
p:
	m.StepsLeft = b
	return p
}
func Fn8491(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, U, V, W, X, Y, o, Z, aa, ab, c, y, z, ac, ad, ae int32
	var af, ag, ah, ai, j, aj, ak, A, k, e, al, B, f, am, l, C int32
	var an, D, p, ao, E, ap, F, aq, g, ar, G, as, at, au, av, aw int32
	var ax, ay, d, az, aA, aB, aC, aD, aE, aF, q, aG, r, aH, aI, H int32
	var I, J, s, aJ, K, aK, aL, aM, L, aN, aO, N, aP, aQ, aR, aS int32
	var aT, O, aU, aV, aW, aX, aY, P, aZ, a0, a1, Q, h, n, a2, R int32
	var t, a3, S, T, u, a4, a5, a6, v, w, a7, a8, a9, ba, bb, bc int32
	var x, bd, be, bf int32
	i = 0
	U = m.G1
	if U == 2 {
		goto h
	}
	c = l0
	y = i
	z = i
i:
	ac = m.G1
	if ac == 2 {
		goto j
	}
	j = i
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	k = y
	e = z
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	l = k
	C = i
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	p = l
q:
	ao = m.G1
	E = 0
	if base.B2i32(ao == E)|base.B2i32(j == E) != 0 {
		goto r
	}
s:
	F = p
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	g = F
b:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	u = g
y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
h:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = Z
	y = aa
	z = ab
	goto i
c:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = b
	return
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto k
l:
	ak = m.G0
	A = ak - 16
	m.G0 = A
	k = base.B2i32(c == 0)
	e = A
	goto m
n:
	if k != 0 {
		g = k
		goto b
	}
	B = c & 3
	if B != 0 {
		g = B
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(f&31 == 26)&base.B2i32(f&127002 != 53274) == 0 {
		goto C
	}
D:
	l = f
	C = base.B2i32(f&16415 != 16389)
	goto o
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if am&8 != 0 {
		g = f
		goto b
	}
	goto D
p:
	if C != 0 {
		F = l
		goto t
	}
	D = l & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = D
	goto q
r:
	m.StepsLeft = b - 1
	Fn4098(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = p
		w = 0
		goto c
	}
	goto s
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return
v:
	G = 0
	as = m.G1
	if as == 2 {
		goto E
	}
	d = c
F:
	az = m.G1
	if az == 2 {
		goto G
	}
	q = G
H:
	aG = m.G1
	if aG != 0 {
		goto I
	}
	r = base.B2i32(d == 0)
J:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto K
	}
	if r != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&2048 != 0 {
		goto d
	}
	I = base.B2i32(H&16415 != 16389)
L:
	if I != 0 {
		goto M
	}
	J = 1
N:
	s = 0
	aJ = m.G1
	if base.B2i32(aJ == s)|base.B2i32(q == s) != 0 {
		goto O
	}
	K = s
P:
	if K != 0 {
		goto Q
	}
R:
	aL = m.G1
	if aL == 0 {
		goto e
	}
d:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(q == 1) != 0 {
		goto S
	}
T:
	aO = m.G1
	if aO == 0 {
		goto U
	}
e:
	P = 1
	aZ = m.G1
	if aZ == P {
		v = g
		w = P
		goto c
	}
	goto w
E:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	d = ay
	goto F
f:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + O
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = d
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + O
	goto e
G:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto H
I:
	r = G
	goto J
K:
	I = r
	goto L
M:
	J = aH
	goto N
O:
	K = J
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7557(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		N = 0
		goto f
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn4096(m, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		N = L
		goto f
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a1 = *(*int32)(unsafe.Add(a, _consts[73]))
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	h = c + 4
a:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto V
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if a2&8220 != 0 {
		goto W
	}
	S = n
X:
	T = S
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	u = a1
	goto y
g:
	switch c {
	case 0:
		h = 18723716
		goto a
	default:
	case 2:
		goto Z
	case 6:
		goto aa
	}
	if c&1 != 0 {
		goto ab
	}
	Q = 18725212
ac:
	h = Q
	goto a
aa:
	h = 18723712
	goto a
Z:
	h = 18723708
	goto a
ab:
	Q = 18723644
	goto ac
V:
	T = 0
	goto Y
W:
	R = n
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(R+20)))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if a3&8220 != 0 {
		R = t
		goto ad
	}
	S = t
	goto X
z:
	m.StepsLeft = b - 1
	Fn3986(m, u, 16994863, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		v = u
		w = 2
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8638(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, f, y, z int32
	var A, B, C, am, an, ao, ap, aq, ar, as, o, at, p, D, E, F int32
	var G, au, H, I, J, av, aw, ax, q, K, j, c, k, g, r, ay int32
	var L, s, az, N, O, aA, aB, aC, aD, aE, aF, aG, P, aH, aI, aJ int32
	var aK, aL, aM, aN, Q, aO, aP, i, R, aQ, l, aR, aS, S, aT, t int32
	var u, v, aU, T, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, n, w, x, bb, bc, V, bd, W, be, X, Y int32
	var Z, aa, bf, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	d = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	f = l0
	y = d
	z = d
	A = d
	B = d
	C = d
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	o = d
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	j = y
	c = z
	k = A
	g = B
	r = C
j:
	ay = m.G1
	if j != 0 {
		goto k
	}
	L = 1
l:
	s = 0
	az = m.G1
	if base.B2i32(az == s)|base.B2i32(o == s) != 0 {
		goto m
	}
	N = s
n:
	if N != 0 {
		goto o
	}
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	n = f
	w = j
	x = c
r:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	W = n
t:
	be = m.G1
	if be == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ag
	y = al
	z = ah
	A = ai
	B = aj
	C = ak
	goto f
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	m.StepsLeft = b
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	o = as
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(p+D)))
	F = 16
	G = E + F
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(p+28)))
	J = *(*int32)(unsafe.Add(a, uint32(I+F)))
	av = *(*int32)(unsafe.Add(a, uint32(J+44)))
	aw = *(*int32)(unsafe.Add(a, uint32(I+D)))
	if av == aw {
		goto w
	}
	q = H
x:
	K = *(*int32)(unsafe.Add(a, uint32(E+20)))
	j = base.B2i32(q == K)
	c = K
	k = p
	g = q
	r = au
	goto j
w:
	ax = *(*int32)(unsafe.Add(a, uint32(J+48)))
	q = ax
	goto x
k:
	L = ay
	goto l
m:
	N = L
	goto n
o:
	O = 0
	aA = m.G1
	if aA == 2 {
		goto y
	}
	P = O
z:
	aH = m.G1
	if aH == 2 {
		goto A
	}
	Q = O
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	v = P
D:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(Q == T) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
b:
	a7 = m.G1
	if a7 == 1 {
		X = f
		Y = j
		Z = c
		aa = 0
		goto a
	}
	goto p
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = aG
	goto z
H:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + U
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = v
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + U
	goto b
A:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Q = aN
	goto B
C:
	aP = m.G0
	i = aP - 16
	m.G0 = i
	if !(uint32(c) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(i))) = c
		v = i
		goto D
	}
	if uint32(g) <= uint32(c) {
		goto c
	}
	R = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aQ != 0 {
		u = R
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = *(*int32)(unsafe.Add(a, uint32(l+184)))
	aS = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if aR == aS {
	}
	S = l + 48
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	t = aT - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	if t != 0 {
		u = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
c:
	m.G0 = i + 16
	goto b
d:
	if uint32(c) < uint32(u) {
		R = u
		goto I
	}
	goto c
E:
	m.StepsLeft = b - 1
	Fn4006(m, 16784546, v)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto H
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+76)))
	ba = *(*int32)(unsafe.Add(a, uint32(f+4)))
	n = ba
	w = a9
	x = f + 8
	goto r
s:
	m.StepsLeft = b - 1
	bc = Fn8853(m, k, r, n, w)
	a = m.M
	b = m.StepsLeft
	V = 1
	bd = m.G1
	if bd == V {
		X = n
		Y = w
		Z = x
		aa = V
		goto a
	}
	W = bc
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	goto v
}
func Fn8717(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, S, T, U, V, y, W, n, o, z, A, p, B, C int32
	var q, D, r, s, X, Y, t, Z, E, e, i, F, u, aa, v, G int32
	var ab, j, ac, w, k, ad, H, ae, I, af, x, ag, J, f, g, ah int32
	var K, ai, aj, l, ak, L, al, am, c, h, an, d, ao, N, O, ap int32
	var aq, ar, as, at, au, av int32
	P = m.G1
	if P == 2 {
		goto g
	}
	y = 0
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	ao = m.G1
	N = 0
	if base.B2i32(ao == N)|base.B2i32(y == N) != 0 {
		goto k
	}
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = O
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	m.StepsLeft = b
	return 0
g:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	y = V
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+16)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = z & 128
	if A != 0 {
		goto o
	}
	q = o
	D = z
p:
	if D&2 == 0 {
		goto q
	}
	E = q
r:
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if i == 0 {
		d = e
		goto b
	}
	if i&3 != 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F&31 != 26 {
		d = e
		goto b
	}
	switch int32(uint32(F)>>12)&31 - 1 {
	case 0:
		goto c
	case 1:
		goto s
	default:
		d = e
	}
b:
	m.StepsLeft = b
	return d
o:
	p = n + 44
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&128 != 0 {
		p = p + 28
		goto t
	}
	q = B
	D = C
	goto p
c:
	if A != 0 {
		goto u
	}
	j = o
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac&2 == 0 {
		goto w
	}
	J = j
x:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if g == f {
		c = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(ah)>>12)&31 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = f
	case 5:
		goto A
	}
a:
	h = c
d:
	if h == 0 {
		goto j
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	d = an & 7
	goto b
q:
	r = q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if s == 0 {
		goto f
	}
	if s&3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if X&127007 == 4122 {
		goto c
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(r-4)))
	t = Y & -4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z&2 == 0 {
		r = t
		goto B
	}
	E = t
	goto r
s:
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if u == 0 {
		d = e
		goto b
	}
	if u&3 != 0 {
		d = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa&127007 != 4122 {
		d = e
		goto b
	}
	goto c
u:
	v = n + 44
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ab&128 != 0 {
		v = v + 28
		goto C
	}
	j = G
	goto v
w:
	w = j
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if k == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	switch int32(uint32(ad)>>12)&31 - 1 {
	case 0:
		c = k
		goto a
	default:
	case 5:
		goto E
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(w-4)))
	x = af & -4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag&2 == 0 {
		w = x
		goto D
	}
	J = x
	goto x
E:
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ae&15 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if I != 0 {
		c = I
		goto a
	}
	goto e
z:
	l = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if l == 0 {
		c = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	switch int32(uint32(ak)>>12)&31 - 1 {
	case 0:
		goto F
	default:
		c = f
		goto a
	case 5:
		goto G
	}
y:
	h = g
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ai&15 != 0 {
		c = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K+12)))
	h = aj
	goto d
F:
	c = l
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if al&15 != 0 {
		c = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(L+12)))
	h = am
	goto d
k:
	O = 0
	m.StepsLeft = b - 1
	Fn4006(m, 16882294, O)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aD, aE, aF, aG, aH, j, aI, aJ, aK, aL, aM, r, f, J, ab int32
	var K, aN, aO, aP, aQ, aR, aS, aT, k, aU, aV, s, t, u, aW, ac int32
	var aX, aY, g, aZ, a0, l, ad, a1, L, a2, a3, a4, a5, a6, N, a7 int32
	var a8, a9, c, ae, af, ba, bb, bc, bd, be, bf, bg, n, bh, bi, ag int32
	var O, o, bj, bk, ah, ai, aj, v, bl, ak, bm, bn, P, bo, h, al int32
	var bp, am, bq, d, p, br, bs, an, bt, w, bu, Q, x, bv, bw, bx int32
	var ao, R, ap, by, S, aq, bz, bA, T, bB, bC, bD, y, z, A, bE int32
	var bF, bG, bH, bI, bJ, U, bK, bL, bM, ar, as, bN, e, bO, bP, bQ int32
	var bR, at, au, bS, bT, V, bU, W, bV, bW, bX, bY, bZ, B, b0, b1 int32
	var b2, b3, i, X, av, aw, b4, b5, b6, b7, b8, b9, ca, Y, cb, cc int32
	var ax, ay, C, Z, cd, az, ce, cf, aa, cg, aA, ch, ci, aB, aC, cj int32
	var ck, cl, cm, cn, co, D, cp, cq, cr, cs, ct, E, F, G, H, cu int32
	var cv, cw, cx, cy, cz, q, cA, cB, cC int32
	I = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	r = l0
	f = l1
	J = l2
	ab = I
	K = I
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	k = I
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	t = J
	u = ab
l:
	aW = m.G1
	ac = 0
	if base.B2i32(aW == ac)|base.B2i32(k == ac) != 0 {
		goto m
	}
	g = K
n:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto o
	}
	l = base.B2i32(g == 0)
p:
	if l != 0 {
		goto q
	}
	ad = 1
r:
	if ad != 0 {
		goto s
	}
	au = l
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	V = f
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 3) != 0 {
		goto w
	}
x:
	ct = m.G1
	if ct == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = aI
	f = aM
	J = aJ
	ab = aK
	K = aL
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = H
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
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
	k = aT
	goto j
k:
	aV = m.G0
	s = aV - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = J
	t = s + 12
	u = s
	goto l
m:
	m.StepsLeft = b - 1
	aX = Fn7950(m, t)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		E = f
		F = t
		G = K
		H = 0
		goto a
	}
	g = aX
	goto n
o:
	l = t
	goto p
q:
	ad = aZ
	goto r
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	e = l
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	au = e
	goto t
z:
	L = 0
	a2 = m.G1
	if a2 == 2 {
		goto E
	}
	c = f
	ae = L
	af = L
F:
	ba = m.G1
	if ba == 2 {
		goto G
	}
	n = L
H:
	bh = m.G1
	if bh == 0 {
		goto I
	}
	O = ae
	o = af
J:
	bj = m.G1
	if bj|O == 0 {
		goto K
	}
	v = O
L:
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(n == ak) != 0 {
		goto M
	}
	P = c
N:
	bo = m.G1
	if bo == 0 {
		R = P
		ap = v
		goto O
	}
	h = P
	al = v
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	d = h
	p = al
c:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 1) != 0 {
		goto R
	}
	w = p
S:
	bu = m.G1
	if base.B2i32(bu == 0)&base.B2i32(w == 2) != 0 {
		S = d
		aq = w
		goto T
	}
	Q = d
	x = w
U:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(n == 2) != 0 {
		goto V
	}
	ao = Q
W:
	R = ao
	ap = x
O:
	by = m.G1
	if by == 0 {
		goto X
	}
	S = R
	aq = ap
T:
	bz = m.G1
	if bz == 0 {
		goto Y
	}
	T = S
Z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(n == 3) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	bN = m.G1
	if bN == as {
		E = f
		F = l
		G = g
		H = as
		goto a
	}
	e = ar
	goto A
E:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c = a7
	ae = a9
	af = a8
	goto F
b:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = A
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = o
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ar = 0
	goto e
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	n = bg
	goto H
I:
	bi = m.G0
	ag = bi - 16
	m.G0 = ag
	O = base.B2i32(c&255 == 14)
	o = ag
	goto J
K:
	bk = base.B2i32(c == 0)
	if c == 0 {
		d = c
		p = bk
		goto c
	}
	ah = c & 3
	if ah != 0 {
		d = c
		p = ah
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = base.B2i32(ai&31 != 20)
	if ai&31 != 20 {
		h = c
		al = aj
		goto P
	}
	v = aj
	goto L
M:
	m.StepsLeft = b - 1
	bm = Fn7925(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		y = c
		z = v
		A = 0
		goto b
	}
	P = bm
	goto N
Q:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = base.B2i32(am&31 != 5)
	if am&31 != 5 {
		d = h
		p = bq
		goto c
	}
	Q = h
	x = h
	goto U
R:
	m.StepsLeft = b - 1
	bs = Fn6089(m, d, 5, 16860535, 3377)
	a = m.M
	b = m.StepsLeft
	an = 1
	bt = m.G1
	if bt == an {
		y = d
		z = p
		A = an
		goto b
	}
	w = bs
	goto S
V:
	m.StepsLeft = b - 1
	bw = Fn7934(m, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		y = Q
		z = x
		A = 2
		goto b
	}
	ao = bw
	goto W
X:
	m.G0 = o + 16
	ar = R
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	bA = *(*int32)(unsafe.Add(a, _consts[16]))
	T = bA
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3986(m, T, 16860478, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		y = T
		z = aq
		A = 3
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn8720(m, r, e, g, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = f
		F = e
		G = g
		H = 2
		goto a
	}
	goto C
D:
	if e&1 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bR = Fn7938(m, e)
	a = m.M
	b = m.StepsLeft
	at = bR
ae:
	m.G0 = u + 16
	m.StepsLeft = b
	return at
ad:
	at = e<<8 | 14
	goto ae
u:
	bT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	V = bT
	goto v
w:
	W = 0
	bV = m.G1
	if bV == 2 {
		goto af
	}
	i = r
	X = V
	av = W
	aw = W
ag:
	b4 = m.G1
	if b4 == 2 {
		goto ah
	}
	Y = W
ai:
	cb = m.G1
	if cb == 0 {
		goto aj
	}
	C = av
	Z = aw
ak:
	cd = m.G1
	az = 0
	if base.B2i32(cd == az)|base.B2i32(Y == az) != 0 {
		goto al
	}
	aa = C
am:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(Y == 1) != 0 {
		goto an
	}
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
aq:
	cs = m.G1
	if cs == 1 {
		E = V
		F = au
		G = g
		H = 3
		goto a
	}
	goto x
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = b0
	X = b3
	av = b1
	aw = b2
	goto ag
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aC
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto aq
ah:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	Y = ca
	goto ai
aj:
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if cc&31 != 3 {
		goto d
	}
	ax = 41
	ay = 16976780
ar:
	C = ay
	Z = ax
	goto ak
d:
	ax = 40
	ay = 16976592
	goto ar
al:
	m.StepsLeft = b - 1
	ce = Fn7529(m, C, Z)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aB = C
		aC = 0
		goto f
	}
	aa = ce
	goto am
an:
	m.StepsLeft = b - 1
	Fn4114(m, aa, i, X)
	a = m.M
	b = m.StepsLeft
	aA = 1
	ch = m.G1
	if ch == aA {
		aB = aa
		aC = aA
		goto f
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, c, J, K, L, N, O, P, Q, l, n int32
	var o, f, t, i, j, R, S, T, U, V, W, X, p, Y, Z, d int32
	var u, q, g, aa, v, w, ab, ac, h, ad, ae, x, r, s, af, ag int32
	var y, ah, z, ai, A, B, C, D, aj, ak, al, am, an, ao, e, ap int32
	var aq, ar int32
	k = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	l = l0
	n = l1
	o = l2
	f = l3
	t = k
	i = k
	j = 3169
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	p = k
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	q = l
	g = t
g:
	aa = m.G1
	v = 0
	if base.B2i32(aa == v)|base.B2i32(p == v) != 0 {
		goto h
	}
	h = i
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	r = q
	s = j
k:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(p == 1) != 0 {
		goto l
	}
	z = f
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 28
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = J
	n = N
	o = O
	f = P
	t = Q
	i = L
	j = K
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 28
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
	p = X
	goto e
f:
	Z = m.G0
	d = Z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	u = f & 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	q = u
	g = d
	goto g
h:
	w = 0
	m.StepsLeft = b - 1
	ab = Fn6406(m, n, o, w, -1)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		A = q
		B = i
		C = j
		D = w
		goto a
	}
	h = ab
	goto i
j:
	if f&2 != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	r = g + 8
	s = x
	goto k
o:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae | 262144
	goto p
l:
	m.StepsLeft = b - 1
	ag = Fn8777(m, 4736, r, h, s)
	a = m.M
	b = m.StepsLeft
	y = 1
	ah = m.G1
	if ah == y {
		A = r
		B = h
		C = s
		D = y
		goto a
	}
	z = ag
	goto m
n:
	m.G0 = g + 32
	m.StepsLeft = b
	return z
}
func Fn8816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, J, K, L, N, O, d, P, Q, R, S, T, U, g, i, r int32
	var s, t, u, V, W, X, Y, Z, aa, ab, v, ac, w, x, ad, y int32
	var z, A, j, B, h, k, C, l, ae, af, D, c, n, ag, ah, ai int32
	var E, o, p, aj, F, G, ak, al, am, q, H, I, an, ao, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	_ = ak
	f = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	g = l0
	i = l1
	r = f
	s = f
	t = f
	u = f
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	v = f
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	z = g
	A = r
	j = s
	B = u
g:
	h = z
	k = A
	C = t
	l = B
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = m.G1
	if ae == 0 {
		goto i
	}
	c = k
	n = C
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	o = c
	p = n
l:
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(v == F) != 0 {
		goto m
	}
a:
	am = m.G1
	if am == 0 {
		goto n
	}
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = P
	i = Q
	r = R
	s = U
	t = S
	u = T
	goto c
q:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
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
	v = ab
	goto e
f:
	if g == 0 {
		goto r
	}
	w = g + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ad == 0 {
		goto s
	}
	y = 0
	z = y
	A = x
	j = w
	B = y
	goto g
r:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 1
i:
	af = *(*int32)(unsafe.Add(a, uint32(k+24)))
	D = *(*int32)(unsafe.Add(a, uint32(af+h)))
	c = D
	n = base.B2i32(D == 0)
	goto j
k:
	if n != 0 {
		goto a
	}
	if base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0 {
		goto a
	}
	if uint32(c-3904) < 144 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if c&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ai = Fn7938(m, c)
	a = m.M
	b = m.StepsLeft
	E = ai
u:
	o = E
	p = ah
	goto l
t:
	E = c<<8 | 14
	goto u
m:
	G = 0
	m.StepsLeft = b - 1
	ak = Fn4742(m, p, o, 4754, G)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto q
	}
	goto a
n:
	q = l + 1
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	an = base.B2i32(uint32(q) < uint32(I))
	if uint32(q) < uint32(I) {
		h = h + 4
		k = H
		C = an
		l = q
		goto h
	}
	goto o
p:
	m.StepsLeft = b
	return 1
}
func Fn8824(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, H, I, J, K, L, c, N, O, P, Q, R, S, d, g, q int32
	var r, s, t, T, U, V, W, X, Y, Z, o, aa, u, v, p, w int32
	var i, x, h, ab, ac, ad, j, ae, af, ag, k, ah, ai, l, aj, y int32
	var z, ak, al, A, am, B, C, an, D, ao, ap, aq, E, n, ar, as int32
	var F, G, at, au, av, aw, ax, ay, e, az, aA, aB int32
	_ = ak
	f = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	g = l1
	q = f
	r = f
	s = f
	t = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	o = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	p = q
	w = s
	i = t
h:
	x = r
	h = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = m.G1
	if ab == 0 {
		goto j
	}
	j = x
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = j
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	l = k
o:
	aj = m.G1
	y = 0
	if base.B2i32(aj == y)|base.B2i32(o == y) != 0 {
		goto p
	}
q:
	A = l
r:
	am = m.G1
	if am == 0 {
		goto s
	}
	C = A
t:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	E = h
x:
	n = E
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 24
	L = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = N
	g = O
	q = S
	r = P
	s = Q
	t = R
	goto d
b:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = G
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 24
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
	o = Z
	goto f
g:
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == g {
		goto a
	}
	p = d + 20
	w = v
	i = u
	goto h
j:
	ac = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = base.B2i32(ad&2147418113 == 1431633921)
	goto k
l:
	if j != 0 {
		C = j
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	k = base.B2i32(af&(ag^-1) == 0)
	goto m
n:
	if k != 0 {
		A = k
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = ai
	goto o
p:
	z = 0
	m.StepsLeft = b - 1
	ak = Fn8006(m, l, z)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		F = l
		G = z
		goto b
	}
	goto q
s:
	B = h + 28
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	n = B
	goto y
u:
	m.StepsLeft = b - 1
	Fn8780(m)
	a = m.M
	b = m.StepsLeft
	D = 1
	ao = m.G1
	if ao == D {
		F = C
		G = D
		goto b
	}
	goto v
w:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	E = aq
	goto x
z:
	as = base.B2i32(g != n)
	if g != n {
		x = as
		h = n
		goto i
	}
	goto a
	goto a
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, E, F, G, H, c, I, J, K, L, N, O, P, Q, f int32
	var e, g, h, i, j, p, s, R, S, T, U, V, W, X, q, Y int32
	var Z, k, t, aa, ab, ac, u, ad, l, v, w, ae, x, y, af, ag int32
	var r, ah, n, ai, aj, z, ak, A, al, B, C, am, an, ao, ap, aq int32
	var ar, d, as, at, au int32
	o = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	f = l0
	e = l1
	g = l2
	h = l3
	i = l4
	j = l5
	p = l6
	s = o
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	q = o
f:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto g
	}
	k = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t != 3 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	k = ac
	goto h
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 32
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = I
	e = J
	g = K
	h = L
	i = N
	j = O
	p = P
	s = Q
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 32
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
	q = X
	goto f
g:
	l = s
	v = o
j:
	if v != 0 {
		goto k
	}
	w = 1
l:
	if w != 0 {
		goto m
	}
	n = f
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(q == 1) != 0 {
		goto o
	}
	A = n
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	l = u
	v = base.B2i32(ad&1 == 0)
	goto j
r:
	u = 10
	goto b
i:
	if t == 2 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	u = aa
	goto b
k:
	w = Y
	goto l
m:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(q == x) != 0 {
		goto s
	}
	r = f
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	n = r
	goto n
s:
	y = 0
	m.StepsLeft = b - 1
	af = Fn8834(m, f, e, l, g, h, i, j, y)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		B = f
		C = y
		goto a
	}
	r = af
	goto t
u:
	m.StepsLeft = b
	return r
o:
	m.StepsLeft = b - 1
	aj = Fn8835(m, n, e, l, g, h, i, j, p)
	a = m.M
	b = m.StepsLeft
	z = 1
	ak = m.G1
	if ak == z {
		B = n
		C = z
		goto a
	}
	A = aj
	goto p
q:
	m.StepsLeft = b
	return A
}
func Fn8880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, c, K, L, N, O, P, Q, v, e, j int32
	var w, x, y, R, S, T, U, V, W, X, g, Y, Z, k, z, l int32
	var n, A, aa, B, o, p, h, q, ab, C, ac, ad, i, ae, af, D int32
	var ag, r, ah, ai, aj, E, s, t, u, ak, al, am, an, ao, ap, d int32
	var aq, ar, as int32
	f = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	v = l0
	e = l1
	j = l2
	w = f
	x = f
	y = f
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	g = f
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	o = v
	p = w
	h = x
	q = y
g:
	ab = m.G1
	C = 0
	if base.B2i32(ab == C)|base.B2i32(g == C) != 0 {
		goto h
	}
	i = o
i:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	r = e
k:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto l
	}
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = K
	e = Q
	j = L
	w = N
	x = O
	y = P
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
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
	g = X
	goto e
f:
	Z = m.G0
	k = Z - 16
	m.G0 = k
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	l = z + 8
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 28
	A = n + 32
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	o = B
	p = k
	h = l
	q = aa
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn7925(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		s = o
		t = e
		u = 0
		goto a
	}
	i = ac
	goto i
j:
	m.StepsLeft = b - 1
	af = Fn7925(m, j)
	a = m.M
	b = m.StepsLeft
	D = 1
	ag = m.G1
	if ag == D {
		s = i
		t = e
		u = D
		goto a
	}
	r = af
	goto k
l:
	m.StepsLeft = b - 1
	Fn8462(m, i, r)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		s = i
		t = r
		u = 2
		goto a
	}
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(E+4))) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = E - 28
	m.G0 = p + 16
	m.StepsLeft = b
	return 2
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, c, J, K, L, N, O, P, Q, i, j int32
	var k, u, v, w, x, R, S, T, U, V, W, X, g, Y, Z, l int32
	var y, n, o, z, aa, A, p, q, h, r, ab, B, ac, ad, f, ae int32
	var C, af, ag, ah, ai, D, s, t, aj, ak, al, am, an, ao, d, ap int32
	var aq, ar int32
	e = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	i = l0
	j = l1
	k = l2
	u = e
	v = e
	w = e
	x = e
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	g = e
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	p = u
	q = v
	h = w
	r = x
g:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(g == B) != 0 {
		goto h
	}
	f = p
i:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
k:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 2) != 0 {
		goto l
	}
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 28
	I = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = J
	j = Q
	k = K
	u = L
	v = N
	w = O
	x = P
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 28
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
	g = X
	goto e
f:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	n = y + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 28
	z = o + 32
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	p = A
	q = l
	h = n
	r = aa
	goto g
h:
	m.StepsLeft = b - 1
	ac = Fn7925(m, k)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		s = p
		t = 0
		goto a
	}
	f = ac
	goto i
j:
	m.StepsLeft = b - 1
	Fn8719(m, j, f)
	a = m.M
	b = m.StepsLeft
	C = 1
	af = m.G1
	if af == C {
		s = f
		t = C
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn8656(m, i, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		s = f
		t = 2
		goto a
	}
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(D+4))) = r
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 28
	m.G0 = q + 16
	m.StepsLeft = b
	return 2
}
func Fn8927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, B, C, D, E, c, F, G, H, I, J, K, i, j, d int32
	var p, q, r, L, N, O, P, Q, R, S, s, T, U, t, V, W int32
	var u, h, f, X, Y, v, Z, aa, ab, ac, w, ad, x, y, ae, af int32
	var k, l, n, ag, z, ah, ai, aj, ak, al, am, an, ao, e, ap, aq int32
	var ar int32
	var o int64
	g = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	i = l0
	j = l1
	d = l2
	p = g
	q = g
	r = g
b:
	L = m.G1
	if L == 2 {
		goto c
	}
	s = g
d:
	T = m.G1
	if T == 0 {
		goto e
	}
	k = p
	l = q
	n = r
f:
	ag = m.G1
	z = 0
	if base.B2i32(ag == z)|base.B2i32(s == z) != 0 {
		goto g
	}
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 24
	E = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = F
	j = G
	d = H
	p = K
	q = I
	r = J
	goto b
j:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
	m.StepsLeft = b
	return 0
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto d
e:
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = 8
	V = *(*int32)(unsafe.Add(a, uint32(U+t)))
	W = *(*int32)(unsafe.Add(a, uint32(V+t)))
	u = 16
	h = *(*int32)(unsafe.Add(a, uint32(W+u)))
	o = *(*int64)(unsafe.Add(a, uint32(h+u)))
	f = base.I32_wrap_i64(o)
	if f&1 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	w = 2
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = ac + (base.I32_wrap_i64(int64(uint64(o)>>56))^-1)<<(uint(w)%32) + (ad-int32(uint32(f)>>24))<<(uint(w)%32)
	y = base.I32_wrap_i64(int64(uint64(o)>>40)) & 255
l:
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	k = af
	l = y
	n = ae
	goto f
k:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(f+12)))
	v = 2
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = X + (Y^-1)<<(uint(v)%32) + (Z-aa)<<(uint(v)%32)
	y = ab
	goto l
g:
	m.StepsLeft = b - 1
	Fn8912(m, i, j, d, k, l, n)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto j
	}
	goto h
i:
	m.StepsLeft = b
	return 10
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, D, E, F, G, H, b, I, J, K, L, N, O, P, Q, R int32
	var S, T, g, s, c, h, t, u, v, w, x, y, z, U, V, W int32
	var X, Y, Z, aa, A, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, i int32
	var j, k, l, n, o, p, q, r, al, B, am, an, C, ao, ap, aq int32
	var ar, as, at, au, d, av, aw, ax int32
	e = 0
	D = m.G1
	if D == 2 {
		goto a
	}
	g = l0
	s = l1
	c = l2
	h = l3
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
	z = e
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	A = e
d:
	ab = m.G1
	if ab == 0 {
		goto e
	}
	i = s
	j = c
	k = t
	l = u
	n = v
	o = w
	p = x
	q = y
	r = z
f:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(A == B) != 0 {
		goto g
	}
	C = g
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 44
	H = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = I
	s = J
	c = K
	h = L
	t = T
	u = N
	v = O
	w = P
	x = Q
	y = R
	z = S
	goto b
j:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 44
	m.StepsLeft = f
	return 0
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	A = aa
	goto d
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+8)))
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+32)))
	i = ac
	j = ak
	k = aj
	l = ad
	n = ae
	o = af
	p = ag
	q = ah
	r = ai
	goto f
g:
	m.StepsLeft = f - 1
	am = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, k, j)
	a = m.M
	f = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto j
	}
	C = am
	goto h
i:
	m.StepsLeft = f
	return C
}
func Fn9038(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, S, T, U, V, W, p, X, Y, Z, e, y, z, aa, ab, ac int32
	var ad, ae, af, ag, q, ah, ai, aj, j, r, ak, k, al, am, an, c int32
	var d, f, A, ao, ap, aq, B, g, C, ar, l, as, D, at, au, av int32
	var aw, ax, E, ay, az, n, s, aA, t, aB, aC, aD, aE, aF, aG, aH int32
	var aI, F, aJ, aK, G, aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU int32
	var I, aV, u, aW, J, v, aX, aY, K, aZ, L, h, a0, a1, N, w int32
	var a2, a3, O, o, a4, P, Q, R, a5, a6, a7, a8, a9, ba, x, bb int32
	var bc, bd int32
	i = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	e = l0
	y = i
	z = i
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	q = i
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	j = y
	r = z
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	c = e
	d = j
	f = r
	A = i
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	g = d
	C = A
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	l = c
p:
	as = m.G1
	D = 0
	if base.B2i32(as == D)|base.B2i32(q == D) != 0 {
		goto q
	}
	u = g
r:
	aW = m.G1
	if aW == 0 {
		h = u
		goto b
	}
	J = l
	v = u
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	L = v
u:
	h = L
b:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	N = h
w:
	w = N
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	O = w
z:
	o = O
a:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e = X
	y = Y
	z = Z
	goto f
c:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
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
	q = ag
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	j = 0
	r = aj & 128
	goto j
k:
	if r != 0 {
		o = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+8)))
	al = base.B2i32(k == 0)
	if k == 0 {
		o = j
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+4)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	c = an
	d = am
	f = k
	A = al
	goto l
m:
	if c != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		g = B
		C = base.B2i32(B == c)
		goto n
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if ap&31 == 0 {
		w = d
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+36)))
	h = aq
	goto b
o:
	if C != 0 {
		J = c
		v = g
		goto s
	}
	l = (c - g) >> 2
	goto p
q:
	at = m.G1
	if at == 2 {
		goto B
	}
	n = f
	s = l
C:
	aA = m.G1
	if aA != 0 {
		goto D
	}
	t = s - 1
E:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto F
	}
	F = 0
G:
	if base.B2i32(aB == 0)|base.B2i32(F == 0) != 0 {
		goto H
	}
	G = n
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G1
	if aV == 1 {
		P = l
		Q = g
		R = 0
		goto c
	}
	u = I
	goto r
K:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	I = 0
	goto d
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = ay
	s = az
	goto C
D:
	t = s
	goto E
F:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = aI
	goto G
H:
	m.StepsLeft = b - 1
	aJ = Fn5667(m, n, t)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto K
	}
	G = aJ
	goto I
J:
	I = G
	goto d
t:
	m.StepsLeft = b - 1
	aY = Fn5667(m, f, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aZ = m.G1
	if aZ == K {
		P = J
		Q = v
		R = K
		goto c
	}
	L = aY
	goto u
v:
	if h != 0 {
		o = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = a1
	goto w
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	O = a3
	goto z
A:
	m.StepsLeft = b
	return o
}
func Fn9073(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, S, T, U, V, W, f, X, Y, Z, aa, ab, c, E, v, F int32
	var w, ac, ad, ae, af, ag, ah, ai, g, aj, G, l, x, ak, H, d int32
	var y, h, I, al, am, n, an, J, ao, ap, K, i, j, aq, L, ar int32
	var N, as, at, O, z, P, Q, A, B, R, C, au, av, o, aw, ax int32
	var ay, az, D, aA, aB, p, q, r, s, t, u, aC, aD, aE, aF, aG int32
	var aH, k, aI, aJ, aK int32
	e = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	E = e
	v = e
	F = e
	w = e
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	g = e
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	l = E
	x = F
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	H = l
j:
	d = H
	y = v
	h = x
	I = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = m.G1
	if al == 0 {
		goto l
	}
	n = I
m:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(g == J) != 0 {
		goto n
	}
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	i = y
	j = n
q:
	aq = m.G1
	L = 0
	if i&base.B2i32(aq == L) == L {
		goto r
	}
s:
	at = m.G1
	if at == 0 {
		goto t
	}
	P = d
	Q = h
u:
	A = P
	B = i
	R = Q
	C = j
v:
	au = m.G1
	if au == 0 {
		goto w
	}
	o = R
x:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	D = c
B:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = X
	E = Y
	v = ab
	F = Z
	w = aa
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
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 20
	m.StepsLeft = b
	return
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(G == 0)
	x = G
	goto h
i:
	if l != 0 {
		A = l
		B = v
		R = x
		C = w
		goto v
	}
	H = c + 16
	goto j
l:
	am = *(*int32)(unsafe.Add(a, uint32(d-4)))
	n = am
	goto m
n:
	m.StepsLeft = b - 1
	Fn4507(m, n)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = c
		q = d
		r = y
		s = h
		t = n
		u = 0
		goto a
	}
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	i = base.B2i32(K == 0)
	j = K
	goto q
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	goto s
D:
	m.StepsLeft = b - 1
	Fn4504(m, j)
	a = m.M
	b = m.StepsLeft
	N = 1
	as = m.G1
	if as == N {
		p = c
		q = d
		r = i
		s = h
		t = j
		u = N
		goto a
	}
	goto E
t:
	O = d + 12
	z = h - 1
	if z != 0 {
		d = O
		y = i
		h = z
		I = j
		goto k
	}
	P = O
	Q = z
	goto u
w:
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn4504(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = c
		q = A
		r = B
		s = o
		t = C
		u = 2
		goto a
	}
	goto z
A:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = az
	goto B
C:
	m.StepsLeft = b - 1
	Fn4504(m, D)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		p = D
		q = A
		r = B
		s = o
		t = C
		u = 3
		goto a
	}
	goto b
	goto b
}
func Fn9149(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, W, X, Y, Z, r, aa, ab, ac, c, f, B, ad, ae, af int32
	var ag, ah, ai, aj, k, ak, d, al, am, C, D, E, g, h, an, s int32
	var F, ao, G, ap, aq, ar, H, as, I, at, t, J, l, au, K, av int32
	var aw, ax, ay, az, L, aA, aB, n, N, aC, aD, aE, aF, aG, aH, aI int32
	var O, aJ, aK, o, aL, P, u, aM, aN, e, aO, Q, aP, R, aQ, aR int32
	var aS, aT, aU, aV, S, aW, aX, aY, T, U, aZ, v, a0, i, p, q int32
	var a1, a2, a3, w, x, y, z, a4, a5, a6, a7, a8, a9, A, ba, bb int32
	var bc int32
	j = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	f = j
	B = j
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	k = j
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	E = j
	g = f
	h = d
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(k == G) != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	l = c
s:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	v = l
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	i = v
	p = g
	q = h
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aa
	f = ac
	B = ab
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	k = aj
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		i = c
		p = f
		q = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&31 != 12 {
		i = c
		p = f
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	D = C & -2
	E = D
	g = C
	h = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 18090308 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4012(m, h, 18090308)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		w = c
		x = g
		y = h
		z = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	H = c + 20
	if g&1 != 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	I = as
B:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	t = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if uint32(t) <= 1073741823 {
		goto C
	}
	l = t
	goto s
A:
	I = H
	goto B
C:
	J = 1
	m.StepsLeft = b
	return t<<(uint(J)%32) | J
t:
	K = 0
	av = m.G1
	if av == 2 {
		goto D
	}
	n = l
	N = K
E:
	aC = m.G1
	if aC == 2 {
		goto F
	}
	O = K
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	o = N
I:
	aL = m.G1
	P = 0
	if base.B2i32(aL == P)|base.B2i32(O == P) != 0 {
		goto J
	}
	e = o
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = 1
	aZ = m.G1
	if aZ == U {
		w = l
		x = g
		y = h
		z = U
		goto b
	}
	v = T
	goto u
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aA
	N = aB
	goto E
M:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	T = 0
	goto c
F:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = aI
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aK
	goto I
J:
	u = 1
	m.StepsLeft = b - 1
	aM = Fn3245(m, o, u, u)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == u {
		goto M
	}
	e = aM
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = n
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = n
	goto O
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4013(m, i, 16834180)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		w = i
		x = p
		y = q
		z = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, y, z, A, B, C, c, D, E, F, G, H, I, J, h, j int32
	var k, l, n, q, o, K, L, N, O, P, Q, R, r, S, s, d int32
	var t, T, U, p, u, v, i, V, w, W, X, x, b, Y, Z, aa int32
	var ab, ac, ad, ae, af, e, ag, ah, ai int32
	var aj, ak int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	q = g
	o = g
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	r = g
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	d = q
	t = g
g:
	T = m.G1
	if T == 0 {
		goto h
	}
i:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(r == w) != 0 {
		goto j
	}
	x = d
k:
	b = x
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = D
	j = J
	k = F
	l = G
	n = H
	q = I
	o = E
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
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 28
	m.StepsLeft = f
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
	t = base.B2i32(s == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = U - p
	v = d + p
	i = (-12 - v) & 3
	if uint32(u) < uint32(i) {
		goto a
	}
	if !(uint32(u-i) < 28) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = i + p + 28
		b = i + (v + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	W = Fn9175(m, h, 28, 4)
	a = m.M
	f = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto n
	}
	x = W
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(o)
	Z = 9
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
	aj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	m.StepsLeft = f
	return b
}
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, y, z, A, B, C, c, D, E, F, G, H, I, J, h, j int32
	var k, l, n, q, o, K, L, N, O, P, Q, R, r, S, s, d int32
	var t, T, U, p, u, v, i, V, w, W, X, x, b, Y, Z, aa int32
	var ab, ac, ad, ae, af, e, ag, ah, ai int32
	var aj int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	q = g
	o = g
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	r = g
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	d = q
	t = g
g:
	T = m.G1
	if T == 0 {
		goto h
	}
i:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(r == w) != 0 {
		goto j
	}
	x = d
k:
	b = x
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = D
	j = J
	k = F
	l = G
	n = H
	q = I
	o = E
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
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 28
	m.StepsLeft = f
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
	t = base.B2i32(s == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = U - p
	v = d + p
	i = (-12 - v) & 3
	if uint32(u) < uint32(i) {
		goto a
	}
	if !(uint32(u-i) < 24) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = i + p + 24
		b = i + (v + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	W = Fn9175(m, h, 24, 4)
	a = m.M
	f = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto n
	}
	x = W
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(o)
	Z = 97
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
	aj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	m.StepsLeft = f
	return b
}
func Fn9279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, y, z, A, B, C, c, D, E, F, G, H, I, J, h, j int32
	var k, l, n, q, o, K, L, N, O, P, Q, R, r, S, s, d int32
	var t, T, U, p, u, v, i, V, w, W, X, x, b, Y, Z, aa int32
	var ab, ac, ad, ae, af, e, ag, ah, ai int32
	var aj, ak int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	q = g
	o = g
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	r = g
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	d = q
	t = g
g:
	T = m.G1
	if T == 0 {
		goto h
	}
i:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(r == w) != 0 {
		goto j
	}
	x = d
k:
	b = x
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = D
	j = J
	k = F
	l = G
	n = H
	q = I
	o = E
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
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 28
	m.StepsLeft = f
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
	t = base.B2i32(s == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = U - p
	v = d + p
	i = (-12 - v) & 3
	if uint32(u) < uint32(i) {
		goto a
	}
	if !(uint32(u-i) < 28) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = i + p + 28
		b = i + (v + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	W = Fn9175(m, h, 28, 4)
	a = m.M
	f = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto n
	}
	x = W
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(o)
	Z = 127
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
	aj = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	m.StepsLeft = f
	return b
}
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, y, z, A, B, C, c, D, E, F, G, H, I, J, h, j int32
	var k, l, n, q, o, K, L, N, O, P, Q, R, r, S, s, d int32
	var t, T, U, p, u, v, i, V, w, W, X, x, b, Y, Z, aa int32
	var ab, ac, ad, ae, af, e, ag, ah, ai int32
	var aj, ak int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	n = l4
	q = g
	o = g
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	r = g
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	d = q
	t = g
g:
	T = m.G1
	if T == 0 {
		goto h
	}
i:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(r == w) != 0 {
		goto j
	}
	x = d
k:
	b = x
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = D
	j = J
	k = F
	l = G
	n = H
	q = I
	o = E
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
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 28
	m.StepsLeft = f
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
	t = base.B2i32(s == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	u = U - p
	v = d + p
	i = (-12 - v) & 3
	if uint32(u) < uint32(i) {
		goto a
	}
	if !(uint32(u-i) < 28) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = i + p + 28
		b = i + (v + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = f - 1
	W = Fn9175(m, h, 28, 4)
	a = m.M
	f = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto n
	}
	x = W
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(o)
	Z = 140
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
	aj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	m.StepsLeft = f
	return b
}
func Fn9396(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, B, C, D, E, F, f, G, H, I, J, K, L, b, i, o int32
	var p, q, r, N, O, P, Q, R, S, T, s, U, t, u, V, W int32
	var g, c, v, j, k, X, Y, w, l, Z, x, y, aa, ab, z, n int32
	var ac, A, ad, ae, af, ag, ah, ai, aj, ak, h, al, am, an int32
	var ao int64
	e = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	b = l0
	i = l1
	o = e
	p = e
	q = e
	r = e
b:
	N = m.G1
	if N == 2 {
		goto c
	}
	s = e
d:
	U = m.G1
	if U == 0 {
		goto e
	}
	g = o
	c = p
	v = e
	j = q
	k = r
f:
	X = m.G1
	if X == 0 {
		goto g
	}
h:
	Z = m.G1
	x = 0
	if base.B2i32(Z == x)|base.B2i32(s == x) != 0 {
		goto i
	}
	z = g
j:
	n = z
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
m:
	m.StepsLeft = d
	return
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 24
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	K = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = G
	i = L
	o = H
	p = I
	q = J
	r = K
	goto b
n:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 24
	m.StepsLeft = d
	return
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = T
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	V = *(*int32)(unsafe.Add(a, uint32(b+432)))
	W = *(*int32)(unsafe.Add(a, uint32(b+424)))
	g = u
	c = W
	v = base.B2i32(u == 0)
	j = V
	k = t
	goto f
g:
	if v != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g+4)))
	w = g + 8
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(uint32(Y-l) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(w))) = c + l
		n = g + l + 12
		goto k
	}
o:
	goto h
i:
	y = 1
	m.StepsLeft = d - 1
	aa = Fn9175(m, k, c, y)
	a = m.M
	d = m.StepsLeft
	ab = m.G1
	if ab == y {
		goto n
	}
	z = aa
	goto j
l:
	if c != 0 {
		goto p
	}
q:
	A = b + 416
	ad = *(*int32)(unsafe.Add(a, uint32(b+424)))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	ae = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = ae
	ao = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = ao
	goto m
p:
	base.MemoryCopy(m, n, j, c)
	goto q
}
func Fn9641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, q, r, R, g, s, S, h, t, T, U, i, u, V, v int32
	var d, w, x, j, y, z, A, B, C, k, l, W, D, E, F, G int32
	var H, n, e, I, J, X, f, Y, K, Z, L, aa, N, O, P, Q int32
	var o int32
	p = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	if q < p {
		goto a
	}
	if l0+1 == l1 {
		i = p
		goto b
	}
	r = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	g = int32(*(*int8)(unsafe.Add(a, uint32(R|q<<8)+uint32(_consts[74]))))
	if g < 0 {
		goto e
	}
	if l0+2 == l1 {
		i = r
		goto b
	}
	s = 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	h = int32(*(*int8)(unsafe.Add(a, uint32(S|g<<8)+uint32(_consts[74]))))
	if h < 0 {
		goto f
	}
	t = l0 + 3
	if t == l1 {
		i = s
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T|h<<8)+uint32(_consts[74]))))
	if U != 255 {
		goto a
	}
	d = 4
c:
	w = -1
	x = int32(int64(w<<(uint(7-d)%32))^int64(w)) & c
	j = d - 1
	y = j & 3
	if y != 0 {
		goto g
	}
	G = l0
	H = j
	n = x
h:
	if uint32(d-2) < 3 {
		o = n
		goto d
	}
	e = G + 4
	I = H
	J = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	K = 12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	L = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	N = X&f | ((Y&f|(J<<(uint(K)%32)|Z&f<<(uint(L)%32)))<<(uint(K)%32) | aa&f<<(uint(L)%32))
	O = 4
	P = I - O
	if P != 0 {
		e = e + O
		I = P
		J = N
		goto i
	}
	o = N
d:
	m.StepsLeft = b
	return o
a:
	if uint32(c) < 254 {
		o = c
		goto d
	}
	if c == 254 {
		goto j
	}
	Q = -1
k:
	m.StepsLeft = b
	return Q
b:
	u = 2
	V = *(*int32)(unsafe.Add(a, uint32(c<<(uint(u)%32))+uint32(_consts[75])))
	v = i - V
	if v < u {
		goto a
	}
	d = v
	goto c
e:
	if g != -1 {
		goto a
	}
	d = 2
	goto c
f:
	if h == -1 {
		d = 3
		goto c
	}
	goto a
g:
	z = l0
	A = j
	B = x
	C = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 1
	l = z + k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = W&63 | B<<6
	E = A - k
	F = C - k
	if F != 0 {
		z = l
		A = E
		B = D
		C = F
		goto l
	}
	G = l
	H = E
	n = D
	goto h
j:
	Q = -2
	goto k
}
func Fn9693(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, i, y, c, z, A, B, C, D, E, F, j int32
	var G, H, k, I, l, J, K, L, N, O, n, P, d, Q, R, S int32
	var T, U, V, W, X, o, Y, Z, p, aa, ab, ac, ad, ae, af, ag int32
	var q, ah, ai, aj, r, ak, e, al, g, am, an, ao, ap, aq, ar, as int32
	var s, at, au, av int32
	var aw, f, ax, h int64
	t = m.G1
	if t == 2 {
		goto c
	}
	c = l0
	f = l1
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	j = 0
f:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto g
	}
	k = base.B2i32(0 <= f)
h:
	if G|k == 0 {
		goto i
	}
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(j == l) != 0 {
		goto j
	}
	e = c
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	g = e
a:
	am = m.G1
	if am == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int64)(unsafe.Add(a, uint32(i)+4))
	c = y
	f = aw
	goto d
n:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = f
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	m.StepsLeft = b
	return 0
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	j = F
	goto f
g:
	k = 0
	goto h
i:
	g = 28
	goto a
j:
	J = m.G1
	if J == 2 {
		goto o
	}
	d = c
	h = f
p:
	Q = m.G1
	R = m.G1
	if R == 2 {
		goto q
	}
	o = 0
r:
	if base.B2i32(Q == 0)|base.B2i32(o == 0) != 0 {
		goto s
	}
	p = d
t:
	aa = m.G1
	if aa == 0 {
		r = p & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = m.G1
	if ak == 1 {
		goto n
	}
	e = r
	goto k
o:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int64)(unsafe.Add(a, uint32(n)+4))
	d = P
	h = ax
	goto p
u:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
	r = 0
	goto b
q:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	o = X
	goto r
s:
	m.StepsLeft = b - 1
	Y = m.Wasi_snapshot_preview1.Fd_filestat_set_size(m, d, h)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto u
	}
	p = Y
	goto t
l:
	if e != 0 {
		g = e
		goto a
	}
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[51])) = g
	m.StepsLeft = b
	return -1
}
func Fn9717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, O, P, Q, R, S, u, T, U, k, f, V, W, X, Y, Z int32
	var aa, ab, ac, v, ad, ae, af, ag, ah, l, ai, aj, ak, g, w, c int32
	var al, am, an, ao, ap, aq, ar, x, as, at, h, au, i, av, y, j int32
	var aw, n, d, z, A, B, C, o, D, E, F, p, G, H, ax, e int32
	var I, q, ay, J, az, aA, K, aB, aC, aD, aE, aF, aG, aH, r, aI int32
	var aJ, aK, L, aL, s, aM, aN, aO, aP, aQ, aR, aS, N, aT, aU, aV int32
	t = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	k = l0
	f = l1
e:
	V = m.G1
	W = m.G1
	if W == 2 {
		goto f
	}
	v = 0
g:
	if base.B2i32(V == 0)|base.B2i32(v == 0) != 0 {
		goto h
	}
	s = f
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = T
	f = U
	goto e
k:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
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
	v = ac
	goto g
h:
	ad = m.G1
	if ad == 2 {
		goto l
	}
	g = k
	w = t
	c = f
m:
	al = m.G1
	if al == 2 {
		goto n
	}
	x = t
o:
	as = m.G1
	if as == 0 {
		goto p
	}
	q = w
q:
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(x == J) != 0 {
		goto r
	}
	K = g
s:
	aB = m.G1
	if aB == 0 {
		L = K & 65535
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = m.G1
	if aL == 1 {
		goto k
	}
	s = L
	goto i
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g = ai
	w = ak
	c = aj
	goto m
t:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = q
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	L = 0
	goto c
n:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto o
p:
	if c&3 == 0 {
		d = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 0 {
		goto u
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if au == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if av == 0 {
		e = i
		goto b
	}
	y = 3
	j = c + y
	if j&y == 0 {
		d = j
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw == 0 {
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
	z = d - 5
	A = d - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto v
	}
	F = C
	p = o
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax != 0 {
		F = H
		p = p + G
		goto w
	}
	e = H
b:
	I = e - c
x:
	q = I
	goto q
u:
	I = 0
	goto x
r:
	m.StepsLeft = b - 1
	az = m.Wasi_snapshot_preview1.Path_remove_directory(m, g, c, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto t
	}
	K = az
	goto s
j:
	if s != 0 {
		*(*int32)(unsafe.Add(a, _consts[51])) = s
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn9789(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
