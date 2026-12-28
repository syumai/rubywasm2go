package p146

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p136"
	"math"
	"unsafe"
)

func Fn84(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, o, ab, ac, x, i, j, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	v = 0
	if base.B2i32(W == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	q = I
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	l = R
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	n = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17196560 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if u != 0 {
		n = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17196560)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 == 0 {
		goto v
	}
	o = w
w:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if uint32(ab) <= uint32(ac) {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	o = aa
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828012)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn197(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, z, A, B, g, C, D, E, F, c, p, q, r, G int32
	var H, I, J, K, L, N, i, O, P, s, Q, j, d, R, S, T int32
	var U, V, W, X, e, k, Y, t, Z, u, aa, ab, l, ac, n, ad int32
	var ae, af, o, ag, ah, ai, v, w, aj, ak, al, am, an, ao, h, ap int32
	var aq, ar int32
	_ = ag
	f = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	c = l0
	p = f
	q = f
	r = f
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	i = f
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	j = p
	d = q
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	e = j
	k = r
j:
	Y = m.G1
	if e != 0 {
		goto k
	}
	t = 1
l:
	if t != 0 {
		goto m
	}
	n = e
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
a:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = C
	p = F
	q = D
	r = E
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	i = N
	goto f
g:
	P = m.G0
	s = P - 16
	m.G0 = s
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	j = Q
	d = s
	goto h
i:
	if j != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+36)))
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	e = X
	k = W
	goto j
k:
	t = Y
	goto l
m:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(i == u) != 0 {
		goto t
	}
	l = e
u:
	ac = m.G1
	if ac == 0 {
		goto v
	}
w:
	n = l
	goto n
t:
	m.StepsLeft = b - 1
	aa = Fn7908(m, 16856666, 18)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		v = e
		w = 0
		goto b
	}
	l = aa
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = l
	goto w
o:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	goto p
q:
	o = 1
	m.StepsLeft = b - 1
	ag = Fn8594(m, k, n, o, d)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == o {
		v = n
		w = o
		goto b
	}
	goto a
r:
	m.G0 = d + 16
	goto s
}
func Fn209(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, A, B, C, D, E, l, F, G, b, n, H, I, J, K, L int32
	var N, O, o, P, g, Q, R, h, i, p, S, q, r, T, U, V int32
	var W, X, Y, Z, s, aa, ab, ac, ad, ae, af, ag, t, ah, ai, d int32
	var j, aj, u, ak, al, am, an, ao, ap, aq, ar, v, as, at, au, av int32
	var aw, ax, ay, e, az, w, x, y, aA, aB, aC, aD, aE, aF, aG, aH int32
	var z, aI, aJ, aK int32
	var f int64
	_ = ak
	k = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	b = l0
	n = k
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	o = k
f:
	P = m.G1
	if P != 0 {
		goto g
	}
	g = base.B2i32(b == 0)
h:
	Q = m.G1
	if g|Q == 0 {
		goto i
	}
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(o == q) != 0 {
		goto j
	}
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	e = g
a:
	az = m.G1
	if az == 0 {
		goto m
	}
	x = e
n:
	y = x
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
b:
	aB = m.G1
	if aB == 0 {
		goto q
	}
r:
	m.StepsLeft = c
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = F
	n = G
	goto d
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = g
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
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
	g = n
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	switch R - 4 {
	case 0:
		goto t
	default:
		goto b
	case 14, 15, 17:
	case 16:
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto b
	}
	y = p
	goto o
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		e = i
		goto a
	}
	m.StepsLeft = c - 1
	Fn9834(m, i)
	a = m.M
	c = m.StepsLeft
	e = i
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	Fn9834(m, h)
	a = m.M
	c = m.StepsLeft
	e = h
	goto a
j:
	r = 0
	T = m.G1
	if T == 2 {
		goto v
	}
	s = r
w:
	aa = m.G1
	if aa == 2 {
		goto x
	}
	t = r
y:
	ah = m.G1
	if ah == 0 {
		goto z
	}
	j = s
A:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(t == u) != 0 {
		goto B
	}
C:
	am = m.G1
	if am == 0 {
		goto D
	}
E:
	ax = m.G1
	if ax == 1 {
		goto s
	}
	goto k
v:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = Z
	goto w
F:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + v
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + v
	goto E
x:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	t = ag
	goto y
z:
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 586
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16868035
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16908092
	*(*int32)(unsafe.Add(a, uint32(d))) = 16846344
	j = d
	goto A
B:
	m.StepsLeft = c - 1
	ak = Fn9792(m, 18700336, 17010044, j)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto b
	}
	x = w
	goto n
p:
	m.StepsLeft = c - 1
	Fn9834(m, y)
	a = m.M
	c = m.StepsLeft
	goto b
q:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	goto r
}
func Fn396(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, B, C, D, E, e, F, G, H, I, d, s, k, l, J int32
	var K, L, N, O, P, Q, i, R, S, t, c, T, u, U, V, j int32
	var W, X, Y, v, w, Z, x, aa, ab, ac, ad, ae, af, n, o, ag int32
	var ah, ai, aj, ak, al, f, am, an, ao int32
	var ap, g, aq, p, q, ar, y, z, r float64
	h = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	d = l0
	s = h
	k = h
	l = h
	g = float64(0)
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	i = h
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	c = s
g:
	T = m.G1
	u = 0
	if base.B2i32(T == u)|base.B2i32(i == u) != 0 {
		goto h
	}
	j = k
i:
	W = m.G1
	X = m.G1
	if X != 0 {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = Y & 128
k:
	if v != 0 {
		goto l
	}
	w = 1
m:
	if w != 0 {
		goto n
	}
	q = g
o:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
	y = q
q:
	z = y
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 24
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d = F
	s = G
	k = H
	l = I
	g = ap
	goto c
a:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 24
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
	i = Q
	goto e
f:
	S = m.G0
	t = S - 16
	m.G0 = t
	c = t
	goto g
h:
	m.StepsLeft = b - 1
	U = Fn356(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		n = k
		r = g
		o = 0
		goto a
	}
	j = U
	goto i
j:
	v = l
	goto k
l:
	w = W
	goto m
n:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	p = g
u:
	ab = m.G1
	if ab == 0 {
		z = p
		goto r
	}
	q = p
	goto o
t:
	m.StepsLeft = b - 1
	aq = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	x = 1
	aa = m.G1
	if aa == x {
		n = j
		r = g
		o = x
		goto a
	}
	p = aq
	goto u
p:
	m.StepsLeft = b - 1
	ar = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = j
		r = q
		o = 2
		goto a
	}
	y = ar
	goto q
s:
	m.StepsLeft = b - 1
	Fn363(m, j, z, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return af
}
func Fn400(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, f, ac, ad, ae, af, e, B, p, q, ag int32
	var ah, ai, aj, ak, al, am, k, an, ao, C, d, ap, D, aq, ar, g int32
	var as, at, au, E, F, av, G, aw, ax, ay, az, aA, H, aB, c, r int32
	var l, aC, aD, n, aE, aF, s, I, J, K, L, N, t, aG, aH, O int32
	var u, P, Q, R, v, S, T, U, V, aI, w, x, aJ, aK, aL, aM int32
	var aN, aO, h, aP, aQ, aR int32
	var aS, i, aT, y, z, aU, W, o, A float64
	j = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	e = l0
	B = j
	p = j
	q = j
	i = float64(0)
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	k = j
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	d = B
g:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(k == D) != 0 {
		goto h
	}
	g = p
i:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = au & 128
k:
	if E != 0 {
		goto l
	}
	F = 1
m:
	if F != 0 {
		goto n
	}
	z = i
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	W = z
q:
	o = W
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	e = ac
	B = ad
	p = ae
	q = af
	i = aS
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto e
f:
	ao = m.G0
	C = ao - 16
	m.G0 = C
	d = C
	goto g
h:
	m.StepsLeft = b - 1
	aq = Fn356(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		w = p
		A = i
		x = 0
		goto a
	}
	g = aq
	goto i
j:
	E = q
	goto k
l:
	F = as
	goto m
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	y = i
u:
	ax = m.G1
	if ax == 0 {
		o = y
		goto r
	}
	z = y
	goto o
t:
	m.StepsLeft = b - 1
	aT = Fn360(m, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aw = m.G1
	if aw == G {
		w = g
		A = i
		x = G
		goto a
	}
	y = aT
	goto u
p:
	m.StepsLeft = b - 1
	aU = Fn360(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		w = g
		A = z
		x = 2
		goto a
	}
	W = aU
	goto q
s:
	H = d + 12
	aB = m.G0
	c = aB - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn361(m, g, o, H, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto v
	}
	n = r - 1
	if n < 0 {
		goto w
	}
	aF = base.I32_div_u_s(n, int32(100))
	s = aF
x:
	I = n * 1461
	J = 2
	if n < 0 {
		goto y
	}
	K = int32(uint32(I) >> (uint(J) % 32))
z:
	L = K - s + s>>2 + 1721426
A:
	N = L + 6
	t = N - 0
	if t <= -2 {
		goto B
	}
	aH = base.I32_rem_u_s(t+1, int32(7))
	O = aH
C:
	u = g + (O - N)
	if u <= -8 {
		goto D
	}
	v = 7
	S = u + v
	T = base.I32_div_u_s(S, v)
	U = T
	V = S - T*v
E:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = U
	*(*int32)(unsafe.Add(a, uint32(d+4))) = V
	m.G0 = c + 32
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return aI
v:
	l = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn382(m, r, 1, l, o, c+28, c+24, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto G
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = aD
	goto A
G:
	if l != 30 {
		l = l + 1
		goto F
	}
	goto H
w:
	aE = base.I32_div_u_s(0-r, int32(100))
	s = aE ^ -1
	goto x
y:
	K = I >> (uint(J) % 32)
	goto z
B:
	aG = base.I32_rem_u_s(-2-t, int32(7))
	O = 6 - aG
	goto C
D:
	P = -8 - u
	Q = 7
	R = base.I32_div_u_s(P, Q)
	U = R ^ -1
	V = R*Q - P + 6
	goto E
}
func Fn401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, f, ac, ad, ae, af, e, B, p, q, ag int32
	var ah, ai, aj, ak, al, am, k, an, ao, C, d, ap, D, aq, ar, g int32
	var as, at, au, E, F, av, G, aw, ax, ay, az, aA, H, aB, c, r int32
	var l, aC, aD, n, aE, aF, s, I, J, K, L, N, t, aG, aH, O int32
	var u, P, Q, R, v, S, T, U, V, aI, w, x, aJ, aK, aL, aM int32
	var aN, aO, h, aP, aQ, aR int32
	var aS, i, aT, y, z, aU, W, o, A float64
	j = 0
	X = m.G1
	if X == 2 {
		goto b
	}
	e = l0
	B = j
	p = j
	q = j
	i = float64(0)
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	k = j
e:
	an = m.G1
	if an == 0 {
		goto f
	}
	d = B
g:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(k == D) != 0 {
		goto h
	}
	g = p
i:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = au & 128
k:
	if E != 0 {
		goto l
	}
	F = 1
m:
	if F != 0 {
		goto n
	}
	z = i
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	W = z
q:
	o = W
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*float64)(unsafe.Add(a, uint32(f)+8))
	e = ac
	B = ad
	p = ae
	q = af
	i = aS
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	k = am
	goto e
f:
	ao = m.G0
	C = ao - 16
	m.G0 = C
	d = C
	goto g
h:
	m.StepsLeft = b - 1
	aq = Fn356(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		w = p
		A = i
		x = 0
		goto a
	}
	g = aq
	goto i
j:
	E = q
	goto k
l:
	F = as
	goto m
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	y = i
u:
	ax = m.G1
	if ax == 0 {
		o = y
		goto r
	}
	z = y
	goto o
t:
	m.StepsLeft = b - 1
	aT = Fn360(m, e)
	a = m.M
	b = m.StepsLeft
	G = 1
	aw = m.G1
	if aw == G {
		w = g
		A = i
		x = G
		goto a
	}
	y = aT
	goto u
p:
	m.StepsLeft = b - 1
	aU = Fn360(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		w = g
		A = z
		x = 2
		goto a
	}
	W = aU
	goto q
s:
	H = d + 12
	aB = m.G0
	c = aB - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn361(m, g, o, H, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_ne(o, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto v
	}
	n = r - 1
	if n < 0 {
		goto w
	}
	aF = base.I32_div_u_s(n, int32(100))
	s = aF
x:
	I = n * 1461
	J = 2
	if n < 0 {
		goto y
	}
	K = int32(uint32(I) >> (uint(J) % 32))
z:
	L = K - s + s>>2 + 1721426
A:
	N = L + 6
	t = N - 1
	if t <= -2 {
		goto B
	}
	aH = base.I32_rem_u_s(t+1, int32(7))
	O = aH
C:
	u = g + (O - N)
	if u <= -8 {
		goto D
	}
	v = 7
	S = u + v
	T = base.I32_div_u_s(S, v)
	U = T
	V = S - T*v
E:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = U
	*(*int32)(unsafe.Add(a, uint32(d+4))) = V
	m.G0 = c + 32
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 16
	m.StepsLeft = b
	return aI
v:
	l = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aC = Fn382(m, r, 1, l, o, c+28, c+24, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto G
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = aD
	goto A
G:
	if l != 30 {
		l = l + 1
		goto F
	}
	goto H
w:
	aE = base.I32_div_u_s(0-r, int32(100))
	s = aE ^ -1
	goto x
y:
	K = I >> (uint(J) % 32)
	goto z
B:
	aG = base.I32_rem_u_s(-2-t, int32(7))
	O = 6 - aG
	goto C
D:
	P = -8 - u
	Q = 7
	R = base.I32_div_u_s(P, Q)
	U = R ^ -1
	V = R*Q - P + 6
	goto E
}
func Fn546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, ar, bF, as, at, k, R, au, av, i, aw, ax, ay, az, aA, aB int32
	var aC, B, aD, aE, bG, bH, S, l, bI, aF, aG, C, D, n, aH, aI int32
	var aJ, j, bJ, q, aK, T, U, aL, aM, aN, aO, V, W, r, E, s int32
	var X, t, aP, Y, aQ, Z, d, c, u, bK, bL, F, bM, v, aa, bN int32
	var w, bO, ab, ac, aR, o, bP, ad, e, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, ae, G, af, a1, H, a2, ag, a3, a4, ah, I, bQ, a5, ai int32
	var x, g, y, a6, a7, bR, bS, bT, bU, z, bV, J, p, bW, aj, f int32
	var a8, a9, ba, bb, bc, bd, K, be, L, ak, bf, N, bg, al, bh, bi int32
	var am, O, bX, bj, an, h, P, bk, bl, bm int32
	var bn, A, bo, bY, bp, bZ, Q, bq, b0, br, b1, bs, ao, bt, bu, b2 int64
	var bv, bw, ap, bx, by, b3, b4, bz, bA, bB, bC, b5, b6, bD, bE int64
	_, _ = bJ, bN
	aq = 0
	ar = l1 & 3
	if ar != 0 {
		goto p
	}
	n = l0
q:
	aH = int32(uint32(l1) >> 2)
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if aI != 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aJ != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	j = Fn9833(m, 28)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto u
	}
	if n != 0 {
		bl = n
		goto f
	}
a:
	bm = 0
v:
	m.StepsLeft = b
	return bm
p:
	bF = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[3])))
	bn = 0
	as = l0 + 20
	at = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k <= at {
		goto w
	}
	R = k
x:
	au = R & 3
	A = base.I64_extend_i32_s(bF)
	if 4 <= k {
		goto y
	}
	aC = as
	bt = bn
z:
	B = aC
	aD = au
	bu = bt
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bv = b2*A + bu
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(bv)
	bw = int64(uint64(bv) >> 32)
	aE = aD - 1
	if aE != 0 {
		B = B + 4
		aD = aE
		bu = bw
		goto A
	}
	ap = bw
B:
	if ap == 0 {
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < bG {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = bH + 1
	m.StepsLeft = b - 1
	l = Fn9833(m, int32(int64(int32(4)<<(uint(S)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(1) << (uint(S) % 32)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = bI<<2 + 8
	if aF != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn9834(m, l0)
	a = m.M
	b = m.StepsLeft
	C = l
H:
	*(*uint32)(unsafe.Add(a, uint32(C+k<<2+20))) = uint32(ap)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = k + 1
	D = C
g:
	if D == 0 {
		bm = 0
		goto v
	}
	n = D
	goto q
w:
	R = at
	goto x
y:
	av = R & 2147483644
	i = as
	bo = bn
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	bp = bY*A + bo
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(bp)
	aw = 4
	ax = i + aw
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	Q = 32
	bq = bZ*A + int64(uint64(bp)>>(uint(Q)%64))
	*(*uint32)(unsafe.Add(a, uint32(ax))) = uint32(bq)
	ay = i + 8
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(ay))))
	br = b0*A + int64(uint64(bq)>>(uint(Q)%64))
	*(*uint32)(unsafe.Add(a, uint32(ay))) = uint32(br)
	az = i + 12
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(az))))
	bs = b1*A + int64(uint64(br)>>(uint(Q)%64))
	*(*uint32)(unsafe.Add(a, uint32(az))) = uint32(bs)
	ao = int64(uint64(bs) >> (uint(Q) % 64))
	aA = i + 16
	aB = av - aw
	if aB != 0 {
		av = aB
		i = aA
		bo = ao
		goto I
	}
	if au == 0 {
		ap = ao
		goto B
	}
	aC = aA
	bt = ao
	goto z
C:
	D = l0
	goto g
D:
	C = l0
	goto H
E:
	m.StepsLeft = b - 1
	Fn9834(m, l0)
	a = m.M
	b = m.StepsLeft
	D = 0
	goto g
F:
	aG = 12
	base.MemoryCopy(m, l+aG, l0+aG, aF)
	goto G
r:
	m.StepsLeft = b
	return n
f:
	m.StepsLeft = b - 1
	Fn9834(m, bl)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	V = n
	r = n
	s = aL
	t = aN
	Y = aM
	Z = aH
	aO = V
	W = r
	E = s
	X = t
	aP = Y
	aQ = Z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto J
	}
	d = W
	c = E
	u = aQ
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u&1 == 0 {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bK == 0 {
		goto L
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bM != 0 {
		goto j
	}
	if 1 < F {
		goto j
	}
N:
	m.StepsLeft = b - 1
	v = Fn9833(m, 24)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	bx = 4294967296
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = bx
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bx
	x = v
c:
	if d != 0 {
		goto P
	}
Q:
	if x == 0 {
		goto a
	}
	g = x
R:
	y = int32(uint32(u) >> 1)
	if y == 0 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 != 0 {
		d = g
		c = a6
		u = y
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 != 0 {
		d = g
		c = a7
		u = y
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bR == 0 {
		goto T
	}
U:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bU != 0 {
		goto k
	}
	if 1 < bT {
		goto k
	}
V:
	m.StepsLeft = b - 1
	z = Fn9833(m, 24)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 0
	bB = 4294967296
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = bB
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = bB
	h = z
d:
	if h != 0 {
		goto X
	}
	if g == 0 {
		goto a
	}
	bl = g
	goto f
e:
	aL = T
	aM = U
	aN = 1
	goto h
s:
	T = aI
	U = aq
	goto e
t:
	T = aJ
	U = aq
	goto e
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 2684354560001
	bJ = 18703808
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != 0 {
		goto Y
	}
	aK = j
Z:
	*(*int32)(unsafe.Add(a, _consts[2])) = aK
	if q == 0 {
		T = j
		U = q
		goto e
	}
	aL = j
	aM = q
	aN = 0
	goto h
Y:
	aK = q
	goto Z
J:
	m.StepsLeft = b - 1
	Fn9834(m, E)
	a = m.M
	b = m.StepsLeft
	r = aO
	s = aP
	t = 1
	W = r
	E = s
	X = t
	goto i
aa:
	V = g
	r = g
	s = h
	t = 0
	Y = P
	Z = y
	aO = V
	W = r
	E = s
	X = t
	aP = Y
	aQ = Z
	goto i
K:
	g = d
	goto R
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = base.B2i32(aa < F)
	if aa < F {
		goto ab
	}
	w = d
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aa < F {
		goto ad
	}
	ab = c
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+16))
	o = ac + aR
	bP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ad = bO + base.B2i32(bP < o)
	m.StepsLeft = b - 1
	e = Fn9833(m, int32(int64(int32(4)<<(uint(ad)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(1) << (uint(ad) % 32)
	aS = o << 2
	aT = e + 20
	if o <= 0 {
		goto l
	}
	aU = e + aS + 20
	aV = e + 24
	if uint32(aV) < uint32(aU) {
		goto ag
	}
	aW = aV
ah:
	aX = (aW-e-21)&-4 + 4
	if aX == 0 {
		goto l
	}
	base.MemoryFill(m, aT, int32(0), aX)
l:
	if 0 < ac {
		goto ai
	}
aj:
	if o <= 0 {
		ai = o
		goto m
	}
	ah = e + aS + 16
	I = o
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bQ != 0 {
		ai = I
		goto m
	}
	a5 = 1
	if a5 < I {
		ah = ah - 4
		I = I - a5
		goto ak
	}
	ai = 0
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	x = e
	goto c
L:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bL < 2 {
		goto N
	}
	goto M
O:
	x = 0
	goto c
ab:
	w = c
	goto ac
ad:
	ab = d
	goto ae
af:
	x = 0
	goto c
ag:
	aW = aU
	goto ah
ai:
	aY = 20
	aZ = ab + aY
	a0 = 2
	ae = w + aY
	G = aT
	af = aZ
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a1 != 0 {
		goto am
	}
an:
	a3 = 4
	a4 = af + a3
	if uint32(a4) < uint32(aZ+ac<<(uint(a0)%32)) {
		G = G + a3
		af = a4
		goto al
	}
	goto aj
am:
	H = 0
	by = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = H + G
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(a2))))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(H+ae))))
	bz = by + b3 + b4*base.I64_extend_i32_u(a1)
	*(*uint32)(unsafe.Add(a, uint32(a2))) = uint32(bz)
	bA = int64(uint64(bz) >> 32)
	ag = H + 4
	if uint32(ae+ag) < uint32(ae+aR<<(uint(a0)%32)) {
		H = ag
		by = bA
		goto ao
	}
	*(*uint32)(unsafe.Add(a, uint32(ag+G))) = uint32(bA)
	goto an
P:
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	goto Q
S:
	m.StepsLeft = b
	return g
k:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = J + J
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = bV + base.B2i32(bW < p)
	m.StepsLeft = b - 1
	f = Fn9833(m, int32(int64(int32(4)<<(uint(aj)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(1) << (uint(aj) % 32)
	a8 = p << 2
	a9 = f + 20
	if p <= 0 {
		goto n
	}
	ba = f + a8 + 20
	bb = f + 24
	if uint32(bb) < uint32(ba) {
		goto aq
	}
	bc = bb
ar:
	bd = (bc-f-21)&-4 + 4
	if bd == 0 {
		goto n
	}
	base.MemoryFill(m, a9, int32(0), bd)
n:
	if 0 < J {
		goto as
	}
at:
	if p <= 0 {
		an = p
		goto o
	}
	am = f + a8 + 16
	O = p
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	if bX != 0 {
		an = O
		goto o
	}
	bj = 1
	if bj < O {
		am = am - 4
		O = O - bj
		goto au
	}
	an = 0
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	h = f
	goto d
T:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bS < 2 {
		goto V
	}
	goto U
W:
	h = 0
	goto d
ap:
	h = 0
	goto d
aq:
	bc = ba
	goto ar
as:
	K = c + 20
	be = K + J<<2
	L = a9
	ak = K
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bf != 0 {
		goto aw
	}
ax:
	bh = 4
	bi = ak + bh
	if uint32(bi) < uint32(be) {
		L = L + bh
		ak = bi
		goto av
	}
	goto at
aw:
	N = 0
	bC = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = N + L
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(bg))))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(N+K))))
	bD = bC + b5 + b6*base.I64_extend_i32_u(bf)
	*(*uint32)(unsafe.Add(a, uint32(bg))) = uint32(bD)
	bE = int64(uint64(bD) >> 32)
	al = N + 4
	if uint32(K+al) < uint32(be) {
		N = al
		bC = bE
		goto ay
	}
	*(*uint32)(unsafe.Add(a, uint32(al+L))) = uint32(bE)
	goto ax
X:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto az
	}
	bk = h
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if P != 0 {
		goto aa
	}
	d = g
	c = h
	u = y
	goto b
az:
	bk = P
	goto aA
}
func Fn599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, ay, az, aA, N, aB, aC, O, e, aD, aE, aF, aG, aH, aI int32
	var aJ, k, aK, l, aL, aM, P, aN, aO, Q, n, aP, o, R, c, p int32
	var u, aQ, S, aR, v, aS, q, aT, aU, aV, aW, aX, aY, aZ, r, a0 int32
	var a1, a2, a3, a4, a5, a6, w, a7, T, a8, a9, ba, bb, bc, x, bd int32
	var be, bf, g, U, V, bg, bh, bi, bj, bk, bl, bm, y, bn, bo, W int32
	var bp, bq, h, i, br, z, A, bs, X, bt, bu, B, bv, bw, Y, bx int32
	var Z, by, aa, ab, bz, bA, bB, bC, bD, bE, C, bF, bG, bH, ac, bI int32
	var D, bJ, ad, bK, bL, ae, af, bM, bN, bO, bP, bQ, ag, bR, bS, bT int32
	var bU, bV, ah, bW, bX, f, bY, ai, aj, bZ, E, b0, b1, b2, b3, b4 int32
	var F, b5, b6, b7, j, ak, al, b8, b9, ca, cb, cc, cd, ce, am, cf int32
	var an, cg, s, t, ch, ao, G, ci, cj, d, ck, H, ap, cl, aq, ar int32
	var cm, cn, co, cp, cq, cr, I, cs, ct, cu, as, cv, at, au, cw, J int32
	var K, L, cx, cy, cz, cA, cB, cC, av, cD, cE, cF int32
	_ = bp
	aw = m.G1
	if aw == 2 {
		goto g
	}
	O = l0
	e = l1
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	k = 0
j:
	aK = m.G1
	if aK != 0 {
		goto k
	}
	l = base.B2i32(e&1 == 0)
l:
	aL = m.G1
	if l|aL != 0 {
		goto m
	}
	n = e >> 1
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	p = l
	u = n
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	v = u
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	f = v
v:
	bY = m.G1
	ai = 0
	if base.B2i32(bY == ai)&base.B2i32(ai <= f+1073741824) != 0 {
		goto w
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	at = f
y:
	au = at
z:
	cw = m.G1
	if cw == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = aB
	e = aC
	goto h
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = L
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(av))) = J
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = K
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	m.StepsLeft = b
	return 0
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = aJ
	goto j
k:
	l = O
	goto l
m:
	aM = m.G1
	P = 0
	if base.B2i32(aM == P)|base.B2i32(k == P) != 0 {
		goto B
	}
	Q = e
C:
	n = Q
	goto n
B:
	m.StepsLeft = b - 1
	aN = Fn5870(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		J = l
		K = e
		L = 0
		goto b
	}
	Q = aN
	goto C
o:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	if uint32(n) <= 250 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	c = -1
a:
	p = base.B2i32(c != -1)
	u = c
	goto p
F:
	if -2 < o {
		goto G
	}
	switch o&255 - 1 {
	case 0:
		R = 200809
		goto H
	case 1:
		goto I
	default:
	case 3:
		goto J
	case 5, 6:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	}
G:
	R = o
H:
	c = R
	goto a
D:
	o = int32(*(*int16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[5]))))
	if o != 0 {
		goto F
	}
	goto E
L:
	c = 0
	goto a
K:
	c = 1
	goto a
M:
	c = 2147483647
	goto a
J:
	c = 65536
	goto a
I:
	c = 131072
	goto a
q:
	if p != 0 {
		f = u
		goto v
	}
	S = 2
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	if aR == 0 {
		au = S
		goto z
	}
	v = S
	goto r
s:
	q = 0
	aT = m.G1
	if aT == 2 {
		goto N
	}
	r = 16862790
O:
	a0 = m.G1
	if a0 == 2 {
		goto P
	}
	w = q
Q:
	a7 = m.G1
	T = 0
	if base.B2i32(a7 == T)|base.B2i32(w == T) != 0 {
		goto R
	}
	D = r
S:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(w == 1) != 0 {
		goto T
	}
U:
	bL = m.G1
	if bL == 0 {
		goto V
	}
W:
	ah = 1
	bW = m.G1
	if bW == ah {
		J = p
		K = v
		L = ah
		goto b
	}
	goto t
N:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	r = aZ
	goto O
c:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = af
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ag
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ae
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ag
	goto W
P:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	w = a6
	goto Q
R:
	a8 = m.G1
	if a8 == 2 {
		goto X
	}
	g = r
	U = q
	V = q
Y:
	bg = m.G1
	if bg == 2 {
		goto Z
	}
	y = q
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	h = U
	i = V
ac:
	br = m.G1
	if br == 0 {
		goto ad
	}
	A = g
ae:
	bs = m.G1
	X = 0
	if base.B2i32(bs == X)|base.B2i32(y == X) != 0 {
		goto af
	}
ag:
	bu = m.G1
	if bu == 0 {
		goto ah
	}
	B = A
ai:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(y == 1) != 0 {
		goto aj
	}
	Z = i
ak:
	by = m.G1
	if by == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		ae = r
		af = 0
		goto c
	}
	D = ac
	goto S
X:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g = bd
	U = bf
	V = be
	goto Y
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ab
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	ac = 0
	goto d
Z:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	y = bm
	goto aa
ab:
	bo = m.G0
	W = bo - 16
	m.G0 = W
	bp = 18896756
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	h = W
	i = bq
	goto ac
ad:
	if i != 0 {
		B = g
		goto ai
	}
	if g != 0 {
		goto am
	}
	z = 17012021
an:
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	A = z
	goto ae
am:
	z = g
	goto an
af:
	m.StepsLeft = b - 1
	Fn3982(m, 16950322, h)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		aa = A
		ab = 0
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	bw = Fn4061(m, i, B)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bx = m.G1
	if bx == Y {
		aa = B
		ab = Y
		goto e
	}
	Z = bw
	goto ak
al:
	m.G0 = h + 16
	ac = Z
	goto d
T:
	m.StepsLeft = b - 1
	Fn4091(m, D)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bK = m.G1
	if bK == ad {
		ae = D
		af = ad
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = 1
	m.StepsLeft = b
	return f<<(uint(aj)%32) | aj
x:
	E = 0
	b0 = m.G1
	if b0 == 2 {
		goto ao
	}
	j = f
	ak = E
	al = E
ap:
	b8 = m.G1
	if b8 == 2 {
		goto aq
	}
	am = E
ar:
	cf = m.G1
	if cf == 0 {
		goto as
	}
	s = ak
	t = al
at:
	ch = m.G1
	ao = 0
	if base.B2i32(ch == ao)|base.B2i32(am == ao) != 0 {
		goto au
	}
	d = s
av:
	ck = m.G1
	if ck == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		J = p
		K = f
		L = 2
		goto b
	}
	at = as
	goto y
ao:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	j = b5
	ak = b6
	al = b7
	goto ap
ax:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	as = 0
	goto f
aq:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	am = ce
	goto ar
as:
	an = j >> 31
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	s = cg
	t = an ^ j - an
	goto at
au:
	G = 1
	m.StepsLeft = b - 1
	ci = Fn3221(m, s, G, G)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == G {
		goto ax
	}
	d = ci
	goto av
aw:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H&16384 != 0 {
		goto ay
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = t
	aq = H
	ar = 1
az:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ar
	if j < 0 {
		goto aA
	}
aB:
	as = d
	goto f
ay:
	ap = H&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	ar = t
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq & -8193
	goto aB
A:
	m.StepsLeft = b
	return au
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	h := m.StepsLeft
	f := m.M
	var n, p, b, a, o, d, q, r, s, t, u, v, e, c, g, i int32
	var j, w, k, l int32
	n = *(*int32)(unsafe.Add(f, uint32(l0)))
	p = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(p) {
		goto d
	}
	if l4-l3 < 2 {
		goto e
	}
	b = l3
	a = n
	o = p
f:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = o + 1
	d = int32(*(*uint8)(unsafe.Add(f, uint32(o))))
	if d == 223 {
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(f, uint32(d<<1)+uint32(_consts[7]))))
	if t&1024 == 0 {
		goto c
	}
	if a&540672 == 0 {
		goto c
	}
	e = b
	c = a | 262144
	g = d + 32
a:
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(g)
	if c&32768 != 0 {
		goto h
	}
	i = c
i:
	j = e + 1
	w = *(*int32)(unsafe.Add(f, uint32(l1)))
	if uint32(l2) <= uint32(w) {
		k = j
		l = i
		goto b
	}
	if 1 < l4-j {
		b = j
		a = i
		o = w
		goto f
	}
	k = j
	l = i
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = l
	m.StepsLeft = h
	return k - l3
d:
	k = l3
	l = n
	goto b
e:
	k = l3
	l = n
	goto b
g:
	if a&8192 != 0 {
		goto j
	}
	if a&524288 == 0 {
		e = b
		c = a
		g = 223
		goto a
	}
	s = 115
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(s)
	e = b + 1
	c = a | 262144
	g = s
	goto a
j:
	q = 83
	*(*uint8)(unsafe.Add(f, uint32(b))) = uint8(q)
	if a&32768 != 0 {
		goto k
	}
	r = q
l:
	e = b + 1
	c = a | 262144
	g = r
	goto a
k:
	r = 115
	goto l
c:
	u = d - 170
	if int32(1)<<(uint(u)%32)&67585 != 0 {
		goto m
	}
	v = 0
n:
	if v != 0 {
		e = b
		c = a
		g = d
		goto a
	}
	if d == 255 {
		e = b
		c = a
		g = d
		goto a
	}
	if t&64 == 0 {
		e = b
		c = a
		g = d
		goto a
	}
	if a&8192 == 0 {
		e = b
		c = a
		g = d
		goto a
	}
	e = b
	c = a | 262144
	g = d - 32
	goto a
m:
	v = base.B2i32(uint32(u) <= 16)
	goto n
h:
	i = c ^ 57344
	goto i
}
func Fn631(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aL, aM, aN, aO, aP, C, aQ, aR, aS, p, D, E, aT, aU, aV int32
	var aW, aX, aY, aZ, h, a0, aa, F, a1, a2, a3, a4, a5, ab, a6, a7 int32
	var G, ac, a8, a9, ba, bb, bc, bd, be, e, bf, bg, i, bh, ad, bi int32
	var ae, af, bj, bk, c, bl, ag, bm, bn, H, I, bo, ah, bp, bq, q int32
	var ai, br, J, bs, bt, bu, r, bv, bw, bx, by, bz, K, bA, bB, bC int32
	var bD, bE, bF, aj, ak, bG, j, k, l, bH, bI, bJ, bK, bL, bM, al int32
	var bN, bO, bP, am, bQ, d, bR, an, s, bS, bT, n, bU, ao, bV, ap int32
	var bW, bX, bY, bZ, b0, t, b1, b2, b3, b4, L, o, N, O, b5, b6 int32
	var b7, b8, b9, ca, cb, P, aq, cc, cd, ar, as, Q, ce, at, cf, cg int32
	var au, ch, ci, u, cj, ck, av, cl, aw, cm, ax, ay, cn, co, cp, cq int32
	var cr, cs, v, ct, cu, cv, az, aA, cw, R, cx, w, cy, cz, cA, aB int32
	var cB, aC, S, cC, cD, cE, cF, cG, f, cH, cI, cJ, cK, cL, cM, T int32
	var U, V, x, aD, aE, cN, cO, cP, cQ, cR, cS, cT, aF, cU, cV, W int32
	var aG, X, Y, cW, aH, cX, cY, aI, cZ, c0, c1, c2, c3, c4, c5, g int32
	var c6, c7, c8, aJ, c9, aK, da, y, z, A, db, dc, dd, de, df, dg int32
	var Z, dh, di, dj int32
	_ = cz
	B = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	p = l0
	D = B
	E = B
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	h = B
j:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(h == aa) != 0 {
		goto k
	}
	d = E
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	s = D
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	n = s
p:
	bU = m.G1
	if n != 0 {
		goto q
	}
	ao = 1
r:
	if ao != 0 {
		goto s
	}
	w = n
t:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	aB = w
w:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
	aK = p
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	p = aQ
	D = aS
	E = aR
	goto h
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = A
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = z
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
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
	h = aZ
	goto j
k:
	F = 0
	a1 = m.G1
	if a1 == 2 {
		goto A
	}
	G = F
	ac = F
B:
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	e = F
D:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	i = ac
F:
	bh = m.G1
	if i != 0 {
		goto G
	}
	ad = 1
H:
	if ad != 0 {
		goto I
	}
	ak = i
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		y = D
		z = E
		A = 0
		goto b
	}
	d = am
	goto l
A:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	G = a7
	ac = a6
	goto B
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = l
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(al))) = k
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = j
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	am = 0
	goto c
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto D
E:
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	i = bg
	goto F
G:
	ad = bh
	goto H
I:
	bi = m.G1
	ae = 0
	if base.B2i32(bi == ae)|base.B2i32(e == ae) != 0 {
		goto L
	}
	c = i
M:
	bl = m.G1
	if bl == 0 {
		goto N
	}
	I = G
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 1) != 0 {
		goto P
	}
Q:
	bq = m.G1
	if bq == 0 {
		goto R
	}
	J = I
S:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto T
	}
	r = J
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
W:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	K = r
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
aa:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
ac:
	bE = m.G1
	if bE != 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	aj = bF
ae:
	ak = aj
	goto J
L:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn4442(m, af, 24, 17216092)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		j = G
		k = i
		l = af
		goto a
	}
	c = bj
	goto M
N:
	ag = c + 20
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bm&1 == 0 {
		goto af
	}
	H = ag
ag:
	*(*int32)(unsafe.Add(a, _consts[8])) = H
	I = H
	goto O
af:
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	H = bn
	goto ag
P:
	m.StepsLeft = b - 1
	Fn4520(m, c)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bp = m.G1
	if bp == ah {
		j = I
		k = c
		l = ah
		goto a
	}
	goto Q
R:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	br = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = br
	J = q
	goto S
T:
	m.StepsLeft = b - 1
	bt = Fn7423(m)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		j = J
		k = c
		l = 2
		goto a
	}
	r = bt
	goto U
V:
	bw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = r
	goto W
X:
	m.StepsLeft = b - 1
	by = Fn7425(m)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = r
		k = c
		l = 3
		goto a
	}
	K = by
	goto Y
Z:
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = K
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4446(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = K
		k = c
		l = 4
		goto a
	}
	goto ac
ad:
	aj = c
	goto ae
K:
	am = ak
	goto c
m:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	s = base.B2i32(0 < an)
	goto n
o:
	if s != 0 {
		aB = s
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = bT
	goto p
q:
	ao = bU
	goto r
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	R = n
ai:
	cx = m.G1
	if cx == 0 {
		goto aj
	}
ak:
	w = R
	goto t
ah:
	ap = 0
	bW = m.G1
	if bW == 2 {
		goto al
	}
	L = d
	o = ap
	N = 459
	O = 4194304
am:
	b5 = m.G1
	if b5 == 2 {
		goto an
	}
	P = ap
ao:
	aq = 1
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto ap
	}
	ar = o & -3
aq:
	if ar != 0 {
		goto ar
	}
	as = cc
as:
	Q = 0
	ce = m.G1
	if base.B2i32(ce == Q)|base.B2i32(P == Q) != 0 {
		goto at
	}
	at = Q
au:
	if at != 0 {
		goto av
	}
	au = o
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	u = au
ay:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(P == 1) != 0 {
		goto az
	}
	aw = u
aA:
	cm = m.G1
	if cm == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	cw = m.G1
	if cw == aA {
		y = n
		z = d
		A = aA
		goto b
	}
	R = az
	goto ai
al:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 16
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = b4
	o = b1
	N = b3
	O = b2
	goto am
e:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ay
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = L
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	az = 0
	goto d
an:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	P = cb
	goto ao
ap:
	ar = aq
	goto aq
ar:
	as = aq
	goto as
at:
	at = as
	goto au
av:
	m.StepsLeft = b - 1
	cf = Fn3990(m, o, 18082768)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ax = o
		ay = 0
		goto e
	}
	au = cf
	goto aw
ax:
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	u = ci
	goto ay
az:
	m.StepsLeft = b - 1
	ck = Fn9079(m, u, O, N, L, 10)
	a = m.M
	b = m.StepsLeft
	av = 1
	cl = m.G1
	if cl == av {
		ax = u
		ay = av
		goto e
	}
	aw = ck
	goto aA
aB:
	az = aw
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	goto ak
u:
	m.StepsLeft = b - 1
	cz = Fn9073(m, w)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		y = w
		z = d
		A = 2
		goto b
	}
	goto v
x:
	aC = 2
	S = 0
	cC = m.G1
	if cC == aC {
		goto aC
	}
	T = 371
	U = aC
	V = 451
	x = p
	aD = S
	aE = S
aD:
	cN = m.G1
	if cN == 2 {
		goto aE
	}
	aF = S
aF:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	X = aD
	Y = aE
aH:
	cW = m.G1
	aH = 0
	if base.B2i32(cW == aH)|base.B2i32(aF == aH) != 0 {
		goto aI
	}
	aI = x
aJ:
	cZ = m.G1
	if cZ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c9 = m.G1
	if c9 == 1 {
		y = aB
		z = d
		A = 3
		goto b
	}
	aK = aJ
	goto y
aC:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = cH
	U = cI
	V = cJ
	x = cK
	aD = cM
	aE = cL
	goto aD
aL:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	aJ = 0
	goto f
aE:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aF = cT
	goto aF
aG:
	cV = m.G0
	W = cV - 16
	m.G0 = W
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aG
	X = aG
	Y = W
	goto aH
aI:
	m.StepsLeft = b - 1
	cX = Fn4118(m, X, T, U, V, x)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aL
	}
	aI = cX
	goto aJ
aK:
	m.G0 = Y + 16
	aJ = aI
	goto f
z:
	m.StepsLeft = b
	return aK
}
func Fn640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, W, X, Y, Z, e, aa, ab, ac, ad, ae, x, j, y, z int32
	var A, af, ag, ah, ai, aj, ak, al, o, am, an, B, C, c, p, f int32
	var q, ao, ap, r, s, aq, D, ar, as, t, at, u, v, E, k, F int32
	var au, G, av, aw, ax, ay, az, H, aA, aB, l, I, aC, aD, aE, aF int32
	var aG, aH, aI, J, aJ, aK, n, aL, K, w, aM, aN, d, aO, L, aP int32
	var N, aQ, aR, aS, aT, aU, aV, O, aW, aX, aY, P, Q, aZ, R, g int32
	var a0, S, T, U, a1, a2, a3, a4, a5, a6, h, a7, a8, a9 int32
	i = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	x = l0
	j = l1
	y = i
	z = i
	A = i
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	o = i
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	c = x
	p = y
	f = z
	q = A
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	r = p
	s = q
k:
	aq = m.G1
	D = 0
	if base.B2i32(aq == D)|base.B2i32(o == D) != 0 {
		goto l
	}
	t = j
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	k = c
	F = t
o:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	R = k
q:
	g = R
a:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aa
	j = ae
	y = ab
	z = ac
	A = ad
	goto e
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = U
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = b
	return 0
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto g
h:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	c = 2
	p = C
	f = B
	q = base.B2i32(C == 0)
	goto i
j:
	if q != 0 {
		g = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = ap
	s = f + 12
	goto k
l:
	m.StepsLeft = b - 1
	ar = Fn7433(m, r, j, s)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		S = c
		T = j
		U = 0
		goto b
	}
	t = ar
	goto m
n:
	if t == 0 {
		g = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u == 0 {
		g = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if !(uint32(v) <= 1073741823) {
		k = v
		F = u
		goto o
	}
	E = 1
	g = v<<(uint(E)%32) | E
	goto a
p:
	G = 0
	av = m.G1
	if av == 2 {
		goto s
	}
	l = k
	I = G
t:
	aC = m.G1
	if aC == 2 {
		goto u
	}
	J = G
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	n = I
x:
	aL = m.G1
	K = 0
	if base.B2i32(aL == K)|base.B2i32(J == K) != 0 {
		goto y
	}
	d = n
z:
	aO = m.G1
	if aO == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	aZ = m.G1
	if aZ == Q {
		S = k
		T = F
		U = Q
		goto b
	}
	R = P
	goto q
s:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 8
	az = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	aB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = aA
	I = aB
	goto t
B:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = n
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	P = 0
	goto c
u:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	J = aI
	goto v
w:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	n = aK
	goto x
y:
	w = 1
	m.StepsLeft = b - 1
	aM = Fn3221(m, n, w, w)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == w {
		goto B
	}
	d = aM
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L&16384 != 0 {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = l
	N = 1
D:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = N
	P = d
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = L&-16744449 | 32768
	N = l
	goto D
r:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, A, B, C, D, c, E, F, G, H, I, d, i, e, l int32
	var q, J, K, L, N, O, P, Q, j, R, S, r, f, T, s, t int32
	var U, V, W, u, v, g, X, Y, Z, w, aa, ab, n, x, y, ac int32
	var ad, ae, o, p, af, ag, ah, ai, aj, ak, h, al, am, an int32
	k = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	i = l1
	e = l2
	l = k
	q = k
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	j = k
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	f = q
g:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(j == s) != 0 {
		goto h
	}
i:
	V = m.G1
	W = m.G1
	if W != 0 {
		goto j
	}
	u = base.B2i32(uint32(i) < uint32(d))
k:
	if u != 0 {
		goto l
	}
	v = 1
m:
	if v != 0 {
		goto n
	}
	y = d
o:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 20
	D = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = E
	i = F
	e = G
	l = I
	q = H
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = p
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 20
	m.StepsLeft = b
	return
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	j = Q
	goto e
f:
	S = m.G0
	r = S - 16
	m.G0 = r
	f = r
	goto g
h:
	t = 0
	m.StepsLeft = b - 1
	Fn6173(m, e, 16783216, t)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		o = d
		p = t
		goto a
	}
	goto i
j:
	u = l
	goto k
l:
	v = V
	goto m
n:
	g = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = m.G1
	if X == 0 {
		goto u
	}
v:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	ab = m.G1
	if ab == 0 {
		goto y
	}
	x = g
z:
	y = x
	goto o
u:
	Y = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	goto v
w:
	m.StepsLeft = b - 1
	Fn6173(m, e, 16906404, f)
	a = m.M
	b = m.StepsLeft
	w = 1
	aa = m.G1
	if aa == w {
		o = g
		p = w
		goto a
	}
	goto x
y:
	n = g + 2
	if uint32(n) <= uint32(i) {
		g = n
		goto t
	}
	x = n
	goto z
p:
	m.StepsLeft = b - 1
	Fn6173(m, e, 17012018, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		o = y
		p = 2
		goto a
	}
	goto q
r:
	m.G0 = f + 16
	goto s
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, j, k int32
	var g, h, n, D, E, F, G, H, I, J, o, K, L, i, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad, ae, af int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	g = l3
	h = l4
	n = l
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = l
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	i = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = x
	j = y
	k = z
	g = A
	h = B
	n = C
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = c
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	o = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(f)+204))
	i = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn5837(m, i, 83, 48)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 21248
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	m.StepsLeft = c
	return b
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, t, u, v, w, x, c, y, z, A, B, C, D, E, f, i int32
	var j, k, l, g, o, F, G, H, I, J, K, L, p, N, O, h int32
	var P, q, Q, R, b, S, r, T, U, V, W, X, Y, Z, aa, d int32
	var ab, ac, ad int32
	var s, ae, af int64
	n = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	i = l1
	j = l2
	k = l3
	l = l4
	g = l5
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
	h = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = h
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
	i = z
	j = A
	k = B
	l = C
	g = D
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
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
	h = O
	goto f
g:
	m.StepsLeft = e - 1
	Q = Fn5837(m, h, 20, 40)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	m.StepsLeft = e
	return b
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, u, v, w, x, y, e, z, A, B, C, D, d, j, h, f int32
	var k, E, F, G, H, I, J, K, l, L, o, N, O, P, i, Q int32
	var R, p, S, b, T, q, U, V, r, s, W, X, Y, Z, aa, ab int32
	var g, ac, ad, ae int32
	var t, af, ag int64
	n = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	d = l0
	j = l1
	h = l2
	f = l3
	k = n
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	l = n
e:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(l == o) != 0 {
		goto f
	}
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	i = k
i:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	b = i
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 20
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = z
	j = A
	h = B
	f = C
	k = D
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = s
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 20
	m.StepsLeft = c
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto e
f:
	m.StepsLeft = c - 1
	Fn883(m, d, h)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		r = k
		s = 0
		goto a
	}
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)+204))
	i = P
	goto i
j:
	m.StepsLeft = c - 1
	R = Fn5837(m, i, 103, 36)
	a = m.M
	c = m.StepsLeft
	p = 1
	S = m.G1
	if S == p {
		r = i
		s = p
		goto a
	}
	b = R
	goto k
l:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = t
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 146
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = q + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	m.StepsLeft = c
	return b
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, j, k int32
	var g, h, n, D, E, F, G, H, I, J, o, K, L, i, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad, ae, af int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	g = l3
	h = l4
	n = l
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = l
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	i = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = x
	j = y
	k = z
	g = A
	h = B
	n = C
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = c
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	o = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(f)+204))
	i = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn5837(m, i, 90, 48)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23040
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	m.StepsLeft = c
	return b
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, j, k int32
	var g, h, n, D, E, F, G, H, I, J, o, K, L, i, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad, ae, af int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	g = l3
	h = l4
	n = l
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = l
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	i = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 24
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = x
	j = y
	k = z
	g = A
	h = B
	n = C
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = c
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	o = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(f)+204))
	i = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn5837(m, i, 91, 48)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 23296
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	q = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	m.StepsLeft = c
	return b
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, r, s, t, u, v, d, w, x, y, z, A, e, j, f, h int32
	var l, B, C, D, E, F, G, H, n, I, J, i, K, o, L, N int32
	var b, O, p, P, Q, R, S, T, U, V, W, X, Y, g, Z, aa int32
	var ab int32
	var q, ac, ad, ae, af int64
	k = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	j = l1
	f = l2
	h = l3
	l = k
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = k
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	i = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	O = m.G1
	if O == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = w
	j = x
	f = y
	h = z
	l = A
	goto b
j:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 20
	m.StepsLeft = c
	return 0
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = H
	goto d
e:
	J = *(*int32)(unsafe.Add(a, uint32(e)+204))
	i = J
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn5837(m, i, 79, 52)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 20224
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	p = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P&32767 | Q<<15
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	S = R & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(S)
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = af
	m.StepsLeft = c
	return b
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, w, x, y, z, f, A, B, C, D, d, g, h, e, E, F int32
	var G, H, I, J, K, l, L, n, o, N, O, i, P, Q, j, R int32
	var S, p, T, b, U, q, V, W, r, s, t, X, Y, Z, aa, ab int32
	var ac, k, ad, ae, af int32
	var u, ag, ah int64
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	e = l3
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	l = 0
e:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(l == n) != 0 {
		goto f
	}
	i = g
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	j = h
i:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	b = j
k:
	U = m.G1
	if U == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = A
	g = B
	h = C
	e = D
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
	m.StepsLeft = c
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto e
f:
	o = 0
	m.StepsLeft = c - 1
	N = Fn768(m, d, g, h, o, e)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		r = g
		s = h
		t = o
		goto a
	}
	i = N
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+204))
	j = Q
	goto i
j:
	m.StepsLeft = c - 1
	S = Fn5837(m, j, 11, 32)
	a = m.M
	c = m.StepsLeft
	p = 1
	T = m.G1
	if T == p {
		r = i
		s = j
		t = p
		goto a
	}
	b = S
	goto k
l:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2816
	ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b
	q = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = q + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V&32767 | W<<15
	m.StepsLeft = c
	return b
}
func Fn929(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, c, I, J, K int32
	var L, ak, al, am, an, ao, ap, aq, v, ar, as, N, at, au, av, o int32
	var p, f, w, aw, O, ax, ay, q, az, x, aA, aB, P, y, aC, z int32
	var aD, aE, aF, aG, aH, g, aI, aJ, aK, aL, aM, h, r, i, Q, A int32
	var aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, B, j, aW, R, aX, aY int32
	var t, aZ, a0, a1, k, u, a2, S, a3, a4, T, a5, C, a6, D, a7 int32
	var a8, U, a9, ba, bb, bc, bd, E, F, G, H, be, bf, bg, bh, bi int32
	var bj, l, bk, bl, bm, V, bn, bo, W, bp, bq, br, X, Y, Z, bs int32
	var bt, bu, bv, bw, bx, n, by, bz, bA int32
	_ = a9
	d = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	I = d
	J = d
	K = d
	L = d
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	v = d
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	o = I
	p = J
	f = K
	w = L
j:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(v == O) != 0 {
		goto k
	}
	q = o
l:
	az = m.G1
	if az != 0 {
		goto m
	}
	x = base.B2i32(0 < q)
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	y = q
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	bo = m.G1
	if bo == 0 {
		goto b
	}
	W = y
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
b:
	br = m.G1
	if br == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = af
	I = aj
	J = ag
	K = ah
	L = ai
	goto f
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = Z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	m.StepsLeft = b
	return
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto h
i:
	as = m.G0
	N = as - 16
	m.G0 = N
	at = *(*int32)(unsafe.Add(a, uint32(c)+44))
	au = *(*int32)(unsafe.Add(a, uint32(c)+156))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = av - 1
	p = at
	f = N
	w = au
	goto j
k:
	m.StepsLeft = b - 1
	ax = Fn3578(m, o, p, w)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		X = o
		Y = p
		Z = 0
		goto c
	}
	q = ax
	goto l
m:
	x = p
	goto n
o:
	if x != 0 {
		W = q
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+156))
	P = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	y = P
	goto p
q:
	z = 0
	aD = m.G1
	if aD == 2 {
		goto w
	}
	h = c
	r = 16960856
	i = f
	Q = z
	A = z
x:
	aN = m.G1
	if aN == 2 {
		goto y
	}
	s = z
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	j = Q
B:
	aW = m.G1
	R = 0
	if base.B2i32(aW == R)|base.B2i32(s == R) != 0 {
		goto C
	}
	t = r
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	k = i
	u = A
F:
	a2 = m.G1
	if k != 0 {
		goto G
	}
	S = 1
H:
	if S != 0 {
		goto I
	}
	D = k
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
L:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto M
	}
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
d:
	V = 1
	bn = m.G1
	if bn == V {
		X = y
		Y = x
		Z = V
		goto c
	}
	goto r
w:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aI
	r = aM
	i = aJ
	Q = aK
	A = aL
	goto x
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = H
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	goto d
y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	s = aT
	goto z
A:
	aV = m.G0
	B = aV - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	j = B
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn7417(m, r, i)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		E = r
		F = i
		G = A
		H = 0
		goto a
	}
	t = aX
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+256))
	a1 = *(*int32)(unsafe.Add(a, _consts[12]))
	k = a1
	u = a0
	goto F
G:
	S = a2
	goto H
I:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(s == 1) != 0 {
		goto P
	}
	C = k
Q:
	a6 = m.G1
	if a6 == 0 {
		goto R
	}
S:
	D = C
	goto J
P:
	m.StepsLeft = b - 1
	a4 = Fn7908(m, 16823867, 13)
	a = m.M
	b = m.StepsLeft
	T = 1
	a5 = m.G1
	if a5 == T {
		E = t
		F = k
		G = u
		H = T
		goto a
	}
	C = a4
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[12])) = C
	goto S
K:
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	goto L
M:
	U = 1
	m.StepsLeft = b - 1
	a9 = Fn8594(m, u, D, U, j)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == U {
		E = t
		F = D
		G = u
		H = 2
		goto a
	}
	goto N
O:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(h)+240)))
	bd = bc | 4096
	*(*uint16)(unsafe.Add(a, uint32(h)+240)) = uint16(bd)
	m.G0 = j + 16
	goto d
t:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bq + W - 1
	goto b
u:
	m.G0 = f + 16
	goto v
}
func Fn952(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, ac, x, i, j, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, o, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17311112 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17311112)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+241)))
	if ac&1 != 0 {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828078)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, g, H, I, J, K, c, h, e, q, L int32
	var N, O, P, Q, R, S, o, T, d, U, V, r, s, t, i, j int32
	var W, p, u, X, v, Y, Z, aa, w, ab, x, ac, k, l, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, n, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	h = l1
	e = f
	q = f
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	o = f
f:
	T = m.G1
	if T != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	t = f
	i = e
	j = d
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(o == v) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	k = i
	l = j
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = H
	h = I
	e = K
	q = J
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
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
	o = S
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		k = e
		l = d
		goto a
	}
	if c&3 != 0 {
		k = e
		l = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 12 {
		k = e
		l = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r & -2
	t = s
	i = r
	j = s
	goto j
k:
	p = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 17311112 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if u != 0 {
		p = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, j, 17311112)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		z = i
		A = j
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if i&1 != 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ab
w:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ac)+180)) = h
	m.StepsLeft = b
	return h
v:
	x = w
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828078)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = k
		A = l
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn956(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, ac, x, i, j, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, o, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17311112 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17311112)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+240)))
	if int32(uint32(ac)>>12)&1 != 0 {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828078)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, x, y, i, ab int32
	var ac, aM, aN, aO, aP, aQ, aR, aS, q, aT, aU, z, ad, aV, A, ae int32
	var aW, aX, j, f, aY, af, aZ, ag, B, a0, a1, a2, a3, a4, C, a5 int32
	var a6, a7, c, ah, D, a8, a9, ba, bb, bc, bd, be, E, bf, bg, ai int32
	var aj, bh, F, G, bi, ak, H, bj, bk, e, bl, I, bm, bn, bo, bp int32
	var al, bq, am, an, br, ao, ap, aq, bs, bt, bu, bv, bw, bx, J, by int32
	var bz, bA, K, bB, k, bC, bD, r, bE, bF, bG, bH, bI, l, bJ, bK int32
	var bL, bM, bN, n, g, ar, as, L, bO, bP, bQ, bR, bS, bT, bU, s int32
	var bV, bW, at, bX, bY, N, d, bZ, t, b0, au, b1, b2, u, b3, b4 int32
	var v, b5, b6, av, b7, O, b8, b9, ca, P, Q, R, cb, aw, cc, cd int32
	var ce, S, T, U, V, W, cf, cg, ch, ci, cj, ck, o, cl, cm, cn int32
	var ax, co, ay, cp, cq, az, X, aA, cr, cs, Y, ct, cu, cv, aB, cw int32
	var Z, aa, cx, cy, cz, cA, cB, cC, p, cD, cE, cF int32
	_ = cc
	w = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	x = l0
	y = l1
	i = l2
	ab = w
	ac = w
j:
	aM = m.G1
	if aM == 2 {
		goto k
	}
	q = w
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	j = ab
	f = ac
n:
	aY = m.G1
	if j != 0 {
		goto o
	}
	af = 1
p:
	if af != 0 {
		goto q
	}
	ay = j
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	Y = ay
t:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(q == 2) != 0 {
		goto u
	}
	aB = i
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	x = aH
	y = aL
	i = aI
	ab = aJ
	ac = aK
	goto j
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aa
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	m.StepsLeft = b
	return 0
k:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	q = aS
	goto l
m:
	aU = m.G0
	z = 16
	ad = aU - z
	m.G0 = ad
	aV = m.G0
	A = aV - z
	m.G0 = A
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aX = Fn8557(m, aW)
	a = m.M
	b = m.StepsLeft
	m.G0 = A + z
	j = base.B2i32(base.B2i32(aX != 0) == 0)
	f = ad
	goto n
o:
	af = aY
	goto p
q:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(q == ag) != 0 {
		goto x
	}
	k = j
y:
	bC = m.G1
	if bC == 0 {
		goto z
	}
A:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	ay = k
	goto r
x:
	B = 0
	a0 = m.G1
	if a0 == 2 {
		goto D
	}
	c = i
	ah = B
	D = B
E:
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	E = B
G:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	G = ah
I:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(E == ak) != 0 {
		goto J
	}
	e = G
K:
	bl = m.G1
	if bl != 0 {
		goto L
	}
	I = base.B2i32(e == 0)
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
O:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(E == 1) != 0 {
		goto P
	}
	am = e
Q:
	an = am
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bB = m.G1
	if bB == 1 {
		Z = j
		aa = 0
		goto a
	}
	k = K
	goto y
D:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = a5
	ah = a7
	D = a6
	goto E
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aq
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	K = 0
	goto b
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	E = be
	goto G
H:
	bg = base.B2i32(c == 0)
	if c == 0 {
		F = bg
		goto c
	}
	ai = c & 3
	if ai != 0 {
		F = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = base.B2i32(aj&31 != 5)
	if aj&31 != 5 {
		F = bh
		goto c
	}
	K = c
	goto b
c:
	G = F
	goto I
J:
	H = 0
	m.StepsLeft = b - 1
	bj = Fn8594(m, c, 3473, H, H)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		ao = G
		ap = D
		aq = H
		goto e
	}
	e = bj
	goto K
L:
	I = D
	goto M
N:
	if I != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn&31 == 5 {
		an = e
		goto R
	}
f:
	goto O
P:
	m.StepsLeft = b - 1
	bp = Fn6041(m, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bq = m.G1
	if bq == al {
		ao = e
		ap = I
		aq = al
		goto e
	}
	am = bp
	goto Q
S:
	K = an
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto A
B:
	r = 0
	bE = m.G1
	if bE == 2 {
		goto T
	}
	n = 16902617
	g = f
	ar = r
	as = r
	L = r
U:
	bO = m.G1
	if bO == 2 {
		goto V
	}
	s = r
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	N = ar
	d = as
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	t = N
aa:
	b0 = m.G1
	au = 0
	if base.B2i32(b0 == au)|base.B2i32(s == au) != 0 {
		goto ab
	}
	u = t
ac:
	b3 = m.G1
	if b3 == 0 {
		goto ad
	}
	v = L
ae:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 1) != 0 {
		goto af
	}
	O = g
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
	P = n
	Q = O
	R = u
ai:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(s == 2) != 0 {
		goto aj
	}
g:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
h:
	ax = 1
	co = m.G1
	if co == ax {
		Z = k
		aa = ax
		goto a
	}
	goto C
T:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = bJ
	g = bN
	ar = bK
	as = bL
	L = bM
	goto U
d:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = W
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	goto h
V:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	s = bU
	goto W
X:
	bW = m.G0
	at = bW - 16
	m.G0 = at
	m.StepsLeft = b - 1
	bX = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	N = base.B2i32(bY == 2)
	d = at
	goto Y
Z:
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	t = d + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	b1 = Fn8798(m, t)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		S = n
		T = g
		U = t
		V = L
		W = 0
		goto d
	}
	u = b1
	goto ac
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = b4
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn3969(m, 0, u, v, n, g)
	a = m.M
	b = m.StepsLeft
	av = 1
	b7 = m.G1
	if b7 == av {
		S = n
		T = g
		U = u
		V = v
		W = av
		goto d
	}
	O = b6
	goto ag
ah:
	b9 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	ca = *(*int32)(unsafe.Add(a, _consts[14]))
	P = b9
	Q = ca
	R = d + 12
	goto ai
aj:
	aw = 1
	m.StepsLeft = b - 1
	cc = Fn8681(m, P, Q, aw, R)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aw {
		S = P
		T = Q
		U = R
		V = v
		W = 2
		goto d
	}
	goto g
ak:
	m.G0 = d + 16
	goto h
s:
	cq = m.G0
	az = 16
	X = cq - az
	m.G0 = X
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aA
	cr = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	cs = Fn8556(m, cr)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + az
	Y = base.B2i32(cs != 0)
	goto t
u:
	m.StepsLeft = b - 1
	cu = Fn6055(m, x, y, i, Y)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		Z = Y
		aa = 2
		goto a
	}
	aB = cu
	goto v
w:
	m.G0 = f + 16
	m.StepsLeft = b
	return aB
}
func Fn1033(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak int32
	var h, al, u, am, an, B, C, D, v, ao, E, ap, aq, k, ar, as int32
	var at, au, av, l, aw, ax, ay, az, d, e, i, F, aA, aB, aC, aD int32
	var aE, aF, aG, w, aH, f, aI, aJ, G, H, I, n, o, aK, x, J int32
	var aL, K, aM, aN, aO, L, aP, N, p, q, aQ, aR, y, aS, O, aT int32
	var aU, P, Q, R, S, aV, aW, aX, aY, aZ, a0, r, a1, a2, a3, T int32
	var U, a4, j, a5, g, a6, a7, a8, V, a9, ba, z, bb, bc, bd, s int32
	var t, be, bf, bg, bh, bi, W, bj, bk, bl, bm, bn int32
	A = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	c = l0
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	h = A
i:
	al = m.G1
	if al != 0 {
		goto j
	}
	u = base.B2i32(c == 0)
k:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto l
	}
	if u != 0 {
		g = c
		goto b
	}
	if c&3 != 0 {
		g = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&2048 != 0 {
		g = c
		goto b
	}
	C = base.B2i32(B&16415 != 16389)
m:
	if C != 0 {
		goto n
	}
	D = 1
o:
	v = 0
	ao = m.G1
	if base.B2i32(ao == v)|base.B2i32(h == v) != 0 {
		goto p
	}
	E = v
q:
	if E != 0 {
		goto r
	}
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	j = c
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	g = j
b:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	V = g
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	z = V
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	bd = m.G1
	if bd == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto g
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = t
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + W
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = s
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + W
	m.StepsLeft = b
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto i
j:
	u = A
	goto k
l:
	C = u
	goto m
n:
	D = am
	goto o
p:
	E = D
	goto q
r:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		s = c
		t = 0
		goto a
	}
	goto s
t:
	k = 0
	ar = m.G1
	if ar == 2 {
		goto F
	}
	d = c
	e = 17315356
	i = k
	F = k
G:
	aA = m.G1
	if aA == 2 {
		goto H
	}
	w = k
I:
	aH = m.G1
	if aH != 0 {
		goto J
	}
	f = base.B2i32(d == 0)
K:
	aI = m.G1
	if aI == 0 {
		goto L
	}
	I = k
	n = i
	o = f
M:
	aK = m.G1
	if aK == 0 {
		goto N
	}
O:
	aL = m.G1
	K = 0
	if base.B2i32(aL == K)|base.B2i32(w == K) != 0 {
		goto P
	}
Q:
	aN = m.G1
	if aN == 0 {
		goto R
	}
S:
	aO = m.G1
	if aO == 0 {
		goto T
	}
	p = n
	q = o
c:
	aQ = m.G1
	if aQ == 0 {
		goto U
	}
	y = e
V:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto W
	}
X:
	aU = m.G1
	if aU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 1
	a4 = m.G1
	if a4 == U {
		s = c
		t = U
		goto a
	}
	j = T
	goto u
F:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = aw
	e = ax
	i = az
	F = ay
	goto G
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = S
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	T = 0
	goto d
H:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = aG
	goto I
J:
	f = F
	goto K
L:
	if f != 0 {
		p = i
		q = f
		goto c
	}
	if d&3 != 0 {
		p = i
		q = f
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ&31 != 12 {
		p = i
		q = f
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	H = G & -2
	I = H
	n = G
	o = H
	goto M
N:
	x = I
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == x {
		goto S
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if J != 0 {
		x = J
		goto Z
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn3988(m, o, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		P = e
		Q = n
		R = o
		S = 0
		goto e
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	L = d + 20
	if n&1 != 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aP
ab:
	T = N
	goto d
aa:
	N = L
	goto ab
U:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aR
	goto V
W:
	m.StepsLeft = b - 1
	Fn3989(m, d, y)
	a = m.M
	b = m.StepsLeft
	O = 1
	aT = m.G1
	if aT == O {
		P = y
		Q = p
		R = q
		S = O
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if j == 0 {
		V = j
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b
	return 1
w:
	m.StepsLeft = b - 1
	Fn4072(m, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		s = g
		t = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ba = *(*int32)(unsafe.Add(a, _consts[15]))
	z = ba
	goto B
C:
	m.StepsLeft = b - 1
	Fn3962(m, z, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		s = z
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1053(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ay, az, aA, aB, aC, A, aD, aE, aF, i, B, j, aG, aH, aI int32
	var aJ, aK, aL, aM, k, aN, R, l, aO, aP, aQ, aR, aS, n, aT, aU int32
	var aV, aW, c, d, g, S, aX, aY, aZ, a0, a1, a2, a3, C, a4, e int32
	var a5, a6, T, U, V, o, p, a7, D, W, a8, X, a9, ba, bb, Y int32
	var bc, Z, q, r, bd, be, E, bf, aa, bg, bh, ab, ac, ad, ae, bi int32
	var bj, bk, bl, bm, bn, s, bo, bp, bq, af, br, h, bs, t, bt, ag int32
	var u, F, v, bu, G, ah, ai, w, H, bv, aj, bw, bx, by, bz, bA int32
	var ak, bB, bC, x, al, bD, bE, bF, bG, bH, bI, bJ, am, bK, bL, y int32
	var bM, an, I, bN, bO, f, bP, ao, bQ, ap, bR, bS, bT, bU, bV, bW int32
	var aq, bX, bY, bZ, ar, as, b0, at, au, J, b1, av, aw, ax, b2, b3 int32
	var K, b4, b5, b6, L, N, O, P, b7, b8, b9, ca, cb, cc, Q, cd int32
	var ce, cf int32
	z = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	i = l0
	B = z
	j = z
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	k = z
i:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(k == R) != 0 {
		goto j
	}
	h = i
k:
	bs = m.G1
	if bs != 0 {
		goto l
	}
	t = base.B2i32(h == 0)
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	u = h
	F = t
	v = j
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	w = u
	H = F
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	at = H
s:
	au = w
	J = at
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	av = au
	aw = J
	ax = v
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	K = av
x:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = P
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	m.StepsLeft = b
	return 0
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = aD
	B = aF
	j = aE
	goto g
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto i
j:
	l = 0
	aO = m.G1
	if aO == 2 {
		goto B
	}
	c = i
	d = 17315356
	g = l
	S = l
C:
	aX = m.G1
	if aX == 2 {
		goto D
	}
	C = l
E:
	a4 = m.G1
	if a4 != 0 {
		goto F
	}
	e = base.B2i32(c == 0)
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	V = l
	o = g
	p = e
I:
	a7 = m.G1
	if a7 == 0 {
		goto J
	}
K:
	a8 = m.G1
	X = 0
	if base.B2i32(a8 == X)|base.B2i32(C == X) != 0 {
		goto L
	}
M:
	ba = m.G1
	if ba == 0 {
		goto N
	}
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
	q = o
	r = p
b:
	bd = m.G1
	if bd == 0 {
		goto Q
	}
	E = d
R:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(C == 1) != 0 {
		goto S
	}
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	br = m.G1
	if br == 1 {
		L = i
		N = B
		O = j
		P = 0
		goto a
	}
	h = af
	goto k
B:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = aT
	d = aU
	g = aW
	S = aV
	goto C
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ac
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	af = 0
	goto c
D:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	C = a3
	goto E
F:
	e = S
	goto G
H:
	if e != 0 {
		q = g
		r = e
		goto b
	}
	if c&3 != 0 {
		q = g
		r = e
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 != 12 {
		q = g
		r = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	V = U
	o = T
	p = U
	goto I
J:
	D = V
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == D {
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if W != 0 {
		D = W
		goto V
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn3988(m, p, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ab = d
		ac = o
		ad = p
		ae = 0
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Y = c + 20
	if o&1 != 0 {
		goto W
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bc
X:
	af = Z
	goto c
W:
	Z = Y
	goto X
Q:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	E = be
	goto R
S:
	m.StepsLeft = b - 1
	Fn3989(m, c, E)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bg = m.G1
	if bg == aa {
		ab = E
		ac = q
		ad = r
		ae = aa
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = B
	goto m
n:
	if t != 0 {
		av = h
		aw = t
		ax = j
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	u = ag
	F = 1
	v = base.B2i32(ag == 2)
	goto o
p:
	if v != 0 {
		au = u
		J = F
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ah = base.B2i32(1073741823 < uint32(G))
	if ah != 0 {
		w = G
		H = ah
		goto q
	}
	ai = 1
	m.StepsLeft = b
	return G<<(uint(ai)%32) | ai
r:
	aj = 0
	bw = m.G1
	if bw == 2 {
		goto Y
	}
	x = w
	al = aj
Z:
	bD = m.G1
	if bD == 2 {
		goto aa
	}
	am = aj
ab:
	bK = m.G1
	if bK == 0 {
		goto ac
	}
	y = al
ad:
	bM = m.G1
	an = 0
	if base.B2i32(bM == an)|base.B2i32(am == an) != 0 {
		goto ae
	}
	f = y
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	b0 = m.G1
	if b0 == as {
		L = w
		N = H
		O = v
		P = as
		goto a
	}
	at = ar
	goto s
Y:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	x = bB
	al = bC
	goto Z
ah:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	ar = 0
	goto e
aa:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	am = bJ
	goto ab
ac:
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	y = bL
	goto ad
ae:
	I = 1
	m.StepsLeft = b - 1
	bN = Fn3221(m, y, I, I)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == I {
		goto ah
	}
	f = bN
	goto af
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao&16384 != 0 {
		goto ai
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = x
	ap = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ap
	ar = f
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ao&-16744449 | 32768
	ap = x
	goto aj
u:
	m.StepsLeft = b
	return J
w:
	b3 = *(*int32)(unsafe.Add(a, _consts[15]))
	K = b3
	goto x
y:
	m.StepsLeft = b - 1
	Fn3962(m, K, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		L = K
		N = aw
		O = ax
		P = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1055(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aG, aH, aI, aJ, aK, T, aL, aM, k, C, aN, aO, aP, aQ, aR int32
	var aS, aT, g, aU, U, l, aV, aW, aX, aY, aZ, n, a0, a1, a2, a3 int32
	var c, e, h, V, a4, a5, a6, a7, a8, a9, ba, D, bb, f, bc, bd int32
	var W, X, Y, o, p, be, E, Z, bf, aa, bg, bh, bi, ab, bj, ac int32
	var q, r, bk, bl, F, bm, ad, bn, bo, ae, af, ag, ah, bp, bq, br int32
	var bs, bt, bu, s, bv, bw, bx, ai, by, d, bz, t, bA, bB, u, bC int32
	var aj, G, H, v, bD, ak, bE, bF, bG, bH, bI, al, bJ, bK, w, am int32
	var bL, I, bM, bN, bO, bP, bQ, bR, bS, bT, an, bU, bV, J, bW, ao int32
	var bX, bY, K, bZ, b0, b1, b2, b3, b4, ap, b5, b6, b7, aq, ar, b8 int32
	var as, i, x, b9, at, ca, cb, cc, cd, ce, au, cf, cg, y, av, ch int32
	var ci, cj, ck, cl, cm, cn, aw, co, cp, ax, j, cq, cr, L, ay, cs int32
	var N, az, O, ct, aA, cu, cv, P, cw, cx, cy, cz, cA, cB, cC, aB int32
	var cD, cE, cF, aC, cG, Q, cH, aD, aE, cI, cJ, R, cK, cL, cM, z int32
	var A, B, cN, cO, cP, cQ, cR, cS, aF, cT, cU, cV int32
	S = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	k = l0
	C = S
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	g = S
m:
	aU = m.G1
	U = 0
	if base.B2i32(aU == U)|base.B2i32(g == U) != 0 {
		goto n
	}
	d = C
o:
	bz = m.G1
	if bz != 0 {
		goto p
	}
	t = base.B2i32(d == 0)
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	u = t
s:
	bC = m.G1
	if bC == 0 {
		goto t
	}
	H = u
	v = d
u:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	as = H
w:
	i = as
	x = v
c:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	Q = i
y:
	cH = m.G1
	if cH == 0 {
		goto z
	}
	aD = Q
	aE = x
A:
	cI = m.G1
	if cI == 0 {
		goto B
	}
	R = aD
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k = aL
	C = aM
	goto k
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = B
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = z
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = A
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	m.StepsLeft = b
	return 0
l:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto m
n:
	l = 0
	aV = m.G1
	if aV == 2 {
		goto G
	}
	c = k
	e = 17315356
	h = l
	V = l
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	D = l
J:
	bb = m.G1
	if bb != 0 {
		goto K
	}
	f = base.B2i32(c == 0)
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
	Y = l
	o = h
	p = f
N:
	be = m.G1
	if be == 0 {
		goto O
	}
P:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(D == aa) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	q = o
	r = p
b:
	bk = m.G1
	if bk == 0 {
		goto V
	}
	F = e
W:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(D == 1) != 0 {
		goto X
	}
Y:
	bo = m.G1
	if bo == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		z = k
		A = C
		B = 0
		goto a
	}
	d = ai
	goto o
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = a0
	e = a1
	h = a3
	V = a2
	goto H
e:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ah
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	ai = 0
	goto d
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	D = ba
	goto J
K:
	f = V
	goto L
M:
	if f != 0 {
		q = h
		r = f
		goto b
	}
	if c&3 != 0 {
		q = h
		r = f
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		q = h
		r = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = W & -2
	Y = X
	o = W
	p = X
	goto N
O:
	E = Y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == E {
		goto T
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if Z != 0 {
		E = Z
		goto aa
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3988(m, p, e)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ae = e
		af = o
		ag = p
		ah = 0
		goto e
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ab = c + 20
	if o&1 != 0 {
		goto ab
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bj
ac:
	ai = ac
	goto d
ab:
	ac = ab
	goto ac
V:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	F = bl
	goto W
X:
	m.StepsLeft = b - 1
	Fn3989(m, c, F)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bn = m.G1
	if bn == ad {
		ae = F
		af = q
		ag = r
		ah = ad
		goto e
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = k
	goto q
r:
	if t != 0 {
		aD = t
		aE = d
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = bB
	goto s
t:
	if u != 0 {
		i = u
		x = d
		goto c
	}
	aj = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 2 {
		i = aj
		x = G
		goto c
	}
	H = aj
	v = G
	goto u
v:
	ak = 0
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	w = v
	am = ak
ae:
	bL = m.G1
	if bL != 0 {
		goto af
	}
	I = 0
ag:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	an = ak
ai:
	if base.B2i32(bM == 0)|base.B2i32(an == 0) != 0 {
		goto aj
	}
	J = w
ak:
	bW = m.G1
	if bW == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = 1
	b8 = m.G1
	if b8 == ar {
		z = H
		A = v
		B = ar
		goto a
	}
	as = aq
	goto w
am:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = I
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	aq = 0
	goto f
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 8
	bI = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	w = bJ
	am = bK
	goto ae
af:
	I = am
	goto ag
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	an = bT
	goto ai
aj:
	m.StepsLeft = b - 1
	bU = Fn3537(m, w)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto am
	}
	J = bU
	goto ak
al:
	if J < 0 {
		K = I
		goto g
	}
	ao = J & 16777215
	bX = *(*int32)(unsafe.Add(a, _consts[16]))
	if bX <= ao {
		K = 0
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[17])))
	K = bY
g:
	aq = K
	goto f
x:
	at = 0
	ca = m.G1
	if ca == 2 {
		goto an
	}
	y = i
	av = at
ao:
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	aw = at
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
	j = av
as:
	cq = m.G1
	if cq == 0 {
		goto at
	}
	O = y
au:
	ct = m.G1
	aA = 0
	if base.B2i32(ct == aA)|base.B2i32(aw == aA) != 0 {
		goto av
	}
aw:
	cv = m.G1
	if cv == 0 {
		goto ax
	}
	P = O
h:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		z = i
		A = x
		B = 2
		goto a
	}
	Q = aC
	goto y
an:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(au)))
	cg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	y = cf
	av = cg
	goto ao
az:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = j
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aC = 0
	goto i
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aw = cn
	goto aq
ar:
	cp = m.G0
	ax = cp - 16
	m.G0 = ax
	j = ax
	goto as
at:
	if y == 0 {
		goto aA
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y+68)))
	L = cr & 16777215
	ay = base.B2i32(255 < uint32(L))
	if ay == 0 {
		goto aB
	}
	az = ay
aC:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	O = az
	goto au
aA:
	P = 2
	goto h
aB:
	cs = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	N = Fn3056(m, cs, L)
	a = m.M
	b = m.StepsLeft
	if N != 2 {
		P = N
		goto h
	}
	az = N
	goto aC
av:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, j)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.G0 = j + 16
	aC = P
	goto i
z:
	m.StepsLeft = b
	return Q
B:
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	R = cJ
	goto C
D:
	m.StepsLeft = b - 1
	Fn3962(m, R, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		z = R
		A = aE
		B = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, h, q, r, J int32
	var s, aq, ar, as, at, au, av, aw, i, ax, ay, f, az, K, aA, L int32
	var aB, aC, t, aD, j, aE, aF, N, u, O, aG, aH, k, aI, l, aJ int32
	var aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, v, w, x int32
	var y, z, P, Q, R, aW, aX, aY, aZ, a0, a1, a2, S, a3, a4, A int32
	var B, a5, a6, T, n, C, D, E, a7, U, a8, a9, V, ba, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj, W, X, bk, o, bl, bm, Y, Z int32
	var bn, aa, bo, bp, bq, br, bs, bt, bu, ab, bv, bw, bx, by, bz, bA int32
	var bB, ac, bC, bD, F, bE, ad, ae, bF, bG, bH, bI, bJ, bK, bL, af int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, G, H, I, bU, bV, bW, bX, bY int32
	var bZ, g, b0, b1, b2 int32
	p = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	q = l1
	r = l2
	J = p
	s = p
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	i = p
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	f = J
h:
	az = m.G1
	if f != 0 {
		goto i
	}
	K = 1
j:
	if K != 0 {
		goto k
	}
	j = f
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	k = s
n:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	o = j
p:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto q
	}
	Y = base.B2i32(o != 2)
r:
	if Y != 0 {
		goto s
	}
	Z = 1
t:
	if Z != 0 {
		goto u
	}
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = al
	q = ap
	r = am
	J = an
	s = ao
	goto d
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = I
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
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
	i = aw
	goto f
g:
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	f = ay
	goto h
i:
	K = az
	goto j
k:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(i == L) != 0 {
		goto x
	}
	t = f
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
A:
	j = t
	goto l
x:
	m.StepsLeft = b - 1
	aB = Fn7908(m, 16801801, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		G = f
		H = s
		I = 0
		goto a
	}
	t = aB
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[19])) = t
	goto A
m:
	aF = m.G0
	N = 16
	u = aF - N
	m.G0 = u
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	aG = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	aH = Fn8556(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + N
	k = base.B2i32(aH != 0)
	goto n
o:
	l = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	v = r
	w = j
	x = h
	y = q
	z = k
	P = l
	Q = l
	R = l
C:
	aW = m.G1
	if aW == 2 {
		goto D
	}
	S = l
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	n = z
	C = P
	D = Q
	E = R
G:
	a7 = m.G1
	U = 0
	if base.B2i32(a7 == U)|base.B2i32(S == U) != 0 {
		goto H
	}
	V = n
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bk = m.G1
	if bk == X {
		G = j
		H = k
		I = X
		goto a
	}
	o = W
	goto p
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 32
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = aO
	w = aP
	x = aQ
	y = aR
	z = aS
	P = aV
	Q = aT
	R = aU
	goto C
K:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	W = 0
	goto b
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	S = a2
	goto E
F:
	a4 = m.G0
	A = a4 - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	a5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if z != 0 {
		goto L
	}
	T = 1
M:
	n = T
	C = a6
	D = A
	E = B
	goto G
L:
	T = 4
	goto M
H:
	m.StepsLeft = b - 1
	a8 = Fn8737(m, E, v, w, x, y, n, C)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto K
	}
	V = a8
	goto I
J:
	m.G0 = D + 16
	W = V
	goto b
q:
	Y = h
	goto r
s:
	Z = bl
	goto t
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	goto v
N:
	aa = 0
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	ab = aa
R:
	bv = m.G1
	if bv == 2 {
		goto S
	}
	ac = aa
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	F = ab
V:
	bE = m.G1
	ad = 0
	if base.B2i32(bE == ad)|base.B2i32(ac == ad) != 0 {
		goto W
	}
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
Z:
	bR = m.G1
	if bR == 1 {
		G = o
		H = k
		I = 2
		goto a
	}
	goto O
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ab = bu
	goto R
aa:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ae
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + af
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + af
	goto Z
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ac = bB
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	F = bD
	goto V
W:
	ae = 0
	m.StepsLeft = b - 1
	Fn3962(m, F, 16901842, ae)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return o
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, h, q, r, J int32
	var s, aq, ar, as, at, au, av, aw, i, ax, ay, f, az, K, aA, L int32
	var aB, aC, t, aD, j, aE, aF, N, u, O, aG, aH, k, aI, l, aJ int32
	var aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, v, w, x int32
	var y, z, P, Q, R, aW, aX, aY, aZ, a0, a1, a2, S, a3, a4, A int32
	var B, a5, a6, T, n, C, D, E, a7, U, a8, a9, V, ba, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj, W, X, bk, o, bl, bm, Y, Z int32
	var bn, aa, bo, bp, bq, br, bs, bt, bu, ab, bv, bw, bx, by, bz, bA int32
	var bB, ac, bC, bD, F, bE, ad, ae, bF, bG, bH, bI, bJ, bK, bL, af int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, G, H, I, bU, bV, bW, bX, bY int32
	var bZ, g, b0, b1, b2 int32
	p = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	q = l1
	r = l2
	J = p
	s = p
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	i = p
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	f = J
h:
	az = m.G1
	if f != 0 {
		goto i
	}
	K = 1
j:
	if K != 0 {
		goto k
	}
	j = f
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	k = s
n:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	o = j
p:
	bl = m.G1
	bm = m.G1
	if bm != 0 {
		goto q
	}
	Y = base.B2i32(o != 2)
r:
	if Y != 0 {
		goto s
	}
	Z = 1
t:
	if Z != 0 {
		goto u
	}
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = al
	q = ap
	r = am
	J = an
	s = ao
	goto d
a:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = I
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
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
	i = aw
	goto f
g:
	ay = *(*int32)(unsafe.Add(a, _consts[21]))
	f = ay
	goto h
i:
	K = az
	goto j
k:
	aA = m.G1
	L = 0
	if base.B2i32(aA == L)|base.B2i32(i == L) != 0 {
		goto x
	}
	t = f
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
A:
	j = t
	goto l
x:
	m.StepsLeft = b - 1
	aB = Fn7908(m, 16903271, 4)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		G = f
		H = s
		I = 0
		goto a
	}
	t = aB
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[21])) = t
	goto A
m:
	aF = m.G0
	N = 16
	u = aF - N
	m.G0 = u
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = O
	aG = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	aH = Fn8556(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + N
	k = base.B2i32(aH != 0)
	goto n
o:
	l = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	v = r
	w = j
	x = h
	y = q
	z = k
	P = l
	Q = l
	R = l
C:
	aW = m.G1
	if aW == 2 {
		goto D
	}
	S = l
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	n = z
	C = P
	D = Q
	E = R
G:
	a7 = m.G1
	U = 0
	if base.B2i32(a7 == U)|base.B2i32(S == U) != 0 {
		goto H
	}
	V = n
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = 1
	bk = m.G1
	if bk == X {
		G = j
		H = k
		I = X
		goto a
	}
	o = W
	goto p
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 32
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = aO
	w = aP
	x = aQ
	y = aR
	z = aS
	P = aV
	Q = aT
	R = aU
	goto C
K:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 32
	W = 0
	goto b
D:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	S = a2
	goto E
F:
	a4 = m.G0
	A = a4 - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	a5 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if z != 0 {
		goto L
	}
	T = 1
M:
	n = T
	C = a6
	D = A
	E = B
	goto G
L:
	T = 4
	goto M
H:
	m.StepsLeft = b - 1
	a8 = Fn8737(m, E, v, w, x, y, n, C)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto K
	}
	V = a8
	goto I
J:
	m.G0 = D + 16
	W = V
	goto b
q:
	Y = h
	goto r
s:
	Z = bl
	goto t
u:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	goto v
N:
	aa = 0
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	ab = aa
R:
	bv = m.G1
	if bv == 2 {
		goto S
	}
	ac = aa
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	F = ab
V:
	bE = m.G1
	ad = 0
	if base.B2i32(bE == ad)|base.B2i32(ac == ad) != 0 {
		goto W
	}
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
Z:
	bR = m.G1
	if bR == 1 {
		G = o
		H = k
		I = 2
		goto a
	}
	goto O
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ab = bu
	goto R
aa:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ae
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + af
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = F
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + af
	goto Z
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ac = bB
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	F = bD
	goto V
W:
	ae = 0
	m.StepsLeft = b - 1
	Fn3962(m, F, 16901842, ae)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return o
}
func Fn1107(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aa, ab, ac, ad, ae, u, af, ag, ah, e, v, w, ai, aj, ak int32
	var al, am, an, ao, i, ap, H, j, aq, ar, as, at, au, k, av, aw int32
	var ax, ay, d, f, h, I, az, aA, aB, aC, aD, aE, aF, x, aG, g int32
	var aH, aI, J, K, L, l, n, aJ, y, N, aK, O, aL, aM, aN, P int32
	var aO, Q, o, p, aP, aQ, z, aR, R, aS, aT, S, T, U, V, aU int32
	var aV, aW, aX, aY, aZ, q, a0, a1, a2, W, a3, c, a4, a5, r, a6 int32
	var A, a7, a8, s, a9, X, ba, bb, Y, Z, bc, bd, B, be, bf, bg int32
	var C, D, E, F, bh, bi, bj, bk, bl, bm, G, bn, bo, bp int32
	t = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	e = l0
	v = t
	w = t
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	i = t
h:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(i == H) != 0 {
		goto i
	}
	c = v
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	r = w
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	s = e
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	Y = s
	Z = r
r:
	bc = m.G1
	if bc == 0 {
		goto s
	}
	B = Y
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = af
	v = ah
	w = ag
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = F
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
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
	i = ao
	goto h
i:
	j = 0
	aq = m.G1
	if aq == 2 {
		goto x
	}
	d = e
	f = 17315420
	h = j
	I = j
y:
	az = m.G1
	if az == 2 {
		goto z
	}
	x = j
A:
	aG = m.G1
	if aG != 0 {
		goto B
	}
	g = base.B2i32(d == 0)
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	L = j
	l = h
	n = g
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
G:
	aK = m.G1
	O = 0
	if base.B2i32(aK == O)|base.B2i32(x == O) != 0 {
		goto H
	}
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	o = l
	p = n
b:
	aP = m.G1
	if aP == 0 {
		goto M
	}
	z = f
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	aT = m.G1
	if aT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		C = e
		D = v
		E = w
		F = 0
		goto a
	}
	c = W
	goto j
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = av
	f = aw
	h = ay
	I = ax
	goto y
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = V
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	W = 0
	goto c
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto A
B:
	g = I
	goto C
D:
	if g != 0 {
		o = h
		p = g
		goto b
	}
	if d&3 != 0 {
		o = h
		p = g
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI&31 != 12 {
		o = h
		p = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = J & -2
	L = K
	l = J
	n = K
	goto E
F:
	y = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == y {
		goto K
	}
	N = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if N != 0 {
		y = N
		goto R
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn3988(m, n, f)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		S = f
		T = l
		U = n
		V = 0
		goto d
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	P = d + 20
	if l&1 != 0 {
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aO
T:
	W = Q
	goto c
S:
	Q = P
	goto T
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	z = aQ
	goto N
O:
	m.StepsLeft = b - 1
	Fn3989(m, d, z)
	a = m.M
	b = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		S = z
		T = o
		U = p
		V = R
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = base.B2i32(a5 == 2)
	goto l
m:
	if r != 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[22]))
		s = a8
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&1 == 0 {
		Y = e
		Z = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = A & -2
	m.StepsLeft = b
	return e
o:
	m.StepsLeft = b - 1
	Fn3962(m, s, 16797711, 0)
	a = m.M
	b = m.StepsLeft
	X = 1
	ba = m.G1
	if ba == X {
		C = s
		D = c
		E = r
		F = X
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	B = bd
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16786260, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		C = B
		D = c
		E = Z
		F = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, al, am, an, ao, ap, h, aq, ar, as, at, au, d, p, q, r int32
	var I, av, aw, ax, ay, az, aA, aB, n, aC, aD, s, e, aE, J, K int32
	var aF, aG, aH, aI, aJ, t, aK, aL, aM, i, u, v, aN, aO, aP, aQ int32
	var aR, aS, aT, L, aU, aV, N, aW, w, O, P, aX, Q, aY, aZ, R int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, x, a9, ba, bb, y, bc, f int32
	var bd, be, S, bf, T, bg, bh, bi, bj, bk, U, bl, bm, g, z, bn int32
	var bo, bp, bq, br, bs, bt, A, bu, bv, V, bw, j, W, X, bx, Y int32
	var by, bz, bA, bB, bC, B, bD, Z, bE, c, C, bF, bG, bH, bI, aa int32
	var bJ, ab, D, bK, ac, bL, bM, ad, ae, k, bN, af, ag, ah, ai, bO int32
	var bP, bQ, bR, bS, bT, aj, bU, bV, bW, ak, bX, bY, bZ, b0, E, b1 int32
	var b2, b3, b4, F, G, H, b5, b6, b7, b8, b9, ca, l, cb, cc, cd int32
	_ = b2
	o = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	d = l0
	p = l1
	q = l2
	r = o
	I = o
g:
	av = m.G1
	if av == 2 {
		goto h
	}
	n = o
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	e = I
k:
	aE = m.G1
	J = 0
	if base.B2i32(aE == J)|base.B2i32(n == J) != 0 {
		goto l
	}
	f = r
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
o:
	be = m.G1
	if f != 0 {
		goto p
	}
	S = 1
q:
	if S != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	E = d
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
b:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aq
	p = ar
	q = as
	r = au
	I = at
	goto g
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = H
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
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
	n = aB
	goto i
j:
	aD = m.G0
	s = aD - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	e = s
	goto k
l:
	K = 0
	aF = m.G1
	if aF == 2 {
		goto y
	}
	i = d
	u = K
	v = 8
z:
	aN = m.G1
	if aN == 2 {
		goto A
	}
	L = K
B:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(N)+16)))
	w = N
	O = base.B2i32(aW < 0)
D:
	if O != 0 {
		goto E
	}
	P = 1
F:
	if P != 0 {
		goto G
	}
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G1
	if bc == 1 {
		F = d
		G = r
		H = 0
		goto c
	}
	f = y
	goto m
y:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 12
	aJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = aK
	u = aM
	v = aL
	goto z
J:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	y = 0
	goto d
A:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	L = aT
	goto B
C:
	w = u
	O = u
	goto D
E:
	P = aU
	goto F
G:
	aX = m.G1
	Q = 0
	if base.B2i32(aX == Q)|base.B2i32(L == Q) != 0 {
		goto K
	}
	R = i
L:
	a0 = m.G1
	if a0 == 0 {
		goto M
	}
	goto H
K:
	m.StepsLeft = b - 1
	aY = Fn1813(m, i, v)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto J
	}
	R = aY
	goto L
M:
	y = R
	goto d
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = a2
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	goto o
p:
	S = be
	goto q
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 1) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		goto b
	}
	goto s
N:
	T = 0
	bg = m.G1
	if bg == 2 {
		goto P
	}
	g = d
	z = T
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	A = T
S:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto T
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+17)))
	j = V
	W = base.B2i32(bw&144 == 0)
U:
	if W != 0 {
		goto V
	}
	X = 1
W:
	if X != 0 {
		goto X
	}
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	B = j
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	c = g
	C = B
ad:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
	D = C
af:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(A == 1) != 0 {
		goto ag
	}
ah:
	bM = m.G1
	if bM == 0 {
		goto ai
	}
a:
	ak = 1
	bX = m.G1
	if bX == ak {
		F = d
		G = f
		H = ak
		goto c
	}
	goto O
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = bl
	z = bm
	goto Q
e:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto a
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	A = bt
	goto S
T:
	j = z
	W = z
	goto U
V:
	X = bu
	goto W
X:
	bx = m.G1
	Y = 0
	if base.B2i32(bx == Y)|base.B2i32(A == Y) != 0 {
		goto aj
	}
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
	goto Y
aj:
	m.StepsLeft = b - 1
	Fn1723(m, j)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		ag = g
		ah = j
		ai = 0
		goto e
	}
	goto ak
al:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	B = bA
	goto ab
Z:
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(bC)
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 7
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+83)))
	c = Z
	C = bE
	goto ad
ae:
	if C != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bG != 0 {
		goto a
	}
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bI {
		goto am
	}
an:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(aa)
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bJ + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if ab == aa {
		goto a
	}
	D = ab
	goto af
am:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto an
ag:
	m.StepsLeft = b - 1
	Fn1718(m, D, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bL = m.G1
	if bL == ac {
		ag = c
		ah = D
		ai = ac
		goto e
	}
	goto ah
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 7
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	if ae == 0 {
		goto a
	}
	k = ae
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 7
	bN = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bN + 1
	af = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if af != 0 {
		k = af
		goto ao
	}
	goto a
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b0 != 0 {
		goto b
	}
	E = f + 4
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn1553(m, 1050, e, E)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		F = E
		G = f
		H = 2
		goto c
	}
	goto b
w:
	m.G0 = e + 16
	goto x
}
func Fn1608(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, N, O, P, Q, R, t, S, T, b, u, U, V, W, X, Y int32
	var Z, aa, v, ab, ac, w, c, ad, x, j, ae, af, ag, ah, ai, f int32
	var aj, ak, al, am, k, e, y, z, an, ao, ap, aq, ar, as, at, A int32
	var au, av, l, aw, g, n, h, ax, B, ay, az, o, aA, aB, aC, aD int32
	var aE, aF, aG, i, aH, aI, aJ, aK, aL, aM, C, D, E, aN, p, F int32
	var aO, aP, q, aQ, aR, aS, aT, aU, aV, G, aW, aX, aY int32
	var H, I, J, aZ, r, a0, K, L int64
	s = 0
	N = m.G1
	if N == 2 {
		goto e
	}
	b = l0
	u = s
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	v = s
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	c = u
j:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(v == x) != 0 {
		goto k
	}
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = S
	u = T
	goto f
n:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 8
	m.StepsLeft = d
	return 0
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	v = aa
	goto h
i:
	ac = m.G0
	w = ac - 16
	m.G0 = w
	c = w
	goto j
k:
	j = 0
	ae = m.G1
	if ae == 2 {
		goto o
	}
	k = 18658240
	e = c
	y = j
	z = j
p:
	an = m.G1
	if an == 2 {
		goto q
	}
	A = j
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	g = k
	n = y
	h = z
t:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(A == B) != 0 {
		goto u
	}
	o = g
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		goto n
	}
	goto l
o:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = aj
	e = ak
	y = am
	z = al
	goto p
x:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	goto b
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	A = at
	goto r
s:
	av = m.G0
	l = av - 16
	m.G0 = l
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	g = aw
	n = l + 8
	h = l
	goto t
u:
	m.StepsLeft = d - 1
	ay = Fn9678(m, g, 1, n)
	a = m.M
	d = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto x
	}
	o = ay
	goto v
w:
	if o != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = 1000000000
	J = base.I64_div_u_s(H, I)
	*(*int64)(unsafe.Add(a, uint32(e))) = J
	aZ = H - J*I
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(aZ)
z:
	m.G0 = h + 16
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = o
	goto z
m:
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if r != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aM != 0 {
		goto c
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = 1000
	E = base.I32_div_s(C, D)
	K = a0 + base.I64_extend_i32_s(E)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = aN + (C-E*D)*1000000
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p < 1000000000 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p - 1000000000
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K + 1
a:
	q = 0
d:
	m.G0 = c + 16
	m.StepsLeft = d
	return q
c:
	F = 1
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	if r < L {
		q = F
		goto d
	}
	if r != L {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO < aP {
		q = F
		goto d
	}
	goto a
	goto a
}
func Fn1615(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, aa, ab, ac, ad, h, ae, af, ag, ah, c, F, G, H, ai int32
	var aj, ak, al, am, an, ao, i, ap, aq, I, ar, as, d, e, t, at int32
	var J, au, K, av, aw, u, ax, j, ay, az, k, aA, l, aB, aC, aD int32
	var aE, aF, n, aG, aH, aI, aJ, o, v, w, x, aK, aL, aM, aN, aO int32
	var aP, aQ, y, aR, aS, p, aT, L, N, aU, aV, f, aW, aX, aY, aZ int32
	var z, A, B, a0, a1, O, a2, P, a3, Q, R, S, T, U, a4, a5 int32
	var a6, a7, a8, a9, q, ba, bb, bc, V, W, bd, r, be, bf, X, bg int32
	var bh, Y, bi, C, D, E, bj, bk, bl, bm, bn, bo, s, bp, bq, br int32
	g = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	c = l0
	F = g
	G = g
	H = g
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	i = g
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	d = F
	e = G
	t = H
i:
	at = m.G1
	if d != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	j = d
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	k = c
o:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	r = k
q:
	be = m.G1
	if be == 0 {
		goto r
	}
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	Y = r
u:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ae
	F = ah
	G = af
	H = ag
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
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
	i = ao
	goto g
h:
	aq = m.G0
	I = aq - 16
	m.G0 = I
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	d = as
	e = I
	t = ar
	goto i
j:
	J = at
	goto k
l:
	au = m.G1
	K = 0
	if base.B2i32(au == K)|base.B2i32(i == K) != 0 {
		goto w
	}
	u = d
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
z:
	j = u
	goto m
w:
	m.StepsLeft = b - 1
	av = Fn7908(m, 16849300, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		C = c
		D = d
		E = 0
		goto a
	}
	u = av
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[24])) = u
	goto z
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = az
	goto o
p:
	l = 0
	aB = m.G1
	if aB == 2 {
		goto A
	}
	o = k
	v = l
	w = l
	x = l
B:
	aK = m.G1
	if aK == 2 {
		goto C
	}
	y = l
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	p = o
F:
	aT = m.G1
	L = 0
	if base.B2i32(aT == L)|base.B2i32(y == L) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	f = p
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	z = v
	A = w
	B = x
L:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(y == 1) != 0 {
		goto M
	}
	P = f
N:
	a3 = m.G1
	if a3 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 1
	bd = m.G1
	if bd == W {
		C = k
		D = j
		E = W
		goto a
	}
	r = V
	goto q
A:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aG
	v = aJ
	w = aH
	x = aI
	goto B
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = U
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = R
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	V = 0
	goto b
C:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	y = aQ
	goto D
E:
	if o != 0 {
		f = o
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	p = aS
	goto F
G:
	N = 0
	m.StepsLeft = b - 1
	Fn3962(m, p, 16845058, N)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		Q = p
		R = v
		S = w
		T = x
		U = N
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aX = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	aY = Fn9825(m, f)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, _consts[26]))
	z = aY
	A = aZ
	B = aX
	goto L
M:
	m.StepsLeft = b - 1
	a1 = Fn7496(m, B, f, z, A)
	a = m.M
	b = m.StepsLeft
	O = 1
	a2 = m.G1
	if a2 == O {
		Q = f
		R = z
		S = A
		T = B
		U = O
		goto c
	}
	P = a1
	goto N
O:
	V = P
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	goto s
t:
	X = 1
	m.StepsLeft = b - 1
	bg = Fn8594(m, t, j, X, e)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == X {
		C = r
		D = j
		E = 2
		goto a
	}
	Y = bg
	goto u
v:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
}
func Fn1620(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, N, c, k, l, n int32
	var o, O, P, Q, R, S, T, U, p, V, W, q, X, Y, r, h int32
	var s, t, u, f, i, Z, v, aa, ab, w, ac, j, ad, x, ae, af int32
	var y, z, A, B, C, ag, ah, ai, aj, ak, al, g, am, an, ao int32
	d = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	k = d
	l = d
	n = d
	o = d
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	p = d
f:
	V = m.G1
	if V == 0 {
		goto g
	}
h:
	W = m.G1
	q = 0
	if base.B2i32(W == q)|base.B2i32(p == q) != 0 {
		goto i
	}
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	h = k
	s = n
	t = o
l:
	u = l
	f = s
	i = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z == 0 {
		goto n
	}
	j = u
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
q:
	af = m.G1
	if af == 0 {
		goto r
	}
a:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = I
	k = N
	l = J
	n = K
	o = L
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = C
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	p = U
	goto f
g:
	switch c {
	case 0, 2:
		goto a
	default:
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn4483(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		y = k
		z = l
		A = n
		B = o
		C = 0
		goto b
	}
	goto j
k:
	r = 0
	h = c + 12
	s = r
	t = r
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v&8192 == 0 {
		goto s
	}
	if uint32(int32(uint32(v)>>15)&127) <= uint32(f) {
		goto a
	}
	w = h
t:
	ac = *(*int32)(unsafe.Add(a, uint32(w+i)))
	j = ac
	goto o
s:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if aa <= f {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = ab
	goto t
p:
	m.StepsLeft = b - 1
	Fn4483(m, j)
	a = m.M
	b = m.StepsLeft
	x = 1
	ae = m.G1
	if ae == x {
		y = h
		z = j
		A = f
		B = i
		C = x
		goto b
	}
	goto q
r:
	u = j
	f = f + 1
	i = i + 4
	goto m
}
func Fn1632(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ao, ap, aq, ar, as, o, at, au, av, aw, p, q, A, B, ax int32
	var ay, az, aA, aB, aC, aD, d, aE, R, e, aF, aG, aH, aI, aJ, f int32
	var aK, aL, aM, aN, aO, S, T, U, C, r, aP, aQ, aR, aS, aT, aU int32
	var aV, s, aW, aX, V, aY, aZ, g, t, u, a0, W, a1, X, a2, a3 int32
	var D, a4, v, a5, Y, w, a6, a7, Z, a8, h, a9, aa, ab, E, F int32
	var ba, bb, bc, ac, bd, ad, be, G, H, I, J, bf, bg, bh, bi, bj int32
	var bk, i, bl, bm, bn, ae, bo, c, bp, bq, af, br, K, bs, bt, ag int32
	var x, bu, bv, bw, y, bx, L, by, bz, bA, bB, bC, ah, bD, bE, ai int32
	var aj, bF, bG, bH, bI, bJ, bK, bL, ak, bM, bN, N, al, O, P, bO int32
	var am, bP, bQ, bR, bS, bT, bU, bV, bW, an, bX, bY, bZ, b0, b1, b2 int32
	var b3, Q, b4, b5, j, k, l, b6, b7, b8, b9, ca, cb, z, cc, cd int32
	var ce int32
	n = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	p = l0
	q = n
	A = n
	B = n
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	d = n
h:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(d == R) != 0 {
		goto i
	}
	c = A
j:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
	K = q
l:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto m
	}
	ag = base.B2i32(K == 2)
n:
	if base.B2i32(bs == 0)&ag == 0 {
		goto o
	}
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = at
	q = aw
	A = au
	B = av
	goto f
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = l
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = B
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	m.StepsLeft = b
	return 0
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = aD
	goto h
i:
	e = 0
	aF = m.G1
	if aF == 2 {
		goto r
	}
	S = e
	T = e
	U = e
	C = e
	r = e
s:
	aP = m.G1
	if aP == 2 {
		goto t
	}
	s = e
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	g = S
	t = T
	u = U
w:
	a0 = m.G1
	if t != 0 {
		goto x
	}
	W = 1
y:
	if W != 0 {
		goto z
	}
	v = g
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	w = t
C:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(s == 1) != 0 {
		goto D
	}
	h = v
E:
	a9 = m.G1
	if a9 == 0 {
		goto F
	}
	E = w
	F = r
G:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	ac = C
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
K:
	ad = h
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		j = q
		k = A
		l = 0
		goto a
	}
	c = ae
	goto j
r:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = aK
	T = aL
	U = aM
	C = aO
	r = aN
	goto s
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = J
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 20
	ae = 0
	goto c
t:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	s = aV
	goto u
v:
	aX = m.G0
	V = aX - 16
	m.G0 = V
	aY = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	aZ = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	g = aY
	t = base.B2i32(aZ == 0)
	u = V
	goto w
x:
	W = a0
	goto y
z:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(s == X) != 0 {
		goto N
	}
	D = g
O:
	a4 = m.G1
	if a4 == 0 {
		ad = D
		goto L
	}
	v = D
	goto A
N:
	m.StepsLeft = b - 1
	a2 = Fn4432(m, g, 8199, 24)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		G = g
		H = t
		I = r
		J = 0
		goto b
	}
	D = a2
	goto O
B:
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	w = Y
	goto C
D:
	m.StepsLeft = b - 1
	a7 = Fn4431(m, w, v, 7, 24)
	a = m.M
	b = m.StepsLeft
	Z = 1
	a8 = m.G1
	if a8 == Z {
		G = v
		H = w
		I = r
		J = Z
		goto b
	}
	h = a7
	goto E
F:
	aa = h + 20
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = h + 12
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	E = aa
	F = ab
	goto G
H:
	m.StepsLeft = b - 1
	bb = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		G = h
		H = E
		I = F
		J = 2
		goto b
	}
	ac = bb
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	goto K
M:
	m.G0 = u + 16
	ae = ad
	goto c
k:
	m.StepsLeft = b - 1
	bq = Fn1631(m, p)
	a = m.M
	b = m.StepsLeft
	af = 1
	br = m.G1
	if br == af {
		j = q
		k = c
		l = af
		goto a
	}
	K = bq
	goto l
m:
	ag = B
	goto n
o:
	x = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
	y = x
R:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
T:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	Q = y
V:
	b4 = m.G1
	if base.B2i32(b4 == 0)&base.B2i32(Q != 2) != 0 {
		x = Q
		goto P
	}
	goto p
Q:
	m.StepsLeft = b - 1
	bv = Fn3046(m, c, x)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = x
		k = c
		l = 2
		goto a
	}
	y = bv
	goto R
S:
	L = 0
	by = m.G1
	if by == 2 {
		goto W
	}
	ai = L
	aj = L
X:
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	ak = L
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	O = ai
	P = aj
ab:
	bO = m.G1
	am = 0
	if base.B2i32(bO == am)|base.B2i32(ak == am) != 0 {
		goto ac
	}
ad:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
d:
	b0 = m.G1
	if b0 == 1 {
		j = y
		k = c
		l = 3
		goto a
	}
	goto T
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bE
	aj = bD
	goto X
af:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = P
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	goto d
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ak = bL
	goto Z
aa:
	bN = m.G0
	N = bN - 16
	m.G0 = N
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al
	O = al
	P = N
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8056(m, O)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto af
	}
	goto ad
ae:
	m.G0 = P + 16
	goto d
U:
	m.StepsLeft = b - 1
	b2 = Fn1631(m, p)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		j = y
		k = c
		l = 4
		goto a
	}
	Q = b2
	goto V
q:
	m.StepsLeft = b
	return c
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, U, V, W, X, Y, d, Z, aa, ab, ac, ad, ae, af, e, l int32
	var n, o, p, q, x, ag, ah, ai, aj, ak, al, am, G, an, ao, H int32
	var ap, k, I, J, aq, K, y, ar, as, at, au, av, f, aw, ax, ay int32
	var az, aA, aB, aC, b, r, s, t, u, z, L, aD, aE, aF, aG, aH int32
	var aI, aJ, N, aK, aL, O, aM, v, P, Q, aN, R, aO, aP, A, aQ int32
	var w, aR, aS, g, B, C, aT, aU, aV, aW, S, aX, aY, aZ, a0, a1 int32
	var a2, a3, h, a4, a5, a6, T, a7, D, a8, E, a9, ba, i, bb, bc int32
	var bd, be, bf, bg, bh, bi, j, bj, bk, bl int32
	F = 0
	U = m.G1
	if U == 2 {
		goto b
	}
	e = l0
	l = l1
	n = l2
	o = l3
	p = l4
	q = l5
	x = F
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	G = F
e:
	an = m.G1
	ao = m.G1
	if ao != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+112))
	k = H
	I = base.B2i32(H < ap)
g:
	if I != 0 {
		goto h
	}
	J = 1
i:
	if J != 0 {
		goto j
	}
	E = e
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 28
	Y = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	e = Z
	l = aa
	n = ab
	o = ac
	p = ad
	q = ae
	x = af
	goto c
m:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	m.StepsLeft = c
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	G = am
	goto e
f:
	k = x
	I = x
	goto g
h:
	J = an
	goto i
j:
	aq = m.G1
	K = 0
	if base.B2i32(aq == K)|base.B2i32(G == K) != 0 {
		goto n
	}
	D = e
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	E = D
	goto k
n:
	y = 0
	ar = m.G1
	if ar == 2 {
		goto q
	}
	b = e
	r = l
	s = n
	t = o
	u = p
	z = q
	L = y
r:
	aD = m.G1
	if aD == 2 {
		goto s
	}
	N = y
t:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = O
	P = base.B2i32(O < aM)
v:
	if P != 0 {
		goto w
	}
	Q = 1
x:
	if Q != 0 {
		goto y
	}
	w = v
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
B:
	C = w
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a7 = m.G1
	if a7 == 1 {
		goto m
	}
	D = T
	goto o
q:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = aw
	r = ax
	s = ay
	t = az
	u = aA
	z = aB
	L = aC
	goto r
E:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 28
	T = 0
	goto a
s:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto t
u:
	v = L
	P = y
	goto v
w:
	Q = aK
	goto x
y:
	aN = m.G1
	R = 0
	if base.B2i32(aN == R)|base.B2i32(N == R) != 0 {
		goto F
	}
	A = v
G:
	aQ = m.G1
	if aQ == 0 {
		C = A
		goto C
	}
	w = A
	goto z
F:
	m.StepsLeft = c - 1
	aO = Fn1851(m, b, r, s, t, u)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto E
	}
	A = aO
	goto G
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = aS + w*20
	B = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(B)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(B)
	goto B
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+83)))
	if aV == 0 {
		goto H
	}
I:
	T = C
	goto a
H:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = aW + C*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = z
	aX = 253
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(aX)
	goto I
p:
	m.StepsLeft = c
	return D
l:
	*(*int32)(unsafe.Add(a, uint32(E)+108)) = k + 1
	ba = *(*int32)(unsafe.Add(a, uint32(E)+104))
	i = ba + k*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bb)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(l)
	bc = 253
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(bc)
	m.StepsLeft = c
	return k
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var A, R, S, T, U, V, c, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var f, o, p, q, r, s, t, g, B, af, h, ag, ah, ai, aj, ak int32
	var al, am, u, an, C, i, ao, ap, j, aq, ar, as, v, at, au, av int32
	var aw, ax, D, ay, az, b, k, aA, aB, aC, aD, aE, aF, aG, E, aH int32
	var aI, l, F, aJ, aK, G, n, aL, H, aM, w, x, y, aN, I, aO int32
	var aP, J, aQ, aR, aS, aT, aU, aV, aW, aX, K, aY, aZ, a0, z, L int32
	var a1, N, O, a2, P, Q, a3, a4, a5, a6, a7, a8, d, a9, ba, bb int32
	A = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	f = l0
	o = l1
	p = l2
	q = l3
	r = l4
	s = l5
	t = l6
	g = l7
	B = A
e:
	af = m.G1
	if af != 0 {
		goto f
	}
	h = 0
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	u = A
i:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(u == C) != 0 {
		goto j
	}
	j = g
k:
	aq = m.G1
	if aq|j == 0 {
		goto l
	}
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(u == 1) != 0 {
		goto n
	}
	N = h
o:
	O = N
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 36
	V = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = W
	o = ae
	p = X
	q = Y
	r = Z
	s = aa
	t = ab
	g = ac
	B = ad
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 36
	m.StepsLeft = e
	return 0
f:
	h = B
	goto g
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	u = am
	goto i
j:
	i = 0
	m.StepsLeft = e - 1
	ao = Fn1887(m, f, o, p, q, r, s, t, g, i, i, i)
	a = m.M
	e = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		P = g
		Q = i
		goto b
	}
	j = ao
	goto k
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if ar == 0 {
		O = h
		goto p
	}
	goto m
n:
	v = 0
	at = m.G1
	if at == 2 {
		goto r
	}
	b = f
	k = j
s:
	aA = m.G1
	if aA == 2 {
		goto t
	}
	E = v
u:
	aH = m.G1
	if aH == 0 {
		goto v
	}
	l = v
	F = v
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	y = k
y:
	aN = m.G1
	I = 0
	if base.B2i32(aN == I)|base.B2i32(E == I) != 0 {
		goto z
	}
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	J = y
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = 1
	a1 = m.G1
	if a1 == L {
		P = j
		Q = L
		goto b
	}
	N = z
	goto o
r:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = ay
	k = az
	goto s
E:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	z = 0
	goto a
t:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	E = aG
	goto u
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	l = aI
	F = base.B2i32(k == 3082)
	goto w
x:
	if F|l&255 == 0 {
		J = k
		goto C
	}
	aK = base.B2i32(l&255 == 0)
	if l&255 == 0 {
		x = aK
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if G != 0 {
		x = G
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(n)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+328))
	H = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = H
	if H == n {
		goto F
	}
	w = n
G:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(w)
	x = w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	y = x
	goto y
F:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	w = aM
	goto G
z:
	m.StepsLeft = e - 1
	Fn1725(m, b, 7)
	a = m.M
	e = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto E
	}
	goto A
B:
	z = 7
	goto a
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = J & aR
	goto a
q:
	m.StepsLeft = e
	return O
}
func Fn1973(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, E, F, G, H, i, I, J, K, j, p, q, L, N, O int32
	var P, Q, R, S, k, T, r, s, l, U, t, c, u, v, V, W int32
	var X, e, d, Y, Z, f, aa, w, ab, ac, n, ad, ae, af, ag, ah int32
	var x, y, z, ai, aj, g, ak, A, al, am, an, B, C, ao, ap, aq int32
	var ar, as, at, o, au, av, aw int32
	_, _ = ae, ag
	h = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	j = l0
	p = h
	q = h
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	k = h
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	s = j
	l = q
g:
	U = m.G1
	if l != 0 {
		goto h
	}
	t = 1
i:
	if t != 0 {
		goto j
	}
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = I
	p = K
	q = J
	goto c
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	k = S
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = r
	l = base.B2i32(r == 0)
	goto g
h:
	t = U
	goto i
j:
	c = s
	u = p
	v = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = m.G1
	if V == 0 {
		goto n
	}
	e = u
	d = v
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	f = e
q:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(k == w) != 0 {
		goto r
	}
	n = f
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	y = n
u:
	z = y
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	g = z
x:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	am = m.G1
	if am == 0 {
		goto A
	}
B:
	goto k
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, _consts[28]))
	e = base.B2i32(X == 0)
	d = W
	goto o
p:
	if e != 0 {
		z = e
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, _consts[29]))
	f = Z
	goto q
r:
	m.StepsLeft = b - 1
	ab = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		B = f
		C = 0
		goto a
	}
	n = ab
	goto s
t:
	ae = 18705640
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = af - n
	ag = 18705676
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	x = ah - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = x
	y = x
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	g = aj
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = 1
	al = m.G1
	if al == A {
		B = g
		C = A
		goto a
	}
	goto z
A:
	if d != 0 {
		c = d
		u = g
		v = d
		goto m
	}
	goto B
l:
	m.StepsLeft = b
	return 0
}
func Fn1990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, E, b, c, w, x, y, z, A, d, F, G, H, B, C, D int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	f = e & 255
	if 0 <= e {
		b = f
		c = l1
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = l1 + 1
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = l1 + 2
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				l = k&127 | j<<7
				if 0 <= k {
					b = l
					c = l1 + 3
				} else {
					n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					o = n&127 | l<<7
					if 0 <= n {
						b = o
						c = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						q = p&127 | o<<7
						if 0 <= p {
							b = q
							c = l1 + 5
						} else {
							r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							s = r&127 | q<<7
							if 0 <= r {
								b = s
								c = l1 + 6
							} else {
								t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								u = 7
								v = t&127 | s<<(uint(u)%32)
								if 0 <= t {
									b = v
									c = l1 + u
								} else {
									E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									b = E&127 | v<<7
									c = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	w = c + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(x) {
		y = 4
		z = b - l1 + w
		if uint32(z) <= uint32(y) {
			A = y
		} else {
			A = z
		}
		D = A
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		G = *(*int32)(unsafe.Add(a, uint32(F)+40))
		H = base.I32_rem_u_s(b-d, G-4)
		B = d + H
		if uint32(x) < uint32(B) {
			C = d
		} else {
			C = B
		}
		D = w - l1 + C + 4
	}
	return D & 65535
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, x, n, o, e, y, z, A, p, q, r, b, B, s int32
	var C, t, D, u, E, F, G, H, f, g, d, I, h, J, i, j int32
	var v int32
	var w int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l3 - 13 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	p = l1 + 8
	if uint32(c) <= uint32(p) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = r + l1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if B != 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if C != 0 {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if D != 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if E != 0 {
		i = 0
		j = 0
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	f = F<<16 | G<<24 | H<<8
	g = p + r
	d = 9
c:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = f | I
	w = base.I64_extend_i32_u(d) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(l1))
	if uint64(w) <= uint64(base.I64_extend_i32_u(c)) {
		i = d
		j = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(c-J)) < uint64(w) {
		goto a
	}
	i = d
	j = h
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	return i
a:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	return v
e:
	n = l1 + 4
	if uint32(c) <= uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	f = y<<16 | z<<24 | A<<8
	g = n + o
	d = 5
	goto c
d:
	k = l1 + 2
	if uint32(c) <= uint32(k) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l+1))))
	f = x << 8
	g = l + k
	d = 3
	goto c
f:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	return q
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	return s
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	return t
i:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	return u
}
func Fn2612(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, u, ah, ai, aj, f, E, F, ak, al, am int32
	var an, ao, ap, aq, i, ar, G, as, j, k, at, H, au, I, l, av int32
	var aw, ax, ay, az, n, aA, aB, aC, aD, o, e, J, K, aE, aF, aG int32
	var aH, aI, aJ, aK, v, aL, aM, p, b, aN, aO, q, aP, L, aQ, N int32
	var aR, aS, aT, aU, aV, O, w, aW, aX, g, aY, P, aZ, a0, Q, a1 int32
	var R, a2, a3, S, a4, T, U, x, a5, a6, a7, a8, V, W, X, a9 int32
	var ba, bb, bc, bd, be, r, bf, bg, bh, s, bi, y, bj, z, bk, bl int32
	var Y, d, bm, h, bn, bo, bp, Z, aa, bq, ab, br, bs, bt, bu, bv int32
	var bw, bx, A, B, C, by, bz, bA, bB, bC, bD, D, bE, bF, bG int32
	t = 0
	ac = m.G1
	if ac == 2 {
		goto g
	}
	f = l0
	E = t
	F = t
h:
	ak = m.G1
	if ak == 2 {
		goto i
	}
	i = t
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	j = E
	k = F
l:
	at = m.G1
	if k != 0 {
		goto m
	}
	H = 1
n:
	if H != 0 {
		goto o
	}
	z = j
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	Y = z
r:
	d = Y
s:
	bm = m.G1
	if bm != 0 {
		goto t
	}
	h = base.B2i32(d == 0)
u:
	bn = m.G1
	bo = m.G1
	if bo != 0 {
		goto v
	}
	if h != 0 {
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	Z = base.B2i32(bp == 0)
w:
	if Z != 0 {
		goto x
	}
	aa = 1
y:
	if aa != 0 {
		goto z
	}
A:
	bu = m.G1
	if bu == 0 {
		goto B
	}
d:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
a:
	m.StepsLeft = c
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = ah
	E = aj
	F = ai
	goto h
c:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	m.StepsLeft = c
	return
i:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = aq
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	j = G
	k = base.B2i32(as < 0)
	goto l
m:
	H = at
	goto n
o:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(i == I) != 0 {
		goto D
	}
	y = j
E:
	bj = m.G1
	if bj == 0 {
		d = y
		goto s
	}
	z = y
	goto p
D:
	l = 0
	av = m.G1
	if av == 2 {
		goto F
	}
	o = f
	e = l
	J = l
	K = l
G:
	aE = m.G1
	if aE == 2 {
		goto H
	}
	v = l
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
	p = J
	b = K
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	q = o
M:
	aP = m.G1
	if q != 0 {
		goto N
	}
	L = 1
O:
	if L != 0 {
		goto P
	}
Q:
	aT = m.G1
	if aT == 0 {
		goto R
	}
e:
	aV = m.G1
	if aV == 0 {
		goto S
	}
	w = q
T:
	aW = m.G1
	if aW == 0 {
		goto U
	}
	g = p
V:
	aY = m.G1
	if g != 0 {
		goto W
	}
	P = 1
X:
	if P != 0 {
		goto Y
	}
	S = g
Z:
	a4 = m.G1
	if a4 == 0 {
		goto aa
	}
	U = S
ab:
	x = U
ac:
	a5 = m.G1
	if a5 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G1
	if bi == 1 {
		A = j
		B = k
		C = 0
		goto c
	}
	y = s
	goto E
F:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aA
	e = aB
	J = aD
	K = aC
	goto G
f:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = X
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	s = 0
	goto b
H:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto I
J:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(0 < e)
	b = aM
	goto K
L:
	if p != 0 {
		w = o
		goto T
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	q = base.B2i32(aO&144 == 0)
	goto M
N:
	L = aP
	goto O
P:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(v == N) != 0 {
		goto ae
	}
af:
	aS = m.G1
	if aS == 0 {
		goto e
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1723(m, b)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		V = q
		W = p
		X = 0
		goto f
	}
	goto af
R:
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aU)
	goto e
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	s = O
	goto b
U:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(e <= aX)
	goto V
W:
	P = aY
	goto X
Y:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
	R = g
ah:
	a2 = m.G1
	if a2 == 0 {
		goto ai
	}
	S = R
	goto Z
ag:
	m.StepsLeft = c - 1
	a0 = Fn1719(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	Q = 1
	a1 = m.G1
	if a1 == Q {
		V = w
		W = g
		X = Q
		goto f
	}
	R = a0
	goto ah
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a3
	goto ac
aa:
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = T
	goto ab
ad:
	a6 = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	if x == 0 {
		goto aj
	}
	if e != 0 {
		goto ak
	}
al:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = a8
	goto b
aj:
	s = 0
	goto b
ak:
	base.MemoryFill(m, x, int32(0), e)
	goto al
q:
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Y = bl
	goto r
t:
	h = k
	goto u
v:
	Z = h
	goto w
x:
	aa = bn
	goto y
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 1) != 0 {
		goto am
	}
an:
	bs = m.G1
	if bs == 0 {
		goto ao
	}
ap:
	goto A
am:
	m.StepsLeft = c - 1
	Fn1801(m, f, d)
	a = m.M
	c = m.StepsLeft
	ab = 1
	br = m.G1
	if br == ab {
		A = d
		B = h
		C = ab
		goto c
	}
	goto an
ao:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bt&144 != 0 {
		goto d
	}
	goto ap
B:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bv == 0 {
		goto a
	}
	goto d
C:
	m.StepsLeft = c - 1
	Fn1782(m, d)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		A = d
		B = h
		C = 2
		goto c
	}
	goto a
	goto a
}
func Fn2702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, h, S, n, T, aN int32
	var aO, aP, aQ, aR, aS, aT, o, aU, U, aV, p, q, aW, V, aX, W int32
	var B, aY, aZ, a0, a1, a2, r, a3, a4, a5, a6, s, e, X, Y, a7 int32
	var a8, a9, ba, bb, bc, bd, C, be, bf, t, c, bg, bh, u, bi, Z int32
	var bj, aa, bk, bl, bm, bn, bo, ab, D, bp, bq, i, br, ac, bs, bt int32
	var ad, bu, ae, bv, bw, af, bx, ag, ah, E, by, bz, bA, bB, ai, aj int32
	var ak, bC, bD, bE, bF, bG, bH, v, bI, bJ, bK, w, bL, F, bM, G int32
	var bN, bO, al, f, bP, x, bQ, bR, bS, y, bT, bU, am, bV, z, bW int32
	var bX, an, bY, bZ, b0, b1, b2, ao, b3, b4, g, H, b5, b6, b7, b8 int32
	var b9, ca, cb, I, cc, cd, ap, ce, j, aq, ar, cf, as, cg, ch, ci int32
	var cj, ck, J, cl, at, cm, d, K, cn, co, cp, cq, au, cr, av, L int32
	var cs, aw, ct, cu, ax, ay, k, cv, az, aA, aB, aC, cw, cx, cy, cz int32
	var cA, cB, aD, cC, cD, cE, cF, N, O, P, Q, cG, cH, cI, cJ, cK int32
	var cL, A, cM, cN, cO int32
	R = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	h = l0
	S = l1
	n = l2
	T = R
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	o = R
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	p = S
	q = T
m:
	aW = m.G1
	if q != 0 {
		goto n
	}
	V = 1
o:
	if V != 0 {
		goto p
	}
	G = p
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	al = G
s:
	f = al
t:
	bP = m.G1
	if bP != 0 {
		goto u
	}
	x = base.B2i32(f == 0)
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	y = n
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	z = y
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h = aJ
	S = aM
	n = aK
	T = aL
	goto i
d:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = Q
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = P
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	m.StepsLeft = b
	return
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	o = aT
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(U)+16)))
	p = U
	q = base.B2i32(aV < 0)
	goto m
n:
	V = aW
	goto o
p:
	aX = m.G1
	W = 0
	if base.B2i32(aX == W)|base.B2i32(o == W) != 0 {
		goto D
	}
	F = p
E:
	bM = m.G1
	if bM == 0 {
		f = F
		goto t
	}
	G = F
	goto q
D:
	B = 0
	aY = m.G1
	if aY == 2 {
		goto F
	}
	s = h
	e = 16
	X = B
	Y = B
G:
	a7 = m.G1
	if a7 == 2 {
		goto H
	}
	C = B
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	t = X
	c = Y
K:
	bg = m.G1
	if bg == 0 {
		goto L
	}
	u = s
M:
	bi = m.G1
	if u != 0 {
		goto N
	}
	Z = 1
O:
	if Z != 0 {
		goto P
	}
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
e:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	D = u
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	i = t
V:
	br = m.G1
	if i != 0 {
		goto W
	}
	ac = 1
X:
	if ac != 0 {
		goto Y
	}
	af = i
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
	ah = af
ab:
	E = ah
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		N = p
		O = n
		P = q
		Q = 0
		goto d
	}
	F = w
	goto E
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a3
	e = a4
	X = a6
	Y = a5
	goto G
f:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ak
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aj
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	w = 0
	goto c
H:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	C = bd
	goto I
J:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(0 < e)
	c = bf
	goto K
L:
	if t != 0 {
		D = s
		goto T
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	u = base.B2i32(bh&144 == 0)
	goto M
N:
	Z = bi
	goto O
P:
	bj = m.G1
	aa = 0
	if base.B2i32(bj == aa)|base.B2i32(C == aa) != 0 {
		goto ae
	}
af:
	bl = m.G1
	if bl == 0 {
		goto e
	}
	goto Q
ae:
	m.StepsLeft = b - 1
	Fn1723(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		ai = u
		aj = t
		ak = 0
		goto f
	}
	goto af
R:
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bn)
	goto e
S:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	w = ab
	goto c
U:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = base.B2i32(e <= bq)
	goto V
W:
	ac = br
	goto X
Y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(C == 1) != 0 {
		goto ag
	}
	ae = i
ah:
	bv = m.G1
	if bv == 0 {
		goto ai
	}
	af = ae
	goto Z
ag:
	m.StepsLeft = b - 1
	bt = Fn1719(m, c, e, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bu = m.G1
	if bu == ad {
		ai = D
		aj = i
		ak = ad
		goto f
	}
	ae = bt
	goto ah
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = bw
	goto ac
aa:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = ag
	goto ab
ad:
	bz = 32768
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if E == 0 {
		goto aj
	}
	if e != 0 {
		goto ak
	}
al:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = bB
	goto c
aj:
	w = 0
	goto c
ak:
	base.MemoryFill(m, E, int32(0), e)
	goto al
r:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	al = bO
	goto s
u:
	x = q
	goto v
w:
	if x != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	y = bS
	goto x
y:
	m.StepsLeft = b - 1
	bU = Fn1790(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bV = m.G1
	if bV == am {
		N = f
		O = y
		P = x
		Q = am
		goto d
	}
	z = bU
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	if z != 0 {
		goto b
	}
	goto B
C:
	an = 0
	bY = m.G1
	if bY == 2 {
		goto am
	}
	g = h
	H = an
an:
	b5 = m.G1
	if b5 == 2 {
		goto ao
	}
	I = an
ap:
	cc = m.G1
	cd = m.G1
	if cd != 0 {
		goto aq
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	j = ap
	aq = base.B2i32(ce&144 == 0)
ar:
	if aq != 0 {
		goto as
	}
	ar = 1
at:
	if ar != 0 {
		goto au
	}
av:
	cj = m.G1
	if cj == 0 {
		goto aw
	}
ax:
	J = j
ay:
	cl = m.G1
	if cl == 0 {
		goto az
	}
	d = g
	K = J
aA:
	cn = m.G1
	if cn == 0 {
		goto aB
	}
	L = K
aC:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(I == 1) != 0 {
		goto aD
	}
aE:
	cu = m.G1
	if cu == 0 {
		goto aF
	}
a:
	cF = m.G1
	if cF == 1 {
		N = f
		O = z
		P = x
		Q = 2
		goto d
	}
	goto b
am:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	g = b3
	H = b4
	goto an
g:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aC
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	goto a
ao:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	I = cb
	goto ap
aq:
	j = H
	aq = H
	goto ar
as:
	ar = cc
	goto at
au:
	cf = m.G1
	as = 0
	if base.B2i32(cf == as)|base.B2i32(I == as) != 0 {
		goto aG
	}
aH:
	ch = m.G1
	if ch == 0 {
		goto aI
	}
	goto av
aG:
	m.StepsLeft = b - 1
	Fn1723(m, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aA = g
		aB = j
		aC = 0
		goto g
	}
	goto aH
aI:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	J = ci
	goto ay
aw:
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ck)
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 7
	at = *(*int32)(unsafe.Add(a, uint32(J)+20))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(at)+83)))
	d = at
	K = cm
	goto aA
aB:
	if K != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if co != 0 {
		goto a
	}
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cq {
		goto aJ
	}
aK:
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(au)
	cr = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = cr + 1
	av = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if av == au {
		goto a
	}
	L = av
	goto aC
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aK
aD:
	m.StepsLeft = b - 1
	Fn1718(m, L, 16779097, 0)
	a = m.M
	b = m.StepsLeft
	aw = 1
	ct = m.G1
	if ct == aw {
		aA = d
		aB = L
		aC = aw
		goto g
	}
	goto aE
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 7
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+164))
	if ay == 0 {
		goto a
	}
	k = ay
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 7
	cv = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = cv + 1
	az = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if az != 0 {
		k = az
		goto aL
	}
	goto a
	goto a
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, x, y, z, A, B, b, C, D, E, F, G, H, I, J, K int32
	var f, h, i, j, k, l, n, o, t, L, N, O, P, Q, R, S int32
	var u, T, U, e, V, W, g, p, q, r, X, v, Y, Z, w, aa int32
	var ab, ac, ad, ae, af, ag, c, ah, ai, aj int32
	s = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	f = l0
	h = l1
	i = l2
	j = l3
	k = l4
	l = l5
	n = l6
	o = l7
	t = s
b:
	L = m.G1
	if L == 2 {
		goto c
	}
	u = s
d:
	T = m.G1
	if T == 0 {
		goto e
	}
	g = f
	p = h
	q = o
	r = t
f:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(u == v) != 0 {
		goto g
	}
	w = g
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 36
	B = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = C
	h = D
	i = E
	j = F
	k = G
	l = H
	n = I
	o = J
	t = K
	goto b
j:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 36
	m.StepsLeft = d
	return 0
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	u = S
	goto d
e:
	U = m.G0
	e = U - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 20
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = W
	p = V
	q = e + 4
	r = e
	goto f
g:
	m.StepsLeft = d - 1
	Y = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, p, q, i, j, k, l, n, 1301)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	w = Y
	goto h
i:
	m.G0 = r + 16
	m.StepsLeft = d
	return w
}
func Fn3011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, H, i, j, k, c, l, n, o, p, q, r, s, b, d, t int32
	var u, v, w, x, y, z, A, B, h, C, I, D, E, F, G, e int32
	g = 1
	H = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	i = H - 97
	j = (i<<7 | int32(uint32(i&254)>>(uint(g)%32))) & 255
	if 10 < uint32(j) {
		goto c
	}
	if int32(1)<<(uint(j)%32)&1173 == 0 {
		goto c
	}
	b = 0
	d = 0
a:
	t = b + 1
	if uint32(l1) <= uint32(t) {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(f, uint32(l0+t))))
	v = u - 97
	w = 1
	x = (v<<7 | int32(uint32(v&254)>>(uint(w)%32))) & 255
	if w<<(uint(x)%32)&1173 != 0 {
		goto g
	}
	y = 0
h:
	if y == 0 {
		goto i
	}
e:
	A = b + 2
	if A == l1 {
		goto d
	}
	B = 1
	h = l0 + A
	C = l1 - b - 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	D = I - 97
	E = (D<<7 | int32(uint32(D&254)>>1)) & 255
	if 10 < uint32(E) {
		e = B
		goto b
	}
	if int32(1)<<(uint(E)%32)&1173 == 0 {
		e = B
		goto b
	}
	F = 1
	G = C - F
	if G != 0 {
		h = h + F
		C = G
		goto j
	}
d:
	e = 0
b:
	m.StepsLeft = a
	return e
c:
	k = 1
	if l1 == k {
		b = g
		d = k
		goto a
	}
	c = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(l0+c))))
	n = l - 97
	o = 1
	p = (n<<7 | int32(uint32(n&254)>>(uint(o)%32))) & 255
	if o<<(uint(p)%32)&1173 != 0 {
		goto l
	}
	q = 0
m:
	if q != 0 {
		goto f
	}
	if l == 121 {
		goto f
	}
	r = 1
	s = c + r
	if l1 != s {
		c = s
		goto k
	}
	b = l1
	d = r
	goto a
f:
	b = c
	d = 0
	goto a
l:
	q = base.B2i32(uint32(p) <= 10)
	goto m
g:
	y = base.B2i32(uint32(x) <= 10)
	goto h
i:
	z = 1
	if d^z|base.B2i32(u != 121) != 0 {
		e = z
		goto b
	}
	goto e
	goto e
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, z, A, B, C, D, d, E, F, G, H, I, b, i, e, n int32
	var o, J, K, L, N, O, P, Q, j, R, p, q, r, S, s, k int32
	var g, T, t, U, V, l, W, u, X, Y, v, w, x, y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	b = l0
	i = l1
	e = l2
	n = h
	o = h
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	j = h
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	k = n
	g = o
g:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(j == t) != 0 {
		goto h
	}
	l = k
i:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
k:
	Y = m.G1
	if Y == 0 {
		goto l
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
	b = E
	i = F
	e = G
	n = I
	o = H
	goto c
a:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = y
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 20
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
	j = Q
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = 0
	r = base.B2i32(p&8192 == q)
	if r == q {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = S
n:
	k = r
	g = s
	goto g
m:
	s = int32(uint32(p)>>15) & 127
	goto n
h:
	m.StepsLeft = c - 1
	U = Fn3047(m, b, e)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		x = k
		y = 0
		goto a
	}
	l = U
	goto i
j:
	m.StepsLeft = c - 1
	Fn3036(m, b, g, e, i, l)
	a = m.M
	c = m.StepsLeft
	u = 1
	X = m.G1
	if X == u {
		x = l
		y = u
		goto a
	}
	goto k
l:
	v = e + g
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = v
		m.StepsLeft = c
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w&-4161537 | v<<15
	m.StepsLeft = c
	return b
}
func Fn3074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, y, z, A, B, h, C, D, E, d, l, n, F, G, H int32
	var I, J, K, L, i, N, o, O, p, P, f, e, Q, q, R, S int32
	var c, T, U, V, r, j, W, s, X, Y, t, u, v, w, Z, aa int32
	var ab, ac, ad, ae, k, af, ag, ah int32
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	d = l0
	l = g
	n = g
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	i = g
e:
	N = m.G1
	if N == 0 {
		goto f
	}
	f = l
	e = n
g:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(i == q) != 0 {
		goto h
	}
	c = f
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	j = d
k:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = C
	l = E
	n = D
	goto c
a:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 12
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	i = L
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o&8192 != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+12)))
	p = O
p:
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	f = P
	e = p
	goto g
o:
	p = int32(uint32(o)>>15) & 127
	goto p
h:
	m.StepsLeft = b - 1
	R = Fn3032(m, f, e)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		u = d
		v = f
		w = 0
		goto a
	}
	c = R
	goto i
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if U&32 != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+20)))
	r = V
r:
	j = r
	goto k
q:
	r = d + 12
	goto r
l:
	m.StepsLeft = b - 1
	Fn3036(m, c, 0, e, j, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	X = m.G1
	if X == s {
		u = j
		v = c
		w = s
		goto a
	}
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		m.StepsLeft = b
		return c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t&-4161537 | e<<15
	m.StepsLeft = b
	return c
}
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, z, A, B, C, D, d, E, F, G, H, I, e, i, b, n int32
	var o, J, K, L, N, O, P, Q, j, R, p, q, r, S, s, k int32
	var g, T, t, U, V, l, W, u, X, Y, v, w, x, y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	h = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	e = l0
	i = l1
	b = l2
	n = h
	o = h
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	j = h
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	k = n
	g = o
g:
	T = m.G1
	t = 0
	if base.B2i32(T == t)|base.B2i32(j == t) != 0 {
		goto h
	}
	l = k
i:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
k:
	Y = m.G1
	if Y == 0 {
		goto l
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
	e = E
	i = F
	b = G
	n = I
	o = H
	goto c
a:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = y
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 20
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
	j = Q
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = 0
	r = base.B2i32(p&8192 == q)
	if r == q {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = S
n:
	k = r
	g = s
	goto g
m:
	s = int32(uint32(p)>>15) & 127
	goto n
h:
	m.StepsLeft = c - 1
	U = Fn3047(m, b, e)
	a = m.M
	c = m.StepsLeft
	V = m.G1
	if V == 1 {
		x = k
		y = 0
		goto a
	}
	l = U
	goto i
j:
	m.StepsLeft = c - 1
	Fn3036(m, b, g, e, i, l)
	a = m.M
	c = m.StepsLeft
	u = 1
	X = m.G1
	if X == u {
		x = l
		y = u
		goto a
	}
	goto k
l:
	v = e + g
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = v
		m.StepsLeft = c
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w&-4161537 | v<<15
	m.StepsLeft = c
	return b
}
func Fn3162(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, O, P, Q, R, S, p, T, U, V, g, w, x, W, X, Y int32
	var Z, aa, ab, ac, e, ad, ae, q, y, af, r, z, ag, ah, f, c int32
	var ai, A, aj, B, s, ak, al, am, an, ao, C, ap, aq, h, t, ar int32
	var as, at, au, av, aw, ax, ay, D, E, az, aA, F, aB, aC, aD, aE int32
	var aF, aG, aH, G, aI, aJ, aK, H, aL, u, aM, d, aN, I, aO, J int32
	var aP, i, aQ, K, aR, aS, j, aT, aU, aV, aW, L, N, aX, k, l int32
	var n, aY, aZ, a0, a1, a2, a3, v, a4, a5, a6 int32
	o = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	g = l0
	w = o
	x = o
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	e = o
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	f = w
	c = x
h:
	ai = m.G1
	if f != 0 {
		goto i
	}
	A = 1
j:
	if A != 0 {
		goto k
	}
	d = g
l:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	i = f
n:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 2) != 0 {
		goto o
	}
	j = d
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 3) != 0 {
		goto s
	}
	L = j
t:
	N = L
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	U = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = T
	w = V
	x = U
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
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
	e = ac
	goto f
g:
	ae = m.G0
	q = 16
	y = ae - q
	m.G0 = y
	af = m.G0
	r = af - q
	m.G0 = r
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ah = Fn8557(m, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + q
	f = base.B2i32(base.B2i32(ah != 0) == 0)
	c = y
	goto h
i:
	A = ai
	goto j
k:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(e == B) != 0 {
		goto w
	}
	u = g
x:
	aM = m.G1
	if aM == 0 {
		N = u
		goto u
	}
	d = u
	goto l
w:
	s = 0
	ak = m.G1
	if ak == 2 {
		goto y
	}
	h = s
	t = s
z:
	ar = m.G1
	as = m.G1
	if as == 2 {
		goto A
	}
	D = s
B:
	if base.B2i32(ar == 0)|base.B2i32(D == 0) != 0 {
		goto C
	}
	F = h
D:
	aB = m.G1
	if aB == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G1
	if aL == 1 {
		k = g
		l = f
		n = 0
		goto a
	}
	u = H
	goto x
y:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 8
	ao = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = ap
	t = aq
	goto z
F:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 8
	H = 0
	goto b
A:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto B
C:
	E = 0
	m.StepsLeft = b - 1
	az = Fn8666(m, h, t, E)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		goto F
	}
	F = az
	goto D
E:
	H = F
	goto b
m:
	I = 0
	m.StepsLeft = b - 1
	aO = Fn3161(m, I, I, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aP = m.G1
	if aP == J {
		k = d
		l = f
		n = J
		goto a
	}
	i = aO
	goto n
o:
	K = 0
	m.StepsLeft = b - 1
	aR = Fn3160(m, K, K, d)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		k = d
		l = i
		n = 2
		goto a
	}
	j = aR
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto r
s:
	m.StepsLeft = b - 1
	aV = Fn3034(m, 2, c)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		k = j
		l = i
		n = 3
		goto a
	}
	L = aV
	goto t
v:
	m.G0 = c + 16
	m.StepsLeft = b
	return N
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aY, aZ, a0, a1, a2, r, a3, a4, a5, a6, a7, c, D, E, aq int32
	var O, a8, a9, ba, bb, bc, bd, be, g, bf, bg, f, bh, ar, P, bi int32
	var bj, bk, bl, bm, Q, bn, bo, bp, s, as, at, bq, br, bs, bt, bu int32
	var bv, bw, au, bx, by, bz, R, S, bA, av, aw, bB, bC, ax, bD, bE int32
	var bF, bG, bH, bI, bJ, T, bK, bL, bM, ay, bN, h, bO, az, U, bP int32
	var bQ, bR, bS, bT, i, bU, bV, bW, bX, bY, bZ, j, F, k, t, G int32
	var aA, b0, b1, b2, b3, b4, b5, b6, H, b7, b8, aB, aC, d, V, b9 int32
	var aD, ca, u, cb, aE, aF, cc, cd, W, ce, X, cf, aG, cg, aH, ch int32
	var ci, Y, cj, ck, cl, Z, aa, ab, cm, cn, co, cp, cq, cr, l, cs int32
	var ct, cu, aI, cv, cw, cx, cy, I, cz, ac, cA, cB, cC, cD, cE, ad int32
	var cF, cG, cH, v, aJ, aK, cI, cJ, cK, cL, cM, cN, cO, aL, cP, cQ int32
	var cR, ae, af, cS, aM, aN, cT, cU, aO, cV, cW, cX, cY, cZ, c0, c1 int32
	var ag, c2, c3, c4, aP, c5, ah, c6, ai, c7, c8, c9, da, db, n, dc int32
	var dd, de, df, dg, dh, o, J, p, w, K, aQ, di, dj, dk, dl, dm int32
	var dn, do, L, dp, dq, aR, aS, e, aj, dr, aT, ds, x, dt, aU, aV int32
	var du, dv, ak, dw, al, dx, aW, dy, aX, dz, dA, am, dB, dC, dD, an int32
	var ao, ap, dE, dF, dG, dH, dI, dJ, q, dK, dL, dM, dN, y, z, A int32
	var B, dO, dP, dQ, dR, dS, dT, C, dU, dV, dW int32
	N = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	c = l0
	D = l1
	E = l2
	aq = N
	O = N
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	g = N
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	f = aq
m:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(g == ar) != 0 {
		goto n
	}
	h = O
o:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	I = f
s:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(g == 3) != 0 {
		goto t
	}
	ah = c
u:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 4) != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = a3
	D = a7
	E = a4
	aq = a5
	O = a6
	goto i
a:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = B
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	g = be
	goto k
l:
	bg = *(*int32)(unsafe.Add(a, _consts[33]))
	f = bg
	goto m
n:
	P = 0
	bi = m.G1
	if bi == 2 {
		goto x
	}
	s = c
	as = P
	at = P
y:
	bq = m.G1
	if bq == 2 {
		goto z
	}
	au = P
A:
	bx = m.G1
	if bx == 0 {
		goto B
	}
	R = as
	S = at
C:
	bA = m.G1
	av = 0
	if base.B2i32(bA == av)|base.B2i32(au == av) != 0 {
		goto D
	}
	ax = s
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		y = c
		z = f
		A = O
		B = 0
		goto a
	}
	h = ay
	goto o
x:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	s = bn
	as = bp
	at = bo
	goto y
G:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aw
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = R
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ay = 0
	goto d
z:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	au = bw
	goto A
B:
	m.StepsLeft = b - 1
	by = Fn9825(m, s)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	R = by
	S = bz
	goto C
D:
	aw = 0
	m.StepsLeft = b - 1
	bB = Fn7907(m, s, R, S, aw)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto G
	}
	ax = bB
	goto E
F:
	ay = ax
	goto d
p:
	az = 2
	U = 0
	bP = m.G1
	if bP == az {
		goto H
	}
	j = f
	F = h
	k = D
	t = E
	G = az
	aA = U
I:
	b0 = m.G1
	if b0 == 2 {
		goto J
	}
	H = U
K:
	b7 = m.G1
	if b7 == 0 {
		goto L
	}
	d = aA
	V = U
M:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	aD = V
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
	u = k
Q:
	cb = m.G1
	aE = 0
	if base.B2i32(cb == aE)|base.B2i32(H == aE) != 0 {
		goto R
	}
S:
	cd = m.G1
	if cd == 0 {
		aG = u
		goto T
	}
	W = u
U:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(H == 1) != 0 {
		goto V
	}
W:
	aG = W
T:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	aH = aG
Y:
	ch = m.G1
	if ch == 0 {
		goto Z
	}
	Y = j
aa:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(H == 2) != 0 {
		goto ab
	}
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
e:
	aI = 1
	cv = m.G1
	if cv == aI {
		y = c
		z = f
		A = h
		B = aI
		goto a
	}
	goto q
H:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 24
	bT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = bU
	F = bV
	k = bW
	t = bX
	G = bY
	aA = bZ
	goto I
b:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ab
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	goto e
J:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	H = b6
	goto K
L:
	b8 = m.G0
	aB = 16
	aC = b8 - aB
	m.G0 = aC
	d = aC
	V = base.B2i32(uint32(t-aB) <= 4294967277)
	goto M
N:
	if V != 0 {
		aH = k
		goto Y
	}
	aD = base.B2i32(k == 401)
	goto O
P:
	if aD != 0 {
		W = k
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	u = d + 4
	goto Q
R:
	aF = 1
	m.StepsLeft = b - 1
	Fn8652(m, j, F, aF, u, G)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aF {
		Z = j
		aa = u
		ab = 0
		goto b
	}
	goto S
V:
	X = 1
	m.StepsLeft = b - 1
	Fn8652(m, j, F, 8, X, G)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == X {
		Z = j
		aa = W
		ab = X
		goto b
	}
	goto W
X:
	m.G0 = d + 16
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	ci = *(*int32)(unsafe.Add(a, _consts[22]))
	Y = ci
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3962(m, Y, 16945885, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		Z = Y
		aa = aH
		ab = 2
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	cx = Fn3402(m, f, 0, 10)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		y = c
		z = f
		A = h
		B = 2
		goto a
	}
	I = cx
	goto s
t:
	ac = 0
	cA = m.G1
	if cA == 2 {
		goto ae
	}
	v = c
	aJ = ac
	aK = ac
af:
	cI = m.G1
	if cI == 2 {
		goto ag
	}
	aL = ac
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	ae = aJ
	af = aK
aj:
	cS = m.G1
	aM = 0
	if base.B2i32(cS == aM)|base.B2i32(aL == aM) != 0 {
		goto ak
	}
	aO = v
al:
	cV = m.G1
	if cV == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c5 = m.G1
	if c5 == 1 {
		y = c
		z = I
		A = h
		B = 3
		goto a
	}
	ah = aP
	goto u
ae:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	v = cF
	aJ = cH
	aK = cG
	goto af
an:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aN
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	aP = 0
	goto f
ag:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aL = cO
	goto ah
ai:
	m.StepsLeft = b - 1
	cQ = Fn9825(m, v)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = cQ
	af = cR
	goto aj
ak:
	aN = 0
	m.StepsLeft = b - 1
	cT = Fn7907(m, v, ae, af, aN)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto an
	}
	aO = cT
	goto al
am:
	aP = aO
	goto f
v:
	ai = 0
	c7 = m.G1
	if c7 == 2 {
		goto ao
	}
	o = I
	J = ah
	p = D
	w = E
	K = 1
	aQ = ai
ap:
	di = m.G1
	if di == 2 {
		goto aq
	}
	L = ai
ar:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	e = aQ
	aj = ai
at:
	dr = m.G1
	if dr == 0 {
		goto au
	}
	aT = aj
av:
	ds = m.G1
	if ds == 0 {
		goto aw
	}
	x = p
ax:
	dt = m.G1
	aU = 0
	if base.B2i32(dt == aU)|base.B2i32(L == aU) != 0 {
		goto ay
	}
az:
	dv = m.G1
	if dv == 0 {
		aW = x
		goto aA
	}
	ak = x
aB:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(L == 1) != 0 {
		goto aC
	}
aD:
	aW = ak
aA:
	dy = m.G1
	if dy == 0 {
		goto aE
	}
	aX = aW
aF:
	dz = m.G1
	if dz == 0 {
		goto aG
	}
	am = o
aH:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(L == 2) != 0 {
		goto aI
	}
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
g:
	dN = m.G1
	if dN == 1 {
		y = ah
		z = I
		A = h
		B = 4
		goto a
	}
	goto w
ao:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	df = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = dc
	J = dd
	p = de
	w = df
	K = dg
	aQ = dh
	goto ap
c:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = ap
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	goto g
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	L = do
	goto ar
as:
	dq = m.G0
	aR = 16
	aS = dq - aR
	m.G0 = aS
	e = aS
	aj = base.B2i32(uint32(w-aR) <= 4294967277)
	goto at
au:
	if aj != 0 {
		aX = p
		goto aF
	}
	aT = base.B2i32(p == 401)
	goto av
aw:
	if aT != 0 {
		ak = p
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	x = e + 4
	goto ax
ay:
	aV = 1
	m.StepsLeft = b - 1
	Fn8652(m, o, J, aV, x, K)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == aV {
		an = o
		ao = x
		ap = 0
		goto c
	}
	goto az
aC:
	al = 1
	m.StepsLeft = b - 1
	Fn8652(m, o, J, 8, al, K)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == al {
		an = o
		ao = ak
		ap = al
		goto c
	}
	goto aD
aE:
	m.G0 = e + 16
	goto g
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	dA = *(*int32)(unsafe.Add(a, _consts[22]))
	am = dA
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3962(m, am, 16945885, e)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		an = am
		ao = aX
		ap = 2
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3575(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, G, H, I, J, p, K, L, N, g, q, x, O, P, Q int32
	var R, S, T, U, h, V, W, y, e, X, z, Y, Z, i, aa, f int32
	var ab, c, j, A, ac, ad, B, k, r, C, D, ae, d, af, l, ag int32
	var E, ah, ai, n, s, aj, ak, al, am, t, u, v, an, ao, ap, aq int32
	var ar, as, w, at, au, av int32
	o = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	g = l0
	q = o
	x = o
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	h = o
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	e = x
i:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(h == z) != 0 {
		goto j
	}
	i = g
k:
	aa = m.G1
	if aa != 0 {
		goto l
	}
	f = base.B2i32(i < 0)
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	l = i
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
	n = l
	s = f
c:
	aj = m.G1
	if aj == 0 {
		goto s
	}
t:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	am = m.G1
	if am == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = K
	q = N
	x = L
	goto e
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(w))) = t
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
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
	h = U
	goto g
h:
	W = m.G0
	y = W - 16
	m.G0 = y
	e = y
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn3537(m, g)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		t = g
		u = q
		v = 0
		goto a
	}
	i = Y
	goto k
l:
	f = q
	goto m
n:
	if f != 0 {
		af = *(*int32)(unsafe.Add(a, _consts[35]))
		l = af
		goto o
	}
	c = i & 16777215
	if 255 < uint32(c) {
		n = c
		s = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A&8192 != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(j+12)))
	B = ac
	k = ad
y:
	r = 2
	if k == 0 {
		d = r
		goto b
	}
	if c < 0 {
		goto z
	}
	if k <= c {
		d = r
		goto b
	}
	D = c
A:
	ae = *(*int32)(unsafe.Add(a, uint32(B+D<<2)))
	d = ae
b:
	if d == 2 {
		n = c
		s = d
		goto c
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return d
x:
	B = j + 12
	k = int32(uint32(A)>>15) & 127
	goto y
z:
	C = k + c
	if 0 <= C {
		D = C
		goto A
	}
	d = r
	goto b
p:
	m.StepsLeft = b - 1
	Fn3962(m, l, 16861458, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	ah = m.G1
	if ah == E {
		t = l
		u = f
		v = E
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	goto t
u:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, e)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		t = n
		u = s
		v = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3598(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, x, aF, aG, aH, P, Q, f, aI, aJ, aK int32
	var aL, aM, aN, aO, g, aP, aQ, R, aR, c, h, aS, i, aT, S, d int32
	var aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, k, T, U, V, a3, a4 int32
	var a5, a6, a7, a8, a9, W, ba, bb, y, X, Y, Z, aa, ab, bc, l int32
	var bd, ac, n, ad, o, be, ae, bf, af, ag, ah, ai, aj, bg, z, A int32
	var bh, ak, bi, bj, bk, bl, bm, bn, bo, bp, p, bq, br, bs, bt, al int32
	var bu, bv, bw, q, bx, am, by, bz, bA, bB, bC, an, bD, bE, r, ao int32
	var bF, bG, bH, bI, bJ, bK, bL, ap, bM, bN, B, bO, aq, bP, bQ, ar int32
	var bR, bS, bT, bU, bV, bW, bX, as, bY, bZ, b0, at, au, b1, s, b2 int32
	var b3, C, b4, av, b5, b6, b7, b8, b9, t, ca, cb, cc, cd, D, E int32
	var F, aw, ce, cf, cg, ch, ci, cj, ck, ax, cl, cm, e, G, H, cn int32
	var ay, I, co, cp, cq, cr, cs, ct, cu, cv, cw, u, cx, cy, cz, cA int32
	var cB, cC, v, cD, cE, J, cF, az, cG, K, L, N, cH, cI, cJ, cK int32
	var cL, cM, O, cN, cO, cP int32
	_ = co
	w = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	P = l0
	Q = w
	f = w
i:
	aI = m.G1
	if aI == 2 {
		goto j
	}
	g = w
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	c = P
	h = Q
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	i = h
o:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(g == S) != 0 {
		goto p
	}
q:
	al = i
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	q = al
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	s = q
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	C = f
x:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	cB = m.G1
	if cB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = aF
	Q = aH
	f = aG
	goto i
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = N
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	m.StepsLeft = b
	return 0
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	g = aO
	goto k
l:
	aQ = m.G0
	R = aQ - 16
	m.G0 = R
	aR = *(*int32)(unsafe.Add(a, _consts[36]))
	c = R
	h = aR
	goto m
n:
	if h != 0 {
		al = h
		goto r
	}
	i = c + 12
	goto o
p:
	d = 0
	aU = m.G1
	if aU == 2 {
		goto B
	}
	k = i
	T = d
	U = d
	V = d
C:
	a3 = m.G1
	if a3 == 2 {
		goto D
	}
	W = d
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	ac = d
	n = T
	ad = U
	o = V
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	A = ad
I:
	bh = m.G1
	ak = 0
	if base.B2i32(bh == ak)|base.B2i32(W == ak) != 0 {
		goto J
	}
b:
	bj = m.G1
	if bj == 0 {
		goto K
	}
c:
	bt = m.G1
	if bt == 1 {
		K = i
		L = f
		N = 0
		goto a
	}
	goto q
B:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = aZ
	T = a2
	U = a0
	V = a1
	goto C
L:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	goto c
D:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = a9
	goto E
F:
	bb = m.G0
	y = bb - 16
	m.G0 = y
	X = *(*int32)(unsafe.Add(a, _consts[38]))
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	if Y != 0 {
		l = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if ab == aa {
		l = aa
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	l = bc
d:
	bd = *(*int32)(unsafe.Add(a, uint32(X+44)))
	ac = base.B2i32(l != bd)
	n = y
	ad = l
	o = X
	goto G
H:
	if ac == 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, _consts[36]))
	if ag != 0 {
		z = ag
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aj == ai {
		z = ai
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	z = bg
e:
	A = z
	goto I
M:
	ae = o + 48
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bf + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	goto b
J:
	m.StepsLeft = b - 1
	Fn9054(m, A, o, k)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto L
	}
	goto b
K:
	m.G0 = n + 16
	goto c
s:
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	q = bw
	goto t
u:
	am = 0
	by = m.G1
	if by == 2 {
		goto N
	}
	r = q
	ao = am
O:
	bF = m.G1
	if bF == 2 {
		goto P
	}
	ap = am
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	B = ao
S:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(ap == aq) != 0 {
		goto T
	}
	ar = r
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = 1
	b1 = m.G1
	if b1 == au {
		K = q
		L = f
		N = au
		goto a
	}
	s = at
	goto v
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	bE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	r = bD
	ao = bE
	goto O
W:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(as))) = r
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = B
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	at = 0
	goto f
P:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ap = bL
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, _consts[27]))
	B = bN
	goto S
T:
	m.StepsLeft = b - 1
	bP = Fn3032(m, B, r)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto W
	}
	ar = bP
	goto U
V:
	at = ar
	goto f
w:
	b3 = *(*int32)(unsafe.Add(a, _consts[37]))
	C = b3
	goto x
y:
	av = 0
	b5 = m.G1
	if b5 == 2 {
		goto X
	}
	D = C
	E = 1895
	F = s
	aw = av
Y:
	ce = m.G1
	if ce == 2 {
		goto Z
	}
	ax = av
aa:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	G = E
	H = aw
ac:
	cn = m.G1
	ay = 0
	if base.B2i32(cn == ay)|base.B2i32(ax == ay) != 0 {
		goto ad
	}
ae:
	cq = m.G1
	if cq == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cA = m.G1
	if cA == 1 {
		K = s
		L = C
		N = 2
		goto a
	}
	goto z
X:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	D = ca
	E = cb
	F = cc
	aw = cd
	goto Y
ag:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = I
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	goto g
Z:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ax = ck
	goto aa
ab:
	cm = m.G0
	e = cm - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	G = e + 8
	H = e
	goto ac
ad:
	I = 0
	m.StepsLeft = b - 1
	co = Fn7448(m, D, 4135, I, G, I)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto ag
	}
	goto ae
af:
	m.G0 = H + 16
	goto g
A:
	cC = *(*int32)(unsafe.Add(a, _consts[36]))
	if cC == 0 {
		goto ah
	}
ai:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
ah:
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	cD = *(*int32)(unsafe.Add(a, uint32(v+184)))
	cE = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if cD == cE {
	}
	J = v + 48
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	az = cF - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	*(*int32)(unsafe.Add(a, uint32(c+12))) = az
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if cG == 0 {
		goto aj
	}
ak:
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto ak
}
func Fn3606(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, F, G, H, I, J, q, K, L, r, s, N, O, P, Q, R int32
	var S, T, t, U, V, u, i, v, w, W, X, j, k, f, e, Y int32
	var Z, c, x, g, y, aa, ab, z, h, l, A, B, ac, d, C, n int32
	var ad, D, ae, af, o, ag, ah, ai, aj, ak, al, am, E, an, ao, ap int32
	p = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	r = l0
	s = p
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	t = p
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	f = r
	e = s
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
	n = f
k:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(t == D) != 0 {
		goto l
	}
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	o = n
b:
	ag = m.G1
	if ag == 0 {
		goto o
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
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = K
	s = L
	goto e
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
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
	t = T
	goto g
h:
	V = m.G0
	u = V - 16
	m.G0 = u
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	if i != 0 {
		k = i
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[40]))
	if v < 0 {
		k = i
		goto c
	}
	w = v & 16777215
	W = *(*int32)(unsafe.Add(a, _consts[16]))
	if w < W {
		goto q
	}
	j = 0
r:
	*(*int32)(unsafe.Add(a, _consts[39])) = j
	k = j
c:
	f = k
	e = u
	goto i
q:
	X = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[17])))
	j = X
	goto r
j:
	if f == 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f+68)))
	c = Z & 16777215
	x = base.B2i32(255 < uint32(c))
	if x == 0 {
		goto t
	}
	C = x
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	n = C
	goto k
s:
	o = 2
	goto b
t:
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&8192 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(g+12)))
	z = aa
	h = ab
w:
	l = 2
	if h == 0 {
		d = l
		goto a
	}
	if c < 0 {
		goto x
	}
	if h <= c {
		d = l
		goto a
	}
	B = c
y:
	ac = *(*int32)(unsafe.Add(a, uint32(z+B<<2)))
	d = ac
a:
	if d != 2 {
		o = d
		goto b
	}
	C = d
	goto u
v:
	z = g + 12
	h = int32(uint32(y)>>15) & 127
	goto w
x:
	A = h + c
	if 0 <= A {
		B = A
		goto y
	}
	d = l
	goto a
l:
	m.StepsLeft = b - 1
	Fn3982(m, 16795082, e)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto p
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
}
func Fn3617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, P, Q, R, S, T, c, U, V, W, X, Y, o, p, f, y int32
	var q, Z, aa, ab, ac, ad, ae, af, g, ag, ah, h, z, A, d, i int32
	var j, ai, B, aj, ak, k, al, am, C, an, r, ao, ap, aq, ar, D int32
	var E, as, F, at, au, av, aw, ax, G, ay, az, s, H, aA, aB, aC int32
	var aD, aE, aF, aG, I, aH, aI, l, J, K, L, aJ, t, u, aK, N int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, O, aT, aU, aV, aW, aX, aY, v int32
	var w, x, aZ, a0, a1, a2, a3, a4, e, a5, a6, a7 int32
	n = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	o = l0
	p = l1
	f = l2
	y = n
	q = n
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	g = n
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	d = o
	i = p
	j = y
g:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(g == B) != 0 {
		goto h
	}
	k = q
i:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	r = d
k:
	ao = m.G1
	ap = m.G1
	if ap != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	D = base.B2i32(ar == 0)
m:
	if D != 0 {
		goto n
	}
	E = 1
o:
	if E != 0 {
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
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = U
	p = Y
	f = V
	y = W
	q = X
	goto c
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = af
	goto e
f:
	ah = m.G0
	h = ah - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	d = z
	i = A
	j = h
	goto g
h:
	m.StepsLeft = b - 1
	aj = Fn8748(m, 2, j)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		v = d
		w = q
		x = 0
		goto a
	}
	k = aj
	goto i
j:
	m.StepsLeft = b - 1
	am = Fn3232(m, k, d, i)
	a = m.M
	b = m.StepsLeft
	C = 1
	an = m.G1
	if an == C {
		v = d
		w = k
		x = C
		goto a
	}
	r = am
	goto k
l:
	D = i
	goto m
n:
	E = ao
	goto o
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	goto q
s:
	F = 0
	at = m.G1
	if at == 2 {
		goto v
	}
	s = f
	H = F
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	I = F
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	t = s
	u = H
A:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(I == N) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
E:
	aW = m.G1
	if aW == 1 {
		v = r
		w = k
		x = 2
		goto a
	}
	goto t
v:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 8
	ax = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = ay
	H = az
	goto w
F:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = u
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	goto E
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto y
z:
	aI = m.G0
	l = aI - 16
	m.G0 = l
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s+28))))
	if J&1 != 0 {
		goto G
	}
	K = 16844288
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if J&2 != 0 {
		goto I
	}
	L = 17012021
J:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	aJ = *(*int32)(unsafe.Add(a, _consts[41]))
	t = aJ
	u = l
	goto A
G:
	K = 16782947
	goto H
I:
	L = 16781062
	goto J
B:
	m.StepsLeft = b - 1
	Fn3962(m, t, 16899148, u)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto F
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
r:
	m.G0 = j + 16
	m.StepsLeft = b
	return r
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, aO, aP, aQ, aR, aS, ai, aT, aU, r, w, aV, aW, aX, aY, aZ int32
	var a0, a1, s, a2, aj, a3, x, a4, a5, y, a6, ak, al, a7, a8, a9 int32
	var ba, bb, K, bc, bd, be, f, g, am, bf, bg, bh, bi, bj, bk, bl int32
	var d, bm, z, bn, bo, an, bp, bq, ao, c, br, bs, h, ap, bt, aq int32
	var bu, bv, ar, bw, L, bx, i, by, bz, bA, j, bB, bC, bD, A, bE int32
	var as, bF, bG, at, bH, au, av, aw, bI, bJ, N, bK, bL, bM, k, l int32
	var n, o, bN, bO, bP, bQ, bR, bS, O, bT, bU, bV, P, bW, Q, bX int32
	var R, bY, ax, B, bZ, b0, b1, b2, b3, C, b4, b5, b6, b7, S, T int32
	var U, V, b8, b9, ca, cb, cc, cd, ce, cf, ay, az, cg, ch, t, ci int32
	var cj, ck, cl, cm, cn, co, D, cp, cq, cr, aA, aB, cs, u, ct, E int32
	var cu, cv, cw, cx, cy, p, cz, cA, cB, cC, cD, cE, W, F, X, G int32
	var Y, aC, cF, cG, cH, cI, cJ, cK, cL, Z, cM, cN, e, aa, H, ab int32
	var v, cO, aD, ac, cP, aE, aF, cQ, cR, ad, cS, aG, ae, af, cT, cU int32
	var aH, cV, cW, aI, aJ, aK, aL, cX, cY, cZ, c0, c1, c2, q, c3, c4 int32
	var c5, c6, c7, c8, ag, c9, aM, da, db, I, J, dc, dd, de, df, dg int32
	var dh, aN, di, dj, dk int32
	_ = cU
	ah = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	r = l0
	w = l2
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	s = ah
j:
	a2 = m.G1
	if a2 != 0 {
		goto k
	}
	aj = base.B2i32(2 <= uint32(r))
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	x = r
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	y = x
p:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(s == ak) != 0 {
		goto q
	}
	Q = y
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	R = Q
t:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
	u = R
v:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
x:
	c7 = m.G1
	if c7 == 0 {
		goto y
	}
	ag = u
z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(s == 3) != 0 {
		goto A
	}
B:
	db = m.G1
	if db == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	r = aT
	w = aU
	goto h
b:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = J
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = I
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = w
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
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
	s = a1
	goto j
k:
	aj = ah
	goto l
m:
	if aj != 0 {
		ag = r
		goto z
	}
	x = base.B2i32(r != 1)
	goto n
o:
	if x != 0 {
		R = x
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = a5
	goto p
q:
	al = 0
	a7 = m.G1
	if a7 == 2 {
		goto D
	}
	f = w
	g = y
	am = al
E:
	bf = m.G1
	if bf == 2 {
		goto F
	}
	d = al
G:
	bm = m.G1
	if bm != 0 {
		goto H
	}
	z = base.B2i32(g&1 == 0)
I:
	bn = m.G1
	if z|bn != 0 {
		goto J
	}
	c = g >> 1
K:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto L
	}
	h = base.B2i32(c < 0)
M:
	if h != 0 {
		goto N
	}
	ap = 1
O:
	if ap != 0 {
		goto P
	}
	au = f
	av = c
	aw = h
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	N = au
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		I = y
		J = 0
		goto b
	}
	Q = P
	goto r
D:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	be = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f = bc
	g = be
	am = bd
	goto E
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = n
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	P = 0
	goto c
F:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = bl
	goto G
H:
	z = am
	goto I
J:
	bo = m.G1
	an = 0
	if base.B2i32(bo == an)|base.B2i32(d == an) != 0 {
		goto W
	}
	ao = g
X:
	c = ao
	goto K
W:
	m.StepsLeft = b - 1
	bp = Fn5870(m, g)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		k = f
		l = g
		n = z
		o = 0
		goto a
	}
	ao = bp
	goto X
L:
	h = z
	goto M
N:
	ap = br
	goto O
P:
	bt = m.G1
	if c != 0 {
		goto Y
	}
	aq = 1
Z:
	if aq != 0 {
		goto aa
	}
	i = f
ab:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 2) != 0 {
		goto ac
	}
	j = h
ad:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(d == 3) != 0 {
		goto ae
	}
	A = c
af:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 4) != 0 {
		goto ag
	}
	at = i
ah:
	bH = m.G1
	if bH == 0 {
		goto ai
	}
	au = at
	av = A
	aw = j
	goto Q
Y:
	aq = bt
	goto Z
aa:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 1) != 0 {
		goto aj
	}
	L = f
ak:
	bx = m.G1
	if bx == 0 {
		goto al
	}
	i = L
	goto ab
aj:
	m.StepsLeft = b - 1
	bv = Fn3031(m, 0)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bw = m.G1
	if bw == ar {
		k = f
		l = c
		n = h
		o = ar
		goto a
	}
	L = bv
	goto ak
al:
	P = L
	goto c
ac:
	m.StepsLeft = b - 1
	bz = Fn3031(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		k = i
		l = c
		n = h
		o = 2
		goto a
	}
	j = bz
	goto ad
ae:
	m.StepsLeft = b - 1
	bC = Fn4921(m, j, 0, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		k = i
		l = c
		n = j
		o = 3
		goto a
	}
	A = bC
	goto af
ag:
	as = 0
	m.StepsLeft = b - 1
	bF = Fn8751(m, i, 3169, as, as, 2006, A)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = i
		l = A
		n = j
		o = 4
		goto a
	}
	at = bF
	goto ah
ai:
	P = j
	goto c
R:
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	N = bJ
	goto S
T:
	m.StepsLeft = b - 1
	Fn3962(m, N, 16864103, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		k = N
		l = av
		n = aw
		o = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return Q
u:
	ax = 2
	B = 0
	bZ = m.G1
	if bZ == ax {
		goto am
	}
	S = ax
	T = B
	U = B
	V = B
an:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ao
	}
	ay = B
ap:
	if base.B2i32(b8 == 0)|base.B2i32(ay == 0) != 0 {
		goto aq
	}
	t = V
ar:
	ci = m.G1
	if ci == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	cs = m.G1
	if cs == aB {
		I = R
		J = aB
		goto b
	}
	u = aA
	goto v
am:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	S = b4
	T = b5
	U = b6
	V = b7
	goto an
at:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = az
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(D))) = S
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aA = 0
	goto d
ao:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = cf
	goto ap
aq:
	az = 0
	m.StepsLeft = b - 1
	cg = Fn4432(m, az, 20506, 16)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto at
	}
	t = cg
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = U
	*(*int32)(unsafe.Add(a, uint32(t+8))) = T
	*(*int32)(unsafe.Add(a, uint32(t+4))) = S
	aA = t
	goto d
w:
	E = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	W = w
	F = 3169
	X = E
	G = 1974
	Y = u
	aC = E
av:
	cF = m.G1
	if cF == 2 {
		goto aw
	}
	Z = E
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
	H = W
	ab = X
	v = aC
az:
	cO = m.G1
	if H != 0 {
		goto aA
	}
	aD = 1
aB:
	ac = 0
	cP = m.G1
	if base.B2i32(cP == ac)|base.B2i32(Z == ac) != 0 {
		goto aC
	}
	aE = ac
aD:
	if aE != 0 {
		goto aE
	}
	ad = ab
aF:
	cS = m.G1
	if cS == 0 {
		goto aG
	}
	ae = H
	af = F
aH:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(Z == 1) != 0 {
		goto aI
	}
aJ:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		I = u
		J = 2
		goto b
	}
	goto x
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+20))
	W = cz
	F = cA
	X = cB
	G = cC
	Y = cD
	aC = cE
	goto av
f:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aL
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
	goto e
aw:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	Z = cL
	goto ax
ay:
	cN = m.G0
	e = cN - 32
	m.G0 = e
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	H = base.B2i32(G == aa)
	ab = aa
	v = e
	goto az
aA:
	aD = cO
	goto aB
aC:
	aE = aD
	goto aD
aE:
	aF = 0
	m.StepsLeft = b - 1
	cQ = Fn6382(m, G, Y, aF, -1)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aI = H
		aJ = F
		aK = ab
		aL = aF
		goto f
	}
	ad = cQ
	goto aF
aG:
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = aG
	ae = v + 8
	af = aG
	goto aH
aI:
	m.StepsLeft = b - 1
	cU = Fn8753(m, 4720, ae, ad, af)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cV = m.G1
	if cV == aH {
		aI = ae
		aJ = af
		aK = ad
		aL = aH
		goto f
	}
	goto aJ
aK:
	m.G0 = v + 32
	goto e
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	m.StepsLeft = b
	return c8
A:
	aM = 1
	m.StepsLeft = b - 1
	Fn8570(m, ag, 0, aM)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aM {
		I = ag
		J = 3
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, X, Y, Z, aa, g, ab, ac, ad, ae, D, h, e, i, af, ag int32
	var ah, ai, aj, ak, al, j, am, k, an, ao, ap, E, s, aq, ar, as int32
	var at, au, l, av, aw, ax, ay, d, n, F, t, az, aA, aB, aC, aD int32
	var aE, aF, u, aG, aH, o, aI, G, aJ, aK, c, aL, v, aM, aN, H int32
	var aO, aP, I, aQ, J, K, L, aR, aS, aT, aU, aV, aW, p, aX, aY int32
	var aZ, w, a0, N, f, a1, a2, q, a3, a4, O, a5, x, a6, y, a7 int32
	var a8, P, a9, ba, bb, bc, bd, be, bf, Q, bg, bh, bi, bj, bk, bl int32
	var bm, R, bn, bo, S, T, z, bp, U, bq, br, bs, bt, bu, bv, bw int32
	var V, bx, by, bz, bA, bB, bC, bD, bE, A, B, C, bF, bG, bH, bI int32
	var bJ, bK, r, bL, bM, bN int32
	W = m.G1
	if W == 2 {
		goto f
	}
	D = l0
	h = l1
	e = l2
	i = l3
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	j = 0
i:
	am = m.G1
	if am != 0 {
		goto j
	}
	k = 2
k:
	an = m.G1
	if an == 0 {
		goto l
	}
m:
	ap = m.G1
	E = 0
	if base.B2i32(ap == E)|base.B2i32(j == E) != 0 {
		goto n
	}
	N = k
o:
	f = N
d:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	q = e
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	x = f
s:
	a6 = m.G1
	if a6 != 0 {
		goto t
	}
	y = base.B2i32(x == 0)
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
A:
	bE = m.G1
	if bE == 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = ab
	h = ac
	e = ad
	i = ae
	goto g
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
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
	j = al
	goto i
j:
	k = D
	goto k
l:
	switch e {
	case 0:
		f = k
		goto d
	case 1:
		goto C
	default:
	}
	goto m
C:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	f = ao
	goto d
n:
	s = 0
	aq = m.G1
	if aq == 2 {
		goto D
	}
	d = e
	n = i
	F = s
	t = s
E:
	az = m.G1
	if az == 2 {
		goto F
	}
	u = s
G:
	aG = m.G1
	if aG == 0 {
		goto H
	}
	o = F
I:
	aI = m.G1
	G = 0
	if base.B2i32(aI == G)|base.B2i32(u == G) != 0 {
		goto J
	}
	c = o
K:
	aL = m.G1
	if aL != 0 {
		goto L
	}
	v = base.B2i32(d <= 0)
M:
	aM = m.G1
	if aM == 0 {
		goto N
	}
O:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(u == 1) != 0 {
		goto P
	}
Q:
	aP = m.G1
	if aP == 0 {
		goto R
	}
b:
	aQ = m.G1
	if aQ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		A = k
		B = e
		C = 0
		goto a
	}
	N = w
	goto o
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = av
	n = ay
	F = aw
	t = ax
	goto E
e:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = L
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	w = 0
	goto c
F:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	u = aF
	goto G
H:
	aH = *(*int32)(unsafe.Add(a, _consts[27]))
	o = aH
	goto I
J:
	m.StepsLeft = b - 1
	aJ = Fn3032(m, o, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = o
		K = t
		L = 0
		goto e
	}
	c = aJ
	goto K
L:
	v = t
	goto M
N:
	if v != 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn3036(m, c, 0, d, n, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aO = m.G1
	if aO == H {
		J = c
		K = v
		L = H
		goto e
	}
	goto Q
R:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-4161537 | d<<15
	w = c
	goto c
S:
	w = c
	goto c
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	q = a2
	goto q
r:
	m.StepsLeft = b - 1
	a4 = Fn3092(m, f, q)
	a = m.M
	b = m.StepsLeft
	O = 1
	a5 = m.G1
	if a5 == O {
		A = f
		B = q
		C = O
		goto a
	}
	x = a4
	goto s
t:
	y = x
	goto u
v:
	if y != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 6
	goto w
x:
	P = 0
	a9 = m.G1
	if a9 == 2 {
		goto T
	}
	Q = P
U:
	bg = m.G1
	if bg == 2 {
		goto V
	}
	R = P
W:
	bn = m.G1
	if bn == 0 {
		goto X
	}
	z = Q
Y:
	bp = m.G1
	U = 0
	if base.B2i32(bp == U)|base.B2i32(R == U) != 0 {
		goto Z
	}
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
ac:
	bC = m.G1
	if bC == 1 {
		A = y
		B = q
		C = 2
		goto a
	}
	goto y
T:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Q = bf
	goto U
ad:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + V
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = z
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + V
	goto ac
V:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	R = bm
	goto W
X:
	bo = m.G0
	S = bo - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	z = T
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8824(m, z, 2)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return 2
}
func Fn3732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, C, e, i, j, D int32
	var aj, ak, al, am, an, ao, ap, k, aq, ar, l, r, as, at, au, E int32
	var s, av, aw, ax, ay, az, n, aA, aB, aC, aD, d, o, F, t, aE int32
	var aF, aG, aH, aI, aJ, aK, u, aL, aM, p, aN, G, aO, aP, c, aQ int32
	var v, aR, aS, H, aT, aU, I, aV, J, K, L, aW, aX, aY, aZ, a0 int32
	var a1, q, a2, a3, a4, w, a5, N, g, a6, a7, O, a8, a9, P, ba int32
	var Q, x, bb, R, bc, S, bd, be, bf, bg, bh, bi, bj, T, bk, bl int32
	var bm, bn, bo, bp, bq, U, br, bs, V, W, y, bt, X, bu, bv, bw int32
	var bx, by, bz, bA, Y, bB, bC, bD, bE, bF, bG, bH, bI, z, A, B int32
	var bJ, bK, bL, bM, bN, bO, h, bP, bQ, bR int32
	_ = a7
	Z = m.G1
	if Z == 2 {
		goto f
	}
	C = l0
	e = l1
	i = l2
	j = l3
	D = l4
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	k = 0
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	l = C
	r = D
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	au = m.G1
	E = 0
	if base.B2i32(au == E)|base.B2i32(k == E) != 0 {
		goto n
	}
	N = l
o:
	g = N
d:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	x = e
s:
	bb = m.G1
	if x != 0 {
		goto t
	}
	R = 1
u:
	if R != 0 {
		goto v
	}
w:
	bI = m.G1
	if bI == 0 {
		goto x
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
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = ae
	e = af
	i = ag
	j = ah
	D = ai
	goto g
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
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
	k = ap
	goto i
j:
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = 2
	r = ar
	goto k
l:
	switch i {
	case 0:
		g = l
		goto d
	case 1:
		goto y
	default:
	}
	goto m
y:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	g = at
	goto d
n:
	s = 0
	av = m.G1
	if av == 2 {
		goto z
	}
	d = i
	o = j
	F = s
	t = s
A:
	aE = m.G1
	if aE == 2 {
		goto B
	}
	u = s
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	p = F
E:
	aN = m.G1
	G = 0
	if base.B2i32(aN == G)|base.B2i32(u == G) != 0 {
		goto F
	}
	c = p
G:
	aQ = m.G1
	if aQ != 0 {
		goto H
	}
	v = base.B2i32(d <= 0)
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
K:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(u == 1) != 0 {
		goto L
	}
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
b:
	aV = m.G1
	if aV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G1
	if a5 == 1 {
		z = l
		A = e
		B = 0
		goto a
	}
	N = w
	goto o
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = aA
	o = aD
	F = aB
	t = aC
	goto A
e:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = L
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	w = 0
	goto c
B:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	u = aK
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, _consts[27]))
	p = aM
	goto E
F:
	m.StepsLeft = b - 1
	aO = Fn3032(m, p, d)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		J = p
		K = t
		L = 0
		goto e
	}
	c = aO
	goto G
H:
	v = t
	goto I
J:
	if v != 0 {
		goto b
	}
	if o == 0 {
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn3036(m, c, 0, d, o, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aT = m.G1
	if aT == H {
		J = c
		K = v
		L = H
		goto e
	}
	goto M
N:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-4161537 | d<<15
	w = c
	goto c
O:
	w = c
	goto c
p:
	m.StepsLeft = b - 1
	a7 = Fn3046(m, r, g)
	a = m.M
	b = m.StepsLeft
	O = 1
	a8 = m.G1
	if a8 == O {
		z = g
		A = e
		B = O
		goto a
	}
	goto q
r:
	P = e + 12
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ba - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	x = Q
	goto s
t:
	R = bb
	goto u
v:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto P
	}
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	goto w
P:
	S = 0
	bd = m.G1
	if bd == 2 {
		goto S
	}
	T = S
T:
	bk = m.G1
	if bk == 2 {
		goto U
	}
	U = S
V:
	br = m.G1
	if br == 0 {
		goto W
	}
	y = T
X:
	bt = m.G1
	X = 0
	if base.B2i32(bt == X)|base.B2i32(U == X) != 0 {
		goto Y
	}
Z:
	bv = m.G1
	if bv == 0 {
		goto aa
	}
ab:
	bG = m.G1
	if bG == 1 {
		z = g
		A = x
		B = 2
		goto a
	}
	goto Q
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = bj
	goto T
ac:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + Y
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = y
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + Y
	goto ab
U:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	U = bq
	goto V
W:
	bs = m.G0
	V = bs - 16
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = W
	y = W
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8824(m, y, 2)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto ac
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
x:
	m.StepsLeft = b
	return 2
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, j, x, y, z, g, k, l, A, B, C, D int32
	var E, F, G, h, H, c, I, i, J, q, K, L, d, N, O, r int32
	var P, e, Q, f, R, S, T, n, o, U, V, W, X, Y, Z, p int32
	var aa, ab, ac int32
	s = m.G1
	if s == 2 {
		goto e
	}
	g = l1
	k = l2
	l = l3
f:
	A = m.G1
	if A == 2 {
		goto g
	}
	h = 0
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	i = l
j:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(h == q) != 0 {
		goto k
	}
	d = i
l:
	N = m.G1
	if N == 0 {
		goto m
	}
n:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
p:
	e = d
a:
	Q = m.G1
	if Q == 0 {
		goto q
	}
	f = e
b:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	T = m.G1
	if T == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 12
	w = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = x
	k = z
	l = y
	goto f
c:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 12
	m.StepsLeft = b
	return 0
g:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	h = G
	goto h
i:
	if l == 0 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2147483646 < uint32(c) {
		goto d
	}
	if c&1 == 0 {
		goto d
	}
	e = c + 2
	goto a
u:
	e = 3
	goto a
d:
	if c == 0 {
		f = c
		goto b
	}
	if c&3 != 0 {
		f = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&31 != 10 {
		f = c
		goto b
	}
	i = c
	goto j
k:
	m.StepsLeft = b - 1
	K = Fn3278(m, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		n = i
		o = 0
		goto c
	}
	d = K
	goto l
m:
	if d == 0 {
		e = d
		goto a
	}
	if d&3 != 0 {
		e = d
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4436(m, k, d)
	a = m.M
	b = m.StepsLeft
	r = 1
	P = m.G1
	if P == r {
		n = d
		o = r
		goto c
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	m.StepsLeft = b
	return 0
r:
	m.StepsLeft = b - 1
	Fn3965(m, f, 10)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		n = f
		o = 2
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, Q, R, S, T, U, c, V, W, X, Y, Z, f, g, x, y int32
	var p, aa, ab, ac, ad, ae, af, ag, q, ah, ai, r, s, aj, t, z int32
	var ak, al, h, i, am, an, u, A, ao, B, ap, aq, j, ar, C, as int32
	var D, v, E, at, au, k, l, n, av, F, G, aw, ax, w, ay, o int32
	var H, I, az, aA, J, aB, K, aC, L, N, O, P, aD, aE, aF, aG int32
	var aH, aI, d, aJ, aK, aL int32
	_ = aA
	e = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	f = l0
	g = l1
	x = e
	y = e
	p = e
c:
	aa = m.G1
	if aa == 2 {
		goto d
	}
	q = e
e:
	ah = m.G1
	if ah == 0 {
		goto f
	}
	h = x
	i = y
g:
	am = m.G1
	if am == 0 {
		goto h
	}
	k = g
	l = h
	n = p
i:
	av = m.G1
	F = 0
	if base.B2i32(av == F)|base.B2i32(q == F) != 0 {
		goto j
	}
	w = k
k:
	ay = m.G1
	if ay == 0 {
		K = w
		goto l
	}
	o = w
	H = l
	I = n
m:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
o:
	K = o
l:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = V
	g = Z
	x = W
	y = X
	p = Y
	goto c
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = P
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	m.StepsLeft = b
	return 0
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	q = ag
	goto e
f:
	ai = m.G0
	r = 16
	s = ai - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	aj = m.G0
	t = aj - r
	m.G0 = t
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	ak = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	al = Fn8557(m, ak)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + r
	h = base.B2i32(al != 0)
	i = s
	goto g
h:
	if h != 0 {
		o = g
		H = h
		I = p
		goto m
	}
	an = m.G0
	u = an - 16
	m.G0 = u
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8574(m, ao)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto q
	}
	j = 0
r:
	m.G0 = u + 16
	if j&1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ar = Fn7914(m, j)
	a = m.M
	b = m.StepsLeft
	C = ar
t:
	as = m.G0
	D = 16
	v = as - D
	m.G0 = v
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	at = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	au = Fn8556(m, at)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + D
	k = C
	l = i + 12
	n = au
	goto i
q:
	ap = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	j = aq
	goto r
s:
	C = j<<8 | 14
	goto t
j:
	G = 1
	m.StepsLeft = b - 1
	aw = Fn3812(m, f, k, G, l, 2144, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == G {
		L = k
		N = l
		O = n
		P = 0
		goto a
	}
	w = aw
	goto k
n:
	m.StepsLeft = b - 1
	aA = Fn3896(m, f, 2145, o)
	a = m.M
	b = m.StepsLeft
	J = 1
	aB = m.G1
	if aB == J {
		L = o
		N = H
		O = I
		P = J
		goto a
	}
	goto o
p:
	m.G0 = i + 16
	m.StepsLeft = b
	return K
}
func Fn3830(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, h, ac, ad, ae, af, i, n, o, p, ag int32
	var ah, ai, aj, ak, al, am, q, an, A, ao, ap, c, aq, r, B, ar int32
	var C, j, s, t, as, at, au, av, aw, u, ax, ay, az, aA, aB, v int32
	var aC, aD, aE, e, D, E, aF, aG, aH, aI, aJ, aK, aL, w, aM, F int32
	var aN, G, aO, k, f, aP, H, aQ, aR, d, aS, aT, aU, I, x, aV int32
	var J, aW, aX, K, L, N, O, aY, aZ, a0, a1, a2, a3, y, a4, a5 int32
	var a6, z, P, a7, Q, R, a8, S, T, U, V, W, a9, ba, bb, bc int32
	var bd, be, l, bf, bg, bh int32
	g = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	i = l0
	n = g
	o = g
	p = g
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	q = g
g:
	an = m.G1
	A = 0
	if base.B2i32(an == A)|base.B2i32(q == A) != 0 {
		goto h
	}
	c = i
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	j = n
	s = o
	t = p
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	Q = j
o:
	R = Q
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = ac
	n = af
	o = ad
	p = ae
	goto e
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = W
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = V
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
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
	q = am
	goto g
h:
	m.StepsLeft = b - 1
	ao = Fn3901(m, i)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		S = i
		T = n
		U = o
		V = p
		W = 0
		goto b
	}
	c = ao
	goto i
j:
	if c == 0 {
		goto r
	}
	if c&3 != 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 7 {
		goto t
	}
	B = r & 8192
	if B != 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	C = ar
v:
	j = 2
	s = C
	t = B
	goto k
r:
	m.StepsLeft = b
	return c
s:
	m.StepsLeft = b
	return c
t:
	m.StepsLeft = b
	return c
u:
	C = int32(uint32(r)>>15) & 127
	goto v
l:
	switch s {
	case 0:
		R = j
		goto p
	case 1:
		goto w
	default:
	}
	goto m
w:
	if t == 0 {
		au = *(*int32)(unsafe.Add(a, uint32(c+20)))
		av = *(*int32)(unsafe.Add(a, uint32(au)))
		m.StepsLeft = b
		return av
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return at
n:
	u = 0
	ax = m.G1
	if ax == 2 {
		goto x
	}
	e = c
	D = u
	E = u
y:
	aF = m.G1
	if aF == 2 {
		goto z
	}
	w = u
A:
	aM = m.G1
	if aM == 0 {
		goto B
	}
	k = D
	f = E
C:
	aP = m.G1
	H = 0
	if base.B2i32(aP == H)|base.B2i32(w == H) != 0 {
		goto D
	}
	d = k
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	x = e
G:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = 1
	a7 = m.G1
	if a7 == P {
		S = c
		T = j
		U = s
		V = t
		W = P
		goto b
	}
	Q = z
	goto o
x:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = aC
	D = aE
	E = aD
	goto y
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = O
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	z = 0
	goto a
z:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	w = aL
	goto A
B:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&8192 != 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	G = aN
L:
	aO = *(*int32)(unsafe.Add(a, _consts[27]))
	k = aO
	f = G
	goto C
K:
	G = int32(uint32(F)>>15) & 127
	goto L
D:
	m.StepsLeft = b - 1
	aQ = Fn3032(m, k, f)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		L = e
		N = k
		O = 0
		goto c
	}
	d = aQ
	goto E
F:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aT&32 != 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	I = aU
N:
	x = I
	goto G
M:
	I = e + 12
	goto N
H:
	m.StepsLeft = b - 1
	Fn3036(m, d, 0, f, x, d)
	a = m.M
	b = m.StepsLeft
	J = 1
	aW = m.G1
	if aW == J {
		L = x
		N = d
		O = J
		goto c
	}
	goto I
J:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = f
		z = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K&-4161537 | f<<15
	z = d
	goto a
q:
	m.StepsLeft = b
	return R
}
func Fn3887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, i, j, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17959472 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17959472)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w+60))))
	if ab != 0 {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16823382)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3946(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17959768 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17959768)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+4)))
	m.StepsLeft = b
	return base.B2i32(aa != 1)
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16778286)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3990(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, h, J, K, L, N, c, d, f, r, O int32
	var P, Q, R, S, T, U, o, V, e, W, X, s, t, u, i, j int32
	var Y, p, v, Z, w, aa, ab, ac, x, ad, y, k, l, ae, af, q int32
	var ag, z, ah, ai, A, B, C, D, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar int32
	g = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	d = l1
	f = g
	r = g
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	o = g
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	e = base.B2i32(c == 0)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	u = g
	i = f
	j = e
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(o == w) != 0 {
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
	k = i
	l = j
a:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	q = d
s:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
u:
	ai = m.G1
	if ai == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = J
	d = K
	f = N
	r = L
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	o = U
	goto f
g:
	e = r
	goto h
i:
	if e != 0 {
		k = f
		l = e
		goto a
	}
	if c&3 != 0 {
		k = f
		l = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
		k = f
		l = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = s & -2
	u = t
	i = s
	j = t
	goto j
k:
	p = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == p {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if v != 0 {
		p = v
		goto w
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, j, d)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		A = d
		B = i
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
	x = c + 20
	if i&1 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad
y:
	m.StepsLeft = b
	return y
x:
	y = x
	goto y
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	q = af
	goto s
t:
	m.StepsLeft = b - 1
	Fn3989(m, c, q)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		A = q
		B = k
		C = l
		D = z
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, K, L, N, t, O, P, c, u, Q, R, S, T, U int32
	var V, W, f, X, Y, g, Z, aa, ab, v, h, w, ac, ad, x, d int32
	var i, ae, y, z, af, ag, j, ah, ai, k, aj, ak, al, am, an, ao int32
	var l, ap, aq, ar, e, n, o, as, at, au, av, aw, ax, ay, p, az int32
	var A, aA, aB, q, aC, B, aD, aE, C, D, aF, aG, aH, aI, aJ, aK int32
	var r, aL, aM, aN, E, aO, aP, aQ, F, G, aR, aS, aT, aU, aV, aW int32
	var H, aX, aY, aZ int32
	_ = aa
	s = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	c = l0
	u = s
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	f = s
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	g = u
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	d = c
	i = g
k:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(f == y) != 0 {
		goto l
	}
	j = d
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	k = j
o:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
a:
	aQ = m.G1
	if aQ == 0 {
		goto s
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
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = O
	u = P
	goto e
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = G
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 8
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
	f = W
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = base.B2i32(Y == 0)
	goto i
j:
	if g != 0 {
		goto a
	}
	aa = 18697460
	ab = *(*int32)(unsafe.Add(a, _consts[42]))
	v = ab - 1
	*(*int32)(unsafe.Add(a, _consts[42])) = v
	if v == 0 {
		goto t
	}
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	w = h + 16
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ac&32 != 0 {
		goto v
	}
	x = w
w:
	d = x
	i = h
	goto k
t:
	*(*int64)(unsafe.Add(a, _consts[43])) = 8589934592
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto u
v:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad
	goto w
l:
	z = 0
	m.StepsLeft = b - 1
	af = Fn8061(m, 2348, d, -1, z, 4)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		F = d
		G = z
		goto b
	}
	j = af
	goto m
n:
	if 0 <= j {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	k = ai
	goto o
p:
	ak = m.G1
	if ak == 2 {
		goto x
	}
	e = 16948639
	n = k
	o = i
y:
	as = m.G1
	if as == 2 {
		goto z
	}
	p = 0
A:
	az = m.G1
	A = 0
	if base.B2i32(az == A)|base.B2i32(p == A) != 0 {
		goto B
	}
	q = e
C:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
E:
	aE = m.G1
	if aE == 0 {
		goto F
	}
G:
	E = 1
	aO = m.G1
	if aO == E {
		F = k
		G = E
		goto b
	}
	goto q
x:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = ap
	n = aq
	o = ar
	goto y
c:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	goto G
z:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	p = ay
	goto A
B:
	m.StepsLeft = b - 1
	aA = Fn4068(m, e, n, o)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		C = e
		D = 0
		goto c
	}
	q = aA
	goto C
D:
	m.StepsLeft = b - 1
	Fn4091(m, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	aD = m.G1
	if aD == B {
		C = q
		D = B
		goto c
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return 2
}
func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ak, al, am, an, ao, l, ap, aq, ar, as, e, n, K, L, at int32
	var au, av, aw, ax, ay, az, A, aA, aB, N, o, c, aC, O, aD, aE int32
	var d, aF, aG, p, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, g int32
	var B, P, Q, q, aR, aS, aT, aU, aV, aW, aX, r, aY, aZ, R, s int32
	var h, a0, i, a1, S, T, a2, a3, C, a4, t, U, a5, a6, u, v int32
	var a7, a8, V, a9, W, w, X, Y, ba, Z, D, E, bb, bc, x, bd int32
	var be, bf, aa, ab, bg, F, G, H, I, bh, bi, bj, bk, bl, bm, j int32
	var bn, bo, bp, ac, ad, bq, ae, br, bs, af, bt, J, bu, ag, ah, k int32
	var bv, ai, aj, bw, bx, by, bz, bA, bB, y, bC, bD, bE int32
	z = 0
	ak = m.G1
	if ak == 2 {
		goto e
	}
	e = l0
	n = l1
	K = z
	L = z
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	A = z
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	o = K
	c = L
j:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(A == O) != 0 {
		goto k
	}
	d = n
l:
	aF = m.G1
	if aF == 0 {
		k = d
		goto a
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(A == 1) != 0 {
		goto m
	}
	ae = e
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	ah = d
p:
	k = ah
a:
	bv = m.G1
	if bv == 0 {
		goto q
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
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = ap
	n = aq
	K = as
	L = ar
	goto f
c:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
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
	A = az
	goto h
i:
	aB = m.G0
	N = aB - 144
	m.G0 = N
	o = 0
	c = N
	goto j
k:
	m.StepsLeft = b - 1
	aD = Fn9704(m, e, n)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		ai = n
		aj = 0
		goto c
	}
	d = aD
	goto l
m:
	p = 0
	aH = m.G1
	if aH == 2 {
		goto r
	}
	g = e
	B = c
	P = p
	Q = p
	q = p
s:
	aR = m.G1
	if aR == 2 {
		goto t
	}
	r = p
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	s = P
	h = Q
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	i = s
y:
	a1 = m.G1
	S = 0
	if base.B2i32(a1 == S)|base.B2i32(r == S) != 0 {
		goto z
	}
	C = g
A:
	a4 = m.G1
	if a4 == 0 {
		w = C
		X = i
		Y = q
		goto B
	}
	t = C
	U = i
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	u = U
	v = q
E:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(r == 1) != 0 {
		goto F
	}
	W = t
G:
	w = W
	X = u
	Y = v
B:
	ba = m.G1
	if ba == 0 {
		goto H
	}
	D = X
	E = Y
I:
	bb = m.G1
	if bb == 0 {
		goto J
	}
	x = D
K:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(r == 2) != 0 {
		goto L
	}
	aa = x
M:
	ab = aa
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = 1
	bq = m.G1
	if bq == ad {
		ai = d
		aj = ad
		goto c
	}
	ae = ac
	goto n
r:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aM
	B = aQ
	P = aN
	Q = aO
	q = aP
	goto s
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = I
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	ac = 0
	goto d
t:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	r = aX
	goto u
v:
	aZ = m.G0
	R = aZ - 16
	m.G0 = R
	s = 0
	h = R
	goto w
x:
	if s != 0 {
		t = g
		U = s
		goto C
	}
	i = h + 12
	goto y
z:
	T = 1
	m.StepsLeft = b - 1
	a2 = Fn9697(m, g, i, 18896788, 18896792, T)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == T {
		F = g
		G = i
		H = q
		I = 0
		goto b
	}
	C = a2
	goto A
D:
	a6 = *(*int32)(unsafe.Add(a, _consts[45]))
	u = h + 12
	v = a6
	goto E
F:
	m.StepsLeft = b - 1
	a8 = Fn9716(m, t, u, 18896788, v)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		F = t
		G = u
		H = v
		I = V
		goto b
	}
	W = a8
	goto G
H:
	Z = -1
	D = Z
	E = base.B2i32(w != Z)
	goto I
J:
	if E != 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[46]))
		x = bc
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 44
	ab = D
	goto N
L:
	m.StepsLeft = b - 1
	be = Fn9689(m, w, x, B, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		F = w
		G = x
		H = E
		I = 2
		goto b
	}
	aa = be
	goto M
O:
	m.G0 = h + 16
	ac = ab
	goto d
o:
	if ae < 0 {
		goto P
	}
	if o == 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == bt {
		goto R
	}
	J = d
S:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J&bu != J {
		goto T
	}
	ag = 0
U:
	ah = ag
	goto p
P:
	k = -1
	goto a
Q:
	if d&1 == 0 {
		goto V
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bs&73 != 0 {
		goto W
	}
	af = -1
X:
	k = af
	goto a
V:
	k = 0
	goto a
W:
	af = 0
	goto X
R:
	J = d << 6
	goto S
T:
	ag = -1
	goto U
q:
	m.G0 = c + 144
	m.StepsLeft = b
	return k
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, D, E, F, G, d, H, I, J, K, L, r, g, l, s int32
	var t, N, O, P, Q, R, S, T, n, U, V, o, c, h, p, W int32
	var u, X, Y, q, Z, i, aa, e, ab, ac, v, ad, w, ae, x, y int32
	var j, af, z, A, B, ag, ah, ai, aj, ak, al, f, am, an, ao int32
	var ap, aq, ar, as int64
	k = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	r = l0
	g = l1
	l = l2
	s = k
	t = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = k
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	c = r
	h = s
	p = t
h:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(n == u) != 0 {
		goto i
	}
	q = g
j:
	Z = m.G1
	if Z != 0 {
		goto k
	}
	i = base.B2i32(q < 0)
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	e = h
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	w = i
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	y = e
r:
	j = y
a:
	af = m.G1
	if af == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = H
	g = L
	l = I
	s = J
	t = K
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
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
	o = V - 288
	m.G0 = o
	c = o
	h = 0
	p = o + 144
	goto h
i:
	m.StepsLeft = b - 1
	X = Fn4258(m, g, p)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	q = X
	goto j
k:
	i = q
	goto l
m:
	if i != 0 {
		j = h
		goto a
	}
	e = 0
	goto n
o:
	m.StepsLeft = b - 1
	ac = Fn4258(m, l, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ad = m.G1
	if ad == v {
		z = i
		A = e
		B = v
		goto b
	}
	w = ac
	goto p
q:
	if w < 0 {
		j = e
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(c)+144))
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	if ap != aq {
		j = e
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+152))
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ar == as {
		goto t
	}
	x = 0
u:
	y = x
	goto r
t:
	x = 6
	goto u
s:
	m.G0 = c + 288
	m.StepsLeft = b
	return j
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, B, C, D, E, d, F, G, H, I, J, r, c, e, l int32
	var s, K, L, N, O, P, Q, R, n, S, o, T, t, U, h, i int32
	var V, W, j, X, u, Y, Z, f, aa, ab, ac, p, q, ad, v, ae int32
	var af, ag, w, x, y, z, ah, ai, aj, ak, al, am, g, an, ao, ap int32
	k = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	r = l0
	c = l1
	e = l2
	l = k
	s = k
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	n = k
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	o = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	h = o
	i = s
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	j = h
l:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(n == u) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	f = j
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	p = e
	q = l
r:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
	}
a:
	ag = m.G1
	if ag == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = F
	c = G
	e = H
	l = J
	s = I
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	n = R
	goto f
g:
	o = r
	goto h
i:
	if o != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	h = U
	i = t
	goto j
k:
	if h != 0 {
		f = h
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	j = W
	goto l
m:
	m.StepsLeft = b - 1
	Fn4481(m, j, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		w = j
		x = e
		y = l
		z = 0
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	p = ac
	q = ab
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, p)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		w = f
		x = p
		y = q
		z = v
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto a
v:
	m.StepsLeft = b
	return 0
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, B, C, D, E, d, F, G, H, I, J, c, r, e, l int32
	var s, K, L, N, O, P, Q, R, n, S, o, T, t, U, h, i int32
	var V, W, j, X, u, Y, Z, f, aa, ab, ac, p, q, ad, v, ae int32
	var af, ag, w, x, y, z, ah, ai, aj, ak, al, am, g, an, ao, ap int32
	k = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	r = l1
	e = l2
	l = k
	s = k
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	n = k
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	o = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	h = o
	i = s
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	j = h
l:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(n == u) != 0 {
		goto m
	}
n:
	Z = m.G1
	if Z == 0 {
		goto o
	}
	f = j
p:
	aa = m.G1
	if aa == 0 {
		goto q
	}
	p = e
	q = l
r:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
	}
a:
	ag = m.G1
	if ag == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = F
	r = G
	e = H
	l = J
	s = I
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = z
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	n = R
	goto f
g:
	o = r
	goto h
i:
	if o != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	h = U
	i = t
	goto j
k:
	if h != 0 {
		f = h
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	j = W
	goto l
m:
	m.StepsLeft = b - 1
	Fn4481(m, j, c)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		w = j
		x = e
		y = l
		z = 0
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	p = ac
	q = ab
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, p)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		w = f
		x = p
		y = q
		z = v
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	goto a
v:
	m.StepsLeft = b
	return 0
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, g, x, y, c, d, z, A, B, C, D, E int32
	var F, h, G, f, H, i, j, I, J, e, K, k, l, n, o, p int32
	var L, N, O, q, P, Q, R, S, T, U, V, W, r, X, Y, Z int32
	var aa int64
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l1
	d = l2
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	h = 0
e:
	G = m.G1
	if G == 0 {
		goto f
	}
g:
	O = m.G1
	q = 0
	if base.B2i32(O == q)|base.B2i32(h == q) != 0 {
		goto h
	}
i:
	Q = m.G1
	if Q == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = x
	d = y
	goto c
k:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 8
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
	h = F
	goto e
f:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d+16))))
	if f&256 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if H != 0 {
		goto l
	}
	if f&64 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	e = J
m:
	aa = *(*int64)(unsafe.Add(a, uint32(e+8)))
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	k = base.I32_wrap_i64(int64(uint64(aa*base.I64_extend_i32_u(c-K)) >> 48))
	l = int32(1) << (uint(k) % 32)
	n = int32(uint32(k)>>3)&8188 + e + 1852
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if l&o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(l) | int64(o))
	p = e + 24
	L = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	N = L + 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(N)
a:
	goto g
l:
	if f&64 == 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	I = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if base.B2i32(f&128 == i)&base.B2i32(I != d) == i {
		e = j
		goto m
	}
	goto a
h:
	m.StepsLeft = b - 1
	Fn4481(m, d, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto k
	}
	goto i
j:
	m.StepsLeft = b
	return 0
}
func Fn4660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, G, H, I, J, K, c, L, N, O, P, Q, R, g, d, t int32
	var u, v, w, S, T, U, V, W, X, Y, o, Z, x, y, h, p int32
	var i, aa, ab, z, ac, j, q, r, ad, A, ae, af, k, ag, ah, ai int32
	var s, l, aj, ak, B, al, C, n, am, D, E, F, an, ao, ap, aq int32
	var ar, as, e, at, au, av int32
	f = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	g = l0
	d = l1
	t = f
	u = f
	v = f
	w = f
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	o = f
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	h = t
	p = u
	i = v
h:
	aa = m.G1
	if aa == 0 {
		goto i
	}
	j = h
	q = p
	r = w
j:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(o == A) != 0 {
		goto k
	}
	k = j
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	s = d
	l = k
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	C = l
p:
	n = C
a:
	am = m.G1
	if am == 0 {
		goto q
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
	g = L
	d = R
	t = N
	u = O
	v = P
	w = Q
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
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
	o = Y
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = 0
	h = y
	p = base.B2i32(x == y)
	i = x
	goto h
i:
	if p != 0 {
		n = h
		goto a
	}
	if i&3 != 0 {
		n = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	z = d + 8
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	j = ac
	q = z
	r = ab
	goto j
k:
	m.StepsLeft = b - 1
	ae = m.T0[r].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = d
		E = j
		F = 0
		goto b
	}
	k = ae
	goto l
m:
	if k != 4 {
		n = k
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = ai
	l = ah
	goto n
o:
	m.StepsLeft = b - 1
	ak = m.T0[s].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	b = m.StepsLeft
	B = 1
	al = m.G1
	if al == B {
		D = s
		E = l
		F = B
		goto b
	}
	C = ak
	goto p
q:
	m.StepsLeft = b
	return n
}
func Fn4679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, A, B, C, D, e, E, F, G, H, I, c, f, q, k int32
	var r, J, K, L, N, O, P, Q, l, R, n, S, s, T, d, i int32
	var U, V, j, W, t, X, Y, u, Z, aa, ab, o, p, ac, v, ad int32
	var ae, af, w, x, y, ag, ah, ai, aj, ak, al, g, am, an, ao int32
	h = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	f = l1
	q = h
	k = h
	r = h
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = h
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	n = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	d = n
	i = r
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	j = f
l:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(l == t) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
	u = j
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	o = u
	p = k
r:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	ae = m.G1
	if ae == 0 {
		goto u
	}
a:
	af = m.G1
	if af == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 20
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = E
	f = F
	q = G
	k = I
	r = H
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 20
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
	l = Q
	goto f
g:
	n = q
	goto h
i:
	if n != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	d = T
	i = s
	goto j
k:
	if d != 0 {
		u = f
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	j = V
	goto l
m:
	m.StepsLeft = b - 1
	Fn4481(m, j, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = j
		x = k
		y = 0
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ab
	p = aa
	goto r
s:
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	v = 1
	ad = m.G1
	if ad == v {
		w = o
		x = p
		y = v
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	goto a
v:
	m.StepsLeft = b
	return 0
}
func Fn4760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, K, L, N, O, P, d, Q, R, S, T, U, i, f, c, g int32
	var j, V, W, X, Y, Z, aa, ab, k, ac, ad, ae, t, af, ag, l int32
	var ah, u, v, ai, aj, ak, al, am, an, ao, w, ap, aq, ar, as, at int32
	var au, av, x, aw, ax, n, ay, y, z, az, aA, aB, aC, aD, aE, aF int32
	var A, aG, aH, aI, aJ, aK, aL, aM, o, aN, aO, B, aP, aQ, aR, p int32
	var h, q, r, aS, aT, C, aU, D, E, aV, F, G, H, I, J, aW int32
	var aX, aY, aZ, a0, a1, e, a2, a3, a4 int32
	s = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	i = l0
	f = l1
	c = l2
	g = l3
	j = s
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	k = s
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	l = i
g:
	ah = m.G1
	u = 0
	if base.B2i32(ah == u)|base.B2i32(k == u) != 0 {
		goto h
	}
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	o = l
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	p = o
	h = c
	q = g
	r = j
m:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	D = h
o:
	E = D
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	i = Q
	f = R
	c = S
	g = T
	j = U
	goto c
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = J
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 20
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
	k = ab
	goto e
f:
	if g != 0 {
		o = i
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	t = base.B2i32(33554431 < uint32(ae))
	if t != 0 {
		l = t
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+4)))
	E = ag
	goto p
h:
	v = 0
	ai = m.G1
	if ai == 2 {
		goto r
	}
	w = v
s:
	ap = m.G1
	if ap == 2 {
		goto t
	}
	x = v
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	n = w
w:
	ay = m.G1
	y = 0
	if base.B2i32(ay == y)|base.B2i32(x == y) != 0 {
		goto x
	}
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
A:
	aL = m.G1
	if aL == 1 {
		F = l
		G = c
		H = g
		I = j
		J = 0
		goto a
	}
	goto i
r:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	w = ao
	goto s
B:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = z
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	A = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + A
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = n
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + A
	goto A
t:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	x = av
	goto u
v:
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	n = ax
	goto w
x:
	z = 0
	m.StepsLeft = b - 1
	Fn3962(m, n, 16841336, z)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto B
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aR
	h = aQ
	q = aO
	r = aP
	goto m
n:
	m.StepsLeft = b - 1
	aT = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	C = 1
	aU = m.G1
	if aU == C {
		F = p
		G = h
		H = q
		I = r
		J = C
		goto a
	}
	D = aT
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	m.StepsLeft = b
	return 0
}
func Fn4793(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, T, U, V, W, X, B, Y, Z, f, C, aa, ab, ac, ad, ae int32
	var af, ag, g, ah, ai, D, r, E, aj, ak, i, al, am, s, F, an int32
	var G, ao, ap, j, aq, H, k, ar, I, l, as, at, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, n, t, u, v, w, J, aD, aE, aF, aG int32
	var aH, aI, aJ, K, aK, aL, x, aM, L, aN, aO, N, aP, aQ, aR, aS int32
	var aT, aU, aV, e, aW, aX, aY, O, aZ, y, a0, c, z, a1, a2, P int32
	var a3, h, a4, a5, Q, R, a6, a7, a8, a9, ba, bb, o, p, q, bc int32
	var bd, be, bf, bg, bh, S, bi, bj, bk int32
	A = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	f = l0
	C = A
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	g = A
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	i = C
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	k = i
j:
	ar = m.G1
	I = 0
	if base.B2i32(ar == I)|base.B2i32(g == I) != 0 {
		goto k
	}
	y = f
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	c = y
	z = k
n:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	h = z
p:
	a4 = m.G1
	a5 = m.G1
	if a5 != 0 {
		goto q
	}
	Q = base.B2i32(h == 0)
r:
	if Q != 0 {
		goto s
	}
	R = 1
t:
	if R != 0 {
		goto u
	}
v:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
x:
	bb = m.G1
	if bb == 0 {
		goto y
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
	B = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = Y
	C = Z
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = q
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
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
	g = ag
	goto f
g:
	ai = m.G0
	D = 16
	r = ai - D
	m.G0 = r
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = E
	aj = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	ak = Fn8557(m, aj)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + D
	i = base.B2i32(ak != 0)
	goto h
i:
	if i != 0 {
		c = f
		z = i
		goto n
	}
	am = m.G0
	s = am - 16
	m.G0 = s
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = F
	an = *(*int32)(unsafe.Add(a, uint32(F+8)))
	m.StepsLeft = b - 1
	G = Fn8574(m, an)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto z
	}
	j = 0
A:
	m.G0 = s + 16
	if j&1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aq = Fn7914(m, j)
	a = m.M
	b = m.StepsLeft
	H = aq
C:
	k = H
	goto j
z:
	ao = *(*int32)(unsafe.Add(a, uint32(G+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	j = ap
	goto A
B:
	H = j<<8 | 14
	goto C
k:
	l = 0
	as = m.G1
	if as == 2 {
		goto D
	}
	n = f
	t = k
	u = l
	v = l
	w = 2599
	J = l
E:
	aD = m.G1
	if aD == 2 {
		goto F
	}
	K = l
G:
	aK = m.G1
	if aK == 0 {
		goto H
	}
	x = J
I:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(K == L) != 0 {
		goto J
	}
	N = n
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		o = f
		p = k
		q = 0
		goto a
	}
	y = O
	goto l
D:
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
	n = ax
	t = ay
	u = az
	v = aA
	w = aB
	J = aC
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
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	O = 0
	goto b
F:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	K = aJ
	goto G
H:
	m.StepsLeft = b - 1
	aL = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	x = aL
	goto I
J:
	m.StepsLeft = b - 1
	aN = Fn3812(m, n, t, u, v, w, x)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto M
	}
	N = aN
	goto K
L:
	O = N
	goto b
m:
	m.StepsLeft = b
	return y
o:
	m.StepsLeft = b - 1
	a2 = Fn6396(m)
	a = m.M
	b = m.StepsLeft
	P = 1
	a3 = m.G1
	if a3 == P {
		o = c
		p = z
		q = P
		goto a
	}
	h = a2
	goto p
q:
	Q = h
	goto r
s:
	R = a4
	goto t
u:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
O:
	a8 = m.G1
	if a8 == 0 {
		goto P
	}
	goto v
N:
	m.StepsLeft = b - 1
	Fn4703(m, c, 2727, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = c
		p = h
		q = 2
		goto a
	}
	goto O
P:
	m.StepsLeft = b
	return c
w:
	m.StepsLeft = b - 1
	Fn4703(m, c, 2728, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		o = c
		p = h
		q = 3
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return c
}
func Fn4838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, J, K, L, N, c, O, P, Q, R, S, T, g, l, t int32
	var n, o, p, U, V, W, X, Y, Z, aa, q, ab, ac, u, d, ad int32
	var v, ae, af, h, ag, ah, r, w, s, i, x, y, ai, aj, j, k int32
	var ak, al, z, am, A, an, B, ao, C, D, E, F, G, H, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	f = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	g = l0
	l = l1
	t = l2
	n = f
	o = f
	p = f
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	q = f
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	d = t
g:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(q == v) != 0 {
		goto h
	}
	h = o
i:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto j
	}
	r = base.B2i32(g <= 0)
k:
	if r != 0 {
		goto l
	}
	w = 1
m:
	if w != 0 {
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
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 24
	N = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = O
	l = T
	t = P
	n = Q
	o = R
	p = S
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = H
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
	m.StepsLeft = b
	return 0
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = aa
	goto e
f:
	ac = m.G0
	u = ac - 16
	m.G0 = u
	d = u
	goto g
h:
	m.StepsLeft = b - 1
	ae = Fn4776(m)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		C = g
		D = l
		E = n
		F = o
		G = p
		H = 0
		goto a
	}
	h = ae
	goto i
j:
	r = n
	goto k
l:
	w = ag
	goto m
n:
	s = g
	i = l
	x = r
	y = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = m.G1
	if ai == 0 {
		goto r
	}
	j = x
	k = y
s:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = j
u:
	an = m.G1
	if an == 0 {
		goto v
	}
w:
	goto o
r:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	j = d + 12
	k = d + 8
	goto s
t:
	m.StepsLeft = b - 1
	al = Fn4736(m, h, j, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	am = m.G1
	if am == z {
		C = s
		D = i
		E = j
		F = h
		G = k
		H = z
		goto a
	}
	A = al
	goto u
v:
	B = s - 1
	if B != 0 {
		s = B
		i = i + 4
		x = A
		y = k
		goto q
	}
	goto w
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn4848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, c, Q, R, S, T, U, V, k, s, g int32
	var t, u, v, W, X, Y, Z, aa, ab, ac, l, ad, w, ae, x, n int32
	var y, af, ag, o, p, ah, z, q, r, h, A, B, ai, C, e, i int32
	var aj, D, ak, E, al, am, j, an, F, ao, G, ap, H, aq, I, J int32
	var ar, as, at, au, av, aw, d, ax, ay, az int32
	f = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	k = l0
	s = l1
	g = l2
	t = f
	u = f
	v = f
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = f
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	o = t
	p = u
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	q = p
j:
	r = k
	h = s
	A = o
	B = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = m.G1
	if ai == 0 {
		goto l
	}
	e = A
	i = B
m:
	aj = m.G1
	D = 0
	if i&base.B2i32(aj == D) == D {
		goto n
	}
	G = e
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
a:
	aq = m.G1
	if aq == 0 {
		goto q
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
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = Q
	s = V
	g = R
	t = S
	u = T
	v = U
	goto d
b:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = J
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 24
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
	w = 0
	ae = m.G0
	x = 16
	n = ae - x
	m.G0 = n
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	af = *(*int32)(unsafe.Add(a, uint32(y+8)))
	m.StepsLeft = b - 1
	ag = Fn8557(m, af)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + x
	o = base.B2i32(ag != w)
	p = base.B2i32(k <= w)
	goto h
i:
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto r
	}
	z = 2750
s:
	q = z
	goto j
r:
	z = 2749
	goto s
l:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	e = C
	i = base.B2i32(C == g)
	goto m
n:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(l == E) != 0 {
		goto t
	}
	j = e
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	G = j
	goto o
t:
	m.StepsLeft = b - 1
	al = Fn6063(m, e, 8, 16857204, 3409)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		I = e
		J = 0
		goto b
	}
	j = al
	goto u
v:
	m.StepsLeft = b - 1
	Fn4703(m, j, q, 0)
	a = m.M
	b = m.StepsLeft
	F = 1
	ao = m.G1
	if ao == F {
		I = j
		J = F
		goto b
	}
	goto w
p:
	H = r - 1
	if H != 0 {
		r = H
		h = h + 4
		A = G
		B = i
		goto k
	}
	goto a
q:
	m.StepsLeft = b
	return g
}
func Fn4868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, av, aw, ax, ay, D, az, aA, aB, w, S, c, aC, aD, aE, aF int32
	var aG, aH, aI, d, aJ, aK, i, T, aL, U, V, aM, aN, aO, aP, aQ int32
	var E, aR, aS, aT, x, F, W, aU, aV, aW, aX, aY, aZ, a0, X, a1 int32
	var a2, G, a3, Y, a4, a5, Z, a6, a7, a8, a9, ba, bb, bc, H, bd int32
	var be, bf, aa, bg, I, bh, e, bi, j, bj, bk, bl, bm, bn, k, bo int32
	var bp, bq, br, bs, y, ab, ac, ad, ae, bt, bu, bv, bw, bx, by, bz int32
	var z, bA, bB, af, ag, ah, J, bC, bD, l, n, o, A, bE, ai, B int32
	var bF, aj, bG, bH, p, bI, ak, f, al, bJ, am, C, bK, bL, an, bM int32
	var g, bN, K, bO, ao, bP, bQ, L, bR, bS, ap, bT, N, O, P, Q int32
	var bU, bV, bW, bX, bY, bZ, q, b0, b1, b2, aq, ar, b3, r, b4, as int32
	var b5, b6, h, b7, b8, b9, at, ca, cb, cc, s, t, u, v, cd, ce int32
	var cf, cg, ch, ci, R, cj, ck, cl int32
	_ = ca
	au = m.G1
	if au == 2 {
		goto e
	}
	w = l0
	S = l1
	c = l2
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	d = 0
h:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	if i != 0 {
		goto k
	}
	T = 1
l:
	if T != 0 {
		goto m
	}
	e = w
n:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	r = i
p:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
	h = c
r:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 3) != 0 {
		goto s
	}
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(d == 4) != 0 {
		goto u
	}
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	w = az
	S = aA
	c = aB
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = v
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = u
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	m.StepsLeft = b
	return 0
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	d = aI
	goto h
i:
	i = S
	goto j
k:
	T = aJ
	goto l
m:
	aL = m.G1
	U = 0
	if base.B2i32(aL == U)|base.B2i32(d == U) != 0 {
		goto x
	}
	I = w
y:
	bh = m.G1
	if bh == 0 {
		goto z
	}
	e = I
	goto n
x:
	V = 0
	aM = m.G1
	if aM == 2 {
		goto A
	}
	x = 16777330
	F = 5
	W = V
B:
	aU = m.G1
	if aU == 2 {
		goto C
	}
	X = V
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	G = W
F:
	a3 = m.G1
	Y = 0
	if base.B2i32(a3 == Y)|base.B2i32(X == Y) != 0 {
		goto G
	}
	Z = x
H:
	a6 = m.G1
	if a6 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		s = w
		t = i
		u = c
		v = 0
		goto a
	}
	I = aa
	goto y
A:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	x = aR
	F = aS
	W = aT
	goto B
J:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = x
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	aa = 0
	goto c
C:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = a0
	goto D
E:
	a2 = *(*int32)(unsafe.Add(a, _consts[25]))
	G = a2
	goto F
G:
	m.StepsLeft = b - 1
	a4 = Fn7521(m, G, x, F, 2)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto J
	}
	Z = a4
	goto H
I:
	aa = Z
	goto c
z:
	m.StepsLeft = b
	return I
o:
	j = 0
	bj = m.G1
	if bj == 2 {
		goto K
	}
	y = 1
	ab = j
	ac = j
	ad = j
	ae = j
L:
	bt = m.G1
	if bt == 2 {
		goto M
	}
	z = j
N:
	bA = m.G1
	if bA == 0 {
		goto O
	}
	l = ab
	n = ac
	o = ad
	A = ae
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
	B = y
R:
	bF = m.G1
	aj = 0
	if base.B2i32(bF == aj)|base.B2i32(z == aj) != 0 {
		goto S
	}
	p = l
T:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	f = B
	al = p
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	C = al
X:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(z == 1) != 0 {
		goto Y
	}
	g = C
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	K = n
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(z == 2) != 0 {
		goto ac
	}
	L = f
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
af:
	ap = g
ag:
	bT = m.G1
	if bT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	b3 = m.G1
	if b3 == ar {
		s = e
		t = i
		u = c
		v = ar
		goto a
	}
	r = aq
	goto p
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = bo
	ab = bs
	ac = bp
	ad = bq
	ae = br
	goto L
b:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Q
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aq = 0
	goto d
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto N
O:
	bB = m.G0
	af = bB - 16
	m.G0 = af
	ag = y + 17
	ah = 24
	if uint32(ah) < uint32(ag) {
		goto ai
	}
	J = ah
aj:
	m.StepsLeft = b - 1
	bC = Fn4548(m, J)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, _consts[25]))
	l = base.B2i32(bC == 0)
	n = J
	o = af
	A = bD
	goto P
ai:
	J = ag
	goto aj
Q:
	if l != 0 {
		f = y
		al = l
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ai
	B = ai
	goto R
S:
	m.StepsLeft = b - 1
	bG = Fn4431(m, B, A, 5, n)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		N = B
		O = l
		P = n
		Q = 0
		goto b
	}
	p = bG
	goto T
U:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(p+16))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ak
	ap = p
	goto ag
W:
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am
	C = am
	goto X
Y:
	m.StepsLeft = b - 1
	bL = Fn4431(m, C, A, 8197, 24)
	a = m.M
	b = m.StepsLeft
	an = 1
	bM = m.G1
	if bM == an {
		N = f
		O = C
		P = n
		Q = an
		goto b
	}
	g = bL
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	K = g + 16
	goto ab
ac:
	ao = 1
	m.StepsLeft = b - 1
	bP = Fn4586(m, f, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == ao {
		N = f
		O = g
		P = K
		Q = 2
		goto b
	}
	L = bP
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(bS)
	goto af
ah:
	m.G0 = o + 16
	aq = ap
	goto d
q:
	as = 1
	m.StepsLeft = b - 1
	b5 = Fn7534(m, r, 16777390, as)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == as {
		s = e
		t = r
		u = c
		v = 2
		goto a
	}
	h = b5
	goto r
s:
	m.StepsLeft = b - 1
	Fn4703(m, e, 2752, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		s = e
		t = r
		u = h
		v = 3
		goto a
	}
	goto t
u:
	at = 1
	m.StepsLeft = b - 1
	ca = Fn7534(m, h, 16777334, at)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == at {
		s = e
		t = r
		u = h
		v = 4
		goto a
	}
	goto v
w:
	m.StepsLeft = b
	return h
}
func Fn4951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, c, d, e, K, L, N int32
	var O, P, Q, R, l, S, n, T, U, q, r, s, f, g, V, o int32
	var t, W, u, X, Y, Z, v, aa, w, ab, ac, x, h, i, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	j = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l1
	d = j
	e = j
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = j
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	n = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = n
	f = d
	g = e
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	h = f
	i = g
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	af = m.G1
	if af == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	d = J
	e = I
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	l = R
	goto f
g:
	n = l0
	goto h
i:
	if n != 0 {
		h = d
		i = e
		goto a
	}
	if c&3 != 0 {
		h = d
		i = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		h = d
		i = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	f = r
	g = q
	goto j
k:
	o = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17962220 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if t != 0 {
		o = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, f, 17962220)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = f
		A = g
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+20)))
	x = 1
	m.StepsLeft = b
	return ac<<(uint(x)%32) | x
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16884639)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
		z = h
		A = i
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5158(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aw, ax, ay, az, aA, x, aB, aC, aD, n, y, z, aE, aF, aG int32
	var aH, aI, aJ, aK, o, aL, W, A, aM, aN, aO, aP, aQ, g, aR, aS int32
	var aT, aU, aV, B, C, p, X, Y, aW, aX, aY, aZ, a0, a1, a2, Z int32
	var a3, a4, D, aa, a5, a6, a7, E, F, a8, ab, a9, ba, ac, bb, bc int32
	var bd, be, bf, bg, bh, h, bi, bj, bk, ad, bl, c, bm, ae, bn, af int32
	var bo, ag, d, G, bp, e, bq, br, bs, bt, bu, i, bv, bw, bx, by int32
	var bz, ah, ai, aj, H, q, bA, bB, bC, bD, bE, bF, bG, r, bH, bI int32
	var ak, bJ, bK, j, s, t, bL, al, bM, am, bN, bO, I, bP, u, bQ int32
	var an, v, bR, bS, ao, bT, k, bU, ap, aq, J, K, bV, bW, bX, ar int32
	var bY, as, bZ, L, N, O, P, b0, b1, b2, b3, b4, b5, l, b6, b7 int32
	var b8, at, au, b9, f, ca, av, Q, cb, cc, cd, ce, R, S, T, U int32
	var cf, cg, ch, ci, cj, ck, V, cl, cm, cn int32
	w = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	n = l0
	y = w
	z = w
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	o = w
i:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(o == W) != 0 {
		goto j
	}
	c = z
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	d = n
	G = y
m:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(o == 1) != 0 {
		goto n
	}
	f = G
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
	Q = d
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
s:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
a:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = aB
	y = aD
	z = aC
	goto g
b:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = U
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(V))) = R
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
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
	o = aK
	goto i
j:
	A = 0
	aM = m.G1
	if aM == 2 {
		goto v
	}
	B = n
	C = 44
	p = 17962820
	X = A
	Y = A
w:
	aW = m.G1
	if aW == 2 {
		goto x
	}
	Z = A
y:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	E = X
	F = Y
A:
	a8 = m.G1
	ab = 0
	if base.B2i32(a8 == ab)|base.B2i32(Z == ab) != 0 {
		goto B
	}
	ac = p
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bl = m.G1
	if bl == 1 {
		R = n
		S = y
		T = z
		U = 0
		goto b
	}
	c = ad
	goto k
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = aR
	C = aS
	p = aT
	X = aV
	Y = aU
	goto w
E:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	ad = 0
	goto d
x:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Z = a2
	goto y
z:
	a4 = m.G0
	D = a4 - 16
	m.G0 = D
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	E = a7
	F = D
	goto A
B:
	m.StepsLeft = b - 1
	a9 = Fn4443(m, E, B, C, p)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto E
	}
	ac = a9
	goto C
D:
	m.G0 = F + 16
	ad = ac
	goto d
l:
	ae = c + 20
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	af = bn & 1
	if af != 0 {
		goto F
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = bo
G:
	d = ag
	G = af
	goto m
F:
	ag = ae
	goto G
n:
	e = 0
	bq = m.G1
	if bq == 2 {
		goto H
	}
	ah = e
	ai = e
	aj = e
	H = e
	q = e
I:
	bA = m.G1
	if bA == 2 {
		goto J
	}
	r = e
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	j = ah
	s = ai
	t = aj
M:
	bL = m.G1
	if s != 0 {
		goto N
	}
	al = 1
O:
	if al != 0 {
		goto P
	}
	u = j
Q:
	bQ = m.G1
	if bQ == 0 {
		goto R
	}
	v = s
S:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	k = u
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	J = v
	K = q
W:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	ar = H
Y:
	bY = m.G1
	if bY == 0 {
		goto Z
	}
aa:
	as = k
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = 1
	b9 = m.G1
	if b9 == au {
		R = d
		S = G
		T = c
		U = au
		goto b
	}
	f = at
	goto o
H:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = bv
	ai = bw
	aj = bx
	H = bz
	q = by
	goto I
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = P
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	at = 0
	goto e
J:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	r = bG
	goto K
L:
	bI = m.G0
	ak = bI - 16
	m.G0 = ak
	bJ = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	bK = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	j = bJ
	s = base.B2i32(bK == 0)
	t = ak
	goto M
N:
	al = bL
	goto O
P:
	bM = m.G1
	am = 0
	if base.B2i32(bM == am)|base.B2i32(r == am) != 0 {
		goto ad
	}
	I = j
ae:
	bP = m.G1
	if bP == 0 {
		as = I
		goto ab
	}
	u = I
	goto Q
ad:
	m.StepsLeft = b - 1
	bN = Fn4432(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		L = j
		N = s
		O = q
		P = 0
		goto c
	}
	I = bN
	goto ae
R:
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	v = an
	goto S
T:
	m.StepsLeft = b - 1
	bS = Fn4431(m, v, u, 7, 24)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bT = m.G1
	if bT == ao {
		L = u
		N = v
		O = q
		P = ao
		goto c
	}
	k = bS
	goto U
V:
	ap = k + 20
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = k + 12
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	J = ap
	K = aq
	goto W
X:
	m.StepsLeft = b - 1
	bW = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		L = k
		N = J
		O = K
		P = 2
		goto c
	}
	ar = bW
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ar
	goto aa
ac:
	m.G0 = t + 16
	at = as
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	av = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = av
	Q = base.B2i32(f == av)
	goto q
r:
	if Q != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn4436(m, c, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		R = Q
		S = f
		T = c
		U = 2
		goto b
	}
	goto a
u:
	m.StepsLeft = b
	return c
}
func Fn5184(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aF, aG, aH, aI, aJ, A, aK, aL, aM, h, ac, ad, aN, aO, aP int32
	var aQ, aR, aS, aT, q, aU, ae, aV, af, aW, B, r, aX, ag, aY, aZ int32
	var ah, a0, a1, ai, s, f, a2, a3, a4, C, aj, a5, ak, a6, a7, al int32
	var a8, am, D, an, a9, ba, t, u, bb, i, bc, bd, be, bf, bg, d int32
	var bh, bi, bj, bk, bl, bm, bn, bo, E, F, G, H, I, ao, ap, aq int32
	var bp, bq, br, bs, bt, bu, bv, ar, bw, bx, J, K, by, bz, as, v int32
	var L, N, O, bA, at, bB, bC, au, bD, bE, bF, bG, bH, bI, bJ, e int32
	var bK, bL, bM, av, aw, bN, P, bO, Q, ax, bP, ay, bQ, bR, bS, bT int32
	var bU, az, bV, bW, c, aA, bX, bY, bZ, b0, b1, b2, b3, g, b4, n int32
	var b5, R, w, b6, aB, S, b7, aC, b8, b9, o, ca, x, cb, aD, cc int32
	var cd, p, ce, cf, cg, T, ch, ci, y, cj, ck, cl, U, V, cm, cn int32
	var co, cp, W, cq, cr, cs, j, k, l, ct, cu, cv, cw, cx, cy, aE int32
	var cz, cA, cB, cC, cD, X, Y, Z, aa, cE, cF, cG, cH, cI, cJ, ab int32
	var cK, cL, cM int32
	z = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	h = l0
	ac = z
	ad = z
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	q = z
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	B = ac
	r = ad
l:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(q == ag) != 0 {
		goto m
	}
	ah = B
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	s = ah
	f = r
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	t = h
	u = s
r:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	P = t
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	Q = P
	ax = u
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
x:
	cD = m.G1
	if cD == 0 {
		goto y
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
	A = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = aK
	ac = aM
	ad = aL
	goto h
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aa
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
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
	q = aT
	goto j
k:
	ae = h + 20
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV + 42
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aW)
	B = af
	r = ae
	goto l
m:
	m.StepsLeft = b - 1
	aY = Fn5062(m, h)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		X = h
		Y = B
		Z = r
		aa = 0
		goto b
	}
	ah = aY
	goto n
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	s = base.B2i32(ai == 0)
	f = ai
	goto p
q:
	if s != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3&31 == 11 {
		Q = h
		ax = s
		goto v
	}
d:
	a4 = m.G0
	C = a4 - 16
	m.G0 = C
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aj
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	ak = Fn8574(m, a5)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto z
	}
	al = 0
A:
	m.G0 = C + 16
	a8 = m.G0
	am = 16
	D = a8 - am
	m.G0 = D
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = an
	a9 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	ba = Fn8556(m, a9)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + am
	t = al
	u = base.B2i32(ba != 0)
	goto r
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	al = a7
	goto A
s:
	i = 0
	bc = m.G1
	if bc == 2 {
		goto B
	}
	E = f
	F = t
	G = i
	H = i
	I = u
	ao = i
	ap = i
	aq = i
C:
	bp = m.G1
	if bp == 2 {
		goto D
	}
	ar = i
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	v = I
	L = ao
	N = ap
	O = aq
G:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(ar == at) != 0 {
		goto H
	}
	au = v
I:
	bD = m.G1
	if bD == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	bN = m.G1
	if bN == aw {
		X = t
		Y = u
		Z = f
		aa = aw
		goto b
	}
	P = av
	goto t
B:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 32
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = bh
	F = bi
	G = bj
	H = bk
	I = bl
	ao = bo
	ap = bm
	aq = bn
	goto C
K:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = L
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 32
	av = 0
	goto e
D:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ar = bv
	goto E
F:
	bx = m.G0
	J = bx - 16
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	by = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	if I != 0 {
		goto L
	}
	as = 0
M:
	v = as
	L = bz
	N = J
	O = K
	goto G
L:
	as = 3
	goto M
H:
	m.StepsLeft = b - 1
	bB = Fn8737(m, O, E, F, G, H, v, L)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto K
	}
	au = bB
	goto I
J:
	m.G0 = N + 16
	av = au
	goto e
u:
	m.StepsLeft = b
	return P
w:
	ay = 0
	bQ = m.G1
	if bQ == 2 {
		goto N
	}
	c = f
	aA = ay
O:
	bX = m.G1
	if bX == 2 {
		goto P
	}
	g = ay
Q:
	b4 = m.G1
	if b4 != 0 {
		goto R
	}
	n = base.B2i32(c == 0)
S:
	b5 = m.G1
	if b5 == 0 {
		goto T
	}
	w = n
U:
	b6 = m.G1
	if w != 0 {
		goto V
	}
	aB = 1
W:
	S = 0
	b7 = m.G1
	if base.B2i32(b7 == S)|base.B2i32(g == S) != 0 {
		goto X
	}
	aC = S
Y:
	if aC != 0 {
		goto Z
	}
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	x = w
ac:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 1) != 0 {
		goto ad
	}
ae:
	cd = m.G1
	if cd == 0 {
		goto f
	}
	p = x
c:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
ag:
	cg = m.G1
	if cg == 0 {
		goto ah
	}
	T = p
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	y = c
ak:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	U = y
	V = T
ao:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 4) != 0 {
		goto ap
	}
aq:
	co = m.G1
	if co == 0 {
		goto ar
	}
	W = U
as:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 5) != 0 {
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
f:
	cC = m.G1
	if cC == 1 {
		X = Q
		Y = ax
		Z = f
		aa = 2
		goto b
	}
	goto x
N:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	bW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = bV
	aA = bW
	goto O
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = l
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = j
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = k
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	goto f
P:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto Q
R:
	n = aA
	goto S
T:
	if n != 0 {
		p = n
		goto c
	}
	if c&3 != 0 {
		p = n
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&2048 != 0 {
		p = R
		goto c
	}
	w = base.B2i32(R&16415 != 16389)
	goto U
V:
	aB = b6
	goto W
X:
	aC = aB
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = c
		k = w
		l = 0
		goto a
	}
	goto aa
ab:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o == 0 {
		T = o
		goto ai
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ca < 0 {
		U = c
		V = o
		goto ao
	}
	x = o
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5031(m, x)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cc = m.G1
	if cc == aD {
		j = c
		k = x
		l = aD
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4072(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = c
		k = p
		l = 2
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ci = *(*int32)(unsafe.Add(a, _consts[15]))
	y = ci
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3962(m, y, 16848051, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = y
		k = T
		l = 3
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn8057(m)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		j = U
		k = V
		l = 4
		goto a
	}
	goto aq
ar:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	W = cp
	goto as
at:
	m.StepsLeft = b - 1
	Fn3962(m, W, 17962768, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		j = W
		k = V
		l = 5
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b
	return Q
}
func Fn5247(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, R, S, T, U, V, e, W, X, Y, Z, aa, ab, b, x, y int32
	var z, A, B, ac, ad, ae, af, ag, ah, ai, C, aj, ak, D, al, E int32
	var am, an, p, i, q, r, s, ao, F, G, ap, aq, ar, as, at, j int32
	var au, av, aw, ax, t, u, v, H, ay, az, aA, aB, aC, aD, aE, I int32
	var aF, aG, f, w, k, l, aH, J, K, aI, aJ, n, aK, L, aL, N int32
	var aM, aN, aO, aP, aQ, aR, o, aS, aT, aU, O, aV, h, aW, P, Q int32
	var aX, aY, aZ, a0, a1, a2, a3, g, a4, a5, a6 int32
	d = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	b = l0
	x = d
	y = d
	z = d
	A = d
	B = d
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	C = d
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	p = x
	i = y
	q = z
	r = A
	s = B
g:
	ao = m.G1
	F = 0
	if base.B2i32(ao == F)|base.B2i32(C == F) != 0 {
		goto h
	}
	h = i
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = W
	x = ab
	y = X
	z = Y
	A = Z
	B = aa
	goto c
k:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = c
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	C = ai
	goto e
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b+32)))
	D = b + 36
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = b + 40
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = am
	i = an
	q = E
	r = D
	s = ak + al
	goto g
h:
	G = 0
	ap = m.G1
	if ap == 2 {
		goto l
	}
	t = i
	u = s
	v = p
	H = G
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	I = G
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	w = u
	k = v
	l = H
q:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(I == J) != 0 {
		goto r
	}
	n = k
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = m.G1
	if aV == 1 {
		goto k
	}
	h = O
	goto i
l:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = au
	u = av
	v = aw
	H = ax
	goto m
u:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	O = 0
	goto a
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = aE
	goto o
p:
	aG = m.G0
	f = aG - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	w = f + 8
	k = f + 4
	l = f
	goto q
r:
	K = 1
	m.StepsLeft = c - 1
	aI = Fn9683(m, t, w, K, k)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == K {
		goto u
	}
	n = aI
	goto s
t:
	if n != 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = aL
w:
	m.G0 = l + 16
	O = N
	goto a
v:
	if n == 76 {
		goto x
	}
	L = n
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = L
	N = -1
	goto w
x:
	L = 8
	goto y
j:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P <= h {
		goto z
	}
	if 0 <= h {
		goto A
	}
B:
	m.StepsLeft = c
	return -1
z:
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	m.StepsLeft = c
	return 0
A:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = P - h
	Q = b + 36
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = h + aX
	*(*int32)(unsafe.Add(a, _consts[4])) = 6
	goto B
}
func Fn5264(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, J, K, L, N, O, h, P, Q, R, S, o, i, p, q, T int32
	var U, V, W, X, Y, Z, r, aa, u, ab, ac, ad, ae, af, v, ag int32
	var ah, j, s, ai, aj, ak, al, am, an, ao, ap, w, aq, ar, x, as int32
	var at, au, av, aw, ax, ay, y, az, aA, aB, z, aC, b, aD, d, aE int32
	var e, aF, A, aG, k, f, g, B, C, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, t, aP, aQ, aR, aS, aT, aU, aV, aW, D, aX, aY, aZ, a0, a1 int32
	var a2, a3, E, a4, a5, a6, a7, a8, F, a9, ba, bb, G, H, I, bc int32
	var bd, be, bf, bg, bh, l, bi, bj, bk int32
	var bl, bm int64
	n = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	o = l0
	i = l1
	p = n
	q = n
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	r = n
g:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(r == u) != 0 {
		goto h
	}
	b = p
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	d = base.B2i32(b == 0)
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	B = b
	C = d
m:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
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
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = P
	i = S
	p = Q
	q = R
	goto e
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = I
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = c
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = Z
	goto g
h:
	ab = m.G1
	if ab == 2 {
		goto s
	}
	j = i
	s = 3601
t:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto u
	}
	w = 0
v:
	if base.B2i32(ai == 0)|base.B2i32(w == 0) != 0 {
		goto w
	}
	x = j
x:
	as = m.G1
	if as == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = m.G1
	if aC == 1 {
		G = p
		H = q
		I = 0
		goto b
	}
	b = z
	goto i
s:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = ag
	s = ah
	goto t
z:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 8
	z = 0
	goto c
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = ap
	goto v
w:
	m.StepsLeft = c - 1
	aq = Fn8454(m, j, s, 2)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto z
	}
	x = aq
	goto x
y:
	z = x
	goto c
j:
	d = q
	goto k
l:
	if d != 0 {
		f = b
		g = d
		goto a
	}
	if b&3 != 0 {
		f = b
		g = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e&31 != 5 {
		f = b
		g = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aF != 13 {
		f = b
		g = e
		goto a
	}
	A = b + 16
	if e&8192 != 0 {
		goto A
	}
	k = A
B:
	bl = *(*int64)(unsafe.Add(a, uint32(k)))
	bm = *(*int64)(unsafe.Add(a, uint32(k+5)))
	if bl^8295740900507610211|(bm^7881692365129457764) == 0 {
		goto q
	}
	f = k
	g = e
a:
	B = f
	C = g
	goto m
A:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	k = aG
	goto B
n:
	aI = m.G1
	if aI == 2 {
		goto C
	}
	t = i
D:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto E
	}
	D = 0
F:
	if base.B2i32(aP == 0)|base.B2i32(D == 0) != 0 {
		goto G
	}
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
J:
	F = 1
	a9 = m.G1
	if a9 == F {
		G = B
		H = C
		I = F
		goto b
	}
	goto o
C:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	t = aO
	goto D
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + E
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + E
	goto J
E:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	D = aW
	goto F
G:
	m.StepsLeft = c - 1
	Fn4103(m, t, 6, 10)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = c
	return o
}
func Fn5324(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, i, j, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17962992 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962992)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ab != 0 {
		goto x
	}
	x = 6
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 0
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5325(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17962992 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962992)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b
	return (0 - aa&1) & 6
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5326(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17962992 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962992)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b
	return aa << 30 >> 31 & 6
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5327(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17962992 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962992)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b
	return aa << 29 >> 31 & 6
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17962992 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962992)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b
	return aa << 28 >> 31 & 6
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5330(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 17962992 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 17962992)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	m.StepsLeft = b
	return aa << 25 >> 31 & 6
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, s, J, d, ae, aN int32
	var aO, aP, aQ, aR, aS, aT, t, aU, aV, af, aW, e, f, aX, ag, aY int32
	var aZ, ah, a0, u, a1, v, a2, a3, a4, a5, a6, w, a7, a8, a9, ba int32
	var c, j, ai, k, bb, bc, bd, be, bf, bg, bh, l, bi, g, bj, bk int32
	var aj, ak, K, x, n, bl, y, L, N, bm, al, bn, bo, am, bp, an int32
	var ao, bq, ap, z, O, br, bs, aq, bt, A, bu, P, Q, o, p, q int32
	var bv, bw, bx, ar, as, at, by, bz, R, bA, bB, bC, B, C, D, E int32
	var F, bD, bE, bF, bG, bH, bI, G, bJ, bK, bL, au, av, bM, S, bN int32
	var T, bO, bP, bQ, bR, bS, h, bT, bU, bV, bW, bX, bY, U, V, W int32
	var H, aw, ax, bZ, b0, b1, b2, b3, b4, b5, ay, b6, b7, X, az, Y int32
	var Z, b8, aA, b9, ca, aB, cb, cc, cd, ce, cf, cg, ch, i, ci, cj int32
	var ck, aC, cl, aD, cm, aa, ab, ac, cn, co, cp, cq, cr, cs, I, ct int32
	var cu, cv int32
	ad = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	s = l0
	J = l1
	d = l2
	ae = ad
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	t = ad
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	e = J
	f = ae
k:
	aX = m.G1
	ag = 0
	if base.B2i32(aX == ag)|base.B2i32(t == ag) != 0 {
		goto l
	}
	ah = s
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	u = ah
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
	S = e
q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(t == 2) != 0 {
		goto r
	}
	aD = d
s:
	cm = m.G1
	if cm == 0 {
		goto t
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
	s = aJ
	J = aM
	d = aK
	ae = aL
	goto g
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = f
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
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
	t = aT
	goto i
j:
	aV = m.G0
	af = aV - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(d+8))) = J
	*(*int32)(unsafe.Add(a, uint32(d+4))) = s
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aW
	f = af
	goto k
l:
	m.StepsLeft = b - 1
	aY = Fn5302(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		aa = s
		ab = e
		ac = 0
		goto b
	}
	ah = aY
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 3082
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	u = f + 4
	goto o
p:
	v = 0
	a2 = m.G1
	if a2 == 2 {
		goto u
	}
	c = e
	j = v
	ai = v
	k = v
v:
	bb = m.G1
	if bb == 2 {
		goto w
	}
	l = v
x:
	bi = m.G1
	if bi != 0 {
		goto y
	}
	g = base.B2i32(c == 0)
z:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	K = j
	x = g
	n = k
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
	N = K
D:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(l == al) != 0 {
		goto E
	}
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	am = N
H:
	bp = m.G1
	if bp == 0 {
		goto I
	}
	z = am
	O = x
J:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto K
	}
	A = O
L:
	bu = m.G1
	if bu == 0 {
		goto M
	}
	o = z
	p = A
	q = n
c:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 2) != 0 {
		goto N
	}
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	ar = o
	as = p
	at = q
Q:
	by = m.G1
	if by == 0 {
		goto R
	}
	R = c
S:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = 1
	bM = m.G1
	if bM == av {
		aa = u
		ab = e
		ac = av
		goto b
	}
	S = au
	goto q
u:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = a7
	j = a8
	ai = ba
	k = a9
	goto v
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = F
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(G))) = B
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	au = 0
	goto d
w:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	l = bh
	goto x
y:
	g = ai
	goto z
A:
	if g != 0 {
		o = j
		p = g
		q = k
		goto c
	}
	if c&3 != 0 {
		o = j
		p = g
		q = k
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		o = j
		p = g
		q = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	K = ak
	x = ak
	n = aj
	goto B
C:
	y = K
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 17962992 {
		am = y
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if L != 0 {
		y = L
		goto W
	}
	N = L
	goto D
E:
	m.StepsLeft = b - 1
	Fn3988(m, x, 17962992)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		B = c
		C = N
		D = x
		E = n
		F = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	an = c + 20
	ao = n & 1
	if ao != 0 {
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = bq
Y:
	z = ap
	O = ao
	goto J
X:
	ap = an
	goto Y
K:
	m.StepsLeft = b - 1
	bs = Fn5290(m, z)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bt = m.G1
	if bt == aq {
		B = c
		C = z
		D = O
		E = n
		F = aq
		goto a
	}
	A = bs
	goto L
M:
	P = A + 16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == -1 {
		ar = P
		as = A
		at = Q
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	au = c
	goto d
N:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16829635)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		B = c
		C = o
		D = p
		E = q
		F = 2
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	R = bz
	goto S
T:
	m.StepsLeft = b - 1
	Fn3962(m, R, 16983483, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		B = R
		C = ar
		D = as
		E = at
		F = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	T = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	U = 3083
	V = u
	W = 3012
	H = S
	aw = T
	ax = T
aa:
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	ay = T
ac:
	b6 = m.G1
	if b6 == 0 {
		goto ad
	}
	Y = aw
	Z = ax
ae:
	b8 = m.G1
	aA = 0
	if base.B2i32(b8 == aA)|base.B2i32(ay == aA) != 0 {
		goto af
	}
	aB = H
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cl = m.G1
	if cl == 1 {
		aa = u
		ab = S
		ac = 2
		goto b
	}
	aD = aC
	goto s
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = bT
	V = bU
	W = bV
	H = bW
	aw = bY
	ax = bX
	goto aa
ai:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Y
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	aC = 0
	goto e
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ay = b5
	goto ac
ad:
	b7 = m.G0
	X = b7 - 16
	m.G0 = X
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = az
	Y = az
	Z = X
	goto ae
af:
	m.StepsLeft = b - 1
	b9 = Fn4118(m, Y, U, V, W, H)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ai
	}
	aB = b9
	goto ag
ah:
	m.G0 = Z + 16
	aC = aB
	goto e
t:
	m.G0 = f + 16
	m.StepsLeft = b
	return aD
}
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, A, B, C, e, D, E, F, G, c, f, g, h, H, I int32
	var J, K, L, N, O, l, P, Q, o, R, S, p, i, T, q, n int32
	var U, V, d, W, r, s, j, X, Y, t, Z, u, v, aa, w, x int32
	var ab, ac, ad, ae, af, ag, k, ah, ai, aj int32
	y = m.G1
	if y == 2 {
		goto b
	}
	c = l0
	f = l1
	g = l2
	h = l3
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	l = 0
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	i = g
g:
	T = m.G1
	q = 0
	if base.B2i32(T == q)|base.B2i32(l == q) != 0 {
		goto h
	}
	d = i
i:
	W = m.G1
	if W == 0 {
		goto j
	}
	j = d
k:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	u = j
m:
	v = u
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = D
	f = E
	g = F
	h = G
	goto c
a:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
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
	l = O
	goto e
f:
	if g != 0 {
		j = g
		goto k
	}
	if h != 0 {
		v = 1
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	if o != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+36)))
	p = S
q:
	i = p
	goto g
p:
	p = o
	goto q
h:
	n = 0
	m.StepsLeft = b - 1
	U = Fn5383(m, c, i, -1, 14, n, n)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		w = i
		x = n
		goto a
	}
	d = U
	goto i
j:
	r = f + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(s+4))) = d
	m.StepsLeft = b
	return 1
l:
	m.StepsLeft = b - 1
	Y = Fn5390(m, c, f, j, h)
	a = m.M
	b = m.StepsLeft
	t = 1
	Z = m.G1
	if Z == t {
		w = j
		x = t
		goto a
	}
	u = Y
	goto m
o:
	m.StepsLeft = b
	return v
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, E, F, G, H, I, b, J, K, L, N, O, P, Q, R, S int32
	var g, i, j, k, l, n, t, u, v, T, U, V, W, X, Y, Z int32
	var w, aa, x, ab, y, o, ac, ad, e, z, ae, A, af, p, ag, ah int32
	var B, h, q, r, s, ai, C, aj, ak, D, al, am, an, ao, ap, aq int32
	var ar, c, as, at, au int32
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	g = l0
	i = l1
	j = l2
	k = l3
	l = l4
	n = l5
	t = f
	u = f
	v = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	w = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	h = g
	q = t
	r = u
	s = v
h:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(w == C) != 0 {
		goto i
	}
	D = h
j:
	al = m.G1
	if al == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 36
	I = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = J
	i = K
	j = L
	k = N
	l = O
	n = P
	t = S
	u = Q
	v = R
	goto d
l:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 36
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
	w = Z
	goto f
g:
	x = g + 8
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(ab+76)))
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o+84))))
	if ad&64 != 0 {
		p = 2
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(o+28)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	if z&31 == 5 {
		p = e
		goto a
	}
b:
	if z&8192 != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+20)))
	A = ae
n:
	af = *(*int32)(unsafe.Add(a, uint32(A+4)))
	p = af
a:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+100)))
	if y != 0 {
		goto o
	}
	B = 0
p:
	h = p
	q = ac
	r = B
	s = ah
	goto h
m:
	A = e + 12
	goto n
o:
	B = y + 1
	goto p
i:
	m.StepsLeft = d - 1
	aj = Fn5633(m, i, j, q, h, n, k, r, l, s)
	a = m.M
	d = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto l
	}
	D = aj
	goto j
k:
	m.StepsLeft = d
	return D
}
func Fn5662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, N, O, P, Q, v, R, S, e, p, T, U, V, W, X int32
	var Y, Z, d, aa, w, ab, ac, c, ad, q, ae, af, ag, ah, x, f int32
	var ai, aj, g, ak, y, al, am, r, an, s, ao, ap, aq, ar, as, z int32
	var at, au, A, B, av, aw, ax, ay, az, aA, aB, C, aC, aD, D, aE int32
	var h, i, aF, aG, E, j, aH, F, aI, aJ, G, t, aK, aL, aM, aN int32
	var aO, aP, aQ, H, aR, aS, aT, I, aU, k, aV, aW, aX, J, aY, l int32
	var n, o, aZ, a0, a1, a2, a3, a4, K, a5, a6, a7 int32
	u = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	e = l0
	p = u
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	d = u
g:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(d == w) != 0 {
		goto h
	}
	c = p
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	f = e
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	g = f
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	r = g
q:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	k = r
s:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
	J = k
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = R
	p = S
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = o
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 8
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
	m.StepsLeft = b - 1
	ab = Fn5632(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		l = e
		n = p
		o = 0
		goto a
	}
	c = ab
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q+86))))
	if ae&128 == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q+80)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	x = ah
x:
	f = x
	goto k
w:
	af = *(*int32)(unsafe.Add(a, uint32(q+88)))
	x = af & 8191
	goto x
l:
	if f != 0 {
		r = f
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, _consts[35]))
	g = aj
	goto m
n:
	m.StepsLeft = b - 1
	Fn3962(m, g, 16888938, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	al = m.G1
	if al == y {
		l = g
		n = c
		o = y
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	s = 0
	ao = m.G1
	if ao == 2 {
		goto y
	}
	A = s
	B = s
z:
	av = m.G1
	if av == 2 {
		goto A
	}
	C = s
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	h = A
	i = B
D:
	aF = m.G1
	if aF == 0 {
		goto E
	}
	j = h
F:
	aH = m.G1
	F = 0
	if base.B2i32(aH == F)|base.B2i32(C == F) != 0 {
		goto G
	}
	G = j
H:
	t = G
b:
	aK = m.G1
	if aK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = m.G1
	if aU == 1 {
		l = r
		n = c
		o = 2
		goto a
	}
	k = I
	goto s
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	au = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = at
	B = au
	goto z
J:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 8
	I = 0
	goto c
A:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	C = aB
	goto B
C:
	aD = m.G0
	D = aD - 16
	m.G0 = D
	aE = *(*int32)(unsafe.Add(a, _consts[49]))
	h = aE
	i = D
	goto D
E:
	if h == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, _consts[50]))
	if aG == 0 {
		t = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	j = E
	goto F
K:
	t = 18715472
	goto b
G:
	m.StepsLeft = b - 1
	aI = Fn8833(m, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto J
	}
	G = aI
	goto H
I:
	m.G0 = i + 16
	I = t
	goto c
t:
	m.StepsLeft = b - 1
	aW = Fn8829(m, c, k)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		l = k
		n = c
		o = 3
		goto a
	}
	J = aW
	goto u
v:
	m.StepsLeft = b
	return J
}
func Fn5680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, K, L, N, O, P, p, Q, R, S, y, k, q, T, c, U int32
	var V, W, X, Y, Z, aa, d, ab, z, ac, ad, e, ae, af, A, B int32
	var ag, ah, C, ai, f, aj, l, ak, al, am, an, ao, r, ap, aq, ar int32
	var n, s, D, as, at, au, av, aw, ax, ay, E, az, aA, t, aB, F int32
	var G, aC, aD, H, aE, aF, aG, aH, aI, aJ, aK, u, aL, aM, aN, I int32
	var aO, o, aP, aQ, aR, g, aS, aT, v, aU, aV, aW, J, aX, h, i int32
	var j, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6 int32
	_ = aV
	x = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	y = l0
	k = l1
	q = x
d:
	T = m.G1
	if T != 0 {
		goto e
	}
	c = 2
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	d = x
h:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(d == z) != 0 {
		goto i
	}
	e = k
j:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto k
	}
	A = base.B2i32(e == 2)
l:
	if A != 0 {
		goto m
	}
	B = 1
n:
	if B != 0 {
		goto o
	}
	J = c
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = Q
	k = S
	q = R
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	m.StepsLeft = b
	return 0
e:
	c = y
	goto f
g:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	d = aa
	goto h
i:
	m.StepsLeft = b - 1
	ac = Fn5681(m, c, k)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		h = c
		i = k
		j = 0
		goto a
	}
	e = ac
	goto j
k:
	A = q
	goto l
m:
	B = ae
	goto n
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	f = c
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	o = e
u:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
	g = f
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	v = o
y:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto z
	}
A:
	J = g
	goto p
r:
	m.StepsLeft = b - 1
	ah = Fn5632(m, e)
	a = m.M
	b = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		h = c
		i = e
		j = C
		goto a
	}
	f = ah
	goto s
t:
	l = 0
	ak = m.G1
	if ak == 2 {
		goto B
	}
	n = l
	s = l
	D = l
C:
	as = m.G1
	if as == 2 {
		goto D
	}
	E = l
E:
	az = m.G1
	if az == 0 {
		goto F
	}
	t = D
G:
	aB = m.G1
	F = 0
	if base.B2i32(aB == F)|base.B2i32(E == F) != 0 {
		goto H
	}
	H = n
I:
	aE = m.G1
	if aE == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		h = f
		i = e
		j = 2
		goto a
	}
	o = I
	goto u
B:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = ap
	s = aq
	D = ar
	goto C
K:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = G
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	I = 0
	goto b
D:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = ay
	goto E
F:
	aA = *(*int32)(unsafe.Add(a, _consts[25]))
	t = aA
	goto G
H:
	G = 0
	m.StepsLeft = b - 1
	aC = Fn7521(m, t, n, s, G)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto K
	}
	H = aC
	goto I
J:
	I = H
	goto b
v:
	m.StepsLeft = b - 1
	aQ = Fn5648(m, f, o)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = f
		i = o
		j = 3
		goto a
	}
	g = aQ
	goto w
x:
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	v = aT
	goto y
z:
	m.StepsLeft = b - 1
	aV = Fn7497(m, g, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		h = g
		i = v
		j = 4
		goto a
	}
	goto A
q:
	m.StepsLeft = b
	return J
}
func Fn5764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, W, X, Y, Z, h, aa, ab, ac, ad, ae, d, n, r, B int32
	var C, af, ag, ah, ai, aj, ak, al, D, am, an, s, E, f, F, g int32
	var ao, t, G, H, I, i, u, v, ap, J, w, aq, ar, as, at, au int32
	var o, av, aw, ax, ay, c, j, p, K, az, aA, aB, aC, aD, aE, aF int32
	var x, aG, aH, L, e, N, aI, aJ, aK, aL, aM, aN, O, P, aO, aP int32
	var aQ, y, aR, z, aS, aT, Q, R, aU, aV, aW, aX, aY, aZ, q, a0 int32
	var a1, a2, a3, a4, S, T, A, a5, a6, a7, a8, a9, ba, bb, k, bc int32
	var bd, be int32
	var U int64
	l = 0
	V = m.G1
	if V == 2 {
		goto h
	}
	d = l0
	n = l1
	r = l2
	B = l
	C = l
i:
	af = m.G1
	if af == 2 {
		goto j
	}
	D = l
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	f = B
	F = l
	g = C
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	u = n
	v = f
o:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(D == J) != 0 {
		goto p
	}
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	T = v
s:
	A = T
c:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = aa
	n = ab
	r = ac
	B = ae
	C = ad
	goto i
u:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	m.StepsLeft = b
	return 0
j:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	D = al
	goto k
l:
	an = m.G0
	s = an - 16
	m.G0 = s
	E = base.B2i32(n != 2)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	f = E
	F = base.B2i32(d == 0)
	g = s
	goto m
n:
	if F != 0 {
		i = f
		goto b
	}
	if d&3 != 0 {
		i = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	switch t&31 - 1 {
	case 0, 1, 2:
		A = f
		goto c
	default:
		i = f
	case 7:
		goto v
	}
b:
	u = g + 12
	v = i
	goto o
v:
	G = base.B2i32(t&8192 == 0)
	if t&8192 == 0 {
		i = G
		goto b
	}
	H = 2
	if n != H {
		goto w
	}
	I = 1
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	i = G
	goto b
w:
	I = H
	goto x
p:
	w = 0
	aq = m.G1
	if aq == 2 {
		goto y
	}
	c = d
	j = 3218
	p = u
	K = w
z:
	az = m.G1
	if az == 2 {
		goto A
	}
	x = w
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	e = K
	N = w
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
F:
	aN = m.G1
	O = 0
	if base.B2i32(aN == O)|base.B2i32(x == O) != 0 {
		goto G
	}
H:
	aP = m.G1
	if aP == 0 {
		goto d
	}
e:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	y = j
J:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(x == 1) != 0 {
		goto K
	}
d:
	aT = m.G1
	if aT == 0 {
		goto L
	}
f:
	a3 = m.G1
	if a3 == 1 {
		goto u
	}
	goto q
y:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = av
	j = aw
	p = ax
	K = ay
	goto z
g:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = R
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	goto f
A:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto B
C:
	aH = m.G0
	L = aH - 16
	m.G0 = L
	e = L
	N = base.B2i32(c == 0)
	goto D
E:
	if N != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&30 != 2 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if U == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aM = Fn3369(m, U)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto e
	}
a:
	goto F
M:
	aK = *(*int32)(unsafe.Add(a, _consts[36]))
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn6607(m)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto a
	}
	goto e
G:
	P = 1
	m.StepsLeft = b - 1
	Fn8462(m, c, j, p, P)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == P {
		Q = j
		R = 0
		goto g
	}
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	y = e + 4
	goto J
K:
	z = 1
	m.StepsLeft = b - 1
	Fn8462(m, c, 4649, y, z)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == z {
		Q = y
		R = z
		goto g
	}
	goto d
L:
	m.G0 = e + 16
	goto f
r:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		T = S
		goto s
	}
	A = 0
	goto c
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return A
}
func Fn5847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, as, at, au, av, aw, p, ax, ay, az, c, q, I, aA, aB, aC int32
	var aD, aE, aF, aG, r, aH, J, g, K, aI, s, aJ, L, N, t, aK int32
	var O, u, aL, aM, aN, aO, aP, v, aQ, aR, aS, k, e, P, aT, aU int32
	var aV, aW, aX, aY, aZ, Q, a0, a1, R, f, a2, S, a3, a4, d, a5 int32
	var T, U, a6, a7, w, V, l, x, h, y, W, X, a8, z, a9, Y int32
	var A, ba, bb, bc, bd, be, bf, B, bg, bh, bi, Z, bj, C, bk, aa int32
	var D, bl, ab, bm, bn, bo, bp, bq, ac, br, bs, i, E, bt, bu, bv int32
	var bw, bx, by, bz, F, bA, ad, bB, bC, j, bD, bE, ae, bF, G, bG int32
	var af, bH, bI, ag, ah, ai, bJ, bK, bL, bM, bN, bO, aj, bP, bQ, bR int32
	var ak, al, bS, am, an, ao, bT, ap, n, bU, aq, ar, bV, bW, bX, bY int32
	var bZ, b0, H, b1, b2, b3 int32
	o = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	c = l0
	q = l1
	I = o
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	r = o
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	g = I
	K = o
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	t = g
n:
	aK = m.G1
	O = 0
	if base.B2i32(aK == O)|base.B2i32(r == O) != 0 {
		goto o
	}
	C = t
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	D = C
r:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	am = c
t:
	an = am
	ao = D
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	ap = ao
w:
	n = ap
a:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+4))
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = ax
	q = ay
	I = az
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ar
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aq
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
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
	r = aG
	goto j
k:
	J = 1
	g = J
	K = base.B2i32(c&J == 0)
	goto l
m:
	if K == 0 {
		goto y
	}
	if c == 0 {
		n = g
		goto a
	}
	if c&2 != 0 {
		n = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&31 != 10 {
		n = g
		goto a
	}
	N = L & 8192
	if N == 0 {
		goto z
	}
	t = N
	goto n
y:
	s = c >> 1
	aJ = base.B2i32(0 <= s)
	if 0 <= s {
		an = s
		ao = aJ
		goto u
	}
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b
	return 2
o:
	u = 0
	aL = m.G1
	if aL == 2 {
		goto A
	}
	k = c
	e = u
	P = u
B:
	aT = m.G1
	if aT == 2 {
		goto C
	}
	Q = u
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	f = P
F:
	a2 = m.G1
	S = 0
	if base.B2i32(a2 == S)|base.B2i32(Q == S) != 0 {
		goto G
	}
	d = k
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		aq = t
		ar = 0
		goto b
	}
	C = Z
	goto p
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = aQ
	e = aS
	P = aR
	goto B
J:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	Z = 0
	goto c
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	Q = aZ
	goto D
E:
	a1 = m.G0
	R = a1 - 16
	m.G0 = R
	f = R
	goto F
G:
	m.StepsLeft = b - 1
	a3 = Fn6067(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto J
	}
	d = a3
	goto H
I:
	if d&1 != 0 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&16384 == 0 {
		goto L
	}
	w = d + 12
	V = int32(uint32(U)>>15) & 511
M:
	l = w
	x = V<<2 + w
N:
	h = x
	y = l - x
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(l) {
		goto P
	}
	W = 4
	X = h - W
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if a8 == 0 {
		h = X
		y = y + W
		goto O
	}
P:
	if h == l {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h-4)))
	Y = base.I32_clz(a9)
	if e != 0 {
		goto R
	}
S:
	A = 0 - (y + int32(uint32(Y)>>3))
d:
	m.G0 = f + 16
	Z = A
	goto c
K:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d>>1 ^ T - T
	l = f + 12
	x = f + 16
	goto N
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	w = a6
	V = a7
	goto M
Q:
	z = 0
	if e == z {
		A = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = z
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y & 7
	goto S
q:
	aa = base.B2i32(uint32(C) <= 4)
	if aa != 0 {
		D = aa
		goto r
	}
	m.StepsLeft = b
	return 3
s:
	ab = 0
	bm = m.G1
	if bm == 2 {
		goto T
	}
	i = c
	E = ab
U:
	bt = m.G1
	if bt == 2 {
		goto V
	}
	F = ab
W:
	bA = m.G1
	ad = 0
	if base.B2i32(bA == ad)|base.B2i32(F == ad) != 0 {
		goto X
	}
	j = E
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	G = i
aa:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(F == 1) != 0 {
		goto ab
	}
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bS = m.G1
	if bS == al {
		aq = D
		ar = al
		goto b
	}
	am = ak
	goto t
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	i = br
	E = bs
	goto U
f:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ai
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ak = 0
	goto e
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	F = bz
	goto W
X:
	m.StepsLeft = b - 1
	bB = Fn3263(m, i, 16858529)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		ag = i
		ah = E
		ai = 0
		goto f
	}
	j = bB
	goto Y
Z:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bE&32 != 0 {
		goto ae
	}
	if 2147483648 < uint32(j) {
		goto af
	}
	ae = 0 - j
ag:
	ak = ae
	goto e
af:
	bF = *(*int32)(unsafe.Add(a, _consts[51]))
	G = bF
	goto aa
ae:
	ae = j
	goto ag
ab:
	m.StepsLeft = b - 1
	Fn3962(m, G, 16858506, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bH = m.G1
	if bH == af {
		ag = G
		ah = j
		ai = af
		goto f
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	ap = 0
	goto w
x:
	m.StepsLeft = b
	return n
}
func Fn5871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ao, ap, aq, ar, as, v, at, au, av, f, c, H, aw, ax, ay int32
	var az, aA, aB, aC, w, aD, x, aE, aF, I, J, aG, p, aH, K, L int32
	var aI, aJ, aK, aL, aM, g, aN, aO, aP, h, y, N, aQ, aR, aS, aT int32
	var aU, aV, aW, q, aX, aY, O, z, i, aZ, P, Q, R, S, T, U int32
	var A, a0, V, a1, a2, r, a3, a4, W, a5, s, a6, a7, a8, j, a9 int32
	var X, Y, e, ba, B, C, bb, bc, bd, be, bf, bg, k, bh, bi, bj int32
	var Z, bk, t, bl, l, aa, bm, ab, bn, ac, ad, n, o, bo, bp, ae int32
	var bq, af, ag, br, ah, ai, aj, bs, bt, bu, bv, bw, bx, D, by, bz int32
	var bA int32
	var ak, bB, bC, al, am, E, d, bD, an, bE, F, u, bF, bG float64
	G = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	f = l0
	c = l1
	H = G
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	w = G
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	x = c & 1
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	p = x
m:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(w == K) != 0 {
		goto n
	}
	t = c
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	l = t
	aa = p
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	n = l
	o = aa
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	af = o
t:
	ag = af
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+8))
	av = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = at
	c = av
	H = au
	goto g
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ai
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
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
	w = aC
	goto i
j:
	x = H
	goto k
l:
	if x == 0 {
		goto w
	}
x:
	p = 0
	goto m
w:
	aF = base.B2i32(c == 0)
	if c == 0 {
		n = c
		o = aF
		goto b
	}
	I = c & 2
	if I != 0 {
		n = c
		o = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = base.B2i32(J&31 != 10)
	if J&31 != 10 {
		l = c
		aa = aG
		goto q
	}
	goto x
n:
	L = 0
	ak = float64(0)
	aI = m.G1
	if aI == 2 {
		goto y
	}
	h = c
	y = f
	N = L
	al = ak
	am = ak
z:
	aQ = m.G1
	if aQ == 2 {
		goto A
	}
	q = L
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	z = y
	i = N
	d = al
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	A = z
	F = d
	u = am
F:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(q == V) != 0 {
		goto G
	}
	r = A
H:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	s = r
J:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	j = s
L:
	a9 = m.G1
	if a9 == 0 {
		goto M
	}
	Y = j
N:
	e = Y
a:
	ba = m.G1
	if ba == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		ah = c
		ai = p
		aj = 0
		goto d
	}
	t = Z
	goto o
y:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bC = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aN
	y = aP
	N = aO
	al = bB
	am = bC
	goto z
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 28
	Z = 0
	goto e
A:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	q = aW
	goto B
C:
	aY = m.G0
	O = aY - 16
	m.G0 = O
	E = *(*float64)(unsafe.Add(a, uint32(y+12)))
	z = base.F64_eq(E, E)
	i = O
	d = E
	goto D
E:
	if z == 0 {
		goto P
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bD = Fn9771(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	Q = 0
	R = base.B2i32(h&1 == Q)
	if R == Q {
		goto R
	}
	bE = *(*float64)(unsafe.Add(a, uint32(i)+8))
	A = R
	F = bE
	u = bD
	goto F
P:
	e = 2
	goto a
Q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	P = 3
T:
	e = P
	goto a
S:
	P = -1
	goto T
R:
	S = 1
	an = base.F64_convert_i32_s(h >> (uint(S) % 32))
	if base.F64_gt(an, d) != 0 {
		goto U
	}
	T = S
V:
	if base.F64_gt(d, an) != 0 {
		goto W
	}
	U = T
X:
	e = U
	goto a
U:
	T = 3
	goto V
W:
	U = -1
	goto X
G:
	m.StepsLeft = b - 1
	a1 = Fn3268(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		B = A
		C = 0
		goto c
	}
	r = a1
	goto H
I:
	m.StepsLeft = b - 1
	a4 = Fn3236(m, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	a5 = m.G1
	if a5 == W {
		B = r
		C = W
		goto c
	}
	s = a4
	goto J
K:
	m.StepsLeft = b - 1
	a7 = Fn3272(m, h, s)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		B = s
		C = 2
		goto c
	}
	j = a7
	goto L
M:
	if base.F64_eq(u, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto Y
	}
	X = -1
Z:
	Y = X
	goto N
Y:
	X = 3
	goto Z
O:
	m.G0 = i + 16
	Z = e
	goto e
p:
	if t&1 == 0 {
		ag = p
		goto u
	}
	m.StepsLeft = b
	return t >> 31 & 6
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = base.B2i32(ab&31 != 4)
	if ab&31 != 4 {
		n = l
		o = bn
		goto b
	}
	ac = 12
	bF = *(*float64)(unsafe.Add(a, uint32(f+ac)))
	bG = *(*float64)(unsafe.Add(a, uint32(l+ac)))
	if base.F64_gt(bF, bG) != 0 {
		goto aa
	}
	ad = 0
ab:
	m.StepsLeft = b
	return ad
aa:
	ad = 6
	goto ab
s:
	m.StepsLeft = b - 1
	bp = Fn5855(m, f, n, 62)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		ah = n
		ai = o
		aj = ae
		goto d
	}
	af = bp
	goto t
v:
	m.StepsLeft = b
	return ag
}
func Fn5890(m *base.Module, l0 float64, l1 float64, l2 float64, l3 int32) float64 {
	var i, j, k, l, f, b, n, c, g, o, p, q, r, d, h, s float64
	var t, u, a, e float64
	var v int32
	if base.F64_eq(l2, float64(0)) != 0 {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	i = base.F64_abs(l2)
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	j = float64(0.5)
	k = base.F64_sub(l1, l0)
	l = base.F64_mul(base.F64_div(base.F64_add(base.F64_add(base.F64_abs(l0), base.F64_abs(l1)), base.F64_abs(k)), i), float64(2.220446049250313e-16))
	if base.F64_gt(l, j) != 0 {
		goto d
	}
	f = l
e:
	b = base.F64_div(k, l2)
	if l3 != 0 {
		goto f
	}
	r = float64(0)
	if base.F64_lt(b, r) != 0 {
		e = r
		goto b
	}
	d = base.F64_floor(base.F64_add(b, f))
	h = base.F64_add(d, float64(1))
	s = base.F64_add(base.F64_mul(h, l2), l0)
	if base.F64_lt(l0, l1) != 0 {
		goto g
	}
	if base.F64_le(l1, s) != 0 {
		goto h
	}
	t = d
i:
	if base.F64_gt(l0, l1) != 0 {
		goto j
	}
	u = d
k:
	a = u
a:
	e = base.F64_add(a, float64(1))
b:
	return e
c:
	if base.F64_gt(l2, float64(0)) != 0 {
		goto l
	}
	v = base.F64_ge(l0, l1)
m:
	return base.F64_convert_i32_u(v)
l:
	v = base.F64_le(l0, l1)
	goto m
d:
	f = j
	goto e
f:
	n = float64(0)
	if base.F64_le(b, n) != 0 {
		e = n
		goto b
	}
	if base.F64_lt(b, float64(1)) != 0 {
		goto n
	}
	c = base.F64_floor(base.F64_sub(b, f))
o:
	g = base.F64_add(c, float64(1))
	o = base.F64_add(base.F64_mul(g, l2), l0)
	if base.F64_lt(l0, l1) != 0 {
		goto p
	}
	if base.F64_lt(l1, o) != 0 {
		goto q
	}
	p = c
r:
	if base.F64_gt(l0, l1) != 0 {
		goto s
	}
	q = c
t:
	a = q
	goto a
n:
	c = float64(0)
	goto o
p:
	if base.F64_gt(l1, o) == 0 {
		a = c
		goto a
	}
	a = g
	goto a
q:
	p = g
	goto r
s:
	q = p
	goto t
g:
	if base.F64_ge(l1, s) == 0 {
		a = d
		goto a
	}
	a = h
	goto a
h:
	t = h
	goto i
j:
	u = t
	goto k
}
func Fn5916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, R, S, T, U, V, i, W, X, Y, Z, d, e, D, E, aa int32
	var ab, ac, ad, ae, af, ag, j, ah, ai, f, c, k, aj, F, G, ak int32
	var al, am, an, ao, g, ap, aq, ar, as, at, l, r, n, s, t, au int32
	var av, aw, ax, ay, az, aA, u, aB, H, aC, aD, v, aE, aF, w, aG int32
	var aH, I, aI, J, aJ, K, L, N, aK, aL, aM, aN, aO, aP, h, aQ int32
	var aR, aS, O, aT, x, aU, o, aV, y, aW, aX, z, aY, aZ, P, a0 int32
	var a1, Q, a2, A, B, C, a3, a4, a5, a6, a7, a8, p, a9, ba, bb int32
	q = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	d = l0
	e = l1
	D = q
	E = q
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	j = q
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	c = D
	k = E
i:
	aj = m.G1
	F = 0
	if base.B2i32(aj == F)|base.B2i32(j == F) != 0 {
		goto j
	}
	x = k
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	o = x
m:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	z = e
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
	Q = d
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = W
	e = Z
	D = X
	E = Y
	goto e
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = C
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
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
	j = ag
	goto g
h:
	ai = m.G0
	f = ai - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3697
	c = f
	k = f + 24
	goto i
j:
	G = 0
	ak = m.G1
	if ak == 2 {
		goto u
	}
	l = 3261
	r = e
	n = d
	s = k
	t = G
v:
	au = m.G1
	if au == 2 {
		goto w
	}
	u = G
x:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(u == H) != 0 {
		goto y
	}
	v = n
z:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	w = t
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(u == 1) != 0 {
		goto C
	}
	J = l
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		A = e
		B = k
		C = 0
		goto a
	}
	x = O
	goto k
u:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = ap
	r = at
	n = aq
	s = ar
	t = as
	goto v
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = N
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	O = 0
	goto b
w:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	u = aA
	goto x
y:
	m.StepsLeft = b - 1
	aC = Fn4469(m, n)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		K = n
		L = t
		N = 0
		goto c
	}
	v = aC
	goto z
A:
	m.StepsLeft = b - 1
	aF = Fn4122(m)
	a = m.M
	b = m.StepsLeft
	w = aF
	goto B
C:
	m.StepsLeft = b - 1
	aH = Fn8096(m, l, r, v, s, 0, w)
	a = m.M
	b = m.StepsLeft
	I = 1
	aI = m.G1
	if aI == I {
		K = v
		L = w
		N = I
		goto c
	}
	J = aH
	goto D
E:
	O = J
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	o = c + 16
	goto m
n:
	y = 1
	m.StepsLeft = b - 1
	aW = Fn8594(m, e, 42, y, o)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == y {
		A = e
		B = o
		C = y
		goto a
	}
	z = aW
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto q
r:
	P = 1
	m.StepsLeft = b - 1
	a0 = Fn8594(m, d, 45, P, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == P {
		A = z
		B = o
		C = 2
		goto a
	}
	Q = a0
	goto s
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return Q
}
func Fn5979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ao, ap, aq, ar, as, u, at, au, av, f, c, I, aw, ax, ay int32
	var az, aA, aB, aC, v, aD, w, aE, aF, J, aG, x, o, aH, K, L int32
	var aI, aJ, aK, aL, aM, g, aN, aO, aP, h, y, N, aQ, aR, aS, aT int32
	var aU, aV, aW, p, aX, aY, O, z, i, aZ, P, Q, R, S, T, U int32
	var A, a0, V, a1, a2, q, a3, a4, W, a5, r, a6, a7, a8, j, a9 int32
	var X, Y, e, ba, B, C, bb, bc, bd, be, bf, bg, k, bh, bi, bj int32
	var Z, bk, s, bl, aa, D, ab, bm, ac, ad, l, n, bn, bo, ae, bp int32
	var af, ag, bq, ah, ai, aj, br, bs, bt, bu, bv, bw, E, bx, by, bz int32
	var ak, bA, bB, al, am, F, d, bC, an, bD, G, t, bE, bF float64
	H = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	f = l0
	c = l1
	I = H
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	v = H
i:
	aD = m.G1
	if aD != 0 {
		goto j
	}
	w = c & 1
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	o = w
m:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(v == K) != 0 {
		goto n
	}
	s = c
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	D = s
	ab = o
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	l = D
	n = ab
b:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
	af = n
t:
	ag = af
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = at
	c = av
	I = au
	goto g
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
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
	v = aC
	goto i
j:
	w = I
	goto k
l:
	if w != 0 {
		goto w
	}
	aF = base.B2i32(c == 0)
	if c == 0 {
		l = c
		n = aF
		goto b
	}
	J = c & 2
	if J != 0 {
		l = c
		n = J
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aG&31 - 4
	switch x {
	case 0:
		D = c
		ab = x
		goto q
	default:
		l = c
		n = x
		goto b
	case 6:
	}
w:
	o = 0
	goto m
n:
	L = 0
	ak = float64(0)
	aI = m.G1
	if aI == 2 {
		goto x
	}
	h = c
	y = f
	N = L
	al = ak
	am = ak
y:
	aQ = m.G1
	if aQ == 2 {
		goto z
	}
	p = L
A:
	aX = m.G1
	if aX == 0 {
		goto B
	}
	z = y
	i = N
	d = al
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	A = z
	G = d
	t = am
E:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(p == V) != 0 {
		goto F
	}
	q = A
G:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	r = q
I:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(p == 2) != 0 {
		goto J
	}
	j = r
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	Y = j
M:
	e = Y
a:
	ba = m.G1
	if ba == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bk = m.G1
	if bk == 1 {
		ah = c
		ai = o
		aj = 0
		goto d
	}
	s = Z
	goto o
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bB = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aN
	y = aP
	N = aO
	al = bA
	am = bB
	goto y
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 28
	Z = 0
	goto e
z:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	p = aW
	goto A
B:
	aY = m.G0
	O = aY - 16
	m.G0 = O
	F = *(*float64)(unsafe.Add(a, uint32(y+12)))
	z = base.F64_eq(F, F)
	i = O
	d = F
	goto C
D:
	if z == 0 {
		goto O
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bC = Fn9771(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	Q = 0
	R = base.B2i32(h&1 == Q)
	if R == Q {
		goto Q
	}
	bD = *(*float64)(unsafe.Add(a, uint32(i)+8))
	A = R
	G = bD
	t = bC
	goto E
O:
	e = 2
	goto a
P:
	if base.F64_gt(d, float64(0)) != 0 {
		goto R
	}
	P = 3
S:
	e = P
	goto a
R:
	P = -1
	goto S
Q:
	S = 1
	an = base.F64_convert_i32_s(h >> (uint(S) % 32))
	if base.F64_gt(an, d) != 0 {
		goto T
	}
	T = S
U:
	if base.F64_gt(d, an) != 0 {
		goto V
	}
	U = T
W:
	e = U
	goto a
T:
	T = 3
	goto U
V:
	U = -1
	goto W
F:
	m.StepsLeft = b - 1
	a1 = Fn3268(m, G)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		B = A
		C = 0
		goto c
	}
	q = a1
	goto G
H:
	m.StepsLeft = b - 1
	a4 = Fn3236(m, q)
	a = m.M
	b = m.StepsLeft
	W = 1
	a5 = m.G1
	if a5 == W {
		B = q
		C = W
		goto c
	}
	r = a4
	goto I
J:
	m.StepsLeft = b - 1
	a7 = Fn3272(m, h, r)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		B = r
		C = 2
		goto c
	}
	j = a7
	goto K
L:
	if base.F64_eq(t, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(t, float64(0)) != 0 {
		goto X
	}
	X = -1
Y:
	Y = X
	goto M
X:
	X = 3
	goto Y
N:
	m.G0 = i + 16
	Z = e
	goto e
p:
	if s&1 == 0 {
		ag = o
		goto u
	}
	if s <= 1 {
		goto Z
	}
	aa = 0
aa:
	m.StepsLeft = b
	return aa
Z:
	aa = 6
	goto aa
r:
	ac = 12
	bE = *(*float64)(unsafe.Add(a, uint32(f+ac)))
	bF = *(*float64)(unsafe.Add(a, uint32(D+ac)))
	if base.F64_ge(bE, bF) != 0 {
		goto ab
	}
	ad = 0
ac:
	m.StepsLeft = b
	return ad
ab:
	ad = 6
	goto ac
s:
	m.StepsLeft = b - 1
	bo = Fn5855(m, f, l, 139)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bp = m.G1
	if bp == ae {
		ah = l
		ai = n
		aj = ae
		goto d
	}
	af = bo
	goto t
v:
	m.StepsLeft = b
	return ag
}
func Fn5980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ap, aq, ar, as, at, v, au, av, aw, f, c, H, ax, ay, az int32
	var aA, aB, aC, aD, w, aE, x, aF, aG, I, J, aH, p, aI, K, L int32
	var aJ, aK, aL, aM, aN, g, aO, aP, aQ, h, y, N, aR, aS, aT, aU int32
	var aV, aW, aX, q, aY, aZ, O, z, i, a0, P, Q, R, S, T, U int32
	var A, a1, V, a2, a3, r, a4, a5, W, a6, s, a7, a8, a9, j, ba int32
	var X, Y, e, bb, B, C, bc, bd, be, bf, bg, bh, k, bi, bj, bk int32
	var Z, bl, t, bm, aa, l, ab, bn, ac, bo, ad, ae, n, o, bp, bq int32
	var af, br, ag, ah, bs, ai, aj, ak, bt, bu, bv, bw, bx, by, D, bz int32
	var bA, bB int32
	var al, bC, bD, am, an, E, d, bE, ao, bF, F, u, bG, bH float64
	G = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	f = l0
	c = l1
	H = G
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	w = G
i:
	aE = m.G1
	if aE != 0 {
		goto j
	}
	x = c & 1
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	p = x
m:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(w == K) != 0 {
		goto n
	}
	t = c
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	l = t
	ab = p
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	n = l
	o = ab
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	ag = o
t:
	ah = ag
u:
	bs = m.G1
	if bs == 0 {
		goto v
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
	v = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = au
	c = aw
	H = av
	goto g
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ak
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aj
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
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
	w = aD
	goto i
j:
	x = H
	goto k
l:
	if x == 0 {
		goto w
	}
x:
	p = 0
	goto m
w:
	aG = base.B2i32(c == 0)
	if c == 0 {
		n = c
		o = aG
		goto b
	}
	I = c & 2
	if I != 0 {
		n = c
		o = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = base.B2i32(J&31 != 10)
	if J&31 != 10 {
		l = c
		ab = aH
		goto q
	}
	goto x
n:
	L = 0
	al = float64(0)
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	h = c
	y = f
	N = L
	am = al
	an = al
z:
	aR = m.G1
	if aR == 2 {
		goto A
	}
	q = L
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	z = y
	i = N
	d = am
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	A = z
	F = d
	u = an
F:
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)|base.B2i32(q == V) != 0 {
		goto G
	}
	r = A
H:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	s = r
J:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	j = s
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	Y = j
N:
	e = Y
a:
	bb = m.G1
	if bb == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bl = m.G1
	if bl == 1 {
		ai = c
		aj = p
		ak = 0
		goto d
	}
	t = Z
	goto o
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bD = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aO
	y = aQ
	N = aP
	am = bC
	an = bD
	goto z
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	Z = 0
	goto e
A:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	q = aX
	goto B
C:
	aZ = m.G0
	O = aZ - 16
	m.G0 = O
	E = *(*float64)(unsafe.Add(a, uint32(y+12)))
	z = base.F64_eq(E, E)
	i = O
	d = E
	goto D
E:
	if z == 0 {
		goto P
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bE = Fn9771(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	Q = 0
	R = base.B2i32(h&1 == Q)
	if R == Q {
		goto R
	}
	bF = *(*float64)(unsafe.Add(a, uint32(i)+8))
	A = R
	F = bF
	u = bE
	goto F
P:
	e = 2
	goto a
Q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	P = 3
T:
	e = P
	goto a
S:
	P = -1
	goto T
R:
	S = 1
	ao = base.F64_convert_i32_s(h >> (uint(S) % 32))
	if base.F64_gt(ao, d) != 0 {
		goto U
	}
	T = S
V:
	if base.F64_gt(d, ao) != 0 {
		goto W
	}
	U = T
X:
	e = U
	goto a
U:
	T = 3
	goto V
W:
	U = -1
	goto X
G:
	m.StepsLeft = b - 1
	a2 = Fn3268(m, F)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		B = A
		C = 0
		goto c
	}
	r = a2
	goto H
I:
	m.StepsLeft = b - 1
	a5 = Fn3236(m, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	a6 = m.G1
	if a6 == W {
		B = r
		C = W
		goto c
	}
	s = a5
	goto J
K:
	m.StepsLeft = b - 1
	a8 = Fn3272(m, h, s)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = s
		C = 2
		goto c
	}
	j = a8
	goto L
M:
	if base.F64_eq(u, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto Y
	}
	X = -1
Z:
	Y = X
	goto N
Y:
	X = 3
	goto Z
O:
	m.G0 = i + 16
	Z = e
	goto e
p:
	if t&1 == 0 {
		ah = p
		goto u
	}
	if 1 < t {
		goto aa
	}
	aa = 0
ab:
	m.StepsLeft = b
	return aa
aa:
	aa = 6
	goto ab
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = base.B2i32(ac&31 != 4)
	if ac&31 != 4 {
		n = l
		o = bo
		goto b
	}
	ad = 12
	bG = *(*float64)(unsafe.Add(a, uint32(f+ad)))
	bH = *(*float64)(unsafe.Add(a, uint32(l+ad)))
	if base.F64_lt(bG, bH) != 0 {
		goto ac
	}
	ae = 0
ad:
	m.StepsLeft = b
	return ae
ac:
	ae = 6
	goto ad
s:
	m.StepsLeft = b - 1
	bq = Fn5855(m, f, n, 60)
	a = m.M
	b = m.StepsLeft
	af = 1
	br = m.G1
	if br == af {
		ai = n
		aj = o
		ak = af
		goto d
	}
	ag = bq
	goto t
v:
	m.StepsLeft = b
	return ah
}
func Fn5981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aq, ar, as, at, au, v, av, aw, ax, f, c, H, ay, az, aA int32
	var aB, aC, aD, aE, w, aF, x, aG, aH, I, J, aI, p, aJ, K, L int32
	var aK, aL, aM, aN, aO, g, aP, aQ, aR, h, y, N, aS, aT, aU, aV int32
	var aW, aX, aY, q, aZ, a0, O, z, i, a1, P, Q, R, S, T, U int32
	var A, a2, V, a3, a4, r, a5, a6, W, a7, s, a8, a9, ba, j, bb int32
	var X, Y, e, bc, B, C, bd, be, bf, bg, bh, bi, k, bj, bk, bl int32
	var Z, bm, t, bn, aa, ab, l, ac, bo, ad, bp, ae, af, n, o, bq int32
	var br, ag, bs, ah, ai, bt, aj, ak, al, bu, bv, bw, bx, by, bz, D int32
	var bA, bB, bC int32
	var am, bD, bE, an, ao, E, d, bF, ap, bG, F, u, bH, bI float64
	G = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = l0
	c = l1
	H = G
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	w = G
i:
	aF = m.G1
	if aF != 0 {
		goto j
	}
	x = c & 1
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	p = x
m:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(w == K) != 0 {
		goto n
	}
	t = c
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	l = t
	ac = p
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	n = l
	o = ac
b:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
	ah = o
t:
	ai = ah
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = av
	c = ax
	H = aw
	goto g
d:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = al
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ak
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	m.StepsLeft = b
	return 0
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	w = aE
	goto i
j:
	x = H
	goto k
l:
	if x == 0 {
		goto w
	}
x:
	p = 0
	goto m
w:
	aH = base.B2i32(c == 0)
	if c == 0 {
		n = c
		o = aH
		goto b
	}
	I = c & 2
	if I != 0 {
		n = c
		o = I
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = base.B2i32(J&31 != 10)
	if J&31 != 10 {
		l = c
		ac = aI
		goto q
	}
	goto x
n:
	L = 0
	am = float64(0)
	aK = m.G1
	if aK == 2 {
		goto y
	}
	h = c
	y = f
	N = L
	an = am
	ao = am
z:
	aS = m.G1
	if aS == 2 {
		goto A
	}
	q = L
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	z = y
	i = N
	d = an
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	A = z
	F = d
	u = ao
F:
	a2 = m.G1
	V = 0
	if base.B2i32(a2 == V)|base.B2i32(q == V) != 0 {
		goto G
	}
	r = A
H:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	s = r
J:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(q == 2) != 0 {
		goto K
	}
	j = s
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	Y = j
N:
	e = Y
a:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bm = m.G1
	if bm == 1 {
		aj = c
		ak = p
		al = 0
		goto d
	}
	t = Z
	goto o
y:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 28
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = aP
	y = aR
	N = aQ
	an = bD
	ao = bE
	goto z
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = B
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = F
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = i
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	Z = 0
	goto e
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	q = aY
	goto B
C:
	a0 = m.G0
	O = a0 - 16
	m.G0 = O
	E = *(*float64)(unsafe.Add(a, uint32(y+12)))
	z = base.F64_eq(E, E)
	i = O
	d = E
	goto D
E:
	if z == 0 {
		goto P
	}
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bF = Fn9771(m, d, i+8)
	a = m.M
	b = m.StepsLeft
	Q = 0
	R = base.B2i32(h&1 == Q)
	if R == Q {
		goto R
	}
	bG = *(*float64)(unsafe.Add(a, uint32(i)+8))
	A = R
	F = bG
	u = bF
	goto F
P:
	e = 2
	goto a
Q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto S
	}
	P = 3
T:
	e = P
	goto a
S:
	P = -1
	goto T
R:
	S = 1
	ap = base.F64_convert_i32_s(h >> (uint(S) % 32))
	if base.F64_gt(ap, d) != 0 {
		goto U
	}
	T = S
V:
	if base.F64_gt(d, ap) != 0 {
		goto W
	}
	U = T
X:
	e = U
	goto a
U:
	T = 3
	goto V
W:
	U = -1
	goto X
G:
	m.StepsLeft = b - 1
	a3 = Fn3268(m, F)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = A
		C = 0
		goto c
	}
	r = a3
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn3236(m, r)
	a = m.M
	b = m.StepsLeft
	W = 1
	a7 = m.G1
	if a7 == W {
		B = r
		C = W
		goto c
	}
	s = a6
	goto J
K:
	m.StepsLeft = b - 1
	a9 = Fn3272(m, h, s)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		B = s
		C = 2
		goto c
	}
	j = a9
	goto L
M:
	if base.F64_eq(u, float64(0)) != 0 {
		e = j
		goto a
	}
	if j != 1 {
		e = j
		goto a
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto Y
	}
	X = -1
Z:
	Y = X
	goto N
Y:
	X = 3
	goto Z
O:
	m.G0 = i + 16
	Z = e
	goto e
p:
	if t&1 == 0 {
		ai = p
		goto u
	}
	aa = 0
	if aa <= t {
		goto aa
	}
	ab = aa
ab:
	m.StepsLeft = b
	return ab
aa:
	ab = 6
	goto ab
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = base.B2i32(ad&31 != 4)
	if ad&31 != 4 {
		n = l
		o = bp
		goto b
	}
	ae = 12
	bH = *(*float64)(unsafe.Add(a, uint32(f+ae)))
	bI = *(*float64)(unsafe.Add(a, uint32(l+ae)))
	if base.F64_le(bH, bI) != 0 {
		goto ac
	}
	af = 0
ad:
	m.StepsLeft = b
	return af
ac:
	af = 6
	goto ad
s:
	m.StepsLeft = b - 1
	br = Fn5855(m, f, n, 138)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bs = m.G1
	if bs == ag {
		aj = n
		ak = o
		al = ag
		goto d
	}
	ah = br
	goto t
v:
	m.StepsLeft = b
	return ai
}
func Fn6041(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aq, ar, as, at, au, u, av, aw, ax, c, J, K, ay, az, aA int32
	var aB, aC, aD, aE, v, aF, aG, L, N, f, aH, i, d, aI, O, j int32
	var aJ, aK, aL, aM, aN, k, aO, aP, aQ, aR, w, P, Q, R, aS, aT int32
	var aU, aV, aW, aX, aY, x, aZ, a0, y, a1, l, n, z, o, a2, S int32
	var a3, a4, p, a5, a6, T, U, a7, a8, V, a9, W, X, ba, Y, Z int32
	var bb, bc, bd, be, bf, bg, q, bh, bi, bj, aa, bk, A, bl, bm, r int32
	var bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, B, s, ab, C, ac int32
	var bx, by, bz, bA, bB, bC, bD, D, bE, ad, E, F, G, bF, ae, bG int32
	var bH, e, bI, af, bJ, bK, ag, H, bL, ah, bM, bN, ai, aj, ak, bO int32
	var bP, bQ, bR, bS, bT, h, bU, bV, bW, al, am, bX, an, bY, ao, ap int32
	var bZ, b0, b1, b2, b3, b4, I, b5, b6, b7 int32
	t = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	c = l0
	J = t
	K = t
i:
	ay = m.G1
	if ay == 2 {
		goto j
	}
	v = t
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	i = J
	d = K
m:
	aI = m.G1
	O = 0
	if base.B2i32(aI == O)|base.B2i32(v == O) != 0 {
		goto n
	}
	A = i
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
q:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	an = c
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = av
	J = ax
	K = aw
	goto i
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ap
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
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
	v = aE
	goto k
l:
	aG = m.G0
	L = aG - 16
	m.G0 = L
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	f = c + 4
a:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	i = aH
	d = L
	goto m
c:
	switch c {
	case 0:
		f = 18731348
		goto a
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	if c&1 != 0 {
		goto w
	}
	N = 18732892
x:
	f = N
	goto a
v:
	f = 18731344
	goto a
u:
	f = 18731340
	goto a
w:
	N = 18731276
	goto x
n:
	j = 0
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	w = i
	P = j
	Q = j
	R = j
z:
	aS = m.G1
	if aS == 2 {
		goto A
	}
	x = j
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	l = w
	n = P
	z = Q
	o = R
D:
	a2 = m.G1
	S = 0
	if base.B2i32(a2 == S)|base.B2i32(x == S) != 0 {
		goto E
	}
	p = l
F:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto G
	}
	T = base.B2i32(p == 2)
H:
	if T != 0 {
		goto I
	}
	U = 1
J:
	if U != 0 {
		goto K
	}
	X = n
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = m.G1
	if bk == 1 {
		ao = i
		ap = 0
		goto b
	}
	A = aa
	goto o
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = aO
	P = aR
	Q = aP
	R = aQ
	goto z
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	aa = 0
	goto d
A:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	x = aY
	goto B
C:
	a0 = m.G0
	y = a0 - 16
	m.G0 = y
	m.StepsLeft = b - 1
	a1 = Fn6025(m, w)
	a = m.M
	b = m.StepsLeft
	l = a1
	n = 2
	z = y
	o = y + 15
	goto D
E:
	m.StepsLeft = b - 1
	a3 = Fn8399(m, l, o, 4621)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		Y = l
		Z = 0
		goto e
	}
	p = a3
	goto F
G:
	T = o
	goto H
I:
	U = a5
	goto J
K:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto N
	}
	W = n
O:
	X = W
	goto L
N:
	m.StepsLeft = b - 1
	a8 = Fn7529(m, p)
	a = m.M
	b = m.StepsLeft
	V = 1
	a9 = m.G1
	if a9 == V {
		Y = p
		Z = V
		goto e
	}
	W = a8
	goto O
M:
	m.G0 = z + 16
	aa = X
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	goto q
r:
	r = 0
	bn = m.G1
	if bn == 2 {
		goto P
	}
	B = 16939393
	s = d
	ab = r
	C = r
	ac = r
Q:
	bx = m.G1
	if bx == 2 {
		goto R
	}
	D = r
S:
	bE = m.G1
	if bE == 0 {
		goto T
	}
	F = ab
	G = ac
U:
	bF = m.G1
	ae = 0
	if base.B2i32(bF == ae)|base.B2i32(D == ae) != 0 {
		goto V
	}
	e = F
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	H = C
Y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(D == 1) != 0 {
		goto Z
	}
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = 1
	bX = m.G1
	if bX == am {
		ao = A
		ap = am
		goto b
	}
	an = al
	goto s
P:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = bs
	s = bw
	ab = bt
	C = bu
	ac = bv
	goto Q
g:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	al = 0
	goto f
R:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	D = bD
	goto S
T:
	ad = m.G0
	E = ad - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = s
	F = ad
	G = E
	goto U
V:
	m.StepsLeft = b - 1
	bG = Fn7527(m, 120)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ai = F
		aj = C
		ak = 0
		goto g
	}
	e = bG
	goto W
X:
	af = e + 16
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bJ&32 != 0 {
		goto ac
	}
	ag = af
ad:
	H = ag
	goto Y
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bK
	goto ad
Z:
	m.StepsLeft = b - 1
	Fn7414(m, e, H, B, s)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bM = m.G1
	if bM == ah {
		ai = e
		aj = H
		ak = ah
		goto g
	}
	goto aa
ab:
	m.G0 = G + 16
	al = e
	goto f
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return an
}
func Fn6062(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, a1, a2, bf, ae, c, f, af, g, ag, ah, ai, h, a3, i, j int32
	var aj, k, ak, al, am, l, a4, n, o, an, p, ao, ap, aq, q, a5 int32
	var r, s, ar, t, as, at, au, u, a6, v, w, av, x, aw, ax, ay int32
	var y, a7, z, A, az, B, aA, aB, aC, C, a8, D, E, aD, F, aE int32
	var aF, aG, G, a9, H, I, aH, J, aI, aJ, aK, K, ba, L, N, aL int32
	var O, aM, aN, aO, P, bb, Q, R, aP, S, aQ, aR, aS, T, bc, U int32
	var V, aT, W, aU, aV, aW, X, bd, Y, Z, aX, aa, aY, aZ, a0, ab int32
	var be, ac, ad, d int32
	e = 12
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a1 != 116 {
		goto r
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if a2 != 111 {
		goto s
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	ae = 95 - bf
o:
	if ae != 0 {
		d = e
		goto a
	}
	c = l0 + 3
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f == 105 {
		goto t
	}
	switch f - 97 {
	case 0:
		goto u
	default:
		d = e
	case 5:
		goto p
	case 7:
		goto v
	case 15:
		goto w
	case 17:
		goto q
	case 18:
		goto x
	}
a:
	m.StepsLeft = a
	return d
r:
	ae = 116 - a1
	goto o
s:
	ae = 111 - a2
	goto o
q:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[52])))
	if aa == 0 {
		ac = aX
		ad = aa
		goto b
	}
	if aX != aa {
		ac = aX
		ad = aa
		goto b
	}
	aY = 17971273
	aZ = l0 + 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if ab == 0 {
		ac = a0
		ad = ab
		goto b
	}
	be = 1
	if a0 == ab {
		aY = aY + be
		aZ = aZ + be
		goto y
	}
	ac = a0
	ad = ab
b:
	if ad-ac != 0 {
		d = e
		goto a
	}
	d = 11
	goto a
p:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	W = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if W == 0 {
		Y = aT
		Z = W
		goto c
	}
	if aT != W {
		Y = aT
		Z = W
		goto c
	}
	aU = 17971265
	aV = l0 + 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if X == 0 {
		Y = aW
		Z = X
		goto c
	}
	bd = 1
	if aW == X {
		aU = aU + bd
		aV = aV + bd
		goto z
	}
	Y = aW
	Z = X
c:
	if Z-Y != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 10
d:
	if f == 105 {
		goto A
	}
	switch f - 102 {
	case 0:
		goto p
	default:
		d = e
		goto a
	case 12:
		goto q
	}
B:
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[54])))
	if O == 0 {
		Q = aL
		R = O
		goto e
	}
	if aL != O {
		Q = aL
		R = O
		goto e
	}
	aM = 17971249
	aN = l0 + 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if P == 0 {
		Q = aO
		R = P
		goto e
	}
	bb = 1
	if aO == P {
		aM = aM + bb
		aN = aN + bb
		goto C
	}
	Q = aO
	R = P
e:
	if R-Q != 0 {
		goto d
	}
	m.StepsLeft = a
	return 8
D:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	J = int32(*(*uint8)(unsafe.Add(b, _consts[55])))
	if J == 0 {
		L = aH
		N = J
		goto f
	}
	if aH != J {
		L = aH
		N = J
		goto f
	}
	aI = 17971241
	aJ = l0 + 4
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if K == 0 {
		L = aK
		N = K
		goto f
	}
	ba = 1
	if aK == K {
		aI = aI + ba
		aJ = aJ + ba
		goto E
	}
	L = aK
	N = K
f:
	if N-L != 0 {
		goto d
	}
	m.StepsLeft = a
	return 7
F:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	F = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	if F == 0 {
		H = aD
		I = F
		goto g
	}
	if aD != F {
		H = aD
		I = F
		goto g
	}
	aE = 17971233
	aF = l0 + 4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if G == 0 {
		H = aG
		I = G
		goto g
	}
	a9 = 1
	if aG == G {
		aE = aE + a9
		aF = aF + a9
		goto G
	}
	H = aG
	I = G
g:
	if I-H != 0 {
		goto d
	}
	m.StepsLeft = a
	return 6
t:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, _consts[57])))
	if g == 0 {
		i = af
		j = g
		goto h
	}
	if af != g {
		i = af
		j = g
		goto h
	}
	ag = 17971185
	ah = l0 + 4
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if h == 0 {
		i = ai
		j = h
		goto h
	}
	a3 = 1
	if ai == h {
		ag = ag + a3
		ah = ah + a3
		goto H
	}
	i = ai
	j = h
h:
	if j-i != 0 {
		goto F
	}
	m.StepsLeft = a
	return 0
w:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[58])))
	if B == 0 {
		D = az
		E = B
		goto i
	}
	if az != B {
		D = az
		E = B
		goto i
	}
	aA = 17971225
	aB = l0 + 4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if C == 0 {
		D = aC
		E = C
		goto i
	}
	a8 = 1
	if aC == C {
		aA = aA + a8
		aB = aB + a8
		goto I
	}
	D = aC
	E = C
i:
	if E-D != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 5
v:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	if x == 0 {
		z = av
		A = x
		goto j
	}
	if av != x {
		z = av
		A = x
		goto j
	}
	aw = 17971217
	ax = l0 + 4
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if y == 0 {
		z = ay
		A = y
		goto j
	}
	a7 = 1
	if ay == y {
		aw = aw + a7
		ax = ax + a7
		goto J
	}
	z = ay
	A = y
j:
	if A-z != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 4
x:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
	if p == 0 {
		r = an
		s = p
		goto k
	}
	if an != p {
		r = an
		s = p
		goto k
	}
	ao = 17971201
	ap = l0 + 4
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if q == 0 {
		r = aq
		s = q
		goto k
	}
	a5 = 1
	if aq == q {
		ao = ao + a5
		ap = ap + a5
		goto K
	}
	r = aq
	s = q
k:
	if s-r == 0 {
		goto L
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if t == 0 {
		v = ar
		w = t
		goto l
	}
	if ar != t {
		v = ar
		w = t
		goto l
	}
	as = 17971209
	at = l0 + 4
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if u == 0 {
		v = au
		w = u
		goto l
	}
	a6 = 1
	if au == u {
		as = as + a6
		at = at + a6
		goto M
	}
	v = au
	w = u
l:
	if w-v != 0 {
		goto B
	}
	m.StepsLeft = a
	return 3
u:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if k == 0 {
		n = aj
		o = k
		goto m
	}
	if aj != k {
		n = aj
		o = k
		goto m
	}
	ak = 17971193
	al = l0 + 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if l == 0 {
		n = am
		o = l
		goto m
	}
	a4 = 1
	if am == l {
		ak = ak + a4
		al = al + a4
		goto N
	}
	n = am
	o = l
m:
	if o-n != 0 {
		goto D
	}
	m.StepsLeft = a
	return 1
L:
	m.StepsLeft = a
	return 2
A:
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	S = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	if S == 0 {
		U = aP
		V = S
		goto n
	}
	if aP != S {
		U = aP
		V = S
		goto n
	}
	aQ = 17971257
	aR = l0 + 4
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if T == 0 {
		U = aS
		V = T
		goto n
	}
	bc = 1
	if aS == T {
		aQ = aQ + bc
		aR = aR + bc
		goto O
	}
	U = aS
	V = T
n:
	if V-U != 0 {
		d = e
		goto a
	}
	m.StepsLeft = a
	return 9
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, n, l, E, F, G, H, I, J, K, o, L, N, h, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae int64
	i = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	n = i
	l = i
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	o = i
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	h = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = h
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
	j = z
	k = A
	f = C
	n = D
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
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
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
	h = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn5837(m, h, 19, 36)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	m.StepsLeft = c
	return b
}
func Fn6226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, j, e, h int32
	var l, C, D, E, F, G, H, I, n, J, K, i, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac, ad, ae int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	j = l1
	e = l2
	h = l3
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
	i = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	j = y
	e = z
	h = A
	l = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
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
	K = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn5837(m, i, 46, 44)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11776
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ae
	m.StepsLeft = c
	return b
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, x, y, z, A, B, f, C, D, E, F, d, g, e, n, G int32
	var H, I, J, K, L, N, j, O, P, h, Q, o, R, S, b, T int32
	var p, q, U, V, k, W, X, r, Y, s, Z, t, u, v, aa, ab int32
	var ac, ad, ae, af, i, ag, ah, ai int32
	var w, aj, ak int64
	l = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	d = l0
	g = l1
	e = l2
	n = l
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	j = l
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	h = n
g:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(j == o) != 0 {
		goto h
	}
	b = h
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	k = d
k:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	s = g
m:
	Z = m.G1
	if Z == 0 {
		goto n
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
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = C
	g = F
	e = D
	n = E
	goto c
a:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = v
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 16
	m.StepsLeft = c
	return 0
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
	P = *(*int32)(unsafe.Add(a, uint32(d+204)))
	h = P
	goto g
h:
	m.StepsLeft = c - 1
	R = Fn5837(m, h, 101, 28)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		t = d
		u = h
		v = 0
		goto a
	}
	b = R
	goto i
j:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = w
	*(*int64)(unsafe.Add(a, uint32(b+12))) = w
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 25856
	aj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ak
	p = d + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U&32767 | V<<15
	k = b + 24
	goto k
l:
	m.StepsLeft = c - 1
	X = Fn6171(m, b, g)
	a = m.M
	c = m.StepsLeft
	r = 1
	Y = m.G1
	if Y == r {
		t = k
		u = b
		v = r
		goto a
	}
	s = X
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	m.StepsLeft = c
	return b
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, j, e, h int32
	var l, C, D, E, F, G, H, I, n, J, K, i, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac, ad, ae int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	j = l1
	e = l2
	h = l3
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
	i = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = i
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 20
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = x
	j = y
	e = z
	h = A
	l = B
	goto b
j:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = c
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
	K = *(*int32)(unsafe.Add(a, uint32(g+204)))
	i = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn5837(m, i, 78, 44)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	b = N
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 19968
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+28))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+36))) = ae
	m.StepsLeft = c
	return b
}
func Fn6375(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, K, L, N, O, i, P, Q, R, c, r, s, S, T, U int32
	var V, W, X, Y, j, Z, t, u, aa, ab, k, ac, l, d, v, ad int32
	var ae, af, f, ag, w, n, ah, x, ai, aj, ak, o, al, am, an, ao int32
	var ap, aq, y, ar, as, g, p, at, au, av, aw, ax, ay, az, aA, z int32
	var aB, aC, A, aD, aE, aF, aG, aH, aI, aJ, B, aK, aL, aM, C, D int32
	var aN, h, aO, aP, aQ, E, aR, F, G, aS, H, I, aT, aU, aV, aW int32
	var aX, aY, q, aZ, a0, a1 int32
	e = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	r = e
	s = e
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	j = e
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	l = r
	d = s
	v = e
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	f = l
j:
	ag = m.G1
	if f != 0 {
		goto k
	}
	w = 1
l:
	n = 0
	ah = m.G1
	if base.B2i32(ah == n)|base.B2i32(j == n) != 0 {
		goto m
	}
	x = n
n:
	if x != 0 {
		goto o
	}
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	o = d
r:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	h = c
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	F = f
v:
	G = F
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = P
	r = R
	s = Q
	goto d
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = I
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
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
	j = Y
	goto f
g:
	t = c + 20
	u = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aa&1 == u {
		goto y
	}
	k = t
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	l = u
	d = k
	v = base.B2i32(ac&8 == 0)
	goto h
y:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	k = ab
	goto z
i:
	if v != 0 {
		G = l
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	f = af & 64
	goto j
k:
	w = ag
	goto l
m:
	x = w
	goto n
o:
	m.StepsLeft = b - 1
	Fn6376(m, c, d)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		H = d
		I = 0
		goto a
	}
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, _consts[64]))
	o = ak
	goto r
s:
	am = m.G1
	if am == 2 {
		goto A
	}
	g = c
	p = o
B:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto C
	}
	z = 0
D:
	if base.B2i32(at == 0)|base.B2i32(z == 0) != 0 {
		goto E
	}
	A = g
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = 1
	aN = m.G1
	if aN == D {
		H = o
		I = D
		goto a
	}
	h = C
	goto t
A:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = ar
	p = as
	goto B
H:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	C = 0
	goto b
C:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	z = aA
	goto D
E:
	m.StepsLeft = b - 1
	aB = Fn8454(m, g, p, 2)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto H
	}
	A = aB
	goto F
G:
	C = A
	goto b
u:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aP&32 != 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+20)))
	E = aQ
J:
	aR = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aR
	goto v
I:
	E = h + 12
	goto J
x:
	m.StepsLeft = b
	return G
}
func Fn6407(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aI, aJ, aK, aL, aM, z, aN, aO, aP, e, A, ai, aQ, aR, aS int32
	var aT, aU, aV, aW, k, aX, aj, h, ak, aY, B, aZ, al, am, C, a0 int32
	var an, ao, a1, a2, a3, a4, a5, D, a6, a7, a8, l, f, ap, a9, ba int32
	var bb, bc, bd, be, bf, n, bg, bh, E, c, bi, aq, F, bj, ar, bk int32
	var bl, o, bm, bn, bo, p, bp, bq, as, br, G, bs, q, H, bt, bu int32
	var bv, at, bw, I, J, K, bx, by, bz, bA, bB, bC, L, bD, bE, bF int32
	var au, bG, r, bH, i, j, bI, av, bJ, bK, bL, bM, bN, N, bO, bP int32
	var bQ, s, g, aw, bR, bS, bT, bU, bV, bW, bX, t, bY, bZ, O, d int32
	var b0, ax, P, b1, ay, b2, b3, u, b4, b5, b6, v, b7, b8, az, b9 int32
	var Q, ca, w, R, cb, cc, cd, aA, ce, S, T, U, cf, cg, ch, ci int32
	var cj, ck, V, cl, cm, cn, aB, aC, co, aD, W, X, cp, cq, cr, cs int32
	var ct, cu, Y, cv, cw, cx, x, Z, aa, cy, cz, cA, cB, cC, cD, cE int32
	var ab, cF, aE, cG, cH, ac, cI, aF, cJ, cK, aG, aH, cL, cM, cN, cO int32
	var cP, cQ, ad, cR, cS, cT, cU, cV, ae, af, ag, cW, cX, cY, cZ, c0 int32
	var c1, ah, c2, c3, c4 int32
	y = 0
	aI = m.G1
	if aI == 2 {
		goto j
	}
	e = l0
	A = l1
	ai = y
k:
	aQ = m.G1
	if aQ == 2 {
		goto l
	}
	k = y
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	h = ai
	ak = y
o:
	aY = m.G1
	if aY == 0 {
		goto p
	}
	C = h
q:
	a0 = m.G1
	an = 0
	if base.B2i32(a0 == an)|base.B2i32(k == an) != 0 {
		goto r
	}
	r = C
s:
	bH = m.G1
	if base.B2i32(bH == 0)&base.B2i32(r != 10) != 0 {
		W = e
		X = r
		goto t
	}
	i = e
	j = r
a:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	aD = j
v:
	W = i
	X = aD
t:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	m.StepsLeft = b
	return
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = aN
	A = aP
	ai = aO
	goto k
b:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ag
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = af
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	m.StepsLeft = b
	return
l:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	h = aj
	ak = base.B2i32(aj&8223 != 8194)
	goto o
p:
	if ak == 0 {
		goto z
	}
	if e == 0 {
		i = e
		j = h
		goto a
	}
	if e&3 != 0 {
		i = e
		j = h
		goto a
	}
	am = base.B2i32(h&31 != 3)
	if h&31 != 3 {
		i = e
		j = am
		goto a
	}
	C = am
	goto q
z:
	B = *(*int32)(unsafe.Add(a, uint32(e+68)))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aZ&30 == 2 {
		goto A
	}
	al = e
B:
	i = al
	j = B
	goto a
A:
	al = B
	goto B
r:
	ao = 0
	a1 = m.G1
	if a1 == 2 {
		goto C
	}
	l = 16976191
	f = 41
	ap = ao
D:
	a9 = m.G1
	if a9 == 2 {
		goto E
	}
	n = ao
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	c = ap
H:
	bi = m.G1
	if bi == 0 {
		goto I
	}
	F = l
J:
	bj = m.G1
	ar = 0
	if base.B2i32(bj == ar)|base.B2i32(n == ar) != 0 {
		goto K
	}
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
	o = F
e:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	p = o
O:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	G = p
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	q = G
	H = f
S:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(n == 2) != 0 {
		goto T
	}
	at = q
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G1
	if bG == 1 {
		ae = e
		af = C
		ag = 0
		goto b
	}
	r = au
	goto s
C:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = a6
	f = a8
	ap = a7
	goto D
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = K
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(L))) = I
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	au = 0
	goto f
E:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	n = bf
	goto F
G:
	bh = m.G0
	E = bh - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1610612736
	c = E
	goto H
I:
	if l != 0 {
		o = l
		goto e
	}
	aq = 17012021
	if f == 0 {
		o = aq
		goto e
	}
	F = aq
	goto J
K:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		I = F
		J = f
		K = 0
		goto c
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bn = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bo)
	p = c + 4
	goto O
P:
	m.StepsLeft = b - 1
	bq = Fn7498(m, p)
	a = m.M
	b = m.StepsLeft
	as = 1
	br = m.G1
	if br == as {
		I = p
		J = f
		K = as
		goto c
	}
	G = bq
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	q = c + 4
	H = c + 30
	goto S
T:
	m.StepsLeft = b - 1
	bu = Fn7482(m, 18732848, q, H)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		I = q
		J = H
		K = 2
		goto c
	}
	at = bu
	goto U
V:
	m.G0 = c + 32
	au = at
	goto f
u:
	av = 0
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	s = 16976003
	g = 40
	aw = av
X:
	bR = m.G1
	if bR == 2 {
		goto Y
	}
	t = av
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	d = aw
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
	P = s
ad:
	b1 = m.G1
	ay = 0
	if base.B2i32(b1 == ay)|base.B2i32(t == ay) != 0 {
		goto ae
	}
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	u = P
g:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	v = u
ai:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(t == 1) != 0 {
		goto aj
	}
	Q = v
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	w = Q
	R = g
am:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 2) != 0 {
		goto an
	}
	aA = w
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = 1
	co = m.G1
	if co == aC {
		ae = i
		af = j
		ag = aC
		goto b
	}
	aD = aB
	goto v
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	bP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = bO
	g = bQ
	aw = bP
	goto X
d:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = U
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = d
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aB = 0
	goto h
Y:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	t = bX
	goto Z
aa:
	bZ = m.G0
	O = bZ - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 1610612736
	d = O
	goto ab
ac:
	if s != 0 {
		u = s
		goto g
	}
	ax = 17012021
	if g == 0 {
		u = ax
		goto g
	}
	P = ax
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		S = P
		T = g
		U = 0
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	b5 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	b6 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(b6)
	v = d + 4
	goto ai
aj:
	m.StepsLeft = b - 1
	b8 = Fn7498(m, v)
	a = m.M
	b = m.StepsLeft
	az = 1
	b9 = m.G1
	if b9 == az {
		S = v
		T = g
		U = az
		goto d
	}
	Q = b8
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	w = d + 4
	R = d + 30
	goto am
an:
	m.StepsLeft = b - 1
	cc = Fn7482(m, 18732848, w, R)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		S = w
		T = R
		U = 2
		goto d
	}
	aA = cc
	goto ao
ap:
	m.G0 = d + 32
	aB = aA
	goto h
w:
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	x = X
	Z = W
	aa = A
ar:
	cy = m.G1
	if cy == 2 {
		goto as
	}
	ab = 0
at:
	cF = m.G1
	aE = 0
	if base.B2i32(cF == aE)|base.B2i32(ab == aE) != 0 {
		goto au
	}
	ac = x
av:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ab == 1) != 0 {
		goto aw
	}
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
az:
	cU = m.G1
	if cU == 1 {
		ae = W
		af = X
		ag = 2
		goto b
	}
	goto x
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	x = cv
	Z = cw
	aa = cx
	goto ar
i:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aH
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	goto az
as:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ab = cE
	goto at
au:
	m.StepsLeft = b - 1
	cG = Fn4001(m, x, Z, aa)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aG = x
		aH = 0
		goto i
	}
	ac = cG
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4091(m, ac)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cJ = m.G1
	if cJ == aF {
		aG = ac
		aH = aF
		goto i
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6418(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, ab, i, j, ac, x, ad int32
	var ae, y, z, A, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18068064 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18068064)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b
	return ab
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16891610)
	a = m.M
	b = m.StepsLeft
	x = 1
	ad = m.G1
	if ad == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, K, L, N, O, P, c, Q, R, S, T, U, f, g, d, x int32
	var o, V, W, X, Y, Z, aa, ab, h, ac, ad, i, ae, y, af, ag int32
	var p, ah, q, ai, aj, z, A, j, k, B, C, ak, D, al, am, an int32
	var ao, ap, aq, ar, E, as, at, au, av, aw, ax, ay, F, az, aA, l int32
	var aB, G, aC, aD, r, aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, aN int32
	var aO, I, J, aP, s, aQ, t, aR, aS, aT, aU, u, v, w, aV, aW int32
	var aX, aY, aZ, a0, e, a1, a2, a3 int32
	_ = aS
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	f = l0
	g = l1
	d = l2
	x = n
	o = n
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	h = n
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	i = x
i:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(h == y) != 0 {
		goto j
	}
	p = i
k:
	ah = m.G1
	if ah != 0 {
		goto l
	}
	q = base.B2i32(p == 0)
m:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto n
	}
	if q != 0 {
		goto b
	}
	z = d + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	j = A
	k = z
	B = base.B2i32(A != 2)
o:
	if B != 0 {
		goto p
	}
	C = 1
q:
	if C != 0 {
		goto r
	}
	t = j
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
b:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = Q
	g = U
	d = R
	x = S
	o = T
	goto e
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = w
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 20
	m.StepsLeft = b
	return 0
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
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	i = ad
	goto i
j:
	m.StepsLeft = b - 1
	af = Fn6508(m, i, f, g)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		u = d
		v = i
		w = 0
		goto a
	}
	p = af
	goto k
l:
	q = p
	goto m
n:
	j = d
	k = q
	B = o
	goto o
p:
	C = ai
	goto q
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	s = j
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
y:
	t = s
	goto s
v:
	D = 0
	al = m.G1
	if al == 2 {
		goto z
	}
	E = D
A:
	as = m.G1
	if as == 2 {
		goto B
	}
	F = D
C:
	az = m.G1
	if az == 0 {
		goto D
	}
	l = E
E:
	aB = m.G1
	G = 0
	if base.B2i32(aB == G)|base.B2i32(F == G) != 0 {
		goto F
	}
	r = l
G:
	aE = m.G1
	if aE == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = 1
	aP = m.G1
	if aP == J {
		u = j
		v = k
		w = J
		goto a
	}
	s = I
	goto w
z:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = ar
	goto A
I:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + H
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = l
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + H
	I = 0
	goto c
B:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto C
D:
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	l = aA
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn4432(m, l, 8, 40)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto I
	}
	r = aC
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 2
	I = r
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	goto y
t:
	m.StepsLeft = b - 1
	aS = Fn4744(m, t, f, g)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		u = t
		v = k
		w = 2
		goto a
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn6560(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, i, j, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18068268 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18068268)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if ab == 127 {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16799788)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6564(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, i, j, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18068268 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18068268)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if ab != 0 {
		goto x
	}
	x = 6
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 0
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16799788)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6650(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, g, aa, ab, ac, ad, c, A, B, C, ae int32
	var af, ag, ah, ai, aj, ak, o, al, p, D, E, q, r, h, am, F int32
	var an, ao, i, ap, j, aq, s, G, d, H, ar, t, as, I, u, v int32
	var J, at, e, au, av, k, aw, w, ax, K, ay, az, aA, aB, aC, L int32
	var aD, aE, x, N, aF, aG, aH, aI, aJ, aK, aL, O, aM, aN, l, aO int32
	var y, z, aP, P, aQ, aR, aS, aT, aU, aV, aW, aX, Q, aY, aZ, a0 int32
	var R, a1, a2, S, T, U, a3, a4, a5, a6, a7, a8, n, a9, ba, bb int32
	f = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	c = l0
	A = f
	B = f
	C = f
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	o = f
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	q = A
	r = B
	h = C
j:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(o == F) != 0 {
		goto k
	}
	i = r
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	w = q
n:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = aa
	A = ab
	B = ad
	C = ac
	goto f
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = U
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = ak
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(c+24)))
	D = p << 1
	if p != 0 {
		goto r
	}
	E = 8
s:
	q = D
	r = p
	h = E
	goto j
r:
	E = D
	goto s
k:
	m.StepsLeft = b - 1
	an = Fn4506(m, h, 4)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		S = q
		T = r
		U = 0
		goto c
	}
	i = an
	goto l
m:
	j = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if j == 0 {
		goto t
	}
	if 1073741824 <= uint32(j) {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = j << 2
	if G == 0 {
		d = s
		goto d
	}
	base.MemoryCopy(m, i, s, G)
	d = s
d:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = h
	H = 16
	*(*int32)(unsafe.Add(a, uint32(c+H))) = i
	ar = m.G0
	t = ar - H
	m.G0 = t
	if d == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[38]))
	if as != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = t + 16
	m.StepsLeft = b
	return
u:
	w = j
	goto n
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = aq
	goto d
v:
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	if I == 0 {
		goto w
	}
	e = I
x:
	if e == 0 {
		k = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[66]))
	if au != 0 {
		k = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+328)))
	m.StepsLeft = b - 1
	Fn4507(m, av, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	aw = Fn4417(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, aw, d)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	v = 0
	if u == v {
		k = v
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if J == 0 {
		k = v
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+12)))
	e = at
	goto x
o:
	K = 0
	ay = m.G1
	if ay == 2 {
		goto y
	}
	x = 4
	N = K
z:
	aF = m.G1
	if aF == 2 {
		goto A
	}
	O = K
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	y = x
	z = N
D:
	aP = m.G1
	P = 0
	if base.B2i32(aP == P)|base.B2i32(O == P) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
H:
	R = 1
	a1 = m.G1
	if a1 == R {
		S = w
		T = i
		U = R
		goto c
	}
	goto p
y:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = aD
	N = aE
	goto z
I:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = z
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
	goto H
A:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aL
	goto B
C:
	aN = m.G0
	l = aN - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	y = aO
	z = l
	goto D
E:
	m.StepsLeft = b - 1
	Fn3962(m, y, 16957968, z)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto I
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ax, ay, az, aA, aB, j, aC, aD, aE, aF, B, C, Z, D, aG int32
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, k, aP, aa, ab, aQ, aR, aS int32
	var aT, aU, l, aV, aW, aX, aY, E, n, o, ac, aZ, a0, a1, a2, a3 int32
	var a4, a5, F, a6, a7, ad, g, a8, ae, a9, ba, G, bb, H, bc, I int32
	var bd, be, af, bf, ag, ah, bg, bh, bi, bj, bk, bl, p, bm, bn, bo int32
	var ai, bp, d, bq, br, h, bs, aj, bt, bu, ak, bv, J, bw, q, bx int32
	var by, bz, bA, bB, bC, K, bD, bE, bF, r, L, N, bG, bH, bI, bJ int32
	var bK, bL, bM, O, bN, al, bO, bP, bQ, am, bR, bS, an, bT, bU, bV int32
	var bW, bX, bY, P, bZ, b0, b1, b2, b3, ao, b4, b5, b6, b7, b8, Q int32
	var b9, ca, cb, e, s, t, cc, cd, ce, cf, cg, ch, ci, ap, cj, aq int32
	var ck, cl, ar, u, R, cm, cn, as, co, cp, S, v, cq, at, i, au int32
	var cr, T, U, c, cs, ct, av, V, cu, W, X, cv, aw, cw, cx, cy int32
	var cz, cA, cB, cC, cD, Y, cE, cF, cG, cH, cI, w, x, y, cJ, cK int32
	var cL, cM, cN, cO, z, cP, cQ, cR int32
	_, _ = bQ, cw
	A = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	B = l0
	C = l1
	Z = A
	D = A
l:
	aG = m.G1
	if aG == 2 {
		goto m
	}
	f = A
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	k = Z
p:
	aP = m.G1
	aa = 0
	if base.B2i32(aP == aa)|base.B2i32(f == aa) != 0 {
		goto q
	}
	d = D
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	h = k
t:
	bs = m.G1
	if h != 0 {
		goto u
	}
	aj = 1
v:
	if aj != 0 {
		goto w
	}
	q = h
x:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = aC
	C = aF
	Z = aD
	D = aE
	goto l
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = y
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	m.StepsLeft = b
	return 0
m:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	f = aM
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, _consts[67]))
	k = aO
	goto p
q:
	ab = 0
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	E = k
	n = 16952851
	o = 24
	ac = ab
E:
	aZ = m.G1
	if aZ == 2 {
		goto F
	}
	F = ab
G:
	a6 = m.G1
	if a6 == 0 {
		goto H
	}
	g = ac
I:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(F == ae) != 0 {
		goto J
	}
	G = n
K:
	bb = m.G1
	if bb == 0 {
		goto L
	}
	H = G
M:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(F == 1) != 0 {
		goto N
	}
	af = o
O:
	bf = m.G1
	if bf == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		w = k
		x = D
		y = 0
		goto a
	}
	d = ai
	goto r
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 16
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = aV
	n = aY
	o = aW
	ac = aX
	goto E
f:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ah
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	ai = 0
	goto e
F:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	F = a5
	goto G
H:
	a7 = m.G0
	ad = a7 - 16
	m.G0 = ad
	g = ad
	goto I
J:
	m.StepsLeft = b - 1
	a9 = Fn7512(m, n, o)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ag = n
		ah = 0
		goto f
	}
	G = a9
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	H = g + 12
	goto M
N:
	I = 1
	m.StepsLeft = b - 1
	bd = Fn6056(m, I, H, E)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == I {
		ag = H
		ah = I
		goto f
	}
	af = bd
	goto O
P:
	m.G0 = g + 16
	ai = af
	goto e
s:
	br = *(*int32)(unsafe.Add(a, _consts[68]))
	h = br
	goto t
u:
	aj = bs
	goto v
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto Q
	}
	J = h
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
T:
	q = J
	goto x
Q:
	m.StepsLeft = b - 1
	bu = Fn7908(m, 16820490, 7)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bv = m.G1
	if bv == ak {
		w = h
		x = d
		y = ak
		goto a
	}
	J = bu
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[68])) = J
	goto T
y:
	by = m.G1
	if by == 2 {
		goto U
	}
	r = d
	L = q
	N = C
V:
	bG = m.G1
	if bG == 2 {
		goto W
	}
	O = 0
X:
	bN = m.G1
	al = 0
	if base.B2i32(bN == al)|base.B2i32(O == al) != 0 {
		goto Y
	}
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(O == 1) != 0 {
		goto aa
	}
ab:
	bS = m.G1
	if bS == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = m.G1
	if b2 == 1 {
		w = q
		x = d
		y = 2
		goto a
	}
	goto z
U:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	r = bD
	L = bE
	N = bF
	goto V
h:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = an
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	goto g
W:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	O = bM
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8467(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		an = 0
		goto h
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn8470(m, r, L, N)
	a = m.M
	b = m.StepsLeft
	am = 1
	bR = m.G1
	if bR == am {
		an = am
		goto h
	}
	goto ab
A:
	ao = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	e = ao
	s = d
	t = B
ad:
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	ap = ao
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	U = e
	c = t
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	W = U
	X = c
aj:
	cv = m.G1
	aw = 0
	if base.B2i32(cv == aw)|base.B2i32(ap == aw) != 0 {
		goto ak
	}
b:
	cH = m.G1
	if cH == 1 {
		w = q
		x = d
		y = 3
		goto a
	}
	goto B
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e = b9
	s = ca
	t = cb
	goto ad
al:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	goto b
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ap = ci
	goto af
ag:
	if t == 10 {
		goto am
	}
	T = t
an:
	U = base.B2i32(s == T)
	c = T
	goto ah
am:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ar = ck + cl<<2
	if uint32(aq) < uint32(ar) {
		goto ao
	}
ap:
	i = 0
c:
	if i != 0 {
		goto aq
	}
	au = e + 76
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(au)))
	T = cr
	goto an
ao:
	u = aq
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(u+16)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cm&128 != 0 {
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u+8)))
	as = 4
	co = *(*int32)(unsafe.Add(a, uint32(cn+as)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+84))))
	switch cp&31 - as {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
d:
	at = u + 28
	if uint32(at) < uint32(ar) {
		u = at
		goto as
	}
	goto ap
au:
	S = R - 12
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	if v == 0 {
		goto i
	}
	if v&3 != 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if cq&31 == 26 {
		goto d
	}
	i = S
	goto c
at:
	i = R - 12
	goto c
i:
	if v&1 == 0 {
		i = S
		goto c
	}
	goto d
aq:
	au = i
	goto ar
ai:
	if U != 0 {
		goto b
	}
	if c == 0 {
		V = c
		goto j
	}
	if c&3 != 0 {
		V = c
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if ct&31 == 26 {
		goto av
	}
	av = c
aw:
	V = av
j:
	cu = *(*int32)(unsafe.Add(a, _consts[69]))
	W = cu
	X = V
	goto aj
av:
	av = 2
	goto aw
ak:
	m.StepsLeft = b - 1
	cw = Fn8469(m, s, W, X)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto al
	}
	goto b
C:
	m.StepsLeft = b
	return d
}
func Fn6724(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Q, R, S, T, U, h, V, W, X, Y, c, x, y, z, Z int32
	var aa, ab, ac, ad, ae, af, o, ag, ah, A, B, e, p, i, ai, aj int32
	var j, ak, C, al, am, f, q, an, ao, ap, aq, ar, D, as, d, r int32
	var at, s, E, t, F, au, k, av, u, aw, ax, G, H, ay, az, I int32
	var aA, l, v, w, aB, aC, J, aD, K, aE, aF, aG, aH, L, N, O int32
	var P, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ int32
	g = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	c = l0
	x = g
	y = g
	z = g
f:
	Z = m.G1
	if Z == 2 {
		goto g
	}
	o = g
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	e = x
	p = y
	i = z
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	j = p
l:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(o == C) != 0 {
		goto m
	}
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	l = c
	v = j
	w = i
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	K = l
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
a:
	aH = m.G1
	if aH == 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = V
	x = Y
	y = W
	z = X
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	m.StepsLeft = b
	return
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = af
	goto h
i:
	ah = m.G0
	A = ah - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	e = A
	p = B
	i = base.B2i32(B == 0)
	goto j
k:
	if i != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	j = aj
	goto l
m:
	m.StepsLeft = b - 1
	Fn4483(m, j)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		L = c
		N = j
		O = i
		P = 0
		goto c
	}
	goto n
o:
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	if an == f {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if ap != 0 {
		d = f
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[70]))
	if aq != 0 {
		d = f
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if ar&1 != 0 {
		d = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if D == 0 {
		d = 1
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(D+332)))
	d = base.B2i32(as == 0)
b:
	if d == 0 {
		goto x
	}
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if I == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = aA
	v = I
	w = e + 12
	goto p
v:
	ao = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if ao != 1 {
		d = f
		goto b
	}
	goto w
x:
	r = 0
	at = m.G0
	s = at - 16
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	if E == r {
		goto z
	}
	k = E
A:
	if k != 0 {
		goto B
	}
C:
	u = k
d:
	m.StepsLeft = b - 1
	aw = Fn4417(m, u)
	a = m.M
	b = m.StepsLeft
	G = aw
D:
	H = 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	m.G0 = s + H
	if int32(uint32(ay)>>7) == 0 {
		goto a
	}
	goto y
E:
	ax = *(*int32)(unsafe.Add(a, uint32(k+328)))
	G = ax
	goto D
z:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	if t == 0 {
		u = r
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if F == 0 {
		u = r
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(F+12)))
	k = au
	goto A
B:
	av = *(*int32)(unsafe.Add(a, _consts[66]))
	if av == 0 {
		goto E
	}
	goto C
q:
	m.StepsLeft = b - 1
	aC = Fn7433(m, v, l, w)
	a = m.M
	b = m.StepsLeft
	J = 1
	aD = m.G1
	if aD == J {
		L = l
		N = v
		O = w
		P = J
		goto c
	}
	K = aC
	goto r
s:
	if K == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(aF+9))) = uint8(aG)
	goto a
t:
	m.G0 = e + 16
	goto u
}
func Fn6763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, i, j, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18069576 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18069576)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w+2504)))
	x = 1
	m.StepsLeft = b
	return ab<<(uint(x)%32) | x
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16915853)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, R, S, T, U, V, I, W, X, d, s, Y, Z, aa, ab, ac int32
	var ad, ae, h, af, J, t, ag, ah, ai, aj, ak, u, al, am, an, i int32
	var K, v, ao, ap, aq, ar, as, at, au, j, av, aw, L, e, ax, N int32
	var ay, az, f, aA, k, aB, l, aC, aD, aE, n, aF, O, aG, aH, o int32
	var aI, aJ, aK, w, aL, aM, aN, x, y, z, aO, aP, aQ, aR, aS, aT int32
	var A, aU, aV, aW, aX, aY, P, aZ, a0, B, a1, p, q, a2, C, a3 int32
	var a4, c, a5, D, a6, a7, a8, r, a9, ba, bb, g, bc, E, F, G int32
	var bd, be, bf, bg, bh, bi, Q, bj, bk, bl int32
	var bm float64
	H = 0
	R = m.G1
	if R == 2 {
		goto f
	}
	d = l0
	s = H
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	h = H
i:
	af = m.G1
	J = 0
	if base.B2i32(af == J)|base.B2i32(h == J) != 0 {
		goto j
	}
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	p = d
	q = s
m:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	c = p
o:
	a5 = m.G1
	if a5 != 0 {
		goto p
	}
	D = base.B2i32(c == 0)
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	r = c
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	g = r
a:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	X = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = W
	s = X
	goto g
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = G
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = F
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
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
	h = ae
	goto i
j:
	t = 0
	ag = m.G1
	if ag == 2 {
		goto x
	}
	i = d
	K = t
	v = t
y:
	ao = m.G1
	if ao == 2 {
		goto z
	}
	j = t
A:
	av = m.G1
	if av == 0 {
		goto B
	}
	e = K
C:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(j == N) != 0 {
		goto D
	}
	f = i
E:
	aA = m.G1
	if aA != 0 {
		goto F
	}
	k = base.B2i32(f == -1)
G:
	aB = m.G1
	if aB == 0 {
		goto H
	}
	n = f
I:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 1) != 0 {
		goto J
	}
K:
	aH = m.G1
	if aH == 0 {
		goto L
	}
	o = n
d:
	aI = m.G1
	if aI == 0 {
		goto M
	}
	w = o
N:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
P:
	aN = m.G1
	if aN == 0 {
		goto Q
	}
e:
	aX = m.G1
	if aX == 1 {
		E = d
		F = s
		G = 0
		goto b
	}
	goto k
x:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(u)+8))
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = al
	K = an
	v = am
	goto y
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	goto e
z:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto A
B:
	aw = m.G0
	L = aw - 16
	m.G0 = L
	e = L
	goto C
D:
	m.StepsLeft = b - 1
	ay = Fn3537(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = i
		y = v
		z = 0
		goto c
	}
	f = ay
	goto E
F:
	k = v
	goto G
H:
	if k != 0 {
		aE = *(*int32)(unsafe.Add(a, _consts[35]))
		n = aE
		goto I
	}
	if 3 <= uint32(f) {
		goto R
	}
S:
	m.G0 = e + 16
	goto e
R:
	m.StepsLeft = b - 1
	l = Fn3544(m, f)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aC != 1 {
		o = l
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn3534(m, l)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		o = l
		goto d
	}
	goto S
J:
	m.StepsLeft = b - 1
	Fn3962(m, n, 16798034, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aG = m.G1
	if aG == O {
		x = n
		y = k
		z = O
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	w = aK
	goto N
O:
	m.StepsLeft = b - 1
	Fn3962(m, w, 16816717, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		x = w
		y = k
		z = 2
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = d + 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aZ&32 != 0 {
		goto T
	}
	B = P
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	p = B + a1
	q = B
	goto m
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	B = a0
	goto U
n:
	C = 1
	m.StepsLeft = b - 1
	a3 = Fn6881(m, q, p, 0, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == C {
		E = p
		F = q
		G = C
		goto b
	}
	c = a3
	goto o
p:
	D = q
	goto q
r:
	if D != 0 {
		g = c
		goto a
	}
	if c&3 != 0 {
		g = c
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 4 {
		g = c
		goto a
	}
	bm = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_eq(bm, float64(0)) != 0 {
		g = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[73]))
	r = a8
	goto s
t:
	m.StepsLeft = b - 1
	Fn3962(m, r, 16777945, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		E = r
		F = D
		G = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return g
}
func Fn6947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aF, aG, aH, aI, aJ, A, aK, aL, aM, k, B, ag, aN, aO, aP int32
	var aQ, aR, aS, aT, l, aU, aV, n, o, p, aW, ah, C, aX, aY, g int32
	var aZ, D, a0, a1, q, a2, r, a3, a4, a5, a6, a7, h, a8, a9, ba int32
	var bb, bc, c, d, E, F, G, bd, be, bf, bg, bh, bi, bj, s, bk int32
	var ai, bl, bm, H, bn, t, bo, bp, aj, I, bq, J, ak, al, u, v int32
	var K, w, am, an, br, bs, ao, bt, ap, L, bu, bv, bw, N, x, bx int32
	var by, bz, aq, O, bA, P, Q, R, S, T, U, bB, bC, bD, bE, bF int32
	var bG, i, bH, bI, bJ, ar, as, bK, f, at, bL, au, bM, V, bN, bO int32
	var bP, bQ, bR, W, bS, bT, bU, j, av, aw, bV, bW, bX, bY, bZ, b0 int32
	var b1, ax, b2, ay, b3, y, z, b4, az, X, b5, b6, e, b7, Y, aA int32
	var b8, aB, aC, b9, ca, cb, cc, cd, ce, Z, cf, cg, ch, aD, ci, aE int32
	var aa, cj, ab, ac, ad, ck, cl, cm, cn, co, cp, ae, cq, cr, cs int32
	af = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	k = l0
	B = l1
	ag = af
h:
	aN = m.G1
	if aN == 2 {
		goto i
	}
	l = af
j:
	aU = m.G1
	if aU == 0 {
		goto k
	}
	o = B
	p = ag
l:
	aW = m.G1
	ah = 0
	if base.B2i32(aW == ah)|base.B2i32(l == ah) != 0 {
		goto m
	}
	g = o
n:
	aZ = m.G1
	if aZ != 0 {
		goto o
	}
	D = base.B2i32(0 <= g)
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	q = D
r:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	f = g
t:
	at = 1
	bL = m.G1
	au = 0
	if base.B2i32(bL == au)&base.B2i32(au <= f+1073741824) != 0 {
		aa = f<<(uint(at)%32) | at
		goto c
	}
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
	aE = f
v:
	aa = aE
c:
	cj = m.G1
	if cj == 0 {
		goto w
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
	A = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = aK
	B = aM
	ag = aL
	goto h
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ad
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = p
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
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
	l = aT
	goto j
k:
	aV = m.G0
	n = aV - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	o = n + 12
	p = n
	goto l
m:
	C = 0
	m.StepsLeft = b - 1
	aX = Fn6948(m, k, o, C, C)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ab = k
		ac = o
		ad = C
		goto a
	}
	g = aX
	goto n
o:
	D = k
	goto p
q:
	if D == 0 {
		aa = 2
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = a1
	goto r
s:
	r = 0
	a3 = m.G1
	if a3 == 2 {
		goto x
	}
	c = q
	d = g
	E = r
	F = r
	G = r
y:
	bd = m.G1
	if bd == 2 {
		goto z
	}
	s = r
A:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(s == ai) != 0 {
		goto B
	}
	H = E
C:
	bn = m.G1
	if bn != 0 {
		goto D
	}
	t = base.B2i32(d < 0)
E:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto F
	}
	if t != 0 {
		O = d
		goto d
	}
	if H != 0 {
		O = d
		goto d
	}
	aj = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&8192 != 0 {
		goto G
	}
	J = aj
H:
	ak = 127
	al = int32(uint32(I)>>22) & ak
	u = al
	v = J
	K = I
	w = d + J
	am = base.B2i32(al != ak)
I:
	if am != 0 {
		goto J
	}
	an = 1
K:
	if an != 0 {
		goto L
	}
	L = u
M:
	bu = m.G1
	if bu == 0 {
		goto N
	}
	N = c
	x = L
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 2) != 0 {
		goto P
	}
	aq = x
Q:
	O = aq
d:
	bA = m.G1
	if bA == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	bK = m.G1
	if bK == as {
		ab = q
		ac = g
		ad = as
		goto a
	}
	f = ar
	goto t
x:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = a8
	d = bc
	E = a9
	F = ba
	G = bb
	goto y
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = U
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = T
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	ar = 0
	goto e
z:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto A
B:
	m.StepsLeft = b - 1
	bl = Fn7571(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		P = c
		Q = d
		R = E
		S = F
		T = G
		U = 0
		goto b
	}
	H = bl
	goto C
D:
	t = F
	goto E
F:
	u = d
	v = H
	K = t
	w = G
	am = t
	goto I
G:
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	J = bq
	goto H
J:
	an = bo
	goto K
L:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 1) != 0 {
		goto S
	}
	ap = u
T:
	L = ap
	goto M
S:
	m.StepsLeft = b - 1
	bs = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bt = m.G1
	if bt == ao {
		P = c
		Q = u
		R = v
		S = K
		T = w
		U = ao
		goto b
	}
	ap = bs
	goto T
N:
	m.StepsLeft = b - 1
	bv = Fn3544(m, L)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	N = bw & 3145728
	x = bv
	goto O
P:
	m.StepsLeft = b - 1
	by = Fn7569(m, v, w, x, N)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		P = N
		Q = x
		R = v
		S = K
		T = w
		U = 2
		goto b
	}
	aq = by
	goto Q
R:
	ar = O
	goto e
u:
	V = 0
	bN = m.G1
	if bN == 2 {
		goto U
	}
	j = f
	av = V
	aw = V
V:
	bV = m.G1
	if bV == 2 {
		goto W
	}
	ax = V
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	y = av
	z = aw
Z:
	b4 = m.G1
	az = 0
	if base.B2i32(b4 == az)|base.B2i32(ax == az) != 0 {
		goto aa
	}
	e = y
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ci = m.G1
	if ci == 1 {
		ab = q
		ac = f
		ad = 2
		goto a
	}
	aE = aD
	goto v
U:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	bT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(W)+8))
	j = bS
	av = bT
	aw = bU
	goto V
ad:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = z
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	aD = 0
	goto f
W:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ax = b1
	goto X
Y:
	ay = j >> 31
	b3 = *(*int32)(unsafe.Add(a, _consts[6]))
	y = b3
	z = ay ^ j - ay
	goto Z
aa:
	X = 1
	m.StepsLeft = b - 1
	b5 = Fn3221(m, y, X, X)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == X {
		goto ad
	}
	e = b5
	goto ab
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y&16384 != 0 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = z
	aB = Y
	aC = 1
af:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aC
	if j < 0 {
		goto ag
	}
ah:
	aD = e
	goto f
ae:
	aA = Y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = aA
	aC = z
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = aB & -8193
	goto ah
w:
	m.G0 = p + 16
	m.StepsLeft = b
	return aa
}
func Fn6957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, J, K, f, s, t, g, u, v, h, i, d, L, j, w, x int64
	var k, l, N, y, z, A int64
	var B, O, P, Q, R, S, n, T, c, U, V, W, X, Y, Z, aa int32
	var o, ab, C, ac, ad, D, ae, af, ag, e, ah, E, ai, aj, p, ak int32
	var F, G, al, H, I, am, an, ao, ap, aq, ar, q, as, at, au int32
	r = 0
	B = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l1
	f = r
	s = r
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	o = B
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	g = s
	C = B
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	i = f
	d = g
j:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(o == D) != 0 {
		goto k
	}
	j = i
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = j
	l = d
n:
	ag = m.G1
	if ag != 0 {
		goto o
	}
	e = 1
p:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	y = k
r:
	aj = m.G1
	if base.B2i32(aj == 0)&base.B2i32(uint64(l) < uint64(y)) != 0 {
		G = e
		goto s
	}
	p = e
a:
	ak = m.G1
	if ak != 0 {
		goto t
	}
	F = 0
u:
	G = F
s:
	al = m.G1
	if al == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 20
	S = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int64)(unsafe.Add(a, uint32(n)+4))
	K = *(*int64)(unsafe.Add(a, uint32(n)+12))
	c = T
	f = K
	s = J
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = z
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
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
	o = aa
	goto f
g:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	g = t
	C = base.B2i32(t != 0)
	goto h
i:
	if C != 0 {
		k = f
		l = g
		goto n
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0+384)))
	v = *(*int64)(unsafe.Add(a, _consts[74]))
	if u == 0 {
		goto w
	}
	h = u
x:
	if h == 0 {
		goto y
	}
	i = v
	d = h
	goto j
w:
	h = v
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = -1
	p = c
	goto a
k:
	m.StepsLeft = b - 1
	L = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		H = c
		z = i
		A = d
		I = 0
		goto b
	}
	j = L
	goto l
m:
	w = j + d
	if uint64(w) < uint64(d) {
		goto z
	}
	x = w
A:
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	p = c
	goto a
z:
	x = -1
	goto A
o:
	e = c
	goto p
q:
	m.StepsLeft = b - 1
	N = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	E = 1
	ai = m.G1
	if ai == E {
		H = e
		z = k
		A = l
		I = E
		goto b
	}
	y = N
	goto r
t:
	F = p
	goto u
v:
	m.StepsLeft = b
	return G
}
func Fn6984(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ab, ac, ad, ae, af, s, ag, ah, c, F, ai, aj, ak, al, am int32
	var an, ao, t, ap, aq, g, ar, e, G, as, at, H, h, u, au, I int32
	var v, av, J, i, aw, ax, ay, az, aA, j, aB, aC, aD, K, L, N int32
	var aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, x, O, aN, k, l, y int32
	var aO, P, aP, aQ, d, aR, z, aS, aT, aU, Q, aV, aW, R, S, T int32
	var aX, aY, aZ, a0, a1, a2, n, a3, a4, a5, U, a6, A, a7, o, p int32
	var a8, a9, B, ba, V, bb, bc, W, X, Y, bd, be, bf, bg, bh, bi int32
	var C, bj, bk, bl int32
	var bm, f, Z, q, bn, D, r, aa float64
	var bo int64
	E = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	c = l0
	F = E
	f = float64(0)
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	t = E
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	g = F
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	h = c
	u = g
	q = f
m:
	au = m.G1
	if h != 0 {
		goto n
	}
	I = 1
o:
	v = 0
	av = m.G1
	if base.B2i32(av == v)|base.B2i32(t == v) != 0 {
		goto p
	}
	J = v
q:
	if J != 0 {
		goto r
	}
	A = u
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	o = h
	p = A
	r = q
b:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
	B = o
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*float64)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ag
	F = ah
	f = bm
	goto g
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = X
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = aa
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 16
	m.StepsLeft = b
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	t = ao
	goto i
j:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = base.B2i32(aq&2 == 0)
	goto k
l:
	if g != 0 {
		o = c
		p = g
		r = f
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		o = c
		p = e
		r = f
		goto b
	}
	G = e + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if as&32 != 0 {
		goto z
	}
	H = G
A:
	if H == 0 {
		o = c
		p = e
		r = f
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(c+404)))
	Z = base.F64_div(base.F64_convert_i64_u(bo), float64(1e+09))
	h = base.F64_eq(Z, float64(0))
	u = 2
	q = Z
	goto m
z:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	H = at
	goto A
n:
	I = au
	goto o
p:
	J = I
	goto q
r:
	i = 0
	aw = m.G1
	if aw == 2 {
		goto B
	}
	D = q
	K = i
	L = i
	N = i
C:
	aE = m.G1
	if aE == 2 {
		goto D
	}
	w = i
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	k = K
	l = L
	y = N
G:
	aO = m.G1
	P = 0
	if base.B2i32(aO == P)|base.B2i32(w == P) != 0 {
		goto H
	}
	d = k
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	z = l
K:
	aS = m.G1
	if aS == 0 {
		goto L
	}
M:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
a:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G1
	if a6 == 1 {
		W = h
		X = u
		aa = q
		Y = 0
		goto c
	}
	A = U
	goto s
B:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	bn = *(*float64)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = bn
	K = aD
	L = aB
	N = aC
	goto C
e:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = T
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*float64)(unsafe.Add(a, uint32(n))) = D
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	U = 0
	goto d
D:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	w = aK
	goto E
F:
	aM = m.G0
	x = aM - 16
	m.G0 = x
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = O
	aN = *(*int32)(unsafe.Add(a, _consts[75]))
	k = O
	l = aN
	y = x
	goto G
H:
	m.StepsLeft = b - 1
	aP = Fn4431(m, k, l, 4, 20)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		R = k
		S = l
		T = 0
		goto e
	}
	d = aP
	goto I
J:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = D
	z = base.B2i32(d == 0)
	goto K
L:
	if z != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aT&8 != 0 {
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn8400(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aV = m.G1
	if aV == Q {
		R = d
		S = z
		T = Q
		goto e
	}
	goto a
O:
	m.G0 = y + 16
	U = d
	goto d
t:
	m.StepsLeft = b
	return A
u:
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	B = a9
	goto v
w:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16832283, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	bb = m.G1
	if bb == V {
		W = B
		X = p
		aa = r
		Y = V
		goto c
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7207(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, ac, ad, i, j, ae int32
	var y, af, ag, z, A, B, ah, ai, aj, ak, al, am, o, an, ao, ap int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	m.StepsLeft = b
	return
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18074364 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18074364)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ab + 256
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ad = ac | 16
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ad)
	m.StepsLeft = b
	return
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16828005)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7239(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, q, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, r, s, t, g, h, U, n int32
	var u, V, v, W, X, Y, w, Z, o, aa, i, j, ab, x, ac, ad int32
	var y, z, A, ae, af, ag, ah, ai, aj, p, ak, al, am int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	m.StepsLeft = b
	return
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 12
	F = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	q = H
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = b
	return
e:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	l = Q
	goto f
g:
	d = q
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	n = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18074492 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if u != 0 {
		n = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18074492)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 == 0 {
		goto v
	}
	o = w
w:
	*(*int64)(unsafe.Add(a, uint32(o))) = 8589934594
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(o+8))) = uint8(aa)
	m.StepsLeft = b
	return
v:
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	o = Z
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16796570)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7300(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, i, j, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18074620 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18074620)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ab == 18074684 {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16796333)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ao, ap, aq, ar, as, K, at, au, av, i, u, S, aw, ax, ay int32
	var az, aA, aB, aC, j, aD, aE, v, aF, T, aG, aH, aI, aJ, aK, U int32
	var aL, aM, w, L, aN, aO, aP, aQ, aR, aS, aT, aU, V, aV, aW, W int32
	var aX, aY, aZ, a0, a1, a2, a3, X, a4, a5, a6, Y, a7, c, a8, e int32
	var a9, ba, bb, k, bc, Z, bd, l, be, bf, bg, bh, bi, x, bj, bk int32
	var bl, bm, d, aa, n, y, bn, bo, bp, bq, br, bs, bt, o, bu, f int32
	var bv, N, ab, ac, ad, z, g, h, bw, O, ae, bx, af, by, bz, bA int32
	var ag, bB, ah, bC, p, bD, bE, bF, ai, bG, bH, q, r, s, bI, bJ int32
	var bK, aj, ak, al, bL, bM, P, bN, bO, bP, A, B, C, D, E, bQ int32
	var bR, bS, bT, bU, bV, F, bW, bX, bY, am, bZ, b0, b1, b2, an, b3 int32
	var t, G, b4, b5, b6, H, I, J, b7, b8, b9, ca, cb, cc, Q, cd int32
	var ce, cf int32
	_ = bF
	R = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	i = l0
	u = l1
	S = R
i:
	aw = m.G1
	if aw == 2 {
		goto j
	}
	j = R
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	v = S
m:
	aF = m.G1
	T = 0
	if base.B2i32(aF == T)|base.B2i32(j == T) != 0 {
		goto n
	}
	c = u
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	e = base.B2i32(c == 0)
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	k = e
s:
	bc = m.G1
	if k != 0 {
		goto t
	}
	Z = 1
u:
	if Z != 0 {
		goto v
	}
w:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	an = c
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	t = an
	G = k
c:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 12
	as = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+8))
	av = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i = at
	u = av
	S = au
	goto i
a:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = I
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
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
	j = aC
	goto k
l:
	aE = *(*int32)(unsafe.Add(a, _consts[76]))
	v = aE
	goto m
n:
	aG = m.G1
	if aG == 2 {
		goto D
	}
	w = u
	L = v
E:
	aN = m.G1
	aO = m.G1
	if aO == 2 {
		goto F
	}
	V = 0
G:
	if base.B2i32(aN == 0)|base.B2i32(V == 0) != 0 {
		goto H
	}
	W = w
I:
	aX = m.G1
	if aX == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = m.G1
	if a7 == 1 {
		H = u
		I = v
		J = 0
		goto a
	}
	c = Y
	goto o
D:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = aL
	L = aM
	goto E
K:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = L
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	Y = 0
	goto e
F:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = aU
	goto G
H:
	m.StepsLeft = b - 1
	aV = Fn8454(m, w, L, 2)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto K
	}
	W = aV
	goto I
J:
	Y = W
	goto e
p:
	e = v
	goto q
r:
	if e != 0 {
		t = c
		G = e
		goto c
	}
	if c&3 != 0 {
		t = c
		G = e
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 8 {
		t = c
		G = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	k = base.B2i32(bb<<7>>31&6 == 0)
	goto s
t:
	Z = bc
	goto u
v:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
M:
	goto w
L:
	l = 0
	be = m.G1
	if be == 2 {
		goto N
	}
	d = i
	aa = l
	n = l
	y = l
O:
	bn = m.G1
	if bn == 2 {
		goto P
	}
	o = l
Q:
	bu = m.G1
	if bu != 0 {
		goto R
	}
	f = base.B2i32(d == 0)
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	ad = l
	z = f
	g = n
	h = y
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
W:
	bx = m.G1
	af = 0
	if base.B2i32(bx == af)|base.B2i32(o == af) != 0 {
		goto X
	}
Y:
	bz = m.G1
	if bz == 0 {
		goto Z
	}
aa:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	p = z
ac:
	bD = m.G1
	if bD == 0 {
		goto ad
	}
ae:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 1) != 0 {
		goto af
	}
f:
	bH = m.G1
	if bH == 0 {
		goto g
	}
	q = p
	r = g
	s = h
d:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(o == 2) != 0 {
		goto ag
	}
ah:
	bK = m.G1
	if bK == 0 {
		goto ai
	}
	aj = q
	ak = r
	al = s
aj:
	bL = m.G1
	if bL == 0 {
		goto ak
	}
	P = d
al:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(o == 3) != 0 {
		goto am
	}
an:
	bP = m.G1
	if bP == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = 1
	bZ = m.G1
	if bZ == am {
		H = c
		I = k
		J = am
		goto a
	}
	goto M
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d = bj
	aa = bk
	n = bm
	y = bl
	goto O
b:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = E
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	goto g
P:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	o = bt
	goto Q
R:
	f = aa
	goto S
T:
	if f != 0 {
		q = f
		r = n
		s = y
		goto d
	}
	if d&3 != 0 {
		q = f
		r = n
		s = y
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&31 != 12 {
		q = f
		r = n
		s = N
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ac = ab & -2
	ad = ac
	z = ac
	g = ab
	h = N
	goto U
V:
	O = ad
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18074620 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ae != 0 {
		O = ae
		goto ap
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn3988(m, z, 18074620)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		A = d
		B = z
		C = g
		D = h
		E = 0
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ag = d + 20
	if g&1 != 0 {
		goto aq
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bB
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	p = base.B2i32(bC == 18074684)
	goto ac
aq:
	ah = ag
	goto ar
ad:
	if p != 0 {
		goto f
	}
	if 33554432 <= uint32(h) {
		aj = p
		ak = g
		al = h
		goto aj
	}
	goto ae
af:
	m.StepsLeft = b - 1
	bF = Fn7342(m, d, 18074684)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bG = m.G1
	if bG == ai {
		A = d
		B = p
		C = g
		D = h
		E = ai
		goto b
	}
	goto f
ag:
	m.StepsLeft = b - 1
	Fn3989(m, d, 16796333)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		A = d
		B = q
		C = r
		D = s
		E = 2
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bM = *(*int32)(unsafe.Add(a, _consts[41]))
	P = bM
	goto al
am:
	m.StepsLeft = b - 1
	Fn3962(m, P, 16841134, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		A = P
		B = aj
		C = ak
		D = al
		E = 3
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	b1 = Fn4702(m, c, 4102, i)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		H = c
		I = k
		J = 2
		goto a
	}
	an = b1
	goto y
z:
	m.StepsLeft = b
	return i
A:
	m.StepsLeft = b - 1
	Fn3965(m, t, 8)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		H = t
		I = G
		J = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7362(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, ab, ac, ad, ae, af, p, ag, ah, ai, c, j, C, aj, ak, al int32
	var am, an, ao, ap, k, aq, ar, D, as, g, E, q, at, F, h, l int32
	var au, G, r, av, H, I, aw, ax, ay, J, K, az, aA, aB, aC, aD int32
	var aE, aF, b, aG, aH, aI, aJ, aK, aL, aM, s, aN, L, n, aO, aP int32
	var N, O, t, i, P, aQ, Q, u, R, aR, S, aS, aT, aU, T, aV int32
	var aW, v, aX, f, aY, aZ, U, a0, V, a1, W, X, a2, a3, a4, a5 int32
	var a6, Y, a7, a8, a9, ba, bb, w, bc, Z, e, bd, be, aa, bf, x int32
	var bg, bh, bi, bj, y, z, A, bk, bl, bm, bn, bo, bp, B, bq, br int32
	var bs int32
	o = 0
	ab = m.G1
	if ab == 2 {
		goto l
	}
	c = l0
	j = l1
	C = o
m:
	aj = m.G1
	if aj == 2 {
		goto n
	}
	k = o
o:
	aq = m.G1
	if aq == 0 {
		goto p
	}
	g = j
	E = o
	q = C
q:
	at = m.G1
	if at == 0 {
		goto r
	}
s:
	ay = m.G1
	J = 0
	if base.B2i32(ay == J)|base.B2i32(k == J) != 0 {
		goto t
	}
	Z = c
u:
	e = Z
a:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	x = g
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
y:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
b:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 12
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = ag
	j = ah
	C = ai
	goto m
f:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = A
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	m.StepsLeft = d
	return 0
n:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	as = *(*int32)(unsafe.Add(a, uint32(D+8)))
	g = D
	E = base.B2i32(as == 18074684)
	q = ar
	goto q
r:
	if E != 0 {
		e = c
		goto a
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	h = c + 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto B
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if au&8220 != 0 {
		goto C
	}
	H = l
D:
	I = H
E:
	aw = *(*int32)(unsafe.Add(a, _consts[25]))
	if I != aw {
		e = c
		goto a
	}
	if c == 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ax&8 != 0 {
		e = c
		goto a
	}
	goto s
j:
	switch c {
	case 0:
		h = 18731348
		goto c
	default:
	case 2:
		goto F
	case 6:
		goto G
	}
	if c&1 != 0 {
		goto H
	}
	F = 18732892
I:
	h = F
	goto c
G:
	h = 18731344
	goto c
F:
	h = 18731340
	goto c
H:
	F = 18731276
	goto I
B:
	I = 0
	goto E
C:
	G = l
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	r = *(*int32)(unsafe.Add(a, uint32(G+20)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if av&8220 != 0 {
		G = r
		goto J
	}
	H = r
	goto D
t:
	K = 0
	az = m.G1
	if az == 2 {
		goto K
	}
	b = c
L:
	aG = m.G1
	if aG == 2 {
		goto M
	}
	s = K
N:
	aN = m.G1
	if aN == 0 {
		goto O
	}
	n = K
P:
	aO = m.G1
	if aO == 0 {
		goto Q
	}
R:
	aU = m.G1
	T = 0
	if base.B2i32(aU == T)|base.B2i32(s == T) != 0 {
		goto S
	}
	v = b
T:
	aX = m.G1
	if aX == 0 {
		goto U
	}
	f = v
d:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
	V = f
W:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G1
	if bc == 1 {
		y = c
		z = g
		A = 0
		goto f
	}
	Z = w
	goto u
K:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	b = aF
	goto L
k:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = X
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + Y
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = W
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + Y
	w = 0
	goto g
M:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	s = aM
	goto N
O:
	L = 0
	n = base.B2i32(b == L) | base.B2i32(b&3 != L)
	goto P
Q:
	if n == 0 {
		goto Y
	}
	N = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(N)%32)&43 != 0 {
		goto Z
	}
	O = 0
aa:
	if O != 0 {
		goto e
	}
	t = b&1 | 20
ab:
	if uint32(t) < 4 {
		goto h
	}
	if t == 26 {
		goto ac
	}
	if n != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&31 != 26 {
		goto e
	}
	if u&127002 == 53274 {
		goto e
	}
	if u&131072 != 0 {
		goto ad
	}
	R = 1610612736
ae:
	S = R
af:
	if S&67633151 != 0 {
		f = b
		goto d
	}
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aT = *(*int32)(unsafe.Add(a, _consts[25]))
	if aS != aT {
		f = b
		goto d
	}
	goto R
ag:
	if i&131072 != 0 {
		f = b
		goto d
	}
	goto h
e:
	aR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	S = aR
	goto af
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aP & 31
	goto ab
Z:
	O = base.B2i32(uint32(N) <= 5)
	goto aa
ac:
	if n != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&127007 == 53274 {
		goto ag
	}
	if i&31 != 26 {
		goto i
	}
	if i&127002 == 53274 {
		goto i
	}
	if i&131072 != 0 {
		goto ah
	}
	P = 1610612736
ai:
	Q = P
aj:
	if Q&67633151 == 0 {
		goto h
	}
	f = b
	goto d
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = aQ
	goto aj
ah:
	P = 1879048193
	goto ai
ad:
	R = 1879048193
	goto ae
S:
	m.StepsLeft = d - 1
	aV = Fn7495(m, b)
	a = m.M
	d = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		W = b
		X = 0
		goto k
	}
	v = aV
	goto T
U:
	w = v
	goto g
V:
	m.StepsLeft = d - 1
	aZ = Fn7541(m, f)
	a = m.M
	d = m.StepsLeft
	U = 1
	a0 = m.G1
	if a0 == U {
		W = f
		X = U
		goto k
	}
	V = aZ
	goto W
X:
	w = V
	goto g
v:
	m.StepsLeft = d - 1
	be = Fn7469(m, g, e)
	a = m.M
	d = m.StepsLeft
	aa = 1
	bf = m.G1
	if bf == aa {
		y = e
		z = g
		A = aa
		goto f
	}
	x = be
	goto w
x:
	if x != 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	goto y
z:
	m.StepsLeft = d - 1
	Fn4436(m, q, e)
	a = m.M
	d = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		y = e
		z = x
		A = 2
		goto f
	}
	goto b
A:
	m.StepsLeft = d
	return 0
}
func Fn7372(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, v, w, x, g, y, z, d, h, A, B, C, D, E int32
	var F, G, i, H, I, j, k, J, l, n, o, K, e, L, f, N int32
	var p, q, O, P, r, Q, R, S, T, U, V, W, s, X, Y, Z int32
	c = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	d = l0
	h = c
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	i = c
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	j = c
	k = c
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	f = h
h:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(i == p) != 0 {
		goto i
	}
j:
	P = m.G1
	if P == 0 {
		goto k
	}
	r = f
l:
	Q = m.G1
	if Q == 0 {
		goto m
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
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = y
	h = z
	goto b
n:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 8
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
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	j = d
	k = I
	goto f
g:
	l = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l & 524287
	o = k + n*20
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o+18))))
	if K == 2 {
		r = n
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(o+12)))
	L = base.B2i32(e != 524287)
	if e != 524287 {
		l = e
		goto o
	}
	f = L
	goto h
i:
	q = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16884467, q)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b
	return r | d&1878523904 | 268435456
}
func Fn7489(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, J, K, L, N, e, O, P, Q, R, c, s, t, u, S int32
	var T, U, V, W, X, Y, k, Z, f, aa, v, g, l, n, ab, w int32
	var x, o, h, ac, y, p, ad, z, ae, af, i, ag, A, B, ah, ai int32
	var q, aj, C, D, r, ak, E, al, F, G, H, am, an, ao, ap, aq int32
	var ar, j, as, at, au int32
	d = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	c = l0
	s = d
	t = d
	u = d
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	k = d
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	v = d
	g = s
	l = t
	n = u
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	o = g
	h = n
k:
	ac = m.G1
	if h != 0 {
		goto l
	}
	y = 1
m:
	p = 0
	ad = m.G1
	if base.B2i32(ad == p)|base.B2i32(k == p) != 0 {
		goto n
	}
	z = p
o:
	if z != 0 {
		goto p
	}
	i = o
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	C = h
s:
	D = i
	r = C
t:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
d:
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
	c = O
	s = P
	t = R
	u = Q
	goto e
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = H
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 16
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
	k = Y
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&8192 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	if f&1073745920 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	v = base.B2i32(uint32(f&532676608) < 12582912)
	g = f
	l = aa
	n = 1
	goto i
j:
	if v != 0 {
		D = g
		r = n
		goto t
	}
	w = 127
	x = int32(uint32(g)>>22) & w
	o = x
	h = base.B2i32(x != w)
	goto k
l:
	y = ac
	goto m
n:
	z = y
	goto o
p:
	m.StepsLeft = b - 1
	ae = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		F = o
		G = h
		H = 0
		goto b
	}
	i = ae
	goto q
r:
	A = 0
	if i < A {
		q = A
		goto c
	}
	B = i & 16777215
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	if ah <= B {
		q = 0
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B<<4)+uint32(_consts[17])))
	q = ai
c:
	aj = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = aj
	goto s
u:
	m.StepsLeft = b - 1
	Fn7490(m, c, l, 0, r)
	a = m.M
	b = m.StepsLeft
	E = 1
	al = m.G1
	if al == E {
		F = D
		G = r
		H = E
		goto b
	}
	goto a
	goto a
}
func Fn7594(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, y, z, A, B, C, p, D, E, b, q, F, G, H, I, J int32
	var K, L, g, N, d, O, P, h, i, r, s, Q, t, R, S, T int32
	var u, e, U, f, V, v, W, X, w, Y, Z, k, aa, ab, ac, l int32
	var n, o, ad, ae, af, ag, ah, ai, x, aj, ak, al int32
	j = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	b = l0
	q = j
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	g = j
f:
	N = m.G1
	if N != 0 {
		goto g
	}
	d = base.B2i32(b == 0)
h:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto i
	}
	if d != 0 {
		f = d
		goto a
	}
	if b&3 != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		f = h
		goto a
	}
	i = h
	r = base.B2i32(h&16415 != 16389)
j:
	if r != 0 {
		goto k
	}
	s = 1
l:
	if s != 0 {
		goto m
	}
	e = i
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	f = e
a:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	w = f
s:
	Y = m.G1
	if Y == 0 {
		goto t
	}
	k = b
u:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	ac = m.G1
	if ac == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = D
	q = E
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 8
	m.StepsLeft = c
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto f
g:
	d = q
	goto h
i:
	i = d
	r = j
	goto j
k:
	s = O
	goto l
m:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(g == t) != 0 {
		goto y
	}
z:
	S = m.G1
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	u = T
B:
	e = u
	goto n
y:
	m.StepsLeft = c - 1
	Fn7533(m, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		l = b
		n = i
		o = 0
		goto b
	}
	goto z
A:
	u = i
	goto B
o:
	if e&524288 != 0 {
		w = e
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e | 524288
	m.StepsLeft = c
	return b
p:
	m.StepsLeft = c - 1
	Fn4072(m, b)
	a = m.M
	c = m.StepsLeft
	v = 1
	W = m.G1
	if W == v {
		l = b
		n = f
		o = v
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	k = Z
	goto u
v:
	m.StepsLeft = c - 1
	Fn3962(m, k, 16860180, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		l = k
		n = w
		o = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7595(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, y, z, A, B, C, p, D, E, b, q, F, G, H, I, J int32
	var K, L, g, N, d, O, P, h, i, r, s, Q, t, R, S, T int32
	var u, e, U, f, V, v, W, X, w, Y, Z, k, aa, ab, ac, l int32
	var n, o, ad, ae, af, ag, ah, ai, x, aj, ak, al int32
	j = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	b = l0
	q = j
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	g = j
f:
	N = m.G1
	if N != 0 {
		goto g
	}
	d = base.B2i32(b == 0)
h:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto i
	}
	if d != 0 {
		f = d
		goto a
	}
	if b&3 != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&2048 != 0 {
		f = h
		goto a
	}
	i = h
	r = base.B2i32(h&16415 != 16389)
j:
	if r != 0 {
		goto k
	}
	s = 1
l:
	if s != 0 {
		goto m
	}
	e = i
n:
	U = m.G1
	if U == 0 {
		goto o
	}
	f = e
a:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	X = m.G1
	if X == 0 {
		goto r
	}
	w = f
s:
	Y = m.G1
	if Y == 0 {
		goto t
	}
	k = b
u:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	ac = m.G1
	if ac == 0 {
		goto x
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
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = D
	q = E
	goto d
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 8
	m.StepsLeft = c
	return 0
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	g = L
	goto f
g:
	d = q
	goto h
i:
	i = d
	r = j
	goto j
k:
	s = O
	goto l
m:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(g == t) != 0 {
		goto y
	}
z:
	S = m.G1
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	u = T
B:
	e = u
	goto n
y:
	m.StepsLeft = c - 1
	Fn7533(m, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		l = b
		n = i
		o = 0
		goto b
	}
	goto z
A:
	u = i
	goto B
o:
	if e&524288 == 0 {
		w = e
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e & -524289
	m.StepsLeft = c
	return b
p:
	m.StepsLeft = c - 1
	Fn4072(m, b)
	a = m.M
	c = m.StepsLeft
	v = 1
	W = m.G1
	if W == v {
		l = b
		n = f
		o = v
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	k = Z
	goto u
v:
	m.StepsLeft = c - 1
	Fn3962(m, k, 16860137, 0)
	a = m.M
	c = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		l = k
		n = w
		o = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, X, Y, Z, aa, ab, p, ac, ad, ae, b, d, D, af, ag, ah int32
	var ai, aj, ak, al, q, am, an, E, e, F, ao, ap, h, aq, r, f int32
	var ar, s, G, as, at, t, H, au, av, u, I, aw, ax, J, i, ay int32
	var v, K, j, az, L, N, aA, O, aB, k, aC, aD, l, aE, w, g int32
	var aF, x, P, aG, aH, y, Q, aI, aJ, z, R, aK, aL, S, n, aM int32
	var A, T, B, aN, U, aO, aP, V, W, aQ, aR, aS, aT, aU, aV, C int32
	var aW, aX, aY int32
	o = 0
	X = m.G1
	if X == 2 {
		goto g
	}
	b = l0
	d = l1
	D = o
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
	e = D
	F = o
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	j = b
n:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(q == L) != 0 {
		goto o
	}
p:
	O = j
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	k = O
a:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	B = k
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	m.StepsLeft = c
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
	b = ac
	d = ad
	D = ae
	goto h
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	m.StepsLeft = c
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
	an = m.G0
	E = an - 32
	m.G0 = E
	e = E
	F = base.B2i32(b != 2)
	goto l
m:
	if F == 0 {
		goto x
	}
	if b == 0 {
		k = b
		goto a
	}
	if b&3 != 0 {
		k = b
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&31 != 5 {
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	h = 0
	aq = m.G0
	r = aq - 16
	if 174 < uint32(d) {
		goto y
	}
	f = d
z:
	if f == 0 {
		v = h
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(ar) <= uint32(f) {
		v = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	G = s + 20
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if as&1 == 0 {
		goto A
	}
	t = G
B:
	H = int32(uint32(f) >> 9)
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(au) <= uint32(H) {
		i = h
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = *(*int32)(unsafe.Add(a, uint32(av+H<<2)))
	if u == 0 {
		i = h
		goto d
	}
	I = u + 20
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if aw&1 != 0 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ax
D:
	i = J + f&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 12
	if i == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+4)))
	v = ay
c:
	K = v
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	j = e + 16
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	O = b
	goto q
y:
	f = int32(uint32(d) >> 4)
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	t = at
	goto B
C:
	J = I
	goto D
E:
	K = 0
	goto F
o:
	N = 0
	m.StepsLeft = c - 1
	Fn3977(m, 16978789, N, j)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		V = j
		W = N
		goto b
	}
	goto p
r:
	m.G0 = e + 32
	m.StepsLeft = c
	return
s:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	l = 0
	aE = m.G0
	w = aE - 16
	if 174 < uint32(d) {
		goto G
	}
	g = d
H:
	if g == 0 {
		A = l
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(aF) <= uint32(g) {
		A = l
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	P = x + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if aG&1 == 0 {
		goto I
	}
	y = P
J:
	Q = int32(uint32(g) >> 9)
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(aI) <= uint32(Q) {
		n = l
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = *(*int32)(unsafe.Add(a, uint32(aJ+Q<<2)))
	if z == 0 {
		n = l
		goto f
	}
	R = z + 20
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if aK&1 != 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aL
L:
	n = S + g&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = w + 12
	if n == 0 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	A = aM
e:
	T = A
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	B = aD
	goto t
G:
	g = int32(uint32(d) >> 4)
	goto H
I:
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	y = aH
	goto J
K:
	S = R
	goto L
M:
	T = 0
	goto N
u:
	m.StepsLeft = c - 1
	Fn3962(m, B, 16860254, e)
	a = m.M
	c = m.StepsLeft
	U = 1
	aO = m.G1
	if aO == U {
		V = B
		W = U
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7674(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, A, B, C, D, E, j, F, G, b, d, H, I, J, K, L int32
	var N, O, g, P, k, Q, R, S, T, l, U, V, n, W, X, o int32
	var p, e, q, r, Y, Z, s, aa, t, h, ab, u, v, ac, ad, f int32
	var ae, af, w, ag, x, y, ah, ai, aj, ak, al, am, z, an, ao, ap int32
	i = 0
	A = m.G1
	if A == 2 {
		goto e
	}
	b = l0
	d = i
f:
	H = m.G1
	if H == 2 {
		goto g
	}
	g = i
h:
	P = m.G1
	k = 0
	if base.B2i32(P == k)|base.B2i32(g == k) != 0 {
		goto i
	}
j:
	R = m.G1
	S = m.G1
	if S != 0 {
		goto k
	}
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T & -1073754113
a:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	l = b + 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if U&32 != 0 {
		goto l
	}
	n = l
m:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	o = 127
	p = int32(uint32(X)>>22) & o
	e = p
	q = base.B2i32(p != o)
n:
	if q != 0 {
		goto o
	}
	r = 1
p:
	if r != 0 {
		goto q
	}
	h = e
r:
	ab = m.G1
	if ab == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = F
	d = G
	goto f
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 8
	m.StepsLeft = c
	return 0
g:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto h
i:
	m.StepsLeft = c - 1
	Fn7554(m, b)
	a = m.M
	c = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		x = d
		y = 0
		goto b
	}
	goto j
k:
	e = d
	q = d
	goto n
l:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	n = V
	goto m
o:
	r = R
	goto p
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	t = e
u:
	h = t
	goto r
t:
	m.StepsLeft = c - 1
	Z = Fn3537(m, b)
	a = m.M
	c = m.StepsLeft
	s = 1
	aa = m.G1
	if aa == s {
		x = e
		y = s
		goto b
	}
	t = Z
	goto u
s:
	u = 0
	if h < u {
		f = u
		goto c
	}
	v = h & 16777215
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	if ac <= v {
		f = 0
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v<<4)+uint32(_consts[17])))
	f = ad
c:
	ae = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ae != 1 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if af&1 != 0 {
		goto d
	}
	w = 1048576
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w | ag&-3145729
	m.StepsLeft = c
	return b
d:
	w = 2097152
	goto v
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, p, A, B, C, i, j, d, D, E, F, G int32
	var H, I, J, e, K, t, L, N, c, O, k, P, Q, l, R, S int32
	var u, T, q, U, r, V, W, X, n, Y, Z, aa, o, ab, ac, ad int32
	var f, g, h, ae, af, ag, ah, ai, aj, s, ak, al, am int32
	v = m.G1
	if v == 2 {
		goto b
	}
	i = l0
	j = l1
	d = l2
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	e = 0
e:
	K = m.G1
	t = 0
	if base.B2i32(K == t)|base.B2i32(e == t) != 0 {
		goto f
	}
	c = j
g:
	O = m.G1
	if O != 0 {
		goto h
	}
	k = base.B2i32(c != 2)
i:
	P = m.G1
	if P == 0 {
		goto j
	}
	l = k
k:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	q = l
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	r = q
o:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(e == 2) != 0 {
		goto p
	}
	n = r
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(e == 3) != 0 {
		goto r
	}
	o = c
s:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(e == 4) != 0 {
		goto t
	}
u:
	ad = m.G1
	if ad == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i = A
	j = B
	d = C
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
	m.StepsLeft = b
	return 0
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	e = J
	goto e
f:
	m.StepsLeft = b - 1
	L = Fn7812(m, i, j)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		f = i
		g = j
		h = 0
		goto a
	}
	c = L
	goto g
h:
	k = i
	goto i
j:
	if k != 0 {
		r = k
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[25]))
	l = Q
	goto k
l:
	m.StepsLeft = b - 1
	S = Fn7526(m, l, d)
	a = m.M
	b = m.StepsLeft
	u = 1
	T = m.G1
	if T == u {
		f = l
		g = c
		h = u
		goto a
	}
	q = S
	goto m
n:
	m.StepsLeft = b
	return q
p:
	m.StepsLeft = b - 1
	W = Fn7634(m, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		f = r
		g = c
		h = 2
		goto a
	}
	n = W
	goto q
r:
	m.StepsLeft = b - 1
	Z = Fn7591(m, d, 0, n)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		f = n
		g = c
		h = 3
		goto a
	}
	o = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn7577(m, o, d)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		f = n
		g = o
		h = 4
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return o
}
func Fn7739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, j, R, S, T, g, k, c, U, V, W int32
	var X, Y, Z, aa, e, ab, t, l, n, ac, u, ad, ae, v, af, ag int32
	var ah, ai, aj, ak, al, am, an, f, ao, ap, aq, ar, as, at, au, w int32
	var av, aw, ax, o, ay, x, y, az, aA, aB, aC, aD, aE, aF, z, aG int32
	var aH, aI, aJ, aK, A, aL, aM, B, aN, aO, aP, aQ, aR, aS, aT, d int32
	var aU, aV, aW, aX, aY, aZ, a0, p, a1, q, a2, a3, C, D, E, r int32
	var a4, F, a5, a6, a7, G, a8, a9, H, ba, bb, bc, bd, be, I, bf int32
	var bg, bh, bi, bj, bk, bl, J, bm, bn, K, bo, h, bp, bq, br, bs int32
	var bt, bu, s, bv, bw, bx int32
	i = 0
	L = m.G1
	if L == 2 {
		goto h
	}
	g = l0
	k = l1
	c = l2
i:
	U = m.G1
	if U == 2 {
		goto j
	}
	e = i
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
	l = i
	n = i
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	u = l
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
q:
	ae = m.G1
	v = 0
	if base.B2i32(ae == v)|base.B2i32(e == v) != 0 {
		goto r
	}
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
e:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	K = g
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = R
	k = S
	c = T
	goto i
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = h
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	m.StepsLeft = b
	return 0
j:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = aa
	goto k
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	l = base.B2i32(t&542720 == 0)
	n = t
	goto m
n:
	if l != 0 {
		goto e
	}
	u = base.B2i32(c == 0)
	goto o
p:
	if u != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	if n&16415 != 16389 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n & -16411
	goto q
r:
	m.StepsLeft = b - 1
	Fn4074(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		h = 0
		goto b
	}
	goto a
s:
	ah = m.G1
	if ah == 2 {
		goto y
	}
	f = c
z:
	ao = m.G1
	if ao == 2 {
		goto A
	}
	w = 0
B:
	av = m.G1
	if av == 0 {
		goto C
	}
	o = f
D:
	ay = m.G1
	x = 0
	if base.B2i32(ay == x)|base.B2i32(w == x) != 0 {
		goto E
	}
F:
	aA = m.G1
	if aA == 0 {
		goto G
	}
c:
	A = 1
	aL = m.G1
	if aL == A {
		h = A
		goto b
	}
	goto t
y:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	f = an
	goto z
H:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = y
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	z = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + z
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = o
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + z
	goto c
A:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	w = au
	goto B
C:
	if f == 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aw&8 == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	o = ax
	goto D
E:
	y = 0
	m.StepsLeft = b - 1
	Fn3962(m, o, 16900647, y)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto H
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = 0
	aN = m.G1
	if aN == 2 {
		goto I
	}
	d = c
J:
	aU = m.G1
	if aU == 2 {
		goto K
	}
	p = B
L:
	a1 = m.G1
	if a1 != 0 {
		goto M
	}
	q = base.B2i32(d == 0)
N:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto O
	}
	if q != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		goto d
	}
	D = base.B2i32(C&16415 != 16389)
P:
	if D != 0 {
		goto Q
	}
	E = 1
R:
	r = 0
	a4 = m.G1
	if base.B2i32(a4 == r)|base.B2i32(p == r) != 0 {
		goto S
	}
	F = r
T:
	if F != 0 {
		goto U
	}
V:
	a6 = m.G1
	if a6 == 0 {
		goto f
	}
d:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(p == 1) != 0 {
		goto W
	}
X:
	a9 = m.G1
	if a9 == 0 {
		goto Y
	}
f:
	bk = m.G1
	if bk == 1 {
		h = 2
		goto b
	}
	goto e
I:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aT
	goto J
g:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + I
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = d
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + I
	goto f
K:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	p = a0
	goto L
M:
	q = B
	goto N
O:
	D = q
	goto P
Q:
	E = a2
	goto R
S:
	F = E
	goto T
U:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		H = 0
		goto g
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	a8 = m.G1
	if a8 == G {
		H = G
		goto g
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	J = 1
	m.StepsLeft = b - 1
	bm = Fn7810(m, g, k, c, J)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == J {
		h = 3
		goto b
	}
	K = bm
	goto w
x:
	m.StepsLeft = b
	return K
}
func Fn7752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, C, D, E, F, G, f, H, I, J, K, d, g, h, u, L int32
	var N, O, P, Q, R, S, i, T, j, U, V, e, c, W, v, X int32
	var w, Y, Z, n, aa, x, ab, ac, k, ad, ae, y, af, o, ag, p int32
	var z, ah, A, B, ai, aj, q, r, s, ak, al, am, an, ao, ap, l int32
	var aq, ar, as int32
	t = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	d = l0
	g = l1
	h = l2
	u = t
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	i = t
e:
	T = m.G1
	if T != 0 {
		goto f
	}
	j = base.B2i32(uint32(d-3) <= 4294967293)
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	e = d
	c = j
i:
	W = m.G1
	if e != 0 {
		goto j
	}
	v = 1
k:
	if v != 0 {
		goto l
	}
	x = e
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	k = x
o:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	o = k
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	p = o
	z = c
s:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = H
	g = K
	h = I
	u = J
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = s
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 16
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
	i = S
	goto e
f:
	j = u
	goto g
h:
	if j != 0 {
		p = d
		z = j
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	e = base.B2i32(d != 1)
	c = V
	goto i
j:
	v = W
	goto k
l:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(i == w) != 0 {
		goto w
	}
	n = e
x:
	aa = m.G1
	if aa == 0 {
		goto y
	}
	x = n
	goto m
w:
	m.StepsLeft = b - 1
	Y = Fn7820(m, h, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		q = e
		r = c
		s = 0
		goto a
	}
	n = Y
	goto x
y:
	m.StepsLeft = b
	return n
n:
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	k = ac
	goto o
p:
	m.StepsLeft = b - 1
	ae = Fn7821(m, h, c, k, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	af = m.G1
	if af == y {
		q = k
		r = c
		s = y
		goto a
	}
	o = ae
	goto q
r:
	m.StepsLeft = b
	return o
t:
	A = 1
	B = 2
	m.StepsLeft = b - 1
	Fn8570(m, p, A, B)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == A {
		q = p
		r = z
		s = B
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, D, E, F, G, d, H, I, J, K, L, e, r, s, t int32
	var u, N, O, P, Q, R, S, T, v, U, l, w, V, W, i, X int32
	var x, n, y, f, Y, j, o, z, g, Z, aa, k, ab, A, B, ac int32
	var ad, p, ae, af, q, ag, ah, ai, aj, ak, al, am, an, h, ao, ap int32
	var aq int32
	c = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	e = l0
	r = c
	s = c
	t = c
	u = c
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	v = c
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	n = r
	y = s
	f = t
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	j = e
	o = u
i:
	z = n
	g = y
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z == 0 {
		goto k
	}
	k = z
l:
	ab = m.G1
	A = 0
	if base.B2i32(ab == A)|base.B2i32(v == A) != 0 {
		goto m
	}
	p = k
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
a:
	ah = m.G1
	if ah == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = H
	r = L
	s = I
	t = J
	u = K
	goto c
q:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = B
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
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
	v = T
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	w = l + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if V&32 != 0 {
		goto r
	}
	i = w
s:
	X = *(*int32)(unsafe.Add(a, uint32(l+12)))
	x = i + X
	n = base.B2i32(uint32(x) <= uint32(i))
	y = i
	f = x
	goto g
r:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	i = W
	goto s
h:
	if n != 0 {
		goto a
	}
	j = e + 8
	o = e + 4
	goto i
k:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	k = aa
	goto l
m:
	B = 0
	m.StepsLeft = b - 1
	ac = Fn7104(m, k, g, f, g, B)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto q
	}
	p = ac
	goto n
o:
	if p <= 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
	q = p + g
	ag = base.B2i32(uint32(q) < uint32(f))
	if uint32(q) < uint32(f) {
		z = ag
		g = q
		goto j
	}
	goto a
p:
	m.StepsLeft = b
	return 2
}
func Fn7938(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, g, K, L, N, c, h, i, O, P, Q int32
	var R, S, T, U, j, V, p, W, X, d, Y, k, Z, l, q, r int32
	var s, t, u, v, w, x, e, y, aa, n, ab, ac, z, ad, ae, A int32
	var B, C, D, af, ag, ah, ai, aj, ak, o, al, am, an int32
	var E int64
	f = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	h = f
	i = f
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	j = f
f:
	V = m.G1
	p = 0
	if base.B2i32(V == p)|base.B2i32(j == p) != 0 {
		goto g
	}
	d = i
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	k = h
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	e = c
	y = k
l:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	z = e
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
a:
	ae = m.G1
	if ae == 0 {
		goto p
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
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = K
	h = L
	i = N
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = D
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	m.StepsLeft = b - 1
	W = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		A = c
		B = h
		C = i
		D = 0
		goto b
	}
	d = W
	goto h
i:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = E
	k = base.B2i32(c <= 0)
	goto j
k:
	if k != 0 {
		goto a
	}
	l = 2
	q = 3
	r = int32(uint32(c) >> (uint(q) % 32))
	s = r | int32(uint32(int32(uint32(c)>>(uint(l)%32))|c|r)>>(uint(l)%32))
	t = 4
	u = s | int32(uint32(s)>>(uint(t)%32))
	v = u | int32(uint32(u)>>8)
	w = int32(uint32(v) >> 16)
	x = (v|w)<<(uint(l)%32) + t
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	e = x << (uint(q) % 32)
	y = w
	goto l
m:
	n = 1
	m.StepsLeft = b - 1
	ab = Fn4444(m, n, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == n {
		A = e
		B = y
		C = d
		D = n
		goto b
	}
	z = ab
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	goto a
p:
	m.StepsLeft = b
	return d
}
func Fn7963(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, F, G, H, I, J, d, K, L, N, O, P, Q, e, q, r int32
	var s, t, u, R, S, T, U, V, W, X, v, Y, w, x, k, y int32
	var z, A, g, i, h, B, Z, j, aa, ab, l, C, D, ac, n, o int32
	var ad, E, ae, p, af, ag, ah, ai, aj, ak, al, am, f, an, ao, ap int32
	c = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	e = l0
	q = c
	r = c
	s = c
	t = c
	u = c
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	v = c
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	k = q
	y = r
	z = s
	A = t
h:
	g = y
	i = z
	h = A
	B = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z != 0 {
		goto j
	}
	j = base.B2i32(g == 0)
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	n = g
	o = j
m:
	ad = m.G1
	E = 0
	if base.B2i32(ad == E)|base.B2i32(v == E) != 0 {
		goto n
	}
o:
	p = o
b:
	af = m.G1
	if af == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 24
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = K
	q = Q
	r = L
	s = N
	t = O
	u = P
	goto d
q:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 24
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
	v = X
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x <= 0 {
		goto a
	}
	k = e + 12
	y = w
	z = x - 1
	A = 0
	goto h
j:
	j = B
	goto k
l:
	if j != 0 {
		p = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 2
	C = *(*int32)(unsafe.Add(a, uint32(g+(h+ab<<(uint(l)%32)))))
	D = base.B2i32(uint32(C) < uint32(l))
	if uint32(C) < uint32(l) {
		p = D
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+h)))
	n = ac
	o = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn4480(m, n)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto q
	}
	goto o
p:
	if i == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	g = ag
	i = i - 1
	h = h + 4
	B = p
	goto i
}
func Fn7966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, e, E, F, G, H, I, c, f, d, p int32
	var q, J, K, L, N, O, P, Q, k, R, S, r, l, s, T, U int32
	var t, u, i, n, g, V, v, W, X, o, Y, Z, w, aa, ab, x int32
	var y, ac, ad, ae, af, ag, ah, h, ai, aj, ak int32
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	f = l1
	d = l2
	p = j
	q = j
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	k = j
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	i = f
	n = p
	g = q
h:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(k == v) != 0 {
		goto i
	}
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	o = i
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
n:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
a:
	ab = m.G1
	if ab == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 20
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = E
	f = F
	d = G
	p = I
	q = H
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = n
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 20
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
	k = Q
	goto f
g:
	S = m.G0
	r = 16
	l = S - r
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	s = c + 20
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	if T&1 == 0 {
		goto q
	}
	t = s
r:
	if 174 < uint32(f) {
		goto s
	}
	u = f
t:
	i = u
	n = t
	g = l
	goto h
q:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U
	goto r
s:
	u = int32(uint32(f) >> 4)
	goto t
i:
	m.StepsLeft = b - 1
	Fn7945(m, n, i, d)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		x = i
		y = 0
		goto b
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4436(m, c, d)
	a = m.M
	b = m.StepsLeft
	w = 1
	aa = m.G1
	if aa == w {
		x = o
		y = w
		goto b
	}
	goto a
p:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn7985(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, p, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, q, r, s, g, h, V, n int32
	var t, W, u, X, Y, Z, v, aa, w, x, i, j, ab, y, ac, ad int32
	var z, A, B, ae, af, ag, ah, ai, aj, o, ak, al, am int32
	var an int64
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = f
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	i = g
	j = h
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	e = J
	p = I
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = R
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18077952 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18077952)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = g
		A = h
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	an = *(*int64)(unsafe.Add(a, uint32(w)))
	if an == 0 {
		goto x
	}
	x = 6
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 0
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16782508)
	a = m.M
	b = m.StepsLeft
	y = 1
	ac = m.G1
	if ac == y {
		z = i
		A = j
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, c, d, e, K, L, N int32
	var O, P, Q, R, l, S, n, T, U, q, r, s, f, g, V, o int32
	var t, W, u, X, Y, Z, v, aa, w, x, h, i, ab, y, ac, ad int32
	var z, A, B, ae, af, ag, ah, ai, aj, p, ak, al, am int32
	var an int64
	j = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l1
	d = j
	e = j
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = j
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	n = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = n
	f = d
	g = e
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	h = f
	i = g
a:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	d = J
	e = I
	goto d
b:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = B
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 12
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
	l = R
	goto f
g:
	n = l0
	goto h
i:
	if n != 0 {
		h = d
		i = e
		goto a
	}
	if c&3 != 0 {
		h = d
		i = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		h = d
		i = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	f = r
	g = q
	goto j
k:
	o = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18077952 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if t != 0 {
		o = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, f, 18077952)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = f
		A = g
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	an = *(*int64)(unsafe.Add(a, uint32(w)))
	if an == 0 {
		goto x
	}
	x = 6
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 0
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16782508)
	a = m.M
	b = m.StepsLeft
	y = 1
	ac = m.G1
	if ac == y {
		z = h
		A = i
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, as, at, au, av, aw, v, ax, ay, az, i, w, L, aA, aB, aC int32
	var aD, aE, aF, aG, x, aH, aI, j, k, g, aJ, N, aK, aL, c, aM int32
	var aN, l, aO, aP, aQ, aR, aS, n, aT, aU, aV, aW, d, e, h, O int32
	var aX, aY, aZ, a0, a1, a2, a3, y, a4, f, a5, a6, P, Q, R, o int32
	var p, a7, z, S, a8, T, a9, ba, bb, U, bc, V, q, r, bd, be int32
	var A, bf, W, bg, bh, X, Y, Z, aa, bi, bj, bk, bl, bm, bn, s int32
	var bo, bp, bq, ab, ac, br, B, bs, bt, bu, bv, C, D, E, t, ad int32
	var ae, af, ag, ah, F, ai, aj, G, ak, al, H, am, an, bw, I, bx int32
	var ao, ap, u, by, aq, ar, bz, bA, bB, bC, bD, bE, J, bF, bG, bH int32
	K = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	i = l0
	w = l1
	L = K
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	x = K
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	k = w
	g = L
l:
	aJ = m.G1
	N = 0
	if base.B2i32(aJ == N)|base.B2i32(x == N) != 0 {
		goto m
	}
	c = k
n:
	aM = m.G1
	if aM|c == 0 {
		u = 2
		goto a
	}
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(x == 1) != 0 {
		goto o
	}
	B = i
p:
	bs = m.G1
	if bs != 0 {
		goto q
	}
	if c == 3249 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B+24)))
	C = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	if C == 0 {
		u = 2
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	if E <= D {
		I = D
		goto c
	}
	if 174 < uint32(c) {
		goto s
	}
	t = c
t:
	ad = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ae = 2
	af = ad + E<<(uint(ae)%32)
	ag = 1
	ah = E - ag
	F = t & ah
	ai = *(*int32)(unsafe.Add(a, uint32(af+F<<(uint(ae)%32))))
	if t != int32(uint32(ai)>>(uint(ag)%32)) {
		goto u
	}
	an = F
v:
	bw = *(*int32)(unsafe.Add(a, uint32(ad+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bw
	I = 1
c:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I != 0 {
		goto w
	}
	ao = 2
x:
	ap = ao
y:
	u = ap
a:
	by = m.G1
	if by == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = ax
	w = az
	L = ay
	goto h
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ar
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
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
	x = aG
	goto j
k:
	aI = m.G0
	j = aI - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	k = j + 8
	g = j
	goto l
m:
	m.StepsLeft = b - 1
	aK = Fn7926(m, k)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		aq = k
		ar = 0
		goto d
	}
	c = aK
	goto n
o:
	l = 0
	aO = m.G1
	if aO == 2 {
		goto A
	}
	d = i
	e = 18082768
	h = l
	O = l
B:
	aX = m.G1
	if aX == 2 {
		goto C
	}
	y = l
D:
	a4 = m.G1
	if a4 != 0 {
		goto E
	}
	f = base.B2i32(d == 0)
F:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
	R = l
	o = h
	p = f
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
J:
	a8 = m.G1
	T = 0
	if base.B2i32(a8 == T)|base.B2i32(y == T) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	bb = m.G1
	if bb == 0 {
		goto O
	}
	q = o
	r = p
b:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	A = e
Q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(y == 1) != 0 {
		goto R
	}
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = 1
	br = m.G1
	if br == ac {
		aq = c
		ar = ac
		goto d
	}
	B = ab
	goto p
A:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 16
	aS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = aT
	e = aU
	h = aW
	O = aV
	goto B
f:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Y
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 16
	ab = 0
	goto e
C:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	y = a3
	goto D
E:
	f = O
	goto F
G:
	if f != 0 {
		q = h
		r = f
		goto b
	}
	if d&3 != 0 {
		q = h
		r = f
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6&31 != 12 {
		q = h
		r = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	R = Q
	o = P
	p = Q
	goto H
I:
	z = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == z {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if S != 0 {
		z = S
		goto U
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn3988(m, p, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		X = e
		Y = o
		Z = p
		aa = 0
		goto f
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	U = d + 20
	if o&1 != 0 {
		goto V
	}
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bc
W:
	ab = V
	goto e
V:
	V = U
	goto W
P:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	A = be
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3989(m, d, A)
	a = m.M
	b = m.StepsLeft
	W = 1
	bg = m.G1
	if bg == W {
		X = A
		Y = q
		Z = r
		aa = W
		goto f
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ap = c
	goto y
r:
	bt = *(*int32)(unsafe.Add(a, uint32(B+24)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	u = bu
	goto a
s:
	t = int32(uint32(c) >> 4)
	goto t
u:
	aj = F
	G = 1
	ak = ai
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak&1 == 0 {
		I = D
		goto c
	}
	al = 1
	H = (aj + G) & ah
	am = *(*int32)(unsafe.Add(a, uint32(af+H<<2)))
	if t != int32(uint32(am)>>(uint(al)%32)) {
		aj = H
		G = G + al
		ak = am
		goto X
	}
	an = H
	goto v
w:
	ao = bx
	goto x
z:
	m.G0 = g + 16
	m.StepsLeft = b
	return u
}
func Fn8272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, h, N, O, P, Q, i, v, w, x, R int32
	var S, T, U, V, W, X, y, Y, Z, j, c, aa, z, d, ab, ac int32
	var o, k, p, q, ad, A, B, ae, af, ag, ah, ai, e, aj, ak, al int32
	var am, an, l, r, s, t, u, ao, ap, aq, ar, as, at, au, av, C int32
	var D, aw, ax, E, ay, az, aA, aB, aC, aD, aE, f, aF, aG, aH, F int32
	var aI, G, aJ, aK, aL, aM, aN, aO, aP, n, aQ, aR, aS int32
	g = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	i = l0
	v = g
	w = g
	x = g
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	y = g
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	o = i
	k = v
	p = w
	q = x
i:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(y == A) != 0 {
		goto j
	}
	G = k
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = N
	v = O
	w = Q
	x = P
	goto e
m:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = p
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 16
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
	y = X
	goto g
h:
	Z = m.G0
	j = Z - 16
	m.G0 = j
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	d = c + 4
a:
	ab = *(*int32)(unsafe.Add(a, _consts[80]))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ac
	k = ab
	p = j + 12
	q = j
	goto i
b:
	switch c {
	case 0:
		d = 18731348
		goto a
	default:
	case 2:
		goto n
	case 6:
		goto o
	}
	if c&1 != 0 {
		goto p
	}
	z = 18732892
q:
	d = z
	goto a
o:
	d = 18731344
	goto a
n:
	d = 18731340
	goto a
p:
	z = 18731276
	goto q
j:
	B = 2
	ae = m.G1
	if ae == B {
		goto r
	}
	l = o
	r = k
	s = 1
	t = p
	u = B
s:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto t
	}
	C = 0
u:
	if base.B2i32(ao == 0)|base.B2i32(C == 0) != 0 {
		goto v
	}
	E = l
w:
	ay = m.G1
	if ay == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aI = m.G1
	if aI == 1 {
		goto m
	}
	G = F
	goto k
r:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = aj
	r = ak
	s = al
	t = am
	u = an
	goto s
y:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 20
	F = 0
	goto c
t:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	C = av
	goto u
v:
	D = 0
	m.StepsLeft = b - 1
	aw = Fn8606(m, l, r, s, t, u, D)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto y
	}
	E = aw
	goto w
x:
	F = E
	goto c
l:
	m.G0 = q + 16
	m.StepsLeft = b
	return G
}
func Fn8310(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, w, x, y, f, z, A, B, C, c, k, l, n, D int32
	var E, F, G, H, I, J, o, K, p, q, h, i, d, L, r, N int32
	var O, s, j, P, t, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, g, af, ag, ah int32
	_ = Q
	e = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	k = e
	l = e
	n = e
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	o = e
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	h = k
	i = l
	d = n
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	j = h
i:
	P = m.G1
	t = 0
	if base.B2i32(P == t)|base.B2i32(o == t) != 0 {
		goto j
	}
a:
	S = m.G1
	if S == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = z
	k = A
	l = C
	n = B
	goto c
m:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 16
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
	o = J
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p+56)))
	h = base.B2i32(q == 0)
	i = q
	d = p
	goto g
h:
	if h != 0 {
		goto a
	}
	r = c - -64
	N = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if 9 <= uint32(N) {
		goto n
	}
	s = r
o:
	j = s
	goto i
n:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O
	goto o
j:
	m.StepsLeft = b - 1
	Q = m.T0[i].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto m
	}
	goto a
k:
	T = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if 9 <= uint32(T) {
		goto p
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if 9 <= V {
		goto r
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if 9 <= X {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
p:
	U = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	m.StepsLeft = b - 1
	Fn4584(m, U)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn4584(m, W)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c+52)))
	m.StepsLeft = b - 1
	Fn4584(m, Y)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn8387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, K, r, h, e, i, s, t, u, v, w, x, f, c, y int32
	var j, k, z, l, A, B, C, D, E, n, o, F, G, H, p, I int32
	var J, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = l0 + 20
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	if K != 0 {
		goto b
	}
	if !(2 <= g) {
		m.StepsLeft = a
		return l0
	}
b:
	r = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	h = int32(uint32(l1) >> 5)
	e = g + h
	i = e + 1
	s = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if s < i {
		goto c
	}
	f = r
d:
	m.StepsLeft = a - 1
	c = Fn9833(m, int32(int64(int32(4)<<(uint(f)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(b, uint32(c+8))) = int32(1) << (uint(f) % 32)
	*(*int32)(unsafe.Add(b, uint32(c+4))) = f
	y = c + 20
	if h != 0 {
		goto f
	}
	k = y
g:
	z = g << 2
	l = l1 & 31
	if l == 0 {
		goto h
	}
	E = 0
	n = k
	o = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	*(*int32)(unsafe.Add(b, uint32(n))) = int32(int64(F<<(uint(l)%32)) | int64(E))
	G = 4
	H = n + G
	p = int32(uint32(F) >> (uint(32-l) % 32))
	I = o + G
	if uint32(I) < uint32(z+d) {
		E = p
		n = H
		o = I
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(H))) = p
	if p != 0 {
		goto j
	}
	J = e
k:
	q = J
a:
	*(*int32)(unsafe.Add(b, uint32(c+16))) = q
	m.StepsLeft = a - 1
	Fn9834(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
c:
	t = s
	u = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	x = t << (uint(v) % 32)
	if x < i {
		t = x
		u = w
		goto l
	}
	f = w
	goto d
e:
	m.StepsLeft = a - 1
	Fn9834(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
f:
	j = h << 2
	if j != 0 {
		goto m
	}
n:
	k = j + c + 20
	goto g
m:
	base.MemoryFill(m, y, int32(0), j)
	goto n
h:
	A = l0 + z + 20
	B = l0 + 24
	if uint32(B) < uint32(A) {
		goto o
	}
	C = B
p:
	D = (C-l0-21)&-4 + 4
	if D == 0 {
		q = e
		goto a
	}
	base.MemoryCopy(m, k, d, D)
	q = e
	goto a
o:
	C = A
	goto p
j:
	J = i
	goto k
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, I, J, K, L, N, c, O, P, Q, R, S, j, f, t, u int32
	var k, T, U, V, W, X, Y, Z, l, aa, ab, n, g, h, ac, v int32
	var ad, ae, o, af, ag, ah, w, x, ai, p, aj, ak, al, am, an, y int32
	var ao, ap, z, A, aq, ar, as, at, au, av, aw, B, ax, ay, q, az int32
	var aA, r, s, aB, C, aC, aD, aE, aF, aG, aH, aI, aJ, D, aK, aL int32
	var aM, E, aN, aO, aP, d, F, G, H, aQ, aR, aS, aT, aU, aV, e int32
	var aW, aX, aY int32
	i = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	j = l0
	f = l1
	t = l2
	u = i
	k = i
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	l = i
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	g = t
	h = u
g:
	ac = m.G1
	v = 0
	if base.B2i32(ac == v)|base.B2i32(l == v) != 0 {
		goto h
	}
	o = h
i:
	af = m.G1
	ag = m.G1
	if ag != 0 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	w = base.B2i32(ah != 1)
k:
	if w != 0 {
		goto l
	}
	x = 1
m:
	if x != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = O
	f = S
	t = P
	u = Q
	k = R
	goto c
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = Z
	goto e
f:
	ab = m.G0
	n = ab - 16
	m.G0 = n
	g = n
	h = n + 15
	goto g
h:
	m.StepsLeft = b - 1
	ad = Fn8419(m, f, h)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		G = h
		H = 0
		goto a
	}
	o = ad
	goto i
j:
	w = k
	goto k
l:
	x = af
	goto m
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	goto o
r:
	p = 0
	aj = m.G1
	if aj == 2 {
		goto u
	}
	z = p
	A = p
v:
	aq = m.G1
	if aq == 2 {
		goto w
	}
	B = p
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	r = z
	s = A
z:
	aB = m.G1
	C = 0
	if base.B2i32(aB == C)|base.B2i32(B == C) != 0 {
		goto A
	}
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
D:
	E = 1
	aN = m.G1
	if aN == E {
		G = o
		H = E
		goto a
	}
	goto s
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = ap
	A = ao
	goto v
E:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 8
	goto D
w:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	B = aw
	goto x
y:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	az = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	aA = Fn7916(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	r = az
	s = q
	goto z
A:
	m.StepsLeft = b - 1
	Fn3962(m, r, 16821422, s)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		goto E
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 4624
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 4625
	F = 16
	*(*int32)(unsafe.Add(a, uint32(d+F))) = 4626
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 4627
	*(*int32)(unsafe.Add(a, uint32(d+8))) = j
	m.G0 = g + F
	goto q
}
func Fn8552(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, u, v, w, x, y, p, z, A, c, q, B, h, C, D, E int32
	var F, G, H, I, d, J, r, K, L, i, N, s, O, P, j, Q int32
	var R, S, k, T, U, V, l, W, X, Y, n, Z, aa, e, f, g int32
	var ab, ac, ad, ae, af, ag, t, ah, ai, aj int32
	o = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	q = o
d:
	B = m.G1
	if B != 0 {
		goto e
	}
	h = c + 16
f:
	C = m.G1
	if C == 2 {
		goto g
	}
	d = o
h:
	J = m.G1
	r = 0
	if base.B2i32(J == r)|base.B2i32(d == r) != 0 {
		goto i
	}
j:
	L = m.G1
	if L != 0 {
		goto k
	}
	i = c + 20
l:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(d == 1) != 0 {
		goto m
	}
n:
	P = m.G1
	if P != 0 {
		goto o
	}
	j = c + 8
p:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(d == 2) != 0 {
		goto q
	}
r:
	S = m.G1
	if S != 0 {
		goto s
	}
	k = c + 28
t:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	V = m.G1
	if V != 0 {
		goto w
	}
	l = c + 36
x:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 4) != 0 {
		goto y
	}
z:
	Y = m.G1
	if Y != 0 {
		goto A
	}
	n = c + 12
B:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
b:
	m.StepsLeft = b
	return
a:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 8
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = z
	q = A
	goto d
e:
	h = q
	goto f
g:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn4489(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		e = c
		f = h
		g = 0
		goto a
	}
	goto j
k:
	i = h
	goto l
m:
	m.StepsLeft = b - 1
	Fn4489(m, i)
	a = m.M
	b = m.StepsLeft
	s = 1
	O = m.G1
	if O == s {
		e = c
		f = i
		g = s
		goto a
	}
	goto n
o:
	j = i
	goto p
q:
	m.StepsLeft = b - 1
	Fn4489(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		e = c
		f = j
		g = 2
		goto a
	}
	goto r
s:
	k = j
	goto t
u:
	m.StepsLeft = b - 1
	Fn4489(m, k)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		e = c
		f = k
		g = 3
		goto a
	}
	goto v
w:
	l = k
	goto x
y:
	m.StepsLeft = b - 1
	Fn4489(m, l)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		e = c
		f = l
		g = 4
		goto a
	}
	goto z
A:
	n = c
	goto B
C:
	m.StepsLeft = b - 1
	Fn4489(m, n)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		e = n
		f = l
		g = 5
		goto a
	}
	goto b
	goto b
}
func Fn8561(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, y, z, A, B, C, c, D, E, F, G, H, I, J, d, o int32
	var p, q, r, s, t, K, L, N, O, P, Q, R, u, S, T, v int32
	var U, w, h, i, j, k, l, n, V, x, W, X, g, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, e, ah, ai, aj int32
	b = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	d = l0
	o = b
	p = b
	q = b
	r = b
	s = b
	t = b
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	u = b
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	h = o
	i = p
	j = q
	k = r
	l = s
	n = t
f:
	V = m.G1
	x = 0
	if base.B2i32(V == x)|base.B2i32(u == x) != 0 {
		goto g
	}
	g = h
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 28
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = D
	o = E
	p = J
	q = F
	r = G
	s = H
	t = I
	goto b
j:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 28
	m.StepsLeft = f
	return 0
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	u = R
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = w & 2097152
	i = w & 524288
	j = T
	k = v & 7
	l = int32(uint32(v)>>3) & 1
	n = U
	goto f
g:
	m.StepsLeft = f - 1
	W = Fn8559(m, j, k, l, n, i, h)
	a = m.M
	f = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto j
	}
	g = W
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Z != 2 {
		goto k
	}
l:
	m.StepsLeft = f
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 2
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa & -1048577
	goto l
}
func Fn8584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, B, C, D, E, e, F, G, H, I, f, p, q, r, J int32
	var K, L, N, O, P, Q, s, R, S, t, g, d, n, u, v, T int32
	var h, w, U, V, i, j, k, o, W, x, X, Y, y, z, Z, aa int32
	var ab, ac, ad, ae, af, l, ag, ah, ai int32
	c = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	f = l0
	p = c
	q = c
	r = c
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	s = c
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	g = p
	d = q
	n = r
	u = c
	v = c
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	k = d
	o = n
j:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(s == x) != 0 {
		goto k
	}
	y = k
l:
	z = y
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = F
	p = I
	q = G
	r = H
	goto d
o:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 16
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
	s = Q
	goto f
g:
	S = m.G0
	t = S - 16
	m.G0 = t
	g = t
	d = 2
	n = 16836732
	u = 16837126
	v = f - 1
	goto h
i:
	switch v {
	case 0:
		h = u
		goto a
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		i = d
		j = n
	default:
		z = d
		goto m
	}
b:
	k = i
	o = j
	goto j
a:
	if l1 != 10 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	U = *(*int32)(unsafe.Add(a, uint32(w+12)))
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	i = V
	j = h
	goto b
p:
	h = 16855096
	goto a
r:
	i = d
	j = 16871143
	goto b
q:
	h = 16785588
	goto a
s:
	i = l1
	j = h
	goto b
k:
	m.StepsLeft = b - 1
	X = Fn8822(m, o, k, f)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	y = X
	goto l
n:
	m.G0 = g + 16
	m.StepsLeft = b
	return z
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, y, z, A, B, C, b, D, E, F, G, H, I, J, K, j int32
	var k, l, n, f, o, s, t, L, N, O, P, Q, R, S, u, T int32
	var U, g, e, V, W, v, h, p, q, r, X, w, Y, Z, x, aa int32
	var ab, ac, ad, ae, af, ag, c, ah, ai, aj int32
	i = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	j = l0
	k = l1
	l = l2
	n = l3
	f = l4
	o = l5
	s = i
	t = i
b:
	L = m.G1
	if L == 2 {
		goto c
	}
	u = i
d:
	T = m.G1
	if T == 0 {
		goto e
	}
	h = f
	p = o
	q = s
	r = t
f:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(u == w) != 0 {
		goto g
	}
	x = h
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
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 32
	C = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = D
	k = E
	l = F
	n = G
	f = H
	o = I
	s = K
	t = J
	goto b
j:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 32
	m.StepsLeft = d
	return 0
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	u = S
	goto d
e:
	U = m.G0
	g = U - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if f != 2 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e+8)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if o != 0 {
		goto m
	}
	v = 0
n:
	h = e
	p = v
	q = W
	r = g
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(e+80))) = f
	goto l
m:
	v = 3
	goto n
g:
	m.StepsLeft = d - 1
	Y = Fn8737(m, h, j, k, l, n, p, q)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto j
	}
	x = Y
	goto h
i:
	m.G0 = r + 16
	m.StepsLeft = d
	return x
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, d, D, E, F, G, H, I, i, j, f int32
	var p, q, r, J, K, L, N, O, P, Q, k, R, S, l, s, T int32
	var U, c, h, n, V, t, W, X, o, Y, Z, aa, u, ab, v, ac int32
	var w, x, ad, ae, af, ag, ah, ai, e, aj, ak, al int32
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	i = l0
	j = l1
	f = l2
	p = g
	q = g
	r = g
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = g
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	c = p
	h = q
	n = r
g:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(k == t) != 0 {
		goto h
	}
	o = h
i:
	Y = m.G1
	if Y == 0 {
		goto j
	}
k:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	v = f
m:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 24
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = D
	j = I
	f = E
	p = F
	q = G
	r = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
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
	S = m.G0
	l = S - 32
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 42962300954
	s = f + 4
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T+8)))
	c = l
	h = U
	n = s
	goto g
h:
	m.StepsLeft = b - 1
	W = Fn8597(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		w = h
		x = 0
		goto a
	}
	o = W
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4672
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 8
	goto k
l:
	m.StepsLeft = b - 1
	aa = Fn8870(m, i, j, f)
	a = m.M
	b = m.StepsLeft
	u = 1
	ab = m.G1
	if ab == u {
		w = o
		x = u
		goto a
	}
	v = aa
	goto m
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return v
}
func Fn8891(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ai, aj, ak, al, am, p, an, ao, ap, q, c, E, aq, ar, as int32
	var at, au, av, aw, r, ax, s, ay, F, h, az, i, j, aA, G, aB int32
	var aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM, aN, aO, aP, H int32
	var aQ, aR, I, aS, aT, aU, aV, aW, aX, J, aY, aZ, a0, a1, a2, K int32
	var a3, t, a4, f, d, l, a5, a6, L, a7, N, O, u, v, P, a8 int32
	var w, a9, ba, bb, bc, bd, Q, be, bf, e, R, bg, bh, bi, bj, bk int32
	var bl, bm, x, bn, S, n, T, bo, o, bp, U, bq, br, y, bs, g int32
	var V, bt, bu, z, bv, bw, W, bx, X, by, Y, Z, aa, bz, bA, bB int32
	var bC, bD, bE, ab, bF, bG, bH, A, ac, bI, ad, B, bJ, ae, af, ag int32
	var ah, bK, bL, bM, bN, bO, bP, C, bQ, bR, bS int32
	D = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	q = l0
	c = l1
	E = D
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	r = D
j:
	ax = m.G1
	if ax != 0 {
		goto k
	}
	s = base.B2i32(c == 0)
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	i = q
	j = s
n:
	aA = m.G1
	G = 0
	if base.B2i32(aA == G)|base.B2i32(r == G) != 0 {
		goto o
	}
	t = c
p:
	a4 = m.G1
	if a4 == 0 {
		u = i
		v = t
		P = j
		goto q
	}
	f = i
	d = t
	l = j
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	O = f
t:
	u = O
	v = d
	P = l
q:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	ad = u
v:
	B = ad
b:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = an
	c = ap
	E = ao
	goto h
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ag
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	m.StepsLeft = b
	return 0
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	r = aw
	goto j
k:
	s = E
	goto l
m:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&31 == 8 {
		f = q
		d = c
		l = F
		goto r
	}
d:
	h = 2
	az = base.B2i32(c == h)
	if c == h {
		B = h
		goto b
	}
	i = h
	j = az
	goto n
o:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	k = c
y:
	aI = m.G1
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	H = 0
A:
	if base.B2i32(aI == 0)|base.B2i32(H == 0) != 0 {
		goto B
	}
	I = k
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a3 = m.G1
	if a3 == 1 {
		ae = i
		af = c
		ag = j
		ah = 0
		goto c
	}
	t = K
	goto p
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	k = aH
	goto y
E:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + J
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + J
	K = 0
	goto e
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	H = aP
	goto A
B:
	m.StepsLeft = b - 1
	aQ = Fn6063(m, k, 8, 16857204, 3409)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto E
	}
	I = aQ
	goto C
D:
	K = I
	goto e
s:
	if f&1 != 0 {
		goto F
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	L = a6
G:
	if L&2048 != 0 {
		goto H
	}
	if l&32768 != 0 {
		goto I
	}
	N = int32(uint32(l)>>16) & 15
J:
	if N == 0 {
		B = d
		goto b
	}
	O = d
	goto t
F:
	L = int32(uint32(f) >> 4)
	goto G
H:
	m.StepsLeft = b
	return d
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	N = a7
	goto J
u:
	w = 0
	a9 = m.G1
	if a9 == 2 {
		goto K
	}
	e = v
	R = w
L:
	bg = m.G1
	if bg == 2 {
		goto M
	}
	x = w
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	n = R
	T = w
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	o = n
R:
	bp = m.G1
	U = 0
	if base.B2i32(bp == U)|base.B2i32(x == U) != 0 {
		goto S
	}
	y = e
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	g = y
	V = o
V:
	bt = m.G1
	if bt == 0 {
		goto W
	}
	z = V
X:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(x == 1) != 0 {
		goto Y
	}
	X = g
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ac = 1
	bI = m.G1
	if bI == ac {
		ae = u
		af = v
		ag = P
		ah = ac
		goto c
	}
	ad = A
	goto v
K:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e = be
	R = bf
	goto L
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aa
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	A = 0
	goto a
M:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	x = bm
	goto N
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	n = S
	T = S & 32768
	goto P
Q:
	if T != 0 {
		g = e
		V = n
		goto V
	}
	o = int32(uint32(n)>>16) & 15
	goto R
S:
	m.StepsLeft = b - 1
	bq = Fn4714(m, e, o)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Y = e
		Z = o
		aa = 0
		goto f
	}
	y = bq
	goto T
U:
	A = y
	goto a
W:
	bu = *(*int32)(unsafe.Add(a, uint32(g+28)))
	z = bu
	goto X
Y:
	m.StepsLeft = b - 1
	bw = Fn4714(m, g, z)
	a = m.M
	b = m.StepsLeft
	W = 1
	bx = m.G1
	if bx == W {
		Y = g
		Z = z
		aa = W
		goto f
	}
	X = bw
	goto Z
aa:
	A = X
	goto a
w:
	m.StepsLeft = b
	return B
}
func Fn8920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, k, O, e, P, f, l, n, Q, o int32
	var p, q, R, S, r, b, s, d, g, T, U, h, i, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, j, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	k = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(k == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	k = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	l = *(*int32)(unsafe.Add(a, uint32(P+f)))
	n = *(*int32)(unsafe.Add(a, uint32(l+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+f)))
	o = 16
	p = *(*int32)(unsafe.Add(a, uint32(n+o)))
	q = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+o)))
	r = 2
	b = R - S<<(uint(r)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = b - e
	s = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(p+e)))
	if !(uint32(T<<(uint(r)%32)+b+40) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	i = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = 20
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b+v))) = W
	*(*int32)(unsafe.Add(a, uint32(b+i))) = l
	*(*int32)(unsafe.Add(a, uint32(b+h))) = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-i))) = u
	*(*int32)(unsafe.Add(a, uint32(d-t))) = Q
	w = 24
	*(*int32)(unsafe.Add(a, uint32(d-w))) = b + w
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(d-v))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	j = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	j = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8566(m, j, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, I, J, K, L, N, O, j, P, e, Q, f, k, l, R, n int32
	var o, p, S, T, q, b, r, d, g, U, V, h, s, W, X, t int32
	var u, v, w, Y, x, y, Z, aa, ab, ac, ad, ae, af, z, ag, ah int32
	var ai, aj, ak, al, am, A, an, ao, B, C, i, ap, D, E, aq, ar int32
	var as, at, au, av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI int32
	var G int64
	H = m.G1
	if H == 2 {
		goto a
	}
	j = 0
b:
	P = m.G1
	if P == 0 {
		goto c
	}
d:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	m.StepsLeft = c
	return 0
a:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
	goto b
c:
	e = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(Q+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	R = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = S - T<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	U = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(U<<(uint(q)%32)+b+44) < uint32(g)) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	X = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = 24
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = X
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = k
	G = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b+h))) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(d-s))) = u
	*(*int32)(unsafe.Add(a, uint32(d-v))) = R
	*(*int32)(unsafe.Add(a, uint32(d-t))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = W
	m.StepsLeft = c
	return 10
e:
	y = 0
	Z = m.G1
	if Z == 2 {
		goto i
	}
	z = y
j:
	ag = m.G1
	if ag == 2 {
		goto k
	}
	A = y
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	i = z
n:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 1 {
		goto h
	}
	goto f
i:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = af
	goto j
s:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + F
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + F
	goto r
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	A = am
	goto l
m:
	ao = m.G0
	B = ao - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, E)
	a = m.M
	c = m.StepsLeft
	aq = m.G1
	if aq == E {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, s, h, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, i, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+40) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d-s))) = 0
	h = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	t = 20
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b+v))) = W
	*(*int32)(unsafe.Add(a, uint32(b+h))) = k
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-h))) = u
	*(*int32)(unsafe.Add(a, uint32(d-t))) = Q
	w = 24
	*(*int32)(unsafe.Add(a, uint32(d-w))) = b + w
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-v))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, s, h, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, i, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+44) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d-s))) = 0
	h = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	t = 24
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = W
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = k
	*(*int32)(unsafe.Add(a, uint32(b+h))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+4))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-h))) = u
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-t))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, h, s, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, i, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+44) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = 24
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = W
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = k
	*(*int64)(unsafe.Add(a, uint32(b+h))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-s))) = u
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-t))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, h, s, V, W, t int32
	var u, v, w, X, x, y, Y, Z, aa, ab, ac, ad, ae, z, af, ag int32
	var ah, ai, aj, ak, al, A, am, an, B, C, i, ao, D, E, ap, aq int32
	var ar, as, at, au, av, F, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	G = m.G1
	if G == 2 {
		goto a
	}
	j = 0
b:
	O = m.G1
	if O == 0 {
		goto c
	}
d:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(j == x) != 0 {
		goto e
	}
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	m.StepsLeft = c
	return 0
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
	goto b
c:
	e = 4
	P = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(P+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = R - S<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	T = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(T<<(uint(q)%32)+b+48) < uint32(g)) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = W
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+h))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-s))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-w))) = V
	m.StepsLeft = c
	return 10
e:
	y = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	z = y
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	A = y
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = z
n:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(A == D) != 0 {
		goto o
	}
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
r:
	aB = m.G1
	if aB == 1 {
		goto h
	}
	goto f
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + F
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + F
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = al
	goto l
m:
	an = m.G0
	B = an - 16
	m.G0 = B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, E)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == E {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, G, H, I, J, K, L, j, N, e, O, f, k, l, P, n int32
	var o, p, Q, R, q, b, r, d, g, S, T, s, h, U, V, t int32
	var u, v, W, w, x, X, Y, Z, aa, ab, ac, ad, y, ae, af, ag int32
	var ah, ai, aj, ak, z, al, am, A, B, i, an, C, D, ao, ap, aq int32
	var ar, as, at, au, E, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG int32
	F = m.G1
	if F == 2 {
		goto a
	}
	j = 0
b:
	N = m.G1
	if N == 0 {
		goto c
	}
d:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(j == w) != 0 {
		goto e
	}
f:
	aB = m.G1
	if aB == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	m.StepsLeft = c
	return 0
a:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	j = L
	goto b
c:
	e = 4
	O = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	k = *(*int32)(unsafe.Add(a, uint32(O+f)))
	l = *(*int32)(unsafe.Add(a, uint32(k+f)))
	P = *(*int32)(unsafe.Add(a, uint32(l+f)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(l+n)))
	p = l1 + e
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	q = 2
	b = Q - R<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(p))) = b - e
	r = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 28
	S = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if !(uint32(S<<(uint(q)%32)+b+48) < uint32(g)) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d-s))) = 0
	h = 12
	U = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	V = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = V
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	*(*int64)(unsafe.Add(a, uint32(b+h))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(d-h))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = P
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-16))) = U
	m.StepsLeft = c
	return 10
e:
	x = 0
	X = m.G1
	if X == 2 {
		goto i
	}
	y = x
j:
	ae = m.G1
	if ae == 2 {
		goto k
	}
	z = x
l:
	al = m.G1
	if al == 0 {
		goto m
	}
	i = y
n:
	an = m.G1
	C = 0
	if base.B2i32(an == C)|base.B2i32(z == C) != 0 {
		goto o
	}
p:
	ap = m.G1
	if ap == 0 {
		goto q
	}
r:
	aA = m.G1
	if aA == 1 {
		goto h
	}
	goto f
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	y = ad
	goto j
s:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(as))) = au + E
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = i
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + E
	goto r
k:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	z = ak
	goto l
m:
	am = m.G0
	A = am - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	i = B
	goto n
o:
	D = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, D)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == D {
		goto s
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, d, T, U, V, W, X, Y, g, x, c int32
	var k, l, n, Z, aa, ab, ac, ad, ae, af, o, ag, ah, h, ai, aj int32
	var p, q, y, z, A, ak, B, C, al, i, r, am, D, E, an, ao int32
	var f, s, ap, aq, ar, as, at, t, u, v, w, au, av, F, aw, G int32
	var ax, H, I, J, K, L, N, ay, az, aA, aB, aC, aD, e, aE, aF int32
	var aG int32
	j = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	g = l0
	x = l1
	c = l2
	k = l3
	l = j
	n = j
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	o = j
f:
	ag = m.G1
	if ag == 0 {
		goto g
	}
	h = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	i = g
	r = h
j:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(o == D) != 0 {
		goto k
	}
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	f = i
	s = r
a:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	t = s
	u = c
	v = l
	w = n
o:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	G = f
q:
	ax = m.G1
	if ax == 0 {
		goto r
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
	d = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = T
	x = U
	c = V
	k = W
	l = Y
	n = X
	goto d
b:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = N
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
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
	o = af
	goto f
g:
	ah = *(*int32)(unsafe.Add(a, _consts[36]))
	h = ah
	goto h
i:
	if h != 0 {
		f = g
		s = h
		goto a
	}
	aj = m.G0
	p = 16
	q = aj - p
	m.G0 = q
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y+28)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(z+p)))
	B = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	m.G0 = q + p
	C = base.B2i32(B == A)
	if B == A {
		f = g
		s = C
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	i = al
	r = C
	goto j
k:
	E = 0
	m.StepsLeft = b - 1
	Fn3962(m, i, 16820498, E)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		H = i
		I = r
		J = c
		K = l
		L = n
		N = E
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	t = aq
	u = at
	v = as
	w = ar
	goto o
p:
	m.StepsLeft = b - 1
	av = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, t, w, v, u)
	a = m.M
	b = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		H = f
		I = t
		J = u
		K = v
		L = w
		N = F
		goto b
	}
	G = av
	goto q
r:
	m.StepsLeft = b
	return G
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, z, A, B, C, D, b, E, F, G, H, I, J, K, L, N int32
	var g, q, c, h, r, s, t, u, v, O, P, Q, R, S, T, U int32
	var w, V, W, X, Y, Z, aa, ab, ac, i, j, k, l, n, o, p int32
	var ad, x, ae, af, y, ag, ah, ai, aj, ak, al, am, d, an, ao, ap int32
	f = 0
	z = m.G1
	if z == 2 {
		goto a
	}
	g = l0
	q = l1
	c = l2
	h = l3
	r = f
	s = f
	t = f
	u = f
	v = f
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	w = f
d:
	V = m.G1
	if V == 0 {
		goto e
	}
	i = q
	j = c
	k = r
	l = s
	n = t
	o = u
	p = v
f:
	ad = m.G1
	x = 0
	if base.B2i32(ad == x)|base.B2i32(w == x) != 0 {
		goto g
	}
	y = g
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 36
	D = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = E
	q = F
	c = G
	h = H
	r = N
	s = I
	t = J
	u = K
	v = L
	goto b
j:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 36
	m.StepsLeft = e
	return 0
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = U
	goto d
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+24)))
	i = W
	j = ac
	k = ab
	l = X
	n = Y
	o = Z
	p = aa
	goto f
g:
	m.StepsLeft = e - 1
	ae = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, k, j)
	a = m.M
	e = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto j
	}
	y = ae
	goto h
i:
	m.StepsLeft = e
	return y
}
func Fn9017(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, aa, ab, i, j, ac, x, ad int32
	var ae, y, z, A, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	l = f
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	s = f
	g = e
	h = d
j:
	U = m.G1
	if U == 0 {
		goto k
	}
l:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	X = m.G1
	if X == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
	i = g
	j = h
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = G
	e = I
	p = H
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = Q
	goto f
g:
	d = p
	goto h
i:
	if d != 0 {
		i = e
		j = d
		goto a
	}
	if c&3 != 0 {
		i = e
		j = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&31 != 12 {
		i = e
		j = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	g = q
	h = r
	goto j
k:
	n = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 18084408 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if t != 0 {
		n = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, h, 18084408)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = g
		z = h
		A = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	m.StepsLeft = b
	return ab
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16836613)
	a = m.M
	b = m.StepsLeft
	x = 1
	ad = m.G1
	if ad == x {
		y = i
		z = j
		A = x
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, k, H, I, J, c, d, e, K, L, N int32
	var O, P, Q, R, l, S, n, T, U, q, r, s, f, g, V, o int32
	var t, W, u, X, Y, Z, v, aa, w, ab, x, h, i, ac, y, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, p, al, am, an int32
	j = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l1
	d = j
	e = j
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	l = j
f:
	S = m.G1
	if S != 0 {
		goto g
	}
	n = base.B2i32(c == 0)
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	s = n
	f = d
	g = e
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	u = 0
	if base.B2i32(W == u)|base.B2i32(l == u) != 0 {
		goto m
	}
n:
	Y = m.G1
	if Y == 0 {
		goto o
	}
p:
	Z = m.G1
	if Z == 0 {
		goto q
	}
	h = f
	i = g
a:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = H
	d = J
	e = I
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = B
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = R
	goto f
g:
	n = l0
	goto h
i:
	if n != 0 {
		h = d
		i = e
		goto a
	}
	if c&3 != 0 {
		h = d
		i = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		h = d
		i = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = q & -2
	s = r
	f = r
	g = q
	goto j
k:
	o = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18084912 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if t != 0 {
		o = t
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, f, 18084912)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = f
		A = g
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ab != 0 {
		goto x
	}
	x = 0
y:
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
x:
	x = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16789073)
	a = m.M
	b = m.StepsLeft
	y = 1
	ad = m.G1
	if ad == y {
		z = h
		A = i
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, y, z, A, B, C, D, l, E, F, G, H, I, J, K int32
	var d, L, N, g, n, o, c, p, q, O, P, h, Q, e, R, r int32
	var s, S, T, t, U, V, f, W, u, X, Y, v, Z, aa, ab, i int32
	var j, ac, ad, ae, af, ag, w, ah, ai, aj, ak, al int32
	k = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	l = l0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	d = k
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	c = l
	p = l1
	q = k
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	e = c
i:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(d == r) != 0 {
		goto j
	}
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	t = e
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	f = t
o:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	v = f
s:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	ab = m.G1
	if ab == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + w
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + w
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
	d = K
	goto e
f:
	N = m.G0
	g = N - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n+72)))
	c = o
	p = g
	q = base.B2i32(o == 0)
	goto g
h:
	if q != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[41]))
		e = Q
		goto i
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if P&592 == 0 {
		t = c
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if h == 10 {
		v = h
		goto s
	}
	m.G0 = p + 16
	m.StepsLeft = b
	return h
j:
	s = 0
	m.StepsLeft = b - 1
	Fn3962(m, e, 16888061, s)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		i = e
		j = s
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = *(*int32)(unsafe.Add(a, _consts[41]))
	f = V
	goto o
p:
	m.StepsLeft = b - 1
	Fn3962(m, f, 16789597, 0)
	a = m.M
	b = m.StepsLeft
	u = 1
	X = m.G1
	if X == u {
		i = f
		j = u
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn3982(m, 16882012, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		i = v
		j = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, y, z, A, B, C, D, l, E, F, G, H, I, J, K int32
	var d, L, N, g, n, o, c, p, q, O, P, h, Q, e, R, r int32
	var s, S, T, t, U, V, f, W, u, X, Y, v, Z, aa, ab, i int32
	var j, ac, ad, ae, af, ag, w, ah, ai, aj, ak, al int32
	k = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	l = l0
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	d = k
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	c = l
	p = l1
	q = k
g:
	O = m.G1
	if O == 0 {
		goto h
	}
	e = c
i:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(d == r) != 0 {
		goto j
	}
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	t = e
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	f = t
o:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	v = f
s:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	ab = m.G1
	if ab == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + w
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + w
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
	d = K
	goto e
f:
	N = m.G0
	g = N - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n+72)))
	c = o
	p = g
	q = base.B2i32(o == 0)
	goto g
h:
	if q != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[41]))
		e = Q
		goto i
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if P&320 == 0 {
		t = c
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if h == 10 {
		v = h
		goto s
	}
	m.G0 = p + 16
	m.StepsLeft = b
	return h
j:
	s = 0
	m.StepsLeft = b - 1
	Fn3962(m, e, 16888061, s)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		i = e
		j = s
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = *(*int32)(unsafe.Add(a, _consts[41]))
	f = V
	goto o
p:
	m.StepsLeft = b - 1
	Fn3962(m, f, 16789597, 0)
	a = m.M
	b = m.StepsLeft
	u = 1
	X = m.G1
	if X == u {
		i = f
		j = u
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn3982(m, 16881886, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		i = v
		j = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, k, l, n, o, d, p, q, r, s int32
	var e int32
	if l1 <= 0 {
		goto a
	}
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= b {
		e = 1
		goto d
	}
	if l1 == 1 {
		goto b
	}
	if 29 < uint32((b+62)&255) {
		goto b
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if -64 <= f {
		goto b
	}
	return 2
d:
	return e
a:
	e = 0
	goto d
b:
	if uint32(l1) < 3 {
		goto a
	}
	if b == -32 {
		goto g
	}
	if uint32((b+31)&255) <= 11 {
		goto h
	}
	if b != -19 {
		goto c
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if -97 < c {
		goto e
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -64 <= k {
		goto e
	}
	return 3
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if g&224 != 160 {
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -64 <= h {
		goto a
	}
	return 3
f:
	if d&240 != 160 {
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -65 < p {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if q != 237 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if r&240 != 176 {
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0+5))))
	if -64 <= s {
		goto a
	}
	return 6
e:
	if uint32(l1) < 6 {
		goto a
	}
	d = c
	goto f
c:
	if b&-2 == -18 {
		goto i
	}
	if uint32(l1) < 6 {
		goto a
	}
	if b != -19 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	d = o
	goto f
h:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if -65 < i {
		goto c
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -64 <= j {
		goto c
	}
	return 3
i:
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	if -65 < l {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0+2))))
	if -64 <= n {
		goto a
	}
	return 3
}
func Fn9245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, w, x, y, z, A, e, B, C, D, E, F, h, j, k, o int32
	var l, G, H, I, J, K, L, N, p, O, q, b, r, P, Q, n int32
	var s, t, i, R, u, S, T, v, d, U, V, W, X, Y, Z, aa int32
	var ab, f, ac, ad, ae int32
	var af int64
	g = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	o = g
	l = g
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	p = g
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	b = o
	r = g
g:
	P = m.G1
	if P == 0 {
		goto h
	}
i:
	R = m.G1
	u = 0
	if base.B2i32(R == u)|base.B2i32(p == u) != 0 {
		goto j
	}
	v = b
k:
	d = v
l:
	U = m.G1
	if U == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 20
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = B
	j = F
	k = D
	o = E
	l = C
	goto c
n:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 20
	m.StepsLeft = c
	return 0
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = N
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	b = q
	r = base.B2i32(q == 0)
	goto g
h:
	if r != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	s = Q - n
	t = b + n
	i = (-12 - t) & 3
	if uint32(s) < uint32(i) {
		goto a
	}
	if !(uint32(s-i) < 16) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + n + 16
		d = i + (t + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = c - 1
	S = Fn9150(m, h, 16, 4)
	a = m.M
	c = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto n
	}
	v = S
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(l)
	V = 71
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(V)
	af = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = af
	m.StepsLeft = c
	return d
}
func Fn9262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, o, x, y, z, A, B, e, C, D, E, F, G, g, j, k int32
	var p, l, H, I, J, K, L, N, O, q, P, r, b, s, Q, R int32
	var n, t, u, h, S, v, T, U, w, d, V, W, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af int32
	var ag int64
	i = 0
	o = 2
	x = m.G1
	if x == o {
		goto b
	}
	g = l0
	j = l1
	k = l2
	p = i
	l = o
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	q = i
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	b = p
	s = i
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
i:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	d = w
l:
	V = m.G1
	if V == 0 {
		goto m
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
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = G
	k = E
	p = F
	l = D
	goto c
n:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 20
	m.StepsLeft = c
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	q = O
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = R - n
	u = b + n
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 16) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + n + 16
		d = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = c - 1
	T = Fn9150(m, g, 16, 4)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto n
	}
	w = T
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(l)
	W = 145
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(W)
	ag = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	m.StepsLeft = c
	return d
}
func Fn9352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, J, K, L, N, O, c, P, Q, R, S, T, U, g, j, n int32
	var v, w, x, V, W, X, Y, Z, aa, ab, y, ac, ad, d, z, e int32
	var o, ae, A, k, h, B, p, C, af, D, E, q, F, r, s, l int32
	var t, u, ag, G, ah, ai, aj, ak, al, am, an, ao, f, ap, aq, ar int32
	var as, H, I, at int64
	i = 0
	J = m.G1
	if J == 2 {
		goto a
	}
	g = l0
	j = l1
	n = l2
	v = i
	w = i
	x = i
b:
	V = m.G1
	if V == 2 {
		goto c
	}
	y = i
d:
	ac = m.G1
	if ac == 0 {
		goto e
	}
	r = g
	s = j
	l = v
	t = w
	u = x
f:
	ag = m.G1
	G = 0
	if base.B2i32(ag == G)|base.B2i32(y == G) != 0 {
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
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = P
	j = U
	n = Q
	v = R
	w = S
	x = T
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
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
	m.StepsLeft = b
	return
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto d
e:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	e = *(*int32)(unsafe.Add(a, uint32(j+4)))
	o = z - e
	ae = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if e == z {
		goto l
	}
	A = 0
	k = e
	h = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < 8 {
		goto n
	}
	B = 8
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	H = as ^ base.I64_extend_i32_u(A)*72340172838076673
	I = -9187201950435737472
	if (72340172838076672-H|H)&I == I {
		k = k + B
		h = h - B
		goto m
	}
o:
	p = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = p + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if af == A {
		E = C
		goto q
	}
	D = p + 1
	if h != D {
		p = D
		goto p
	}
r:
	E = 0
q:
	q = E
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if q != 0 {
		goto t
	}
	F = o
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	at = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = at
	r = g + 276
	s = g + 4
	l = d
	t = o
	u = e - ae
	goto f
l:
	q = 0
	goto s
n:
	if h == 0 {
		goto r
	}
	goto o
t:
	F = q - e
	goto u
g:
	m.StepsLeft = b - 1
	Fn9199(m, s, r, u, t, n, l)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto k
	}
	goto h
i:
	m.G0 = l + 16
	goto j
}
func Fn9359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, c, i, j int32
	var r, s, t, I, J, K, L, N, O, P, u, Q, R, b, k, S int32
	var v, T, l, n, o, h, p, q, U, w, V, W, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af int32
	var ag, ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	c = l0
	i = l1
	j = l2
	r = g
	s = g
	t = g
b:
	I = m.G1
	if I == 2 {
		goto c
	}
	u = g
d:
	Q = m.G1
	if Q == 0 {
		goto e
	}
	l = c
	n = i
	o = j
	h = r
	p = s
	q = t
f:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(u == w) != 0 {
		goto g
	}
h:
	W = m.G1
	if W == 0 {
		goto i
	}
j:
	m.StepsLeft = d
	return
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = C
	i = D
	j = E
	r = F
	s = H
	t = G
	goto b
k:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 24
	m.StepsLeft = d
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = P
	goto d
e:
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	k = *(*int32)(unsafe.Add(a, uint32(c+200)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	S = *(*int32)(unsafe.Add(a, uint32(c+204)))
	v = S - k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	T = *(*int32)(unsafe.Add(a, uint32(c+172)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	l = c + 264
	n = v
	o = k - T
	h = b
	p = c + 4
	q = b + 8
	goto f
g:
	m.StepsLeft = d - 1
	Fn9200(m, p, l, o, n, 301, q, h)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto k
	}
	goto h
i:
	m.G0 = h + 32
	goto j
}
func Fn9367(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, A, B, C, D, E, g, F, G, H, I, J, b, n, o, p int32
	var q, K, L, N, O, P, Q, R, r, S, s, t, T, U, f, c int32
	var u, i, j, V, W, v, k, X, w, x, Y, Z, y, l, aa, z int32
	var ab, ac, ad, ae, af, ag, ah, h, ai, aj, ak int32
	e = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	b = l0
	n = e
	o = e
	p = e
	q = e
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	r = e
d:
	S = m.G1
	if S == 0 {
		goto e
	}
	f = n
	c = o
	u = e
	i = p
	j = q
f:
	V = m.G1
	if V == 0 {
		goto g
	}
h:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(r == w) != 0 {
		goto i
	}
	y = f
j:
	l = y
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
m:
	m.StepsLeft = d
	return
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = F
	n = J
	o = G
	p = H
	q = I
	goto b
n:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 20
	m.StepsLeft = d
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = R
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(b+432)))
	U = *(*int32)(unsafe.Add(a, uint32(b+424)))
	f = t
	c = U
	u = base.B2i32(t == 0)
	i = T
	j = s
	goto f
g:
	if u != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = f + 8
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(uint32(W-k) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(v))) = c + k
		l = f + k + 12
		goto k
	}
o:
	goto h
i:
	x = 1
	m.StepsLeft = d - 1
	Y = Fn9150(m, j, c, x)
	a = m.M
	d = m.StepsLeft
	Z = m.G1
	if Z == x {
		goto n
	}
	y = Y
	goto j
l:
	if c != 0 {
		goto p
	}
q:
	z = b + 416
	ab = *(*int32)(unsafe.Add(a, uint32(b+424)))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	goto m
p:
	base.MemoryCopy(m, l, i, c)
	goto q
}
func Fn9470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, h, L, N, O, P, d, i, r, s, Q int32
	var R, S, T, U, V, W, t, X, Y, u, Z, v, c, aa, w, ab int32
	var e, ac, x, y, j, f, z, l, A, ad, B, n, C, o, p, q int32
	var ae, D, af, ag, ah, ai, aj, ak, al, am, k, an, ao, ap int32
	var aq, E, F, ar int64
	g = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	d = l0
	i = l1
	r = g
	s = g
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	t = g
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	v = g
	c = s
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	o = d
	p = i
	q = r
i:
	ae = m.G1
	D = 0
	if base.B2i32(ae == D)|base.B2i32(t == D) != 0 {
		goto j
	}
a:
	ag = m.G1
	if ag == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = L
	i = N
	r = P
	s = O
	goto c
m:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	t = W
	goto e
f:
	Y = m.G0
	u = Y - 16
	m.G0 = u
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = base.B2i32(Z != 2)
	c = u
	goto g
h:
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+172)))
	e = w + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac != 95 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if x == 48 {
		goto a
	}
	if base.B2i32(uint32((x-48)&255) < 10) == 0 {
		goto a
	}
	y = 0
	j = e
	f = 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < 8 {
		goto o
	}
	z = 8
	aq = *(*int64)(unsafe.Add(a, uint32(j)))
	E = aq ^ base.I64_extend_i32_u(y)*72340172838076673
	F = -9187201950435737472
	if (72340172838076672-E|E)&F == F {
		j = j + z
		f = f - z
		goto n
	}
p:
	l = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l + j
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ad == y {
		n = A
		goto r
	}
	B = l + 1
	if f != B {
		l = B
		goto q
	}
s:
	n = 0
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if n != 0 {
		goto t
	}
	C = 2
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	o = d + 276
	p = d + 4
	q = w
	goto i
o:
	if f == 0 {
		goto s
	}
	goto p
t:
	C = n - e
	goto u
j:
	m.StepsLeft = b - 1
	Fn9199(m, p, o, q, 2, 213, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto m
	}
	goto a
k:
	m.G0 = c + 16
	goto l
}
func Fn9540(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.StepsLeft
	a := m.M
	var u, v, T, w, x, r, y, e, b, z, A, B, C, D, E, F int32
	var h, f, G, U, H, V, g, j, l, I, n, o, J, K, L, N int32
	var O, s, p, q, P, k, Q, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, d, R, t, S, i int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax int64
	u = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = T - 1
	x = w & base.I32_wrap_i64(l2)
	r = v + x<<4
	y = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if y == 0 {
		i = r
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 8
	A = b - z
	B = 4
	C = b - B
	D = 2
	E = b - D
	F = y
	h = r
	f = v
	G = x
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ah = *(*int64)(unsafe.Add(a, uint32(h)))
	if ah != l2 {
		d = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = U + F<<3
	V = *(*int32)(unsafe.Add(a, uint32(H-4)))
	if V != b {
		d = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if base.B2i32(uint32(b) < 17) == 0 {
		goto f
	}
	if base.B2i32(uint32(b) < uint32(z)) == 0 {
		goto g
	}
	if base.B2i32(uint32(b) < uint32(B)) == 0 {
		goto h
	}
	if base.B2i32(uint32(b) < uint32(D)) == 0 {
		goto i
	}
	if b != 1 {
		i = h
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af == ag {
		i = h
		goto b
	}
	d = f
a:
	R = (G + 1) & w
	t = d + R<<4
	S = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if S != 0 {
		F = S
		h = t
		f = d
		G = R
		goto e
	}
	i = t
b:
	m.StepsLeft = c
	return i
f:
	j = 0
	if 32 <= uint32(b) {
		goto j
	}
	s = j
k:
	p = b - 8
	if uint32(p) <= uint32(s) {
		goto d
	}
	q = s
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(g+q)))
	ar = *(*int64)(unsafe.Add(a, uint32(e+q)))
	if aq == ar {
		goto m
	}
	Q = 0
n:
	if Q != 0 {
		i = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	d = W
	goto a
c:
	Q = k
	goto n
j:
	l = j
	I = b
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = e + l
	ai = *(*int64)(unsafe.Add(a, uint32(n)))
	o = g + l
	aj = *(*int64)(unsafe.Add(a, uint32(o)))
	if ai != aj {
		k = j
		goto c
	}
	J = 8
	ak = *(*int64)(unsafe.Add(a, uint32(n+J)))
	al = *(*int64)(unsafe.Add(a, uint32(o+J)))
	if ak != al {
		k = j
		goto c
	}
	K = 16
	am = *(*int64)(unsafe.Add(a, uint32(n+K)))
	an = *(*int64)(unsafe.Add(a, uint32(o+K)))
	if am != an {
		k = j
		goto c
	}
	L = 24
	ao = *(*int64)(unsafe.Add(a, uint32(n+L)))
	ap = *(*int64)(unsafe.Add(a, uint32(o+L)))
	if ao != ap {
		k = j
		goto c
	}
	N = 32
	O = I - N
	if 31 < uint32(O) {
		l = l + N
		I = O
		goto o
	}
	s = b & -32
	goto k
d:
	as = *(*int64)(unsafe.Add(a, uint32(g+p)))
	at = *(*int64)(unsafe.Add(a, uint32(e+p)))
	k = base.B2i32(as == at)
	goto c
m:
	P = q + 8
	if uint32(P) < uint32(p) {
		q = P
		goto l
	}
	goto d
g:
	au = *(*int64)(unsafe.Add(a, uint32(g)))
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	if au != av {
		d = f
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(g+A)))
	ax = *(*int64)(unsafe.Add(a, uint32(e+A)))
	if aw != ax {
		d = f
		goto a
	}
	i = h
	goto b
h:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if X != Y {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(e+C)))
	if Z != aa {
		d = f
		goto a
	}
	i = h
	goto b
i:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ab != ac {
		d = f
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+E))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e+E))))
	if ad != ae {
		d = f
		goto a
	}
	i = h
	goto b
}
func Fn9598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, g, r, h int32
	var l, s, t, aj, ak, al, am, an, ao, ap, i, aq, E, F, ar, as int32
	var at, au, av, aw, ax, u, ay, az, aA, aB, aC, aD, aE, aF, G, H int32
	var aG, aH, I, aI, aJ, aK, aL, aM, aN, J, aO, aP, aQ, aR, aS, K int32
	var aT, c, aU, L, aV, aW, aX, aY, aZ, j, a0, a1, a2, a3, a4, v int32
	var w, x, y, z, a5, a6, a7, a8, a9, ba, bb, A, bc, N, bd, be int32
	var n, bf, O, bg, bh, P, Q, bi, bj, bk, bl, bm, bn, k, bo, bp int32
	var bq, R, S, br, d, bs, bt, bu, bv, bw, bx, by, bz, T, B, U int32
	var V, C, W, o, p, q, bA, bB, bC, bD, bE, bF, f, bG, bH, bI int32
	var X int64
	_ = bt
	D = 0
	Y = m.G1
	if Y == 2 {
		goto f
	}
	g = l0
	r = l1
	h = l2
	l = l3
	s = l4
	t = D
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = D
i:
	aq = m.G1
	E = 0
	if base.B2i32(aq == E)|base.B2i32(i == E) != 0 {
		goto j
	}
	c = t
k:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	d = h
m:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 2) != 0 {
		goto n
	}
o:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(i == 3) != 0 {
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
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = ad
	r = ai
	h = ae
	l = af
	s = ag
	t = ah
	goto g
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = q
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
	m.StepsLeft = b
	return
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
	F = 0
	ar = m.G1
	if ar == 2 {
		goto t
	}
	u = F
u:
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto v
	}
	G = F
w:
	if base.B2i32(ay == 0)|base.B2i32(G == 0) != 0 {
		goto x
	}
	I = u
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aT = m.G1
	if aT == 1 {
		o = h
		p = t
		q = 0
		goto a
	}
	c = K
	goto k
t:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto u
A:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + J
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + J
	K = 0
	goto b
v:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = aF
	goto w
x:
	H = 1
	m.StepsLeft = b - 1
	aG = Fn4444(m, H, 12)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == H {
		goto A
	}
	I = aG
	goto y
z:
	K = I
	goto b
l:
	L = 0
	aV = m.G1
	if aV == 2 {
		goto B
	}
	v = c
	w = r
	x = h
	y = l
	z = L
C:
	a5 = m.G1
	if a5 == 2 {
		goto D
	}
	A = L
E:
	bc = m.G1
	N = 0
	if base.B2i32(bc == N)|base.B2i32(A == N) != 0 {
		goto F
	}
	n = z
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(A == 1) != 0 {
		goto H
	}
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	br = m.G1
	if br == S {
		o = h
		p = c
		q = S
		goto a
	}
	d = R
	goto m
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = a0
	w = a1
	x = a2
	y = a3
	z = a4
	goto C
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = Q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	R = 0
	goto c
D:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	A = bb
	goto E
F:
	m.StepsLeft = b - 1
	bd = Fn4561(m, 576)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		P = z
		Q = 0
		goto d
	}
	n = bd
	goto G
H:
	m.StepsLeft = b - 1
	Fn9331(m, v, n, w, x, y)
	a = m.M
	b = m.StepsLeft
	O = 1
	bg = m.G1
	if bg == O {
		P = n
		Q = O
		goto d
	}
	goto I
J:
	R = n
	goto c
n:
	m.StepsLeft = b - 1
	bt = Fn9338(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		o = d
		p = c
		q = 2
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn9590(m, g, d, l, s)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = d
		p = c
		q = 3
		goto a
	}
	goto q
r:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if by == 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn9172(m, d+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9152(m, d+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9152(m, d+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T != 0 {
		goto M
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V != 0 {
		goto O
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	goto s
K:
	bz = *(*int32)(unsafe.Add(a, uint32(d+276)))
	if bz != 0 {
		goto P
	}
	X = 25769803776
Q:
	*(*int64)(unsafe.Add(a, uint32(g))) = X
	goto L
P:
	X = 0
	goto Q
M:
	B = T
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4584(m, B)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		B = U
		goto R
	}
	goto N
O:
	C = V
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4584(m, C)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		C = W
		goto S
	}
	goto e
	goto e
}
func Fn9630(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, u, v, w, x, h, y, z, b, i, A, B, e, C, D, E int32
	var F, G, H, I, J, j, K, L, N, O, P, k, Q, R, S, T int32
	var U, l, V, W, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah int32
	var ai, o, aj, ak, d, f, al, p, am, an, ao, ap, aq, ar, as, at int32
	var q, au, av, aw, ax, ay, az, aA, aB, aC, g, aD, r, aE, aF, aG int32
	var aH, aI, aJ, aK, s, aL, aM, aN int32
	_ = am
	t = m.G1
	if t == 2 {
		goto b
	}
	b = l0
	i = 0
c:
	A = m.G0
	B = m.G1
	if B != 0 {
		goto d
	}
	e = A
e:
	C = m.G1
	D = m.G1
	if D == 2 {
		goto f
	}
	j = 0
g:
	if base.B2i32(C == 0)|base.B2i32(j == 0) != 0 {
		goto h
	}
	r = b
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 8
	m.StepsLeft = c
	return 0
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = y
	i = z
	goto c
d:
	e = i
	goto e
f:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = J
	goto g
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	switch K {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	}
	l = 0
	V = m.G1
	if V == 2 {
		goto o
	}
	n = l
p:
	ac = m.G1
	if ac == 2 {
		goto q
	}
	o = l
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	f = n
t:
	al = m.G1
	p = 0
	if base.B2i32(al == p)|base.B2i32(o == p) != 0 {
		goto u
	}
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aD = m.G1
	if aD == 1 {
		goto k
	}
	r = g
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = b
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b + 24584
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	m.G1 = 1
	m.G2 = b
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if uint32(aC) < uint32(aA) {
		goto y
	}
	g = -1
	goto a
n:
	m.G1 = 0
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(T) < uint32(R) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 2
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	g = U
	goto a
m:
	m.G1 = 0
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if !(uint32(P) < uint32(N)) {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 2
		k = 0
		*(*int32)(unsafe.Add(a, _consts[85])) = k
		g = k
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	n = ab
	goto p
A:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	q = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + q
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = f
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + q
	goto x
q:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = ai
	goto r
s:
	ak = m.G0
	d = ak - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 108
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16851228
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16908010
	*(*int32)(unsafe.Add(a, uint32(d))) = 16981085
	f = d
	goto t
u:
	m.StepsLeft = c - 1
	am = Fn9792(m, 18700336, 17010044, f)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto A
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e
	m.StepsLeft = c
	return r
}
func Fn9652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, y, z, A, B, e, C, D, E, F, f, o, p, q, G int32
	var H, I, J, K, L, N, r, O, s, t, j, c, k, P, l, g int32
	var n, Q, u, R, S, h, T, U, v, w, V, W, X, Y, Z, aa int32
	var ab, i, ac, ad, ae int32
	d = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	f = l0
	o = d
	p = d
	q = d
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	r = d
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	j = o
	c = p
	k = q
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	g = j
	n = k
h:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(r == u) != 0 {
		goto i
	}
	h = g
j:
	T = m.G1
	if T == 0 {
		goto k
	}
	v = h
l:
	w = v
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = C
	o = E
	p = D
	q = F
	goto b
o:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
	m.StepsLeft = b
	return 0
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	r = N
	goto d
e:
	m.StepsLeft = b - 1
	s = Fn9833(m, 40)
	a = m.M
	b = m.StepsLeft
	t = 0
	j = t
	c = s
	k = base.B2i32(s == t)
	goto f
g:
	if k != 0 {
		w = j
		goto m
	}
	m.StepsLeft = b - 1
	l = Fn9833(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if l != 0 {
		g = l
		n = c + 28
		goto h
	}
	m.StepsLeft = b - 1
	Fn9834(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	R = Fn9682(m, f, g, 4096, 0, n)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto o
	}
	h = R
	goto j
k:
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		v = c
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn9834(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = h
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return w
}
func Fn9677(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, c, w, x, y, z, A, B, C, e int32
	var D, g, E, F, G, H, I, J, K, L, N, d, O, P, Q, R int32
	var S, T, U, V, h, W, X, i, Y, Z, aa, ab, ac, ad, j, ae int32
	var af, ag, ah, ai, k, l, aj, f, ak, n, al, am, an, ao, ap, o int32
	var aq, ar, as, at, au int32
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
	e = 0
f:
	D = m.G1
	g = 0
	if base.B2i32(D == g)|base.B2i32(e == g) != 0 {
		goto g
	}
h:
	F = m.G1
	if base.B2i32(F == 0)|base.B2i32(e == 1) != 0 {
		goto i
	}
	f = c
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = n
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + o
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + o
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
	e = C
	goto f
g:
	m.StepsLeft = b - 1
	Fn9715(m)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		n = 0
		goto a
	}
	goto h
i:
	G = m.G1
	if G == 2 {
		goto l
	}
	d = c
m:
	O = m.G1
	P = m.G1
	if P == 2 {
		goto n
	}
	h = 0
o:
	if base.B2i32(O == 0)|base.B2i32(h == 0) != 0 {
		goto p
	}
	i = d
q:
	Y = m.G1
	if Y == 0 {
		k = i & 65535
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = 1
	aj = m.G1
	if aj == l {
		n = l
		goto a
	}
	f = k
	goto j
l:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	d = N
	goto m
r:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + j
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + j
	k = 0
	goto b
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
	goto o
p:
	m.StepsLeft = b - 1
	W = m.Wasi_snapshot_preview1.Fd_close(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto r
	}
	i = W
	goto q
k:
	if f != 0 {
		*(*int32)(unsafe.Add(a, _consts[4])) = f
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn9746(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var l, v, a7, af, ag, a8, n, w, ah, F, o, ai, aj, x, G, ak int32
	var H, al, a9, p, y, am, I, q, an, ao, z, J, ap, A, d, e int32
	var aq int32
	var ar, f, as, at, au, av, aw, ax, ay, ba, bb, K, L, az, aA, aB int64
	var aC, aD, aE, aF, aG, r, N, j, O, aH, P, B, Q, s, R, g int64
	var S, C, T, aI, U, bc, bd, aJ, aK, aL, be, c, aM, bf, bg, bh int64
	var bi, bj, bk, bl, h, aN, aO, aP, aQ, aR, aS, aT, bm, bn, V, W int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, t, X, k, Y, a2, Z, D, aa int64
	var u, ab, i, ac, E, ad, a3, ae, bo, bp, a4, a5, a6, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB int64
	l = l0 + 72
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	v = base.I32_wrap_i64(ar) & 127
	a7 = 128
	*(*uint8)(unsafe.Add(a, uint32(l+v))) = uint8(a7)
	af = v + 1
	if uint32(v) < 112 {
		H = af
		c = ar
	} else {
		ag = v ^ 127
		if ag != 0 {
			base.MemoryFill(m, af+l, int32(0), ag)
		} else {
		}
		a8 = m.G0
		n = a8 - 640
		m.G0 = n
		w = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = *(*int64)(unsafe.Add(a, uint32(l+w)))
			as = 56
			at = 65280
			au = 40
			av = 16711680
			aw = 24
			ax = 4278190080
			ay = 8
			*(*int64)(unsafe.Add(a, uint32(w+n))) = f<<(uint(as)%64) | f&at<<(uint(au)%64) | (f&av<<(uint(aw)%64) | f&ax<<(uint(ay)%64)) | (int64(uint64(f)>>(uint(ay)%64))&ax | int64(uint64(f)>>(uint(aw)%64))&av | (int64(uint64(f)>>(uint(au)%64))&at | int64(uint64(f)>>(uint(as)%64))))
			ah = w + 8
			if ah != 128 {
				w = ah
				continue
			}
			break
			break
		}
		F = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			o = F + n
			ba = *(*int64)(unsafe.Add(a, uint32(o)))
			bb = *(*int64)(unsafe.Add(a, uint32(o+72)))
			K = *(*int64)(unsafe.Add(a, uint32(o+112)))
			ai = 8
			L = *(*int64)(unsafe.Add(a, uint32(o+ai)))
			*(*int64)(unsafe.Add(a, uint32(o+128))) = ba + (bb + (base.I64_rotl(K, int64(45)) ^ base.I64_rotl(K, int64(3)) ^ int64(uint64(K)>>6))) + (base.I64_rotl(L, int64(63)) ^ base.I64_rotl(L, int64(56)) ^ int64(uint64(L)>>7))
			aj = F + ai
			if aj != 512 {
				F = aj
				continue
			}
			break
			break
		}
		az = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		aA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		aB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		aC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		aD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		aE = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		aF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		aG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		N = aF
		O = aC
		P = az
		Q = aE
		R = aA
		S = aG
		T = aB
		U = aD
		G = 0
		r = N
		j = O
		aH = P
		B = Q
		s = R
		g = S
		C = T
		aI = U
		x = G
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			bc = *(*int64)(unsafe.Add(a, uint32(x+n)))
			bd = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
			aJ = bc + (bd + (aH + (base.I64_rotl(j, int64(50)) ^ base.I64_rotl(j, int64(46)) ^ base.I64_rotl(j, int64(23))) + ((s^C)&j ^ s)))
			aK = aJ + (B&(r|g) | g&r + (base.I64_rotl(g, int64(36)) ^ base.I64_rotl(g, int64(30)) ^ base.I64_rotl(g, int64(25))))
			aL = aJ + aI
			ak = x + 8
			if ak != 640 {
				N = g
				O = aL
				P = s
				Q = r
				R = C
				S = aK
				T = j
				U = B
				G = ak
				r = N
				j = O
				aH = P
				B = Q
				s = R
				g = S
				C = T
				aI = U
				x = G
				continue
			}
			break
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = s + az
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = C + aA
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j + aB
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aL + aC
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B + aD
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r + aE
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g + aF
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK + aG
		m.G0 = n + 640
		be = *(*int64)(unsafe.Add(a, uint32(l0)))
		H = 0
		c = be
	}
	al = 120 - H
	if al != 0 {
		base.MemoryFill(m, l+H, int32(0), al)
	} else {
	}
	aM = c << 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(aM)
	bf = int64(uint64(c) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(l0)+198)) = uint8(bf)
	bg = int64(uint64(c) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(l0)+197)) = uint8(bg)
	bh = int64(uint64(c) >> 21)
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bh)
	bi = int64(uint64(c) >> 29)
	*(*uint8)(unsafe.Add(a, uint32(l0)+195)) = uint8(bi)
	bj = int64(uint64(c) >> 37)
	*(*uint8)(unsafe.Add(a, uint32(l0)+194)) = uint8(bj)
	bk = int64(uint64(c) >> 45)
	*(*uint8)(unsafe.Add(a, uint32(l0)+193)) = uint8(bk)
	bl = int64(uint64(c) >> 53)
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	a9 = m.G0
	p = a9 - 640
	m.G0 = p
	y = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		h = *(*int64)(unsafe.Add(a, uint32(l+y)))
		aN = 56
		aO = 65280
		aP = 40
		aQ = 16711680
		aR = 24
		aS = 4278190080
		aT = 8
		*(*int64)(unsafe.Add(a, uint32(y+p))) = h<<(uint(aN)%64) | h&aO<<(uint(aP)%64) | (h&aQ<<(uint(aR)%64) | h&aS<<(uint(aT)%64)) | (int64(uint64(h)>>(uint(aT)%64))&aS | int64(uint64(h)>>(uint(aR)%64))&aQ | (int64(uint64(h)>>(uint(aP)%64))&aO | int64(uint64(h)>>(uint(aN)%64))))
		am = y + 8
		if am != 128 {
			y = am
			continue
		}
		break
		break
	}
	I = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		q = I + p
		bm = *(*int64)(unsafe.Add(a, uint32(q)))
		bn = *(*int64)(unsafe.Add(a, uint32(q+72)))
		V = *(*int64)(unsafe.Add(a, uint32(q+112)))
		an = 8
		W = *(*int64)(unsafe.Add(a, uint32(q+an)))
		*(*int64)(unsafe.Add(a, uint32(q+128))) = bm + (bn + (base.I64_rotl(V, int64(45)) ^ base.I64_rotl(V, int64(3)) ^ int64(uint64(V)>>6))) + (base.I64_rotl(W, int64(63)) ^ base.I64_rotl(W, int64(56)) ^ int64(uint64(W)>>7))
		ao = I + an
		if ao != 512 {
			I = ao
			continue
		}
		break
		break
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	X = a0
	Y = aX
	Z = aU
	aa = aZ
	ab = aV
	ac = a1
	ad = aW
	ae = aY
	J = 0
	t = X
	k = Y
	a2 = Z
	D = aa
	u = ab
	i = ac
	E = ad
	a3 = ae
	z = J
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		bo = *(*int64)(unsafe.Add(a, uint32(z+p)))
		bp = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
		a4 = bo + (bp + (a2 + (base.I64_rotl(k, int64(50)) ^ base.I64_rotl(k, int64(46)) ^ base.I64_rotl(k, int64(23))) + ((u^E)&k ^ u)))
		a5 = a4 + (D&(t|i) | i&t + (base.I64_rotl(i, int64(36)) ^ base.I64_rotl(i, int64(30)) ^ base.I64_rotl(i, int64(25))))
		a6 = a4 + a3
		ap = z + 8
		if ap != 640 {
			X = i
			Y = a6
			Z = u
			aa = t
			ab = E
			ac = a5
			ad = k
			ae = D
			J = ap
			t = X
			k = Y
			a2 = Z
			D = aa
			u = ab
			i = ac
			E = ad
			a3 = ae
			z = J
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = u + aU
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = E + aV
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = k + aW
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = a6 + aX
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D + aY
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t + aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i + a0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5 + a1
	m.G0 = p + 640
	A = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l1 + A
		e = A + (l0 + 8)
		bq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bq)
		br = int64(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(br)
		bs = *(*int64)(unsafe.Add(a, uint32(e)))
		bt = int64(uint64(bs) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(bt)
		bu = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(bu)
		bv = *(*int64)(unsafe.Add(a, uint32(e)))
		bw = int64(uint64(bv) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(bw)
		bx = *(*int64)(unsafe.Add(a, uint32(e)))
		by = int64(uint64(bx) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(by)
		bz = *(*int64)(unsafe.Add(a, uint32(e)))
		bA = int64(uint64(bz) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(bA)
		bB = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(bB)
		aq = A + 8
		if aq != 64 {
			A = aq
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn9791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ay, az, aA, aB, aC, o, aD, aE, aF, aG, p, c, W, X, aH int32
	var aI, aJ, aK, aL, aM, aN, q, aO, aP, e, aQ, aR, aS, aT, aU, aV int32
	var aW, r, s, t, Y, aX, Z, aa, ab, f, aY, ac, aZ, G, a0, H int32
	var I, ad, g, u, a1, ae, v, a2, a3, a4, a5, a6, h, a7, a8, a9 int32
	var ba, bb, i, J, af, ag, w, bc, bd, be, bf, bg, bh, bi, x, bj int32
	var bk, ah, y, j, bl, k, bm, ai, aj, bn, bo, K, bp, z, ak, bq int32
	var br, A, B, bs, bt, al, bu, am, C, an, ao, bv, ap, L, N, bw int32
	var bx, D, by, bz, bA, aq, ar, bB, O, P, Q, R, bC, bD, bE, bF int32
	var bG, bH, l, bI, bJ, bK, as, bL, d, bM, bN, at, au, bO, bP, av int32
	var bQ, n, bR, aw, bS, bT, bU, bV, ax, S, bW, T, U, V, bX, bY int32
	var bZ, b0, b1, b2, E, b3, b4, b5 int32
	_, _ = aY, bT
	F = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	p = l0
	c = l1
	W = F
	X = F
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	q = F
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	g = W
	u = X
k:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(q == ae) != 0 {
		goto l
	}
	d = p
m:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto n
	}
	at = base.B2i32(d < 0)
o:
	if at != 0 {
		goto p
	}
	au = 1
q:
	if au == 0 {
		S = g
		goto d
	}
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	n = g
s:
	bR = m.G1
	if n != 0 {
		goto t
	}
	aw = 1
u:
	if aw == 0 {
		S = n
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	bV = m.G1
	if bV != 0 {
		goto x
	}
	ax = 0
y:
	S = ax
d:
	bW = m.G1
	if bW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 16
	aC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = aD
	c = aG
	W = aE
	X = aF
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = V
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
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
	q = aN
	goto i
j:
	aP = 16909073
	e = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aQ == e&255 {
		goto A
	}
	aR = 16909074
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if aS == e&255 {
		r = aR
		s = 3
		goto b
	}
	aT = 16909075
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if aU == e&255 {
		r = aT
		s = 2
		goto b
	}
	aV = 16909076
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aW != e&255 {
	}
	r = aV
	s = 1
b:
	t = r
	Y = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if e&255 == aX {
		goto C
	}
	Z = 1
	aa = Y - Z
	if aa != 0 {
		t = t + Z
		Y = aa
		goto B
	}
	ab = 0
D:
	if ab == 0 {
		goto E
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aY = base.B2i32(f == 114)
	if f == 114 {
		goto F
	}
	ac = 268435456
G:
	m.StepsLeft = b - 1
	aZ = Fn9818(m, c, 43)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto H
	}
	G = ac
I:
	m.StepsLeft = b - 1
	a0 = Fn9818(m, c, 120)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto J
	}
	H = G
K:
	if f == 114 {
		goto L
	}
	I = H | 4096
M:
	if f == 119 {
		goto N
	}
	ad = I
O:
	g = 0
	u = ad | base.B2i32(f == 97)
	goto k
A:
	r = aP
	s = 4
	goto b
C:
	ab = t
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	m.StepsLeft = b
	return 0
F:
	ac = 67108864
	goto G
H:
	G = 335544320
	goto I
J:
	H = G | 16384
	goto K
L:
	I = H
	goto M
N:
	ad = I | 32768
	goto O
l:
	v = 0
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	i = p
	J = u
	af = v
	ag = v
	w = v
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = v
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	y = af
	j = ag
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	k = y
W:
	bm = m.G1
	ai = 0
	if base.B2i32(bm == ai)|base.B2i32(x == ai) != 0 {
		goto X
	}
	K = i
Y:
	bp = m.G1
	if bp == 0 {
		C = K
		an = k
		ao = w
		goto Z
	}
	z = K
	ak = k
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	A = ak
	B = w
ac:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 1) != 0 {
		goto ad
	}
	am = z
ae:
	C = am
	an = A
	ao = B
Z:
	bv = m.G1
	if bv == 0 {
		goto af
	}
	L = an
	N = ao
ag:
	bw = m.G1
	if bw == 0 {
		goto ah
	}
	D = L
ai:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(x == 2) != 0 {
		goto aj
	}
	aq = D
ak:
	ar = aq
al:
	bB = m.G1
	if bB == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		T = p
		U = g
		V = 0
		goto a
	}
	d = as
	goto m
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = a7
	J = bb
	af = a8
	ag = a9
	w = ba
	goto Q
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = R
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	as = 0
	goto e
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ah = bk - 16
	m.G0 = ah
	y = 0
	j = ah
	goto U
V:
	if y != 0 {
		z = i
		ak = y
		goto aa
	}
	k = j + 12
	goto W
X:
	aj = 1
	m.StepsLeft = b - 1
	bn = Fn9697(m, i, k, 18896788, 18896792, aj)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == aj {
		O = i
		P = k
		Q = w
		R = 0
		goto c
	}
	K = bn
	goto Y
ab:
	br = *(*int32)(unsafe.Add(a, _consts[45]))
	A = j + 12
	B = br
	goto ac
ad:
	m.StepsLeft = b - 1
	bt = Fn9716(m, z, A, 18896788, B)
	a = m.M
	b = m.StepsLeft
	al = 1
	bu = m.G1
	if bu == al {
		O = z
		P = A
		Q = B
		R = al
		goto c
	}
	am = bt
	goto ae
af:
	ap = -1
	L = ap
	N = base.B2i32(C != ap)
	goto ag
ah:
	if N != 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[46]))
		D = bx
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 44
	ar = L
	goto al
aj:
	m.StepsLeft = b - 1
	bz = Fn9687(m, C, D, J)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		O = C
		P = D
		Q = N
		R = 2
		goto c
	}
	aq = bz
	goto ak
am:
	m.G0 = j + 16
	as = ar
	goto e
n:
	at = u
	goto o
p:
	au = bM
	goto q
r:
	m.StepsLeft = b - 1
	bP = Fn9781(m, d, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bQ = m.G1
	if bQ == av {
		T = d
		U = g
		V = av
		goto a
	}
	n = bP
	goto s
t:
	aw = bR
	goto u
v:
	m.StepsLeft = b - 1
	bT = Fn9677(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		T = d
		U = n
		V = 2
		goto a
	}
	goto w
x:
	ax = n
	goto y
z:
	m.StepsLeft = b
	return S
}
func Fn9793(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, C, D, E, F, G, f, H, I, J, K, b, d, q, r, L int32
	var N, O, P, Q, R, S, s, T, U, l, V, g, e, W, t, u int32
	var n, X, v, Y, w, o, x, Z, aa, p, h, ab, y, z, ac, ad int32
	var A, ae, af, B, i, ag, ah, ai, aj, ak, al, am, j, an, ao, ap int32
	k = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	b = l0
	d = l1
	q = k
	r = k
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	s = k
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	g = q
	e = r
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	p = d
	h = g
i:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(s == y) != 0 {
		goto j
	}
	A = b
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	B = h
m:
	i = B
a:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = H
	d = K
	q = I
	r = J
	goto c
o:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	m.StepsLeft = c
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
	U = m.G0
	l = U - 16
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(d)
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = V
	e = l
	goto g
h:
	if g != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t - 1 | t
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&8 != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + X
	v = 0
r:
	if v != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = Y
t:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == o {
		goto u
	}
	x = d & 255
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x != Z {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 1
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
		i = x
		goto a
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = e + 15
	h = aa
	goto i
p:
	w = g
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = u | 32
	v = -1
	goto r
s:
	i = -1
	goto a
j:
	z = 1
	m.StepsLeft = c - 1
	ac = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, b, p, z)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == z {
		goto o
	}
	A = ac
	goto k
l:
	if A == 1 {
		af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
		B = af
		goto m
	}
	i = -1
	goto a
n:
	m.G0 = e + 16
	m.StepsLeft = c
	return i
}
func Fn9815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	e := m.M
	var v, O, w, h, x, y, i, P, z, j, A, B, k, Q, r, l int32
	var C, D, n, R, E, F, a, b, d, S, o, s, T, G, H, I int32
	var J, t, u, p, f, g, q, K, U, L, N int32
	v = 0
	if l0&3 == v {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if O == l1&255 {
		goto f
	}
	w = 1
	h = l2 - w
	x = 0
	y = base.B2i32(h != x)
	i = l0 + w
	if i&3 == x {
		a = i
		b = h
		d = y
		goto a
	}
	if h == 0 {
		a = i
		b = h
		d = y
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(e, uint32(i))))
	if P == l1&255 {
		f = i
		g = h
		goto b
	}
	z = 2
	j = l2 - z
	A = 0
	B = base.B2i32(j != A)
	k = l0 + z
	if k&3 == A {
		a = k
		b = j
		d = B
		goto a
	}
	if j == 0 {
		a = k
		b = j
		d = B
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	if Q == l1&255 {
		f = k
		g = j
		goto b
	}
	r = 3
	l = l2 - r
	C = 0
	D = base.B2i32(l != C)
	n = l0 + r
	if n&r == C {
		a = n
		b = l
		d = D
		goto a
	}
	if l == 0 {
		a = n
		b = l
		d = D
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	if R == l1&255 {
		f = n
		g = l
		goto b
	}
	E = 4
	F = l2 - E
	a = l0 + E
	b = F
	d = base.B2i32(F != 0)
a:
	if d == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if S == l1&255 {
		u = a
		p = b
		goto e
	}
	if uint32(b) < 4 {
		u = a
		p = b
		goto e
	}
	o = a
	s = b
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(e, uint32(o)))
	G = T ^ l1&255*16843009
	H = -2139062144
	if (16843008-G|G)&H != H {
		f = o
		g = s
		goto b
	}
	I = 4
	J = o + I
	t = s - I
	if 3 < uint32(t) {
		o = J
		s = t
		goto g
	}
	u = J
	p = t
e:
	if p == 0 {
		goto d
	}
	f = u
	g = p
b:
	q = f
	K = g
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(e, uint32(q))))
	if l1&255 == U {
		goto i
	}
	L = 1
	N = K - L
	if N != 0 {
		q = q + L
		K = N
		goto h
	}
d:
	m.StepsLeft = c
	return 0
c:
	a = l0
	b = l2
	d = base.B2i32(l2 != v)
	goto a
f:
	f = l0
	g = l2
	goto b
i:
	m.StepsLeft = c
	return q
}
