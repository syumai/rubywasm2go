package p144

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p134"
	"math"
	"unsafe"
)

func Fn154(m *base.Module, l0 int32) int32 {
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
	if s == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	aL = Fn3252(m, o, u, u)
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
	Fn4020(m, i, 16868816)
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
func Fn165(m *base.Module, l0 int32) int32 {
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
	if s == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	aL = Fn3252(m, o, u, u)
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
	Fn4020(m, i, 16868816)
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
func Fn167(m *base.Module, l0 int32) int32 {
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
	if s == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	aL = Fn3252(m, o, u, u)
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
	Fn4020(m, i, 16868816)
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
func Fn218(m *base.Module, l0 int32) {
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
	Fn9849(m, f)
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
	Fn9849(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9849(m, u)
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
	Fn9849(m, l)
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
	Fn9849(m, n)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn9849(m, o)
	a = m.M
	b = m.StepsLeft
	goto D
r:
	m.StepsLeft = b - 1
	Fn9849(m, r)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	Fn9849(m, s)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16868466
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(d))) = 16789877
	i = d
	goto J
K:
	m.StepsLeft = b - 1
	ai = Fn9809(m, 18694048, 17011899, i)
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
func Fn229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, C, D, E, F, e, G, H, I, J, v, d, w, f, K int32
	var L, N, O, P, Q, R, g, S, T, x, U, c, h, V, y, W int32
	var X, n, Y, i, Z, aa, j, ab, z, ac, ad, o, ae, p, q, af int32
	var ag, ah, ai, A, r, s, t, u, aj, ak, al, am, an, ao, k, ap int32
	var aq, ar int32
	l = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	v = l0
	d = l1
	w = l
	f = l
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	g = l
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	c = v
	h = w
g:
	V = m.G1
	y = 0
	if base.B2i32(V == y)|base.B2i32(g == y) != 0 {
		goto h
	}
	n = h
i:
	Y = m.G1
	if Y != 0 {
		goto j
	}
	i = n & -3
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	j = d
m:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	o = j
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	p = i
	q = f
s:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	ah = m.G1
	if ah == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = G
	d = J
	w = H
	f = I
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = u
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	g = R
	goto e
f:
	T = m.G0
	x = T - 16
	m.G0 = x
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	c = x
	h = U
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn6075(m, d, h)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		r = d
		s = h
		t = f
		u = 0
		goto a
	}
	n = W
	goto i
j:
	i = n
	goto k
l:
	if i != 0 {
		o = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16832027
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	j = aa
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16970428, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ac = m.G1
	if ac == z {
		r = j
		s = i
		t = f
		u = z
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = c + 12
	q = c + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn350(m, o, float64(1), p, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		r = o
		s = p
		t = q
		u = 2
		goto a
	}
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	if ai&3 != 0 {
		goto w
	}
	A = 6
x:
	m.StepsLeft = b
	return A
w:
	A = 0
	goto x
}
func Fn411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, T, U, V, W, X, n, Y, Z, aa, f, z, A, ab, ac, ad int32
	var ae, af, ag, ah, g, ai, aj, B, ak, c, C, D, al, h, E, o int32
	var i, am, F, G, an, ao, ap, aq, ar, p, as, at, au, j, q, H int32
	var av, aw, ax, ay, az, aA, aB, I, aC, aD, r, aE, J, aF, aG, K int32
	var aH, aI, aJ, aK, aL, aM, aN, s, aO, aP, aQ, L, aR, t, aS, N int32
	var k, aT, aU, d, aV, O, aW, aX, P, aY, u, aZ, l, a0, a1, Q int32
	var a2, a3, R, S, a4, v, w, x, a5, a6, a7, a8, a9, ba, y, bb int32
	var bc, bd int32
	e = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	f = l0
	z = e
	A = e
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	g = e
f:
	ai = m.G1
	if ai != 0 {
		goto g
	}
	aj = m.G0
	B = aj - 16
	m.G0 = B
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = B
	C = 1
	D = base.B2i32(ak&128 == 0)
h:
	al = m.G1
	if D|al == 0 {
		goto i
	}
	o = f
	i = C
j:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(g == F) != 0 {
		goto k
	}
	t = o
l:
	aS = m.G1
	if aS == 0 {
		S = t
		goto m
	}
	N = t
	k = i
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	d = N
p:
	aV = m.G1
	if d != 0 {
		goto q
	}
	O = 1
r:
	if O != 0 {
		goto s
	}
	l = d
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	R = l
x:
	S = R
m:
	a4 = m.G1
	if a4 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = Y
	z = aa
	A = Z
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = x
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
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
	g = ah
	goto f
g:
	c = z
	C = A
	D = e
	goto h
i:
	h = *(*int32)(unsafe.Add(a, uint32(f)+32))
	E = base.B2i32(h&1 == 0)
	if h&1 == 0 {
		N = E
		k = h
		goto n
	}
	o = E
	i = h
	goto j
k:
	G = 0
	an = m.G1
	if an == 2 {
		goto z
	}
	j = i
	q = 2000000001
	H = G
A:
	av = m.G1
	if av == 2 {
		goto B
	}
	I = G
C:
	aC = m.G1
	if aC == 0 {
		goto D
	}
	r = H
E:
	aE = m.G1
	J = 0
	if base.B2i32(aE == J)|base.B2i32(I == J) != 0 {
		goto F
	}
	K = j
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aR = m.G1
	if aR == 1 {
		v = o
		w = i
		x = 0
		goto a
	}
	t = L
	goto l
z:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	j = as
	q = at
	H = au
	goto A
I:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 12
	L = 0
	goto b
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	I = aB
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	r = aD
	goto E
F:
	m.StepsLeft = b - 1
	aF = Fn6870(m, r, j, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto I
	}
	K = aF
	goto G
H:
	L = K
	goto b
o:
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	d = aU
	goto p
q:
	O = aV
	goto r
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
	u = d
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
M:
	l = u
	goto t
J:
	m.StepsLeft = b - 1
	aX = Fn7939(m, 16835376, 3)
	a = m.M
	b = m.StepsLeft
	P = 1
	aY = m.G1
	if aY == P {
		v = d
		w = k
		x = P
		goto a
	}
	u = aX
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[3])) = u
	goto M
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2000000001
	goto v
w:
	Q = 1
	m.StepsLeft = b - 1
	a2 = Fn8625(m, k, l, Q, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == Q {
		v = l
		w = k
		x = 2
		goto a
	}
	R = a2
	goto x
y:
	m.G0 = c + 16
	m.StepsLeft = b
	return S
}
func Fn477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, S, T, U, V, W, y, X, Y, d, c, Z, aa, ab, ac, ad int32
	var ae, af, n, ag, z, h, ah, ai, aj, o, A, ak, p, al, am, B int32
	var an, C, D, E, ao, ap, q, aq, f, ar, F, as, at, au, av, aw int32
	var i, ax, ay, az, aA, r, s, t, G, aB, aC, aD, aE, aF, aG, aH int32
	var u, aI, aJ, g, j, k, e, aK, H, aL, aM, aN, aO, v, aP, w int32
	var aQ, aR, I, aS, J, K, aT, aU, aV, aW, aX, aY, l, aZ, a0, a1 int32
	var L, N, a2, O, a3, P, Q, a4, a5, a6, a7, a8, a9, R, ba, bb int32
	var bc int32
	x = 0
	S = m.G1
	if S == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Z = m.G1
	if Z == 2 {
		goto k
	}
	n = x
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	h = x
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
	f = q
a:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	O = f
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 8
	W = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = X
	c = Y
	goto j
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(R))) = P
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	m.StepsLeft = b
	return 0
k:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	n = af
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&31 != 12 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = aj & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17212784 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ak & 31
	al = base.B2i32(p == 10)
	if h|al == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	B = am & 31
	goto f
q:
	D = 0
	E = 1
	m.StepsLeft = b - 1
	ao = Fn522(m, d, c, D, E)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == E {
		P = d
		Q = D
		goto c
	}
	q = ao
	goto r
s:
	m.StepsLeft = b
	return q
t:
	F = 0
	as = m.G1
	if as == 2 {
		goto x
	}
	r = f
	s = c
	t = 43
	G = F
y:
	aB = m.G1
	if aB == 2 {
		goto z
	}
	u = F
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	j = r
	k = s
	e = G
C:
	aK = m.G1
	H = 0
	if base.B2i32(aK == H)|base.B2i32(u == H) != 0 {
		goto D
	}
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	v = j
G:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	I = k
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = 1
	a2 = m.G1
	if a2 == N {
		P = f
		Q = N
		goto c
	}
	O = L
	goto u
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = ax
	s = ay
	t = az
	G = aA
	goto y
h:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = K
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	L = 0
	goto g
z:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	u = aH
	goto A
B:
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn5883(m, j, k)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		J = j
		K = 0
		goto h
	}
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aO
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aQ = Fn8625(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == w {
		J = v
		K = w
		goto h
	}
	I = aQ
	goto I
J:
	m.G0 = e + 16
	L = I
	goto g
v:
	m.StepsLeft = b
	return O
}
func Fn478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, y, W, X, d, c, Y, Z, aa, ab, ac int32
	var ad, ae, n, af, z, h, ag, ah, ai, o, A, aj, p, ak, al, B int32
	var am, C, D, an, ao, q, ap, f, aq, E, ar, as, at, au, av, i int32
	var aw, ax, ay, az, r, s, t, F, aA, aB, aC, aD, aE, aF, aG, u int32
	var aH, aI, g, j, k, e, aJ, G, aK, aL, aM, aN, v, aO, w, aP int32
	var aQ, H, aR, I, J, aS, aT, aU, aV, aW, aX, l, aY, aZ, a0, K int32
	var L, a1, N, a2, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	x = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = x
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = x
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	f = q
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	N = f
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = W
	c = X
	goto j
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17212784 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aj & 31
	ak = base.B2i32(p == 10)
	if h|ak == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	goto f
q:
	D = 0
	m.StepsLeft = b - 1
	an = Fn522(m, d, c, D, -1)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		O = d
		P = D
		goto c
	}
	q = an
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = f
	s = c
	t = 45
	F = E
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	u = E
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(u == G) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	v = j
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	H = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 1
	a1 = m.G1
	if a1 == L {
		O = f
		P = L
		goto c
	}
	N = K
	goto u
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = aw
	s = ax
	t = ay
	F = az
	goto y
h:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	K = 0
	goto g
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto A
B:
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn5883(m, j, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = j
		J = 0
		goto h
	}
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aN
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn8625(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		I = v
		J = w
		goto h
	}
	H = aP
	goto I
J:
	m.G0 = e + 16
	K = H
	goto g
v:
	m.StepsLeft = b
	return N
}
func Fn480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, y, W, X, d, c, Y, Z, aa, ab, ac int32
	var ad, ae, n, af, z, h, ag, ah, ai, o, A, aj, p, ak, al, B int32
	var am, C, D, an, ao, q, ap, f, aq, E, ar, as, at, au, av, i int32
	var aw, ax, ay, az, r, s, t, F, aA, aB, aC, aD, aE, aF, aG, u int32
	var aH, aI, g, j, k, e, aJ, G, aK, aL, aM, aN, v, aO, w, aP int32
	var aQ, H, aR, I, J, aS, aT, aU, aV, aW, aX, l, aY, aZ, a0, K int32
	var L, a1, N, a2, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	x = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = x
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = x
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	f = q
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	N = f
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = W
	c = X
	goto j
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17212784 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aj & 31
	ak = base.B2i32(p == 10)
	if h|ak == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	goto f
q:
	D = 0
	m.StepsLeft = b - 1
	an = Fn523(m, d, c, D)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		O = d
		P = D
		goto c
	}
	q = an
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = f
	s = c
	t = 42
	F = E
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	u = E
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(u == G) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	v = j
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	H = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 1
	a1 = m.G1
	if a1 == L {
		O = f
		P = L
		goto c
	}
	N = K
	goto u
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = aw
	s = ax
	t = ay
	F = az
	goto y
h:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	K = 0
	goto g
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto A
B:
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn5883(m, j, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = j
		J = 0
		goto h
	}
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aN
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn8625(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		I = v
		J = w
		goto h
	}
	H = aP
	goto I
J:
	m.G0 = e + 16
	K = H
	goto g
v:
	m.StepsLeft = b
	return N
}
func Fn481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, R, S, T, U, V, y, W, X, d, c, Y, Z, aa, ab, ac int32
	var ad, ae, n, af, z, h, ag, ah, ai, o, A, aj, p, ak, al, B int32
	var am, C, D, an, ao, q, ap, f, aq, E, ar, as, at, au, av, i int32
	var aw, ax, ay, az, r, s, t, F, aA, aB, aC, aD, aE, aF, aG, u int32
	var aH, aI, g, j, k, e, aJ, G, aK, aL, aM, aN, v, aO, w, aP int32
	var aQ, H, aR, I, J, aS, aT, aU, aV, aW, aX, l, aY, aZ, a0, K int32
	var L, a1, N, a2, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	x = 0
	R = m.G1
	if R == 2 {
		goto i
	}
	d = l0
	c = l1
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	n = x
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	h = x
n:
	ag = m.G1
	if ag == 0 {
		goto o
	}
p:
	am = m.G1
	C = 0
	if base.B2i32(am == C)|base.B2i32(n == C) != 0 {
		goto q
	}
	q = d
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	f = q
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	N = f
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = W
	c = X
	goto j
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	m.StepsLeft = b
	return 0
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = ae
	goto l
m:
	z = 0
	h = base.B2i32(c == z) | base.B2i32(c&3 != z)
	goto n
o:
	if h != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&31 != 12 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai & -2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17212784 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if A != 0 {
		o = A
		goto w
	}
d:
	if c&1 != 0 {
		goto b
	}
	if c == 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = aj & 31
	ak = base.B2i32(p == 10)
	if h|ak == 0 {
		B = p
		goto f
	}
	if p != 10 {
		f = d
		goto a
	}
b:
	goto p
f:
	switch B - 4 {
	case 0, 11:
		goto b
	default:
		f = d
		goto a
	}
e:
	if h != 0 {
		f = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	B = al & 31
	goto f
q:
	D = 1
	m.StepsLeft = b - 1
	an = Fn524(m, d, c, D)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == D {
		O = d
		P = 0
		goto c
	}
	q = an
	goto r
s:
	m.StepsLeft = b
	return q
t:
	E = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	r = f
	s = c
	t = 47
	F = E
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	u = E
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	j = r
	k = s
	e = F
C:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(u == G) != 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	v = j
G:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(u == 1) != 0 {
		goto H
	}
	H = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	L = 1
	a1 = m.G1
	if a1 == L {
		O = f
		P = L
		goto c
	}
	N = K
	goto u
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = aw
	s = ax
	t = ay
	F = az
	goto y
h:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	K = 0
	goto g
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto A
B:
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	j = g + 12
	k = g + 8
	e = g
	goto C
D:
	m.StepsLeft = b - 1
	Fn5883(m, j, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		I = j
		J = 0
		goto h
	}
	goto E
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = aN
	goto G
H:
	w = 1
	m.StepsLeft = b - 1
	aP = Fn8625(m, v, t, w, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == w {
		I = v
		J = w
		goto h
	}
	H = aP
	goto I
J:
	m.G0 = e + 16
	K = H
	goto g
v:
	m.StepsLeft = b
	return N
}
func Fn503(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ak, al, am, an, ao, e, ap, aq, ar, as, at, h, C, s, D int32
	var E, au, av, aw, ax, ay, az, aA, t, aB, aC, u, i, j, k, aD int32
	var F, G, H, aE, aF, I, J, l, v, n, aG, aH, K, L, N, O int32
	var w, P, o, Q, R, S, p, aI, x, aJ, aK, aL, aM, aN, y, aO int32
	var aP, aQ, f, T, U, aR, aS, aT, aU, aV, aW, aX, V, aY, W, aZ int32
	var q, r, a0, X, z, a1, a2, c, a3, A, Y, a4, Z, aa, a5, a6 int32
	var a7, a8, a9, ba, B, bb, bc, bd, ab, ac, be, ad, ae, bf, af, ag int32
	var ah, ai, aj, bg, bh, bi, bj, bk, bl, g, bm, bn, bo int32
	d = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	h = l0
	C = d
	s = d
	D = d
	E = d
d:
	au = m.G1
	if au == 2 {
		goto e
	}
	t = d
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	i = C
	j = D
	k = E
h:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(t == F) != 0 {
		goto i
	}
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	l = h
	v = s
	n = j
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	S = l
	p = i
n:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
	ad = p
p:
	ae = ad
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = ap
	C = aq
	s = at
	D = ar
	E = as
	goto d
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = aj
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ah
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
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
	t = aA
	goto f
g:
	aC = m.G0
	u = aC - 16
	m.G0 = u
	i = 0
	j = u + 8
	k = u
	goto h
i:
	G = 0
	H = 1
	m.StepsLeft = b - 1
	Fn520(m, j, h, G, H)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == H {
		af = h
		ag = i
		ah = s
		ai = j
		aj = G
		goto a
	}
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	l = I
	v = base.B2i32(J == 0)
	n = J
	goto l
m:
	if v == 0 {
		goto s
	}
	Q = i
t:
	R = 1
	ae = Q<<(uint(R)%32) | R
	goto q
u:
	S = P
	p = o
	goto n
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = aH * 9
	if uint32(n) <= 99999999 {
		goto v
	}
	P = l
	o = K
w:
	if o+1073741824 < 0 {
		goto u
	}
	Q = o
	goto t
v:
	L = 100000000
	N = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N - 1
	w = base.I32_div_u_s(L, int32(10))
	if uint32(n) < uint32(w) {
		L = w
		N = O
		goto x
	}
	P = w
	o = O
	goto w
o:
	x = 0
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	f = p
	T = x
	U = x
z:
	aR = m.G1
	if aR == 2 {
		goto A
	}
	V = x
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	q = T
	r = U
D:
	a0 = m.G1
	X = 0
	if base.B2i32(a0 == X)|base.B2i32(V == X) != 0 {
		goto E
	}
	c = q
F:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = 1
	be = m.G1
	if be == ac {
		af = S
		ag = p
		ah = v
		ai = n
		aj = ac
		goto a
	}
	ad = ab
	goto p
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f = aO
	T = aP
	U = aQ
	goto z
H:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
	ab = 0
	goto b
A:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	V = aX
	goto B
C:
	W = f >> 31
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aZ
	r = W ^ f - W
	goto D
E:
	z = 1
	m.StepsLeft = b - 1
	a1 = Fn3252(m, q, z, z)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == z {
		goto H
	}
	c = a1
	goto F
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&16384 != 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = r
	Z = A
	aa = 1
J:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aa
	if f < 0 {
		goto K
	}
L:
	ab = c
	goto b
I:
	Y = A&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = Y
	aa = r
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z & -8193
	goto L
r:
	m.G0 = k + 16
	m.StepsLeft = b
	return ae
}
func Fn565(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, au, av, aw, ax, ay, w, az, aA, aB, k, H, x, aC, aD, aE int32
	var aF, aG, aH, aI, h, aJ, aK, I, f, aL, J, K, aM, aN, aO, aP int32
	var aQ, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, L, a0, N, a1, a2 int32
	var O, P, a3, Q, a4, a5, R, l, a6, a7, a8, a9, ba, bb, S, bc int32
	var bd, be, bf, bg, T, bh, n, bi, bj, g, bk, U, bl, V, bm, y int32
	var bn, o, bo, z, bp, bq, br, bs, bt, W, bu, bv, p, X, bw, bx int32
	var by, bz, bA, bB, bC, Y, bD, Z, d, aa, bE, bF, bG, ab, bH, bI int32
	var A, bJ, ac, bK, bL, bM, bN, bO, bP, bQ, ad, bR, bS, bT, ae, bU int32
	var af, bV, bW, ag, i, ah, bX, ai, bY, B, bZ, b0, b1, b2, b3, C int32
	var b4, b5, b6, j, aj, ak, b7, b8, b9, ca, cb, cc, cd, al, ce, am int32
	var cf, q, r, cg, an, D, ch, ci, e, cj, E, ao, ck, ap, aq, cl int32
	var cm, cn, co, cp, cq, F, cr, cs, ct, ar, cu, as, at, cv, s, t int32
	var u, cw, cx, cy, cz, cA, cB, G, cC, cD, cE int32
	v = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	k = l0
	H = v
	x = v
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = v
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	f = H
l:
	aL = m.G1
	J = 0
	if base.B2i32(aL == J)|base.B2i32(h == J) != 0 {
		goto m
	}
	n = k
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	g = x
p:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	y = n
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	o = y
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	af = o
v:
	bV = m.G1
	if bV != 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	i = ag
	ah = base.B2i32(ag+1073741824 < 0)
x:
	bX = m.G1
	if ah|bX == 0 {
		goto y
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	as = i
A:
	at = as
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = az
	H = aB
	x = aA
	goto h
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = u
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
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
	I = aK - 16
	m.G0 = I
	f = I
	goto l
m:
	K = 0
	aM = m.G1
	if aM == 2 {
		goto D
	}
	c = k
E:
	aT = m.G1
	if aT == 2 {
		goto F
	}
	L = K
G:
	a0 = m.G1
	if a0 != 0 {
		goto H
	}
	N = base.B2i32(c == 0)
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
K:
	a3 = m.G1
	Q = 0
	if base.B2i32(a3 == Q)|base.B2i32(L == Q) != 0 {
		goto L
	}
	R = c
M:
	l = R
b:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = m.G1
	if bh == 1 {
		s = k
		t = x
		u = 0
		goto a
	}
	n = T
	goto n
D:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	c = aS
	goto E
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + S
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + S
	T = 0
	goto c
F:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	L = aZ
	goto G
H:
	N = K
	goto I
J:
	if N != 0 {
		l = c
		goto b
	}
	if c&3 != 0 {
		l = c
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	O = a2 & 31
	if int32(1)<<(uint(O)%32)&1098768 != 0 {
		goto P
	}
	P = 0
Q:
	if P != 0 {
		l = c
		goto b
	}
	goto K
P:
	P = base.B2i32(uint32(O) <= 20)
	goto Q
L:
	m.StepsLeft = b - 1
	a4 = Fn6064(m, c, 2)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto O
	}
	R = a4
	goto M
N:
	T = l
	goto c
o:
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	g = bj
	goto p
q:
	U = 0
	m.StepsLeft = b - 1
	bl = Fn8625(m, n, g, U, U)
	a = m.M
	b = m.StepsLeft
	V = 1
	bm = m.G1
	if bm == V {
		s = n
		t = g
		u = V
		goto a
	}
	y = bl
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	o = f + 12
	goto t
u:
	z = 0
	bp = m.G1
	if bp == 2 {
		goto R
	}
	p = o
	X = z
S:
	bw = m.G1
	if bw == 2 {
		goto T
	}
	Y = z
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	d = X
	aa = z
W:
	bE = m.G1
	if bE == 0 {
		goto X
	}
Y:
	bG = m.G1
	ab = 0
	if base.B2i32(bG == ab)|base.B2i32(Y == ab) != 0 {
		goto Z
	}
	A = d
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
ac:
	ac = A
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		s = o
		t = g
		u = 2
		goto a
	}
	af = ae
	goto v
R:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = bu
	X = bv
	goto S
af:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	ae = 0
	goto d
T:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	Y = bC
	goto U
V:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	d = Z
	aa = base.B2i32(Z == 0)
	goto W
X:
	if aa != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF&31 == 5 {
		ac = d
		goto ad
	}
e:
	goto Y
Z:
	m.StepsLeft = b - 1
	bH = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto af
	}
	A = bH
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto ac
ae:
	ae = ac
	goto d
w:
	i = af
	ah = g
	goto x
y:
	ai = 1
	at = i<<(uint(ai)%32) | ai
	goto B
z:
	B = 0
	bZ = m.G1
	if bZ == 2 {
		goto ag
	}
	j = i
	aj = B
	ak = B
ah:
	b7 = m.G1
	if b7 == 2 {
		goto ai
	}
	al = B
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	q = aj
	r = ak
al:
	cg = m.G1
	an = 0
	if base.B2i32(cg == an)|base.B2i32(al == an) != 0 {
		goto am
	}
	e = q
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cu = m.G1
	if cu == 1 {
		s = i
		t = g
		u = 3
		goto a
	}
	as = ar
	goto A
ag:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	j = b4
	aj = b5
	ak = b6
	goto ah
ap:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	ar = 0
	goto f
ai:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	al = cd
	goto aj
ak:
	am = j >> 31
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	q = cf
	r = am ^ j - am
	goto al
am:
	D = 1
	m.StepsLeft = b - 1
	ch = Fn3252(m, q, D, D)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == D {
		goto ap
	}
	e = ch
	goto an
ao:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E&16384 != 0 {
		goto aq
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	ap = E
	aq = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aq
	if j < 0 {
		goto as
	}
at:
	ar = e
	goto f
aq:
	ao = E&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = ao
	aq = r
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap & -8193
	goto at
C:
	m.G0 = f + 16
	m.StepsLeft = b
	return at
}
func Fn735(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, P, Q, R, S, i, T, U, V, W, c, j, e, z, X int32
	var Y, Z, aa, ab, ac, ad, k, ae, d, af, ag, A, B, f, l, C int32
	var ah, t, D, ai, E, aj, ak, al, F, am, G, n, o, an, ao, ap int32
	var aq, ar, as, H, at, au, p, u, av, aw, ax, ay, az, aA, aB, I int32
	var aC, J, aD, K, aE, aF, aG, aH, aI, aJ, aK, aL, aM, L, aN, aO int32
	var aP, N, aQ, aR, g, q, r, aS, aT, aU, v, w, x, y, aV, aW int32
	var aX, aY, aZ, a0, s, a1, a2, a3 int32
	h = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	c = l0
	j = l1
	e = h
	z = h
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	k = h
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	f = e
	l = d
	C = h
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
m:
	ai = m.G1
	E = 0
	if base.B2i32(ai == E)|base.B2i32(k == E) != 0 {
		goto n
	}
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	n = c
	o = l
s:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	aR = m.G1
	if aR == 0 {
		goto v
	}
	g = n
	q = f
	r = o
a:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = T
	j = U
	e = W
	z = V
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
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
	k = ad
	goto g
h:
	d = z
	goto i
j:
	if d != 0 {
		g = c
		q = e
		r = d
		goto a
	}
	if c&3 != 0 {
		g = c
		q = e
		r = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		g = c
		q = e
		r = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = A & -2
	f = A
	l = B
	C = B
	goto k
l:
	t = C
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 17218296 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if D != 0 {
		t = D
		goto z
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, l, 17218296)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		v = c
		w = f
		x = l
		y = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	F = c + 20
	if f&1 != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	G = am
B:
	n = G
	o = base.B2i32(j == 6)
	goto s
A:
	G = F
	goto B
t:
	ao = m.G1
	if ao == 2 {
		goto C
	}
	p = n
	u = o
D:
	av = m.G1
	if av == 2 {
		goto E
	}
	I = 0
F:
	aC = m.G1
	if p != 0 {
		goto G
	}
	J = 1
H:
	if J != 0 {
		goto I
	}
J:
	aG = m.G1
	if aG == 0 {
		goto K
	}
c:
	N = 1
	aQ = m.G1
	if aQ == N {
		v = n
		w = f
		x = o
		y = N
		goto b
	}
	goto u
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	au = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p = at
	u = au
	goto D
L:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = u
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	goto c
E:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	I = aB
	goto F
G:
	J = aC
	goto H
I:
	aD = m.G1
	K = 0
	if base.B2i32(aD == K)|base.B2i32(I == K) != 0 {
		goto M
	}
N:
	aF = m.G1
	if aF == 0 {
		goto O
	}
	goto J
M:
	m.StepsLeft = b - 1
	Fn9753(m, 16826122, 16908871, 526, 16852337)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto L
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = base.B2i32(u != 0)
	goto c
v:
	m.StepsLeft = b
	return j
w:
	m.StepsLeft = b - 1
	Fn4020(m, g, 16826116)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = g
		w = q
		x = r
		y = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, h, b, i, c int32
	var n, H, I, J, K, L, N, O, o, P, k, Q, p, q, l, r int32
	var s, R, S, j, T, t, U, V, u, W, X, v, Y, w, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, f, ai, aj, ak int32
	var al, am, an, ao int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	b = l1
	i = l2
	c = l3
	n = g
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	o = g
e:
	P = m.G1
	if P != 0 {
		goto f
	}
	k = base.B2i32(b == 0)
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	l = k
	r = g
	s = g
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	j = l
k:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(o == t) != 0 {
		goto l
	}
	u = h
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	v = j
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
q:
	w = v
r:
	Z = m.G1
	if Z == 0 {
		goto s
	}
a:
	ab = m.G1
	if ab == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 20
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = C
	b = D
	i = E
	c = F
	n = G
	goto c
u:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 20
	m.StepsLeft = d
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	o = O
	goto e
f:
	k = n
	goto g
h:
	if k != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(uint32(p)>>8) & 127
	l = p
	r = base.B2i32(uint32(q-24) < 7)
	s = q
	goto i
j:
	if r != 0 {
		v = l
		goto o
	}
	if s != 103 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = S
	goto k
l:
	m.StepsLeft = d - 1
	U = Fn835(m, h, j, i, c)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto u
	}
	u = U
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	w = X
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ao
	goto q
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w&32767 | aa<<15
	goto a
t:
	m.StepsLeft = d
	return b
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, k int32
	var l, g, h, i, o, F, G, H, I, J, K, L, p, N, O, j int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af, ag, ah, ai, aj int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	k = l1
	l = l2
	g = l3
	h = l4
	i = l5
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
	j = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = j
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
	k = z
	l = A
	g = B
	h = C
	i = D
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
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
	j = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn5868(m, j, 88, 64)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 22528
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	m.StepsLeft = e
	return b
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, k int32
	var l, g, h, i, o, F, G, H, I, J, K, L, p, N, O, j int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af, ag, ah, ai, aj int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	k = l1
	l = l2
	g = l3
	h = l4
	i = l5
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
	j = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = j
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
	k = z
	l = A
	g = B
	h = C
	i = D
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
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
	j = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn5868(m, j, 6, 64)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 1536
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	m.StepsLeft = e
	return b
}
func Fn807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, G, H, I, J, i, K, L, N, O, f, g, u, o, P int32
	var Q, R, S, T, U, V, p, W, X, c, Y, v, Z, aa, e, ab int32
	var ac, ad, ae, af, w, ag, q, ah, x, r, s, y, ai, h, aj, ak int32
	var j, al, am, an, ao, k, t, ap, aq, z, ar, d, as, A, B, C int32
	var D, at, au, av, aw, ax, ay, l, az, aA, aB int32
	var aC, E int64
	n = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	f = l0
	g = l1
	u = n
	o = n
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	p = n
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	c = u
i:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(p == v) != 0 {
		goto j
	}
	e = o
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
	k = c
	t = e
m:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	d = k
o:
	as = m.G1
	if as == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	f = K
	g = O
	u = L
	o = N
	goto e
c:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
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
	p = V
	goto g
h:
	X = *(*int32)(unsafe.Add(a, uint32(f)+128))
	c = X
	goto i
j:
	m.StepsLeft = b - 1
	Z = Fn4592(m, 8)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		B = c
		C = o
		D = 0
		goto c
	}
	e = Z
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae == 0 {
		goto q
	}
r:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = aC
	ag = m.G0
	q = ag - 16
	m.G0 = q
	if e == w {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if ah != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9849(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = q + 16
	am = *(*int32)(unsafe.Add(a, uint32(f)+216))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+168))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+204))
	k = ao
	t = an
	goto m
q:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	goto r
s:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if x == 0 {
		goto t
	}
	h = x
u:
	if h == 0 {
		j = h
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	if aj != 0 {
		j = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn4538(m, ak, e)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	al = Fn4448(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, al, e)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	s = 0
	if r == s {
		j = s
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if y == 0 {
		j = s
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y+12)))
	h = ai
	goto u
n:
	m.StepsLeft = b - 1
	aq = Fn5868(m, k, 114, 56)
	a = m.M
	b = m.StepsLeft
	z = 1
	ar = m.G1
	if ar == z {
		B = k
		C = t
		D = z
		goto c
	}
	d = aq
	goto o
p:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = E
	*(*int64)(unsafe.Add(a, uint32(d+12))) = E
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 29184
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d
	m.StepsLeft = b
	return g
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, y, z, A, B, C, c, D, E, F, G, H, I, J, K, L int32
	var f, g, k, l, n, o, h, r, s, N, O, P, Q, R, S, T int32
	var t, U, V, u, W, p, q, i, X, v, Y, Z, b, aa, w, ab int32
	var ac, ad, ae, af, ag, ah, ai, d, aj, ak, al int32
	var x, am, an int64
	j = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	f = l0
	g = l1
	k = l2
	l = l3
	n = l4
	o = l5
	h = l6
	r = j
	s = j
b:
	N = m.G1
	if N == 2 {
		goto c
	}
	t = j
d:
	U = m.G1
	if U == 0 {
		goto e
	}
	p = g
	q = r
	i = s
f:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(t == v) != 0 {
		goto g
	}
	b = p
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 36
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = D
	g = E
	k = F
	l = G
	n = H
	o = I
	h = J
	r = L
	s = K
	goto b
j:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 36
	m.StepsLeft = e
	return 0
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	t = T
	goto d
e:
	V = base.B2i32(g == 150)
	if g == 150 {
		goto k
	}
	u = 36
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)+204))
	p = V
	q = W
	i = u
	goto f
k:
	u = 40
	goto l
g:
	m.StepsLeft = e - 1
	Y = Fn5868(m, q, i, 36)
	a = m.M
	e = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	b = Y
	goto h
i:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = x
	*(*int64)(unsafe.Add(a, uint32(b+12))) = x
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i << 8 & 32512
	am = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	w = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = w + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab&32767 | ac<<15
	m.StepsLeft = e
	return b
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Q = Fn5868(m, k, 41, 76)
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
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, U, V, W, X, Y, d, Z, aa, ab, ac, ad, e, j, f, G int32
	var r, ae, af, ag, ah, ai, aj, ak, k, al, am, s, g, an, H, t int32
	var ao, ap, aq, ar, as, l, at, au, av, aw, u, v, w, x, ax, ay int32
	var az, aA, aB, aC, aD, y, aE, I, aF, aG, c, aH, J, aI, aJ, K int32
	var z, aK, L, aL, aM, N, O, P, aN, aO, aP, aQ, aR, aS, n, aT int32
	var aU, aV, Q, aW, o, aX, aY, aZ, h, p, a0, R, a1, a2, S, a3 int32
	var A, a4, B, a5, a6, T, a7, a8, a9, ba, bb, C, D, E, F, bc int32
	var bd, be, bf, bg, bh, i, bi, bj, bk int32
	_ = a7
	q = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	j = l1
	f = l2
	G = q
	r = q
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	k = q
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	g = G
i:
	an = m.G1
	H = 0
	if base.B2i32(an == H)|base.B2i32(k == H) != 0 {
		goto j
	}
	o = j
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	h = f
	p = r
m:
	a0 = m.G1
	if h != 0 {
		goto n
	}
	R = 1
o:
	if R != 0 {
		goto p
	}
	B = h
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	a9 = m.G1
	if a9 == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = Z
	j = ad
	f = aa
	G = ab
	r = ac
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = F
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto g
h:
	am = m.G0
	s = am - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	g = s
	goto i
j:
	t = 0
	ao = m.G1
	if ao == 2 {
		goto x
	}
	u = j
	v = f
	w = t
	x = t
y:
	ax = m.G1
	if ax == 2 {
		goto z
	}
	y = t
A:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(y == I) != 0 {
		goto B
	}
	c = x
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	z = w
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(y == 1) != 0 {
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
b:
	aW = m.G1
	if aW == 1 {
		C = j
		D = f
		E = r
		F = 0
		goto a
	}
	o = Q
	goto k
x:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = at
	v = aw
	w = au
	x = av
	goto y
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = P
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	Q = 0
	goto b
z:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	y = aD
	goto A
B:
	m.StepsLeft = b - 1
	aF = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		N = w
		O = x
		P = 0
		goto c
	}
	c = aF
	goto C
D:
	J = c + 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI&32 != 0 {
		goto I
	}
	K = J
J:
	z = K
	goto E
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aJ
	goto J
F:
	m.StepsLeft = b - 1
	Fn7445(m, c, z, u, v)
	a = m.M
	b = m.StepsLeft
	L = 1
	aL = m.G1
	if aL == L {
		N = z
		O = c
		P = L
		goto c
	}
	goto G
H:
	Q = c
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	h = aZ
	p = aY
	goto m
n:
	R = a0
	goto o
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 1) != 0 {
		goto K
	}
	A = h
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
N:
	B = A
	goto q
K:
	m.StepsLeft = b - 1
	a2 = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	S = 1
	a3 = m.G1
	if a3 == S {
		C = o
		D = h
		E = p
		F = S
		goto a
	}
	A = a2
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[10])) = A
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto s
t:
	T = 1
	m.StepsLeft = b - 1
	a7 = Fn8625(m, p, B, T, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == T {
		C = o
		D = B
		E = p
		F = 2
		goto a
	}
	goto u
v:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	bb = ba | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(bb)
	m.G0 = g + 16
	goto w
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	aK = *(*int32)(unsafe.Add(a, uint32(R+8)))
	m.StepsLeft = b - 1
	aL = Fn8587(m, aK)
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
	a5 = Fn4745(m, e, l)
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
	bb = Fn4745(m, n, E)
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
	Fn8601(m, 0, o, o)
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
	Fn8601(m, p, I, I)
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
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	t = bR
	N = s + 12
	O = s
	goto Y
Z:
	am = 1
	m.StepsLeft = b - 1
	bT = Fn8712(m, K, t, am, N)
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
func Fn1092(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = 17317340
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
	Fn4019(m, v, h)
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
	Fn4020(m, c, F)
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
	bK = Fn6094(m, e, 5, 16860765, 3377)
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
	Fn4467(m, o, f)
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
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = int32(*(*uint16)(unsafe.Add(f, uint32(c<<1)+uint32(_consts[12]))))
	if v&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(f, uint32(c)+uint32(_consts[13]))))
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
func Fn1246(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, J, K, L, N, O, i, P, Q, R, S, b, t, u, v, T int32
	var U, V, W, X, Y, Z, o, aa, p, d, ab, ac, w, g, ad, ae int32
	var x, q, h, j, y, af, ag, k, ah, z, ai, aj, ak, al, A, B int32
	var r, s, am, an, l, ao, C, ap, aq, D, E, e, ar, F, G, H int32
	var I, as, at, au, av, aw, ax, n, ay, az, aA int32
	f = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	b = l0
	t = f
	u = f
	v = f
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
	p = t
	d = v
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	q = p
	h = u
	j = d
	y = f
j:
	af = m.G1
	if af == 0 {
		goto k
	}
	k = q
l:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(o == z) != 0 {
		goto m
	}
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	A = k
	B = h
p:
	r = A
	s = B
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	l = j
s:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	E = l
w:
	e = E
a:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	b = P
	t = Q
	u = S
	v = R
	goto d
b:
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
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 16
	m.StepsLeft = c
	return 0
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
	p = base.B2i32(b == 0)
	d = -2
	goto h
i:
	if p != 0 {
		e = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ac == 0 {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		e = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad != b {
		e = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 31 < uint32(ae-16180) {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+56))
	q = g
	h = w
	j = x
	y = base.B2i32(x == 0)
	goto j
k:
	if y != 0 {
		r = q
		s = h
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = ag
	goto l
m:
	m.StepsLeft = c - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, k, j)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		F = k
		G = h
		H = j
		I = 0
		goto b
	}
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = al
	B = ak
	goto p
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = an
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, l, r)
	a = m.M
	c = m.StepsLeft
	C = 1
	ap = m.G1
	if ap == C {
		F = r
		G = s
		H = l
		I = C
		goto b
	}
	goto u
v:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	E = D
	goto w
x:
	m.StepsLeft = c
	return e
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c7 = Fn1245(m, f, ad, e)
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
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aw, ax, ay, az, aA, q, aB, aC, aD, aE, r, s, G, H, aF int32
	var aG, aH, aI, aJ, aK, aL, i, aM, R, t, aN, aO, aP, aQ, aR, I int32
	var aS, aT, aU, c, j, S, aV, aW, aX, aY, aZ, a0, a1, k, a2, e int32
	var a3, a4, T, U, V, f, g, a5, J, W, a6, X, a7, a8, a9, Y int32
	var ba, l, Z, n, o, bb, aa, bc, bd, ab, K, L, be, bf, u, bg int32
	var bh, bi, ac, ad, ae, bj, bk, N, bl, bm, bn, v, w, x, y, bo int32
	var bp, bq, br, bs, bt, O, bu, bv, bw, af, bx, d, by, bz, p, bA int32
	var ag, bB, bC, bD, bE, bF, bG, bH, bI, z, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, ah, ai, aj, bR, bS, ak, bT, bU, bV, bW, bX, bY, al, bZ int32
	var b0, b1, b2, b3, am, an, b4, h, b5, b6, ao, b7, b8, b9, ca, cb int32
	var cc, cd, ce, A, cf, cg, ch, ci, cj, ck, cl, cm, ap, aq, cn, co int32
	var ar, cp, cq, cr, cs, ct, cu, as, cv, cw, cx, cy, cz, at, cA, au int32
	var P, cB, cC, av, cD, cE, Q, cF, cG, cH, B, C, D, cI, cJ, cK int32
	var cL, cM, cN, E, cO, cP, cQ int32
	F = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	r = l0
	s = l1
	G = F
	H = F
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	i = F
j:
	aM = m.G1
	R = 0
	if base.B2i32(aM == R)|base.B2i32(i == R) != 0 {
		goto k
	}
	d = r
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	p = G
n:
	bA = m.G1
	if p != 0 {
		goto o
	}
	ag = 1
p:
	if ag != 0 {
		goto q
	}
	av = p
r:
	cD = m.G1
	if cD == 0 {
		goto s
	}
	Q = d
t:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 3) != 0 {
		goto u
	}
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = aB
	s = aE
	G = aC
	H = aD
	goto h
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = H
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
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
	t = 0
	aN = m.G1
	if aN == 2 {
		goto x
	}
	c = r
	j = t
	S = t
y:
	aV = m.G1
	if aV == 2 {
		goto z
	}
	k = t
A:
	a2 = m.G1
	if a2 != 0 {
		goto B
	}
	e = base.B2i32(c == 0)
C:
	a3 = m.G1
	if a3 == 0 {
		goto D
	}
	V = t
	f = j
	g = e
E:
	a5 = m.G1
	if a5 == 0 {
		goto F
	}
G:
	a6 = m.G1
	X = 0
	if base.B2i32(a6 == X)|base.B2i32(k == X) != 0 {
		goto H
	}
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	n = f
	o = g
c:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 1) != 0 {
		goto M
	}
N:
	bd = m.G1
	if bd == 0 {
		goto O
	}
	ab = c
	K = n
	L = o
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	u = ab
R:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 2) != 0 {
		goto S
	}
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	ac = u
	ad = K
	ae = L
V:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	N = ac
X:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 3) != 0 {
		goto Y
	}
Z:
	bn = m.G1
	if bn == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		B = r
		C = G
		D = 0
		goto a
	}
	d = af
	goto l
x:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	aT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = aS
	j = aU
	S = aT
	goto y
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = y
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	af = 0
	goto d
z:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = a1
	goto A
B:
	e = S
	goto C
D:
	if e != 0 {
		n = j
		o = e
		goto c
	}
	if c&3 != 0 {
		n = j
		o = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 != 12 {
		n = j
		o = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	V = U
	f = T
	g = U
	goto E
F:
	J = V
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17924592 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if W != 0 {
		J = W
		goto ab
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17924592)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		v = c
		w = f
		x = g
		y = 0
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Y = c + 20
	if f&1 == 0 {
		goto ac
	}
	l = Y
ad:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z&1 == 0 {
		ab = l
		K = f
		L = g
		goto P
	}
	if Z&64 != 0 {
		ac = l
		ad = f
		ae = g
		goto V
	}
	af = l
	goto d
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = ba
	goto ad
M:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16879315)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bc = m.G1
	if bc == aa {
		v = c
		w = n
		x = o
		y = aa
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	u = bf
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = u
		w = K
		x = L
		y = 2
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bk = *(*int32)(unsafe.Add(a, _consts[15]))
	N = bk
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = N
		w = ad
		x = ae
		y = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	p = bz & 1
	goto n
o:
	ag = bA
	goto p
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 1) != 0 {
		goto ae
	}
	h = p
af:
	b5 = m.G1
	b6 = m.G1
	if b6 != 0 {
		goto ag
	}
	ao = base.B2i32(h&1 == 0)
ah:
	if b5|ao != 0 {
		goto ai
	}
	P = h >> 1
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	av = P
	goto r
ae:
	bC = m.G1
	if bC == 2 {
		goto al
	}
	z = s
am:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto an
	}
	ah = 0
ao:
	if base.B2i32(bJ == 0)|base.B2i32(ah == 0) != 0 {
		goto ap
	}
	ak = z
aq:
	bT = m.G1
	if bT == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = 1
	b4 = m.G1
	if b4 == an {
		B = d
		C = p
		D = an
		goto a
	}
	h = am
	goto af
al:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	z = bI
	goto am
as:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + al
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = z
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + al
	am = 0
	goto e
an:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ah = bQ
	goto ao
ap:
	ai = 0
	aj = 1
	m.StepsLeft = b - 1
	bR = Fn6101(m, z, ai, aj)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aj {
		goto as
	}
	ak = bR
	goto aq
ar:
	am = ak
	goto e
ag:
	ao = H
	goto ah
ai:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto at
	}
	au = h
au:
	P = au
	goto aj
at:
	b8 = m.G1
	if b8 == 2 {
		goto av
	}
	A = h
aw:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto ax
	}
	ap = 0
ay:
	if base.B2i32(cf == 0)|base.B2i32(ap == 0) != 0 {
		goto az
	}
	ar = A
aA:
	cp = m.G1
	if cp == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cA = m.G1
	if cA == 1 {
		B = d
		C = h
		D = 2
		goto a
	}
	au = at
	goto au
av:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	A = ce
	goto aw
aC:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aq
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + as
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = A
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + as
	at = 0
	goto f
ax:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ap = cm
	goto ay
az:
	aq = 0
	m.StepsLeft = b - 1
	cn = Fn5926(m, A, aq)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aC
	}
	ar = cn
	goto aA
aB:
	at = ar
	goto f
ak:
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_extend_i32_u(P)
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cC | 1024
	m.StepsLeft = b
	return s
s:
	cE = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = cE
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, Q, 16846057, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		B = Q
		C = av
		D = 3
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ab, ac, ad, ae, af, j, ag, ah, ai, aj, c, I, v, w, ak int32
	var al, am, an, ao, ap, aq, f, ar, as, J, x, K, at, au, g, av int32
	var k, aw, L, ax, ay, l, az, aA, N, n, y, aB, aC, O, aD, z int32
	var aE, o, aF, aG, aH, p, aI, P, A, aJ, Q, R, aK, aL, B, S int32
	var aM, T, aN, aO, U, aP, C, aQ, h, aR, aS, aT, aU, aV, d, aW int32
	var aX, aY, aZ, a0, a1, q, D, E, F, G, V, a2, a3, a4, a5, a6 int32
	var a7, a8, W, a9, ba, H, bb, X, bc, bd, Y, be, bf, bg, bh, bi int32
	var bj, bk, e, bl, bm, bn, Z, bo, aa, bp, r, s, t, bq, br, bs int32
	var bt, bu, bv, u, bw, bx, by int32
	i = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	c = l0
	I = i
	v = i
	w = i
d:
	ak = m.G1
	if ak == 2 {
		goto e
	}
	f = i
f:
	ar = m.G1
	if ar == 0 {
		goto g
	}
	g = I
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	k = v
j:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(f == L) != 0 {
		goto k
	}
	l = g
l:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto m
	}
	N = base.B2i32(l == 2)
n:
	if base.B2i32(az == 0)&N == 0 {
		goto o
	}
	P = l
	A = k
p:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	Q = P
	R = A
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	C = Q
t:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 3) != 0 {
		goto u
	}
	aa = c
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = ag
	I = aj
	v = ah
	w = ai
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = t
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = w
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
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
	f = aq
	goto f
g:
	as = m.G0
	J = 16
	x = as - J
	m.G0 = x
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = K
	at = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b - 1
	au = Fn8588(m, at)
	a = m.M
	b = m.StepsLeft
	m.G0 = x + J
	g = base.B2i32(base.B2i32(au != 0) == 0)
	goto h
i:
	if g != 0 {
		Q = g
		R = v
		goto r
	}
	k = 2
	goto j
k:
	m.StepsLeft = b - 1
	ax = Fn1334(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		r = g
		s = k
		t = 0
		goto a
	}
	l = ax
	goto l
m:
	N = w
	goto n
o:
	n = l
	y = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	z = n
z:
	aE = m.G1
	if aE != 0 {
		goto A
	}
	o = 2
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	p = z
D:
	aI = m.G1
	if base.B2i32(aI == 0)&base.B2i32(p != 2) != 0 {
		n = p
		y = o
		goto x
	}
	P = p
	A = o
	goto p
y:
	m.StepsLeft = b - 1
	aC = Fn8777(m, n)
	a = m.M
	b = m.StepsLeft
	O = 1
	aD = m.G1
	if aD == O {
		r = n
		s = y
		t = O
		goto a
	}
	z = aC
	goto z
A:
	o = y
	goto B
C:
	m.StepsLeft = b - 1
	aG = Fn1334(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		r = z
		s = o
		t = 2
		goto a
	}
	p = aG
	goto D
q:
	m.StepsLeft = b
	return A
s:
	aL = m.G0
	B = aL - 16
	m.G0 = B
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn8605(m, aM)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto E
	}
	U = 0
F:
	m.G0 = B + 16
	m.StepsLeft = b - 1
	aP = Fn7945(m, U)
	a = m.M
	b = m.StepsLeft
	C = aP
	goto t
E:
	aN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	U = aO
	goto F
u:
	h = 0
	aR = m.G1
	if aR == 2 {
		goto G
	}
	q = c
	D = C
	E = h
	F = h
	G = h
	V = h
H:
	a2 = m.G1
	if a2 == 2 {
		goto I
	}
	W = h
J:
	a9 = m.G1
	if a9 == 0 {
		goto K
	}
	H = V
L:
	bb = m.G1
	X = 0
	if base.B2i32(bb == X)|base.B2i32(W == X) != 0 {
		goto M
	}
	Y = q
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		r = C
		s = R
		t = 3
		goto a
	}
	aa = Z
	goto v
G:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aW
	D = aX
	E = aY
	F = aZ
	G = a0
	V = a1
	goto H
P:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	Z = 0
	goto b
I:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	W = a8
	goto J
K:
	m.StepsLeft = b - 1
	ba = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	H = ba
	goto L
M:
	m.StepsLeft = b - 1
	bc = Fn3843(m, q, D, E, F, G, H)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto P
	}
	Y = bc
	goto N
O:
	Z = Y
	goto b
w:
	m.StepsLeft = b
	return aa
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, h, i, t int32
	var j, u, C, aq, ar, as, at, au, av, aw, d, ax, P, ay, az, e int32
	var aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, Q, R, S, D, v int32
	var aK, aL, aM, aN, aO, aP, aQ, w, aR, aS, T, aT, aU, l, x, y int32
	var aV, U, aW, V, aX, aY, E, aZ, z, a0, W, A, a1, a2, X, a3 int32
	var n, a4, Y, Z, F, G, a5, a6, a7, aa, a8, ab, a9, H, I, J int32
	var K, ba, bb, bc, bd, be, bf, o, bg, bh, bi, ac, ad, bj, f, bk int32
	var bl, bm, L, bn, bo, ae, B, bp, bq, br, N, bs, bt, bu, O, bv int32
	var bw, p, q, r, bx, by, bz, bA, bB, bC, g, bD, bE, bF int32
	s = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	h = l0
	i = l1
	t = l2
	j = s
	u = s
	C = s
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = s
g:
	ax = m.G1
	P = 0
	if base.B2i32(ax == P)|base.B2i32(d == P) != 0 {
		goto h
	}
i:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 1) != 0 {
		goto j
	}
	f = u
k:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(d == 2) != 0 {
		goto l
	}
	L = j
m:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto n
	}
	ae = base.B2i32(L == 2)
o:
	if base.B2i32(bn == 0)&ae == 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ak
	i = ap
	t = al
	j = am
	u = an
	C = ao
	goto e
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = r
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 24
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	d = aw
	goto g
h:
	m.StepsLeft = b - 1
	Fn1384(m, h, i, 16809076)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		p = j
		q = u
		r = 0
		goto a
	}
	goto i
j:
	e = 0
	aA = m.G1
	if aA == 2 {
		goto s
	}
	Q = e
	R = e
	S = e
	D = e
	v = e
t:
	aK = m.G1
	if aK == 2 {
		goto u
	}
	w = e
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	l = Q
	x = R
	y = S
x:
	aV = m.G1
	if x != 0 {
		goto y
	}
	U = 1
z:
	if U != 0 {
		goto A
	}
	z = l
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
	A = x
D:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(w == 1) != 0 {
		goto E
	}
	n = z
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	F = A
	G = v
H:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 2) != 0 {
		goto I
	}
	aa = D
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
L:
	ab = n
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = 1
	bj = m.G1
	if bj == ad {
		p = j
		q = u
		r = ad
		goto a
	}
	f = ac
	goto k
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Q = aF
	R = aG
	S = aH
	D = aJ
	v = aI
	goto t
b:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = K
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	ac = 0
	goto c
u:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	w = aQ
	goto v
w:
	aS = m.G0
	T = aS - 16
	m.G0 = T
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	aU = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	l = aT
	x = base.B2i32(aU == 0)
	y = T
	goto x
y:
	U = aV
	goto z
A:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(w == V) != 0 {
		goto O
	}
	E = l
P:
	aZ = m.G1
	if aZ == 0 {
		ab = E
		goto M
	}
	z = E
	goto B
O:
	m.StepsLeft = b - 1
	aX = Fn4463(m, l, 8199, 24)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		H = l
		I = x
		J = v
		K = 0
		goto b
	}
	E = aX
	goto P
C:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	A = W
	goto D
E:
	m.StepsLeft = b - 1
	a2 = Fn4462(m, A, z, 7, 24)
	a = m.M
	b = m.StepsLeft
	X = 1
	a3 = m.G1
	if a3 == X {
		H = z
		I = A
		J = v
		K = X
		goto b
	}
	n = a2
	goto F
G:
	Y = n + 20
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = n + 12
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	F = Y
	G = Z
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		H = n
		I = F
		J = G
		K = 2
		goto b
	}
	aa = a6
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aa
	goto L
N:
	m.G0 = y + 16
	ac = ab
	goto c
l:
	m.StepsLeft = b - 1
	bl = Fn1383(m, h, i, t)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = j
		q = f
		r = 2
		goto a
	}
	L = bl
	goto m
n:
	ae = C
	goto o
p:
	B = L
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	N = B
S:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	O = N
U:
	bv = m.G1
	if base.B2i32(bv == 0)&base.B2i32(O != 2) != 0 {
		B = O
		goto Q
	}
	goto q
R:
	m.StepsLeft = b - 1
	bq = Fn3077(m, f, B)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		p = B
		q = f
		r = 3
		goto a
	}
	N = bq
	goto S
T:
	m.StepsLeft = b - 1
	bt = Fn1383(m, h, i, t)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = N
		q = f
		r = 4
		goto a
	}
	O = bt
	goto U
r:
	m.StepsLeft = b
	return f
}
func Fn1424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, R, S, T, U, V, e, W, X, Y, Z, aa, c, p, d, u int32
	var v, ab, ac, ad, ae, af, ag, ah, q, ai, w, aj, ak, x, f, g int32
	var y, al, z, A, B, k, am, an, C, h, ao, D, ap, E, F, r int32
	var l, aq, G, ar, as, s, at, n, H, I, J, o, t, au, av, K int32
	var aw, ax, L, N, ay, O, P, Q, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	_ = av
	j = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	p = l1
	d = l2
	u = j
	v = j
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	q = j
f:
	ai = m.G1
	if ai == 0 {
		goto g
	}
	f = u
	g = v
	y = j
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	E = f
	F = g
j:
	r = E
	l = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(q == G) != 0 {
		goto l
	}
	s = r
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	I = s
	J = l
o:
	o = I
	t = J
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	ax = m.G1
	if ax != 0 {
		goto r
	}
	L = 1
s:
	N = L
t:
	ay = m.G1
	if ay == 0 {
		goto u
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
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = W
	p = X
	d = Y
	u = Z
	v = aa
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = Q
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = P
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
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
	q = ah
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aj - ak
	f = w
	g = x
	y = base.B2i32(uint32(d) <= uint32(x))
	goto h
i:
	if y != 0 {
		o = f
		t = g
		goto a
	}
	z = c + 8
	if f != z {
		goto v
	}
	h = g
w:
	ao = base.B2i32(uint32(d) <= uint32(h))
	if uint32(d) <= uint32(h) {
		o = ao
		t = h
		goto a
	}
	D = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ap == 2 {
		N = D
		goto t
	}
	E = D
	F = h
	goto j
v:
	A = f
	B = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(A)+12))
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	C = am - an + B
	if k != z {
		A = k
		B = C
		goto x
	}
	h = C
	goto w
l:
	m.StepsLeft = b - 1
	ar = Fn1425(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = r
		P = l
		Q = 0
		goto b
	}
	s = ar
	goto m
n:
	n = s + l
	H = base.B2i32(uint32(n) < uint32(d))
	if uint32(n) < uint32(d) {
		r = H
		l = n
		goto k
	}
	I = H
	J = n
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn1422(m, c, p, d)
	a = m.M
	b = m.StepsLeft
	K = 1
	aw = m.G1
	if aw == K {
		O = o
		P = t
		Q = K
		goto b
	}
	goto q
r:
	L = o
	goto s
u:
	m.StepsLeft = b
	return N
}
func Fn1587(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, H, I, J, K, L, j, N, O, P, Q, c, e, f, z, R int32
	var S, T, U, V, W, X, k, Y, d, Z, aa, A, B, s, g, h int32
	var ab, l, t, u, ac, C, ad, ae, D, af, E, ag, F, n, ah, G int32
	var ai, aj, o, p, q, ak, al, am, v, w, x, y, an, ao, ap, aq int32
	var ar, as, r, at, au, av int32
	i = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	e = i
	f = i
	z = i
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
	s = e
	g = f
	h = d
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	u = s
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
	D = u
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	n = D
r:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	o = n
	p = g
	q = h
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
	e = O
	f = Q
	z = P
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = y
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = w
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	d = z
	goto h
i:
	if d != 0 {
		o = e
		p = f
		q = d
		goto a
	}
	if c&3 != 0 {
		o = e
		p = f
		q = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 != 12 {
		o = e
		p = f
		q = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = A & -2
	s = B
	g = A
	h = B
	goto j
k:
	l = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 17925172 {
		D = l
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if t != 0 {
		l = t
		goto y
	}
	u = t
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17925172)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		v = u
		w = g
		x = h
		y = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = c + 20
	if g&1 != 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ag
A:
	n = F
	goto r
z:
	F = E
	goto A
s:
	m.StepsLeft = b - 1
	Fn1610(m, n)
	a = m.M
	b = m.StepsLeft
	G = 1
	ai = m.G1
	if ai == G {
		v = n
		w = g
		x = h
		y = G
		goto b
	}
	goto t
u:
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16873807)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		v = o
		w = p
		x = q
		y = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1716(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, S, T, U, V, W, h, X, Y, Z, aa, b, A, B, i, ab int32
	var ac, ad, ae, af, ag, ah, j, ai, aj, k, e, ak, C, r, al, D int32
	var am, an, f, ao, ap, E, aq, l, ar, F, as, at, au, av, aw, s int32
	var ax, ay, az, aA, aB, G, aC, aD, c, n, aE, aF, aG, aH, aI, aJ int32
	var aK, H, aL, aM, o, I, aN, aO, J, p, aP, K, aQ, t, u, v int32
	var aR, L, aS, aT, N, aU, aV, aW, aX, aY, aZ, a0, a1, O, a2, a3 int32
	var a4, w, a5, P, Q, a6, x, y, z, a7, a8, a9, ba, bb, bc, q int32
	var bd, be, bf int32
	var bg, R int64
	g = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	b = l0
	A = g
	B = g
	i = g
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	j = g
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	k = A
	e = B
i:
	ak = m.G1
	if k != 0 {
		goto j
	}
	C = 1
k:
	r = 0
	al = m.G1
	if base.B2i32(al == r)|base.B2i32(j == r) != 0 {
		goto l
	}
	D = r
m:
	if D != 0 {
		goto n
	}
o:
	an = m.G1
	if an != 0 {
		goto p
	}
	f = 0
q:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	l = i
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
u:
	au = m.G1
	if au|l == 0 {
		goto v
	}
w:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	P = f
y:
	Q = P
z:
	a6 = m.G1
	if a6 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = X
	A = aa
	B = Y
	i = Z
	goto e
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = d
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	j = ah
	goto g
h:
	if b != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)))
		bg = *(*int64)(unsafe.Add(a, uint32(b)+136))
		k = base.B2i32(bg <= 0)
		e = aj
		goto i
	}
	m.StepsLeft = d
	return 0
j:
	C = ak
	goto k
l:
	D = C
	goto m
n:
	m.StepsLeft = d - 1
	Fn1722(m, e, b)
	a = m.M
	d = m.StepsLeft
	am = m.G1
	if am == 1 {
		x = k
		y = i
		z = 0
		goto a
	}
	goto o
p:
	f = k
	goto q
r:
	m.StepsLeft = d - 1
	ap = Fn1723(m, b)
	a = m.M
	d = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		x = f
		y = i
		z = E
		goto a
	}
	l = ap
	goto s
t:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(as)
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	at = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	goto u
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if av == 0 {
		Q = f
		goto z
	}
	goto w
x:
	s = 0
	ax = m.G1
	if ax == 2 {
		goto B
	}
	c = e
	n = l
C:
	aE = m.G1
	if aE == 2 {
		goto D
	}
	H = s
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	o = s
	I = s
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	v = n
I:
	aR = m.G1
	L = 0
	if base.B2i32(aR == L)|base.B2i32(H == L) != 0 {
		goto J
	}
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	N = v
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		x = f
		y = l
		z = 2
		goto a
	}
	P = w
	goto y
B:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = aC
	n = aD
	goto C
O:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	w = 0
	goto b
D:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto E
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	o = aM
	I = base.B2i32(n == 3082)
	goto G
H:
	if I|o&255 == 0 {
		N = n
		goto M
	}
	aO = base.B2i32(o&255 == 0)
	if o&255 == 0 {
		u = aO
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if J != 0 {
		u = J
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(p)
	aP = *(*int32)(unsafe.Add(a, uint32(c)+328))
	K = aP - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = K
	if K == p {
		goto P
	}
	t = p
Q:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(t)
	u = t
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	v = u
	goto I
P:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	t = aQ
	goto Q
J:
	m.StepsLeft = d - 1
	Fn1732(m, c, 7)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto O
	}
	goto K
L:
	w = 7
	goto b
N:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	w = N & aV
	goto b
A:
	m.StepsLeft = d
	return Q
}
func Fn1795(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return base.I32_wrap_i64(i)
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 0
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return -1
		}
		m.StepsLeft = a
		return base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn1838(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return base.I32_wrap_i64(d)
}
func Fn1814(m *base.Module, l0 int32, l1 int32) int32 {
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
	Z = Fn2072(m, c)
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
	al = Fn2088(m, c, h)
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
func Fn1817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, x, e, y, j, k, l, n, o, p, c, q, f, g int32
	var r, h, s, t, u, v, w, z, b int64
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	i = d & 255
	if 0 <= d {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		f = x&127<<7 | i
		g = 2
	} else {
		e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
		if 0 <= e {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			f = e&255 | (i<<7&16256 | y&127<<14)
			g = 3
		} else {
			j = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
			r = base.I64_extend_i32_u(j) & 255
			if 0 <= j {
				b = r
				c = l0
			} else {
				h = 255
				k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
				s = base.I64_extend_i32_u(d)&h<<14 ^ base.I64_extend_i32_u(e)&h<<7 ^ r<<21 ^ base.I64_extend_i32_u(k)&h ^ 270548992
				if 0 <= k {
					b = s
					c = l0 + 3
				} else {
					l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
					t = base.I64_extend_i32_u(l)&255 ^ s<<7 ^ 16384
					if 0 <= l {
						b = t
						c = l0 + 4
					} else {
						n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
						u = base.I64_extend_i32_u(n)&255 ^ t<<7 ^ 16384
						if 0 <= n {
							b = u
							c = l0 + 5
						} else {
							o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
							v = base.I64_extend_i32_u(o)&255 ^ u<<7 ^ 16384
							if 0 <= o {
								b = v
								c = l0 + 6
							} else {
								p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
								w = base.I64_extend_i32_u(p)&255 ^ v<<7 ^ 16384
								if 0 <= p {
									b = w
									c = l0 + 7
								} else {
									z = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
									b = z | w<<8 ^ 32768
									c = l0 + 8
								}
							}
						}
					}
				}
			}
			if 4294967296 <= uint64(b) {
				q = -1
			} else {
				q = base.I32_wrap_i64(b)
			}
			f = q
			g = c - l0 + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return g & 255
}
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var n, z, A, B, C, D, c, E, F, G, H, I, J, K, b, g int32
	var h, i, j, o, s, L, N, O, P, Q, R, S, t, T, U, u int32
	var V, k, v, w, W, x, X, Y, p, Z, l, aa, ab, d, q, r int32
	var ac, ad, ae, af, y, ag, ah, ai, aj, ak, al, am, e, an, ao, ap int32
	n = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	b = l0
	g = l1
	h = l2
	i = l3
	j = l4
	o = l5
	s = n
b:
	L = m.G1
	if L == 2 {
		goto c
	}
	t = n
d:
	T = m.G1
	U = m.G1
	if U != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k = u
	v = base.B2i32(u < V)
f:
	if v != 0 {
		goto g
	}
	w = 1
h:
	if w != 0 {
		goto i
	}
	l = k
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	r = l
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 28
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = E
	g = F
	h = G
	i = H
	j = I
	o = J
	s = K
	goto b
o:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 28
	m.StepsLeft = f
	return 0
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = S
	goto d
e:
	k = s
	v = n
	goto f
g:
	w = T
	goto h
i:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(t == x) != 0 {
		goto p
	}
	p = k
q:
	Z = m.G1
	if Z == 0 {
		r = p
		goto m
	}
	l = p
	goto j
p:
	m.StepsLeft = f - 1
	X = Fn1858(m, b, g, h, i, j)
	a = m.M
	f = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	p = X
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = ab + l*20
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(q)
	goto l
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+83)))
	if ae == 0 {
		goto r
	}
s:
	m.StepsLeft = f
	return r
r:
	af = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = af + r*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	ag = 253
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(ag)
	goto s
}
func Fn1901(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16895168
	h = b + 16
	i = 21
	goto m
n:
	m.StepsLeft = c - 1
	Fn1658(m, 21, 16826349, h)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		z = 0
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 195471
	*(*int32)(unsafe.Add(a, uint32(b))) = 16871545
	goto q
r:
	m.StepsLeft = c - 1
	Fn1658(m, 21, 16913046, b)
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
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, C, d, c, x, D, y, z, e, E, F, G, H, A, I int32
	var f, J, K int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	b = l1 + B
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = g & 255
	if 0 <= g {
		d = b
		c = h
	} else {
		i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		j = h<<7&16256 | i&127
		if 0 <= i {
			d = b + 1
			c = j
		} else {
			k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
			l = k&127 | j<<7
			if 0 <= k {
				d = b + 2
				c = l
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
				o = n&127 | l<<7
				if 0 <= n {
					d = b + 3
					c = o
				} else {
					p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
					q = p&127 | o<<7
					if 0 <= p {
						d = b + 4
						c = q
					} else {
						r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
						s = r&127 | q<<7
						if 0 <= r {
							d = b + 5
							c = s
						} else {
							t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
							u = t&127 | s<<7
							if 0 <= t {
								d = b + 6
								c = u
							} else {
								v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
								w = v&127 | u<<7
								if 0 <= v {
									d = b + 7
									c = w
								} else {
									C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
									d = b + 8
									c = C&127 | w<<7
								}
							}
						}
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c)
	x = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(c) <= uint32(D) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
		y = x - l1 + c
		if y&65532 != 0 {
			z = y
		} else {
			z = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(z)
		return
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = base.I32_rem_u_s(E-e, G-4)
	A = e + H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if I < A {
		f = e
	} else {
		f = A
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(f)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = J + f - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(K)
	return
}
func Fn2047(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, E, F, G, H, e, I, J, K, L, d, s, t, u, N int32
	var O, P, Q, R, S, T, l, U, V, n, W, h, c, o, X, v int32
	var w, Y, Z, i, aa, ab, j, ac, k, ad, x, ae, af, y, ag, p int32
	var z, q, ah, A, B, ai, aj, ak, al, am, an, f, ao, ap, aq int32
	var ar, C, as, r int64
	g = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	d = l0
	s = g
	t = g
	u = g
	C = 0
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = g
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	h = s
	c = t
	o = u
	r = C
h:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(l == v) != 0 {
		goto i
	}
	i = h
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	j = i
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	k = j
n:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	af = m.G1
	if af == 0 {
		q = k
		goto a
	}
	y = k
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	z = y
s:
	q = z
a:
	ah = m.G1
	if ah == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 24
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = I
	s = L
	t = J
	u = K
	C = ar
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 24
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
	l = T
	goto f
g:
	V = m.G0
	n = V - 16
	m.G0 = n
	as = *(*int64)(unsafe.Add(a, uint32(d)+56))
	W = *(*int32)(unsafe.Add(a, uint32(d)+36))
	h = W
	c = n
	o = n + 12
	r = as
	goto h
i:
	w = 0
	m.StepsLeft = b - 1
	Y = Fn2082(m, h, r, w, o)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = h
		B = w
		goto b
	}
	i = Y
	goto j
k:
	if i != 0 {
		q = i
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = base.B2i32(ab == 0)
	goto l
m:
	if j != 0 {
		y = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 92856
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838181
	k = 11
	goto n
o:
	m.StepsLeft = b - 1
	Fn1658(m, 11, 16913046, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		A = k
		B = x
		goto b
	}
	goto p
r:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(p)
	z = p
	goto s
t:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn2049(m *base.Module, l0 int32, l1 int32) int64 {
	f := m.StepsLeft
	a := m.M
	var n, y, e, j, b, o, g, h, p, q, r, z, i, s, k, t int32
	var A, u int32
	var d, B, v, C, D, E, F, w, x, G, c int64
	var l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n <= 0 {
		m.StepsLeft = f
		return 0
	}
	y = m.G0
	e = y - 16
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + j*40
	d = 0
	o = j
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		g = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
		if g&36 != 0 {
			B = *(*int64)(unsafe.Add(a, uint32(b)))
			c = B + d
		} else {
			if g&8 != 0 {
				l = *(*float64)(unsafe.Add(a, uint32(b)))
				if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
					c = d - int64(-9223372036854775807-1)
				} else {
					if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
						c = d + 9223372036854775807
					} else {
						c = base.I64_trunc_sat_f64_s(l) + d
					}
				}
			} else {
				if g&2 != 0 {
					h = *(*int32)(unsafe.Add(a, uint32(b+12)))
					v = d + base.I64_extend_i32_s(h)
					if 8 <= h {
						p = 8
						q = *(*int32)(unsafe.Add(a, uint32(b+p)))
						C = *(*int64)(unsafe.Add(a, uint32(q)))
						D = *(*int64)(unsafe.Add(a, uint32(h+q-p)))
						c = C + v + D
					} else {
						*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
						if h != 0 {
							r = 8
							z = *(*int32)(unsafe.Add(a, uint32(b+r)))
							base.MemoryCopy(m, e+r, z, h)
						} else {
						}
						E = *(*int64)(unsafe.Add(a, uint32(e)+8))
						c = E + v
					}
				} else {
					if g&16 == 0 {
						c = d
					} else {
						i = *(*int32)(unsafe.Add(a, uint32(b+12)))
						*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
						if i != 0 {
							s = 8
							if s <= i {
								k = s
							} else {
								k = i
							}
							if k != 0 {
								t = 8
								A = *(*int32)(unsafe.Add(a, uint32(b+t)))
								base.MemoryCopy(m, e+t, A, k)
							} else {
							}
							F = *(*int64)(unsafe.Add(a, uint32(e)+8))
							w = F + d
						} else {
							w = d
						}
						x = base.I64_extend_i32_s(i) + w
						if g&1024 == 0 {
							c = x
						} else {
							G = int64(*(*int32)(unsafe.Add(a, uint32(b))))
							c = x + G
						}
					}
				}
			}
		}
		u = o + 1
		if u < n+j {
			b = b + 40
			d = c
			o = u
			continue
		}
		break
		break
	}
	m.StepsLeft = f
	return c
}
func Fn2112(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, ac, c, h, o, y, z, A, B, p, C, f, D, d, q, i int32
	var r, s, E, F, G, H, I, J, K, L, N, O, P, Q, j, t int32
	var u, R, g, S, e, v, k, w, x, T, U, V, W, ad, l, X int32
	var Y, Z, aa, ab int64
	n = 0
	ac = m.G0
	c = ac - 176
	m.G0 = c
	base.MemoryFill(m, c, n, int32(160))
	if l0 != 0 {
		goto b
	}
	Q = n
c:
	j = Q
	t = 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c+t<<2)))
	if u == 0 {
		l = j
		goto a
	}
	if j == 0 {
		goto e
	}
	R = u
	g = j
	S = c + 160
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int64)(unsafe.Add(b, uint32(g)))
	v = R
	w = S
	e = v
	k = w
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int64)(unsafe.Add(b, uint32(e)))
	if aa <= ab {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = e
	U = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if U != 0 {
		v = U
		w = e
		e = v
		k = w
		goto g
	}
	V = g
	W = e
i:
	*(*int32)(unsafe.Add(b, uint32(W)+8)) = V
	ad = *(*int32)(unsafe.Add(b, uint32(c)+168))
	l = ad
a:
	X = t + 1
	if X != 40 {
		j = l
		t = X
		goto d
	}
	m.G0 = c + 176
	m.StepsLeft = a
	return l
b:
	h = l0
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+8))
	z = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = z
	if o == z {
		goto k
	}
	A = h
	B = o
	p = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = A
	f = B
	D = c + 160
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int64)(unsafe.Add(b, uint32(f)))
	q = C
	r = D
	d = q
	i = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int64)(unsafe.Add(b, uint32(d)))
	if Y <= Z {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = d
	F = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if F != 0 {
		q = F
		r = d
		d = q
		i = r
		goto n
	}
	G = f
	H = d
p:
	*(*int32)(unsafe.Add(b, uint32(H)+8)) = G
	I = *(*int32)(unsafe.Add(b, uint32(c)+168))
	*(*int32)(unsafe.Add(b, uint32(c+p<<2))) = 0
	J = p + 1
	K = c + J<<2
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		A = I
		B = L
		p = J
		goto l
	}
	N = I
	O = K
q:
	*(*int32)(unsafe.Add(b, uint32(O))) = N
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	if y != 0 {
		h = y
		o = P
		goto j
	}
	Q = P
	goto c
k:
	N = h
	O = c
	goto q
o:
	if Y < Z {
		goto r
	}
	s = i
s:
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if E != 0 {
		C = d
		f = E
		D = s
		goto m
	}
	G = d
	H = s
	goto p
r:
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = f
	s = f
	goto s
e:
	l = u
	goto a
h:
	if aa < ab {
		goto t
	}
	x = k
u:
	T = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if T != 0 {
		R = e
		g = T
		S = x
		goto f
	}
	V = e
	W = x
	goto i
t:
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = g
	x = g
	goto u
}
func Fn2473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, G, H, I, J, c, K, L, N, O, P, Q, i, f, r int32
	var s, t, u, R, S, T, U, V, W, X, v, Y, w, n, j, g int32
	var Z, aa, x, y, z, ab, A, ac, ad, k, o, p, q, l, ae, B int32
	var C, af, ag, D, ah, ai, aj, E, h, ak, al, am, an, ao, ap, aq int32
	var d, ar, as, at int32
	e = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	i = l0
	f = l1
	r = e
	s = e
	t = e
	u = e
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	v = e
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	n = s
	j = t
	g = u
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	k = f
	o = r
	p = n
	q = j
	l = g
i:
	ae = m.G1
	B = 0
	if base.B2i32(ae == B)|base.B2i32(v == B) != 0 {
		goto j
	}
	D = k
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	E = l
m:
	h = E
a:
	ak = m.G1
	if ak == 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = K
	f = L
	r = Q
	s = N
	t = O
	u = P
	goto c
o:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 24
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
	v = X
	goto e
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = w - 158
	j = w
	g = 0
	goto g
h:
	switch n {
	case 0, 15:
		h = g
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13:
		goto p
	case 11, 14:
		goto q
	default:
	}
	if j == 36 {
		h = g
		goto a
	}
	if j == 114 {
		h = g
		goto a
	}
p:
	m.StepsLeft = b
	return 1
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if z != 0 {
		goto r
	}
	A = y
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x)+80)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = ad
	o = ac
	p = A
	q = x
	l = y
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ab
	goto s
j:
	C = 0
	m.StepsLeft = b - 1
	af = Fn1896(m, q, k, p, o, C)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto o
	}
	D = af
	goto k
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D)+7)))
	if ai&1 == 0 {
		h = l
		goto a
	}
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(aj)
	E = 2
	goto m
n:
	m.StepsLeft = b
	return h
}
func Fn2519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, D, E, F, G, H, k, I, J, K, l, c, t, L, N, O int32
	var P, Q, R, S, e, T, u, U, d, f, V, n, W, X, Y, g int32
	var Z, aa, h, ab, v, w, ac, ad, x, y, ae, af, z, ag, ah, i int32
	var ai, aj, A, ak, B, j, al, am, o, an, ao, ap, C, aq, p, q int32
	var ar, as, at, au, av, aw, r, ax, ay, az int32
	s = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	l = l0
	c = l1
	t = s
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	e = s
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	d = l
	f = t
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	g = f
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	h = g
l:
	ab = m.G1
	v = 0
	if base.B2i32(ab == v)|base.B2i32(e == v) != 0 {
		goto m
	}
	x = h
n:
	y = x
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	i = y
q:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	B = i
s:
	j = B
a:
	al = m.G1
	if al == 0 {
		goto t
	}
	o = j
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	C = d
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = I
	c = K
	t = J
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = q
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 12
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
	e = S
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l)+24))
	U = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	f = base.B2i32(U == 0)
	goto h
i:
	if f != 0 {
		j = f
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(n-54) {
		goto y
	}
z:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Y = Fn2392(m, X)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(Y == 66)
	goto j
y:
	W = base.B2i32(n != 45)
	if n != 45 {
		j = W
		goto a
	}
	goto z
k:
	if g != 0 {
		y = g
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = aa
	goto l
m:
	w = 0
	m.StepsLeft = b - 1
	ac = Fn2551(m, d, h, w)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		p = h
		q = w
		goto b
	}
	x = ac
	goto n
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	z = Fn2392(m, af)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(z == 66)
	if z == 66 {
		j = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = ah
	goto q
r:
	m.StepsLeft = b - 1
	aj = Fn2551(m, d, i, 0)
	a = m.M
	b = m.StepsLeft
	A = 1
	ak = m.G1
	if ak == A {
		p = i
		q = A
		goto b
	}
	B = aj
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = am
	goto u
v:
	m.StepsLeft = b - 1
	ao = Fn2551(m, d, c, o)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		p = o
		q = 2
		goto b
	}
	C = ao
	goto w
x:
	m.StepsLeft = b
	return C
}
func Fn2676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, z, A, B, C, D, q, E, F, f, g, G, H, I, J, K int32
	var L, N, r, O, P, h, s, d, Q, l, e, t, R, n, u, i int32
	var S, o, j, T, k, v, U, V, W, X, c, w, Y, x, Z, aa int32
	var ab, ac, ad, ae, af, ag, y, ah, ai, aj int32
	p = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	f = l0
	g = l1
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	r = p
e:
	O = m.G1
	if O == 0 {
		goto f
	}
g:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(r == x) != 0 {
		goto h
	}
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = E
	g = F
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
	y = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 8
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
	r = N
	goto e
f:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if P&1056 != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if h == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < s {
		goto n
	}
o:
	goto g
l:
	m.StepsLeft = b
	return 1
m:
	m.StepsLeft = b
	return 2
n:
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = p
	e = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = h + 8 + l*48
	R = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Q != R {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	if n == 0 {
		c = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(u)+300))
	if i == 0 {
		c = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == n {
		goto q
	}
	o = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if j == 0 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if n != T {
		o = j
		goto r
	}
	k = j
	v = o + 12
s:
	if d == 0 {
		c = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	c = X
a:
	w = l + 1
	if w < c {
		l = w
		e = c
		goto p
	}
	goto o
q:
	k = i
	v = u + 300
	goto s
h:
	m.StepsLeft = b - 1
	Fn2516(m, f, g)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto k
	}
	goto i
j:
	m.StepsLeft = b
	return 0
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, H, I, J, K, c, L, N, O, P, Q, R, d, f, g int32
	var h, u, v, S, T, U, V, W, X, Y, p, Z, i, q, aa, w int32
	var x, ab, ac, y, r, s, j, ad, z, A, ae, af, k, ag, ah, ai int32
	var t, l, aj, ak, B, al, C, am, an, n, ao, D, E, F, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	o = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	f = l1
	g = l2
	h = l3
	u = o
	v = o
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	p = o
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = u
	q = v
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	s = i
	j = q
j:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(p == z) != 0 {
		goto k
	}
	k = s
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	t = d
	l = k
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(p == 1) != 0 {
		goto o
	}
	C = l
p:
	am = m.G1
	if am == 0 {
		goto q
	}
r:
	n = C
a:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	d = L
	f = R
	g = N
	h = O
	u = P
	v = Q
	goto d
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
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
	p = Y
	goto f
g:
	i = 25
	q = base.B2i32(f < 0)
	goto h
i:
	if q != 0 {
		n = i
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ab <= f {
		n = i
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+36))
	y = base.B2i32(ac != 1)
	if y != 0 {
		s = y
		j = w
		goto j
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	m.StepsLeft = b
	return r
k:
	A = 0
	m.StepsLeft = b - 1
	ae = Fn2823(m, d, A)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = d
		E = s
		F = A
		goto b
	}
	k = ae
	goto l
m:
	if k != 0 {
		n = k
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+48))
	t = ai
	l = ah
	goto n
o:
	m.StepsLeft = b - 1
	ak = Fn2824(m, l, t, f, g, h)
	a = m.M
	b = m.StepsLeft
	B = 1
	al = m.G1
	if al == B {
		D = t
		E = l
		F = B
		goto b
	}
	C = ak
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(an)+100)) = 0
	goto r
s:
	m.StepsLeft = b
	return n
}
func Fn3060(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, S, T, U, V, W, e, X, Y, Z, aa, ab, ac, b, D, E int32
	var h, q, i, ad, ae, af, ag, ah, ai, aj, r, ak, s, al, F, G int32
	var j, t, am, u, v, w, H, an, g, k, l, n, o, ao, I, ap int32
	var aq, x, ar, y, z, A, B, C, as, at, J, au, K, p, av, L int32
	var N, O, P, Q, R, aw, ax, ay, az, aA, aB, f, aC, aD, aE int32
	d = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	b = l0
	D = d
	E = d
	h = d
	q = d
	i = d
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	r = d
g:
	ak = m.G1
	if ak != 0 {
		goto h
	}
	s = base.B2i32(b == 0)
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	j = s
	t = E
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	g = j
	k = t
	l = h
	n = q
	o = i
m:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(r == I) != 0 {
		goto n
	}
	x = k
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	y = g
	z = x
	A = l
	B = n
	C = o
b:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	K = b
s:
	p = K
a:
	av = m.G1
	if av == 0 {
		goto t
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
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = X
	D = Y
	E = ac
	h = Z
	q = aa
	i = ab
	goto e
c:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 24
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
	r = aj
	goto g
h:
	s = D
	goto i
j:
	if s != 0 {
		p = b
		goto a
	}
	if b&3 != 0 {
		p = b
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = F & 2048
	if G != 0 {
		p = b
		goto a
	}
	j = F & 16789504
	t = G
	goto k
l:
	if j != 0 {
		y = j
		z = t
		A = h
		B = q
		C = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w <= u {
		y = u
		z = w
		A = h
		B = v
		C = i
		goto b
	}
	H = b + 20
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	g = u
	k = w
	l = an
	n = v
	o = H
	goto m
n:
	m.StepsLeft = c - 1
	ap = Fn4613(m, l, g, 4, k)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		L = g
		N = k
		O = l
		P = n
		Q = o
		R = 0
		goto c
	}
	x = ap
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	goto q
r:
	m.StepsLeft = c - 1
	at = Fn6077(m, b)
	a = m.M
	c = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		L = y
		N = z
		O = A
		P = B
		Q = C
		R = J
		goto c
	}
	K = at
	goto s
t:
	m.StepsLeft = c
	return p
}
func Fn3081(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, b)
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
	ao = Fn3082(m, b, q)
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
	Fn4103(m, g)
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
func Fn3283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aq, ar, as, at, au, j, av, aw, ax, ay, az, aA, d, h, e int32
	var c, k, g, aB, aC, aD, aE, aF, aG, aH, p, aI, D, aJ, E, F int32
	var l, G, f, s, t, i, H, u, o, I, J, v, q, K, w, L int32
	var N, aK, O, x, P, aL, r, Q, R, S, T, aM, aN, U, aO, aP int32
	var aQ, aR, V, aS, aT, aU, W, aV, y, aW, aX, aY, aZ, a0, a1, n int32
	var a2, a3, a4 int32
	var a5, X, Y, Z, z, a6, aa, ab, ac, A, ad, a7, ae, af, a8, ag int64
	var ah, ai, aj, ak, B, a9, al, am, ba, an, ao, ap int64
	_ = aK
	C = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	d = l0
	h = l1
	e = l2
	c = l3
	k = l4
	g = l5
i:
	aB = m.G1
	if aB == 2 {
		goto j
	}
	p = C
k:
	aI = m.G1
	if aI != 0 {
		goto l
	}
	D = base.B2i32(uint32(g) < uint32(c))
m:
	aJ = m.G1
	if aJ == 0 {
		goto n
	}
o:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(p == U) != 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)&base.B2i32(69 < uint32(g)) != 0 {
		goto d
	}
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
d:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
e:
	m.StepsLeft = b
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = av
	h = aw
	e = ax
	c = ay
	k = az
	g = aA
	goto i
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = g
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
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
	p = aH
	goto k
l:
	D = C
	goto m
n:
	if D != 0 {
		goto s
	}
	if 69 < uint32(c) {
		goto d
	}
	if e != k {
		goto f
	}
	if c != g {
		goto f
	}
	E = 0
	if h == E {
		goto g
	}
	F = h << 2
	if F == 0 {
		goto g
	}
	base.MemoryFill(m, d, int32(0), F)
g:
	if c == 0 {
		goto b
	}
	l = c - 1
	if l != 0 {
		goto x
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(e+l<<2)))
	if Q == 0 {
		goto b
	}
	R = d + l<<3
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	an = base.I64_extend_i32_u(Q)
	ao = ba + an*an
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(ao)
	ap = int64(uint64(ao) >> 32)
	if ap == 0 {
		goto b
	}
	S = 2
	T = d + l<<(uint(S)%32) + c<<(uint(S)%32)
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + base.I32_wrap_i64(ap)
b:
	m.StepsLeft = b
	return
f:
	goto o
x:
	G = 2
	f = E
	s = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f << 2
	i = *(*int32)(unsafe.Add(a, uint32(e+t)))
	if i == 0 {
		goto A
	}
	H = d + f<<3
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	X = base.I64_extend_i32_u(i)
	Y = a5 + X*X
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(Y)
	u = 1
	o = f + u
	Z = int64(uint64(Y) >> 32)
	z = base.I64_extend_i32_u(i << (uint(u) % 32))
	if (l-f)&u != 0 {
		goto B
	}
	A = Z
	v = o
C:
	if f != c-G {
		goto D
	}
	B = A
E:
	if B == 0 {
		r = o
		goto c
	}
	x = t + (d + c<<(uint(G)%32))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	al = B + a9
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(al)
	am = int64(uint64(al) >> 32)
	if am == 0 {
		r = o
		goto c
	}
	P = x + 4
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + base.I32_wrap_i64(am)
	r = o
c:
	if l != r {
		f = f + 1
		s = s + 4
		goto z
	}
	goto y
A:
	r = f + 1
	goto c
B:
	I = o << 2
	J = I + (d + t)
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(I+e))))
	ab = Z + a6 + aa*z
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(ab)
	if i < 0 {
		goto F
	}
	ac = 0
G:
	A = int64(uint64(ab)>>32) + ac
	v = f + 2
	goto C
F:
	ac = aa
	goto G
D:
	q = v << 2
	ad = A
	K = c - v
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = q + s
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	L = q + e
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	af = ad + a7 + ae*z
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(af)
	N = w + 4
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	aK = base.B2i32(i < 0)
	if i < 0 {
		goto I
	}
	ag = 0
J:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(L+4))))
	ai = a8 + (int64(uint64(af)>>32) + ag) + ah*z
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(ai)
	if i < 0 {
		goto K
	}
	aj = 0
L:
	ak = int64(uint64(ai)>>32) + aj
	O = K - 2
	if O != 0 {
		q = q + 8
		ad = ak
		K = O
		goto H
	}
	B = ak
	goto E
I:
	ag = ae
	goto J
K:
	aj = ah
	goto L
p:
	m.StepsLeft = b - 1
	Fn3343(m, d, h, e, c, k, g)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		y = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn3343(m, d, h, k, g, e, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aS = m.G1
	if aS == V {
		y = V
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return
w:
	W = 0
	m.StepsLeft = b - 1
	Fn3254(m, d, h, e, c, k, g, W, W)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		y = 2
		goto a
	}
	goto e
	goto e
}
func Fn3378(m *base.Module, l0 int32) {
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
	C = 1806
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
	bi = Fn7479(m, B, 4158, F, D, F)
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
	I = 1807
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
	bR = Fn7479(m, H, 4158, L, J, L)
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
	Fn4615(m, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, v)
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
	R = 1808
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
	ct = Fn7479(m, Q, 4158, V, T, V)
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
	Fn4615(m, cH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, W)
	a = m.M
	b = m.StepsLeft
	goto ad
A:
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn3399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, K, L, N, O, P, c, Q, R, S, T, U, V, W, X, k int32
	var l, n, s, t, u, v, w, Y, Z, aa, ab, ac, ad, ae, x, af int32
	var f, y, ag, ah, z, A, B, o, C, D, g, E, h, p, F, ai int32
	var G, i, q, aj, H, ak, I, al, am, an, J, j, ao, r, ap, aq int32
	var ar, as, at, au, av, d, aw, ax, ay int32
	e = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	k = l0
	l = l1
	n = l2
	s = e
	t = e
	u = e
	v = e
	w = e
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	x = e
e:
	af = m.G1
	if af == 0 {
		goto f
	}
	B = k
	o = t
	C = u
	D = v
g:
	g = B
	E = s
	h = C
	p = D
	F = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = m.G1
	if ai == 0 {
		goto i
	}
	i = E
	q = F
j:
	aj = m.G1
	H = 0
	if i&base.B2i32(aj == H) == H {
		goto k
	}
	j = h
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 32
	P = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = Q
	l = R
	n = S
	s = X
	t = T
	u = U
	v = V
	w = W
	goto c
n:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 32
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ae
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(k+56)))
	switch f {
	case 0, 6:
		goto a
	default:
	}
	y = f + 12
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ag&4 != 0 {
		goto o
	}
	z = y
p:
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if A == 0 {
		goto a
	}
	B = z
	o = f
	C = A
	D = 0
	goto g
o:
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah
	goto p
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	i = base.B2i32(G == 0)
	q = G
	goto j
k:
	ak = m.G1
	I = 0
	if base.B2i32(ak == I)|base.B2i32(x == I) != 0 {
		goto q
	}
r:
	am = m.G1
	if am != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(o+4)))
	J = an
t:
	j = J
	goto l
q:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, q, n)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto n
	}
	goto r
s:
	J = h
	goto t
m:
	r = p + 1
	ap = base.B2i32(uint32(r) < uint32(j))
	if uint32(r) < uint32(j) {
		g = g + 4
		E = i
		h = j
		p = r
		F = ap
		goto h
	}
	goto a
	goto a
}
func Fn3421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, B, C, D, E, F, p, G, H, I, u, e, h, J, K, L int32
	var N, O, P, Q, f, R, S, v, i, T, w, x, U, V, c, W int32
	var X, g, Y, y, Z, aa, z, ab, A, ac, q, ad, j, ae, af, ag int32
	var d, ah, r, ai, aj, ak, al, k, l, n, o, am, an, ao, ap, aq int32
	var ar, s, as, at, au int32
	t = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	u = l0
	e = l1
	h = t
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	f = t
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	i = u
h:
	T = m.G1
	w = 0
	if base.B2i32(T == w)|base.B2i32(f == w) != 0 {
		goto i
	}
	c = e
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	g = i
l:
	Y = m.G1
	if g != 0 {
		goto m
	}
	y = 1
n:
	if y != 0 {
		goto o
	}
	q = g
p:
	ad = m.G1
	if ad != 0 {
		goto q
	}
	j = c + 4
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	d = q
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	r = j
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
x:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
b:
	al = m.G1
	if al == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u = G
	e = I
	h = H
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = o
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	f = Q
	goto f
g:
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	if e != 0 {
		goto A
	}
	v = S
B:
	i = v
	goto h
A:
	v = e
	goto B
i:
	x = 0
	m.StepsLeft = b - 1
	U = Fn3407(m, i, x)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		k = i
		l = e
		n = h
		o = x
		goto a
	}
	c = U
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	g = base.B2i32(X&31 != 2)
	goto l
m:
	y = Y
	goto n
o:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	A = g
D:
	ac = m.G1
	if ac == 0 {
		goto E
	}
	q = A
	goto p
C:
	m.StepsLeft = b - 1
	aa = Fn3418(m, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	ab = m.G1
	if ab == z {
		k = g
		l = c
		n = h
		o = z
		goto a
	}
	A = aa
	goto D
E:
	m.StepsLeft = b
	return c
q:
	j = h
	goto r
s:
	m.StepsLeft = b - 1
	af = Fn3420(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		k = q
		l = c
		n = j
		o = 2
		goto a
	}
	d = af
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	r = base.B2i32(d == 0)
	goto v
w:
	if r != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		k = d
		l = c
		n = r
		o = 3
		goto a
	}
	goto b
z:
	m.StepsLeft = b
	return c
}
func Fn3692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aS, aT, aU, aV, aW, N, aX, aY, aZ, x, e, ao, a0, a1, a2 int32
	var a3, a4, a5, a6, f, a7, y, a8, a9, ap, ba, bb, aq, c, bc, j int32
	var bd, be, z, bf, ar, bg, bh, k, bi, g, bj, bk, bl, bm, bn, l int32
	var bo, bp, bq, br, bs, as, at, au, O, A, bt, bu, bv, bw, bx, by int32
	var bz, B, bA, bB, av, bC, bD, n, C, D, bE, aw, bF, ax, bG, bH int32
	var P, bI, E, bJ, ay, F, bK, bL, az, bM, o, bN, aA, aB, Q, R int32
	var bO, bP, bQ, aC, bR, aD, bS, S, T, U, V, bT, bU, bV, bW, bX int32
	var bY, p, bZ, b0, b1, aE, b2, q, b3, W, b4, b5, b6, b7, b8, G int32
	var b9, ca, cb, cc, X, Y, Z, aa, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aF, aG, cl, cm, r, cn, co, cp, cq, cr, cs, ct, H, cu, cv, cw int32
	var aH, cx, ab, cy, I, cz, cA, cB, cC, cD, h, cE, cF, cG, cH, cI int32
	var cJ, ac, J, ad, K, ae, aI, cK, cL, cM, cN, cO, cP, cQ, af, cR int32
	var cS, d, ag, L, ah, s, cT, aJ, ai, cU, aK, aL, cV, cW, aj, cX int32
	var aM, ak, al, cY, cZ, aN, c0, c1, aO, aP, aQ, aR, c2, c3, c4, c5 int32
	var c6, c7, i, c8, c9, da, db, dc, t, u, v, w, dd, de, df, dg int32
	var dh, di, am, dj, dk, dl int32
	_ = cZ
	an = 0
	aS = m.G1
	if aS == 2 {
		goto g
	}
	x = l0
	e = l1
	ao = an
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	f = an
j:
	a7 = m.G1
	if a7 != 0 {
		goto k
	}
	y = base.B2i32(e&1 == 0)
l:
	a8 = m.G1
	if y|a8 != 0 {
		goto m
	}
	c = e >> 1
n:
	bc = m.G1
	if bc != 0 {
		goto o
	}
	j = base.B2i32(0 <= c)
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	z = x
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	k = z
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	q = j
x:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
	ab = c
z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto A
	}
B:
	dc = m.G1
	if dc == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = aX
	e = aZ
	ao = aY
	goto h
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = w
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(am))) = t
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = v
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	m.StepsLeft = b
	return 0
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto j
k:
	y = ao
	goto l
m:
	a9 = m.G1
	ap = 0
	if base.B2i32(a9 == ap)|base.B2i32(f == ap) != 0 {
		goto D
	}
	aq = e
E:
	c = aq
	goto n
D:
	m.StepsLeft = b - 1
	ba = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		t = x
		u = e
		v = y
		w = 0
		goto a
	}
	aq = ba
	goto E
o:
	j = y
	goto p
q:
	if j != 0 {
		k = x
		goto v
	}
	be = *(*int32)(unsafe.Add(a, _consts[18]))
	z = be
	goto r
s:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16864577, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bg = m.G1
	if bg == ar {
		t = z
		u = c
		v = j
		w = ar
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = 0
	bj = m.G1
	if bj == 2 {
		goto F
	}
	as = g
	at = g
	au = g
	O = g
	A = g
G:
	bt = m.G1
	if bt == 2 {
		goto H
	}
	B = g
I:
	bA = m.G1
	if bA == 0 {
		goto J
	}
	n = as
	C = at
	D = au
K:
	bE = m.G1
	if C != 0 {
		goto L
	}
	aw = 1
M:
	if aw != 0 {
		goto N
	}
	E = n
O:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	F = C
Q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(B == 1) != 0 {
		goto R
	}
	o = E
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	Q = F
	R = A
U:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(B == 2) != 0 {
		goto V
	}
	aC = O
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
Y:
	aD = o
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		t = k
		u = c
		v = j
		w = 2
		goto a
	}
	q = aE
	goto x
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	as = bo
	at = bp
	au = bq
	O = bs
	A = br
	goto G
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = V
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	aE = 0
	goto c
H:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	B = bz
	goto I
J:
	bB = m.G0
	av = bB - 16
	m.G0 = av
	bC = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	bD = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	n = bC
	C = base.B2i32(bD == 0)
	D = av
	goto K
L:
	aw = bE
	goto M
N:
	bF = m.G1
	ax = 0
	if base.B2i32(bF == ax)|base.B2i32(B == ax) != 0 {
		goto ab
	}
	P = n
ac:
	bI = m.G1
	if bI == 0 {
		aD = P
		goto Z
	}
	E = P
	goto O
ab:
	m.StepsLeft = b - 1
	bG = Fn4463(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		S = n
		T = C
		U = A
		V = 0
		goto b
	}
	P = bG
	goto ac
P:
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay
	F = ay
	goto Q
R:
	m.StepsLeft = b - 1
	bL = Fn4462(m, F, E, 7, 24)
	a = m.M
	b = m.StepsLeft
	az = 1
	bM = m.G1
	if bM == az {
		S = E
		T = F
		U = A
		V = az
		goto b
	}
	o = bL
	goto S
T:
	aA = o + 20
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = o + 12
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	Q = aA
	R = aB
	goto U
V:
	m.StepsLeft = b - 1
	bP = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		S = o
		T = Q
		U = R
		V = 2
		goto b
	}
	aC = bP
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	goto Y
aa:
	m.G0 = D + 16
	aE = aD
	goto c
y:
	W = 0
	b4 = m.G1
	if b4 == 2 {
		goto ad
	}
	X = q
	Y = W
	Z = c
	aa = W
ae:
	cd = m.G1
	ce = m.G1
	if ce == 2 {
		goto af
	}
	aF = W
ag:
	if base.B2i32(cd == 0)|base.B2i32(aF == 0) != 0 {
		goto ah
	}
	r = aa
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		t = k
		u = c
		v = q
		w = 3
		goto a
	}
	ab = aH
	goto z
ad:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	X = b9
	Y = ca
	Z = cb
	aa = cc
	goto ae
ak:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aG
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(H))) = X
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aa
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 16
	aH = 0
	goto d
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aF = ck
	goto ag
ah:
	aG = 0
	m.StepsLeft = b - 1
	cl = Fn4463(m, aG, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto ak
	}
	r = cl
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(r+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(r+4))) = X
	aH = r
	goto d
A:
	I = 0
	cz = m.G1
	if cz == 2 {
		goto al
	}
	ac = k
	J = 3169
	ad = I
	K = 2031
	ae = ab
	aI = I
am:
	cK = m.G1
	if cK == 2 {
		goto an
	}
	af = I
ao:
	cR = m.G1
	if cR == 0 {
		goto ap
	}
	L = ac
	ah = ad
	s = aI
aq:
	cT = m.G1
	if L != 0 {
		goto ar
	}
	aJ = 1
as:
	ai = 0
	cU = m.G1
	if base.B2i32(cU == ai)|base.B2i32(af == ai) != 0 {
		goto at
	}
	aK = ai
au:
	if aK != 0 {
		goto av
	}
	aj = ah
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	ak = L
	al = J
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(af == 1) != 0 {
		goto az
	}
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	db = m.G1
	if db == 1 {
		t = k
		u = ab
		v = q
		w = 4
		goto a
	}
	goto B
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ac = cE
	J = cF
	ad = cG
	K = cH
	ae = cI
	aI = cJ
	goto am
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aR
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 24
	goto e
an:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	af = cQ
	goto ao
ap:
	cS = m.G0
	d = cS - 32
	m.G0 = d
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	L = base.B2i32(K == ag)
	ah = ag
	s = d
	goto aq
ar:
	aJ = cT
	goto as
at:
	aK = aJ
	goto au
av:
	aL = 0
	m.StepsLeft = b - 1
	cV = Fn6413(m, K, ae, aL, -1)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aO = L
		aP = J
		aQ = ah
		aR = aL
		goto f
	}
	aj = cV
	goto aw
ax:
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aM
	ak = s + 8
	al = aM
	goto ay
az:
	m.StepsLeft = b - 1
	cZ = Fn8784(m, 4743, ak, aj, al)
	a = m.M
	b = m.StepsLeft
	aN = 1
	c0 = m.G1
	if c0 == aN {
		aO = ak
		aP = al
		aQ = aj
		aR = aN
		goto f
	}
	goto aA
aB:
	m.G0 = s + 32
	goto e
C:
	m.StepsLeft = b
	return q
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, aL, aM, aN, aO, p, aP, aQ, aR, aS, D, q, h, i, aT, aU int32
	var aV, aW, aX, aY, aZ, f, a0, Z, d, a1, a2, a3, a4, a5, j, a6 int32
	var a7, a8, a9, ba, E, F, aa, ab, ac, bb, bc, bd, be, bf, bg, bh int32
	var G, bi, bj, ad, H, I, bk, ae, af, ag, ah, g, J, K, L, ai int32
	var bl, aj, bm, N, ak, r, O, P, k, Q, bn, al, am, bo, bp, s int32
	var bq, t, br, an, bs, ao, bt, ap, aq, bu, bv, bw, bx, by, bz, l int32
	var bA, bB, bC, ar, bD, R, bE, u, bF, v, bG, bH, w, bI, bJ, as int32
	var bK, at, bL, S, bM, T, bN, bO, bP, bQ, bR, x, bS, bT, bU, bV int32
	var e, y, au, U, bW, bX, bY, bZ, b0, b1, b2, V, b3, b4, z, b5 int32
	var av, b6, b7, c, b8, W, b9, ca, aw, cb, cc, ax, cd, ay, az, aA int32
	var ce, cf, cg, ch, ci, cj, A, ck, cl, cm, X, cn, aB, B, co, cp int32
	var cq, cr, aC, cs, aD, ct, cu, cv, cw, cx, cy, cz, aE, cA, cB, cC int32
	var cD, cE, cF, cG, aF, cH, cI, aG, aH, Y, cJ, aI, cK, cL, cM, cN int32
	var cO, cP, cQ, aJ, cR, cS, cT, cU, cV, cW, cX, n, o, cY, cZ, c0 int32
	var c1, c2, c3, C, c4, c5, c6 int32
	_ = cp
	aK = m.G1
	if aK == 2 {
		goto h
	}
	D = l0
	q = l1
	h = l2
	i = l3
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	f = 0
k:
	a0 = m.G1
	Z = 0
	if base.B2i32(a0 == Z)|base.B2i32(f == Z) != 0 {
		goto l
	}
	R = D
m:
	bE = m.G1
	if bE != 0 {
		goto n
	}
	u = base.B2i32(R&-3 == 0)
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	v = u
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	w = v
s:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	at = w
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	S = at
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	aB = S
y:
	B = aB
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	aC = B
D:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = aP
	q = aQ
	h = aR
	i = aS
	goto i
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = o
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto k
l:
	d = 0
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	E = h
	F = i
	aa = d
	ab = d
	ac = d
I:
	bb = m.G1
	if bb == 2 {
		goto J
	}
	G = d
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	ah = d
	g = aa
	J = ab
	K = d
	L = ac
	ai = d
M:
	bl = m.G1
	if bl == 0 {
		goto N
	}
	Q = g
O:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(G == al) != 0 {
		goto P
	}
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	s = Q
S:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(G == 1) != 0 {
		goto T
	}
	ao = s
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = m.G1
	if bD == 1 {
		n = D
		o = 0
		goto a
	}
	R = ar
	goto m
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	E = a6
	F = a7
	aa = a8
	ab = ba
	ac = a9
	goto I
f:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aq
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = J
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	ar = 0
	goto e
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	G = bh
	goto K
L:
	bj = m.G0
	ad = 16
	H = bj - ad
	m.G0 = H
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	bk = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(bk+ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = af & 2147418113
	ah = base.B2i32(ag == 858980353)
	g = ae
	J = I
	K = ag
	L = H
	ai = af
	goto M
N:
	if ah != 0 {
		k = g
		goto b
	}
	if K == 1145307137 {
		k = g
		goto b
	}
	if ai&2 == 0 {
		goto W
	}
	r = g
	O = K
X:
	if O == 858980353 {
		k = r
		goto b
	}
	if O == 1145307137 {
		k = r
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if P != 0 {
		s = P
		goto S
	}
	k = P
b:
	Q = k
	goto O
W:
	aj = g
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aj-4)))
	N = bm & -4
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if ak&2 == 0 {
		aj = N
		goto Y
	}
	r = N
	O = ak & 2147418113
	goto X
P:
	am = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, am)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ap = Q
		aq = am
		goto f
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	t = 0
	m.StepsLeft = b - 1
	br = Fn8776(m, J, s, E, F, t, t, t, t)
	a = m.M
	b = m.StepsLeft
	an = 1
	bs = m.G1
	if bs == an {
		ap = s
		aq = an
		goto f
	}
	ao = br
	goto U
V:
	m.G0 = L + 16
	ar = ao
	goto e
n:
	u = R
	goto o
p:
	if u != 0 {
		aC = u
		goto D
	}
	v = 2
	goto q
r:
	switch h {
	case 0:
		B = v
		goto z
	case 1:
	default:
		S = v
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	w = bH
	goto s
t:
	m.StepsLeft = b - 1
	bJ = Fn3077(m, q, w)
	a = m.M
	b = m.StepsLeft
	as = 1
	bK = m.G1
	if bK == as {
		n = w
		o = as
		goto a
	}
	at = bJ
	goto u
v:
	m.StepsLeft = b
	return 2
x:
	T = 0
	bN = m.G1
	if bN == 2 {
		goto Z
	}
	e = h
	y = i
	au = T
	U = T
aa:
	bW = m.G1
	if bW == 2 {
		goto ab
	}
	V = T
ac:
	b3 = m.G1
	if b3 == 0 {
		goto ad
	}
	z = au
ae:
	b5 = m.G1
	av = 0
	if base.B2i32(b5 == av)|base.B2i32(V == av) != 0 {
		goto af
	}
	c = z
ag:
	b8 = m.G1
	if b8 != 0 {
		goto ah
	}
	W = base.B2i32(e <= 0)
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
ak:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(V == 1) != 0 {
		goto al
	}
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
c:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		n = S
		o = 2
		goto a
	}
	aB = X
	goto y
Z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = bS
	y = bV
	au = bT
	U = bU
	goto aa
g:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aA
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = az
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	X = 0
	goto d
ab:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	V = b2
	goto ac
ad:
	b4 = *(*int32)(unsafe.Add(a, _consts[16]))
	z = b4
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn3063(m, z, e)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ay = z
		az = U
		aA = 0
		goto g
	}
	c = b6
	goto ag
ah:
	W = U
	goto ai
aj:
	if W != 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, y, c)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cb = m.G1
	if cb == aw {
		ay = c
		az = W
		aA = aw
		goto g
	}
	goto am
an:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax&-4161537 | e<<15
	X = c
	goto d
ao:
	X = c
	goto d
A:
	m.StepsLeft = b - 1
	cp = Fn3077(m, q, B)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		n = B
		o = 3
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return 2
E:
	aD = 0
	ct = m.G1
	if ct == 2 {
		goto ap
	}
	aE = aD
aq:
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	aF = aD
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	Y = aE
au:
	cJ = m.G1
	aI = 0
	if base.B2i32(cJ == aI)|base.B2i32(aF == aI) != 0 {
		goto av
	}
aw:
	cL = m.G1
	if cL == 0 {
		goto ax
	}
ay:
	cW = m.G1
	if cW == 1 {
		n = aC
		o = 4
		goto a
	}
	goto F
ap:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aE = cz
	goto aq
az:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + aJ
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = Y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + aJ
	goto ay
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aF = cG
	goto as
at:
	cI = m.G0
	aG = cI - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	Y = aH
	goto au
av:
	m.StepsLeft = b - 1
	Fn8856(m, Y, 2)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ab, ac, ad, ae, af, i, ag, ah, ai, aj, d, g, t, D, ak int32
	var al, am, an, ao, ap, aq, j, ar, as, E, F, h, at, au, G, H int32
	var I, av, aw, ax, k, J, K, L, N, O, ay, P, f, Q, az, l int32
	var aA, u, aB, aC, aD, aE, aF, n, aG, aH, aI, aJ, e, o, R, v int32
	var aK, aL, aM, aN, aO, aP, aQ, w, aR, aS, p, aT, S, aU, aV, c int32
	var aW, x, aX, aY, T, aZ, a0, U, a1, V, W, X, a2, a3, a4, a5 int32
	var a6, a7, q, a8, a9, ba, y, Y, bb, z, bc, Z, bd, be, aa, bf int32
	var A, B, C, bg, bh, bi, bj, bk, bl, r, bm, bn, bo int32
	s = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	d = l0
	g = l1
	t = l2
	D = s
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	j = s
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	F = s
	h = D
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(j == G) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	K = d
	L = g
r:
	N = K
	O = L
s:
	ay = m.G1
	if ay != 0 {
		goto t
	}
	P = 1
u:
	f = P
	Q = O
v:
	az = m.G1
	if az == 0 {
		goto w
	}
	l = Q
x:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	z = l
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	aa = f
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = ag
	g = ah
	t = ai
	D = aj
	goto f
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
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
	j = aq
	goto h
i:
	as = m.G0
	E = as - 16
	m.G0 = E
	F = base.B2i32(d < 0)
	h = E
	goto j
k:
	if F != 0 {
		goto D
	}
	switch d {
	case 0:
		N = d
		O = g
		goto s
	case 1:
		goto p
	default:
	}
D:
	goto l
m:
	H = 0
	I = 1
	m.StepsLeft = b - 1
	Fn8601(m, d, H, I)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == I {
		A = d
		B = g
		C = H
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	J = base.B2i32(k != 2)
	if k != 2 {
		f = k
		Q = J
		goto v
	}
	K = k
	L = J
	goto r
t:
	P = N
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	l = h + 12
	goto x
y:
	u = 0
	aB = m.G1
	if aB == 2 {
		goto E
	}
	e = 1
	o = l
	R = u
	v = u
F:
	aK = m.G1
	if aK == 2 {
		goto G
	}
	w = u
H:
	aR = m.G1
	if aR == 0 {
		goto I
	}
	p = R
J:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(w == S) != 0 {
		goto K
	}
	c = p
L:
	aW = m.G1
	if aW != 0 {
		goto M
	}
	x = base.B2i32(e <= 0)
N:
	aX = m.G1
	if aX == 0 {
		goto O
	}
P:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(w == 1) != 0 {
		goto Q
	}
R:
	a0 = m.G1
	if a0 == 0 {
		goto S
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	bb = m.G1
	if bb == Y {
		A = f
		B = l
		C = Y
		goto a
	}
	z = y
	goto z
E:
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
	e = aG
	o = aJ
	R = aH
	v = aI
	goto F
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = X
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	y = 0
	goto c
G:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	w = aQ
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	p = aS
	goto J
K:
	m.StepsLeft = b - 1
	aU = Fn3063(m, p, e)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		V = p
		W = v
		X = 0
		goto d
	}
	c = aU
	goto L
M:
	x = v
	goto N
O:
	if x != 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, o, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	aZ = m.G1
	if aZ == T {
		V = c
		W = x
		X = T
		goto d
	}
	goto R
S:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U&-4161537 | e<<15
	y = c
	goto c
T:
	y = c
	goto c
A:
	Z = 0
	m.StepsLeft = b - 1
	bd = Fn3937(m, t, Z, Z, f, z, 17966620)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		A = f
		B = z
		C = 2
		goto a
	}
	aa = bd
	goto B
C:
	m.G0 = h + 16
	m.StepsLeft = b
	return aa
}
func Fn3991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, f, Z, aa, ab, ac, g, c, z, A, ad, ae int32
	var af, ag, ah, ai, aj, n, ak, al, d, B, o, am, p, C, q, D int32
	var an, h, ao, r, ap, aq, E, ar, F, as, G, at, i, j, au, H int32
	var av, aw, I, ax, s, t, u, ay, J, az, aA, e, K, v, aB, w int32
	var L, x, N, aC, k, aD, y, aE, aF, O, aG, P, aH, aI, aJ, Q int32
	var R, S, T, aK, aL, aM, aN, aO, aP, l, aQ, aR, aS int32
	U = m.G1
	if U == 2 {
		goto d
	}
	g = l0
	c = l1
	z = l2
	A = l3
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	n = 0
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	i = z
	j = A
i:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(n == H) != 0 {
		goto j
	}
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	s = g
	t = c
	u = i
m:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	aA = m.G1
	if aA == 0 {
		goto p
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
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = Z
	c = aa
	z = ab
	A = ac
	goto e
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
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
	n = aj
	goto g
h:
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&2048 != 0 {
		goto q
	}
	o = 0
	am = m.G0
	p = am - 16
	m.G0 = p
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C == o {
		goto r
	}
	h = C
s:
	if h != 0 {
		goto t
	}
u:
	r = h
b:
	m.StepsLeft = b - 1
	ap = Fn4448(m, r)
	a = m.M
	b = m.StepsLeft
	E = ap
v:
	m.StepsLeft = b - 1
	Fn4543(m, E, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + 16
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ar
w:
	if F&8192 != 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = as
y:
	at = *(*int32)(unsafe.Add(a, uint32(G+12)))
	i = at
	j = al
	goto i
q:
	F = B
	goto w
z:
	aq = *(*int32)(unsafe.Add(a, uint32(h+328)))
	E = aq
	goto v
r:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	if q == 0 {
		r = o
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if D == 0 {
		r = o
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(D+12)))
	h = an
	goto s
t:
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	if ao == 0 {
		goto z
	}
	goto u
x:
	G = d + 12
	goto y
j:
	m.StepsLeft = b - 1
	Fn3075(m, i, j, g)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		Q = g
		R = c
		S = i
		T = 0
		goto a
	}
	goto k
l:
	I = c + 4
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	s = ax
	t = I
	u = j + 1
	goto m
n:
	m.StepsLeft = b - 1
	Fn3990(m, s, u)
	a = m.M
	b = m.StepsLeft
	J = 1
	az = m.G1
	if az == J {
		Q = s
		R = t
		S = u
		T = J
		goto a
	}
	goto o
p:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&2048 != 0 {
		goto A
	}
	v = 0
	aB = m.G0
	w = aB - 16
	m.G0 = w
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == v {
		goto B
	}
	k = L
C:
	if k != 0 {
		goto D
	}
E:
	y = k
c:
	m.StepsLeft = b - 1
	aE = Fn4448(m, y)
	a = m.M
	b = m.StepsLeft
	O = aE
F:
	m.StepsLeft = b - 1
	Fn4543(m, O, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + 16
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	P = aG
G:
	if P&8192 != 0 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b
	return aJ
A:
	P = K
	goto G
I:
	aF = *(*int32)(unsafe.Add(a, uint32(k+328)))
	O = aF
	goto F
B:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		y = v
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if N == 0 {
		y = v
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(N+12)))
	k = aC
	goto C
D:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	if aD == 0 {
		goto I
	}
	goto E
H:
	aH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return aH
}
func Fn4003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG, h, d, V, W int32
	var z, aH, aI, aJ, aK, aL, aM, aN, p, aO, aP, X, Y, aQ, Z, aa int32
	var ab, ac, aR, A, aS, B, c, aT, q, aU, ad, e, aV, aW, aX, aY int32
	var aZ, i, a0, a1, a2, a3, a4, f, ae, af, ag, ah, a5, a6, a7, a8 int32
	var a9, ba, bb, ai, bc, bd, C, r, be, bf, aj, ak, D, E, j, F int32
	var al, bg, s, bh, bi, am, an, t, u, bj, ao, bk, ap, bl, bm, aq int32
	var bn, bo, bp, G, ar, bq, br, as, k, bs, bt, bu, bv, bw, bx, by int32
	var l, bz, bA, bB, at, bC, v, bD, bE, w, bF, bG, au, bH, H, bI int32
	var bJ, bK, I, J, K, bL, bM, bN, bO, bP, bQ, x, bR, bS, bT, bU int32
	var L, N, O, P, bV, bW, bX, bY, bZ, b0, b1, b2, av, aw, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, y, cc, cd, ce, cf, cg, Q, R, S int32
	var T, U, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	_ = b3
	o = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	h = l0
	d = l1
	V = o
	W = o
	z = o
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	p = o
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	B = V
	c = W
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	q = B
n:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(p == ad) != 0 {
		goto o
	}
	v = q
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	w = z
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	H = d
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	I = h
	J = H
	K = v
v:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
c:
	cg = m.G1
	if cg == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aC
	d = aG
	V = aD
	W = aE
	z = aF
	goto h
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = U
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	m.StepsLeft = b
	return
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	p = aN
	goto j
k:
	aP = m.G0
	X = 16
	Y = aP - X
	m.G0 = Y
	aQ = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if Z != 0 {
		A = Z
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aQ-X)+12)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if ac == ab {
		A = ab
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	A = aR
d:
	aS = *(*int32)(unsafe.Add(a, uint32(A+312)))
	B = base.B2i32(aS == 2)
	c = Y
	goto l
m:
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	q = c + 8
	goto n
o:
	e = 0
	aV = m.G1
	if aV == 2 {
		goto z
	}
	f = q
	ae = e
	af = e
	ag = e
	ah = e
A:
	a5 = m.G1
	if a5 == 2 {
		goto B
	}
	ai = e
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	D = ae
	E = af
	j = ag
	F = ah
	al = e
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	t = D
	u = E
G:
	bj = m.G1
	if u != 0 {
		goto H
	}
	ao = 1
I:
	if ao != 0 {
		goto J
	}
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	as = j
M:
	k = as
a:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		Q = h
		R = d
		S = q
		T = z
		U = 0
		goto b
	}
	v = at
	goto p
z:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = a0
	ae = a1
	af = a4
	ag = a2
	ah = a3
	goto A
O:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	at = 0
	goto e
B:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto C
D:
	bd = m.G0
	C = bd - 16
	m.G0 = C
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = r
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aj = be + bf<<2
	ak = *(*int32)(unsafe.Add(a, uint32(r+8)))
	D = ak
	E = aj
	j = 0
	F = C
	al = base.B2i32(uint32(aj) <= uint32(ak))
	goto E
F:
	if al == 0 {
		goto P
	}
Q:
	if f == 0 {
		k = j
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	k = an
	goto a
R:
	t = s
	u = base.B2i32(f == 0)
	goto G
P:
	s = D
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi&128 == 0 {
		goto R
	}
	am = s + 28
	if uint32(am) < uint32(E) {
		s = am
		goto S
	}
	goto Q
H:
	ao = bj
	goto I
J:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(ai == ap) != 0 {
		goto T
	}
	aq = u
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
W:
	goto K
T:
	m.StepsLeft = b - 1
	bl = Fn9045(m, t)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto O
	}
	aq = bl
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	goto W
L:
	bp = *(*int32)(unsafe.Add(a, uint32(t+8)))
	m.StepsLeft = b - 1
	G = Fn5667(m, bp)
	a = m.M
	b = m.StepsLeft
	if G == 2 {
		k = j
		goto a
	}
	ar = G + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if bq&32 == 0 {
		k = ar
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = br
	goto M
N:
	m.G0 = F + 16
	at = k
	goto e
q:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = bE
	goto r
s:
	m.StepsLeft = b - 1
	bG = Fn4000(m, 0, v, w, h, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bH = m.G1
	if bH == au {
		Q = h
		R = d
		S = v
		T = w
		U = au
		goto b
	}
	H = bG
	goto t
u:
	bJ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	bK = *(*int32)(unsafe.Add(a, _consts[20]))
	I = bJ
	J = bK
	K = c + 12
	goto v
w:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	L = I
	N = J
	O = 1
	P = K
Y:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	av = 0
aa:
	if base.B2i32(bV == 0)|base.B2i32(av == 0) != 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if b5 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		Q = I
		R = J
		S = K
		T = w
		U = 2
		goto b
	}
	goto c
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	L = bR
	N = bS
	O = bT
	P = bU
	goto Y
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	goto f
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	av = b2
	goto aa
ab:
	aw = 1
	m.StepsLeft = b - 1
	b3 = Fn8649(m, L, N, O, P, aw)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aw {
		goto ad
	}
	goto ac
x:
	m.G0 = c + 16
	goto y
}
func Fn4006(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG, h, d, V, W int32
	var z, aH, aI, aJ, aK, aL, aM, aN, p, aO, aP, X, Y, aQ, Z, aa int32
	var ab, ac, aR, A, aS, B, c, aT, q, aU, ad, e, aV, aW, aX, aY int32
	var aZ, i, a0, a1, a2, a3, a4, f, ae, af, ag, ah, a5, a6, a7, a8 int32
	var a9, ba, bb, ai, bc, bd, C, r, be, bf, aj, ak, D, E, j, F int32
	var al, bg, s, bh, bi, am, an, t, u, bj, ao, bk, ap, bl, bm, aq int32
	var bn, bo, bp, G, ar, bq, br, as, k, bs, bt, bu, bv, bw, bx, by int32
	var l, bz, bA, bB, at, bC, v, bD, bE, w, bF, bG, au, bH, H, bI int32
	var bJ, bK, I, J, K, bL, bM, bN, bO, bP, bQ, x, bR, bS, bT, bU int32
	var L, N, O, P, bV, bW, bX, bY, bZ, b0, b1, b2, av, aw, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, y, cc, cd, ce, cf, cg, Q, R, S int32
	var T, U, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	_ = b3
	o = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	h = l0
	d = l1
	V = o
	W = o
	z = o
h:
	aH = m.G1
	if aH == 2 {
		goto i
	}
	p = o
j:
	aO = m.G1
	if aO == 0 {
		goto k
	}
	B = V
	c = W
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	q = B
n:
	aU = m.G1
	ad = 0
	if base.B2i32(aU == ad)|base.B2i32(p == ad) != 0 {
		goto o
	}
	v = q
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	w = z
r:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	H = d
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	I = h
	J = H
	K = v
v:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
c:
	cg = m.G1
	if cg == 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aC
	d = aG
	V = aD
	W = aE
	z = aF
	goto h
b:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = U
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	m.StepsLeft = b
	return
i:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	p = aN
	goto j
k:
	aP = m.G0
	X = 16
	Y = aP - X
	m.G0 = Y
	aQ = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if Z != 0 {
		A = Z
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aQ-X)+12)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if ac == ab {
		A = ab
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	A = aR
d:
	aS = *(*int32)(unsafe.Add(a, uint32(A+312)))
	B = base.B2i32(aS&-3 == 0)
	c = Y
	goto l
m:
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	q = c + 8
	goto n
o:
	e = 0
	aV = m.G1
	if aV == 2 {
		goto z
	}
	f = q
	ae = e
	af = e
	ag = e
	ah = e
A:
	a5 = m.G1
	if a5 == 2 {
		goto B
	}
	ai = e
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	D = ae
	E = af
	j = ag
	F = ah
	al = e
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	t = D
	u = E
G:
	bj = m.G1
	if u != 0 {
		goto H
	}
	ao = 1
I:
	if ao != 0 {
		goto J
	}
K:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	as = j
M:
	k = as
a:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = m.G1
	if bC == 1 {
		Q = h
		R = d
		S = q
		T = z
		U = 0
		goto b
	}
	v = at
	goto p
z:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = a0
	ae = a1
	af = a4
	ag = a2
	ah = a3
	goto A
O:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	at = 0
	goto e
B:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto C
D:
	bd = m.G0
	C = bd - 16
	m.G0 = C
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = r
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aj = be + bf<<2
	ak = *(*int32)(unsafe.Add(a, uint32(r+8)))
	D = ak
	E = aj
	j = 0
	F = C
	al = base.B2i32(uint32(aj) <= uint32(ak))
	goto E
F:
	if al == 0 {
		goto P
	}
Q:
	if f == 0 {
		k = j
		goto a
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	k = an
	goto a
R:
	t = s
	u = base.B2i32(f == 0)
	goto G
P:
	s = D
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi&128 == 0 {
		goto R
	}
	am = s + 28
	if uint32(am) < uint32(E) {
		s = am
		goto S
	}
	goto Q
H:
	ao = bj
	goto I
J:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(ai == ap) != 0 {
		goto T
	}
	aq = u
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
W:
	goto K
T:
	m.StepsLeft = b - 1
	bl = Fn9045(m, t)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto O
	}
	aq = bl
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	goto W
L:
	bp = *(*int32)(unsafe.Add(a, uint32(t+8)))
	m.StepsLeft = b - 1
	G = Fn5667(m, bp)
	a = m.M
	b = m.StepsLeft
	if G == 2 {
		k = j
		goto a
	}
	ar = G + 16
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if bq&32 == 0 {
		k = ar
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = br
	goto M
N:
	m.G0 = F + 16
	at = k
	goto e
q:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = bE
	goto r
s:
	m.StepsLeft = b - 1
	bG = Fn4000(m, 0, v, w, h, d)
	a = m.M
	b = m.StepsLeft
	au = 1
	bH = m.G1
	if bH == au {
		Q = h
		R = d
		S = v
		T = w
		U = au
		goto b
	}
	H = bG
	goto t
u:
	bJ = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	bK = *(*int32)(unsafe.Add(a, _consts[20]))
	I = bJ
	J = bK
	K = c + 12
	goto v
w:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	L = I
	N = J
	O = 1
	P = K
Y:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	av = 0
aa:
	if base.B2i32(bV == 0)|base.B2i32(av == 0) != 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if b5 == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		Q = I
		R = J
		S = K
		T = w
		U = 2
		goto b
	}
	goto c
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	L = bR
	N = bS
	O = bT
	P = bU
	goto Y
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = P
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	goto f
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	av = b2
	goto aa
ab:
	aw = 1
	m.StepsLeft = b - 1
	b3 = Fn8649(m, L, N, O, P, aw)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aw {
		goto ad
	}
	goto ac
x:
	m.G0 = c + 16
	goto y
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aX, aY, aZ, a0, a1, p, a2, a3, a4, a5, a6, q, C, D, ax int32
	var ab, a7, a8, a9, ba, bb, bc, bd, g, be, bf, E, bg, ay, bh, bi int32
	var d, bj, bk, h, bl, ac, bm, bn, bo, bp, bq, i, br, bs, bt, bu int32
	var bv, bw, F, e, j, k, ad, ae, bx, by, bz, bA, bB, bC, bD, r int32
	var bE, az, bF, bG, c, bH, aA, bI, bJ, af, l, s, bK, bL, aB, bM int32
	var bN, G, bO, bP, bQ, bR, ag, bS, bT, bU, bV, H, I, J, K, L int32
	var bW, bX, bY, bZ, b0, b1, n, b2, b3, b4, aC, aD, b5, N, b6, b7 int32
	var b8, b9, ca, cb, ah, cc, cd, ce, O, ai, P, cf, cg, ch, ci, cj int32
	var ck, cl, aj, cm, aE, cn, co, cp, aF, cq, cr, aG, cs, ct, cu, cv int32
	var cw, cx, ak, cy, cz, cA, aH, cB, al, cC, aI, cD, cE, cF, cG, cH int32
	var am, cI, cJ, cK, Q, an, R, cL, cM, cN, cO, cP, cQ, cR, ao, cS int32
	var aJ, cT, cU, cV, aK, cW, cX, aL, cY, cZ, c0, c1, c2, c3, ap, c4 int32
	var c5, c6, aM, c7, aq, c8, ar, c9, da, db, dc, dd, t, de, df, dg int32
	var dh, di, o, f, S, aN, aO, dj, dk, dl, dm, dn, do, dp, u, dq int32
	var dr, as, at, ds, dt, v, au, du, aP, dv, dw, aQ, dx, T, dy, dz int32
	var U, dA, dB, aR, dC, aS, aT, aU, dD, av, dE, dF, dG, dH, dI, V int32
	var W, dJ, dK, dL, aw, dM, dN, dO, dP, X, Y, Z, dQ, dR, dS, dT int32
	var dU, dV, w, dW, dX, dY, aV, dZ, aW, d0, x, y, z, A, d1, d2 int32
	var d3, d4, d5, d6, B, d7, d8, d9 int32
	_, _, _ = cp, cV, dN
	aa = 0
	aX = m.G1
	if aX == 2 {
		goto n
	}
	q = l0
	C = l1
	D = l2
	ax = aa
	ab = aa
o:
	a7 = m.G1
	if a7 == 2 {
		goto p
	}
	g = aa
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	E = ax
s:
	bg = m.G1
	ay = 0
	if base.B2i32(bg == ay)|base.B2i32(g == ay) != 0 {
		goto t
	}
	d = E
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	h = ab
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	N = q
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	al = N
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	aq = al
C:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
	aW = aq
E:
	d0 = m.G1
	if d0 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = a2
	C = a6
	D = a3
	ax = a4
	ab = a5
	goto o
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = A
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	m.StepsLeft = b
	return 0
p:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	g = bd
	goto q
r:
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	E = bf
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn6068(m, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		x = q
		y = E
		z = ab
		A = 0
		goto a
	}
	d = bh
	goto u
v:
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
	h = bk
	goto w
x:
	ac = 0
	bm = m.G1
	if bm == 2 {
		goto G
	}
	F = h
	e = q
	j = C
	k = D
	ad = ac
	ae = ac
H:
	bx = m.G1
	if bx == 2 {
		goto I
	}
	r = ac
J:
	bE = m.G1
	az = 0
	if base.B2i32(bE == az)|base.B2i32(r == az) != 0 {
		goto K
	}
	c = ad
L:
	bH = m.G1
	if bH == 0 {
		goto M
	}
	l = F
	s = ae
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
P:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(r == 1) != 0 {
		goto Q
	}
d:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	G = e
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
U:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(r == 2) != 0 {
		goto V
	}
e:
	bR = m.G1
	if bR == 0 {
		goto W
	}
	ag = l
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(r == 3) != 0 {
		goto aa
	}
f:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = 1
	b5 = m.G1
	if b5 == aD {
		x = q
		y = d
		z = h
		A = aD
		goto a
	}
	N = aC
	goto y
G:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = br
	e = bw
	j = bs
	k = bt
	ad = bu
	ae = bv
	goto H
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = K
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 24
	aC = 0
	goto h
I:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	r = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = Fn4473(m, F, 12, 17967376)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		H = F
		I = e
		J = ad
		K = ae
		L = 0
		goto b
	}
	c = bF
	goto L
M:
	aA = c + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bI&1 == 0 {
		goto ac
	}
	af = aA
ad:
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	l = af
	s = base.B2i32(e == 0)
	goto N
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	af = bJ
	goto ad
O:
	if s != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4467(m, c, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bM = m.G1
	if bM == aB {
		H = l
		I = e
		J = c
		K = s
		L = aB
		goto b
	}
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = j
	G = base.B2i32(j == 0)
	goto S
T:
	if G != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4467(m, c, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		H = l
		I = G
		J = c
		K = s
		L = 2
		goto b
	}
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = k
	ag = base.B2i32(k == 0)
	goto X
Y:
	if ag != 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4467(m, c, k)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		H = ag
		I = G
		J = c
		K = s
		L = 3
		goto b
	}
	goto f
ab:
	aC = c
	goto h
z:
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	O = d
	ai = 3601
	P = N
af:
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	aj = 0
ah:
	cm = m.G1
	aE = 0
	if base.B2i32(cm == aE)|base.B2i32(aj == aE) != 0 {
		goto ai
	}
aj:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(aj == 1) != 0 {
		goto ak
	}
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cB = m.G1
	if cB == 1 {
		x = N
		y = d
		z = h
		A = 2
		goto a
	}
	al = aH
	goto A
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	cd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	O = cc
	ai = cd
	P = ce
	goto af
j:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aG
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = O
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = P
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 12
	aH = 0
	goto i
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aj = cl
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn8498(m, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aG = 0
		goto j
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	cp = Fn8501(m, O, ai, P)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cq = m.G1
	if cq == aF {
		aG = aF
		goto j
	}
	goto al
am:
	aH = P
	goto i
B:
	aI = 2
	cD = m.G1
	if cD == aI {
		goto an
	}
	Q = d
	an = 3537
	R = aI
ao:
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	ao = 0
aq:
	cS = m.G1
	aJ = 0
	if base.B2i32(cS == aJ)|base.B2i32(ao == aJ) != 0 {
		goto ar
	}
as:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(ao == 1) != 0 {
		goto at
	}
au:
	cX = m.G1
	if cX == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c7 = m.G1
	if c7 == 1 {
		x = al
		y = d
		z = h
		A = 3
		goto a
	}
	aq = aM
	goto C
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	cJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	Q = cI
	an = cJ
	R = cK
	goto ao
l:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aL
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = Q
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = R
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	aM = 0
	goto k
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ao = cR
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn8498(m, Q)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aL = 0
		goto l
	}
	goto as
at:
	m.StepsLeft = b - 1
	cV = Fn8501(m, Q, an, R)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cW = m.G1
	if cW == aK {
		aL = aK
		goto l
	}
	goto au
av:
	aM = R
	goto k
D:
	ar = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	o = d
	f = C
	S = D
	aN = ar
	aO = ar
ax:
	dj = m.G1
	if dj == 2 {
		goto ay
	}
	u = ar
az:
	dq = m.G1
	if dq == 0 {
		goto aA
	}
	v = aN
	au = aO
aB:
	du = m.G1
	aP = 0
	if base.B2i32(du == aP)|base.B2i32(u == aP) != 0 {
		goto aC
	}
	aQ = S
aD:
	dx = m.G1
	if dx != 0 {
		goto aE
	}
	T = base.B2i32(f == 10)
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	U = T
aH:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(u == 1) != 0 {
		goto aI
	}
	aS = f
aJ:
	aT = aS
	aU = U
aK:
	dD = m.G1
	if dD != 0 {
		goto aL
	}
	av = base.B2i32(v == 0)
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
	V = av
	W = aU
aO:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(u == 2) != 0 {
		goto aP
	}
	aw = W
aQ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(u == 3) != 0 {
		goto aR
	}
g:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dZ = m.G1
	if dZ == 1 {
		x = aq
		y = d
		z = h
		A = 4
		goto a
	}
	aW = aV
	goto E
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 20
	dd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	df = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	di = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = de
	f = di
	S = df
	aN = dg
	aO = dh
	goto ax
c:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = Z
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = au
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 20
	aV = 0
	goto m
ay:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	u = dp
	goto az
aA:
	dr = m.G0
	as = dr - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	ds = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	dt = Fn8690(m, at, ds+28)
	a = m.M
	b = m.StepsLeft
	v = dt
	au = as
	goto aB
aC:
	m.StepsLeft = b - 1
	dv = Fn8500(m, o, 3761, S)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		X = f
		Y = S
		Z = 0
		goto c
	}
	aQ = dv
	goto aD
aE:
	T = aQ
	goto aF
aG:
	if T != 0 {
		aT = f
		aU = T
		goto aK
	}
	dz = *(*int32)(unsafe.Add(a, _consts[23]))
	U = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	dB = Fn8500(m, o, U, f)
	a = m.M
	b = m.StepsLeft
	aR = 1
	dC = m.G1
	if dC == aR {
		X = f
		Y = U
		Z = aR
		goto c
	}
	aS = dB
	goto aJ
aL:
	av = aT
	goto aM
aN:
	if av != 0 {
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG&2147418113 == 2040070145 {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v+8)))
	dI = *(*int32)(unsafe.Add(a, _consts[24]))
	V = dI
	W = dH
	goto aO
aP:
	m.StepsLeft = b - 1
	dK = Fn5672(m, W)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		X = V
		Y = W
		Z = 2
		goto c
	}
	aw = dK
	goto aQ
aR:
	m.StepsLeft = b - 1
	dN = Fn8500(m, o, V, aw)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		X = V
		Y = aw
		Z = 3
		goto c
	}
	goto g
aS:
	m.G0 = au + 16
	aV = o
	goto m
F:
	m.StepsLeft = b
	return aW
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bg = Fn7939(m, 16846559, 4)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = L
	goto C
q:
	bk = m.G0
	an = 16
	N = bk - an
	m.G0 = N
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bm = Fn8587(m, bl)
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bN = Fn8768(m, X, O, P, Q, R, u, V)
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
	h = 17967856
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
	Fn4019(m, y, h)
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
	Fn4020(m, e, aa)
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
	ad = 2358
	ae = g
	af = 2349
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
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	ah = aP
	ai = ag
	goto ar
as:
	m.StepsLeft = b - 1
	c1 = Fn4149(m, ah, ad, ae, af, C)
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
func Fn4207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bg = Fn7939(m, 16846559, 4)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = L
	goto C
q:
	bk = m.G0
	an = 16
	N = bk - an
	m.G0 = N
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bm = Fn8587(m, bl)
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bN = Fn8768(m, X, O, P, Q, R, u, V)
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
	h = 17967856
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
	Fn4019(m, y, h)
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
	Fn4020(m, e, aa)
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
	ad = 2343
	ae = g
	af = 2349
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
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	ah = aP
	ai = ag
	goto ar
as:
	m.StepsLeft = b - 1
	c1 = Fn4149(m, ah, ad, ae, af, C)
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
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bg = Fn7939(m, 16846559, 4)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = L
	goto C
q:
	bk = m.G0
	an = 16
	N = bk - an
	m.G0 = N
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ao
	bl = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bm = Fn8587(m, bl)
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bN = Fn8768(m, X, O, P, Q, R, u, V)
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
	h = 17967856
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
	Fn4019(m, y, h)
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
	Fn4020(m, e, aa)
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
	ad = 2344
	ae = g
	af = 2349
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
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	ah = aP
	ai = ag
	goto ar
as:
	m.StepsLeft = b - 1
	c1 = Fn4149(m, ah, ad, ae, af, C)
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
func Fn4282(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ab, ac, ad, ae, af, p, ag, ah, ai, c, E, F, aj, ak, al int32
	var am, an, ao, ap, i, aq, ar, G, q, e, as, at, au, f, av, H int32
	var aw, I, ax, ay, r, az, j, aA, s, aB, aC, aD, aE, aF, g, aG int32
	var aH, aI, aJ, aK, k, t, u, v, w, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, J, K, aT, aU, L, aV, aW, aX, aY, aZ, a0, a1, h, a2, a3 int32
	var a4, N, O, a5, x, a6, l, a7, y, a8, a9, ba, bb, bc, P, bd int32
	var be, n, Q, bf, bg, bh, bi, bj, bk, bl, R, bm, S, d, T, bn int32
	var bo, bp, U, bq, br, z, bs, V, bt, bu, bv, bw, bx, by, bz, W int32
	var bA, bB, bC, X, bD, Y, bE, bF, Z, aa, bG, A, B, C, bH, bI int32
	var bJ, bK, bL, bM, D, bN, bO, bP int32
	o = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	c = l0
	E = o
	F = o
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = o
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	q = E
	e = F
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	f = q
m:
	av = m.G1
	if f != 0 {
		goto n
	}
	H = 1
o:
	if H != 0 {
		goto p
	}
	j = f
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	x = c
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	l = x
u:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	Y = l
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	Z = Y
y:
	aa = Z
z:
	bG = m.G1
	if bG == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = ag
	E = ai
	F = ah
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = C
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = e
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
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
	G = ar - 16
	m.G0 = G
	q = base.B2i32(c == 0)
	e = G
	goto k
l:
	if q != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 == 5 {
		aa = c
		goto z
	}
b:
	au = *(*int32)(unsafe.Add(a, _consts[27]))
	f = au
	goto m
n:
	H = av
	goto o
p:
	aw = m.G1
	I = 0
	if base.B2i32(aw == I)|base.B2i32(i == I) != 0 {
		goto B
	}
	r = f
C:
	az = m.G1
	if az == 0 {
		goto D
	}
E:
	j = r
	goto q
B:
	m.StepsLeft = b - 1
	ax = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		A = c
		B = f
		C = 0
		goto a
	}
	r = ax
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[27])) = r
	goto E
r:
	s = 0
	aB = m.G1
	if aB == 2 {
		goto F
	}
	k = c
	t = j
	u = s
	v = s
	w = c
G:
	aL = m.G1
	aM = m.G1
	if aM == 2 {
		goto H
	}
	J = s
I:
	if base.B2i32(aL == 0)|base.B2i32(J == 0) != 0 {
		goto J
	}
	L = k
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = 1
	a5 = m.G1
	if a5 == O {
		A = c
		B = j
		C = O
		goto a
	}
	x = N
	goto s
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = aG
	t = aH
	u = aI
	v = aJ
	w = aK
	goto G
M:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = K
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
	N = 0
	goto c
H:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	J = aS
	goto I
J:
	K = 0
	m.StepsLeft = b - 1
	aT = Fn8637(m, k, t, u, v, w, K)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto M
	}
	L = aT
	goto K
L:
	N = L
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	l = e + 12
	goto u
v:
	y = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	n = l
	Q = y
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	R = y
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	d = Q
	T = y
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
U:
	bp = m.G1
	U = 0
	if base.B2i32(bp == U)|base.B2i32(R == U) != 0 {
		goto V
	}
	z = d
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
Y:
	V = z
Z:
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
		A = l
		B = j
		C = 2
		goto a
	}
	Y = X
	goto w
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 8
	bc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	be = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = bd
	Q = be
	goto O
ab:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(W))) = n
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	X = 0
	goto d
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	R = bl
	goto Q
R:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	d = S
	T = base.B2i32(S == 0)
	goto S
T:
	if T != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if bo&31 == 5 {
		V = d
		goto Z
	}
e:
	goto U
V:
	m.StepsLeft = b - 1
	bq = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ab
	}
	z = bq
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto Y
aa:
	X = V
	goto d
x:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = bF
	goto y
A:
	m.G0 = e + 16
	m.StepsLeft = b
	return aa
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, e, L, N, O, P, Q, R, n, d, g int32
	var w, x, y, S, T, U, V, W, X, Y, z, Z, aa, A, o, p int32
	var q, ab, B, r, c, C, i, ac, ad, s, ae, j, af, D, t, ag int32
	var k, ah, ai, aj, E, ak, F, u, l, al, am, v, an, ao, ap, aq int32
	var ar, as, at, f, au, av, aw int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	n = l0
	d = l1
	g = l2
	w = h
	x = h
	y = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	z = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	o = w
	p = x
	q = y
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	B = p
	r = q
i:
	c = n
	C = o
	i = B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	if ac == 0 {
		goto k
	}
	s = C
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
	t = s
n:
	ag = m.G1
	k = 0
	ah = m.G1
	if base.B2i32(r&base.B2i32(ag == k) == k)&(base.B2i32(ah == k)|base.B2i32(z == k)) != 0 {
		goto o
	}
	E = t
p:
	ak = m.G1
	if ak != 0 {
		goto q
	}
	F = E + c
r:
	u = i
	l = F
s:
	al = m.G1
	if al == 0 {
		goto t
	}
u:
	v = u
a:
	an = m.G1
	if an == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = L
	d = R
	g = N
	w = O
	x = P
	y = Q
	goto c
w:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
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
	z = Y
	goto e
f:
	if g == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+68)))
	A = aa & 16777215
y:
	o = A
	p = 0
	q = base.B2i32(uint32(d) <= uint32(n))
	goto g
x:
	A = 0
	goto y
h:
	if q != 0 {
		v = p
		goto a
	}
	B = 0
	r = base.B2i32(uint32(o) < 3)
	goto i
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = base.B2i32(ad != 47)
	goto l
m:
	if s != 0 {
		t = 1
		goto n
	}
	j = c + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(j) {
		v = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = j + 1
	if af == 47 {
		j = D
		goto z
	}
	u = c
	l = D - 1
	goto s
o:
	m.StepsLeft = b - 1
	ai = Fn3608(m, c, d, g)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto w
	}
	E = ai
	goto p
q:
	F = c
	goto r
t:
	am = base.B2i32(uint32(l) < uint32(d))
	if uint32(l) < uint32(d) {
		c = l
		C = am
		i = u
		goto j
	}
	goto u
v:
	m.StepsLeft = b
	return v
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, E, F, G, H, f, I, J, K, L, N, e, c, g, v int32
	var w, O, P, Q, R, S, T, U, x, V, W, n, X, y, o, p int32
	var q, Y, r, d, z, Z, aa, s, ab, j, ac, A, t, ad, k, ae int32
	var af, ag, B, ah, C, h, ai, aj, u, ak, al, am, an, ao, ap, aq int32
	var i, ar, as, at int32
	l = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	e = l0
	c = l1
	g = l2
	v = l
	w = l
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	x = l
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	o = e
	p = v
	q = w
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	r = q
i:
	d = o
	z = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z == 0 {
		goto k
	}
	s = z
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
	t = s
n:
	ad = m.G1
	k = 0
	ae = m.G1
	if base.B2i32(r&base.B2i32(ad == k) == k)&(base.B2i32(ae == k)|base.B2i32(x == k)) != 0 {
		goto o
	}
	B = t
p:
	ah = m.G1
	if ah != 0 {
		goto q
	}
	C = B + d
r:
	h = C
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
u:
	u = h
a:
	ak = m.G1
	if ak == 0 {
		goto v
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
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = I
	c = N
	g = J
	v = K
	w = L
	goto c
w:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = b
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	x = U
	goto e
f:
	if uint32(e) < uint32(c) {
		goto x
	}
	n = e
y:
	if g == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(g+68)))
	y = X & 16777215
A:
	o = n
	p = y
	q = base.B2i32(uint32(c) <= uint32(n))
	goto g
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = base.B2i32(W == 47) + e
	goto y
z:
	y = 0
	goto A
h:
	if q != 0 {
		u = o
		goto a
	}
	r = base.B2i32(uint32(p) < 3)
	goto i
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = base.B2i32(aa != 47)
	goto l
m:
	if s != 0 {
		t = 1
		goto n
	}
	j = d + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(j) {
		u = d
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = j + 1
	if ac == 47 {
		j = A
		goto B
	}
	h = A - 1
	goto s
o:
	m.StepsLeft = b - 1
	af = Fn3608(m, d, c, g)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto w
	}
	B = af
	goto p
q:
	C = d
	goto r
t:
	aj = base.B2i32(uint32(h) < uint32(c))
	if uint32(h) < uint32(c) {
		d = h
		z = aj
		goto j
	}
	goto u
v:
	m.StepsLeft = b
	return u
}
func Fn4301(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ag, ah, ai, aj, ak, w, al, am, an, d, x, y, ao, ap, aq int32
	var ar, as, at, au, h, av, J, i, aw, ax, ay, az, aA, aB, aC, e int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, K, aL, aM, L, z, aN, A, N int32
	var B, C, aO, O, aP, P, j, aQ, aR, aS, aT, aU, Q, aV, aW, aX int32
	var aY, aZ, D, a0, c, a1, l, a2, a3, n, a4, o, a5, R, p, a6 int32
	var E, g, S, T, U, V, F, W, X, Y, G, Z, aa, a7, k, ab int32
	var f, a8, a9, ac, ba, bb, ad, bc, bd, ae, be, q, bf, bg, bh, bi int32
	var af, bj, bk, H, bl, bm, bn, r, s, t, u, bo, bp, bq, br, bs int32
	var bt, I, bu, bv, bw int32
	_, _ = a9, bg
	v = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	d = l0
	x = v
	y = v
h:
	ao = m.G1
	if ao == 2 {
		goto i
	}
	h = v
j:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(h == J) != 0 {
		goto k
	}
	c = y
l:
	a1 = m.G1
	if a1 != 0 {
		goto m
	}
	l = base.B2i32(c == 0)
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	f = l
p:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	q = f
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	af = q
x:
	bj = m.G1
	if bj == 0 {
		goto y
	}
	H = d
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	an = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = al
	x = am
	y = an
	goto h
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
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
	h = au
	goto j
k:
	i = 0
	aw = m.G1
	if aw == 2 {
		goto D
	}
	e = 16930168
E:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto F
	}
	K = i
G:
	if base.B2i32(aD == 0)|base.B2i32(K == 0) != 0 {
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
e:
	a0 = m.G1
	if a0 == 1 {
		r = d
		s = x
		t = y
		u = 0
		goto a
	}
	c = D
	goto l
D:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto E
K:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + Q
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = e
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + Q
	D = 0
	goto e
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	K = aK
	goto G
H:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto K
	}
	goto I
J:
	m.StepsLeft = b - 1
	L = Fn9834(m, e, 61)
	a = m.M
	b = m.StepsLeft
	if e == L {
		goto L
	}
	z = L - e
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z+e))))
	if aN != 0 {
		j = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	if A == 0 {
		j = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if N == 0 {
		j = i
		goto b
	}
	B = N
	C = A + 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn9842(m, e, B, z)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto N
	}
O:
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if P != 0 {
		B = P
		C = C + 4
		goto M
	}
	j = i
b:
	D = j
	goto e
L:
	D = 0
	goto e
P:
	j = O + 1
	goto b
N:
	O = B + z
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aP == 61 {
		goto P
	}
	goto O
m:
	l = x
	goto n
o:
	if l != 0 {
		af = l
		goto x
	}
	if c&3 == 0 {
		g = c
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a3 == 0 {
		goto Q
	}
	n = c + 1
	if n&3 == 0 {
		g = n
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if a4 == 0 {
		k = n
		goto d
	}
	o = c + 2
	if o&3 == 0 {
		g = o
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a5 == 0 {
		k = o
		goto d
	}
	R = 3
	p = c + R
	if p&R == 0 {
		g = p
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a6 == 0 {
		k = p
		goto d
	}
	E = c + 4
	if E&3 != 0 {
		k = E
		goto d
	}
	g = E
c:
	S = g - 5
	T = g - 4
R:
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
		goto R
	}
	Y = V
	G = F
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a7 != 0 {
		Y = aa
		G = G + Z
		goto S
	}
	k = aa
d:
	ab = k - c
T:
	f = ab
	goto p
Q:
	ab = 0
	goto T
q:
	m.StepsLeft = b - 1
	a9 = Fn7528(m, d, f)
	a = m.M
	b = m.StepsLeft
	ac = 1
	ba = m.G1
	if ba == ac {
		r = d
		s = f
		t = c
		u = ac
		goto a
	}
	goto r
s:
	ad = d + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bc&32 != 0 {
		goto U
	}
	ae = ad
V:
	if f == 0 {
		goto f
	}
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, ae, c, f)
f:
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	q = be
	goto t
U:
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bd
	goto V
u:
	m.StepsLeft = b - 1
	bg = Fn3597(m, d, q)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		r = d
		s = q
		t = c
		u = 2
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return d
y:
	bk = *(*int32)(unsafe.Add(a, _consts[18]))
	H = bk
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16976913, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		r = H
		s = af
		t = c
		u = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4607(m *base.Module, l0 int32) {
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
	T = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	c = t
	k = base.B2i32(T != 1)
	goto i
j:
	if k != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if base.B2i32(V != 0) == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+608)))
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if Z&8 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[31]))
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
	w = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ae = Fn8105(m, 2559, i)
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
	Fn4497(m, e)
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
	Fn4558(m, e, h)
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
func Fn4608(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, i, G, H, I, J, e, u, v, j, K int32
	var L, N, O, P, Q, R, k, S, T, w, U, V, o, c, d, W int32
	var X, Y, p, x, Z, q, y, aa, l, ab, z, ac, ad, r, ae, f int32
	var af, A, ag, ah, ai, g, aj, s, t, ak, al, am, an, ao, ap, n int32
	var aq, ar, as int32
	h = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	e = l0
	u = h
	v = h
	j = 107008
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	k = h
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	o = h
	c = u
	d = v
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	y = o
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	l = e
m:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(k == z) != 0 {
		goto n
	}
	r = l
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	f = r
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	g = c
a:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = G
	u = J
	v = I
	j = H
	goto e
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = t
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
	m.StepsLeft = b
	return 0
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = R
	goto g
h:
	T = m.G0
	w = T - 16
	m.G0 = w
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, uint32(U+608)))
	o = V
	c = 1
	d = w
	goto i
j:
	if o != 0 {
		g = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if X&8 != 0 {
		g = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	if base.B2i32(Y != 0) == 0 {
		g = c
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	if x == p {
		q = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+168)))
	if Z != 0 {
		q = p
		goto c
	}
	q = 1
c:
	y = q
	goto k
l:
	if y != 0 {
		f = e
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	l = d + 8
	goto m
n:
	m.StepsLeft = b - 1
	ac = Fn8105(m, 2559, l)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		s = l
		t = 0
		goto b
	}
	r = ac
	goto o
p:
	g = base.B2i32(r != 0)
	goto a
r:
	m.StepsLeft = b - 1
	Fn4497(m, f)
	a = m.M
	b = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		s = f
		t = A
		goto b
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4558(m, f, j)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		s = f
		t = 2
		goto b
	}
	goto u
v:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
}
func Fn4830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, R, S, T, U, V, c, W, X, Y, Z, aa, ab, e, p, q int32
	var r, B, s, ac, ad, ae, af, ag, ah, ai, j, aj, ak, C, f, al int32
	var D, E, am, an, ao, ap, aq, F, ar, as, k, G, at, au, av, aw int32
	var ax, ay, az, H, aA, aB, t, aC, I, aD, aE, J, aF, aG, aH, aI int32
	var aJ, aK, aL, K, aM, aN, aO, L, aP, g, aQ, aR, u, N, l, h int32
	var O, aS, aT, n, aU, v, aV, aW, o, aX, aY, aZ, P, a0, Q, a1 int32
	var w, x, y, z, A, a2, a3, a4, a5, a6, a7, d, a8, a9, ba int32
	i = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	p = l1
	q = l2
	r = i
	B = i
	s = i
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	j = i
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	f = B
h:
	al = m.G1
	D = 0
	if base.B2i32(al == D)|base.B2i32(j == D) != 0 {
		goto i
	}
	g = s
j:
	aQ = m.G1
	aR = m.G1
	if aR != 0 {
		goto k
	}
	u = base.B2i32(e <= 0)
l:
	if u != 0 {
		goto m
	}
	N = 1
n:
	if N != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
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
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = W
	p = ab
	q = X
	r = Y
	B = Z
	s = aa
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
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
	j = ai
	goto f
g:
	ak = m.G0
	C = ak - 16
	m.G0 = C
	f = C
	goto h
i:
	E = 0
	am = m.G1
	if am == 2 {
		goto r
	}
	k = e
	G = E
s:
	at = m.G1
	if at == 2 {
		goto t
	}
	H = E
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	t = G
w:
	aC = m.G1
	I = 0
	if base.B2i32(aC == I)|base.B2i32(H == I) != 0 {
		goto x
	}
	J = k
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		w = e
		x = p
		y = r
		z = s
		A = 0
		goto a
	}
	g = L
	goto j
r:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = ar
	G = as
	goto s
A:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = t
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 8
	L = 0
	goto b
t:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = az
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, _consts[16]))
	t = aB
	goto w
x:
	m.StepsLeft = b - 1
	aD = Fn3063(m, t, k)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto A
	}
	J = aD
	goto y
z:
	L = J
	goto b
k:
	u = r
	goto l
m:
	N = aQ
	goto n
o:
	l = e
	h = p
	O = u
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto C
	}
	n = O
D:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	o = n
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	P = o
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
J:
	goto p
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	n = f + 12
	goto D
E:
	v = 1
	m.StepsLeft = b - 1
	aV = Fn4763(m, v, n, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == v {
		w = l
		x = h
		y = n
		z = g
		A = v
		goto a
	}
	o = aV
	goto F
G:
	m.StepsLeft = b - 1
	aY = Fn3077(m, g, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		w = l
		x = h
		y = o
		z = g
		A = 2
		goto a
	}
	P = aY
	goto H
I:
	Q = l - 1
	if Q != 0 {
		l = Q
		h = h + 4
		O = P
		goto B
	}
	goto J
q:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = Fn8777(m, i)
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
	Fn7564(m, d)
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
	Fn4467(m, d, e)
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
	Fn4103(m, d)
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
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, K, L, N, O, P, d, Q, R, S, T, U, V, n, g, h int32
	var i, v, w, W, X, Y, Z, aa, ab, ac, o, ad, ae, p, c, q int32
	var af, x, ag, ah, ai, aj, ak, y, al, am, j, r, an, ao, ap, aq int32
	var ar, as, at, au, z, av, aw, A, ax, ay, az, aA, aB, aC, aD, B int32
	var aE, aF, aG, C, aH, D, aI, E, F, s, k, t, aJ, u, aK, aL int32
	var f, aM, G, H, I, J, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	var aW, aX, aY int64
	l = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	n = l0
	g = l1
	h = l2
	i = l3
	v = l
	w = l
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	o = l
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	c = v
	q = w
h:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(o == x) != 0 {
		goto i
	}
	D = h
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	s = g
	k = D
	t = i
l:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(o == 1) != 0 {
		goto m
	}
	f = k
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 24
	P = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = Q
	g = V
	h = R
	i = S
	v = T
	w = U
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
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
	p = ae - 32
	m.G0 = p
	c = p
	q = p + 4
	goto h
i:
	ag = m.G1
	if ag == 2 {
		goto p
	}
	j = q
	r = h
q:
	an = m.G1
	ao = m.G1
	if ao == 2 {
		goto r
	}
	z = 0
s:
	if base.B2i32(an == 0)|base.B2i32(z == 0) != 0 {
		goto t
	}
	A = j
u:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		G = g
		H = h
		I = i
		J = 0
		goto a
	}
	D = C
	goto j
p:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j = al
	r = am
	goto q
w:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
	C = 0
	goto b
r:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	z = au
	goto s
t:
	m.StepsLeft = b - 1
	av = Fn7450(m, j, 18082736, r)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto w
	}
	A = av
	goto u
v:
	C = A
	goto b
k:
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	if i != 0 {
		goto x
	}
	F = 53274
y:
	s = g & -1610612737
	k = E
	t = F
	goto l
x:
	F = 53530
	goto y
m:
	u = 1
	m.StepsLeft = b - 1
	aK = Fn4459(m, k, n, t, s, u, 36)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == u {
		G = s
		H = k
		I = t
		J = u
		goto a
	}
	f = aK
	goto n
o:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f+28))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f+20))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f+12))) = aY
	m.G0 = c + 32
	m.StepsLeft = b
	return f
}
func Fn5015(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8228(m, e, t, K)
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
	Fn4467(m, d, c)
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
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	v = aX
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16848498, 0)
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
func Fn5028(m *base.Module, l0 int32) int32 {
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
	W = Fn5027(m, d)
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
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, i, u, j, aq int32
	var ar, aV, aW, aX, aY, aZ, a0, a1, v, a2, as, k, N, a3, at, a4 int32
	var au, O, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, f, w, g int32
	var P, x, bf, bg, bh, bi, bj, bk, bl, n, bm, av, bn, bo, Q, bp int32
	var y, bq, br, aw, c, z, bs, bt, bu, bv, A, B, bw, bx, ax, by int32
	var R, bz, o, C, D, bA, bB, bC, p, bD, S, T, U, V, bE, bF int32
	var bG, E, F, G, H, I, bH, bI, bJ, bK, bL, bM, q, bN, bO, bP int32
	var W, bQ, X, bR, r, bS, bT, s, bU, ay, bV, bW, az, bX, Y, bY int32
	var Z, bZ, b0, aA, aa, aB, b1, b2, ab, b3, J, b4, b5, b6, b7, b8 int32
	var d, b9, ca, cb, cc, cd, ce, cf, cg, ac, ad, ae, af, ag, aC, aD int32
	var aE, ch, ci, cj, ck, cl, cm, cn, aF, co, cp, ah, ai, cq, cr, aG int32
	var K, aj, ak, al, cs, aH, ct, cu, aI, cv, cw, cx, cy, cz, cA, cB int32
	var e, cC, cD, cE, aJ, cF, aK, cG, am, an, ao, ap, cH, cI, cJ, cK int32
	var cL, cM, t, cN, cO, cP int32
	L = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	i = l0
	u = l1
	j = l2
	aq = L
	ar = L
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	v = L
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	k = aq
	N = ar
l:
	a3 = m.G1
	at = 0
	if k&base.B2i32(a3 == at) == at {
		goto m
	}
	r = i
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	s = j
p:
	bU = m.G1
	if s != 0 {
		goto q
	}
	ay = 1
r:
	if ay != 0 {
		goto s
	}
	Z = s
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	ab = k
v:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(v == 2) != 0 {
		goto w
	}
	aK = r
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aQ
	u = aU
	j = aR
	aq = aS
	ar = aT
	goto h
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ap
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = N
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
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
	v = a1
	goto j
k:
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	k = base.B2i32(as != j)
	N = as
	goto l
m:
	a4 = m.G1
	au = 0
	if base.B2i32(a4 == au)|base.B2i32(v == au) != 0 {
		goto z
	}
	X = i
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	r = X
	goto n
z:
	O = 0
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	f = i
	w = u
	g = j
	P = O
	x = O
D:
	bf = m.G1
	if bf == 2 {
		goto E
	}
	n = O
F:
	bm = m.G1
	av = 0
	if base.B2i32(bm == av)|base.B2i32(n == av) != 0 {
		goto G
	}
	Q = P
H:
	bp = m.G1
	if bp != 0 {
		goto I
	}
	y = base.B2i32(Q == 0)
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	c = y
	z = x
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	A = g
	B = z
N:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
	R = f
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	o = R
	C = A
	D = B
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 2) != 0 {
		goto S
	}
	p = C
T:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	S = o
	T = p
	U = c
	V = D
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
W:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		am = i
		an = j
		ao = k
		ap = 0
		goto b
	}
	X = W
	goto A
C:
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
	f = ba
	w = be
	g = bb
	P = bc
	x = bd
	goto D
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = I
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	W = 0
	goto c
E:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	n = bl
	goto F
G:
	m.StepsLeft = b - 1
	bn = Fn5093(m, g)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		E = f
		F = g
		G = P
		H = x
		I = 0
		goto a
	}
	Q = bn
	goto H
I:
	y = Q
	goto J
K:
	if y != 0 {
		S = f
		T = g
		U = y
		V = x
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aw = *(*int32)(unsafe.Add(a, uint32(br+4)))
	c = aw
	z = base.B2i32(aw == 0)
	goto L
M:
	if z != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&31 == 11 {
		o = f
		C = g
		D = z
		goto R
	}
e:
	m.StepsLeft = b - 1
	bu = Fn4151(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bv = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	A = bu
	B = base.B2i32(bv != 0)
	goto N
O:
	m.StepsLeft = b - 1
	bx = Fn8772(m, c, A, f, w, B)
	a = m.M
	b = m.StepsLeft
	ax = 1
	by = m.G1
	if by == ax {
		E = f
		F = A
		G = c
		H = B
		I = ax
		goto a
	}
	R = bx
	goto P
Q:
	W = R
	goto c
S:
	m.StepsLeft = b - 1
	bB = Fn5094(m, o, w, C)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		E = o
		F = C
		G = c
		H = D
		I = 2
		goto a
	}
	p = bB
	goto T
U:
	if p == 2 {
		S = o
		T = p
		U = c
		V = D
		goto d
	}
	W = p
	goto c
V:
	m.StepsLeft = b - 1
	Fn5008(m)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		E = S
		F = T
		G = U
		H = V
		I = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return X
o:
	bT = *(*int32)(unsafe.Add(a, _consts[35]))
	s = bT
	goto p
q:
	ay = bU
	goto r
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(v == 1) != 0 {
		goto Y
	}
	Y = s
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
ab:
	Z = Y
	goto t
Y:
	m.StepsLeft = b - 1
	bW = Fn7939(m, 16876400, 8)
	a = m.M
	b = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		am = r
		an = s
		ao = k
		ap = az
		goto b
	}
	Y = bW
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[35])) = Y
	goto ab
u:
	b0 = m.G0
	aA = 16
	aa = b0 - aA
	m.G0 = aa
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
	b1 = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	b2 = Fn8587(m, b1)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aA
	ab = base.B2i32(b2 != 0)
	goto v
w:
	J = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	ac = N
	ad = Z
	ae = r
	af = u
	ag = ab
	aC = J
	aD = J
	aE = J
ad:
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	aF = J
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	K = ag
	aj = aC
	ak = aD
	al = aE
ah:
	cs = m.G1
	aH = 0
	if base.B2i32(cs == aH)|base.B2i32(aF == aH) != 0 {
		goto ai
	}
	aI = K
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cF = m.G1
	if cF == 1 {
		am = r
		an = Z
		ao = ab
		ap = 2
		goto b
	}
	aK = aJ
	goto x
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 32
	b8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = b9
	ad = ca
	ae = cb
	af = cc
	ag = cd
	aC = cg
	aD = ce
	aE = cf
	goto ad
al:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aj
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 32
	aJ = 0
	goto f
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aF = cn
	goto af
ag:
	cp = m.G0
	ah = cp - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	cq = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	if ag != 0 {
		goto am
	}
	aG = 1
an:
	K = aG
	aj = cr
	ak = ah
	al = ai
	goto ah
am:
	aG = 4
	goto an
ai:
	m.StepsLeft = b - 1
	ct = Fn8768(m, al, ac, ad, ae, af, K, aj)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto al
	}
	aI = ct
	goto aj
ak:
	m.G0 = ak + 16
	aJ = aI
	goto f
y:
	m.StepsLeft = b
	return aK
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ae, af, ag, ah, ai, e, aj, ak, al, am, an, f, l, g, L int32
	var N, ao, ap, aq, ar, as, at, au, n, av, O, h, r, aw, P, ax int32
	var Q, ay, az, s, aA, i, aB, aC, j, aD, R, aE, aF, S, aG, t int32
	var aH, u, aI, aJ, T, v, U, aK, aL, w, aM, o, aN, aO, aP, aQ int32
	var aR, c, aS, aT, aU, aV, aW, aX, aY, aZ, x, y, z, A, B, V int32
	var W, X, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8, C, D, a9, ba int32
	var Z, p, E, F, G, bb, aa, bc, bd, ab, be, bf, bg, bh, bi, bj int32
	var bk, d, bl, bm, bn, ac, bo, ad, bp, H, I, J, K, bq, br, bs int32
	var bt, bu, bv, k, bw, bx, by int32
	q = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	f = l0
	l = l1
	g = l2
	L = q
	N = q
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	n = q
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	h = L
	r = N
h:
	aw = m.G1
	P = 0
	if h&base.B2i32(aw == P) == P {
		goto i
	}
	i = f
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	j = g
l:
	aD = m.G1
	if j != 0 {
		goto m
	}
	R = 1
n:
	if R != 0 {
		goto o
	}
	u = j
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	w = h
r:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 2) != 0 {
		goto s
	}
	ad = i
t:
	bp = m.G1
	if bp == 0 {
		goto u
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
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aj
	l = an
	g = ak
	L = al
	N = am
	goto d
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = K
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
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
	n = au
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	h = base.B2i32(O != g)
	r = O
	goto h
i:
	ax = m.G1
	Q = 0
	if base.B2i32(ax == Q)|base.B2i32(n == Q) != 0 {
		goto v
	}
	s = f
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	i = s
	goto j
v:
	m.StepsLeft = b - 1
	ay = Fn5204(m, f, l, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		H = f
		I = g
		J = h
		K = 0
		goto a
	}
	s = ay
	goto w
x:
	m.StepsLeft = b
	return s
k:
	aC = *(*int32)(unsafe.Add(a, _consts[36]))
	j = aC
	goto l
m:
	R = aD
	goto n
o:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	t = j
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
B:
	u = t
	goto p
y:
	m.StepsLeft = b - 1
	aF = Fn7939(m, 16809076, 9)
	a = m.M
	b = m.StepsLeft
	S = 1
	aG = m.G1
	if aG == S {
		H = i
		I = j
		J = h
		K = S
		goto a
	}
	t = aF
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[36])) = t
	goto B
q:
	aJ = m.G0
	T = 16
	v = aJ - T
	m.G0 = v
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	aK = *(*int32)(unsafe.Add(a, uint32(U+8)))
	m.StepsLeft = b - 1
	aL = Fn8587(m, aK)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + T
	w = base.B2i32(aL != 0)
	goto r
s:
	o = 0
	aN = m.G1
	if aN == 2 {
		goto C
	}
	x = r
	y = u
	z = i
	A = l
	B = w
	V = o
	W = o
	X = o
D:
	a0 = m.G1
	if a0 == 2 {
		goto E
	}
	Y = o
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	p = B
	E = V
	F = W
	G = X
H:
	bb = m.G1
	aa = 0
	if base.B2i32(bb == aa)|base.B2i32(Y == aa) != 0 {
		goto I
	}
	ab = p
J:
	be = m.G1
	if be == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		H = i
		I = u
		J = w
		K = 2
		goto a
	}
	ad = ac
	goto t
C:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = aS
	y = aT
	z = aU
	A = aV
	B = aW
	V = aZ
	W = aX
	X = aY
	goto D
L:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 32
	ac = 0
	goto b
E:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Y = a6
	goto F
G:
	a8 = m.G0
	C = a8 - 16
	m.G0 = C
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	a9 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if B != 0 {
		goto M
	}
	Z = 1
N:
	p = Z
	E = ba
	F = C
	G = D
	goto H
M:
	Z = 4
	goto N
I:
	m.StepsLeft = b - 1
	bc = Fn8768(m, G, x, y, z, A, p, E)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto L
	}
	ab = bc
	goto J
K:
	m.G0 = F + 16
	ac = ab
	goto b
u:
	m.StepsLeft = b
	return ad
}
func Fn5127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, a7, a8, a9, ba, bb, i, bc, bd, be, bf, bg, j, s, K, ap int32
	var aq, bh, bi, bj, bk, bl, bm, bn, t, bo, bp, u, k, l, bq, ar int32
	var L, br, bs, bt, bu, bv, N, bw, bx, by, d, v, as, bz, bA, bB int32
	var bC, bD, bE, bF, O, bG, bH, at, f, au, bI, bJ, bK, w, bL, av int32
	var aw, bM, ax, bN, x, bO, bP, bQ, P, bR, ay, bS, bT, az, aA, bU int32
	var bV, bW, bX, bY, bZ, Q, b0, b1, b2, b3, b4, aB, aC, R, y, z int32
	var b5, b6, A, b7, B, b8, b9, ca, cb, cc, n, cd, ce, cf, cg, ch int32
	var g, c, aD, aE, C, ci, cj, ck, cl, cm, cn, co, D, cp, S, o int32
	var cq, E, cr, aF, aG, aH, T, U, cs, aI, ct, cu, F, cv, cw, cx int32
	var aJ, cy, V, cz, h, aK, cA, aL, aM, W, aN, cB, G, X, Y, cC int32
	var cD, cE, aO, cF, aP, cG, cH, Z, aQ, cI, cJ, aa, cK, aR, aS, p int32
	var cL, ab, ac, ad, ae, af, cM, cN, cO, cP, cQ, cR, q, cS, cT, cU int32
	var H, aT, cV, ag, cW, cX, cY, I, cZ, ah, c0, c1, c2, c3, c4, aU int32
	var c5, c6, e, aV, c7, c8, c9, da, db, dc, dd, aW, de, aX, df, aY int32
	var ai, dg, aj, dh, di, aZ, dj, a0, a1, dk, dl, a2, a3, dm, dn, do int32
	var dp, dq, dr, ds, a4, dt, du, dv, a5, dw, a6, ak, dx, al, am, an int32
	var ao, dy, dz, dA, dB, dC, dD, r, dE, dF, dG int32
	J = 0
	a7 = m.G1
	if a7 == 2 {
		goto m
	}
	j = l0
	s = l1
	K = l2
	ap = J
	aq = J
n:
	bh = m.G1
	if bh == 2 {
		goto o
	}
	t = J
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	k = ap
	l = aq
r:
	bq = m.G1
	ar = 0
	if base.B2i32(bq == ar)|base.B2i32(t == ar) != 0 {
		goto s
	}
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	R = j
	y = s
	z = l
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	A = R
x:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
	ag = A
z:
	cW = m.G1
	if cW == 0 {
		goto A
	}
	I = ag
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(t == 2) != 0 {
		goto C
	}
	a6 = I
D:
	ak = a6
g:
	dx = m.G1
	if dx == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
m:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bc
	s = bg
	K = bd
	ap = be
	aq = bf
	goto n
c:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = ao
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = an
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	m.StepsLeft = b
	return
o:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = bn
	goto p
q:
	bp = m.G0
	u = bp - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	k = u
	l = u + 12
	goto r
s:
	L = 0
	br = m.G1
	if br == 2 {
		goto G
	}
	d = j
	v = s
	as = L
H:
	bz = m.G1
	if bz == 2 {
		goto I
	}
	O = L
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	f = as
	au = L
L:
	bI = m.G1
	if bI == 0 {
		goto M
	}
	w = d
N:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(O == av) != 0 {
		goto O
	}
P:
	ax = w
Q:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	x = ax
d:
	bO = m.G1
	if bO == 0 {
		goto S
	}
	P = x
T:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(O == 1) != 0 {
		goto U
	}
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
h:
	b3 = m.G1
	if b3 == 1 {
		al = j
		am = s
		an = l
		ao = 0
		goto c
	}
	goto t
G:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d = bw
	v = bx
	as = by
	goto H
i:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = f
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	goto h
I:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	O = bF
	goto J
K:
	bH = m.G0
	at = bH - 32
	m.G0 = at
	f = at
	au = base.B2i32(d != 2)
	goto L
M:
	if au == 0 {
		goto X
	}
	if d == 0 {
		x = d
		goto d
	}
	if d&3 != 0 {
		x = d
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 != 5 {
		x = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	m.StepsLeft = b - 1
	bK = Fn7930(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bK
	w = f + 16
	goto N
X:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	ax = d
	goto Q
O:
	aw = 0
	m.StepsLeft = b - 1
	Fn4008(m, 16980601, aw, w)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		az = w
		aA = aw
		goto i
	}
	goto P
R:
	m.G0 = f + 32
	goto h
S:
	bP = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bQ = Fn7930(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	P = bP
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, P, 16860743, f)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bS = m.G1
	if bS == ay {
		az = P
		aA = ay
		goto i
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = 2
	R = aC
	y = aB
	z = base.B2i32(aB == aC)
	goto v
w:
	if z != 0 {
		ak = R
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[37]))
	A = b6
	goto x
y:
	B = 0
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	g = y
	c = A
	aD = B
	aE = B
	C = B
Z:
	ci = m.G1
	if ci == 2 {
		goto aa
	}
	D = B
ab:
	cp = m.G1
	if cp == 0 {
		goto ac
	}
	S = aD
	o = aE
ad:
	cq = m.G1
	if cq == 0 {
		goto ae
	}
	E = S
af:
	cr = m.G1
	if cr == 0 {
		goto ag
	}
	U = E
ah:
	cs = m.G1
	aI = 0
	if base.B2i32(cs == aI)|base.B2i32(D == aI) != 0 {
		goto ai
	}
	F = U
aj:
	cv = m.G1
	if cv|F == 0 {
		goto ak
	}
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(D == 1) != 0 {
		goto al
	}
	V = g
am:
	cz = m.G1
	if cz == 0 {
		goto an
	}
	h = V
	aK = F
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	G = aK
	X = o
	Y = C
aq:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(D == 2) != 0 {
		goto ar
	}
	aO = X
as:
	cF = m.G1
	if cF == 0 {
		goto at
	}
	aS = G
au:
	p = aS
a:
	cL = m.G1
	if cL == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = 1
	cV = m.G1
	if cV == aT {
		al = A
		am = y
		an = z
		ao = aT
		goto c
	}
	ag = H
	goto z
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = cd
	c = ch
	aD = ce
	aE = cf
	C = cg
	goto Z
e:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = af
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	H = 0
	goto b
aa:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	D = co
	goto ab
ac:
	S = 6
	o = base.B2i32(g == c)
	goto ad
ae:
	if o != 0 {
		p = S
		goto a
	}
	E = base.B2i32(c == 0)
	goto af
ag:
	if E != 0 {
		T = E
		goto j
	}
	aF = c & 3
	if aF != 0 {
		T = aF
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(aG&31 == 5)
	if aG&31 == 5 {
		h = g
		aK = aH
		goto ao
	}
	T = aH
j:
	U = T
	goto ah
ai:
	m.StepsLeft = b - 1
	ct = Fn8734(m, c, 3377)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ab = g
		ac = U
		ad = o
		ae = C
		af = 0
		goto e
	}
	F = ct
	goto aj
ak:
	H = 0
	goto b
al:
	m.StepsLeft = b - 1
	cx = Fn3123(m, c, g)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cy = m.G1
	if cy == aJ {
		ab = g
		ac = F
		ad = o
		ae = C
		af = aJ
		goto e
	}
	V = cx
	goto am
an:
	H = V
	goto b
ap:
	aL = 0
	aM = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c+aM)))
	cB = base.B2i32(W != aN)
	if W != aN {
		p = aL
		goto a
	}
	G = aL
	X = cB
	Y = W
	goto aq
ar:
	m.StepsLeft = b - 1
	cD = Fn7639(m, h, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ab = h
		ac = G
		ad = X
		ae = Y
		af = 2
		goto e
	}
	aO = cD
	goto as
at:
	if aO == 0 {
		p = G
		goto a
	}
	aP = h + 16
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cG&32 != 0 {
		goto aw
	}
	Z = aP
ax:
	aQ = c + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto ay
	}
	aa = aQ
az:
	if aa == Z {
		p = 6
		goto a
	}
	m.StepsLeft = b - 1
	cK = Fn9657(m, Z, aa, Y)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto aA
	}
	aR = 6
aB:
	aS = aR
	goto au
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(aP)))
	Z = cH
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aa = cJ
	goto az
aA:
	aR = 0
	goto aB
av:
	H = p
	goto b
A:
	if ag == 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(k)+12))
		I = cY
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, _consts[37]))
	ak = cX
	goto g
C:
	ah = 0
	c0 = m.G1
	if c0 == 2 {
		goto aC
	}
	e = I
	aV = ah
aD:
	c7 = m.G1
	if c7 == 2 {
		goto aE
	}
	aW = ah
aF:
	de = m.G1
	if de == 0 {
		goto aG
	}
	aY = ah
	ai = aV
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
aJ:
	dj = m.G1
	a0 = 0
	if base.B2i32(dj == a0)|base.B2i32(aW == a0) != 0 {
		goto aK
	}
	a2 = e
aL:
	a3 = a2
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dw = m.G1
	if dw == 1 {
		al = I
		am = y
		an = z
		ao = 2
		goto c
	}
	a6 = a5
	goto D
aC:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	e = c5
	aV = c6
	goto aD
aO:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = e
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ai
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	a5 = 0
	goto k
aE:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = dd
	goto aF
aG:
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	df = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aY = base.B2i32(aX != df)
	ai = aX
	goto aH
aI:
	if aY != 0 {
		goto l
	}
	if e == 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj&31 != 26 {
		goto f
	}
	if aj&127002 != 53274 {
		aZ = aj
		goto aP
	}
f:
	dh = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if dh&67633150 != 0 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = di
aP:
	if aZ&2048 != 0 {
		a3 = e
		goto aM
	}
l:
	goto aJ
aK:
	a1 = 1
	m.StepsLeft = b - 1
	dk = Fn7532(m, ai, e, a1)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == a1 {
		goto aO
	}
	a2 = dk
	goto aL
aN:
	a5 = a3
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	m.G0 = k + 16
	goto F
}
func Fn5209(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, am, an, ao, ap, aq, u, ar, as, at, f, v, w, au, av, aw int32
	var ax, ay, az, aA, h, aB, Q, aC, aD, x, aE, aF, R, e, j, aG int32
	var aH, aI, y, S, aJ, T, aK, aL, U, aM, V, z, W, aN, aO, k int32
	var l, aP, g, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, A, B, C, D, E, X, Y, Z, a3, a4, a5, a6, a7, a8, a9 int32
	var aa, ba, bb, F, G, bc, bd, ab, n, H, I, J, be, ac, bf, bg int32
	var ad, bh, bi, bj, bk, bl, bm, bn, d, bo, bp, bq, ae, af, br, K int32
	var bs, o, L, bt, bu, bv, i, bw, bx, ag, by, bz, bA, bB, bC, bD int32
	var bE, ah, bF, bG, bH, bI, bJ, bK, bL, ai, bM, bN, N, bO, aj, ak int32
	var bP, bQ, bR, bS, bT, bU, bV, al, bW, bX, bY, bZ, b0, b1, b2, O int32
	var b3, p, q, r, s, b4, b5, b6, b7, b8, b9, P, ca, cb, cc int32
	t = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	f = l0
	v = t
	w = t
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	h = t
h:
	aB = m.G1
	Q = 0
	if base.B2i32(aB == Q)|base.B2i32(h == Q) != 0 {
		goto i
	}
	x = v
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	e = x
	j = w
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	k = f
	l = j
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	K = k
p:
	bs = m.G1
	if bs == 0 {
		O = K
		goto b
	}
	o = K
	L = l
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
	i = o
s:
	bw = m.G1
	if base.B2i32(bw == 0)&base.B2i32(i != 2) != 0 {
		O = i
		goto b
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 3) != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	O = i
b:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(u)+8))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = ar
	v = at
	w = as
	goto f
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = s
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = r
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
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
	h = aA
	goto h
i:
	m.StepsLeft = b - 1
	aC = Fn5093(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = f
		q = v
		r = w
		s = 0
		goto a
	}
	x = aC
	goto j
k:
	if x != 0 {
		aF = *(*int32)(unsafe.Add(a, uint32(f+20)))
		R = *(*int32)(unsafe.Add(a, uint32(aF+4)))
		e = R
		j = base.B2i32(R == 0)
		goto l
	}
	m.StepsLeft = b
	return 2
m:
	if j != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&31 == 11 {
		o = f
		L = j
		goto q
	}
c:
	aI = m.G0
	y = aI - 16
	m.G0 = y
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	aJ = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	T = Fn8605(m, aJ)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		goto x
	}
	U = 0
y:
	m.G0 = y + 16
	aM = m.G0
	V = 16
	z = aM - V
	m.G0 = z
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = W
	aN = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	aO = Fn8587(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + V
	k = U
	l = base.B2i32(aO != 0)
	goto n
x:
	aK = *(*int32)(unsafe.Add(a, uint32(T+8)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+32)))
	U = aL
	goto y
o:
	g = 0
	aQ = m.G1
	if aQ == 2 {
		goto z
	}
	A = e
	B = k
	C = g
	D = g
	E = l
	X = g
	Y = g
	Z = g
A:
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	aa = g
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
	n = E
	H = X
	I = Y
	J = Z
E:
	be = m.G1
	ac = 0
	if base.B2i32(be == ac)|base.B2i32(aa == ac) != 0 {
		goto F
	}
	ad = n
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = 1
	br = m.G1
	if br == af {
		p = k
		q = e
		r = l
		s = af
		goto a
	}
	K = ae
	goto p
z:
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
	A = aV
	B = aW
	C = aX
	D = aY
	E = aZ
	X = a2
	Y = a0
	Z = a1
	goto A
I:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
	ae = 0
	goto d
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = a9
	goto C
D:
	bb = m.G0
	F = bb - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	bc = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	if E != 0 {
		goto J
	}
	ab = 0
K:
	n = ab
	H = bd
	I = F
	J = G
	goto E
J:
	ab = 3
	goto K
F:
	m.StepsLeft = b - 1
	bf = Fn8768(m, J, A, B, C, D, n, H)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto I
	}
	ad = bf
	goto G
H:
	m.G0 = I + 16
	ae = ad
	goto d
r:
	m.StepsLeft = b - 1
	bu = Fn5207(m, o)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		p = o
		q = e
		r = L
		s = 2
		goto a
	}
	i = bu
	goto s
t:
	ag = 0
	by = m.G1
	if by == 2 {
		goto L
	}
	ah = ag
M:
	bF = m.G1
	if bF == 2 {
		goto N
	}
	ai = ag
O:
	bM = m.G1
	if bM == 0 {
		goto P
	}
	N = ah
Q:
	bO = m.G1
	aj = 0
	if base.B2i32(bO == aj)|base.B2i32(ai == aj) != 0 {
		goto R
	}
S:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
U:
	b1 = m.G1
	if b1 == 1 {
		p = i
		q = e
		r = L
		s = 3
		goto a
	}
	goto u
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ah = bE
	goto M
V:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ak
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + al
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = N
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + al
	goto U
N:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ai = bL
	goto O
P:
	bN = *(*int32)(unsafe.Add(a, _consts[39]))
	N = bN
	goto Q
R:
	ak = 0
	m.StepsLeft = b - 1
	Fn3993(m, N, 16902570, ak)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return O
}
func Fn5237(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, J, K, L, N, O, g, P, Q, R, S, c, z, A, h, T int32
	var U, V, W, X, Y, Z, i, aa, ab, B, ac, e, d, ad, C, ae int32
	var D, af, ag, q, ah, j, ai, r, aj, ak, al, am, an, k, ao, ap int32
	var aq, ar, l, s, t, u, as, at, au, av, aw, ax, ay, az, E, F int32
	var aA, aB, G, aC, aD, aE, aF, aG, aH, aI, n, aJ, aK, aL, H, I int32
	var aM, o, aN, v, aO, aP, aQ, aR, aS, aT, w, x, y, aU, aV, aW int32
	var aX, aY, aZ, p, a0, a1, a2 int32
	_ = aR
	f = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	z = f
	A = f
	h = f
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	i = f
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	e = z
	d = A
i:
	ad = m.G1
	if e != 0 {
		goto j
	}
	C = 1
k:
	if C != 0 {
		goto l
	}
	j = e
m:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	o = j
o:
	aN = m.G1
	if aN != 0 {
		goto p
	}
	v = base.B2i32(10 < uint32(o))
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
s:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
a:
	aT = m.G1
	if aT == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = P
	z = S
	A = Q
	h = R
	goto e
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	i = Z
	goto g
h:
	ab = m.G0
	B = ab - 16
	m.G0 = B
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	e = ac
	d = B
	goto i
j:
	C = ad
	goto k
l:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(i == D) != 0 {
		goto v
	}
	q = e
w:
	ah = m.G1
	if ah == 0 {
		goto x
	}
y:
	j = q
	goto m
v:
	m.StepsLeft = b - 1
	af = Fn7939(m, 16940177, 7)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		w = e
		x = h
		y = 0
		goto b
	}
	q = af
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[40])) = q
	goto y
n:
	r = 0
	aj = m.G1
	if aj == 2 {
		goto z
	}
	l = c
	s = j
	t = r
	u = r
A:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto B
	}
	E = r
C:
	if base.B2i32(as == 0)|base.B2i32(E == 0) != 0 {
		goto D
	}
	G = l
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = 1
	aM = m.G1
	if aM == I {
		w = j
		x = h
		y = I
		goto b
	}
	o = H
	goto o
z:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = ao
	s = ap
	t = aq
	u = ar
	goto A
G:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	H = 0
	goto c
B:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = az
	goto C
D:
	F = 0
	m.StepsLeft = b - 1
	aA = Fn8637(m, l, s, t, u, 10, F)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto G
	}
	G = aA
	goto E
F:
	H = G
	goto c
p:
	v = h
	goto q
r:
	if v != 0 {
		goto a
	}
	if int32(1)<<(uint(o)%32)&1029 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	aP = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	goto s
t:
	m.StepsLeft = b - 1
	aR = Fn4146(m, 2831, c, 2832, c, d)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		w = o
		x = v
		y = 2
		goto b
	}
	goto a
u:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn5339(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aG, aH, aI, aJ, aK, B, aL, aM, aN, g, V, W, aO, aP, aQ int32
	var aR, aS, aT, aU, i, aV, aW, aX, aY, j, k, l, aZ, X, Y, a0 int32
	var a1, a2, a3, a4, n, a5, a6, a7, a8, C, D, E, Z, a9, ba, bb int32
	var bc, bd, be, bf, aa, bg, bh, d, F, o, p, bi, ab, ac, bj, bk int32
	var q, bl, ad, bm, ae, bn, bo, bp, bq, br, bs, r, bt, bu, bv, af int32
	var bw, s, bx, t, u, by, G, ag, ah, ai, aj, H, v, bz, I, bA int32
	var bB, bC, bD, bE, J, bF, bG, bH, h, ak, al, bI, bJ, bK, bL, bM int32
	var bN, bO, am, bP, an, bQ, w, x, bR, ao, K, bS, bT, c, bU, L int32
	var ap, bV, aq, ar, bW, bX, bY, bZ, b0, b1, N, b2, b3, b4, as, at int32
	var b5, O, b6, e, au, b7, av, b8, aw, b9, ca, cb, cc, cd, ax, ce int32
	var cf, y, ay, cg, ch, ci, cj, ck, cl, cm, az, cn, co, z, cp, aA int32
	var P, cq, cr, f, cs, aB, ct, aC, cu, cv, cw, cx, cy, cz, aD, cA int32
	var cB, cC, aE, cD, aF, cE, Q, R, S, T, cF, cG, cH, cI, cJ, cK int32
	var U, cL, cM, cN int32
	A = 0
	aG = m.G1
	if aG == 2 {
		goto e
	}
	g = l0
	V = A
	W = A
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	i = A
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	j = g
	k = V
	l = W
j:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(i == X) != 0 {
		goto k
	}
	s = j
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	t = k
	u = l
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	H = s
	v = t
p:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	O = H
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	e = O
	au = v
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)&base.B2i32(uint32(e) <= 1073741823) != 0 {
		goto u
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	aF = e
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = aL
	V = aN
	W = aM
	goto f
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto h
i:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	j = aY
	k = aW
	l = aX
	goto j
k:
	Y = 0
	a0 = m.G1
	if a0 == 2 {
		goto y
	}
	C = k
	D = l
	E = j
	Z = Y
z:
	a9 = m.G1
	if a9 == 2 {
		goto A
	}
	aa = Y
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	F = D
	o = E
	p = Z
D:
	bi = m.G1
	ab = 0
	if base.B2i32(bi == ab)|base.B2i32(aa == ab) != 0 {
		goto E
	}
	q = o
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		Q = j
		R = k
		S = l
		T = 0
		goto a
	}
	s = af
	goto l
y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	C = a5
	D = a6
	E = a7
	Z = a8
	goto z
H:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	af = 0
	goto b
A:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = bf
	goto B
C:
	bh = m.G0
	d = bh - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	F = d + 8
	o = d + 4
	p = d
	goto D
E:
	ac = 1
	m.StepsLeft = b - 1
	bj = Fn9713(m, C, F, ac, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ac {
		goto H
	}
	q = bj
	goto F
G:
	if q != 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = bm
J:
	m.G0 = p + 16
	af = ae
	goto b
I:
	if q == 76 {
		goto K
	}
	ad = q
L:
	*(*int32)(unsafe.Add(a, _consts[41])) = ad
	ae = -1
	goto J
K:
	ad = 8
	goto L
m:
	t = 18890484
	u = base.B2i32(s != -1)
	goto n
o:
	if u != 0 {
		e = s
		au = t
		goto t
	}
	G = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = G - ag
	ai = base.B2i32(G <= ag-1073741825)
	if ai != G {
		H = ai
		v = ah
		goto p
	}
	aj = 1
	m.StepsLeft = b
	return ah<<(uint(aj)%32) | aj
q:
	I = 0
	bA = m.G1
	if bA == 2 {
		goto M
	}
	h = v
	ak = I
	al = I
N:
	bI = m.G1
	if bI == 2 {
		goto O
	}
	am = I
P:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	w = ak
	x = al
R:
	bR = m.G1
	ao = 0
	if base.B2i32(bR == ao)|base.B2i32(am == ao) != 0 {
		goto S
	}
	c = w
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	b5 = m.G1
	if b5 == at {
		Q = H
		R = v
		S = u
		T = at
		goto a
	}
	O = as
	goto r
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h = bF
	ak = bG
	al = bH
	goto N
V:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = x
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	as = 0
	goto c
O:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	am = bO
	goto P
Q:
	an = h >> 31
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	w = bQ
	x = an ^ h - an
	goto R
S:
	K = 1
	m.StepsLeft = b - 1
	bS = Fn3252(m, w, K, K)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == K {
		goto V
	}
	c = bS
	goto T
U:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&16384 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = x
	aq = L
	ar = 1
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar
	if h < 0 {
		goto Y
	}
Z:
	as = c
	goto c
W:
	ap = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = ap
	ar = x
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq & -8193
	goto Z
s:
	m.StepsLeft = b
	return O
u:
	av = 1
	m.StepsLeft = b
	return e<<(uint(av)%32) | av
v:
	aw = 0
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	y = e
	ay = aw
ab:
	cg = m.G1
	if cg == 2 {
		goto ac
	}
	az = aw
ad:
	cn = m.G1
	if cn == 0 {
		goto ae
	}
	z = ay
af:
	cp = m.G1
	aA = 0
	if base.B2i32(cp == aA)|base.B2i32(az == aA) != 0 {
		goto ag
	}
	f = z
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		Q = e
		R = au
		S = u
		T = 2
		goto a
	}
	aF = aE
	goto w
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	cf = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	y = ce
	ay = cf
	goto ab
aj:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = z
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aE = 0
	goto d
ac:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	az = cm
	goto ad
ae:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	z = co
	goto af
ag:
	P = 1
	m.StepsLeft = b - 1
	cq = Fn3252(m, z, P, P)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == P {
		goto aj
	}
	f = cq
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&16384 != 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = y
	aC = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aC
	aE = f
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = aB&-16744449 | 32768
	aC = y
	goto al
x:
	m.StepsLeft = b
	return aF
}
func Fn5343(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aG, aH, aI, aJ, aK, B, aL, aM, aN, g, V, W, aO, aP, aQ int32
	var aR, aS, aT, aU, i, aV, aW, aX, aY, j, k, l, aZ, X, Y, a0 int32
	var a1, a2, a3, a4, n, a5, a6, a7, a8, C, D, E, Z, a9, ba, bb int32
	var bc, bd, be, bf, aa, bg, bh, d, F, o, p, bi, ab, ac, bj, bk int32
	var q, bl, ad, bm, ae, bn, bo, bp, bq, br, bs, r, bt, bu, bv, af int32
	var bw, s, bx, t, u, by, G, ag, ah, ai, aj, H, v, bz, I, bA int32
	var bB, bC, bD, bE, J, bF, bG, bH, h, ak, al, bI, bJ, bK, bL, bM int32
	var bN, bO, am, bP, an, bQ, w, x, bR, ao, K, bS, bT, c, bU, L int32
	var ap, bV, aq, ar, bW, bX, bY, bZ, b0, b1, N, b2, b3, b4, as, at int32
	var b5, O, b6, e, au, b7, av, b8, aw, b9, ca, cb, cc, cd, ax, ce int32
	var cf, y, ay, cg, ch, ci, cj, ck, cl, cm, az, cn, co, z, cp, aA int32
	var P, cq, cr, f, cs, aB, ct, aC, cu, cv, cw, cx, cy, cz, aD, cA int32
	var cB, cC, aE, cD, aF, cE, Q, R, S, T, cF, cG, cH, cI, cJ, cK int32
	var U, cL, cM, cN int32
	A = 0
	aG = m.G1
	if aG == 2 {
		goto e
	}
	g = l0
	V = A
	W = A
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	i = A
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	j = g
	k = V
	l = W
j:
	aZ = m.G1
	X = 0
	if base.B2i32(aZ == X)|base.B2i32(i == X) != 0 {
		goto k
	}
	s = j
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	t = k
	u = l
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	H = s
	v = t
p:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	O = H
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	e = O
	au = v
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)&base.B2i32(uint32(e) <= 1073741823) != 0 {
		goto u
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	aF = e
w:
	cE = m.G1
	if cE == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = aL
	V = aN
	W = aM
	goto f
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = T
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto h
i:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	j = aY
	k = aW
	l = aX
	goto j
k:
	Y = 0
	a0 = m.G1
	if a0 == 2 {
		goto y
	}
	C = k
	D = l
	E = j
	Z = Y
z:
	a9 = m.G1
	if a9 == 2 {
		goto A
	}
	aa = Y
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	F = D
	o = E
	p = Z
D:
	bi = m.G1
	ab = 0
	if base.B2i32(bi == ab)|base.B2i32(aa == ab) != 0 {
		goto E
	}
	q = o
F:
	bl = m.G1
	if bl == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		Q = j
		R = k
		S = l
		T = 0
		goto a
	}
	s = af
	goto l
y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	C = a5
	D = a6
	E = a7
	Z = a8
	goto z
H:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	af = 0
	goto b
A:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = bf
	goto B
C:
	bh = m.G0
	d = bh - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	F = d + 8
	o = d + 4
	p = d
	goto D
E:
	ac = 1
	m.StepsLeft = b - 1
	bj = Fn9715(m, C, F, ac, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ac {
		goto H
	}
	q = bj
	goto F
G:
	if q != 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ae = bm
J:
	m.G0 = p + 16
	af = ae
	goto b
I:
	if q == 76 {
		goto K
	}
	ad = q
L:
	*(*int32)(unsafe.Add(a, _consts[41])) = ad
	ae = -1
	goto J
K:
	ad = 8
	goto L
m:
	t = 18890484
	u = base.B2i32(s != -1)
	goto n
o:
	if u != 0 {
		e = s
		au = t
		goto t
	}
	G = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = G - ag
	ai = base.B2i32(G <= ag-1073741825)
	if ai != G {
		H = ai
		v = ah
		goto p
	}
	aj = 1
	m.StepsLeft = b
	return ah<<(uint(aj)%32) | aj
q:
	I = 0
	bA = m.G1
	if bA == 2 {
		goto M
	}
	h = v
	ak = I
	al = I
N:
	bI = m.G1
	if bI == 2 {
		goto O
	}
	am = I
P:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
	w = ak
	x = al
R:
	bR = m.G1
	ao = 0
	if base.B2i32(bR == ao)|base.B2i32(am == ao) != 0 {
		goto S
	}
	c = w
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 1
	b5 = m.G1
	if b5 == at {
		Q = H
		R = v
		S = u
		T = at
		goto a
	}
	O = as
	goto r
M:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h = bF
	ak = bG
	al = bH
	goto N
V:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = x
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	as = 0
	goto c
O:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	am = bO
	goto P
Q:
	an = h >> 31
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	w = bQ
	x = an ^ h - an
	goto R
S:
	K = 1
	m.StepsLeft = b - 1
	bS = Fn3252(m, w, K, K)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == K {
		goto V
	}
	c = bS
	goto T
U:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&16384 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = x
	aq = L
	ar = 1
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar
	if h < 0 {
		goto Y
	}
Z:
	as = c
	goto c
W:
	ap = L&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = ap
	ar = x
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq & -8193
	goto Z
s:
	m.StepsLeft = b
	return O
u:
	av = 1
	m.StepsLeft = b
	return e<<(uint(av)%32) | av
v:
	aw = 0
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	y = e
	ay = aw
ab:
	cg = m.G1
	if cg == 2 {
		goto ac
	}
	az = aw
ad:
	cn = m.G1
	if cn == 0 {
		goto ae
	}
	z = ay
af:
	cp = m.G1
	aA = 0
	if base.B2i32(cp == aA)|base.B2i32(az == aA) != 0 {
		goto ag
	}
	f = z
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		Q = e
		R = au
		S = u
		T = 2
		goto a
	}
	aF = aE
	goto w
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	cf = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	y = ce
	ay = cf
	goto ab
aj:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = y
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = z
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aE = 0
	goto d
ac:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	az = cm
	goto ad
ae:
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	z = co
	goto af
ag:
	P = 1
	m.StepsLeft = b - 1
	cq = Fn3252(m, z, P, P)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == P {
		goto aj
	}
	f = cq
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB&16384 != 0 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = y
	aC = 1
al:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aC
	aE = f
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = aB&-16744449 | 32768
	aC = y
	goto al
x:
	m.StepsLeft = b
	return aF
}
func Fn5362(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, z, aE, aF, aG, c, e, V, aH, aI, aJ int32
	var aK, aL, aM, aN, n, aO, d, aP, aQ, W, X, Y, f, g, aR, A int32
	var Z, aS, aa, aT, aU, aV, ab, aW, ac, o, aX, p, aY, aZ, a0, a1 int32
	var a2, q, a3, a4, a5, a6, B, ad, ae, af, a7, a8, a9, ba, bb, bc int32
	var bd, C, be, bf, D, E, bg, ag, F, ah, ai, aj, bh, ak, h, G int32
	var i, r, H, s, bi, bj, al, bk, bl, bm, am, an, I, t, J, bn int32
	var u, K, L, bo, ao, bp, bq, ap, br, aq, N, bs, O, ar, bt, as int32
	var v, bu, at, au, av, aw, bv, bw, bx, by, bz, bA, w, bB, bC, bD int32
	var j, ax, bE, P, bF, ay, k, x, y, bG, bH, bI, Q, R, S, T int32
	var bJ, bK, bL, bM, bN, bO, U, bP, bQ, bR int32
	l = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	c = l0
	e = l
	V = l
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	n = l
i:
	aO = m.G1
	if aO != 0 {
		goto j
	}
	d = base.B2i32(c == 0)
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	Y = l
	f = e
	g = d
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
o:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(n == aa) != 0 {
		goto p
	}
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	o = c
u:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	P = o
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	k = P
	x = f
	y = g
b:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	bI = m.G1
	if bI == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aE
	e = aG
	V = aF
	goto g
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = T
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = R
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return 0
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto i
j:
	d = V
	goto k
l:
	if d != 0 {
		k = c
		x = e
		y = d
		goto b
	}
	if c&3 != 0 {
		k = c
		x = e
		y = d
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		k = c
		x = e
		y = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	Y = X
	f = W
	g = X
	goto m
n:
	A = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 17969552 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if Z != 0 {
		A = Z
		goto B
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17969552)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Q = c
		R = f
		S = g
		T = 0
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ab = c + 20
	if f&1 != 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aW
D:
	o = ac
	goto u
C:
	ac = ab
	goto D
v:
	p = 0
	aY = m.G1
	if aY == 2 {
		goto E
	}
	B = o
	ad = p
	ae = p
	af = p
F:
	a7 = m.G1
	if a7 == 2 {
		goto G
	}
	C = p
H:
	be = m.G1
	if be == 0 {
		goto I
	}
	D = ad
	E = af
J:
	bg = m.G1
	if E != 0 {
		goto K
	}
	ag = 1
L:
	if ag == 0 {
		v = D
		goto d
	}
	F = B
	ah = D
	ai = ae
	aj = E
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto N
	}
	i = F
	r = ah
	H = ai
	s = aj
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
Q:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(C == al) != 0 {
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
	I = r
	t = H
	J = s
W:
	bn = m.G1
	if bn == 0 {
		goto X
	}
	L = I
Y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(C == 1) != 0 {
		goto Z
	}
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	ap = L
ac:
	br = m.G1
	if br == 0 {
		goto ad
	}
	as = ap
ae:
	v = as
d:
	bu = m.G1
	if bu == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = 1
	bE = m.G1
	if bE == ax {
		Q = o
		R = f
		S = g
		T = ax
		goto c
	}
	P = j
	goto w
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	B = a3
	ad = a4
	ae = a6
	af = a5
	goto F
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aw
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	j = 0
	goto a
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	C = bd
	goto H
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	D = 1
	E = bf & 128
	goto J
K:
	ag = bg
	goto L
N:
	ak = 0
	h = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if h == 2 {
		v = ak
		goto d
	}
	if h == 0 {
		goto ag
	}
	if h&3 != 0 {
		goto ah
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G&2048 != 0 {
		goto ai
	}
	i = h
	r = ak
	H = G
	s = G&31 - 5
	goto O
ag:
	j = 1
	goto a
ah:
	j = 1
	goto a
ai:
	j = 1
	goto a
P:
	switch s {
	case 0:
		v = r
		goto d
	default:
	case 7:
		goto U
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16829911)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		at = r
		au = H
		av = s
		aw = 0
		goto e
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	am = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = am & -2
	I = an
	t = am
	J = an
	goto W
X:
	u = I
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 17969552 {
		ap = u
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if K != 0 {
		u = K
		goto aj
	}
	L = K
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4019(m, J, 17969552)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bp = m.G1
	if bp == ao {
		at = L
		au = t
		av = J
		aw = ao
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aq = i + 20
	N = 1
	if t&N == 0 {
		goto ak
	}
	O = aq
al:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	bt = base.B2i32(ar&128 == 0)
	if ar&128 == 0 {
		F = O
		ah = N
		ai = t
		aj = bt
		goto M
	}
	as = N
	goto ae
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	O = bs
	goto al
af:
	j = v
	goto a
x:
	if P != 0 {
		goto am
	}
	ay = 0
an:
	m.StepsLeft = b
	return ay
am:
	ay = 6
	goto an
y:
	m.StepsLeft = b - 1
	Fn4020(m, k, 16829911)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Q = k
		R = x
		S = y
		T = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aK, aL, aM, aN, aO, h, aP, aQ, aR, aS, aT, i, e, p, R int32
	var S, aU, aV, aW, aX, aY, aZ, a0, q, a1, a2, T, U, a3, V, f int32
	var g, r, W, a4, s, t, n, X, Y, Z, aa, ab, u, ac, ad, v int32
	var ae, af, w, ag, ah, a5, x, a6, ai, y, a7, a8, a9, ba, bb, z int32
	var bc, bd, be, c, A, B, bf, bg, bh, bi, bj, bk, bl, C, bm, aj int32
	var bn, bo, d, bp, D, bq, E, ak, al, am, an, ao, ap, aq, ar, o int32
	var as, br, F, bs, bt, at, bu, bv, au, av, aw, ax, bw, bx, by, bz int32
	var bA, bB, G, bC, bD, bE, ay, bF, H, bG, bH, I, bI, bJ, az, aA int32
	var J, aB, K, bK, bL, bM, bN, bO, bP, L, bQ, bR, bS, N, j, O int32
	var bT, bU, bV, bW, bX, bY, bZ, aC, b0, aD, P, b1, aE, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, Q, ca, cb, cc, aF, cd, ce, cf, aG, aH, aI int32
	var cg, ch, ci, cj, ck, cl, k, cm, cn, co int32
	var aJ int64
	l = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	i = l0
	e = l1
	p = l
	R = l
	S = l
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	q = l
k:
	a1 = m.G1
	if a1 != 0 {
		goto l
	}
	a2 = m.G0
	T = a2 - 16
	m.G0 = T
	U = i + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(a3+104)))
	f = V
	g = T
	r = U
	W = base.B2i32(V == 0)
m:
	a4 = m.G1
	if W|a4 == 0 {
		goto n
	}
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(q == ai) != 0 {
		goto o
	}
	H = f
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
r:
	I = H
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	K = i
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
a:
	ce = m.G1
	if ce == 0 {
		goto w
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
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aP
	e = aT
	p = aQ
	R = aR
	S = aS
	goto i
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aI
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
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
	q = a0
	goto k
l:
	f = p
	g = R
	r = S
	W = p
	goto m
n:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t <= s {
		x = s
		goto c
	}
	if 174 < uint32(e) {
		goto x
	}
	n = e
y:
	X = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Y = 2
	Z = X + t<<(uint(Y)%32)
	aa = 1
	ab = t - aa
	u = n & ab
	ac = *(*int32)(unsafe.Add(a, uint32(Z+u<<(uint(Y)%32))))
	if n != int32(uint32(ac)>>(uint(aa)%32)) {
		goto z
	}
	ah = u
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(X+ah<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a5
	x = 1
c:
	if x == 0 {
		I = f
		goto s
	}
	goto a
x:
	n = int32(uint32(e) >> 4)
	goto y
z:
	ad = u
	v = 1
	ae = ac
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae&1 == 0 {
		x = s
		goto c
	}
	af = 1
	w = (ad + v) & ab
	ag = *(*int32)(unsafe.Add(a, uint32(Z+w<<2)))
	if n != int32(uint32(ag)>>(uint(af)%32)) {
		ad = w
		v = v + af
		ae = ag
		goto B
	}
	ah = w
	goto A
o:
	y = 0
	a7 = m.G1
	if a7 == 2 {
		goto C
	}
	c = 1
	A = y
	B = y
D:
	bf = m.G1
	if bf == 2 {
		goto E
	}
	C = y
F:
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(C == aj) != 0 {
		goto G
	}
	d = B
H:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	D = A
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	o = c
	as = D
L:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(C == 1) != 0 {
		goto M
	}
	at = o
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
d:
	bv = m.G1
	if bv == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		aG = i
		aH = f
		aI = 0
		goto b
	}
	H = ay
	goto p
C:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	be = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = bc
	A = bd
	B = be
	goto D
f:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ax
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aw
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	ay = 0
	goto e
E:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	C = bl
	goto F
G:
	m.StepsLeft = b - 1
	bn = Fn4592(m, 16)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		au = c
		av = A
		aw = B
		ax = 0
		goto f
	}
	d = bn
	goto H
I:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	D = base.B2i32(c <= 0)
	goto J
K:
	if D != 0 {
		goto d
	}
	E = 2
	ak = 3
	al = int32(uint32(c) >> (uint(ak) % 32))
	am = al | int32(uint32(int32(uint32(c)>>(uint(E)%32))|c|al)>>(uint(E)%32))
	an = 4
	ao = am | int32(uint32(am)>>(uint(an)%32))
	ap = ao | int32(uint32(ao)>>8)
	aq = int32(uint32(ap) >> 16)
	ar = (ap|aq)<<(uint(E)%32) + an
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	o = ar << (uint(ak) % 32)
	as = aq
	goto L
M:
	F = 1
	m.StepsLeft = b - 1
	bs = Fn4475(m, F, o)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == F {
		au = o
		av = as
		aw = d
		ax = F
		goto f
	}
	at = bs
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	goto d
P:
	ay = d
	goto e
q:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bH+104))) = H
	goto r
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	az = bJ + 92
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + J
	aB = aA<<(uint(J)%32) | J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	K = aB
	goto u
v:
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	N = I
	j = e
	O = K
R:
	bT = m.G1
	if bT == 2 {
		goto S
	}
	aC = 0
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	P = j
V:
	b1 = m.G1
	aE = 0
	if base.B2i32(b1 == aE)|base.B2i32(aC == aE) != 0 {
		goto W
	}
X:
	b3 = m.G1
	if b3 == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = 1
	cd = m.G1
	if cd == aF {
		aG = K
		aH = I
		aI = aF
		goto b
	}
	goto a
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = bQ
	j = bR
	O = bS
	goto R
Y:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	goto g
S:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aC = bZ
	goto T
U:
	if 174 < uint32(j) {
		goto Z
	}
	aD = j
aa:
	P = aD
	goto V
Z:
	aD = int32(uint32(j) >> 4)
	goto aa
W:
	m.StepsLeft = b - 1
	Fn7976(m, N, P, O)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto Y
	}
	goto X
w:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	m.StepsLeft = b
	return cf
}
func Fn5533(m *base.Module, l0 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[42])))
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
	Fn4013(m, 16907063, g)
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
	Fn4013(m, 16818285, f)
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
func Fn5638(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, F, G, H, I, g, J, K, L, N, e, d, o, r, O int32
	var P, Q, R, S, T, U, p, V, W, h, X, s, Y, t, Z, i int32
	var f, aa, u, ab, v, ac, ad, c, ae, af, w, j, x, y, q, k int32
	var ag, ah, z, ai, A, B, C, aj, ak, al, am, an, ao, l, ap, aq int32
	var ar int32
	var D int64
	n = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	e = l0
	d = l1
	o = n
	r = n
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	p = n
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = r
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	i = o
	f = h
k:
	aa = m.G1
	if f != 0 {
		goto l
	}
	u = 1
m:
	if u == 0 {
		q = i
		k = f
		goto b
	}
	ab = m.G1
	v = 0
	if base.B2i32(ab == v)|base.B2i32(p == v) != 0 {
		goto n
	}
	c = i
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	y = f
q:
	q = c
	k = y
b:
	ag = m.G1
	if ag == 0 {
		goto r
	}
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = J
	d = K
	o = N
	r = L
	goto e
c:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = W
	goto i
j:
	if d == 0 {
		goto u
	}
	t = o
v:
	Z = *(*int32)(unsafe.Add(a, uint32(h+80)))
	i = t
	f = Z
	goto k
u:
	s = *(*int32)(unsafe.Add(a, uint32(h+80)))
	Y = base.B2i32(s == 0)
	if s == 0 {
		goto a
	}
	t = Y
	goto v
l:
	u = aa
	goto m
n:
	m.StepsLeft = b - 1
	ac = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		A = i
		B = f
		C = 0
		goto c
	}
	c = ac
	goto o
p:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = af + 80
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j != 0 {
		goto w
	}
	x = c
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if j == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4615(m, c)
	a = m.M
	b = m.StepsLeft
	y = j
	goto q
w:
	x = j
	goto x
y:
	q = c
	k = c
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4467(m, e, d)
	a = m.M
	b = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		A = q
		B = k
		C = z
		goto c
	}
	goto a
	goto a
}
func Fn5661(m *base.Module, l0 int32) int32 {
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
	ak = Fn5664(m, g, i, j, k, l, n, o, p, h)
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
func Fn5662(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, Q, R, S, T, U, r, V, W, X, d, B, s, Y, Z, aa int32
	var ab, ac, ad, ae, e, af, ag, i, ah, C, t, ai, aj, ak, al, am int32
	var f, an, ao, ap, aq, ar, u, v, j, D, E, as, at, au, av, aw int32
	var ax, ay, F, az, aA, w, G, aB, aC, aD, x, y, aE, H, aF, aG int32
	var I, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ, J, aR, b, aS int32
	var K, aT, aU, L, h, aV, aW, N, aX, aY, k, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, z, bb, bc, bd, be, bf, bg, bh, bi int32
	var O, bj, bk, bl, bm, bn, bo, bp, P, bq, br, bs, bt, bu, bv, bw int32
	var l, n, o, p, bx, by, bz, bA, bB, bC, A, bD, bE, bF int32
	q = 0
	Q = m.G1
	if Q == 2 {
		goto f
	}
	d = l0
	B = q
	s = q
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	e = q
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	i = B
k:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(e == C) != 0 {
		goto l
	}
	b = i
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	h = s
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
c:
	aY = m.G1
	if aY != 0 {
		goto s
	}
	k = base.B2i32(b == 0)
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
a:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = V
	B = X
	s = W
	goto g
b:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = p
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	m.StepsLeft = c
	return 0
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e = ae
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, _consts[43]))
	i = ag
	goto k
l:
	t = 0
	ai = m.G1
	if ai == 2 {
		goto A
	}
	u = i
	v = 4
	j = 17975764
	D = t
	E = t
B:
	as = m.G1
	if as == 2 {
		goto C
	}
	F = t
D:
	az = m.G1
	if az == 0 {
		goto E
	}
	x = D
	y = E
F:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(F == H) != 0 {
		goto G
	}
	I = j
H:
	aH = m.G1
	if aH == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = m.G1
	if aR == 1 {
		l = d
		n = i
		o = s
		p = 0
		goto b
	}
	b = J
	goto m
A:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = an
	v = ao
	j = ap
	D = ar
	E = aq
	goto B
J:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	J = 0
	goto d
C:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto D
E:
	aA = m.G0
	w = aA - 16
	m.G0 = w
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(G+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	x = aD
	y = w
	goto F
G:
	m.StepsLeft = c - 1
	aF = Fn4474(m, x, u, v, j)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto J
	}
	I = aF
	goto H
I:
	m.G0 = y + 16
	J = I
	goto d
n:
	K = b + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if aT&1 != 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aU
L:
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	h = base.B2i32(d == 0)
	goto o
K:
	L = K
	goto L
p:
	if h != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto q
r:
	m.StepsLeft = c - 1
	Fn4467(m, b, d)
	a = m.M
	c = m.StepsLeft
	N = 1
	aX = m.G1
	if aX == N {
		l = d
		n = b
		o = h
		p = N
		goto b
	}
	goto c
s:
	k = d
	goto t
u:
	if k != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a0&8 != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = c - 1
	Fn8431(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		l = k
		n = b
		o = h
		p = 2
		goto b
	}
	goto a
x:
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	z = b
N:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto O
	}
	O = 0
P:
	if base.B2i32(bb == 0)|base.B2i32(O == 0) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = m.G1
	if bv == 1 {
		l = k
		n = b
		o = h
		p = 3
		goto b
	}
	goto y
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	z = ba
	goto N
S:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + P
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = z
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + P
	goto e
O:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	O = bi
	goto P
Q:
	m.StepsLeft = c - 1
	Fn6630(m, z)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto S
	}
	goto R
z:
	m.StepsLeft = c
	return b
}
func Fn5722(m *base.Module, l0 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab != 0 {
		k = ab
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	if aj != 0 {
		A = aj
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn9086(m, B, n, j)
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
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	if bD != 0 {
		D = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[6]))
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
	F = 3206
	G = b
	H = 3207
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
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = at
	K = at
	L = J
	goto V
W:
	m.StepsLeft = c - 1
	b4 = Fn4149(m, K, F, G, H, I)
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
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, I, J, K, L, N, c, O, P, Q, R, S, T, U, e, k int32
	var l, s, t, u, v, V, W, X, Y, Z, aa, ab, w, ac, ad, x int32
	var ae, y, n, af, z, o, A, B, C, i, j, ag, ah, f, p, q int32
	var ai, D, aj, ak, E, al, r, F, am, G, an, H, g, ao, ap, aq int32
	var ar, as, at, au, d, av, aw, ax int32
	h = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	e = l0
	k = l1
	l = l2
	s = h
	t = h
	u = h
	v = h
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	w = h
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	C = e
	i = t
	j = u
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	f = C
	p = s
	q = v
i:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(w == D) != 0 {
		goto j
	}
	E = i
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	H = f
m:
	g = H
a:
	ao = m.G1
	if ao == 0 {
		goto n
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
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = O
	k = P
	l = Q
	s = U
	t = R
	u = S
	v = T
	goto c
o:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 28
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
	w = ab
	goto e
f:
	ad = m.G0
	x = ad - 16
	m.G0 = x
	if e == 0 {
		goto p
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ae&8220 != 0 {
		goto q
	}
	z = e
r:
	o = z
s:
	A = *(*int32)(unsafe.Add(a, uint32(o+68)))
	if A != -1 {
		goto t
	}
	B = 0
u:
	C = o
	i = B
	j = x
	goto g
p:
	o = 0
	goto s
q:
	y = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(y+20)))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if af&8220 != 0 {
		y = n
		goto v
	}
	z = n
	goto r
t:
	B = A
	goto u
h:
	if i != 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[44]))
		f = 0
		p = j + 12
		q = ah
		goto i
	}
	g = 0
	goto a
j:
	m.StepsLeft = b - 1
	aj = Fn7464(m, q, i, p)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto o
	}
	E = aj
	goto k
l:
	if E == 0 {
		g = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if F == 0 {
		g = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if am == 0 {
		g = f
		goto a
	}
	if k != 0 {
		goto w
	}
x:
	G = 1
	if l == 0 {
		g = G
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	H = G
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	goto x
n:
	m.G0 = j + 16
	m.StepsLeft = b
	return g
}
func Fn5821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, N, O, P, Q, R, c, S, T, U, V, W, X, Y, g, d int32
	var u, v, w, x, y, Z, aa, ab, ac, ad, ae, af, z, ag, A, ah int32
	var j, k, h, ai, B, C, D, E, l, n, F, i, o, aj, ak, al int32
	var G, am, p, an, H, ao, ap, aq, ar, as, I, at, au, q, r, av int32
	var aw, ax, ay, az, aA, aB, aC, J, K, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, L, aL, aM, aN, aO, aP, s, t, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	_ = aD
	f = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	g = l0
	d = l1
	u = f
	v = f
	w = f
	x = f
	y = f
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	z = f
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	k = u
	h = v
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	C = k
	D = h
	E = w
	l = x
	n = y
j:
	F = C
	i = D
	o = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if aj == 0 {
		goto l
	}
	p = F
m:
	an = m.G1
	H = 0
	if base.B2i32(an == H)|base.B2i32(z == H) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
a:
	aR = m.G1
	if aR == 0 {
		goto q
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
	c = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = S
	d = Y
	u = T
	v = U
	w = V
	x = W
	y = X
	goto d
r:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 28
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
	z = af
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A&8192 != 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = ah
t:
	k = base.B2i32(j <= 0)
	h = j
	goto h
s:
	j = int32(uint32(A)>>15) & 127
	goto t
i:
	if k != 0 {
		goto a
	}
	B = h << 2
	C = B
	D = B - 4
	E = h + 1
	l = d + 12
	n = d + 20
	goto j
l:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ak&32 != 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	G = al
v:
	am = *(*int32)(unsafe.Add(a, uint32(G+i)))
	p = am
	goto m
u:
	G = l
	goto v
n:
	ao = m.G1
	if ao == 2 {
		goto w
	}
	q = g
	r = p
x:
	av = m.G1
	aw = m.G1
	if aw == 2 {
		goto y
	}
	J = 0
z:
	if base.B2i32(av == 0)|base.B2i32(J == 0) != 0 {
		goto A
	}
b:
	aO = m.G1
	if aO == 1 {
		goto r
	}
	goto o
w:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(I)+4))
	q = at
	r = au
	goto x
B:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	goto b
y:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	J = aC
	goto z
A:
	K = 1
	m.StepsLeft = b - 1
	aD = Fn3433(m, q, K, r)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == K {
		goto B
	}
	goto b
p:
	s = 1
	t = o - s
	aQ = base.B2i32(uint32(s) < uint32(t))
	if uint32(s) < uint32(t) {
		F = aQ
		i = i - 4
		o = t
		goto k
	}
	goto a
q:
	m.StepsLeft = b
	return g
}
func Fn5830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aF, aG, n, J, aH, c, aI, h, ad, o, aJ, K, d, aK, aL float64
	var aM, i, aN, L, e, N, aO, O, p, q float64
	var aP, aQ, aR, aS, aT, r, aU, aV, j, P, aW, aX, aY, aZ, a0, a1 int32
	var a2, k, a3, ae, a4, a5, af, a6, a7, s, a8, ag, a9, Q, ba, t int32
	var bb, bc, bd, be, bf, u, bg, bh, bi, ah, ai, aj, bj, bk, bl, bm int32
	var bn, bo, bp, R, bq, br, S, ak, bs, v, w, T, bt, al, bu, bv int32
	var f, bw, U, bx, by, bz, am, bA, bB, an, ao, ap, bC, bD, bE, bF int32
	var bG, bH, x, bI, bJ, bK, aq, bL, V, bM, y, bN, W, ar, as, z int32
	var l, A, bO, B, bP, bQ, bR, bS, bT, C, bU, bV, bW, at, au, av int32
	var bX, bY, bZ, b0, b1, b2, b3, X, b4, b5, Y, aw, b6, D, E, Z int32
	var b7, ax, b8, b9, g, ca, aa, cb, cc, cd, ay, ce, cf, az, aA, aB int32
	var cg, ch, ci, cj, ck, cl, F, cm, cn, co, aC, cp, aD, cq, G, H int32
	var cr, cs, ct, cu, cv, cw, I, cx, cy, cz int32
	var aE, ab int64
	ac = float64(0)
	aP = m.G1
	if aP == 2 {
		goto k
	}
	j = l0
	P = l1
	n = ac
	J = ac
l:
	aW = m.G1
	if aW == 2 {
		goto m
	}
	k = 0
n:
	a3 = m.G1
	ae = 0
	if base.B2i32(a3 == ae)|base.B2i32(k == ae) != 0 {
		goto o
	}
	c = J
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	h = n
r:
	a7 = m.G1
	if a7 != 0 {
		goto s
	}
	s = base.F64_ne(c, float64(0))
t:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	Q = s
	o = h
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	V = Q
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	y = V
	d = o
e:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	N = d
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	aD = y
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = *(*float64)(unsafe.Add(a, uint32(r)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(r)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = aU
	P = aV
	n = aF
	J = aG
	goto l
b:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = H
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = P
	*(*float64)(unsafe.Add(a, uint32(I)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(I)+16)) = q
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	m.StepsLeft = b
	return 0
m:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	k = a2
	goto n
o:
	m.StepsLeft = b - 1
	aH = Fn6117(m, P)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		G = j
		p = n
		q = J
		H = 0
		goto b
	}
	c = aH
	goto p
q:
	m.StepsLeft = b - 1
	aI = Fn6117(m, j)
	a = m.M
	b = m.StepsLeft
	af = 1
	a6 = m.G1
	if a6 == af {
		G = j
		p = n
		q = c
		H = af
		goto b
	}
	h = aI
	goto r
s:
	s = j
	goto t
u:
	if s != 0 {
		y = s
		d = h
		goto e
	}
	ag = base.F64_ne(h, float64(0))
	if ag != 0 {
		y = ag
		d = h
		goto e
	}
	a9 = base.B2i32(base.I64_reinterpret_f64(c) < 0)
	if base.I64_reinterpret_f64(c) < 0 {
		goto E
	}
	ad = h
F:
	Q = a9
	o = ad
	goto v
E:
	ad = base.F64_copysign(float64(3.141592653589793), h)
	goto F
w:
	t = 0
	bb = m.G1
	if bb == 2 {
		goto G
	}
	K = o
	ah = t
	ai = t
	aj = t
H:
	bj = m.G1
	if bj == 2 {
		goto I
	}
	R = t
J:
	bq = m.G1
	if bq == 0 {
		goto K
	}
	v = ah
	w = ai
	T = aj
L:
	bt = m.G1
	al = 0
	if base.B2i32(bt == al)|base.B2i32(R == al) != 0 {
		goto M
	}
	f = v
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	U = w
P:
	bx = m.G1
	if bx == 0 {
		goto Q
	}
R:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(R == 1) != 0 {
		goto S
	}
c:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bL = m.G1
	if bL == 1 {
		G = Q
		p = o
		q = c
		H = 2
		goto b
	}
	V = aq
	goto x
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	aJ = *(*float64)(unsafe.Add(a, uint32(u)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	K = aJ
	ah = bi
	ai = bg
	aj = bh
	goto H
g:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*float64)(unsafe.Add(a, uint32(x))) = K
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = T
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	aq = 0
	goto f
I:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	R = bp
	goto J
K:
	br = m.G0
	S = br - 16
	m.G0 = S
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	bs = *(*int32)(unsafe.Add(a, _consts[45]))
	v = ak
	w = bs
	T = S
	goto L
M:
	m.StepsLeft = b - 1
	bu = Fn4462(m, v, w, 4, 20)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		an = v
		ao = w
		ap = 0
		goto g
	}
	f = bu
	goto N
O:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = K
	U = base.B2i32(f == 0)
	goto P
Q:
	if U != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if by&8 != 0 {
		goto c
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	am = 1
	bA = m.G1
	if bA == am {
		an = f
		ao = U
		ap = am
		goto g
	}
	goto c
T:
	m.G0 = T + 16
	aq = f
	goto f
y:
	m.StepsLeft = b
	return V
z:
	if base.F64_eq(c, c)&base.F64_eq(d, d) == 0 {
		goto U
	}
	aE = base.I64_reinterpret_f64(c)
	W = base.I32_wrap_i64(int64(uint64(aE) >> 32))
	ar = base.I32_wrap_i64(aE)
	if W-1072693248|ar == 0 {
		goto V
	}
	as = int32(uint32(W)>>30) & 2
	ab = base.I64_reinterpret_f64(d)
	z = as | base.I32_wrap_i64(int64(uint64(ab)>>63))
	l = base.I32_wrap_i64(int64(uint64(ab)>>32)) & 2147483647
	if l|base.I32_wrap_i64(ab) == 0 {
		goto W
	}
	A = W & 2147483647
	if A|ar == 0 {
		goto X
	}
	if A == 2146435072 {
		goto Y
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(A+67108864)) == 0 {
		goto Z
	}
	if as != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	aM = Fn9765(m, base.F64_abs(base.F64_div(d, c)))
	a = m.M
	b = m.StepsLeft
	i = aM
ac:
	switch z - 1 {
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
	aK = Fn9765(m, d)
	a = m.M
	b = m.StepsLeft
	e = aK
	goto a
W:
	switch z - 2 {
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
	aN = *(*float64)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[46])))
	L = aN
	goto h
Y:
	if l != 2146435072 {
		goto ah
	}
	aL = *(*float64)(unsafe.Add(a, uint32(z<<3)+uint32(_consts[47])))
	e = aL
	goto a
Z:
	e = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
aa:
	if uint32(l+67108864) < uint32(A) {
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
	B = 0
	bP = m.G1
	if bP == 2 {
		goto ai
	}
	O = N
	at = B
	au = B
	av = B
aj:
	bX = m.G1
	if bX == 2 {
		goto ak
	}
	X = B
al:
	b4 = m.G1
	if b4 == 0 {
		goto am
	}
	D = at
	E = au
	Z = av
an:
	b7 = m.G1
	ax = 0
	if base.B2i32(b7 == ax)|base.B2i32(X == ax) != 0 {
		goto ao
	}
	g = D
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	aa = E
ar:
	cb = m.G1
	if cb == 0 {
		goto as
	}
at:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(X == 1) != 0 {
		goto au
	}
d:
	cf = m.G1
	if cf == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cp = m.G1
	if cp == 1 {
		G = y
		p = N
		q = c
		H = 3
		goto b
	}
	aD = aC
	goto C
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bT)))
	aO = *(*float64)(unsafe.Add(a, uint32(C)))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	O = aO
	at = bW
	au = bU
	av = bV
	goto aj
j:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*float64)(unsafe.Add(a, uint32(F))) = O
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Z
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	aC = 0
	goto i
ak:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	X = b3
	goto al
am:
	b5 = m.G0
	Y = b5 - 16
	m.G0 = Y
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aw
	b6 = *(*int32)(unsafe.Add(a, _consts[45]))
	D = aw
	E = b6
	Z = Y
	goto an
ao:
	m.StepsLeft = b - 1
	b8 = Fn4462(m, D, E, 4, 20)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		az = D
		aA = E
		aB = 0
		goto j
	}
	g = b8
	goto ap
aq:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = O
	aa = base.B2i32(g == 0)
	goto ar
as:
	if aa != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cc&8 != 0 {
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn8431(m, g)
	a = m.M
	b = m.StepsLeft
	ay = 1
	ce = m.G1
	if ce == ay {
		az = g
		aA = aa
		aB = ay
		goto j
	}
	goto d
av:
	m.G0 = Z + 16
	aC = g
	goto i
D:
	m.StepsLeft = b
	return aD
}
func Fn5927(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, C, D, E, F, G, p, H, I, J, g, y, z, K, L, N int32
	var O, P, Q, R, h, S, T, q, c, i, U, A, V, W, d, X int32
	var Y, j, Z, aa, k, l, ab, B, ac, ad, f, e, ae, af, n, ag int32
	var ah, ai, r, s, aj, t, u, v, w, ak, al, am, an, ao, ap, x int32
	var aq, ar, as int32
	o = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	g = l0
	y = o
	z = o
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	h = o
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = y
	i = z
h:
	U = m.G1
	A = 0
	if base.B2i32(U == A)|base.B2i32(h == A) != 0 {
		goto i
	}
	d = g
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	j = i
l:
	Z = m.G1
	if Z == 0 {
		goto m
	}
	k = d
	l = c
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	f = k
	e = l
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	n = f
t:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	r = n
	s = e
b:
	aj = m.G1
	if aj == 0 {
		goto x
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
	I = *(*int32)(unsafe.Add(a, uint32(p)+8))
	J = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = H
	y = J
	z = I
	goto d
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = w
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	h = R
	goto f
g:
	T = m.G0
	q = T - 32
	m.G0 = q
	c = q
	i = q + 28
	goto h
i:
	m.StepsLeft = b - 1
	V = Fn5926(m, g, i)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		t = g
		u = c
		v = i
		w = 0
		goto a
	}
	d = V
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = base.B2i32(Y == 0)
	goto l
m:
	if j != 0 {
		f = d
		e = c
		goto r
	}
	if 4294934527 < uint32(d) {
		r = d
		s = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	k = aa
	l = c + 16
	goto n
o:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16977281, l)
	a = m.M
	b = m.StepsLeft
	B = 1
	ac = m.G1
	if ac == B {
		t = k
		u = l
		v = j
		w = B
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(f) < 65536 {
		r = f
		s = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	n = af
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16977334, e)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = n
		u = e
		v = j
		w = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = s + 32
	m.StepsLeft = b
	return r & 65535
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5883(m, q, r)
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
	u = 3285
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
	bf = Fn4500(m, v)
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
	bi = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	J = bi
	goto F
G:
	m.StepsLeft = b - 1
	bk = Fn8127(m, u, E, I, F, 0, J)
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
	bW = Fn6073(m, c)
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
	b0 = Fn6057(m, Q)
	a = m.M
	b = m.StepsLeft
	ar = b0
	goto Z
aa:
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	b3 = Fn6057(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	S = b2
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16995685, k)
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
func Fn6019(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aT, aU, aV, aW, aX, s, aY, aZ, a0, t, J, ag, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ah, v, ba, ai, aj, bb, bc, bd, be int32
	var bf, K, bg, bh, c, ak, bi, bj, bk, bl, bm, bn, bo, h, bp, L int32
	var bq, br, al, am, N, bs, an, bt, bu, ao, bv, bw, i, bx, by, ap int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, bK, o, p int32
	var bL, bM, bN, bO, bP, bQ, O, bR, bS, bT, bU, bV, as, bW, w, x int32
	var bX, P, bY, bZ, b0, b1, b2, j, b3, b4, b5, b6, b7, b8, Q, y int32
	var z, A, at, au, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, S, av int32
	var ci, cj, ck, B, C, T, cl, aw, ax, cm, cn, d, co, cp, ay, D int32
	var E, U, cq, az, aA, aB, cr, aC, aD, aE, aF, cs, aG, ct, cu, aH int32
	var aI, aJ, aK, cv, cw, cx, cy, cz, cA, k, cB, cC, cD, aL, aM, cE int32
	var e, cF, V, cG, cH, cI, cJ, cK, W, X, Y, cL, cM, cN, cO, cP int32
	var cQ, F, cR, cS, cT int32
	var cU, Z, cV, f, cW, cX, aa, ab, cY, ac, ad, aN, cZ, q, l, n float64
	var g, aO, aP, G, H, ae float64
	var r, af, aQ, aR, aS int64
	I = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	t = l0
	J = I
	ag = I
	Z = float64(0)
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	u = I
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = ag
n:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(u == ai) != 0 {
		goto o
	}
	n = Z
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	w = t
	x = J
	H = n
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	e = w
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	V = x
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
c:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(s)+12))
	t = aY
	J = aZ
	ag = a0
	Z = cU
	goto j
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto l
m:
	a9 = m.G0
	ah = a9 - 16
	m.G0 = ah
	v = ah
	goto n
o:
	aj = 0
	bb = m.G1
	if bb == 2 {
		goto A
	}
	c = t
	ak = aj
	f = float64(0)
B:
	bi = m.G1
	if bi == 2 {
		goto C
	}
	h = aj
D:
	bp = m.G1
	if bp != 0 {
		goto E
	}
	L = base.B2i32(c == 0)
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	N = L
H:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(h == an) != 0 {
		goto I
	}
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	ao = N
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	i = ao
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 1) != 0 {
		goto Q
	}
	aa = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	ab = aa
T:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	ac = ab
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
	ad = ac
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	aN = ad
ab:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	ar = c
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bU = m.G1
	if bU == 1 {
		W = t
		X = J
		ae = Z
		Y = 0
		goto d
	}
	n = l
	goto p
A:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cV = *(*float64)(unsafe.Add(a, uint32(K)+8))
	c = bg
	ak = bh
	f = cV
	goto B
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	l = float64(0)
	goto a
C:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto D
E:
	L = ak
	goto F
G:
	if L == 0 {
		goto af
	}
ag:
	al = 0
	am = base.B2i32(c&1 == al)
	if am == al {
		goto ah
	}
	N = am
	goto H
af:
	br = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ao = br
		goto L
	}
	goto ag
ah:
	l = base.F64_convert_i32_s(c >> 1)
	goto a
I:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = N
		q = f
		p = 0
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	i = bw&31 - 4
	goto N
O:
	switch i {
	case 0:
		goto ai
	case 1:
		ad = f
		goto X
	default:
		aN = f
		goto ab
	case 6:
	case 11:
		ab = f
		goto T
	}
	goto P
ai:
	cW = *(*float64)(unsafe.Add(a, uint32(c+12)))
	l = cW
	goto a
Q:
	m.StepsLeft = b - 1
	cX = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bz = m.G1
	if bz == ap {
		o = i
		q = f
		p = ap
		goto b
	}
	aa = cX
	goto R
S:
	l = aa
	goto a
U:
	m.StepsLeft = b - 1
	cY = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = i
		q = ab
		p = 2
		goto b
	}
	ac = cY
	goto V
W:
	l = ac
	goto a
Y:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = i
		q = ad
		p = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aq = 4
	m.StepsLeft = b - 1
	bI = Fn6094(m, c, aq, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = i
		q = aN
		p = aq
		goto b
	}
	ar = bI
	goto ad
ae:
	cZ = *(*float64)(unsafe.Add(a, uint32(ar+12)))
	l = cZ
	goto a
q:
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(n, n)&base.F64_eq(g, g) == 0 {
		goto aj
	}
	r = base.I64_reinterpret_f64(n)
	af = base.I64_reinterpret_f64(g)
	if r != af {
		goto ak
	}
	aP = g
al:
	G = aP
e:
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	bW = *(*int32)(unsafe.Add(a, _consts[45]))
	w = as
	x = bW
	H = G
	goto r
aj:
	G = base.F64_add(n, g)
	goto e
ak:
	aQ = 9223372036854775807
	aR = af & aQ
	aS = r & aQ
	if aS == 0 {
		goto am
	}
	if base.B2i32(0 <= r^af)&base.B2i32(uint64(aS) <= uint64(aR)) == 0 {
		goto an
	}
	aP = base.F64_reinterpret_i64(r + 1)
	goto al
am:
	if aR == 0 {
		goto ao
	}
	aO = base.F64_copysign(float64(5e-324), g)
ap:
	G = aO
	goto e
ao:
	aO = g
	goto ap
an:
	G = base.F64_reinterpret_i64(r - 1)
	goto e
s:
	P = 0
	bY = m.G1
	if bY == 2 {
		goto aq
	}
	Q = w
	y = x
	z = 4
	A = 20
	at = P
	au = P
ar:
	b9 = m.G1
	if b9 == 2 {
		goto as
	}
	R = P
at:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	B = Q
	C = at
	T = au
av:
	cl = m.G1
	aw = 0
	if base.B2i32(cl == aw)|base.B2i32(R == aw) != 0 {
		goto aw
	}
	d = B
ax:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto f
	}
	if D&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	aA = D
	aB = ay
az:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aC = aA
	aD = aB
	aE = base.B2i32(cr&64 == 0)
aA:
	if aE != 0 {
		goto aB
	}
	aF = 1
aC:
	if aF != 0 {
		goto aD
	}
aE:
	cu = m.G1
	if cu == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = 1
	cE = m.G1
	if cE == aM {
		W = w
		X = x
		ae = H
		Y = aM
		goto d
	}
	e = aL
	goto t
aq:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = b3
	y = b8
	z = b4
	A = b5
	at = b6
	au = b7
	goto ar
h:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	aL = 0
	goto g
as:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	R = cf
	goto at
au:
	ch = m.G0
	S = ch - 16
	m.G0 = S
	av = 12
	ci = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+av)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	B = ck
	C = S
	T = S + av
	goto av
aw:
	ax = 1
	m.StepsLeft = b - 1
	cm = Fn4460(m, B, y, z, ax, A, T)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == ax {
		aH = B
		aI = z
		aJ = A
		aK = 0
		goto h
	}
	d = cm
	goto ax
ay:
	aC = z
	aD = A
	aE = y
	goto aA
f:
	E = int32(uint32(ay-12) >> 2)
	U = 127
	cq = base.B2i32(uint32(E) < uint32(U))
	if uint32(E) < uint32(U) {
		goto aG
	}
	az = U
aH:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = az<<19 | 1610612736
	aA = cq
	aB = E
	goto az
aG:
	az = E
	goto aH
aB:
	aF = co
	goto aC
aD:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(R == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = d
		aI = aC
		aJ = aD
		aK = aG
		goto h
	}
	goto aJ
aF:
	m.G0 = C + 16
	aL = d
	goto g
u:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = H
	V = base.B2i32(e == 0)
	goto v
w:
	if V != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cH&8 != 0 {
		goto c
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		W = e
		X = V
		ae = H
		Y = 2
		goto d
	}
	goto c
z:
	m.G0 = v + 16
	m.StepsLeft = b
	return e
}
func Fn6020(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aT, aU, aV, aW, aX, s, aY, aZ, a0, t, J, ag, a1, a2, a3 int32
	var a4, a5, a6, a7, u, a8, a9, ah, v, ba, ai, aj, bb, bc, bd, be int32
	var bf, K, bg, bh, c, ak, bi, bj, bk, bl, bm, bn, bo, h, bp, L int32
	var bq, br, al, am, N, bs, an, bt, bu, ao, bv, bw, i, bx, by, ap int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, bK, o, p int32
	var bL, bM, bN, bO, bP, bQ, O, bR, bS, bT, bU, bV, as, bW, w, x int32
	var bX, P, bY, bZ, b0, b1, b2, j, b3, b4, b5, b6, b7, b8, Q, y int32
	var z, A, at, au, b9, ca, cb, cc, cd, ce, cf, R, cg, ch, S, av int32
	var ci, cj, ck, B, C, T, cl, aw, ax, cm, cn, d, co, cp, ay, D int32
	var E, U, cq, az, aA, aB, cr, aC, aD, aE, aF, cs, aG, ct, cu, aH int32
	var aI, aJ, aK, cv, cw, cx, cy, cz, cA, k, cB, cC, cD, aL, aM, cE int32
	var e, cF, V, cG, cH, cI, cJ, cK, W, X, Y, cL, cM, cN, cO, cP int32
	var cQ, F, cR, cS, cT int32
	var cU, Z, cV, f, cW, cX, aa, ab, cY, ac, ad, aN, cZ, q, l, n float64
	var g, aO, aP, G, H, ae float64
	var r, af, aQ, aR, aS int64
	I = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	t = l0
	J = I
	ag = I
	Z = float64(0)
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	u = I
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	v = ag
n:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(u == ai) != 0 {
		goto o
	}
	n = Z
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	w = t
	x = J
	H = n
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(u == 1) != 0 {
		goto s
	}
	e = w
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	V = x
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
c:
	cK = m.G1
	if cK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cU = *(*float64)(unsafe.Add(a, uint32(s)+12))
	t = aY
	J = aZ
	ag = a0
	Z = cU
	goto j
d:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = W
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(F)+12)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	m.StepsLeft = b
	return 0
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto l
m:
	a9 = m.G0
	ah = a9 - 16
	m.G0 = ah
	v = ah
	goto n
o:
	aj = 0
	bb = m.G1
	if bb == 2 {
		goto A
	}
	c = t
	ak = aj
	f = float64(0)
B:
	bi = m.G1
	if bi == 2 {
		goto C
	}
	h = aj
D:
	bp = m.G1
	if bp != 0 {
		goto E
	}
	L = base.B2i32(c == 0)
F:
	bq = m.G1
	if bq == 0 {
		goto G
	}
	N = L
H:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(h == an) != 0 {
		goto I
	}
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	ao = N
L:
	bv = m.G1
	if bv == 0 {
		goto M
	}
	i = ao
N:
	bx = m.G1
	if bx == 0 {
		goto O
	}
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 1) != 0 {
		goto Q
	}
	aa = f
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	ab = aa
T:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto U
	}
	ac = ab
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
	ad = ac
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	aN = ad
ab:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 4) != 0 {
		goto ac
	}
	ar = c
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bU = m.G1
	if bU == 1 {
		W = t
		X = J
		ae = Z
		Y = 0
		goto d
	}
	n = l
	goto p
A:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cV = *(*float64)(unsafe.Add(a, uint32(K)+8))
	c = bg
	ak = bh
	f = cV
	goto B
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(O)+8)) = q
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	l = float64(0)
	goto a
C:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto D
E:
	L = ak
	goto F
G:
	if L == 0 {
		goto af
	}
ag:
	al = 0
	am = base.B2i32(c&1 == al)
	if am == al {
		goto ah
	}
	N = am
	goto H
af:
	br = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		ao = br
		goto L
	}
	goto ag
ah:
	l = base.F64_convert_i32_s(c >> 1)
	goto a
I:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = N
		q = f
		p = 0
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	i = bw&31 - 4
	goto N
O:
	switch i {
	case 0:
		goto ai
	case 1:
		ad = f
		goto X
	default:
		aN = f
		goto ab
	case 6:
	case 11:
		ab = f
		goto T
	}
	goto P
ai:
	cW = *(*float64)(unsafe.Add(a, uint32(c+12)))
	l = cW
	goto a
Q:
	m.StepsLeft = b - 1
	cX = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bz = m.G1
	if bz == ap {
		o = i
		q = f
		p = ap
		goto b
	}
	aa = cX
	goto R
S:
	l = aa
	goto a
U:
	m.StepsLeft = b - 1
	cY = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = i
		q = ab
		p = 2
		goto b
	}
	ac = cY
	goto V
W:
	l = ac
	goto a
Y:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		o = i
		q = ad
		p = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aq = 4
	m.StepsLeft = b - 1
	bI = Fn6094(m, c, aq, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = i
		q = aN
		p = aq
		goto b
	}
	ar = bI
	goto ad
ae:
	cZ = *(*float64)(unsafe.Add(a, uint32(ar+12)))
	l = cZ
	goto a
q:
	g = math.Float64frombits(uint64(0xfff0000000000000))
	if base.F64_eq(n, n)&base.F64_eq(g, g) == 0 {
		goto aj
	}
	r = base.I64_reinterpret_f64(n)
	af = base.I64_reinterpret_f64(g)
	if r != af {
		goto ak
	}
	aP = g
al:
	G = aP
e:
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	bW = *(*int32)(unsafe.Add(a, _consts[45]))
	w = as
	x = bW
	H = G
	goto r
aj:
	G = base.F64_add(n, g)
	goto e
ak:
	aQ = 9223372036854775807
	aR = af & aQ
	aS = r & aQ
	if aS == 0 {
		goto am
	}
	if base.B2i32(0 <= r^af)&base.B2i32(uint64(aS) <= uint64(aR)) == 0 {
		goto an
	}
	aP = base.F64_reinterpret_i64(r + 1)
	goto al
am:
	if aR == 0 {
		goto ao
	}
	aO = base.F64_copysign(float64(5e-324), g)
ap:
	G = aO
	goto e
ao:
	aO = g
	goto ap
an:
	G = base.F64_reinterpret_i64(r - 1)
	goto e
s:
	P = 0
	bY = m.G1
	if bY == 2 {
		goto aq
	}
	Q = w
	y = x
	z = 4
	A = 20
	at = P
	au = P
ar:
	b9 = m.G1
	if b9 == 2 {
		goto as
	}
	R = P
at:
	cg = m.G1
	if cg == 0 {
		goto au
	}
	B = Q
	C = at
	T = au
av:
	cl = m.G1
	aw = 0
	if base.B2i32(cl == aw)|base.B2i32(R == aw) != 0 {
		goto aw
	}
	d = B
ax:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d&3 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&31 != 26 {
		goto f
	}
	if D&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D & -131078
	aA = D
	aB = ay
az:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aC = aA
	aD = aB
	aE = base.B2i32(cr&64 == 0)
aA:
	if aE != 0 {
		goto aB
	}
	aF = 1
aC:
	if aF != 0 {
		goto aD
	}
aE:
	cu = m.G1
	if cu == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = 1
	cE = m.G1
	if cE == aM {
		W = w
		X = x
		ae = H
		Y = aM
		goto d
	}
	e = aL
	goto t
aq:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = b3
	y = b8
	z = b4
	A = b5
	at = b6
	au = b7
	goto ar
h:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aK
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 24
	aL = 0
	goto g
as:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	R = cf
	goto at
au:
	ch = m.G0
	S = ch - 16
	m.G0 = S
	av = 12
	ci = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+av)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	B = ck
	C = S
	T = S + av
	goto av
aw:
	ax = 1
	m.StepsLeft = b - 1
	cm = Fn4460(m, B, y, z, ax, A, T)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == ax {
		aH = B
		aI = z
		aJ = A
		aK = 0
		goto h
	}
	d = cm
	goto ax
ay:
	aC = z
	aD = A
	aE = y
	goto aA
f:
	E = int32(uint32(ay-12) >> 2)
	U = 127
	cq = base.B2i32(uint32(E) < uint32(U))
	if uint32(E) < uint32(U) {
		goto aG
	}
	az = U
aH:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = az<<19 | 1610612736
	aA = cq
	aB = E
	goto az
aG:
	az = E
	goto aH
aB:
	aF = co
	goto aC
aD:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(R == 1) != 0 {
		goto aI
	}
aJ:
	goto aE
aI:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ct = m.G1
	if ct == aG {
		aH = d
		aI = aC
		aJ = aD
		aK = aG
		goto h
	}
	goto aJ
aF:
	m.G0 = C + 16
	aL = d
	goto g
u:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = H
	V = base.B2i32(e == 0)
	goto v
w:
	if V != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cH&8 != 0 {
		goto c
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		W = e
		X = V
		ae = H
		Y = 2
		goto d
	}
	goto c
z:
	m.G0 = v + 16
	m.StepsLeft = b
	return e
}
func Fn6023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, d, L, N, O, P, Q, R, l, c, t int32
	var u, v, w, S, T, U, V, W, X, Y, n, Z, aa, h, x, y int32
	var ab, ac, o, p, i, f, j, q, r, ad, z, ae, af, A, ag, ah int32
	var ai, k, s, aj, ak, B, al, C, am, D, E, F, an, ao, ap, aq int32
	var ar, as, e, at, au, av int32
	g = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	l = l0
	c = l1
	t = l2
	u = g
	v = g
	w = g
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = g
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = c
	f = t
	j = u
	q = v
	r = w
h:
	ad = m.G1
	z = 0
	if base.B2i32(ad == z)|base.B2i32(n == z) != 0 {
		goto i
	}
	A = i
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	k = A
	s = j
l:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
	C = k
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
	c = R
	t = N
	u = O
	v = P
	w = Q
	goto d
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 24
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
	n = Y
	goto f
g:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	if c == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&8192 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = ab
	p = ac
b:
	i = p
	f = h
	j = o
	q = h + 12
	r = h + 8
	goto h
p:
	x = 0
	o = x
	p = x
	goto b
q:
	o = c + 12
	p = int32(uint32(y)>>15) & 127
	goto b
i:
	m.StepsLeft = b - 1
	ae = Fn6024(m, i, j, q, r)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = i
		E = j
		F = 0
		goto a
	}
	A = ae
	goto j
k:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = ai
	s = ah
	goto l
m:
	m.StepsLeft = b - 1
	ak = Fn5923(m, l, k, s, 0)
	a = m.M
	b = m.StepsLeft
	B = 1
	al = m.G1
	if al == B {
		D = k
		E = s
		F = B
		goto a
	}
	C = ak
	goto n
o:
	m.G0 = f + 16
	m.StepsLeft = b
	return C
}
func Fn6096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, k, l, t int32
	var e, u, J, ao, h, ap, aq, ar, as, at, au, av, v, aw, K, w int32
	var ax, ay, az, aA, aB, n, aC, aD, aE, aF, o, x, y, z, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, L, N, aO, aP, O, aQ, aR, aS, aT, aU int32
	var aV, aW, p, aX, aY, aZ, P, a0, b, a1, a2, Q, i, a3, A, B int32
	var R, q, a4, C, j, a5, D, S, a6, a7, E, T, a8, a9, F, U int32
	var ba, bb, V, r, G, H, W, bc, bd, f, I, X, be, Y, bf, bg int32
	var Z, aa, ab, ac, bh, bi, bj, bk, bl, bm, g, bn, bo, bp int32
	s = 0
	ad = m.G1
	if ad == 2 {
		goto g
	}
	k = l0
	l = l1
	t = l2
	e = l3
	u = s
	J = s
h:
	ao = m.G1
	if ao != 0 {
		goto i
	}
	h = 2
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	v = s
l:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(v == K) != 0 {
		goto m
	}
	b = u
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	I = l
	X = h
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 24
	m.StepsLeft = c
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = ai
	l = aj
	t = ak
	e = al
	u = am
	J = an
	goto h
i:
	h = J
	goto j
k:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto l
m:
	w = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	o = k
	x = e
	y = w
	z = w
u:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto v
	}
	L = w
w:
	if base.B2i32(aG == 0)|base.B2i32(L == 0) != 0 {
		goto x
	}
	O = o
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		Z = l
		aa = h
		ab = u
		ac = 0
		goto b
	}
	b = P
	goto n
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aC
	x = aD
	y = aE
	z = aF
	goto u
A:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = N
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	P = 0
	goto c
v:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	L = aN
	goto w
x:
	N = 0
	m.StepsLeft = c - 1
	aO = Fn8637(m, o, x, y, z, 10, N)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto A
	}
	O = aO
	goto y
z:
	P = O
	goto c
o:
	switch b - 2 {
	case 0, 8:
		R = h
		goto B
	default:
	}
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	A = h
	B = a2 & 31
e:
	if B != l {
		goto C
	}
	R = b
B:
	m.StepsLeft = c
	return R
C:
	q = 0
	a4 = m.G0
	C = a4 - 16
	if 174 < uint32(e) {
		goto D
	}
	j = e
E:
	if j == 0 {
		f = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(a5) <= uint32(j) {
		f = q
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	S = D + 20
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if a6&1 == 0 {
		goto F
	}
	E = S
G:
	T = int32(uint32(j) >> 9)
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(a8) <= uint32(T) {
		r = q
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(a9+T<<2)))
	if F == 0 {
		r = q
		goto f
	}
	U = F + 20
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if ba&1 != 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bb
I:
	r = V + j&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	G = 0
	if r == G {
		f = G
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if H == 0 {
		f = G
		goto a
	}
	W = H + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if bc&32 == 0 {
		f = W
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	f = bd
a:
	I = f
	X = A
	goto p
d:
	Q = 1
	i = base.I32_rotl(b, int32(31))
	if base.B2i32(uint32(i) <= 5)&(int32(base.Ui32(int32(43))>>(uint(i)%32))&Q) == 0 {
		A = i
		B = b&Q | 20
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[50])))
	A = i
	B = a3
	goto e
D:
	j = int32(uint32(e) >> 4)
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	E = a7
	goto G
H:
	V = U
	goto I
q:
	m.StepsLeft = c - 1
	Fn4040(m, k, t, I, b)
	a = m.M
	c = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		Z = I
		aa = X
		ab = b
		ac = Y
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6114(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, I, J, K, L, N, p, O, P, Q, q, r, y, R, S, T int32
	var U, V, W, X, d, Y, Z, f, g, h, aa, z, A, ab, ac, s int32
	var ad, ae, c, i, af, ag, j, ah, ai, B, aj, e, ak, al, am, an int32
	var C, t, D, ao, u, E, ap, aq, ar, as, at, au, F, av, aw, v int32
	var w, ax, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, H, aN, aO, aP, aQ, aR, k, l, n, aS, aT, aU, aV, aW int32
	var aX, x, aY, aZ, a0 int32
	o = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	q = l0
	r = o
	y = o
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	d = o
e:
	Y = m.G1
	if Y == 0 {
		goto f
	}
	g = q
	h = y
g:
	aa = m.G1
	z = 0
	if base.B2i32(aa == z)|base.B2i32(d == z) != 0 {
		goto h
	}
	s = r
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	c = g
	i = s
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	j = i
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	e = j
o:
	ak = m.G1
	if ak|e == 0 {
		u = c
		E = e
		goto p
	}
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
	C = c
r:
	t = C
	D = e
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	u = t
	E = D
p:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = O
	r = Q
	y = P
	goto c
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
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
	d = X
	goto e
f:
	Z = m.G0
	f = Z - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	g = f + 12
	h = f
	goto g
h:
	A = 1
	m.StepsLeft = b - 1
	ab = Fn6112(m, g, A)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == A {
		k = g
		l = r
		n = 0
		goto a
	}
	s = ab
	goto i
j:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = ae
	i = base.B2i32(s == 4)
	goto k
l:
	if i != 0 {
		t = c
		D = i
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	j = ag
	goto m
n:
	m.StepsLeft = b - 1
	ai = Fn6075(m, c, j)
	a = m.M
	b = m.StepsLeft
	B = 1
	aj = m.G1
	if aj == B {
		k = c
		l = j
		n = B
		goto a
	}
	e = ai
	goto o
q:
	m.StepsLeft = b - 1
	am = Fn6094(m, c, 4, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		k = c
		l = e
		n = 2
		goto a
	}
	C = am
	goto r
t:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
u:
	aq = m.G1
	if aq == 2 {
		goto x
	}
	v = u
	w = 16798879
y:
	ax = m.G1
	ay = m.G1
	if ay == 2 {
		goto z
	}
	G = 0
A:
	if base.B2i32(ax == 0)|base.B2i32(G == 0) != 0 {
		goto B
	}
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
E:
	aQ = m.G1
	if aQ == 1 {
		k = u
		l = E
		n = 3
		goto a
	}
	goto v
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	aw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = av
	w = aw
	goto y
F:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 8
	goto E
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto A
B:
	m.StepsLeft = b - 1
	Fn4037(m, v, w, 16787813)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, E, F, g, i int32
	var j, k, l, f, o, G, H, I, J, K, L, N, p, O, P, h int32
	var Q, q, R, S, b, T, r, s, U, V, W, X, Y, Z, aa, ab int32
	var d, ac, ad, ae int32
	var t, af, ag int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	k = l3
	l = l4
	f = l5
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
	h = o
f:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = h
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
	i = A
	j = B
	k = C
	l = D
	f = E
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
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
	h = P
	goto f
g:
	m.StepsLeft = e - 1
	R = Fn5868(m, h, 20, 40)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l
	*(*int32)(unsafe.Add(a, uint32(b+32))) = k
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = e
	return b
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, k, f int32
	var h, i, n, E, F, G, H, I, J, K, o, L, N, j, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag, ah, ai int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	k = l1
	f = l2
	h = l3
	i = l4
	n = l
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	o = l
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	j = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = j
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 24
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = y
	k = z
	f = A
	h = B
	i = C
	n = D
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
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 24
	m.StepsLeft = c
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto d
e:
	N = *(*int32)(unsafe.Add(a, uint32(g+204)))
	j = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn5868(m, j, 89, 60)
	a = m.M
	c = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	b = P
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 22784
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+52))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b+44))) = ai
	m.StepsLeft = c
	return b
}
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	T = Fn5868(m, i, 105, 40)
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
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = 16872869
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
	u = 16866700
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
	r = 16815997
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
	bd = Fn8728(m)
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
	bh = Fn4000(m, ar, p, q, r, k)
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
	bk = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	bl = *(*int32)(unsafe.Add(a, _consts[20]))
	I = bl
	J = d + 12
	K = bk
	goto an
ao:
	L = 1
	m.StepsLeft = b - 1
	bn = Fn8712(m, K, I, L, J)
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
func Fn6452(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, ae, af, k, ag, ah, E, ai int32
	var q, aj, h, l, n, ak, al, am, r, s, t, u, an, ao, ap, aq int32
	var ar, as, v, at, au, av int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	aj = m.G1
	if aj == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 2) != 0 {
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
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = u
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18074624 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18074624)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	ae = *(*int32)(unsafe.Add(a, uint32(D+16)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	k = af
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ah = Fn6451(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = ah
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16892237)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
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
	var s, aq, ar, as, at, au, H, av, aw, j, I, ax, ay, az, aA, aB int32
	var aC, aD, t, aE, aF, J, u, K, aG, aH, v, f, L, aI, N, aJ int32
	var O, P, g, h, Q, aK, R, aL, S, w, aM, aN, aO, aP, aQ, x int32
	var aR, aS, aT, i, T, U, aU, aV, aW, aX, aY, aZ, a0, V, a1, W int32
	var a2, k, l, a3, X, y, a4, a5, d, a6, z, Y, a7, Z, aa, a8 int32
	var a9, ba, bb, bc, bd, A, be, bf, bg, ab, bh, ac, B, bi, n, bj int32
	var ad, C, bk, bl, bm, bn, bo, o, bp, bq, br, bs, e, p, ae, D int32
	var bt, bu, bv, bw, bx, by, bz, E, bA, bB, q, bC, af, bD, bE, c int32
	var bF, F, bG, bH, ag, bI, bJ, ah, bK, ai, aj, ak, bL, bM, bN, bO int32
	var bP, bQ, r, bR, bS, bT, G, al, bU, am, bV, an, ao, bW, bX, bY int32
	var bZ, b0, b1, ap, b2, b3, b4 int32
	s = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	j = l0
	I = s
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	t = s
j:
	aE = m.G1
	if aE != 0 {
		goto k
	}
	aF = m.G0
	J = 16
	u = aF - J
	m.G0 = u
	K = j + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j+J))))
	if aG&1 == 0 {
		goto l
	}
	v = K
m:
	f = *(*int32)(unsafe.Add(a, uint32(v+16)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if f == 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	if L&31 == 5 {
		O = f
		goto n
	}
c:
	if L&8192 != 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	N = aI
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aJ
n:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(v+20)))
	g = P
	h = u
	Q = base.B2i32(P+1073741824 < 0)
q:
	aK = m.G1
	if Q|aK == 0 {
		goto r
	}
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(t == S) != 0 {
		goto s
	}
	ac = g
t:
	B = ac
u:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	n = B
w:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	am = n
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = av
	I = aw
	goto h
d:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ao
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = h
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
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
	t = aD
	goto j
k:
	g = j
	h = I
	Q = s
	goto q
l:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	v = aH
	goto m
o:
	N = f + 12
	goto p
r:
	R = 1
	B = g<<(uint(R)%32) | R
	goto u
s:
	w = 0
	aM = m.G1
	if aM == 2 {
		goto A
	}
	i = g
	T = w
	U = w
B:
	aU = m.G1
	if aU == 2 {
		goto C
	}
	V = w
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	k = T
	l = U
F:
	a3 = m.G1
	X = 0
	if base.B2i32(a3 == X)|base.B2i32(V == X) != 0 {
		goto G
	}
	d = k
H:
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = m.G1
	if bh == 1 {
		an = g
		ao = 0
		goto d
	}
	ac = ab
	goto t
A:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	i = aR
	T = aS
	U = aT
	goto B
J:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	ab = 0
	goto e
C:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto D
E:
	W = i >> 31
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = a2
	l = W ^ i - W
	goto F
G:
	y = 1
	m.StepsLeft = b - 1
	a4 = Fn3252(m, k, y, y)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == y {
		goto J
	}
	d = a4
	goto H
I:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&16384 != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = l
	Z = z
	aa = 1
L:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aa
	if i < 0 {
		goto M
	}
N:
	ab = d
	goto e
K:
	Y = z&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Z = Y
	aa = l
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z & -8193
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	n = h + 8
	goto w
x:
	ad = 2
	C = 0
	bk = m.G1
	if bk == ad {
		goto O
	}
	e = ad
	p = n
	ae = C
	D = C
P:
	bt = m.G1
	if bt == 2 {
		goto Q
	}
	E = C
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	q = ae
T:
	bC = m.G1
	af = 0
	if base.B2i32(bC == af)|base.B2i32(E == af) != 0 {
		goto U
	}
	c = q
V:
	bF = m.G1
	if bF != 0 {
		goto W
	}
	F = base.B2i32(e <= 0)
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
Z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(E == 1) != 0 {
		goto aa
	}
ab:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
a:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 1
	bU = m.G1
	if bU == al {
		an = n
		ao = al
		goto d
	}
	am = G
	goto y
O:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	br = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = bp
	p = bs
	ae = bq
	D = br
	goto P
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ak
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	G = 0
	goto b
Q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	E = bz
	goto R
S:
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	q = bB
	goto T
U:
	m.StepsLeft = b - 1
	bD = Fn3063(m, q, e)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ai = q
		aj = D
		ak = 0
		goto f
	}
	c = bD
	goto V
W:
	F = D
	goto X
Y:
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, p, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bI = m.G1
	if bI == ag {
		ai = c
		aj = F
		ak = ag
		goto f
	}
	goto ab
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah&-4161537 | e<<15
	G = c
	goto b
ad:
	G = c
	goto b
z:
	m.G0 = h + 16
	m.StepsLeft = b
	return am
}
func Fn6529(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, z, A, B, C, o, D, E, F, c, p, s, G, H, I int32
	var J, K, L, N, d, O, P, t, e, Q, u, R, S, i, T, v int32
	var U, V, j, W, X, Y, k, Z, aa, ab, w, ac, l, q, ad, ae int32
	var af, x, ag, f, g, h, ah, ai, aj, ak, al, am, r, an, ao, ap int32
	n = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	p = n
	s = n
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	d = n
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	e = s
g:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(d == u) != 0 {
		goto h
	}
i:
	S = m.G1
	if S != 0 {
		goto j
	}
	i = c + 4
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 1) != 0 {
		goto l
	}
m:
	V = m.G1
	if V != 0 {
		goto n
	}
	j = c + 8
o:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 2) != 0 {
		goto p
	}
q:
	Y = m.G1
	if Y != 0 {
		goto r
	}
	k = c + 12
s:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	ab = m.G1
	if ab == 0 {
		goto v
	}
	l = c
	q = k
w:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(d == 4) != 0 {
		goto x
	}
y:
	af = m.G1
	if af == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = D
	p = E
	s = F
	goto c
a:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = h
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	d = N
	goto e
f:
	P = m.G0
	t = P - 16
	m.G0 = t
	e = t
	goto g
h:
	m.StepsLeft = b - 1
	Fn4520(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		f = c
		g = p
		h = 0
		goto a
	}
	goto i
j:
	i = p
	goto k
l:
	m.StepsLeft = b - 1
	Fn4520(m, i)
	a = m.M
	b = m.StepsLeft
	v = 1
	U = m.G1
	if U == v {
		f = c
		g = i
		h = v
		goto a
	}
	goto m
n:
	j = i
	goto o
p:
	m.StepsLeft = b - 1
	Fn4520(m, j)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		f = c
		g = j
		h = 2
		goto a
	}
	goto q
r:
	k = j
	goto s
t:
	m.StepsLeft = b - 1
	Fn4520(m, k)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		f = c
		g = k
		h = 3
		goto a
	}
	goto u
v:
	w = c + 16
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	l = w
	q = e + 12
	goto w
x:
	m.StepsLeft = b - 1
	Fn4520(m, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		f = l
		g = q
		h = 4
		goto a
	}
	goto y
z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != ag {
		goto B
	}
C:
	m.G0 = e + 16
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	goto C
}
func Fn6537(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ai, aj, ak, al, am, j, an, ao, ap, aq, v, D, E, F, ar int32
	var as, at, au, av, aw, ax, w, ay, G, H, I, g, k, l, az, J int32
	var K, aA, aB, d, aC, L, x, aD, n, aE, aF, aG, aH, aI, o, aJ int32
	var aK, aL, aM, c, e, h, N, aN, aO, aP, aQ, aR, aS, aT, y, aU int32
	var f, aV, aW, O, P, Q, p, q, aX, z, R, aY, S, aZ, a0, a1 int32
	var T, a2, U, r, s, a3, a4, A, a5, V, a6, a7, W, X, Y, Z int32
	var a8, a9, ba, bb, bc, bd, t, be, bf, bg, aa, ab, bh, B, bi, C int32
	var bj, ac, bk, ad, bl, bm, ae, bn, bo, af, ag, ah, bp, bq, br, bs int32
	var bt, bu, u, bv, bw, bx int32
	i = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	v = l0
	D = i
	E = i
	F = i
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	w = i
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	I = D
	g = E
k:
	k = I
	l = F
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(w == J) != 0 {
		goto l
	}
	d = k
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
	x = l
o:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(w == 1) != 0 {
		goto p
	}
	B = x
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
s:
	bm = m.G1
	if bm == 0 {
		goto t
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
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = an
	D = aq
	E = ao
	F = ap
	goto g
c:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ag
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
	w = ax
	goto i
j:
	G = m.G0
	H = G - 16
	m.G0 = H
	I = G
	g = H
	goto k
l:
	K = 0
	m.StepsLeft = b - 1
	aA = Fn6534(m, v, K)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		af = k
		ag = l
		ah = K
		goto c
	}
	d = aA
	goto m
n:
	L = base.B2i32(d == 2)
	if d == 2 {
		k = d
		l = L
		goto b
	}
	x = L
	goto o
p:
	n = 0
	aE = m.G1
	if aE == 2 {
		goto u
	}
	c = d
	e = 18074828
	h = n
	N = n
v:
	aN = m.G1
	if aN == 2 {
		goto w
	}
	y = n
x:
	aU = m.G1
	if aU != 0 {
		goto y
	}
	f = base.B2i32(c == 0)
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	Q = n
	p = h
	q = f
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
D:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(y == S) != 0 {
		goto E
	}
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	r = p
	s = q
a:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	A = e
K:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(y == 1) != 0 {
		goto L
	}
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	bh = m.G1
	if bh == ab {
		af = d
		ag = x
		ah = ab
		goto c
	}
	B = aa
	goto q
u:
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
	c = aJ
	e = aK
	h = aM
	N = aL
	goto v
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = Z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = X
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	aa = 0
	goto d
w:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	y = aT
	goto x
y:
	f = N
	goto z
A:
	if f != 0 {
		r = h
		s = f
		goto a
	}
	if c&3 != 0 {
		r = h
		s = f
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		r = h
		s = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	P = O & -2
	Q = P
	p = O
	q = P
	goto B
C:
	z = Q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == z {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if R != 0 {
		z = R
		goto O
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, q, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		W = e
		X = p
		Y = q
		Z = 0
		goto e
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	T = c + 20
	if p&1 != 0 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a2
Q:
	aa = U
	goto d
P:
	U = T
	goto Q
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	A = a4
	goto K
L:
	m.StepsLeft = b - 1
	Fn4020(m, c, A)
	a = m.M
	b = m.StepsLeft
	V = 1
	a6 = m.G1
	if a6 == V {
		W = A
		X = r
		Y = s
		Z = V
		goto e
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ac
	bk = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	ad = bk + 144
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	bl = base.B2i32(C == 0)
	if C == 0 {
		k = bl
		l = ad
		goto b
	}
S:
	goto s
R:
	bj = *(*int32)(unsafe.Add(a, uint32(B+8)))
	*(*int32)(unsafe.Add(a, _consts[41])) = bj
	goto S
t:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	bn = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+144)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bo
}
func Fn6561(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ao, ap, aq, ar, as, E, at, au, f, F, av, aw, ax, ay, az int32
	var aA, aB, d, aC, aD, s, G, aE, c, H, aF, I, aG, J, aH, aI int32
	var aJ, aK, aL, aM, aN, e, aO, aP, aQ, aR, aS, aT, aU, K, aV, L int32
	var N, aW, O, aX, aY, P, aZ, a0, a1, a2, a3, a4, Q, a5, a6, a7 int32
	var a8, a9, t, ba, l, bb, bc, R, bd, be, bf, bg, bh, S, bi, bj int32
	var g, T, bk, bl, bm, bn, bo, bp, bq, U, br, bs, u, bt, V, bu int32
	var bv, W, bw, bx, by, bz, bA, bB, bC, X, bD, bE, bF, Y, Z, bG int32
	var v, bH, bI, n, h, bJ, aa, bK, bL, bM, bN, bO, w, bP, bQ, bR int32
	var o, x, y, bS, bT, bU, bV, bW, bX, bY, bZ, ab, ac, b0, b1, ad int32
	var b2, b3, b4, b5, b6, b7, b8, z, b9, ca, cb, ae, cc, p, cd, ce int32
	var cf, cg, ch, ci, cj, ck, A, cl, cm, cn, co, cp, cq, cr, cs, af int32
	var ct, cu, cv, cw, cx, cy, cz, ag, cA, cB, cC, cD, cE, cF, cG, B int32
	var ah, cH, cI, cJ, cK, cL, cM, cN, cO, q, cP, cQ, cR, cS, cT, cU int32
	var cV, C, cW, ai, cX, cY, D, cZ, aj, c0, c1, ak, al, c2, c3, c4 int32
	var c5, c6, am, c7, c8, c9, da, db, dc, dd, i, j, k, de, df, dg int32
	var dh, di, dj, an, dk, dl, dm int32
	r = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	f = l0
	F = r
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	d = r
i:
	aC = m.G1
	if aC != 0 {
		goto j
	}
	aD = m.G0
	s = aD - 16
	m.G0 = s
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	aE = *(*int32)(unsafe.Add(a, uint32(G+12)))
	c = s
	H = base.B2i32(aE == 0)
k:
	aF = m.G1
	I = 0
	if H&base.B2i32(aF == I) == I {
		goto l
	}
	B = f
	ah = c
m:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 4) != 0 {
		goto n
	}
o:
	dd = m.G1
	if dd == 0 {
		goto p
	}
	m.StepsLeft = b
	return
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	au = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = at
	F = au
	goto g
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = k
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(an))) = i
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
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
	d = aB
	goto i
j:
	c = F
	H = r
	goto k
l:
	aG = m.G1
	J = 0
	if base.B2i32(aG == J)|base.B2i32(d == J) != 0 {
		goto q
	}
	l = f
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	v = l
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	n = v
	h = c
x:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
	p = n
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	cG = m.G1
	if cG == 0 {
		goto C
	}
	B = p
	ah = h
	goto m
q:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	e = f
E:
	aO = m.G1
	if aO == 2 {
		goto F
	}
	K = 0
G:
	aV = m.G1
	L = 0
	if base.B2i32(aV == L)&base.B2i32(L <= e+1073741824) != 0 {
		goto H
	}
	aW = m.G1
	O = 0
	if base.B2i32(aW == O)|base.B2i32(K == O) != 0 {
		goto I
	}
	P = e
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		i = f
		j = c
		k = 0
		goto a
	}
	l = t
	goto r
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto E
L:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + Q
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = e
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
	t = 0
	goto b
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	K = aU
	goto G
H:
	N = 1
	t = e<<(uint(N)%32) | N
	goto b
I:
	m.StepsLeft = b - 1
	aX = Fn3269(m, e)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto L
	}
	P = aX
	goto J
K:
	t = P
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	goto t
u:
	R = 0
	bd = m.G1
	if bd == 2 {
		goto M
	}
	g = 16794171
	T = R
N:
	bk = m.G1
	if bk == 2 {
		goto O
	}
	U = R
P:
	br = m.G1
	if br == 0 {
		goto Q
	}
	u = T
R:
	bt = m.G1
	V = 0
	if base.B2i32(bt == V)|base.B2i32(U == V) != 0 {
		goto S
	}
	W = g
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = 1
	bG = m.G1
	if bG == Z {
		i = l
		j = c
		k = Z
		goto a
	}
	v = Y
	goto v
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = bi
	T = bj
	goto N
V:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = g
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = u
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	Y = 0
	goto c
O:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	U = bq
	goto P
Q:
	m.StepsLeft = b - 1
	bs = Fn9840(m, g)
	a = m.M
	b = m.StepsLeft
	u = bs
	goto R
S:
	m.StepsLeft = b - 1
	bu = Fn7551(m, g, u)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto V
	}
	W = bu
	goto T
U:
	Y = W
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	n = c + 4
	h = bI
	goto x
y:
	aa = 2
	bK = m.G1
	if bK == aa {
		goto W
	}
	o = aa
	x = n
	y = h
X:
	bS = m.G1
	bT = m.G1
	if bT == 2 {
		goto Y
	}
	ab = 0
Z:
	if base.B2i32(bS == 0)|base.B2i32(ab == 0) != 0 {
		goto aa
	}
	ad = o
ab:
	b2 = m.G1
	if b2 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		i = n
		j = h
		k = 2
		goto a
	}
	p = ae
	goto z
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	o = bP
	x = bQ
	y = bR
	goto X
ad:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ac
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	ae = 0
	goto d
Y:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ab = bZ
	goto Z
aa:
	ac = 0
	m.StepsLeft = b - 1
	b0 = Fn6086(m, o, x, y, ac)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ad
	}
	ad = b0
	goto ab
ac:
	ae = ad
	goto d
A:
	ce = m.G1
	if ce == 2 {
		goto ae
	}
	A = p
af:
	cl = m.G1
	cm = m.G1
	if cm == 2 {
		goto ag
	}
	af = 0
ah:
	if base.B2i32(cl == 0)|base.B2i32(af == 0) != 0 {
		goto ai
	}
aj:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
al:
	cF = m.G1
	if cF == 1 {
		i = p
		j = h
		k = 3
		goto a
	}
	goto B
ae:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	A = ck
	goto af
am:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + ag
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = A
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + ag
	goto al
ag:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	af = cs
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4134(m, A, 6, 10)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cI = m.G1
	if cI == 2 {
		goto an
	}
	q = B
ao:
	cP = m.G1
	if cP == 2 {
		goto ap
	}
	C = 0
aq:
	cW = m.G1
	ai = 0
	if base.B2i32(cW == ai)|base.B2i32(C == ai) != 0 {
		goto ar
	}
	D = q
as:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(C == 1) != 0 {
		goto at
	}
au:
	c1 = m.G1
	if c1 == 0 {
		goto av
	}
aw:
	dc = m.G1
	if dc == 1 {
		i = B
		j = ah
		k = 4
		goto a
	}
	goto o
an:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	q = cO
	goto ao
e:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = al
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + am
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ak
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + am
	goto aw
ap:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	C = cV
	goto aq
ar:
	m.StepsLeft = b - 1
	cX = Fn4129(m, q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ak = q
		al = 0
		goto e
	}
	D = cX
	goto as
at:
	m.StepsLeft = b - 1
	Fn9754(m, D)
	a = m.M
	b = m.StepsLeft
	aj = 1
	c0 = m.G1
	if c0 == aj {
		ak = D
		al = aj
		goto e
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, G, H, I, J, e, K, L, N, O, P, u, c, f, v int32
	var w, Q, R, S, T, U, V, W, i, X, x, y, o, Y, z, d int32
	var A, B, Z, aa, j, k, ab, ac, g, ad, C, ae, af, p, ag, ah int32
	var l, ai, D, aj, E, ak, al, q, am, an, ao, r, ap, aq, s, t int32
	var ar, as, at, au, av, aw, h, ax, ay, az int32
	n = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	u = l0
	c = l1
	f = l2
	v = n
	w = n
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	i = n
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	y = u
	o = v
g:
	Y = m.G1
	if o != 0 {
		goto h
	}
	z = 1
i:
	if z != 0 {
		goto j
	}
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	u = K
	c = L
	f = N
	v = O
	w = P
	goto c
a:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = t
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 20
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
	i = W
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x
	o = base.B2i32(c == x)
	goto g
h:
	z = Y
	goto i
j:
	d = y
	A = o
	B = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z == 0 {
		goto n
	}
	j = A
	k = B
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
	g = j
q:
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(i == C) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		E = g
		goto t
	}
	p = g
u:
	ag = m.G1
	if ag == 0 {
		goto v
	}
	l = p
w:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	E = l
t:
	ak = m.G1
	if ak == 0 {
		goto z
	}
	q = E
A:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	ao = m.G1
	if ao == 0 {
		goto D
	}
E:
	goto k
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	j = d - 4
	k = base.B2i32(aa != 1)
	goto o
p:
	if k != 0 {
		p = j
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	g = ac
	goto q
r:
	m.StepsLeft = b - 1
	Fn6617(m, f, g)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		s = g
		t = 0
		goto a
	}
	goto s
v:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	l = ah
	goto w
x:
	m.StepsLeft = b - 1
	Fn4515(m, f, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		s = l
		t = D
		goto a
	}
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(d-12)))
	q = al
	goto A
B:
	m.StepsLeft = b - 1
	Fn4515(m, f, q)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		s = q
		t = 2
		goto a
	}
	goto C
D:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = base.B2i32(c != r)
	if c != r {
		d = r
		A = ap
		B = k
		goto m
	}
	goto E
l:
	m.StepsLeft = b
	return 0
}
func Fn6627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, L, N, O, P, Q, e, R, S, T, U, V, v, d, w, x int32
	var y, W, X, Y, Z, aa, ab, ac, z, ad, A, ae, B, C, n, D int32
	var af, E, F, c, G, H, ag, o, I, J, p, ah, h, f, q, i int32
	var ai, r, s, j, k, aj, K, ak, al, t, u, am, an, ao, ap, aq int32
	var ar, as, at, au, g, av, aw, ax int32
	l = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	v = l0
	d = l1
	w = l2
	x = l
	y = l
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	z = l
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	n = v
	D = w
g:
	af = m.G1
	if n != 0 {
		goto h
	}
	E = 1
i:
	if E != 0 {
		goto j
	}
k:
	ao = m.G1
	if ao == 0 {
		goto l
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
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = R
	d = S
	w = T
	x = V
	y = U
	goto c
m:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 20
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
	z = ac
	goto e
f:
	A = d + 9
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ae != 1 {
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		n = base.B2i32(C == d)
		D = C
		goto g
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	m.StepsLeft = b
	return B
h:
	E = af
	goto i
j:
	F = n
	c = D
	G = x
	H = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = m.G1
	if ag == 0 {
		goto o
	}
	h = F
	f = c
	q = G
	i = H
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
	j = q
	k = i
r:
	aj = m.G1
	K = 0
	if base.B2i32(aj == K)|base.B2i32(z == K) != 0 {
		goto s
	}
t:
	al = m.G1
	if al == 0 {
		goto u
	}
v:
	t = j
	u = k
a:
	am = m.G1
	if am == 0 {
		goto w
	}
x:
	goto k
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	I = 4
	J = c + I
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(o+I))) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	h = c
	f = o
	q = p
	i = base.B2i32(ah != 1)
	goto p
q:
	if i != 0 {
		t = q
		u = i
		goto a
	}
	r = h - 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		t = s
		u = r
		goto a
	}
	j = s
	k = r
	goto r
s:
	m.StepsLeft = b - 1
	Fn6628(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto m
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn4615(m, h-12)
	a = m.M
	b = m.StepsLeft
	an = base.B2i32(d != f)
	if d != f {
		F = an
		c = f
		G = t
		H = u
		goto n
	}
	goto x
l:
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 2
}
func Fn6705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, F, G, H, I, J, k, K, L, l, n, N, O, P, Q, R int32
	var S, T, o, U, p, q, r, c, e, V, g, f, h, s, t, W int32
	var X, Y, Z, aa, i, u, ab, v, w, x, y, z, ac, A, ad, ae int32
	var af, ag, B, ah, ai, C, aj, ak, D, j, al, am, an, ao, ap, aq int32
	var ar, E, as, at, au int32
	d = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	l = d
	n = d
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	o = d
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	r = d
	c = l
	e = n
h:
	V = m.G1
	if V == 0 {
		goto i
	}
j:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(o == C) != 0 {
		goto k
	}
l:
	ak = m.G1
	if ak != 0 {
		goto m
	}
	D = 1
n:
	j = D
a:
	al = m.G1
	if al == 0 {
		goto o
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
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = K
	n = L
	goto d
p:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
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
	o = T
	goto f
g:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	r = base.B2i32(q == p)
	c = p
	e = q
	goto h
i:
	if r != 0 {
		j = c
		goto a
	}
	g = l0 + 248
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 1 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == f {
		goto r
	}
	s = h
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if f != h {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if t != 0 {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	u = i + 244
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(int64(ab) | int64(int32(1)<<(uint(Z)%32)))
	v = *(*int32)(unsafe.Add(a, uint32(i+228)))
	if v == 0 {
		goto v
	}
	y = v
w:
	z = y + 16
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ac | 4
b:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(e+24)))
	B = ag + 16
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah | 4
	goto j
r:
	s = l1
	goto s
t:
	W = *(*int32)(unsafe.Add(a, uint32(t+28)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+320))) = uint8(Y)
	goto u
v:
	w = *(*int32)(unsafe.Add(a, uint32(i+232)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if x == 0 {
		goto b
	}
	y = x
	goto w
x:
	ad = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+320))) = uint8(af)
	goto y
k:
	m.StepsLeft = b - 1
	Fn8082(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto p
	}
	goto l
m:
	D = c
	goto n
o:
	m.StepsLeft = b
	return j
}
func Fn6708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, R, S, T, U, V, e, W, X, Y, Z, aa, c, g, x, y int32
	var z, ab, ac, ad, ae, af, ag, ah, A, ai, n, B, aj, ak, al, C int32
	var D, E, F, o, h, p, q, r, am, s, an, G, H, ao, ap, t int32
	var i, aq, I, J, ar, as, at, au, av, j, aw, ax, ay, az, k, u int32
	var v, K, aA, aB, aC, aD, aE, aF, aG, L, aH, aI, w, aJ, N, aK int32
	var aL, O, aM, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV, P, aW, Q int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, a8 int32
	d = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	c = l0
	g = l1
	x = d
	y = d
	z = d
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	A = d
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	o = c
	h = x
	p = y
	q = z
	r = d
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	s = o
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	i = s
n:
	aq = m.G1
	I = 0
	if base.B2i32(aq == I)|base.B2i32(A == I) != 0 {
		goto o
	}
	Q = i
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
a:
	aY = m.G1
	if aY == 0 {
		goto r
	}
b:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = W
	g = aa
	x = X
	y = Y
	z = Z
	goto f
t:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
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
	A = ah
	goto h
i:
	n = c + 48
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+52)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+44))))
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(c+C)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(E+C))) = D
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(B == 0)
	h = B
	p = ak
	q = al
	r = aj
	goto j
u:
	m.StepsLeft = b - 1
	Fn9849(m, F)
	a = m.M
	b = m.StepsLeft
	goto v
k:
	if o != 0 {
		goto b
	}
	s = base.B2i32(g == 0)
	goto l
m:
	if s != 0 {
		goto a
	}
	G = 0
	if r < G {
		t = G
		goto c
	}
	H = r & 16777215
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	if ao <= H {
		t = 0
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[56])))
	t = ap
c:
	i = t
	goto n
o:
	J = 0
	ar = m.G1
	if ar == 2 {
		goto w
	}
	k = h
	u = p
	v = i
	K = J
x:
	aA = m.G1
	if aA == 2 {
		goto y
	}
	L = J
z:
	aH = m.G1
	if aH == 0 {
		goto A
	}
	w = K
B:
	aJ = m.G1
	N = 0
	if base.B2i32(aJ == N)|base.B2i32(L == N) != 0 {
		goto C
	}
	O = k
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aW = m.G1
	if aW == 1 {
		goto t
	}
	Q = P
	goto p
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	az = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aw
	u = ax
	v = ay
	K = az
	goto x
F:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	P = 0
	goto d
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	L = aG
	goto z
A:
	aI = *(*int32)(unsafe.Add(a, _consts[38]))
	w = aI
	goto B
C:
	m.StepsLeft = b - 1
	aK = Fn7527(m, w, k, u, v)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto F
	}
	O = aK
	goto D
E:
	P = O
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	goto a
r:
	m.StepsLeft = b - 1
	Fn9849(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	m.StepsLeft = b
	return q & 1
}
func Fn6793(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, k, ae, af, E, ag, q, ah int32
	var h, l, n, ai, aj, ak, r, s, t, u, al, am, an, ao, ap, aq int32
	var v, ar, as, at int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ah = m.G1
	if ah == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	ak = m.G1
	if ak == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18076136 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18076136)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	k = D + 4
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn3274(m, k, 624, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	E = 1
	ag = m.G1
	if ag == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = af
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16916944)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, P, Q, R, S, T, t, U, V, W, C, e, h, X, Y, Z int32
	var aa, ab, ac, ad, f, ae, g, af, ag, D, ah, ai, E, c, aj, i int32
	var ak, al, am, an, ao, j, ap, aq, ar, as, k, u, F, G, at, au int32
	var av, aw, ax, ay, az, H, aA, aB, aC, v, w, aD, I, aE, aF, J int32
	var aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, aP, K, L, aQ, d, aR int32
	var x, aS, N, aT, aU, O, n, aV, aW, aX, y, aY, aZ, o, a0, a1 int32
	var a2, z, a3, p, q, r, s, a4, a5, a6, a7, a8, a9, A, ba, bb int32
	var bc int32
	B = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	C = l0
	e = l1
	h = B
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	f = B
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	g = base.B2i32(e&1 == 0)
i:
	af = m.G1
	if g|af != 0 {
		goto j
	}
	c = e >> 1
k:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	d = g
m:
	aR = m.G1
	if aR != 0 {
		goto n
	}
	x = base.B2i32(c == 0)
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	n = x
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	y = c
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
	o = d
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	z = o
b:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 12
	T = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	C = U
	e = W
	h = V
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	f = ad
	goto g
h:
	g = C
	goto i
j:
	ag = m.G1
	D = 0
	if base.B2i32(ag == D)|base.B2i32(f == D) != 0 {
		goto z
	}
	E = e
A:
	c = E
	goto k
z:
	m.StepsLeft = b - 1
	ah = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = g
		q = e
		r = h
		s = 0
		goto a
	}
	E = ah
	goto A
l:
	i = 0
	ak = m.G1
	if ak == 2 {
		goto B
	}
	k = i
	u = c
	F = i
	G = i
C:
	at = m.G1
	if at == 2 {
		goto D
	}
	H = i
E:
	aA = m.G1
	if aA == 0 {
		goto F
	}
	v = F
	w = G
G:
	aD = m.G1
	I = 0
	if base.B2i32(aD == I)|base.B2i32(H == I) != 0 {
		goto H
	}
	J = k
I:
	aG = m.G1
	if aG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = 1
	aQ = m.G1
	if aQ == L {
		p = g
		q = c
		r = h
		s = L
		goto a
	}
	d = K
	goto m
B:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = ap
	u = aq
	F = as
	G = ar
	goto C
K:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	K = 0
	goto c
D:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = az
	goto E
F:
	aB = *(*int32)(unsafe.Add(a, _consts[57]))
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	v = aC
	w = aB
	goto G
H:
	m.StepsLeft = b - 1
	aE = Fn7527(m, v, k, u, w)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto K
	}
	J = aE
	goto I
J:
	K = J
	goto c
n:
	x = h
	goto o
p:
	if x != 0 {
		z = d
		goto b
	}
	N = d + 16
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aT&32 != 0 {
		goto L
	}
	O = N
M:
	n = O
	goto q
L:
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aU
	goto M
r:
	m.StepsLeft = b - 1
	aW = Fn6775(m, n, c, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		p = d
		q = c
		r = n
		s = 2
		goto a
	}
	y = aW
	goto s
t:
	if y == 0 {
		z = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[58]))
	o = aZ
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16847984, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = o
		q = y
		r = n
		s = 3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return z
}
func Fn6824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, K, L, N, O, P, o, Q, R, S, c, h, x, T, U, V int32
	var W, X, Y, Z, d, aa, e, ab, ac, i, j, y, z, ad, A, ae int32
	var af, ag, B, f, ah, C, ai, aj, D, ak, al, am, an, g, ao, ap int32
	var aq, E, ar, F, as, at, au, av, aw, p, ax, ay, az, q, r, s int32
	var aA, aB, aC, aD, aE, aF, aG, t, aH, G, aI, aJ, u, aK, H, aL int32
	var aM, I, J, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV, aW, aX, k int32
	var l, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6 int32
	_ = aj
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	h = l1
	x = n
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	d = n
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	e = base.B2i32(c == 0)
i:
	ab = m.G1
	ac = m.G1
	if ac != 0 {
		goto j
	}
	if e != 0 {
		g = e
		goto b
	}
	if c&3 != 0 {
		g = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&2048 != 0 {
		g = i
		goto b
	}
	j = i
	y = base.B2i32(i&16415 != 16389)
k:
	if y != 0 {
		goto l
	}
	z = 1
m:
	if z != 0 {
		goto n
	}
	f = j
o:
	ah = m.G1
	if f&1073741824 != 0 {
		goto p
	}
	C = 1
q:
	if C == 0 {
		E = f
		goto r
	}
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	g = f
b:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	E = g
r:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 3) != 0 {
		goto y
	}
z:
	aX = m.G1
	if aX == 0 {
		goto A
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
	o = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = Q
	h = R
	x = S
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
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
	d = Z
	goto g
h:
	e = x
	goto i
j:
	j = e
	y = n
	goto k
l:
	z = ab
	goto m
n:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(d == A) != 0 {
		goto B
	}
C:
	af = m.G1
	if af != 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ag
E:
	f = B
	goto o
B:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		k = j
		l = 0
		goto a
	}
	goto C
D:
	B = j
	goto E
p:
	C = ah
	goto q
s:
	m.StepsLeft = b - 1
	aj = Fn7890(m, c, h)
	a = m.M
	b = m.StepsLeft
	D = 1
	ak = m.G1
	if ak == D {
		k = f
		l = D
		goto a
	}
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am | an&-1073741824
	m.StepsLeft = b
	return c
v:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		k = g
		l = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	F = 0
	as = m.G1
	if as == 2 {
		goto F
	}
	q = c
	r = F
	s = 839950
G:
	aA = m.G1
	if aA == 2 {
		goto H
	}
	t = F
I:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(t == G) != 0 {
		goto J
	}
	u = r
K:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto L
	}
M:
	aM = m.G1
	if aM == 0 {
		goto N
	}
O:
	aW = m.G1
	if aW == 1 {
		k = E
		l = 3
		goto a
	}
	goto z
F:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = ax
	r = az
	s = ay
	goto G
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 12
	goto O
H:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	t = aG
	goto I
J:
	m.StepsLeft = b - 1
	aI = Fn7538(m, 16890247)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		I = r
		J = 0
		goto c
	}
	u = aI
	goto K
L:
	m.StepsLeft = b - 1
	Fn4121(m, u, q, s)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		I = u
		J = H
		goto c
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
func Fn6883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ai, aj, ak, al, am, h, an, ao, ap, aq, i, d, J, K, ar int32
	var as, at, au, av, aw, ax, j, ay, az, w, L, k, x, aA, N, y int32
	var aB, aC, aD, aE, aF, f, aG, aH, aI, aJ, aK, aL, z, l, n, o int32
	var O, P, aM, aN, aO, aP, aQ, aR, aS, A, aT, aU, B, Q, aV, aW int32
	var aX, p, q, C, aY, R, S, aZ, a0, e, a1, a2, T, r, s, D int32
	var a3, U, V, W, a4, X, Y, Z, aa, a5, ab, a6, a7, ac, ad, ae int32
	var af, a8, a9, ba, bb, bc, bd, g, be, bf, bg, ag, bh, c, bi, t int32
	var bj, bk, ah, bl, bm, E, bn, bo, bp, bq, br, F, G, H, I, bs int32
	var bt, bu, bv, bw, bx, u, by, bz, bA int32
	v = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	i = l0
	d = l1
	J = v
	K = v
h:
	ar = m.G1
	if ar == 2 {
		goto i
	}
	j = v
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	k = J
	x = K
l:
	aA = m.G1
	N = 0
	if base.B2i32(aA == N)|base.B2i32(j == N) != 0 {
		goto m
	}
	c = i
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	t = k
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
b:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	E = d
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
w:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
a:
	br = m.G1
	if br == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = an
	d = aq
	J = ao
	K = ap
	goto h
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = I
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = x
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	m.StepsLeft = b
	return 0
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = ax
	goto j
k:
	az = m.G0
	w = az - 16
	m.G0 = w
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	k = L
	x = w
	goto l
m:
	y = 0
	aB = m.G1
	if aB == 2 {
		goto z
	}
	z = k
	l = i
	n = 15
	o = 20
	O = y
	P = y
A:
	aM = m.G1
	if aM == 2 {
		goto B
	}
	A = y
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	p = z
	q = O
	C = P
E:
	aY = m.G1
	R = 0
	if base.B2i32(aY == R)|base.B2i32(A == R) != 0 {
		goto F
	}
	e = p
G:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if e&3 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r&31 != 26 {
		goto d
	}
	if r&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r & -131078
	V = r
	W = T
I:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	X = V
	Y = W
	Z = base.B2i32(a4&64 == 0)
J:
	if Z != 0 {
		goto K
	}
	aa = 1
L:
	if aa != 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = m.G1
	if bh == 1 {
		F = i
		G = d
		H = k
		I = 0
		goto c
	}
	c = ag
	goto n
z:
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
	z = aG
	l = aL
	n = aH
	o = aI
	O = aJ
	P = aK
	goto A
f:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = af
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	ag = 0
	goto e
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = aS
	goto C
D:
	aU = m.G0
	B = aU - 16
	m.G0 = B
	Q = 12
	aV = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+Q)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	p = aX
	q = B
	C = B + Q
	goto E
F:
	S = 1
	m.StepsLeft = b - 1
	aZ = Fn4460(m, p, l, n, S, o, C)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == S {
		ac = p
		ad = n
		ae = o
		af = 0
		goto f
	}
	e = aZ
	goto G
H:
	X = n
	Y = o
	Z = l
	goto J
d:
	s = int32(uint32(T-12) >> 2)
	D = 127
	a3 = base.B2i32(uint32(s) < uint32(D))
	if uint32(s) < uint32(D) {
		goto P
	}
	U = D
Q:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U<<19 | 1610612736
	V = a3
	W = s
	goto I
P:
	U = s
	goto Q
K:
	aa = a1
	goto L
M:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(A == 1) != 0 {
		goto R
	}
S:
	goto N
R:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a6 = m.G1
	if a6 == ab {
		ac = e
		ad = X
		ae = Y
		af = ab
		goto f
	}
	goto S
O:
	m.G0 = q + 16
	ag = e
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	t = base.B2i32(d == 0)
	goto p
q:
	if t != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bl = m.G1
	if bl == ah {
		F = c
		G = d
		H = t
		I = ah
		goto c
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 3
	E = base.B2i32(c == 0)
	goto u
v:
	if E != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bo&8 != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn8431(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		F = c
		G = E
		H = t
		I = 2
		goto c
	}
	goto a
y:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn6885(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, ag, ah, ai, aj, ak, o, al, am, an, b, G, H, ao, ap, aq int32
	var ar, as, at, au, p, av, I, d, q, aw, ax, ay, J, K, r, az int32
	var L, s, aA, aB, aC, aD, aE, t, aF, aG, aH, e, N, u, aI, aJ int32
	var aK, aL, aM, aN, aO, v, aP, i, aQ, O, w, P, Q, x, y, aR int32
	var R, aS, aT, z, aU, f, S, aV, g, A, aW, aX, aY, aZ, T, a0 int32
	var U, j, a1, V, W, X, Y, a2, a3, a4, a5, a6, a7, B, a8, a9 int32
	var ba, k, bb, C, bc, Z, h, bd, be, l, D, bf, bg, aa, bh, ab int32
	var E, bi, ac, ad, ae, af, bj, bk, bl, bm, bn, bo, F, bp, bq, br int32
	n = 0
	ag = m.G1
	if ag == 2 {
		goto h
	}
	b = l0
	G = n
	H = n
i:
	ao = m.G1
	if ao == 2 {
		goto j
	}
	p = n
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	d = G
	q = H
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	r = q
o:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(p == L) != 0 {
		goto p
	}
	C = r
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	l = b
	D = d
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	ab = l
u:
	E = ab
d:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = al
	G = am
	H = an
	goto i
e:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = af
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ae
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	m.StepsLeft = c
	return 0
j:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = I
	q = base.B2i32(I&1 == 0)
	goto m
n:
	if q == 0 {
		goto w
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	J = ay & 32
	if J != 0 {
		E = b
		goto d
	}
	K = J
x:
	r = K
	goto o
w:
	ax = base.B2i32(d < 0)
	if d < 0 {
		K = ax
		goto x
	}
	E = b
	goto d
p:
	s = 0
	aA = m.G1
	if aA == 2 {
		goto y
	}
	e = d
	N = s
	u = s
z:
	aI = m.G1
	if aI == 2 {
		goto A
	}
	v = s
B:
	aP = m.G1
	if aP != 0 {
		goto C
	}
	i = base.B2i32(e&1 == 0)
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	x = e
	y = i
F:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(v == R) != 0 {
		goto G
	}
	z = x
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	f = z
	S = y
J:
	aV = m.G1
	if aV == 0 {
		goto K
	}
	g = S
	A = u
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(v == 1) != 0 {
		goto O
	}
	U = g
P:
	j = U
c:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bb = m.G1
	if bb == 1 {
		ac = b
		ad = d
		ae = r
		af = 0
		goto e
	}
	C = k
	goto q
y:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = aF
	N = aH
	u = aG
	goto z
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = Y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = X
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	k = 0
	goto a
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	v = aO
	goto B
C:
	i = N
	goto D
E:
	if i != 0 {
		f = e
		S = i
		goto J
	}
	O = e >> 31
	w = e>>1 ^ O - O
	P = base.B2i32(1073741823 < uint32(w))
	if P != 0 {
		x = w
		y = P
		goto F
	}
	Q = 1
	k = w<<(uint(Q)%32) | Q
	goto a
G:
	m.StepsLeft = c - 1
	aS = Fn3269(m, 1073741824)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		V = x
		W = y
		X = u
		Y = 0
		goto f
	}
	z = aS
	goto H
I:
	k = z
	goto a
K:
	g = 2
	A = base.B2i32(f == 0)
	goto L
M:
	if A != 0 {
		j = g
		goto c
	}
	if f&2 != 0 {
		j = g
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX&31 != 10 {
		j = g
		goto c
	}
	goto N
O:
	m.StepsLeft = c - 1
	aZ = Fn3339(m, f)
	a = m.M
	c = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		V = f
		W = g
		X = A
		Y = T
		goto f
	}
	U = aZ
	goto P
Q:
	k = j
	goto a
r:
	if b == 0 {
		goto g
	}
	if b&3 != 0 {
		goto g
	}
	h = b + 4
b:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	be = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = be
	D = bd
	goto s
g:
	switch b {
	case 0:
		h = 18725124
		goto b
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if b&1 != 0 {
		goto T
	}
	Z = 18726620
U:
	h = Z
	goto b
S:
	h = 18725120
	goto b
R:
	h = 18725116
	goto b
T:
	Z = 18725052
	goto U
t:
	m.StepsLeft = c - 1
	bg = Fn6872(m, D, C, l)
	a = m.M
	c = m.StepsLeft
	aa = 1
	bh = m.G1
	if bh == aa {
		ac = l
		ad = D
		ae = C
		af = aa
		goto e
	}
	ab = bg
	goto u
v:
	m.StepsLeft = c
	return E
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, V, W, X, Y, n, Z, aa, c, ab, i, o, d, p int32
	var q, r, s, t, ac, u, v, w, ad, x, y, ae, af, z, e, j int32
	var ag, ah, ai, aj, f, A, k, ak, B, g, C, D, E, F, G, al int32
	var H, I, J, am, K, L, an, ao, N, h, l, ap, aq, ar, as, at int32
	var O, au, av, aw, ax, ay, az, aA int32
	var P, Q, R, aB, aC int64
	S = m.G1
	if S == 2 {
		goto f
	}
	n = 0
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(n == O) != 0 {
		goto j
	}
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	m.StepsLeft = b
	return
m:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	m.StepsLeft = b
	return
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto g
h:
	aa = m.G0
	c = aa - 16
	m.G0 = c
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ab&32 != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if l1<<1 <= aj {
		goto o
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	B = 4
	if l1 <= B {
		goto p
	}
	g = l1
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto r
	}
	if g <= C {
		goto s
	}
	G = c + 8
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	H = g << 2
	m.StepsLeft = b - 1
	I = Fn9851(m, al, H)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	J = c + 12
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	K = Fn9851(m, am, H)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
s:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	N = 0
u:
	if N != 0 {
		goto d
	}
	h = l1 << 2
	if h == 0 {
		goto e
	}
	l = 0
	ap = base.B2i32(h == l)
	if ap == l {
		goto v
	}
w:
	if h == l {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, ar, l3, h)
e:
	aB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = aC
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as | 8192
a:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	goto i
n:
	i = l0 + 36
	o = 4
	if l1 <= o {
		goto x
	}
	d = l1
y:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p == 0 {
		goto z
	}
	if d <= p {
		goto A
	}
	t = l0 + 44
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	u = d << 2
	m.StepsLeft = b - 1
	v = Fn9851(m, ac, u)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	w = l0 + 48
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	x = Fn9851(m, ad, u)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l1
	z = 0
C:
	if z != 0 {
		goto d
	}
	e = l1 << 2
	if e == 0 {
		goto a
	}
	j = 0
	ag = base.B2i32(e == j)
	if ag == j {
		goto D
	}
E:
	if e == j {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	base.MemoryCopy(m, ai, l3, e)
	goto a
x:
	d = o
	goto y
c:
	y = l0 + 44
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn9849(m, ae)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m.StepsLeft = b - 1
	Fn9849(m, af)
	a = m.M
	b = m.StepsLeft
	P = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = P
	*(*int64)(unsafe.Add(a, uint32(i))) = P
	z = -5
	goto C
z:
	q = d << 2
	m.StepsLeft = b - 1
	r = Fn9848(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = r
	m.StepsLeft = b - 1
	s = Fn9848(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = s
	if r == 0 {
		goto c
	}
	if s != 0 {
		goto B
	}
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	base.MemoryCopy(m, ah, l2, e)
	goto E
o:
	f = l1 << 2
	if f == 0 {
		goto a
	}
	A = l0 + 36
	k = 0
	ak = base.B2i32(f == k)
	if ak == k {
		goto F
	}
G:
	if f == k {
		goto a
	}
	base.MemoryCopy(m, A+l1<<2, l3, f)
	goto a
F:
	base.MemoryCopy(m, A, l2, f)
	goto G
p:
	g = B
	goto q
b:
	L = c + 8
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn9849(m, an)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	Fn9849(m, ao)
	a = m.M
	b = m.StepsLeft
	R = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	N = -5
	goto u
r:
	D = g << 2
	m.StepsLeft = b - 1
	E = Fn9848(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = E
	m.StepsLeft = b - 1
	F = Fn9848(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+12))) = F
	if E == 0 {
		goto b
	}
	if F != 0 {
		goto t
	}
	goto b
v:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, aq, l2, h)
	goto w
j:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto m
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6954(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, t, u, v, w, i, x, y, d, j, z, A, B, C, D int32
	var E, F, k, G, H, I, g, h, J, l, K, L, N, O, P, n int32
	var Q, R, e, c, S, T, U, V, W, X, Y, o, Z, aa, ab, p int32
	var ac, ad, ae, af, ag, ah, ai, q, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, r, au, av, aw int32
	f = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
	j = f
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	k = f
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	g = d
	h = j
g:
	J = m.G1
	l = 0
	if base.B2i32(J == l)|base.B2i32(k == l) != 0 {
		goto h
	}
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = x
	j = y
	goto c
k:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	m.StepsLeft = b
	return 0
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	k = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(d+8)))
	I = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = I
	h = H
	goto g
h:
	K = m.G1
	if K == 2 {
		goto l
	}
	e = g
	c = h
m:
	S = m.G1
	if S == 2 {
		goto n
	}
	o = f
o:
	Z = m.G1
	if Z == 0 {
		goto p
	}
q:
	ab = m.G1
	p = 0
	if base.B2i32(ab == p)|base.B2i32(o == p) != 0 {
		goto r
	}
a:
	am = m.G1
	if am == 1 {
		goto k
	}
	goto i
l:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = R
	c = Q
	goto m
s:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 8
	goto a
n:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	o = Y
	goto o
p:
	switch e {
	case 0:
		goto a
	default:
	case 6:
		goto t
	}
	goto q
t:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa & -524289
	goto a
r:
	m.StepsLeft = b - 1
	Fn7578(m, c, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto s
	}
	goto a
j:
	m.StepsLeft = b
	return 2
}
func Fn6992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, al, am, an, ao, ap, t, aq, ar, as, I, J, K, at, au, av int32
	var aw, ax, ay, az, u, aA, aB, f, aC, d, aD, aE, aF, aG, L, aH int32
	var aI, v, aJ, N, aK, w, aL, aM, O, g, aN, aO, P, aP, aQ, Q int32
	var R, x, aR, aS, l, S, c, e, h, aT, aU, T, aV, U, y, aW int32
	var z, aX, A, V, aY, aZ, n, o, p, a0, W, a1, a2, a3, a4, a5 int32
	var B, a6, a7, a8, q, C, r, a9, ba, bb, bc, bd, be, bf, D, bg int32
	var X, bh, bi, s, bj, Y, bk, bl, Z, aa, bm, bn, bo, bp, bq, br int32
	var E, bs, bt, bu, ab, bv, ac, j, i, k, bw, ad, ae, af, bx, by int32
	var F, bz, ag, bA, bB, ah, ai, aj, ak, bC, bD, bE, bF, bG, bH, G int32
	var bI, bJ, bK int32
	H = 0
	al = m.G1
	if al == 2 {
		goto i
	}
	I = l0
	J = l1
	K = H
j:
	at = m.G1
	if at == 2 {
		goto k
	}
	u = H
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
	c = I
	e = J
	h = K
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	n = c
	o = e
	p = h
p:
	a0 = m.G1
	W = 0
	if base.B2i32(a0 == W)|base.B2i32(u == W) != 0 {
		goto q
	}
	ac = o
r:
	j = n
	i = ac
	k = p
a:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	ad = j
	ae = i
	af = k
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	F = ad
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = aq
	J = as
	K = ar
	goto j
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ak
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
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
	u = az
	goto l
m:
	aB = m.G0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aB-16)+12)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	d = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD != 0 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG&2147418113 == 1717960705 {
		goto C
	}
	L = d + 28
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(L) < uint32(aH+aI<<2) {
		d = L
		goto z
	}
b:
	Q = f + 68
D:
	R = 2
	x = *(*int32)(unsafe.Add(a, uint32(Q)))
	if x == 0 {
		l = R
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if aR&126976 != 8192 {
		l = R
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x+12)))
	l = aS
e:
	S = 2
	c = l
	e = S
	h = base.B2i32(l == S)
	goto n
f:
	Q = g - 8
	goto D
c:
	aN = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if aN == g {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	P = 5
	if aO&P != P {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	if aQ&1 == 0 {
		goto f
	}
	goto b
C:
	aM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if O == 0 {
		goto b
	}
	g = O
	goto c
E:
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aJ&2 != 0 {
		g = v
		goto c
	}
	N = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N-4)))
	w = aK & -4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aL&2 == 0 {
		N = w
		goto F
	}
	g = w
	goto c
A:
	aE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aE != 0 {
		goto E
	}
	goto B
o:
	if h != 0 {
		j = c
		i = e
		k = h
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aU == 0 {
		ad = c
		ae = e
		af = h
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if T <= 0 {
		j = c
		i = e
		k = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aV&32 == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+44)))
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	if z == -1 {
		j = c
		i = e
		k = z
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+48)))
	A = z
	V = aX
H:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = aZ
	o = aY - A
	p = A
	goto p
G:
	U = c + 36
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	if y == -1 {
		j = c
		i = e
		k = y
		goto a
	}
	A = y
	V = U + T<<2
	goto H
q:
	a1 = m.G1
	if a1 == 2 {
		goto I
	}
	q = n
	C = p
	r = o
J:
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	D = 0
L:
	bg = m.G1
	X = 0
	if base.B2i32(bg == X)|base.B2i32(D == X) != 0 {
		goto M
	}
	s = r
N:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(D == 1) != 0 {
		goto O
	}
P:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bv = m.G1
	if bv == 1 {
		ah = n
		ai = o
		aj = p
		ak = 0
		goto d
	}
	ac = ab
	goto r
I:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	q = a6
	C = a7
	r = a8
	goto J
h:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aa
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = Z
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	ab = 0
	goto g
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	D = bf
	goto L
M:
	m.StepsLeft = b - 1
	bh = Fn7622(m, q, C, r)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		Z = r
		aa = 0
		goto h
	}
	s = bh
	goto N
O:
	m.StepsLeft = b - 1
	Fn7608(m, s, q)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bk = m.G1
	if bk == Y {
		Z = s
		aa = Y
		goto h
	}
	goto P
Q:
	ab = s
	goto g
s:
	m.StepsLeft = b
	return i
u:
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	F = by
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, F, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bA = m.G1
	if bA == ag {
		ah = F
		ai = ae
		aj = af
		ak = ag
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ak, al, am, an, ao, t, ap, aq, ar, G, H, I, as, at, au int32
	var av, aw, ax, ay, u, az, aA, e, aB, d, aC, aD, aE, aF, J, aG int32
	var aH, v, aI, K, aJ, w, aK, aL, L, f, aM, aN, N, aO, aP, O int32
	var P, x, aQ, aR, j, Q, c, g, h, aS, aT, aU, y, aV, aW, aX int32
	var aY, aZ, R, S, T, a0, U, k, l, n, a1, V, a2, a3, a4, a5 int32
	var a6, z, a7, a8, a9, o, A, p, ba, bb, bc, bd, be, bf, bg, B int32
	var bh, W, bi, bj, q, bk, X, bl, bm, Y, Z, bn, bo, bp, bq, br int32
	var bs, C, bt, bu, bv, aa, bw, ab, r, i, s, bx, ac, ad, ae, by int32
	var bz, D, bA, af, bB, bC, ag, ah, ai, aj, bD, bE, bF, bG, bH, bI int32
	var E, bJ, bK, bL int32
	F = 0
	ak = m.G1
	if ak == 2 {
		goto i
	}
	G = l0
	H = l1
	I = F
j:
	as = m.G1
	if as == 2 {
		goto k
	}
	u = F
l:
	az = m.G1
	if az == 0 {
		goto m
	}
	c = G
	g = H
	h = I
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	k = c
	l = g
	n = h
p:
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)|base.B2i32(u == V) != 0 {
		goto q
	}
	ab = l
r:
	r = k
	i = ab
	s = n
a:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	ac = r
	ad = i
	ae = s
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	D = ac
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = ap
	H = ar
	I = aq
	goto j
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ai
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	m.StepsLeft = b
	return 0
k:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	u = ay
	goto l
m:
	aA = m.G0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(aA-16)+12)) = e
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	d = aB
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC != 0 {
		goto A
	}
B:
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF&2147418113 == 1717960705 {
		goto C
	}
	J = d + 28
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(J) < uint32(aG+aH<<2) {
		d = J
		goto z
	}
b:
	O = e + 68
D:
	P = 2
	x = *(*int32)(unsafe.Add(a, uint32(O)))
	if x == 0 {
		j = P
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if aQ&126976 != 8192 {
		j = P
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x+12)))
	j = aR
e:
	Q = 2
	c = j
	g = Q
	h = base.B2i32(j == Q)
	goto n
f:
	O = f - 8
	goto D
c:
	aM = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if aM == f {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	N = 5
	if aN&N != N {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if aP&1 == 0 {
		goto f
	}
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if L == 0 {
		goto b
	}
	f = L
	goto c
E:
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aI&2 != 0 {
		f = v
		goto c
	}
	K = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K-4)))
	w = aJ & -4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aK&2 == 0 {
		K = w
		goto F
	}
	f = w
	goto c
A:
	aD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aD != 0 {
		goto E
	}
	goto B
o:
	if h != 0 {
		r = c
		i = g
		s = h
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aT == 0 {
		ac = c
		ad = g
		ae = h
		goto t
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aU&32 == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == -1 {
		r = c
		i = g
		s = h
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	R = aZ
H:
	S = 12
	T = *(*int32)(unsafe.Add(a, uint32(c+S)))
	a0 = *(*int32)(unsafe.Add(a, uint32(T+S)))
	U = *(*int32)(unsafe.Add(a, uint32(R)))
	k = T
	l = U
	n = a0 - U
	goto p
G:
	y = c + 36
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if aV == -1 {
		r = c
		i = g
		s = y
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	R = y + aW<<2
	goto H
q:
	a2 = m.G1
	if a2 == 2 {
		goto I
	}
	o = k
	A = l
	p = n
J:
	ba = m.G1
	if ba == 2 {
		goto K
	}
	B = 0
L:
	bh = m.G1
	W = 0
	if base.B2i32(bh == W)|base.B2i32(B == W) != 0 {
		goto M
	}
	q = p
N:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
P:
	bm = m.G1
	if bm == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bw = m.G1
	if bw == 1 {
		ag = k
		ah = l
		ai = n
		aj = 0
		goto d
	}
	ab = aa
	goto r
I:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = a7
	A = a8
	p = a9
	goto J
h:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Y
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	aa = 0
	goto g
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	B = bg
	goto L
M:
	m.StepsLeft = b - 1
	bi = Fn7622(m, o, A, p)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		Y = p
		Z = 0
		goto h
	}
	q = bi
	goto N
O:
	m.StepsLeft = b - 1
	Fn7608(m, q, o)
	a = m.M
	b = m.StepsLeft
	X = 1
	bl = m.G1
	if bl == X {
		Y = q
		Z = X
		goto h
	}
	goto P
Q:
	aa = q
	goto g
s:
	m.StepsLeft = b
	return i
u:
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	D = bz
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bB = m.G1
	if bB == af {
		ag = D
		ah = ad
		ai = ae
		aj = af
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7204(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn7201(m, f)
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
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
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
	t = 4003
	u = r
	v = 4004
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
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	x = I
	y = w
	goto u
v:
	m.StepsLeft = c - 1
	aN = Fn4149(m, x, t, u, v, j)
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
func Fn7236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if q == 18080924 {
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
	Fn4019(m, j, 18080924)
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
	Fn4020(m, c, 16828281)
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
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR, F, v, W, X int32
	var Y, aS, aT, aU, aV, aW, aX, aY, G, aZ, w, Z, a0, a1, aa, ab int32
	var a2, ac, a3, h, ad, x, H, n, ae, a4, f, c, af, a5, ag, o int32
	var ah, ai, p, a6, aj, q, ak, al, r, a7, I, s, am, an, t, a8 int32
	var ao, ap, d, e, g, a9, y, J, ba, aq, ar, as, at, K, L, z int32
	var i, j, A, au, bb, av, aw, N, O, B, P, Q, bc, ax, bd, be int32
	var bf, bg, bh, R, bi, bj, bk, C, S, D, bl, bm, bn, bo, bp, bq int32
	var br, T, bs, ay, bt, bu, E, bv, az, bw, bx, aA, aB, by, bz, bA int32
	var bB, bC, bD, U, bE, bF, bG, aC, bH, V, bI, bJ, aD, bK, aE, aF int32
	var bL, aG, aH, bM, bN, bO, bP, bQ, bR, u, bS, bT, bU int32
	k = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	F = l0
	v = l1
	W = l2
	X = k
	Y = k
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	G = k
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	h = v
	ad = W
	x = k
	H = X
	n = Y
	ae = k
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	B = h
	P = ad
	Q = n
p:
	bc = m.G1
	ax = 0
	if base.B2i32(bc == ax)|base.B2i32(G == ax) != 0 {
		goto q
	}
	V = B
r:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(G == 1) != 0 {
		goto s
	}
	aE = P
t:
	aF = aE
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	F = aN
	v = aO
	W = aP
	X = aR
	Y = aQ
	goto j
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aH
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = H
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 20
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
	G = aY
	goto l
m:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = w + 16
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if a0&32 != 0 {
		goto w
	}
	aa = Z
x:
	ab = w + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = v + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = a3
	ad = ab
	x = aa
	H = w
	n = a2
	ae = ac
	goto n
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a1
	goto x
o:
	if h != 0 {
		goto y
	}
	f = n
	c = x
z:
	af = 0
	if c&3 == af {
		goto d
	}
	if f == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a5 == 10 {
		goto A
	}
	ag = 1
	o = f - ag
	ah = 0
	ai = base.B2i32(o != ah)
	p = c + ag
	if p&3 == ah {
		d = p
		e = o
		g = ai
		goto a
	}
	if o == 0 {
		d = p
		e = o
		g = ai
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a6 == 10 {
		i = p
		j = o
		goto b
	}
	aj = 2
	q = f - aj
	ak = 0
	al = base.B2i32(q != ak)
	r = c + aj
	if r&3 == ak {
		d = r
		e = q
		g = al
		goto a
	}
	if q == 0 {
		d = r
		e = q
		g = al
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a7 == 10 {
		i = r
		j = q
		goto b
	}
	I = 3
	s = f - I
	am = 0
	an = base.B2i32(s != am)
	t = c + I
	if t&I == am {
		d = t
		e = s
		g = an
		goto a
	}
	if s == 0 {
		d = t
		e = s
		g = an
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a8 == 10 {
		i = t
		j = s
		goto b
	}
	ao = 4
	ap = f - ao
	d = c + ao
	e = ap
	g = base.B2i32(ap != 0)
a:
	if g == 0 {
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a9 == 10 {
		L = d
		z = e
		goto f
	}
	if uint32(e) < 4 {
		L = d
		z = e
		goto f
	}
	y = d
	J = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	aq = ba ^ 168430090
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		i = y
		j = J
		goto b
	}
	as = 4
	at = y + as
	K = J - as
	if 3 < uint32(K) {
		y = at
		J = K
		goto B
	}
	L = at
	z = K
f:
	if z == 0 {
		goto e
	}
	i = L
	j = z
b:
	A = i
	au = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 10 == bb {
		goto D
	}
	av = 1
	aw = au - av
	if aw != 0 {
		A = A + av
		au = aw
		goto C
	}
e:
	N = 0
E:
	if N != 0 {
		goto F
	}
	O = f
G:
	*(*int32)(unsafe.Add(a, uint32(ae))) = h + O
	B = c - x
	P = c
	Q = O
	goto p
y:
	if n <= h {
		aF = 0
		goto u
	}
	f = n - h
	c = h + x
	goto z
d:
	d = c
	e = f
	g = base.B2i32(f != af)
	goto a
A:
	i = c
	j = f
	goto b
D:
	N = A
	goto E
F:
	O = N - c + 1
	goto G
q:
	bd = m.G1
	if bd == 2 {
		goto H
	}
	C = H
	S = B
	D = Q
I:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	T = 0
K:
	bs = m.G1
	ay = 0
	if base.B2i32(bs == ay)|base.B2i32(T == ay) != 0 {
		goto L
	}
	E = D
M:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(T == 1) != 0 {
		goto N
	}
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bH = m.G1
	if bH == 1 {
		aG = B
		aH = 0
		goto c
	}
	V = aC
	goto r
H:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	bj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(R)+8))
	C = bi
	S = bj
	D = bk
	goto I
h:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = aB
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aA
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	aC = 0
	goto g
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	T = br
	goto K
L:
	m.StepsLeft = b - 1
	bt = Fn7622(m, C, S, D)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		aA = D
		aB = 0
		goto h
	}
	E = bt
	goto M
N:
	m.StepsLeft = b - 1
	Fn7608(m, E, C)
	a = m.M
	b = m.StepsLeft
	az = 1
	bw = m.G1
	if bw == az {
		aA = E
		aB = az
		goto h
	}
	goto O
P:
	aC = E
	goto g
s:
	m.StepsLeft = b - 1
	bJ = Fn6202(m, F, V)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bK = m.G1
	if bK == aD {
		aG = V
		aH = aD
		goto c
	}
	aE = bJ
	goto t
v:
	m.StepsLeft = b
	return aF
}
func Fn7400(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, E, F, G, H, I, e, J, K, L, N, O, c, n, o, p int32
	var q, P, Q, R, S, T, U, V, r, W, X, s, t, u, Y, v int32
	var Z, w, j, f, h, aa, ab, k, l, ac, x, y, ad, ae, i, af int32
	var z, A, ag, B, ah, ai, aj, C, D, ak, al, am, an, ao, ap, aq int32
	var g, ar, as, at int32
	d = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	c = l0
	n = d
	o = d
	p = d
	q = d
b:
	P = m.G1
	if P == 2 {
		goto c
	}
	r = d
d:
	W = m.G1
	if W == 0 {
		goto e
	}
	w = n
	j = o
	f = p
	h = q
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	k = w
	l = j
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(r == x) != 0 {
		goto i
	}
	i = f
j:
	af = m.G1
	if i != 0 {
		goto k
	}
	z = 1
l:
	if z == 0 {
		B = i
		goto m
	}
	A = i
n:
	ag = m.G1
	if ag == 0 {
		D = c&1811415040 | 335544321
		goto o
	}
	B = A
m:
	ah = m.G1
	if ah != 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	aj = base.I32_div_s(B-ai, int32(20))
	C = aj | c&1878523904 | 268435456
q:
	D = C
o:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 20
	I = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = J
	n = O
	o = K
	p = L
	q = N
	goto b
s:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
	m.StepsLeft = b
	return 0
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
e:
	X = m.G0
	s = 16
	t = X - s
	m.G0 = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	v = Y + c&524287*20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v+s))))
	w = u
	j = base.B2i32(uint32(u) <= uint32(Z))
	f = v
	h = t
	goto f
g:
	if j != 0 {
		A = f
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, _consts[61]))
	k = h + 15
	l = ab
	goto h
i:
	y = 1
	m.StepsLeft = b - 1
	ad = Fn7401(m, f, l, 2, k, y)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == y {
		goto s
	}
	i = ad
	goto j
k:
	z = af
	goto l
p:
	C = c
	goto q
r:
	m.G0 = h + 16
	m.StepsLeft = b
	return D
}
func Fn7620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, e, W, X, Y, Z, aa, c, d, p, q int32
	var r, ab, ac, ad, ae, af, ag, ah, h, ai, F, aj, ak, s, al, i int32
	var am, an, G, t, ao, u, H, I, j, k, v, l, J, K, ap, aq int32
	var L, ar, N, n, as, O, P, at, au, w, av, x, o, aw, ax, ay int32
	var Q, y, az, z, A, B, C, D, E, aA, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI int32
	g = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	d = l1
	p = g
	q = g
	r = g
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	h = g
g:
	ai = m.G1
	F = 0
	if base.B2i32(ai == F)|base.B2i32(h == F) != 0 {
		goto h
	}
	s = p
i:
	al = m.G1
	if al != 0 {
		goto j
	}
	i = base.B2i32(d < 0)
k:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto l
	}
	if i != 0 {
		y = d
		goto b
	}
	if s != 0 {
		y = d
		goto b
	}
	G = c + 16
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&8192 != 0 {
		goto m
	}
	u = G
n:
	H = 127
	I = int32(uint32(t)>>22) & H
	j = I
	k = u
	v = t
	l = d + u
	J = base.B2i32(I != H)
o:
	if J != 0 {
		goto p
	}
	K = 1
q:
	if K != 0 {
		goto r
	}
	n = j
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	x = c
	o = n
u:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	Q = o
w:
	y = Q
b:
	az = m.G1
	if az == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = W
	d = aa
	p = X
	q = Y
	r = Z
	goto e
a:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = E
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 20
	m.StepsLeft = b
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = ah
	goto g
h:
	m.StepsLeft = b - 1
	aj = Fn7602(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		z = c
		A = d
		B = p
		C = q
		D = r
		E = 0
		goto a
	}
	s = aj
	goto i
j:
	i = q
	goto k
l:
	j = d
	k = s
	v = i
	l = r
	J = i
	goto o
m:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	u = ao
	goto n
p:
	K = am
	goto q
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	N = j
z:
	n = N
	goto s
y:
	m.StepsLeft = b - 1
	aq = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	ar = m.G1
	if ar == L {
		z = c
		A = j
		B = k
		C = v
		D = l
		E = L
		goto a
	}
	N = aq
	goto z
t:
	O = 0
	if n < O {
		w = O
		goto c
	}
	P = n & 16777215
	at = *(*int32)(unsafe.Add(a, _consts[55]))
	if at <= P {
		w = 0
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[56])))
	w = au
c:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	x = av & 3145728
	o = w
	goto u
v:
	m.StepsLeft = b - 1
	ax = Fn7600(m, k, l, o, x)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		z = x
		A = o
		B = k
		C = v
		D = l
		E = 2
		goto a
	}
	Q = ax
	goto w
x:
	m.StepsLeft = b
	return y
}
func Fn7645(m *base.Module, l0 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[38]))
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
	ag = Fn3568(m, c)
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
	aj = *(*int32)(unsafe.Add(a, _consts[55]))
	if aj <= F {
		t = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F<<4)+uint32(_consts[56])))
	t = ak
b:
	h = t
	goto n
o:
	m.StepsLeft = b - 1
	am = Fn7527(m, s, g, r, h)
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
	Fn7608(m, i, c)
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
	ar = Fn7646(m, i)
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
func Fn7821(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aE, aF, aG, aH, aI, Z, aJ, aK, c, aa, aL, aM, aN, aO, aP int32
	var aQ, aR, k, aS, q, aT, ab, aU, E, aV, ac, F, aW, aX, aY, aZ int32
	var a0, f, a1, a2, a3, a4, a5, a6, r, s, G, t, H, ad, a7, l int32
	var a8, a9, ba, bb, bc, bd, be, I, bf, ae, J, bg, bh, d, bi, bj int32
	var af, n, bk, K, L, ag, bl, N, ah, bm, ai, bn, bo, aj, ak, al int32
	var am, bp, bq, br, bs, bt, bu, g, bv, bw, bx, an, by, u, bz, ao int32
	var bA, v, bB, O, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM int32
	var w, x, P, y, Q, ap, bN, o, bO, bP, bQ, bR, bS, bT, bU, R int32
	var bV, aq, S, bW, bX, e, bY, bZ, ar, p, b0, T, U, as, b1, V int32
	var at, b2, au, b3, b4, av, aw, ax, ay, b5, b6, b7, b8, b9, ca, i int32
	var cb, cc, cd, az, aA, ce, z, cf, j, cg, ch, ci, aB, W, aC, cj int32
	var A, X, ck, cl, cm, B, C, D, cn, co, cp, cq, cr, cs, aD, ct int32
	var cu, cv int32
	Y = 0
	aE = m.G1
	if aE == 2 {
		goto m
	}
	c = l0
	aa = Y
n:
	aL = m.G1
	if aL == 2 {
		goto o
	}
	k = Y
p:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	q = base.B2i32(c == 0)
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	E = q
t:
	aV = m.G1
	ac = 0
	if base.B2i32(aV == ac)|base.B2i32(k == ac) != 0 {
		goto u
	}
	u = E
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	v = u
c:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	z = v
y:
	cf = m.G1
	if base.B2i32(cf == 0)&base.B2i32(z == 2) != 0 {
		A = c
		X = z
		goto d
	}
	j = z
b:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	aB = c
A:
	W = aB
	aC = j
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	A = W
	X = aC
d:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	cm = m.G1
	if cm == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c = aJ
	aa = aK
	goto n
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = D
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = B
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = C
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	m.StepsLeft = b
	return 0
o:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = aR
	goto p
q:
	q = aa
	goto r
s:
	if q != 0 {
		v = q
		goto c
	}
	ab = c & 3
	if ab != 0 {
		v = ab
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aU&31 - 5 {
	case 0:
		j = c
		goto b
	case 1:
		W = c
		aC = c
		goto B
	default:
	}
	E = c
	goto t
u:
	F = 0
	aW = m.G1
	if aW == 2 {
		goto G
	}
	r = c
	s = 5
	G = 16860765
	t = 3377
	H = F
	ad = F
H:
	a7 = m.G1
	if a7 != 0 {
		goto I
	}
	l = 2
J:
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	I = F
L:
	bf = m.G1
	ae = 0
	if base.B2i32(bf == ae)|base.B2i32(I == ae) != 0 {
		goto M
	}
	d = H
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	N = s
	ah = l
P:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(I == 1) != 0 {
		goto Q
	}
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		B = c
		C = E
		D = 0
		goto a
	}
	u = an
	goto v
f:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = am
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	an = 0
	goto e
G:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = a1
	s = a2
	G = a3
	t = a4
	H = a5
	ad = a6
	goto H
I:
	l = ad
	goto J
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = be
	goto L
M:
	J = 0
	m.StepsLeft = b - 1
	bg = Fn8762(m, r, t, J, J)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		aj = s
		ak = l
		al = H
		am = J
		goto f
	}
	d = bg
	goto N
O:
	switch d - 2 {
	case 0, 8:
		ag = l
		goto T
	default:
	}
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	K = l
	L = bj & 31
h:
	if L != s {
		goto U
	}
	ag = d
T:
	an = ag
	goto e
U:
	m.StepsLeft = b - 1
	bl = Fn7947(m, t)
	a = m.M
	b = m.StepsLeft
	N = bl
	ah = K
	goto P
g:
	af = 1
	n = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(n) <= 5)&(int32(base.Ui32(int32(43))>>(uint(n)%32))&af) == 0 {
		K = n
		L = d&af | 20
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[50])))
	K = n
	L = bk
	goto h
Q:
	m.StepsLeft = b - 1
	Fn4040(m, r, G, N, d)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		aj = N
		ak = ah
		al = d
		am = ai
		goto f
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if u != 2 {
		j = u
		goto b
	}
	ao = 2
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA&31 == 6 {
		j = ao
		goto b
	}
	A = c
	X = ao
	goto d
x:
	O = 0
	bC = m.G1
	if bC == 2 {
		goto V
	}
	w = c
	x = 5
	P = 16860765
	y = 3377
	Q = O
	ap = O
W:
	bN = m.G1
	if bN != 0 {
		goto X
	}
	o = 2
Y:
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	R = O
aa:
	bV = m.G1
	aq = 0
	if base.B2i32(bV == aq)|base.B2i32(R == aq) != 0 {
		goto ab
	}
	e = Q
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	V = x
	at = o
ae:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(R == 1) != 0 {
		goto af
	}
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = 1
	ce = m.G1
	if ce == aA {
		B = c
		C = v
		D = aA
		goto a
	}
	z = az
	goto y
j:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ay
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aw
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	az = 0
	goto i
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	w = bH
	x = bI
	P = bJ
	y = bK
	Q = bL
	ap = bM
	goto W
X:
	o = ap
	goto Y
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	R = bU
	goto aa
ab:
	S = 0
	m.StepsLeft = b - 1
	bW = Fn8762(m, w, y, S, S)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		av = x
		aw = o
		ax = Q
		ay = S
		goto j
	}
	e = bW
	goto ac
ad:
	switch e - 2 {
	case 0, 8:
		as = o
		goto ai
	default:
	}
	if e == 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	T = o
	U = bZ & 31
l:
	if U != x {
		goto aj
	}
	as = e
ai:
	az = as
	goto i
aj:
	m.StepsLeft = b - 1
	b1 = Fn7947(m, y)
	a = m.M
	b = m.StepsLeft
	V = b1
	at = T
	goto ae
k:
	ar = 1
	p = base.I32_rotl(e, int32(31))
	if base.B2i32(uint32(p) <= 5)&(int32(base.Ui32(int32(43))>>(uint(p)%32))&ar) == 0 {
		T = p
		U = e&ar | 20
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[50])))
	T = p
	U = b0
	goto l
af:
	m.StepsLeft = b - 1
	Fn4040(m, w, P, V, e)
	a = m.M
	b = m.StepsLeft
	au = 1
	b3 = m.G1
	if b3 == au {
		av = V
		aw = at
		ax = e
		ay = au
		goto j
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	ch = Fn6975(m, j)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		B = c
		C = j
		D = 2
		goto a
	}
	aB = ch
	goto A
C:
	m.StepsLeft = b
	return W
D:
	m.StepsLeft = b - 1
	Fn3996(m, A, 6)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = A
		C = X
		D = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7872(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, C, D, E, F, G, H, c, I, J, K, L, N, O, P int32
	var i, Q, o, R, p, S, d, T, U, q, j, V, r, e, W, X int32
	var s, t, u, g, Y, v, Z, aa, h, k, ab, w, ac, ad, f, ae int32
	var af, l, ag, x, ah, ai, y, z, aj, ak, al, am, an, A, ao, ap int32
	var aq, ar, as int32
	n = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	c = l0
e:
	I = m.G1
	if I == 2 {
		goto f
	}
	i = n
g:
	Q = m.G1
	if Q != 0 {
		goto h
	}
	o = base.B2i32(c == 0)
i:
	R = m.G1
	if R == 0 {
		goto j
	}
k:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(i == w) != 0 {
		goto l
	}
m:
	ad = m.G1
	if ad == 0 {
		goto n
	}
	f = c
a:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	l = f
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(i == 1) != 0 {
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
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	c = H
	goto e
c:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(al))) = an + A
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = y
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + A
	m.StepsLeft = b
	return 0
f:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto g
h:
	o = n
	goto i
j:
	if o != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 2 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if S&32 == 0 {
		goto t
	}
	s = c
	t = p
u:
	if t&65536 != 0 {
		goto v
	}
	u = 96
w:
	g = *(*int32)(unsafe.Add(a, uint32(u+s)))
	Y = base.B2i32(g == 2)
	if g == 2 {
		f = Y
		goto a
	}
	v = g + 20
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if Z&1 == 0 {
		goto x
	}
	h = v
y:
	if h == 0 {
		f = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 2 {
		f = k
		goto a
	}
	m.StepsLeft = b
	return k
b:
	goto k
t:
	d = c
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T&8223 != 8194 {
		f = d
		goto a
	}
	if d == 0 {
		goto A
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if U&8220 != 0 {
		goto B
	}
	r = d
C:
	e = r
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if W&32 == 0 {
		d = e
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	s = e
	t = X
	goto u
A:
	e = 0
	goto D
B:
	q = d
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+20)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if V&8220 != 0 {
		q = j
		goto E
	}
	r = j
	goto C
v:
	u = 104
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	h = aa
	goto y
l:
	m.StepsLeft = b - 1
	Fn3996(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		y = c
		z = 0
		goto c
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	l = af
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, l, 16797055, 0)
	a = m.M
	b = m.StepsLeft
	x = 1
	ah = m.G1
	if ah == x {
		y = l
		z = x
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7899(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, d, c, F, ap, aq, ar int32
	var as, at, au, av, r, aw, s, G, ax, f, ay, H, g, k, az, I int32
	var t, aA, J, K, L, h, l, aB, N, u, aC, O, P, Q, aD, v int32
	var R, aE, w, S, x, aF, T, U, aG, aH, aI, aJ, aK, i, aL, aM int32
	var aN, aO, aP, n, y, o, z, A, aQ, aR, aS, aT, aU, aV, aW, B int32
	var aX, V, aY, aZ, C, a0, a1, D, a2, a3, W, a4, X, a5, Y, Z int32
	var aa, a6, a7, a8, a9, ba, bb, j, bc, bd, be, ab, bf, ac, e, bg int32
	var ad, bh, ae, bi, bj, af, ag, bk, bl, bm, bn, bo, bp, E, bq, br int32
	var bs int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	d = l0
	c = l1
	F = p
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	r = p
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	s = F
	G = p
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	x = s
p:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(r == T) != 0 {
		goto q
	}
	ac = x
r:
	e = ac
a:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ad = e
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = am
	c = ao
	F = an
	goto j
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return 0
k:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto l
m:
	s = 6
	G = base.B2i32(d == c)
	goto n
o:
	if G != 0 {
		e = s
		goto a
	}
	f = 0
	if c == f {
		e = f
		goto a
	}
	if c&3 != 0 {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 9 {
		e = f
		goto a
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	g = d + 4
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto x
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if az&8220 != 0 {
		goto y
	}
	J = k
z:
	K = J
A:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	h = c + 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aB&8220 != 0 {
		goto C
	}
	O = l
D:
	P = O
E:
	if K != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&1040384 != 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	v = aD
G:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1040384 != 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = aE
I:
	S = base.B2i32(w != v)
	if w != v {
		ad = S
		goto t
	}
	x = S
	goto p
e:
	switch d {
	case 0:
		g = 18725124
		goto b
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if d&1 != 0 {
		goto L
	}
	H = 18726620
M:
	g = H
	goto b
K:
	g = 18725120
	goto b
J:
	g = 18725116
	goto b
L:
	H = 18725052
	goto M
x:
	K = 0
	goto A
y:
	I = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I+20)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aA&8220 != 0 {
		I = t
		goto N
	}
	J = t
	goto z
f:
	switch c {
	case 0:
		h = 18725124
		goto c
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	L = 18726620
R:
	h = L
	goto c
P:
	h = 18725120
	goto c
O:
	h = 18725116
	goto c
Q:
	L = 18725052
	goto R
B:
	P = 0
	goto E
C:
	N = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		N = u
		goto S
	}
	O = u
	goto D
F:
	v = int32(uint32(Q)>>13) & 127
	goto G
H:
	w = int32(uint32(R)>>13) & 127
	goto I
q:
	U = 0
	aG = m.G1
	if aG == 2 {
		goto T
	}
	n = 4373
	y = d
	o = c
	z = c
	A = U
U:
	aQ = m.G1
	if aQ == 2 {
		goto V
	}
	B = U
W:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(B == V) != 0 {
		goto X
	}
	C = o
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	D = A
aa:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(B == 1) != 0 {
		goto ab
	}
	X = n
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G1
	if bf == 1 {
		af = x
		ag = 0
		goto d
	}
	ac = ab
	goto r
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aL
	y = aP
	o = aM
	z = aN
	A = aO
	goto U
h:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	ab = 0
	goto g
V:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = aW
	goto W
X:
	m.StepsLeft = b - 1
	aY = Fn4500(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = o
		Z = A
		aa = 0
		goto h
	}
	C = aY
	goto Y
Z:
	m.StepsLeft = b - 1
	a1 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	D = a1
	goto aa
ab:
	m.StepsLeft = b - 1
	a3 = Fn8127(m, n, y, C, z, 0, D)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		Y = C
		Z = D
		aa = W
		goto h
	}
	X = a3
	goto ac
ad:
	ab = X
	goto g
s:
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16797008, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		af = ad
		ag = ae
		goto d
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, d, c, F, ap, aq, ar int32
	var as, at, au, av, r, aw, s, G, ax, f, ay, H, g, k, az, I int32
	var t, aA, J, K, L, h, l, aB, N, u, aC, O, P, Q, aD, v int32
	var R, aE, w, S, x, aF, T, U, aG, aH, aI, aJ, aK, i, aL, aM int32
	var aN, aO, aP, n, y, o, z, A, aQ, aR, aS, aT, aU, aV, aW, B int32
	var aX, V, aY, aZ, C, a0, a1, D, a2, a3, W, a4, X, a5, Y, Z int32
	var aa, a6, a7, a8, a9, ba, bb, j, bc, bd, be, ab, bf, ac, e, bg int32
	var ad, bh, ae, bi, bj, af, ag, bk, bl, bm, bn, bo, bp, E, bq, br int32
	var bs int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	d = l0
	c = l1
	F = p
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	r = p
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	s = F
	G = p
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	x = s
p:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(r == T) != 0 {
		goto q
	}
	ac = x
r:
	e = ac
a:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	ad = e
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
v:
	bj = m.G1
	if bj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = am
	c = ao
	F = an
	goto j
d:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = b
	return 0
k:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto l
m:
	s = 6
	G = base.B2i32(d == c)
	goto n
o:
	if G != 0 {
		e = s
		goto a
	}
	f = 0
	if c == f {
		e = f
		goto a
	}
	if c&3 != 0 {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 9 {
		e = f
		goto a
	}
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	g = d + 4
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto x
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if az&8220 != 0 {
		goto y
	}
	J = k
z:
	K = J
A:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	h = c + 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto B
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aB&8220 != 0 {
		goto C
	}
	O = l
D:
	P = O
E:
	if K != P {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&1040384 != 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	v = aD
G:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1040384 != 0 {
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = aE
I:
	S = base.B2i32(w != v)
	if w != v {
		ad = S
		goto t
	}
	x = S
	goto p
e:
	switch d {
	case 0:
		g = 18725124
		goto b
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if d&1 != 0 {
		goto L
	}
	H = 18726620
M:
	g = H
	goto b
K:
	g = 18725120
	goto b
J:
	g = 18725116
	goto b
L:
	H = 18725052
	goto M
x:
	K = 0
	goto A
y:
	I = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(I+20)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aA&8220 != 0 {
		I = t
		goto N
	}
	J = t
	goto z
f:
	switch c {
	case 0:
		h = 18725124
		goto c
	default:
	case 2:
		goto O
	case 6:
		goto P
	}
	if c&1 != 0 {
		goto Q
	}
	L = 18726620
R:
	h = L
	goto c
P:
	h = 18725120
	goto c
O:
	h = 18725116
	goto c
Q:
	L = 18725052
	goto R
B:
	P = 0
	goto E
C:
	N = l
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if aC&8220 != 0 {
		N = u
		goto S
	}
	O = u
	goto D
F:
	v = int32(uint32(Q)>>13) & 127
	goto G
H:
	w = int32(uint32(R)>>13) & 127
	goto I
q:
	U = 0
	aG = m.G1
	if aG == 2 {
		goto T
	}
	n = 4374
	y = d
	o = c
	z = c
	A = U
U:
	aQ = m.G1
	if aQ == 2 {
		goto V
	}
	B = U
W:
	aX = m.G1
	V = 0
	if base.B2i32(aX == V)|base.B2i32(B == V) != 0 {
		goto X
	}
	C = o
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	D = A
aa:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(B == 1) != 0 {
		goto ab
	}
	X = n
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G1
	if bf == 1 {
		af = x
		ag = 0
		goto d
	}
	ac = ab
	goto r
T:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = aL
	y = aP
	o = aM
	z = aN
	A = aO
	goto U
h:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	ab = 0
	goto g
V:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	B = aW
	goto W
X:
	m.StepsLeft = b - 1
	aY = Fn4500(m, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = o
		Z = A
		aa = 0
		goto h
	}
	C = aY
	goto Y
Z:
	m.StepsLeft = b - 1
	a1 = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	D = a1
	goto aa
ab:
	m.StepsLeft = b - 1
	a3 = Fn8127(m, n, y, C, z, 0, D)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		Y = C
		Z = D
		aa = W
		goto h
	}
	X = a3
	goto ac
ad:
	ab = X
	goto g
s:
	m.StepsLeft = b
	return e
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16797008, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bi = m.G1
	if bi == ae {
		af = ad
		ag = ae
		goto d
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7944(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, A, B, C, D, j, E, F, G, k, v, l, H, I, J int32
	var K, L, N, O, f, P, Q, d, g, n, R, w, x, S, T, e int32
	var U, h, V, o, p, W, y, X, Y, c, Z, aa, ab, ac, ad, q int32
	var ae, r, s, t, af, ag, ah, ai, aj, ak, u, al, am, an int32
	i = 0
	z = m.G1
	if z == 2 {
		goto d
	}
	k = l0
	v = i
	l = i
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	f = i
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	g = k
	n = v
i:
	R = m.G1
	w = 0
	if base.B2i32(R == w)|base.B2i32(f == w) != 0 {
		goto j
	}
	e = g
k:
	U = m.G1
	if U != 0 {
		goto l
	}
	h = base.B2i32(e&1 == 0)
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	p = e
o:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	c = p
s:
	Z = m.G1
	if Z == 0 {
		goto t
	}
u:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ad = m.G1
	if ad == 0 {
		goto x
	}
	q = c
b:
	ae = m.G1
	if ae == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = E
	v = G
	l = F
	goto e
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = t
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
	m.StepsLeft = b
	return 0
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	f = O
	goto g
h:
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	g = d + 8 | 1
	n = d
	goto i
j:
	x = 1
	m.StepsLeft = b - 1
	S = Fn7513(m, 18691688, g, x)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == x {
		r = g
		s = l
		t = 0
		goto a
	}
	e = S
	goto k
l:
	h = l
	goto m
n:
	if h != 0 {
		c = e
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(e&-2)))
	if o&255 == 14 {
		q = o
		goto b
	}
	p = o
	goto o
p:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	X = m.G1
	if X == y {
		r = p
		s = h
		t = y
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 == 20 {
		q = c
		goto b
	}
c:
	goto u
v:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = c
		s = h
		t = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = n + 16
	m.StepsLeft = b
	return q
}
func Fn8258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aq, ar, as, at, au, w, av, aw, ax, ay, d, H, I, J, az int32
	var aA, aB, aC, aD, aE, aF, f, aG, W, g, aH, aI, aJ, aK, aL, h int32
	var aM, aN, aO, aP, aQ, c, i, j, X, Y, aR, aS, aT, aU, aV, aW int32
	var aX, x, aY, aZ, Z, e, k, a0, a1, aa, ab, K, l, n, a2, y int32
	var L, N, a3, ac, a4, a5, ad, a6, ae, a7, z, a8, o, p, q, a9 int32
	var af, ba, bb, ag, ah, ai, bc, bd, be, O, bf, bg, bh, P, Q, R int32
	var S, bi, bj, bk, bl, bm, bn, r, bo, bp, bq, aj, br, T, bs, ak int32
	var al, s, U, t, bt, u, bu, bv, bw, am, bx, an, by, A, bz, bA int32
	var bB, ao, bC, V, bD, bE, bF, bG, bH, ap, B, C, D, E, F, bI int32
	var bJ, bK, bL, bM, bN, G, bO, bP, bQ int32
	_ = bE
	v = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	f = v
i:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(f == W) != 0 {
		goto j
	}
	T = H
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	s = T
	U = I
	t = J
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	u = U
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	an = d
s:
	by = m.G1
	if by == 0 {
		goto a
	}
	A = an
t:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ao = A
v:
	bC = m.G1
	if bC == 0 {
		goto a
	}
	V = ao
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
a:
	bG = m.G1
	if bG == 0 {
		goto y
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
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = av
	H = ay
	I = aw
	J = ax
	goto g
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = F
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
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
	g = 0
	aH = m.G1
	if aH == 2 {
		goto z
	}
	c = d
	i = g
	j = g
	X = g
	Y = g
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	x = g
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	e = X
	k = Y
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	K = i
	l = j
	n = e
G:
	a2 = m.G1
	if a2 == 0 {
		goto H
	}
	N = K
I:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(x == ac) != 0 {
		goto J
	}
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	ad = N
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	o = ad
	p = l
	q = n
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	ag = o
	ah = p
	ai = q
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	O = ag
T:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	br = m.G1
	if br == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	T = aj
	goto k
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = aM
	i = aN
	j = aQ
	X = aO
	Y = aP
	goto A
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = S
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Q
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	aj = 0
	goto e
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	x = aX
	goto C
D:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	e = base.B2i32(c == 0)
	k = Z
	goto E
F:
	if e != 0 {
		o = i
		p = j
		q = e
		goto c
	}
	if c&3 != 0 {
		o = i
		p = j
		q = e
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 12 {
		o = i
		p = j
		q = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = aa & -2
	K = ab
	l = aa
	n = ab
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18085776 {
		ad = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, n, 18085776)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		P = N
		Q = l
		R = n
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ae = c + 20
	if l&1 == 0 {
		goto Y
	}
	z = ae
Z:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a8&14336 == 6144 {
		ag = z
		ah = l
		ai = n
		goto R
	}
	m.G0 = k + 16
	aj = z
	goto e
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = a7
	goto Z
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		P = o
		Q = p
		R = q
		S = af
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	be = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	O = bd
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16996176, k)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		P = O
		Q = ah
		R = ai
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ak = T + 28
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	s = ak
	U = al
	t = al & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(U)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		V = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bw = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	am = 1
	bx = m.G1
	if bx == am {
		B = d
		C = s
		D = u
		E = t
		F = am
		goto b
	}
	an = bw
	goto s
u:
	m.StepsLeft = b - 1
	bA = Fn8232(m, A)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		B = A
		C = s
		D = u
		E = t
		F = 2
		goto b
	}
	ao = bA
	goto v
x:
	m.StepsLeft = b - 1
	bE = Fn8233(m, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		B = V
		C = s
		D = u
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	ap = 1
	m.StepsLeft = b
	return bH<<(uint(ap)%32)&126 | ap
}
func Fn8259(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18085776 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18085776)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bb = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16996176, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn8232(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn8233(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>22)&126 | 1
}
func Fn8260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18085776 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18085776)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bb = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16996176, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn8232(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn8233(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>17)&62 | 1
}
func Fn8261(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18085776 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18085776)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bb = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16996176, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn8232(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn8233(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>12)&62 | 1
}
func Fn8262(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, w, as, at, au, av, d, H, I, J, aw int32
	var ax, ay, az, aA, aB, aC, g, aD, V, h, aE, aF, aG, aH, aI, i int32
	var aJ, aK, aL, aM, aN, c, j, k, W, X, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, aW, Y, e, l, aX, aY, Z, aa, K, n, o, aZ, y int32
	var L, N, a0, ab, a1, a2, ac, a3, ad, a4, z, a5, p, q, r, a6 int32
	var ae, a7, a8, af, ag, ah, a9, ba, bb, O, bc, bd, be, P, Q, R int32
	var S, bf, bg, bh, bi, bj, bk, s, bl, bm, bn, ai, bo, f, bp, aj int32
	var T, t, bq, u, br, bs, bt, ak, bu, al, bv, A, bw, bx, by, am int32
	var bz, U, bA, bB, bC, bD, bE, B, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, G, bL, bM, bN int32
	_ = bB
	v = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	d = l0
	H = v
	I = v
	J = v
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	g = v
i:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(g == V) != 0 {
		goto j
	}
	f = I
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	T = H
	t = J
m:
	bq = m.G1
	if bq == 0 {
		goto n
	}
	u = T
o:
	br = m.G1
	if br == 0 {
		goto p
	}
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	al = d
s:
	bv = m.G1
	if bv == 0 {
		goto a
	}
	A = al
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	am = A
v:
	bz = m.G1
	if bz == 0 {
		goto a
	}
	U = am
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
a:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = as
	H = at
	I = av
	J = au
	goto g
b:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto i
j:
	h = 0
	aE = m.G1
	if aE == 2 {
		goto z
	}
	c = d
	j = h
	k = h
	W = h
	X = h
A:
	aO = m.G1
	if aO == 2 {
		goto B
	}
	x = h
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	e = W
	l = X
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	K = j
	n = k
	o = e
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	N = K
I:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(x == ab) != 0 {
		goto J
	}
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	ac = N
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	p = ac
	q = n
	r = o
c:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	a8 = m.G1
	if a8 == 0 {
		goto Q
	}
	af = p
	ag = q
	ah = r
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	O = af
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(x == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = m.G1
	if bo == 1 {
		B = d
		C = H
		D = I
		E = J
		F = 0
		goto b
	}
	f = ai
	goto k
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = aJ
	j = aK
	k = aN
	W = aL
	X = aM
	goto A
d:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = S
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ai = 0
	goto e
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto C
D:
	aW = m.G0
	Y = aW - 16
	m.G0 = Y
	e = base.B2i32(c == 0)
	l = Y
	goto E
F:
	if e != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	if c&3 != 0 {
		p = j
		q = k
		r = e
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		p = j
		q = k
		r = e
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = Z & -2
	K = aa
	n = Z
	o = aa
	goto G
H:
	y = K
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18085776 {
		ac = y
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto X
	}
	N = L
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, o, 18085776)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		P = N
		Q = n
		R = o
		S = 0
		goto d
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ad = c + 20
	if n&1 == 0 {
		goto Y
	}
	z = ad
Z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(z+28))))
	if a5&14336 == 6144 {
		af = z
		ag = n
		ah = o
		goto R
	}
	m.G0 = l + 16
	ai = z
	goto e
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = a4
	goto Z
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ae = 1
	a7 = m.G1
	if a7 == ae {
		P = p
		Q = q
		R = r
		S = ae
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bb = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16996176, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		P = O
		Q = ag
		R = ah
		S = 2
		goto d
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	T = aj
	t = aj & 16384
	goto m
n:
	if t != 0 {
		goto a
	}
	u = int32(uint32(T)>>11)&7 - 1
	goto o
p:
	switch u {
	case 0:
	case 1:
		A = d
		goto t
	default:
		U = d
		goto w
	}
	goto q
r:
	m.StepsLeft = b - 1
	bt = Fn8215(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		B = d
		C = u
		D = f
		E = t
		F = ak
		goto b
	}
	al = bt
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn8232(m, A)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		B = A
		C = u
		D = f
		E = t
		F = 2
		goto b
	}
	am = bx
	goto v
x:
	m.StepsLeft = b - 1
	bB = Fn8233(m, U)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = U
		C = u
		D = f
		E = t
		F = 3
		goto b
	}
	goto a
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b
	return int32(uint32(bE)>>8)&30 | 1
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, E, F, G, H, e, I, J, K, L, N, f, o, c, x int32
	var y, O, P, Q, R, S, T, U, i, V, W, j, X, k, p, g int32
	var Y, z, Z, aa, l, ab, A, ac, ad, B, ae, d, af, q, ag, ah int32
	var ai, r, s, C, aj, ak, al, t, u, v, w, am, an, ao, ap, aq int32
	var ar, h, as, at, au int32
	n = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	o = l1
	c = l2
	x = n
	y = n
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	i = n
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	k = o
	p = x
	g = y
g:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(i == z) != 0 {
		goto h
	}
	l = k
i:
	ab = m.G1
	if l != 0 {
		goto j
	}
	A = 1
k:
	if A != 0 {
		goto l
	}
m:
	al = m.G1
	if al == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = I
	o = N
	c = J
	x = K
	y = L
	goto c
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = w
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
	m.StepsLeft = b
	return 0
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i = U
	goto e
f:
	W = m.G0
	j = W - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	k = X
	p = j
	g = j + 12
	goto g
h:
	m.StepsLeft = b - 1
	Z = Fn7464(m, k, f, g)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		t = k
		u = c
		v = g
		w = 0
		goto a
	}
	l = Z
	goto i
j:
	A = ab
	goto k
l:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	d = l
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	r = d
	s = c
	C = g
r:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	goto m
o:
	m.StepsLeft = b - 1
	ad = Fn4592(m, 8)
	a = m.M
	b = m.StepsLeft
	B = 1
	ae = m.G1
	if ae == B {
		t = l
		u = c
		v = g
		w = B
		goto a
	}
	d = ad
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	q = c + 8
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = ah
	s = ai
	C = q
	goto r
s:
	m.StepsLeft = b - 1
	Fn7471(m, r, f, s)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		t = r
		u = s
		v = C
		w = 2
		goto a
	}
	goto t
n:
	m.G0 = p + 16
	m.StepsLeft = b
	return 0
}
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, C, D, E, F, G, i, H, I, J, K, j, o, p, s, L int32
	var N, O, P, Q, R, S, t, T, q, U, u, v, c, d, r, e int32
	var f, g, V, w, W, k, x, y, X, h, Y, z, Z, aa, A, B int32
	var ab, ac, ad, ae, af, ag, l, ah, ai, aj int32
	n = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	j = l0
	o = l1
	p = l2
	s = n
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	t = n
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	u = s
	v = n
h:
	d = j
	e = u
	g = v
	c = d
	r = e
	f = g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto i
	}
	h = r
j:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(t == z) != 0 {
		goto k
	}
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = H
	o = I
	p = J
	s = K
	goto d
n:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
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
	t = S
	goto f
g:
	if j == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	U = base.B2i32(q == 0)
	if q == 0 {
		goto a
	}
	u = U
	v = q
	goto h
i:
	switch f {
	case 0:
		goto a
	default:
	case 9, 10, 11, 12, 13, 32, 44:
		goto o
	}
	k = 0
	x = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch x {
	case 0, 9, 10, 11, 12, 13, 32, 44:
		goto q
	default:
	}
	y = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+k+y))))
	k = k + y
	x = X
	goto p
o:
	w = c + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = w
	e = f
	g = W
	c = d
	r = e
	f = g
	goto b
q:
	h = k
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, c, h, p)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto n
	}
	goto l
m:
	A = c + h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B != 0 {
		d = A
		e = h
		g = B
		c = d
		r = e
		f = g
		goto b
	}
	goto a
	goto a
}
func Fn8496(m *base.Module, l0 int32, l1 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, _consts[60]))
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
	aS = Fn7451(m, A, l)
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aW = Fn4459(m, o, x, C, B, D, 36)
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
	Fn8493(m, d, 4668, p, E)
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
func Fn8498(m *base.Module, l0 int32) {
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
	Fn4105(m, c)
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
	Fn7564(m, d)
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
	Fn4103(m, d)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[62]))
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
		h = 18725124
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
	Q = 18726620
ac:
	h = Q
	goto a
aa:
	h = 18725120
	goto a
Z:
	h = 18725116
	goto a
ab:
	Q = 18725052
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
	Fn3993(m, u, 16996086, e)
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
func Fn8547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ao, ap, aq, ar, as, i, at, au, av, aw, ax, d, j, V, W int32
	var X, ay, az, aA, aB, aC, aD, aE, s, aF, aG, Y, Z, k, t, l int32
	var aH, aa, aI, ab, aJ, aK, u, aL, aM, aN, v, I, aO, g, aP, aQ int32
	var ac, aR, J, aS, ad, aT, ae, aU, aV, aW, aX, aY, K, aZ, a0, a1 int32
	var w, x, af, a2, c, a3, a4, a5, a6, a7, a8, a9, n, ba, ag, bb int32
	var bc, o, bd, L, be, bf, N, bg, O, y, bh, bi, ah, bj, e, bk int32
	var bl, z, bm, bn, bo, f, bp, bq, A, br, B, bs, P, p, bt, bu int32
	var bv, ai, bw, bx, aj, C, by, ak, h, bz, D, E, F, G, bA, bB int32
	var bC, bD, bE, bF, Q, bG, bH, bI, al, bJ, am, bK, R, bL, an, H int32
	var bM, S, T, U, bN, bO, bP, bQ, bR, bS, q, bT, bU, bV int32
	var bW, bX int64
	r = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	d = l0
	j = l1
	V = r
	W = r
	X = r
i:
	ay = m.G1
	if ay == 2 {
		goto j
	}
	s = r
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	k = V
	t = W
	l = X
m:
	aH = m.G1
	if t != 0 {
		goto n
	}
	aa = 1
o:
	if aa == 0 {
		H = k
		goto c
	}
	aI = m.G1
	ab = 0
	if base.B2i32(aI == ab)|base.B2i32(s == ab) != 0 {
		goto p
	}
	u = t
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	v = k
	I = u
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	g = v
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	J = I
w:
	aS = m.G1
	if J != 0 {
		goto x
	}
	ad = 1
y:
	if ad == 0 {
		R = g
		goto f
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	am = d
A:
	bK = m.G1
	if am|bK == 0 {
		H = g
		goto c
	}
	R = g
f:
	bL = m.G1
	if bL != 0 {
		goto B
	}
	an = 6
C:
	H = an
c:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = at
	j = ax
	V = au
	W = av
	X = aw
	goto i
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = U
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return 0
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	s = aE
	goto k
l:
	aG = m.G0
	Y = aG - 16
	m.G0 = Y
	Z = 0
	k = Z
	t = base.B2i32(d == Z)
	l = Y
	goto m
n:
	aa = aH
	goto o
p:
	m.StepsLeft = b - 1
	aJ = Fn8548(m, d, j, l)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		S = k
		T = t
		U = 0
		goto d
	}
	u = aJ
	goto q
r:
	aM = base.B2i32(u == 0)
	if u == 0 {
		H = k
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = base.B2i32(aN != 10)
	I = aM
	goto s
t:
	if v != 0 {
		R = v
		goto f
	}
	g = 0
	goto u
v:
	m.StepsLeft = b - 1
	aQ = Fn8529(m, d, j, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		S = g
		T = I
		U = ac
		goto d
	}
	J = aQ
	goto w
x:
	ad = aS
	goto y
z:
	ae = 0
	aU = m.G1
	if aU == 2 {
		goto E
	}
	w = d
	x = j
	af = ae
F:
	a2 = m.G1
	if a2 != 0 {
		goto G
	}
	c = 0
H:
	a3 = m.G1
	if a3 == 2 {
		goto I
	}
	n = ae
J:
	ba = m.G1
	ag = 0
	if base.B2i32(ba == ag)|base.B2i32(n == ag) != 0 {
		goto K
	}
	o = x
L:
	bd = m.G1
	if bd != 0 {
		goto M
	}
	L = base.B2i32(o == 0)
N:
	be = m.G1
	if be == 0 {
		goto O
	}
	O = L
	y = o
P:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto Q
	}
	e = O
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	z = y
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 2) != 0 {
		goto U
	}
	f = z
V:
	bp = m.G1
	if bp == 0 {
		goto W
	}
	A = c
X:
	br = m.G1
	if br == 0 {
		goto Y
	}
	P = f
	p = A
Z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 3) != 0 {
		goto aa
	}
	ai = P
ab:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
	aj = p
ad:
	C = aj
e:
	by = m.G1
	if by != 0 {
		goto ae
	}
	ak = 0
af:
	h = ak
a:
	bz = m.G1
	if bz == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bJ = m.G1
	if bJ == 1 {
		S = g
		T = J
		U = 2
		goto d
	}
	am = al
	goto A
E:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	w = aZ
	x = a1
	af = a0
	goto F
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = G
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = F
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 12
	al = 0
	goto g
G:
	c = af
	goto H
I:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	n = a9
	goto J
K:
	m.StepsLeft = b - 1
	bb = Fn8522(m, w, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		D = w
		E = x
		F = c
		G = 0
		goto b
	}
	o = bb
	goto L
M:
	L = w
	goto N
O:
	if L != 0 {
		h = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bf != 10 {
		h = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bg = base.B2i32(N == 0)
	if N == 0 {
		h = c
		goto a
	}
	O = bg
	y = N
	goto P
Q:
	m.StepsLeft = b - 1
	bi = Fn4021(m, y, 18088648)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bj = m.G1
	if bj == ah {
		D = O
		E = y
		F = c
		G = ah
		goto b
	}
	e = bi
	goto R
S:
	bl = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = bl
	goto T
U:
	m.StepsLeft = b - 1
	bn = Fn4021(m, z, 18088712)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		D = e
		E = z
		F = c
		G = 2
		goto b
	}
	f = bn
	goto V
W:
	if f == 0 {
		h = c
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(f+8)))
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	bX = *(*int64)(unsafe.Add(a, uint32(bq+192)))
	A = base.B2i32(bW == bX)
	goto X
Y:
	if A == 0 {
		goto ah
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = base.B2i32(B == 2)
	if B == 2 {
		C = B
		goto e
	}
	P = bs
	p = B
	goto Z
ah:
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 2
	C = A
	goto e
aa:
	m.StepsLeft = b - 1
	bu = Fn8025(m, p)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		D = e
		E = P
		F = p
		G = 3
		goto b
	}
	ai = bu
	goto ab
ac:
	if ai == 0 {
		C = p
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bx != 10 {
		h = e
		goto a
	}
	aj = e
	goto ad
ae:
	ak = C
	goto af
ag:
	al = h
	goto g
B:
	an = R
	goto C
D:
	m.G0 = l + 16
	m.StepsLeft = b
	return H
}
func Fn8672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, P, Q, R, S, i, T, U, V, s, d, t, W, X, Y int32
	var Z, aa, ab, ac, j, ad, k, ae, af, u, ag, e, f, g, ah, v int32
	var ai, w, aj, ak, al, am, an, ao, ap, h, aq, ar, as, at, au, av int32
	var aw, ax, x, y, ay, az, z, aA, aB, aC, aD, aE, aF, A, aG, aH int32
	var aI, aJ, aK, B, aL, l, aM, c, aN, n, C, aO, o, p, D, aP int32
	var E, aQ, F, G, H, I, aR, aS, J, aT, K, L, N, aU, aV, aW int32
	var aX, aY, aZ, q, a0, a1, a2 int32
	_ = aS
	r = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	s = l2
	d = l3
	t = r
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	j = r
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	e = s
	f = d
	g = t
i:
	ah = m.G1
	if e != 0 {
		goto j
	}
	v = 1
k:
	if v != 0 {
		goto l
	}
	c = e
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	I = f
o:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto p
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
	i = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = T
	d = V
	t = U
	goto e
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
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
	j = ac
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == ae {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if k == af {
		goto a
	}
	u = d + 8
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	e = ag
	f = u
	g = k
	goto i
j:
	v = ah
	goto k
l:
	ai = m.G1
	w = 0
	if base.B2i32(ai == w)|base.B2i32(j == w) != 0 {
		goto q
	}
	l = e
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
t:
	c = l
	goto m
q:
	aj = m.G1
	if aj == 2 {
		goto u
	}
	h = 1
v:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto w
	}
	x = 0
x:
	if base.B2i32(aq == 0)|base.B2i32(x == 0) != 0 {
		goto y
	}
	z = h
z:
	aA = m.G1
	if aA == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = m.G1
	if aL == 1 {
		K = e
		L = f
		N = 0
		goto b
	}
	l = B
	goto r
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = ap
	goto v
B:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = y
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + A
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = h
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + A
	B = 0
	goto c
w:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	x = ax
	goto x
y:
	y = 0
	m.StepsLeft = b - 1
	ay = Fn3063(m, y, h)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto B
	}
	z = ay
	goto z
A:
	B = z
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto t
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	C = n & 8192
	if C != 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = aO
D:
	if 0 < o {
		goto E
	}
	H = n
F:
	I = H
	goto o
C:
	o = int32(uint32(n)>>15) & 127
	goto D
E:
	p = 0
	D = o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+20)))
	E = aP
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(E+p)))
	if g == aQ {
		goto a
	}
	F = p + 4
	G = D - 1
	if G != 0 {
		p = F
		D = G
		goto G
	}
	H = F
	goto F
H:
	E = c + 12
	goto I
p:
	m.StepsLeft = b - 1
	aS = Fn3077(m, c, g)
	a = m.M
	b = m.StepsLeft
	J = 1
	aT = m.G1
	if aT == J {
		K = c
		L = I
		N = J
		goto b
	}
	goto a
	goto a
}
func Fn8707(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, x, y, z, l, A, B, c, e, C, D, E, F, G int32
	var H, I, f, J, n, K, o, p, L, d, q, g, r, N, s, O int32
	var P, Q, t, R, S, T, U, h, V, W, X, i, j, Y, Z, aa int32
	var ab, ac, ad, u, ae, af, ag int32
	k = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	c = l0
	e = l1
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	f = k
f:
	J = m.G1
	if J != 0 {
		goto g
	}
	n = base.B2i32(c == 0)
h:
	K = m.G1
	if K == 0 {
		goto i
	}
j:
	N = m.G1
	s = 0
	if base.B2i32(N == s)|base.B2i32(f == s) != 0 {
		goto k
	}
l:
	P = m.G1
	if P == 0 {
		goto m
	}
a:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	S = m.G1
	if S == 0 {
		goto p
	}
q:
	T = m.G1
	if T == 0 {
		goto r
	}
	h = c
s:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	X = m.G1
	if X == 0 {
		goto v
	}
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = A
	e = B
	goto d
b:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 8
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
	f = I
	goto f
g:
	n = k
	goto h
i:
	if n != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&31 != 2 {
		goto a
	}
	p = 8194
	if o&p == p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = e
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	d = L
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = d | 131072
	if d != q {
		goto x
	}
y:
	goto j
x:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == g {
		goto z
	}
	r = g
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if g != d {
		d = g
		goto w
	}
	goto y
z:
	r = q
	goto A
k:
	m.StepsLeft = b - 1
	Fn3399(m, c, 4721, e)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		i = c
		j = 0
		goto b
	}
	goto l
m:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn3996(m, c, 2)
	a = m.M
	b = m.StepsLeft
	t = 1
	R = m.G1
	if R == t {
		i = c
		j = t
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	h = U
	goto s
t:
	m.StepsLeft = b - 1
	Fn3993(m, h, 16803866, 0)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		i = h
		j = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Z, aa, ab, ac, ad, g, ae, af, ag, ah, ai, j, p, h, D int32
	var E, aj, ak, al, am, an, ao, ap, k, aq, ar, F, l, e, as, G int32
	var f, c, H, at, au, n, av, I, aw, ax, d, ay, az, J, aA, aB int32
	var K, q, L, N, O, P, Q, aC, R, S, T, aD, aE, r, aF, U int32
	var aG, aH, aI, aJ, aK, s, aL, aM, aN, t, u, v, aO, aP, aQ, aR int32
	var aS, aT, aU, w, aV, V, aW, aX, x, aY, W, aZ, a0, X, Y, a1 int32
	var a2, a3, a4, a5, a6, y, a7, a8, a9, ba, bb, z, A, B, C, bc int32
	var bd, be, bf, bg, bh, i, bi, bj, bk int32
	o = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	j = l0
	p = l1
	h = l2
	D = o
	E = o
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = o
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	l = D
	e = E
h:
	as = m.G1
	if l != 0 {
		goto i
	}
	G = 1
j:
	if G != 0 {
		goto k
	}
	O = j
	P = p
	Q = l
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	R = O
	S = P
	T = Q
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	r = R
p:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(k == 2) != 0 {
		goto q
	}
r:
	bb = m.G1
	if bb == 0 {
		goto s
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
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ae
	p = ai
	h = af
	D = ag
	E = ah
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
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
	k = ap
	goto f
g:
	ar = m.G0
	F = ar - 16
	m.G0 = F
	l = base.B2i32(j <= 0)
	e = F
	goto h
i:
	G = as
	goto j
k:
	f = j
	c = p
	H = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = m.G1
	if at == 0 {
		goto u
	}
	n = H
v:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(k == I) != 0 {
		goto w
	}
	d = n
x:
	ay = m.G1
	if ay|d == 0 {
		R = f
		S = c
		T = d
		goto n
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	L = f
	N = c
B:
	O = L
	P = N
	Q = d
	goto l
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	n = e + 12
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn7957(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		z = f
		A = c
		B = n
		C = 0
		goto a
	}
	d = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn8720(m, h, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aA = m.G1
	if aA == J {
		z = f
		A = c
		B = d
		C = J
		goto a
	}
	goto z
A:
	K = c + 4
	q = f - 1
	if q != 0 {
		f = q
		c = K
		H = d
		goto t
	}
	L = q
	N = K
	goto B
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
o:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = aE
	goto p
q:
	U = 0
	aG = m.G1
	if aG == 2 {
		goto C
	}
	t = h
	u = r
	v = U
D:
	aO = m.G1
	if aO == 2 {
		goto E
	}
	w = U
F:
	aV = m.G1
	V = 0
	if base.B2i32(aV == V)|base.B2i32(w == V) != 0 {
		goto G
	}
	x = v
H:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(w == 1) != 0 {
		goto I
	}
J:
	a0 = m.G1
	if a0 == 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 1 {
		z = r
		A = S
		B = T
		C = 2
		goto a
	}
	goto r
C:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 12
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = aL
	u = aN
	v = aM
	goto D
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = Y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	goto L
E:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = aU
	goto F
G:
	m.StepsLeft = b - 1
	aW = Fn7538(m, 16820188)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		X = v
		Y = 0
		goto b
	}
	x = aW
	goto H
I:
	m.StepsLeft = b - 1
	Fn4121(m, x, t, u)
	a = m.M
	b = m.StepsLeft
	W = 1
	aZ = m.G1
	if aZ == W {
		X = x
		Y = W
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, am, an, ao, ap, aq, k, ar, as, at, au, av, o, v, l, O int32
	var P, aw, ax, ay, az, aA, aB, aC, p, aD, aE, Q, q, f, aF, R int32
	var g, d, S, aG, aH, r, aI, T, aJ, aK, e, aL, aM, U, aN, aO int32
	var V, w, W, X, Y, Z, aa, aP, ab, ac, ad, aQ, aR, x, aS, y int32
	var aT, aU, aV, aW, aX, z, aY, aZ, a0, c, A, ae, a1, a2, a3, a4 int32
	var a5, a6, a7, s, a8, af, h, ag, a9, B, ba, ah, ai, C, bb, aj int32
	var bc, bd, t, be, i, j, bf, bg, ak, bh, al, D, E, bi, bj, bk int32
	var F, G, H, bl, bm, bn, bo, bp, bq, I, br, bs, bt, bu, bv, J int32
	var K, L, N, bw, bx, by, bz, bA, bB, n, bC, bD, bE int32
	u = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	o = l0
	v = l1
	l = l2
	O = u
	P = u
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	p = u
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	q = O
	f = P
i:
	aF = m.G1
	if q != 0 {
		goto j
	}
	R = 1
k:
	if R != 0 {
		goto l
	}
	Y = o
	Z = v
	aa = q
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	ab = Y
	ac = Z
	ad = aa
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	x = ab
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 2) != 0 {
		goto r
	}
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = ar
	v = av
	l = as
	O = at
	P = au
	goto e
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = N
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = b
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	p = aC
	goto g
h:
	aE = m.G0
	Q = aE - 16
	m.G0 = Q
	q = base.B2i32(o <= 0)
	f = Q
	goto i
j:
	R = aF
	goto k
l:
	g = o
	d = v
	S = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto v
	}
	r = S
w:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(p == T) != 0 {
		goto x
	}
	e = r
y:
	aL = m.G1
	if aL|e == 0 {
		ab = g
		ac = d
		ad = e
		goto o
	}
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	W = g
	X = d
C:
	Y = W
	Z = X
	aa = e
	goto m
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	r = f + 12
	goto w
x:
	m.StepsLeft = b - 1
	aJ = Fn7957(m, r)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = g
		K = d
		L = r
		N = 0
		goto b
	}
	e = aJ
	goto y
z:
	m.StepsLeft = b - 1
	Fn8726(m, l, e)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		J = g
		K = d
		L = e
		N = U
		goto b
	}
	goto A
B:
	V = d + 4
	w = g - 1
	if w != 0 {
		g = w
		d = V
		S = e
		goto u
	}
	W = w
	X = V
	goto C
n:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
p:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = aR
	goto q
r:
	y = 0
	aT = m.G1
	if aT == 2 {
		goto D
	}
	c = l
	A = x
	ae = y
E:
	a1 = m.G1
	if a1 == 2 {
		goto F
	}
	s = y
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	h = ae
	ag = y
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
	C = h
K:
	bb = m.G1
	aj = 0
	if base.B2i32(bb == aj)|base.B2i32(s == aj) != 0 {
		goto L
	}
	t = C
M:
	be = m.G1
	if base.B2i32(be == 0)&base.B2i32(t != 10) != 0 {
		D = c
		E = t
		goto N
	}
	i = c
	j = t
a:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(s == 1) != 0 {
		goto O
	}
	al = j
P:
	D = i
	E = al
N:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(s == 2) != 0 {
		goto Q
	}
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
T:
	bu = m.G1
	if bu == 1 {
		J = x
		K = ac
		L = ad
		N = 2
		goto b
	}
	goto s
D:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = aY
	A = a0
	ae = aZ
	goto E
c:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
	goto T
F:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a7
	goto G
H:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	h = af
	ag = base.B2i32(af&8223 != 8194)
	goto I
J:
	if ag == 0 {
		goto U
	}
	if c == 0 {
		i = c
		j = h
		goto a
	}
	if c&3 != 0 {
		i = c
		j = h
		goto a
	}
	ai = base.B2i32(h&31 != 3)
	if h&31 != 3 {
		i = c
		j = ai
		goto a
	}
	C = ai
	goto K
U:
	B = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if ba&30 == 2 {
		goto V
	}
	ah = c
W:
	i = ah
	j = B
	goto a
V:
	ah = B
	goto W
L:
	m.StepsLeft = b - 1
	bc = Fn7536(m, 16978003, 41)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		F = c
		G = C
		H = 0
		goto c
	}
	t = bc
	goto M
O:
	m.StepsLeft = b - 1
	bg = Fn7536(m, 16977815, 40)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bh = m.G1
	if bh == ak {
		F = i
		G = j
		H = ak
		goto c
	}
	al = bg
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4121(m, E, D, A)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		F = D
		G = E
		H = 2
		goto c
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aX = Fn7957(m, t)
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
	bm = Fn7932(m, c)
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
	bs = Fn6096(m, d, 5, 16860765, 3377)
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
	bw = Fn7941(m, x)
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
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	T = bA
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16860708, o)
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
	Fn8727(m, r, e, g, 0)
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
	bR = Fn7945(m, e)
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
	ay = 16978003
ar:
	C = ay
	Z = ax
	goto ak
d:
	ax = 40
	ay = 16977815
	goto ar
al:
	m.StepsLeft = b - 1
	ce = Fn7536(m, C, Z)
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
	Fn4121(m, aa, i, X)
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
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, W, X, Y, Z, aa, g, ab, ac, ad, ae, d, c, e, H, af int32
	var ag, ah, ai, aj, ak, al, f, am, I, an, h, J, ao, K, ap, aq int32
	var ar, i, j, as, at, L, au, N, av, aw, ax, k, l, ay, az, aA int32
	var aB, aC, aD, v, aE, aF, aG, n, w, o, aH, aI, aJ, aK, aL, aM int32
	var aN, x, aO, O, aP, aQ, aR, P, aS, aT, Q, aU, aV, aW, aX, aY int32
	var aZ, y, a0, a1, a2, R, a3, S, a4, a5, a6, z, A, a7, a8, a9 int32
	var ba, bb, bc, B, bd, be, bf, p, C, D, bg, bh, bi, bj, bk, bl int32
	var bm, E, bn, T, bo, bp, bq, U, br, bs, V, bt, bu, bv, bw, bx int32
	var by, F, bz, bA, bB, bC, bD, q, r, s, t, bE, bF, bG, bH, bI int32
	var bJ, u, bK, bL, bM int32
	_, _ = aR, bq
	G = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	d = l0
	c = l1
	e = l2
	H = G
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	f = G
i:
	am = m.G1
	I = 1
	an = m.G1
	if an != 0 {
		goto j
	}
	h = base.B2i32(I < d)
k:
	if h != 0 {
		goto l
	}
	J = I
m:
	if J != 0 {
		goto n
	}
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	i = d
	j = h
q:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	N = i
s:
	av = m.G1
	if av == 0 {
		goto t
	}
	k = N
	l = j
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	S = k
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	z = S
	A = c
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	bD = m.G1
	if bD == 0 {
		goto B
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
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ab
	c = ae
	e = ac
	H = ad
	goto g
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = t
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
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
	f = al
	goto i
j:
	h = H
	goto k
l:
	J = am
	goto m
n:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(f == K) != 0 {
		goto C
	}
D:
	aq = m.G1
	if aq == 0 {
		goto E
	}
	goto o
C:
	m.StepsLeft = b - 1
	Fn8601(m, d, 2, -1)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		q = d
		r = c
		s = h
		t = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = d - 2
	j = c + 8
	goto q
r:
	m.StepsLeft = b - 1
	at = Fn8697(m, i, j, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	au = m.G1
	if au == L {
		q = i
		r = c
		s = j
		t = L
		goto a
	}
	N = at
	goto s
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	k = ax
	l = aw
	goto u
v:
	az = m.G1
	if az == 2 {
		goto F
	}
	n = e
	w = k
	o = l
G:
	aH = m.G1
	if aH == 2 {
		goto H
	}
	x = 0
I:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(x == O) != 0 {
		goto J
	}
K:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(x == 1) != 0 {
		goto L
	}
M:
	aT = m.G1
	if aT == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = m.G1
	if a3 == 1 {
		q = k
		r = c
		s = l
		t = 2
		goto a
	}
	S = R
	goto w
F:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	n = aE
	w = aF
	o = aG
	goto G
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	R = 0
	goto b
H:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	x = aN
	goto I
J:
	m.StepsLeft = b - 1
	Fn8498(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		Q = 0
		goto c
	}
	goto K
L:
	m.StepsLeft = b - 1
	aR = Fn8501(m, n, w, o)
	a = m.M
	b = m.StepsLeft
	P = 1
	aS = m.G1
	if aS == P {
		Q = P
		goto c
	}
	goto M
N:
	R = o
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a6 = *(*int32)(unsafe.Add(a, _consts[64]))
	z = a6
	A = a5
	goto y
z:
	a8 = m.G1
	if a8 == 2 {
		goto O
	}
	p = e
	C = z
	D = A
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	E = 0
R:
	bn = m.G1
	T = 0
	if base.B2i32(bn == T)|base.B2i32(E == T) != 0 {
		goto S
	}
T:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(E == 1) != 0 {
		goto U
	}
V:
	bs = m.G1
	if bs == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		q = z
		r = A
		s = l
		t = 3
		goto a
	}
	goto A
O:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	be = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	p = bd
	C = be
	D = bf
	goto P
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = V
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	goto d
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	E = bm
	goto R
S:
	m.StepsLeft = b - 1
	Fn8498(m, p)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		V = 0
		goto e
	}
	goto T
U:
	m.StepsLeft = b - 1
	bq = Fn8501(m, p, C, D)
	a = m.M
	b = m.StepsLeft
	U = 1
	br = m.G1
	if br == U {
		V = U
		goto e
	}
	goto V
B:
	m.StepsLeft = b
	return e
}
func Fn8823(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = Fn7945(m, c)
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
	ak = Fn4749(m, p, o, 4761, G)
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
func Fn8846(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, z, A, B, C, f, D, E, F, G, i, q, r, s, H int32
	var I, J, K, L, N, O, t, P, Q, j, d, R, c, S, T, U int32
	var V, W, X, u, Y, Z, k, aa, v, ab, l, ac, g, n, o, p int32
	var ad, w, x, ae, af, ag, ah, ai, aj, ak, al, h, am, an, ao int32
	e = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	i = l0
	q = e
	r = e
	s = e
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = e
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	n = q
	o = r
	p = s
g:
	ad = m.G1
	w = 0
	if base.B2i32(ad == w)|base.B2i32(t == w) != 0 {
		goto h
	}
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = D
	q = E
	r = G
	s = F
	goto c
l:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	Q = m.G0
	j = Q - 16
	m.G0 = j
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = R
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 0 {
		goto n
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V&2147418113 == 1717960705 {
		goto p
	}
	u = c + 28
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(u) < uint32(Y+Z<<2) {
		c = u
		goto m
	}
	g = 0
a:
	n = g
	o = d
	p = j
	goto g
q:
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aa&2 != 0 {
		g = k
		goto a
	}
	v = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v-4)))
	l = ab & -4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac&2 == 0 {
		v = l
		goto r
	}
	g = l
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if T != 0 {
		goto q
	}
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	g = X
	goto a
h:
	x = 1
	m.StepsLeft = b - 1
	Fn8653(m, o, n, x, i)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == x {
		goto l
	}
	goto i
j:
	m.G0 = p + 16
	goto k
}
func Fn8848(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, z, A, B, C, f, D, E, F, G, i, q, r, s, H int32
	var I, J, K, L, N, O, t, P, Q, j, d, R, c, S, T, U int32
	var V, W, X, u, Y, Z, k, aa, v, ab, l, ac, g, n, o, p int32
	var ad, w, x, ae, af, ag, ah, ai, aj, ak, al, h, am, an, ao int32
	e = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	i = l0
	q = e
	r = e
	s = e
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = e
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	n = q
	o = r
	p = s
g:
	ad = m.G1
	w = 0
	if base.B2i32(ad == w)|base.B2i32(t == w) != 0 {
		goto h
	}
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = D
	q = E
	r = G
	s = F
	goto c
l:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	Q = m.G0
	j = Q - 16
	m.G0 = j
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = R
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 0 {
		goto n
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V&2147418113 == 1717960705 {
		goto p
	}
	u = c + 28
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(u) < uint32(Y+Z<<2) {
		c = u
		goto m
	}
	g = 0
a:
	n = g
	o = d
	p = j
	goto g
q:
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aa&2 != 0 {
		g = k
		goto a
	}
	v = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v-4)))
	l = ab & -4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ac&2 == 0 {
		v = l
		goto r
	}
	g = l
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if T != 0 {
		goto q
	}
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	g = X
	goto a
h:
	x = 0
	m.StepsLeft = b - 1
	Fn8653(m, o, n, x, i)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto l
	}
	goto i
j:
	m.G0 = p + 16
	goto k
}
func Fn8849(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ar, as, at, au, av, n, aw, ax, ay, az, d, K, L, N, aA int32
	var aB, aC, aD, aE, aF, aG, O, aH, aI, y, o, aJ, aK, P, Q, R int32
	var S, p, z, A, T, aL, q, aM, aN, U, h, r, aO, V, aP, W int32
	var s, aQ, aR, aS, aT, aU, B, aV, aW, aX, i, X, Y, aY, aZ, a0 int32
	var a1, a2, a3, a4, C, a5, a6, a7, t, D, a8, u, a9, ba, bb, e int32
	var f, j, Z, bc, bd, be, aa, k, ab, bf, v, bg, ac, bh, bi, E int32
	var bj, ad, F, bk, bl, ae, bm, af, l, bn, bo, ag, G, bp, bq, ah int32
	var w, br, ai, aj, ak, bs, bt, bu, bv, bw, bx, H, by, bz, bA, al int32
	var bB, I, bC, am, bD, bE, bF, g, an, bG, ao, bH, ap, aq, J, bI int32
	var bJ, bK, bL, bM, bN, bO, x, bP, bQ, bR int32
	c = 0
	ar = m.G1
	if ar == 2 {
		goto g
	}
	d = l0
	K = c
	L = c
	N = c
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	O = c
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	S = c
	p = K
	z = L
	A = N
	T = c
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	h = p
	r = A
n:
	aO = m.G1
	if h != 0 {
		goto o
	}
	V = 1
p:
	if V != 0 {
		goto q
	}
	am = h
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	aq = am
t:
	J = aq
b:
	bI = m.G1
	if bI == 0 {
		goto u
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
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = aw
	K = ay
	L = az
	N = ax
	goto h
v:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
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
	O = aG
	goto j
k:
	aI = m.G0
	y = aI - 16
	m.G0 = y
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o+4)))
	P = 2
	Q = aJ + aK<<(uint(P)%32)
	R = *(*int32)(unsafe.Add(a, uint32(o+8)))
	S = Q
	p = P
	z = y
	A = R
	T = base.B2i32(uint32(Q) <= uint32(R))
	goto l
m:
	if T == 0 {
		goto w
	}
x:
	if d == 0 {
		J = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	J = p
	goto b
y:
	h = base.B2i32(d == 0)
	r = q
	goto n
w:
	q = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aN&128 == 0 {
		goto y
	}
	U = q + 28
	if uint32(U) < uint32(S) {
		q = U
		goto z
	}
	goto x
o:
	V = aO
	goto p
q:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(O == W) != 0 {
		goto A
	}
	I = h
B:
	bC = m.G1
	if bC == 0 {
		goto C
	}
D:
	am = I
	goto r
A:
	s = 0
	aQ = m.G1
	if aQ == 2 {
		goto E
	}
	i = r
	X = s
	Y = s
F:
	aY = m.G1
	if aY == 2 {
		goto G
	}
	C = s
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	t = X
	D = Y
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	e = i
	f = t
	j = D
	Z = s
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	k = f
	ab = Z
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	v = e
P:
	bg = m.G1
	ac = 0
	if base.B2i32(bg == ac)|base.B2i32(C == ac) != 0 {
		goto Q
	}
	E = k
R:
	bj = m.G1
	if bj == 0 {
		l = E
		goto c
	}
	ad = v
	F = E
S:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(C == 1) != 0 {
		goto T
	}
	af = F
U:
	l = af
c:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	ag = l
W:
	G = ag
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	ah = G
Z:
	w = ah
a:
	br = m.G1
	if br == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = m.G1
	if bB == 1 {
		goto v
	}
	I = al
	goto B
E:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 12
	aU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	i = aV
	X = aW
	Y = aX
	goto F
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	al = 0
	goto d
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = a4
	goto H
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	t = 0
	D = a7 & 128
	goto J
K:
	if D != 0 {
		w = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a9 = base.B2i32(u == 0)
	if u == 0 {
		w = t
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	e = bb
	f = ba
	j = u
	Z = a9
	goto L
M:
	if e != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(f)))
		k = aa
		ab = base.B2i32(aa == e)
		goto N
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if bd&31 == 0 {
		G = f
		goto X
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+36)))
	l = be
	goto c
O:
	if ab != 0 {
		ad = e
		F = k
		goto S
	}
	v = (e - k) >> 2
	goto P
Q:
	m.StepsLeft = b - 1
	bh = Fn5675(m, j, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		ai = v
		aj = k
		ak = 0
		goto e
	}
	E = bh
	goto R
T:
	m.StepsLeft = b - 1
	bl = Fn5674(m, j, 0)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bm = m.G1
	if bm == ae {
		ai = ad
		aj = F
		ak = ae
		goto e
	}
	af = bl
	goto U
V:
	if l != 0 {
		w = l
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ag = bo
	goto W
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(G+36)))
	ah = bq
	goto Z
aa:
	al = w
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	goto D
s:
	bE = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	if an&31 == 5 {
		ap = g
		goto ab
	}
f:
	if an&8192 != 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ao = bG
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bH
ab:
	aq = ap
	goto t
ac:
	ao = g + 12
	goto ad
u:
	m.G0 = z + 16
	m.StepsLeft = b
	return J
}
func Fn8887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	ac = Fn7932(m, e)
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
	af = Fn7932(m, j)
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
	Fn8469(m, i, r)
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
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, C, D, E, F, G, b, H, I, J, K, L, N, O, P, Q int32
	var R, S, g, h, d, i, s, t, u, v, w, x, y, T, U, V int32
	var W, X, Y, Z, z, aa, ab, ac, ad, ae, af, ag, ah, ai, j, k int32
	var l, n, o, p, q, r, aj, A, ak, al, B, am, an, ao, ap, aq int32
	var ar, as, c, at, au, av int32
	e = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	s = e
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
b:
	T = m.G1
	if T == 2 {
		goto c
	}
	z = e
d:
	aa = m.G1
	if aa == 0 {
		goto e
	}
	j = d
	k = s
	l = t
	n = u
	o = v
	p = w
	q = x
	r = y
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
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 44
	G = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = H
	h = I
	d = J
	i = K
	s = S
	t = L
	u = N
	v = O
	w = P
	x = Q
	y = R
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
	c = *(*int32)(unsafe.Add(a, uint32(as)))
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 44
	m.StepsLeft = f
	return 0
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = Z
	goto d
e:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	af = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = ai
	k = ah
	l = ab
	n = ac
	o = ad
	p = ae
	q = af
	r = ag
	goto f
g:
	m.StepsLeft = f - 1
	ak = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, r, k, j)
	a = m.M
	f = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto j
	}
	B = ak
	goto h
i:
	m.StepsLeft = f
	return B
}
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, h, z int32
	var c, k, l, n, o, ad, ae, af, ag, ah, ai, aj, p, ak, al, i int32
	var am, an, q, r, A, B, C, ao, D, E, ap, j, s, aq, F, G int32
	var ar, as, f, t, at, au, av, aw, ax, ay, u, v, w, x, y, az int32
	var aA, H, aB, I, aC, J, K, L, N, O, P, Q, aD, aE, aF, aG int32
	var aH, aI, e, aJ, aK, aL int32
	g = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	h = l0
	z = l1
	c = l2
	k = l3
	l = g
	n = g
	o = g
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	p = g
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	i = z
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	j = h
	s = i
j:
	aq = m.G1
	F = 0
	if base.B2i32(aq == F)|base.B2i32(p == F) != 0 {
		goto k
	}
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	f = j
	t = s
a:
	at = m.G1
	if at == 0 {
		goto n
	}
	u = t
	v = c
	w = l
	x = n
	y = o
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	I = f
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 28
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = W
	z = X
	c = Y
	k = Z
	l = ac
	n = aa
	o = ab
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 28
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
	p = aj
	goto f
g:
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	i = al
	goto h
i:
	if i != 0 {
		f = h
		t = i
		goto a
	}
	an = m.G0
	q = 16
	r = an - q
	m.G0 = r
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A+28)))
	C = *(*int32)(unsafe.Add(a, uint32(B+12)))
	ao = *(*int32)(unsafe.Add(a, uint32(B+q)))
	D = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	m.G0 = r + q
	E = base.B2i32(D == C)
	if D == C {
		f = h
		t = E
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	j = ap
	s = E
	goto j
k:
	G = 0
	m.StepsLeft = b - 1
	Fn3993(m, j, 16820765, G)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		J = j
		K = s
		L = c
		N = l
		O = n
		P = o
		Q = G
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	u = au
	v = ay
	w = ax
	x = av
	y = aw
	goto o
p:
	m.StepsLeft = b - 1
	aA = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, u, x, y, w, v)
	a = m.M
	b = m.StepsLeft
	H = 1
	aB = m.G1
	if aB == H {
		J = f
		K = u
		L = v
		N = w
		O = x
		P = y
		Q = H
		goto b
	}
	I = aA
	goto q
r:
	m.StepsLeft = b
	return I
}
func Fn9070(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, o, K, L, N, c, e, w, O, P, Q int32
	var R, S, T, U, j, V, d, W, X, x, y, z, f, g, Y, p int32
	var A, Z, B, aa, ab, ac, C, ad, D, ae, k, af, ag, E, ah, q int32
	var ai, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = i
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	z = i
	f = e
	g = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	B = 0
	if base.B2i32(Z == B)|base.B2i32(j == B) != 0 {
		goto m
	}
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	k = c
r:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = k
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	h = q
	l = f
	n = g
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	al = m.G1
	if al == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = K
	e = N
	w = L
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
	m.StepsLeft = b
	return 0
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	j = U
	goto f
g:
	d = w
	goto h
i:
	if d != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	if c&3 != 0 {
		h = c
		l = e
		n = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = x & -2
	z = y
	f = x
	g = y
	goto j
k:
	p = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18090968 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 18090968)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad
A:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	k = ae
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn9055(m, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	ah = m.G1
	if ah == E {
		r = k
		s = f
		t = g
		u = E
		goto b
	}
	q = ag
	goto t
u:
	m.StepsLeft = b
	return q
v:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16836960)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		r = h
		s = l
		t = n
		u = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9085(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, ai, h, aj, ak, al, am, i, z, A, B, an int32
	var ao, ap, aq, ar, as, at, C, au, av, q, D, E, F, G, H, aw int32
	var j, ax, I, k, J, l, ay, K, az, L, N, O, P, Q, aA, r int32
	var s, aB, R, g, aC, aD, aE, aF, aG, c, aH, aI, aJ, aK, aL, aM int32
	var aN, n, e, t, S, u, T, v, aO, aP, aQ, aR, aS, aT, aU, U int32
	var aV, aW, V, o, aX, W, aY, aZ, X, a0, Y, Z, a1, aa, w, x int32
	var y, a2, ab, a3, a4, a5, a6, a7, a8, a9, ba, ac, bb, ad, bc, bd int32
	var be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var p, bt, bu, bv int32
	_ = a3
	f = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	i = l0
	z = f
	A = f
	B = f
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	C = f
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	I = f
	k = z
	J = A
	l = B
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	s = J
n:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(C == R) != 0 {
		goto o
	}
b:
	bm = m.G1
	if bm == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = aj
	z = am
	A = ak
	B = al
	goto h
r:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	m.StepsLeft = b
	return
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = at
	goto j
k:
	av = m.G0
	q = av - 16
	m.G0 = q
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if E != 0 {
		j = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if H == G {
		j = G
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+12)))
	j = aw
c:
	ax = *(*int32)(unsafe.Add(a, uint32(D+44)))
	I = base.B2i32(j != ax)
	k = q
	J = j
	l = D
	goto l
m:
	if I == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if N != 0 {
		r = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(O+28)))
	if Q == P {
		r = P
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	r = aA
d:
	s = r
	goto n
s:
	K = l + 48
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	goto b
o:
	g = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	n = s
	e = l
	t = i
	S = g
	u = g
	T = g
	v = g
u:
	aO = m.G1
	if aO == 2 {
		goto v
	}
	U = g
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
	o = S
y:
	aX = m.G1
	if aX == 0 {
		goto z
	}
	W = u
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	w = W
	x = T
	y = v
C:
	a2 = m.G1
	ab = 0
	if base.B2i32(a2 == ab)|base.B2i32(U == ab) != 0 {
		goto D
	}
E:
	a5 = m.G1
	if a5 == 0 {
		goto F
	}
a:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
e:
	ba = m.G1
	if ba == 0 {
		goto H
	}
f:
	bl = m.G1
	if bl == 1 {
		goto r
	}
	goto b
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = aH
	e = aI
	t = aL
	S = aN
	u = aJ
	T = aM
	v = aK
	goto u
I:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	goto f
v:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	U = aU
	goto w
x:
	aW = m.G0
	V = aW - 16
	m.G0 = V
	o = V
	goto y
z:
	if u != 0 {
		goto e
	}
	W = e + 40
	goto A
B:
	if v != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+184)))
	if aZ == 0 {
		goto a
	}
	X = e + 168
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if a0 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	Z = Y + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(a1+24)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[66]))) = 0
	w = X
	x = aa + 112
	y = Z
	goto C
D:
	m.StepsLeft = b - 1
	a3 = Fn9662(m, x)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto I
	}
	goto E
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	m.StepsLeft = b - 1
	Fn8091(m, a7+104)
	a = m.M
	b = m.StepsLeft
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a8 != 0 {
		goto J
	}
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = n
	goto e
H:
	ac = e + 48
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	m.G0 = o + 16
	goto f
p:
	m.G0 = k + 16
	goto q
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	W = Fn9182(m, h, 28, 4)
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
func Fn9280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	W = Fn9182(m, h, 24, 4)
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
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, J, K, L, N, e, O, P, Q, R, S, T, d, l, n int32
	var g, h, w, U, V, W, X, Y, Z, aa, x, ab, ac, c, ad, ae int32
	var y, z, j, i, A, o, B, af, C, D, p, E, q, r, s, t int32
	var u, k, ag, F, ah, ai, aj, ak, al, am, an, ao, f, ap, aq, ar int32
	var as, G, H, at, au int64
	v = 0
	I = m.G1
	if I == 2 {
		goto a
	}
	d = l0
	l = l1
	n = l2
	g = l3
	h = l4
	w = v
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	x = v
d:
	ab = m.G1
	if ab == 0 {
		goto e
	}
	q = d
	r = l
	s = n
	t = g
	u = h
	k = w
f:
	ag = m.G1
	F = 0
	if base.B2i32(ag == F)|base.B2i32(x == F) != 0 {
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
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = O
	l = P
	n = Q
	g = R
	h = S
	w = T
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
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
	m.StepsLeft = b
	return
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = aa
	goto d
e:
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	ad = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+172)))
	y = *(*int32)(unsafe.Add(a, uint32(d+200)))
	if h != 0 {
		goto l
	}
	p = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if p != 0 {
		goto n
	}
	E = h
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	q = d + 264
	r = d + 4
	s = ad - y
	t = y - ae
	u = c + 8
	k = c
	goto f
l:
	z = 0
	j = g
	i = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 8 {
		goto q
	}
	A = 8
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	G = as ^ base.I64_extend_i32_u(z)*72340172838076673
	H = -9187201950435737472
	if (72340172838076672-G|G)&H == H {
		j = j + A
		i = i - A
		goto p
	}
r:
	o = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = o + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af == z {
		D = B
		goto t
	}
	C = o + 1
	if i != C {
		o = C
		goto s
	}
u:
	D = 0
t:
	p = D
	goto m
q:
	if i == 0 {
		goto u
	}
	goto r
n:
	E = p - g
	goto o
g:
	m.StepsLeft = b - 1
	Fn9232(m, r, q, t, s, 320, u, k)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto k
	}
	goto h
i:
	m.G0 = k + 32
	goto j
}
func Fn9402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, z, A, B, C, D, i, E, F, G, e, l, n, H, I, J int32
	var K, L, N, O, o, P, Q, p, R, q, r, S, s, f, h, b int32
	var g, t, j, T, U, u, v, w, V, x, W, y, X, Y, Z, aa int32
	var ab, ac, ad, ae, k, af, ag, ah int32
	var ai int64
	d = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	e = l0
	l = d
	n = d
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	o = d
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	s = l1
	f = l2
	h = l
	b = n
	g = d
	t = d
	j = d
h:
	T = m.G1
	if T == 0 {
		goto i
	}
j:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(o == y) != 0 {
		goto k
	}
a:
	Y = m.G1
	if Y == 0 {
		goto l
	}
m:
	m.StepsLeft = c
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = E
	l = G
	n = F
	goto d
n:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 12
	m.StepsLeft = c
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	o = O
	goto f
g:
	Q = m.G0
	p = Q - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	R = *(*int32)(unsafe.Add(a, uint32(e+200)))
	q = *(*int32)(unsafe.Add(a, uint32(e+172)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	S = *(*int32)(unsafe.Add(a, uint32(e+424)))
	s = r
	f = l2 - q
	h = l1 + 4
	b = p
	g = S
	t = base.B2i32(r == 0)
	j = R - q
	goto h
i:
	if t == 0 {
		goto o
	}
	if j == f-g {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	goto j
o:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	u = U + s<<3
	v = u - 8
	if v == 0 {
		goto p
	}
	w = u - 4
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if V-x == f-g {
		goto a
	}
	if x != g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	goto a
p:
	if j != f-g {
		goto b
	}
	goto a
k:
	m.StepsLeft = c - 1
	Fn9539(m, e, h, b)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto n
	}
	goto a
l:
	m.G0 = b + 16
	goto m
}
func Fn9403(m *base.Module, l0 int32, l1 int32) {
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
	aa = Fn9182(m, k, c, y)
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
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, F, G, H, I, J, d, K, L, N, O, P, Q, R, b, i int32
	var j, g, k, t, l, S, T, U, V, W, X, Y, n, Z, u, h int32
	var o, aa, v, ab, w, ac, ad, ae, x, y, af, ag, p, q, r, s int32
	var ah, z, ai, aj, ak, A, B, C, D, E, al, am, an, ao, ap, aq int32
	var e, ar, as, at int32
	f = 0
	F = m.G1
	if F == 2 {
		goto b
	}
	b = l0
	i = l1
	j = l2
	g = l3
	k = f
	t = f
	l = f
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = f
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	h = i
	o = t
g:
	aa = m.G1
	if h != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	p = h
	q = k
	r = o
	s = l
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
q:
	m.StepsLeft = c
	return
b:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 28
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = K
	i = L
	j = N
	g = O
	k = R
	t = P
	l = Q
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 28
	m.StepsLeft = c
	return
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(b+196)))
	h = base.B2i32(u != i)
	o = u
	goto g
h:
	v = aa
	goto i
j:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(n == w) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	goto k
r:
	m.StepsLeft = c - 1
	Fn9371(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		A = h
		B = k
		C = o
		D = l
		E = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c
	return
l:
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(g+x)))
	af = *(*int32)(unsafe.Add(a, uint32(b+172)))
	ag = *(*int32)(unsafe.Add(a, uint32(g+8)))
	p = ag - y
	q = y - af
	r = b + x
	s = b + 276
	goto m
n:
	m.StepsLeft = c - 1
	Fn9227(m, r, s, q, p, j)
	a = m.M
	c = m.StepsLeft
	z = 1
	ai = m.G1
	if ai == z {
		A = p
		B = q
		C = r
		D = s
		E = z
		goto a
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b+184))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b+192)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = ak
	goto q
}
func Fn9700(m *base.Module, l0 int32, l1 int64) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[41])) = g
	m.StepsLeft = b
	return -1
}
func Fn9720(m *base.Module, l0 int32, l1 int32) int32 {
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
	az = m.Wasi_snapshot_preview1.Path_create_directory(m, g, c, q)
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
		*(*int32)(unsafe.Add(a, _consts[41])) = s
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn9723(m *base.Module, l0 int32, l1 int32) int32 {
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
	az = m.Wasi_snapshot_preview1.Path_unlink_file(m, g, c, q)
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
		*(*int32)(unsafe.Add(a, _consts[41])) = s
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn9724(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, _consts[41])) = s
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
