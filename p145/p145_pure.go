package p145

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p135"
	"math"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, l, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, n, S, d, T, U, r, s, t, g, h, V, o int32
	var u, W, v, X, Y, Z, w, aa, i, ab, ac, ad, ae, x, j, k int32
	var af, y, ag, ah, z, A, B, ai, aj, ak, al, am, an, p, ao, ap int32
	var aq int32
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
	n = f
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
	if base.B2i32(W == v)|base.B2i32(n == v) != 0 {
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
	j = g
	k = h
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = H
	e = J
	q = I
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
	p = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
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
	d = q
	goto h
i:
	if d != 0 {
		j = e
		k = d
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&31 != 12 {
		j = e
		k = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = r & -2
	t = s
	g = r
	h = s
	goto j
k:
	o = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 17198480 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if u != 0 {
		o = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, h, 17198480)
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
	i = w
w:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if ab != 0 {
		goto x
	}
y:
	x = 0
z:
	m.StepsLeft = b
	return x
v:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	i = aa
	goto w
x:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+356))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+352))
	ae = *(*int32)(unsafe.Add(a, uint32(ac+ad<<4-12)))
	if ae != 0 {
		x = 6
		goto z
	}
	goto y
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828288)
	a = m.M
	b = m.StepsLeft
	y = 1
	ag = m.G1
	if ag == y {
		z = j
		A = k
		B = y
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn254(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	if p == 17201076 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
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
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn359(m, k)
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
	Fn4020(m, h, 16871513)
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
func Fn259(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	if p == 17201076 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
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
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn364(m, k)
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
	Fn4020(m, h, 16871513)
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
func Fn260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, o, L, N, O, c, e, w, P, Q, R int32
	var S, T, U, V, j, W, d, X, Y, x, y, z, f, g, Z, p int32
	var A, aa, B, ab, ac, ad, C, ae, D, k, af, ag, E, ah, q, ai int32
	var F, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	j = i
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
	z = i
	f = e
	g = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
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
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = L
	e = O
	w = N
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
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	if p == 17201076 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ae
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn365(m, k)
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
	F = 1
	m.StepsLeft = b
	return q<<(uint(F)%32) | F
v:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16871513)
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
func Fn264(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	if p == 17201076 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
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
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	af = Fn368(m, k)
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
	Fn4020(m, h, 16871513)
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
func Fn276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, o, L, N, O, c, e, w, P, Q, R int32
	var S, T, U, V, j, W, d, X, Y, x, y, z, f, g, Z, p int32
	var A, aa, B, ab, ac, ad, C, ae, D, k, af, ag, E, ah, q, ai int32
	var F, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	j = i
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
	z = i
	f = e
	g = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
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
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = L
	e = O
	w = N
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
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	if p == 17201076 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ae
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn370(m, k)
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
	if q != 0 {
		goto B
	}
	F = 0
C:
	m.StepsLeft = b
	return F
B:
	F = 6
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16871513)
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
func Fn277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, G, H, I, J, K, o, L, N, O, c, e, w, P, Q, R int32
	var S, T, U, V, j, W, d, X, Y, x, y, z, f, g, Z, p int32
	var A, aa, B, ab, ac, ad, C, ae, D, k, af, ag, E, ah, q, ai int32
	var F, h, l, n, aj, ak, al, r, s, t, u, am, an, ao, ap, aq int32
	var ar, v, as, at, au int32
	i = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l0
	e = i
	w = i
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	j = i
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
	z = i
	f = e
	g = d
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	B = 0
	if base.B2i32(aa == B)|base.B2i32(j == B) != 0 {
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
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = L
	e = O
	w = N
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
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	j = V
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		h = c
		l = e
		n = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	if p == 17201076 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17201076)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ae
A:
	k = D
	goto r
z:
	D = C
	goto A
s:
	m.StepsLeft = b - 1
	ag = Fn370(m, k)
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
	if q != 0 {
		goto B
	}
	F = 6
C:
	m.StepsLeft = b
	return F
B:
	F = 0
	goto C
v:
	m.StepsLeft = b - 1
	Fn4020(m, h, 16871513)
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
func Fn400(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, c, C, D, aM, aN, aO int32
	var aP, aQ, aR, aS, u, aT, aU, E, F, e, l, G, aV, aW, g, aX int32
	var H, aY, aZ, I, J, K, L, v, N, O, P, Q, R, S, T, w int32
	var a0, a1, U, V, W, a2, X, a3, a4, a5, a6, Y, a7, n, a8, a9 int32
	var ba, bb, bc, o, bd, be, bf, b, Z, aa, bg, bh, bi, bj, bk, bl int32
	var bm, ab, bn, bo, ac, ad, p, ae, f, bp, bq, br, x, af, ag, h int32
	var ah, ai, y, aj, ak, bs, al, am, z, bt, an, bu, bv, ao, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, q, bI, bJ, bK, ap, bL int32
	var bM, bN, aq, ar, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW int32
	var bX, s, bY, i, t, as, at, au, av, aw, ax, A, ay, az, aA, bZ float64
	var B, b0, aB, aC float64
	var aD int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	C = j
	D = j
	s = float64(0)
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	u = j
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	e = C
	l = D
	G = j
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	g = l
m:
	aX = m.G1
	H = 0
	if base.B2i32(aX == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	i = s
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	Y = g
	aA = i
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	bM = m.G1
	if bM == 0 {
		goto s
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
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+12))
	c = aJ
	C = aK
	D = aL
	s = bX
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = aC
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = d
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto i
j:
	aU = m.G0
	E = aU - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	l = F
	G = F & 128
	goto k
l:
	if G != 0 {
		Y = l
		aA = s
		goto q
	}
	if l&4 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aW
	goto m
n:
	m.StepsLeft = d - 1
	bY = Fn366(m, c)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		aq = g
		aC = s
		ar = 0
		goto b
	}
	i = bY
	goto o
p:
	I = e + 12
	J = e + 8
	K = e + 4
	t = base.F64_convert_i32_s(g)
	if uint32(g-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(i, t) == 0)&base.F64_ne(i, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	L = g << 2
	v = L - 6884477
	if v < 0 {
		goto t
	}
	Q = 146097
	R = base.I32_div_u_s(v, Q)
	S = v - R*Q
	T = R
u:
	aD = base.I64_extend_i32_u(S|3) * 2939745
	w = base.I32_wrap_i64(aD)
	a0 = base.B2i32(3598247879 < uint32(w))
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_wrap_i64(int64(uint64(aD)>>32)) + T*100 + a0
	a1 = base.I32_div_u_s(w, int32(11758980))
	U = a1*2141 + 197913
	V = int32(uint32(U) >> 16)
	if 3598247879 < uint32(w) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	a2 = base.I32_div_u_s(U&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 | 4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5<<17 | a6<<22
	goto a
c:
	if base.F64_gt(i, t) != 0 {
		goto y
	}
	as = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	at = base.F64_sub(base.F64_add(as, base.F64_convert_i32_s(g+1)), base.F64_floor(base.F64_mul(as, float64(0.25))))
z:
	au = base.F64_add(at, float64(1524))
	av = float64(365.25)
	aw = base.F64_floor(base.F64_div(base.F64_add(au, float64(-122.1)), av))
	ax = base.F64_sub(au, base.F64_floor(base.F64_mul(aw, av)))
	A = base.F64_floor(base.F64_div(ax, float64(30.6001)))
	X = base.F64_le(A, float64(13))
	if X != 0 {
		goto A
	}
	ay = float64(-4715)
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_trunc_sat_f64_s(base.F64_add(aw, ay))
	if X != 0 {
		goto C
	}
	az = float64(-13)
D:
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_trunc_sat_f64_s(base.F64_add(A, az))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_trunc_sat_f64_s(base.F64_sub(ax, base.F64_floor(base.F64_mul(A, float64(30.6001)))))
	goto x
t:
	N = 6884476 - L
	O = 146097
	P = base.I32_div_u_s(N, O)
	S = P*O - N + 146096
	T = P ^ -1
	goto u
v:
	W = V - 12
	goto w
y:
	at = t
	goto z
A:
	ay = float64(-4716)
	goto B
C:
	az = float64(-1)
	goto D
r:
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	b = c
	Z = n
	aa = n
	B = float64(0)
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	ab = n
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	p = Z
	ae = n
	f = aa
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	z = p
L:
	bt = m.G1
	an = 0
	if base.B2i32(bt == an)|base.B2i32(ab == an) != 0 {
		goto M
	}
	aB = B
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
d:
	bB = m.G1
	if bB == 0 {
		goto P
	}
e:
	ap = 1
	bL = m.G1
	if bL == ap {
		aq = Y
		aC = aA
		ar = ap
		goto b
	}
	goto a
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(o)+12))
	b = bd
	Z = be
	aa = bf
	B = bZ
	goto F
Q:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = B
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto e
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ab = bm
	goto H
I:
	bo = m.G0
	ac = bo - 16
	m.G0 = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ad
	ae = ad & 4
	f = ac
	goto J
K:
	if ae != 0 {
		goto d
	}
	if p&2 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = 63
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = x&af - ag + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&af*60
	ah = 86400
	if 86399 < uint32(h) {
		goto S
	}
	ai = h
T:
	if h < 0 {
		goto U
	}
	y = ai
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aj = y
	ak = ag
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = aj + ak
	if al < 0 {
		goto X
	}
	am = base.B2i32(86399 < uint32(al))
Y:
	z = bs + am
	goto L
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = br
	ak = bq
	goto W
S:
	ai = h - ah
	goto T
U:
	y = h + ah
	goto V
X:
	am = -1
	goto Y
M:
	m.StepsLeft = d - 1
	b0 = Fn366(m, b)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto Q
	}
	aB = b0
	goto N
O:
	ao = 4
	m.StepsLeft = d - 1
	Fn367(m, z, aB, f+12, f+8, f+ao)
	a = m.M
	d = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx | ao
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by&131071 | bz<<22 | bA<<17
	goto d
P:
	m.G0 = f + 16
	goto e
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = e + 16
	m.StepsLeft = d
	return int32(uint32(bN)>>22) & 15
}
func Fn401(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, c, C, D, aM, aN, aO int32
	var aP, aQ, aR, aS, u, aT, aU, E, F, e, l, G, aV, aW, g, aX int32
	var H, aY, aZ, I, J, K, L, v, N, O, P, Q, R, S, T, w int32
	var a0, a1, U, V, W, a2, X, a3, a4, a5, a6, Y, a7, n, a8, a9 int32
	var ba, bb, bc, o, bd, be, bf, b, Z, aa, bg, bh, bi, bj, bk, bl int32
	var bm, ab, bn, bo, ac, ad, p, ae, f, bp, bq, br, x, af, ag, h int32
	var ah, ai, y, aj, ak, bs, al, am, z, bt, an, bu, bv, ao, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, q, bI, bJ, bK, ap, bL int32
	var bM, bN, aq, ar, bO, bP, bQ, bR, bS, bT, r, bU, bV, bW int32
	var bX, s, bY, i, t, as, at, au, av, aw, ax, A, ay, az, aA, bZ float64
	var B, b0, aB, aC float64
	var aD int64
	j = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	C = j
	D = j
	s = float64(0)
g:
	aM = m.G1
	if aM == 2 {
		goto h
	}
	u = j
i:
	aT = m.G1
	if aT == 0 {
		goto j
	}
	e = C
	l = D
	G = j
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	g = l
m:
	aX = m.G1
	H = 0
	if base.B2i32(aX == H)|base.B2i32(u == H) != 0 {
		goto n
	}
	i = s
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	Y = g
	aA = i
q:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	bM = m.G1
	if bM == 0 {
		goto s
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
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = *(*float64)(unsafe.Add(a, uint32(k)+12))
	c = aJ
	C = aK
	D = aL
	s = bX
	goto g
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ar
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aq
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = aC
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = d
	return 0
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto i
j:
	aU = m.G0
	E = aU - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	l = F
	G = F & 128
	goto k
l:
	if G != 0 {
		Y = l
		aA = s
		goto q
	}
	if l&4 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aW
	goto m
n:
	m.StepsLeft = d - 1
	bY = Fn366(m, c)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		aq = g
		aC = s
		ar = 0
		goto b
	}
	i = bY
	goto o
p:
	I = e + 12
	J = e + 8
	K = e + 4
	t = base.F64_convert_i32_s(g)
	if uint32(g-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(i, t) == 0)&base.F64_ne(i, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	L = g << 2
	v = L - 6884477
	if v < 0 {
		goto t
	}
	Q = 146097
	R = base.I32_div_u_s(v, Q)
	S = v - R*Q
	T = R
u:
	aD = base.I64_extend_i32_u(S|3) * 2939745
	w = base.I32_wrap_i64(aD)
	a0 = base.B2i32(3598247879 < uint32(w))
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_wrap_i64(int64(uint64(aD)>>32)) + T*100 + a0
	a1 = base.I32_div_u_s(w, int32(11758980))
	U = a1*2141 + 197913
	V = int32(uint32(U) >> 16)
	if 3598247879 < uint32(w) {
		goto v
	}
	W = V
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	a2 = base.I32_div_u_s(U&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(K))) = a2 + 1
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 | 4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5<<17 | a6<<22
	goto a
c:
	if base.F64_gt(i, t) != 0 {
		goto y
	}
	as = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	at = base.F64_sub(base.F64_add(as, base.F64_convert_i32_s(g+1)), base.F64_floor(base.F64_mul(as, float64(0.25))))
z:
	au = base.F64_add(at, float64(1524))
	av = float64(365.25)
	aw = base.F64_floor(base.F64_div(base.F64_add(au, float64(-122.1)), av))
	ax = base.F64_sub(au, base.F64_floor(base.F64_mul(aw, av)))
	A = base.F64_floor(base.F64_div(ax, float64(30.6001)))
	X = base.F64_le(A, float64(13))
	if X != 0 {
		goto A
	}
	ay = float64(-4715)
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = base.I32_trunc_sat_f64_s(base.F64_add(aw, ay))
	if X != 0 {
		goto C
	}
	az = float64(-13)
D:
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_trunc_sat_f64_s(base.F64_add(A, az))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_trunc_sat_f64_s(base.F64_sub(ax, base.F64_floor(base.F64_mul(A, float64(30.6001)))))
	goto x
t:
	N = 6884476 - L
	O = 146097
	P = base.I32_div_u_s(N, O)
	S = P*O - N + 146096
	T = P ^ -1
	goto u
v:
	W = V - 12
	goto w
y:
	at = t
	goto z
A:
	ay = float64(-4716)
	goto B
C:
	az = float64(-1)
	goto D
r:
	n = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	b = c
	Z = n
	aa = n
	B = float64(0)
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	ab = n
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	p = Z
	ae = n
	f = aa
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	z = p
L:
	bt = m.G1
	an = 0
	if base.B2i32(bt == an)|base.B2i32(ab == an) != 0 {
		goto M
	}
	aB = B
N:
	bv = m.G1
	if bv == 0 {
		goto O
	}
d:
	bB = m.G1
	if bB == 0 {
		goto P
	}
e:
	ap = 1
	bL = m.G1
	if bL == ap {
		aq = Y
		aC = aA
		ar = ap
		goto b
	}
	goto a
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*float64)(unsafe.Add(a, uint32(o)+12))
	b = bd
	Z = be
	aa = bf
	B = bZ
	goto F
Q:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = B
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	goto e
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ab = bm
	goto H
I:
	bo = m.G0
	ac = bo - 16
	m.G0 = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ad
	ae = ad & 4
	f = ac
	goto J
K:
	if ae != 0 {
		goto d
	}
	if p&2 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 2
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	af = 63
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = x&af - ag + int32(uint32(x)>>12)&31*3600 + int32(uint32(x)>>6)&af*60
	ah = 86400
	if 86399 < uint32(h) {
		goto S
	}
	ai = h
T:
	if h < 0 {
		goto U
	}
	y = ai
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aj = y
	ak = ag
W:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = aj + ak
	if al < 0 {
		goto X
	}
	am = base.B2i32(86399 < uint32(al))
Y:
	z = bs + am
	goto L
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = br
	ak = bq
	goto W
S:
	ai = h - ah
	goto T
U:
	y = h + ah
	goto V
X:
	am = -1
	goto Y
M:
	m.StepsLeft = d - 1
	b0 = Fn366(m, b)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto Q
	}
	aB = b0
	goto N
O:
	ao = 4
	m.StepsLeft = d - 1
	Fn367(m, z, aB, f+12, f+8, f+ao)
	a = m.M
	d = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx | ao
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by&131071 | bz<<22 | bA<<17
	goto d
P:
	m.G0 = f + 16
	goto e
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.G0 = e + 16
	m.StepsLeft = d
	return int32(uint32(bN)>>17) & 31
}
func Fn483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, j, e, G, H int32
	var I, ah, ai, aj, ak, al, am, an, k, ao, ap, l, c, n, u, aq int32
	var J, K, ar, as, v, at, o, au, av, aw, L, ax, w, ay, p, az int32
	var N, aA, aB, aC, aD, aE, q, aF, aG, aH, aI, x, y, z, O, aJ int32
	var aK, aL, aM, aN, aO, aP, A, aQ, aR, f, r, s, d, aS, P, aT int32
	var aU, aV, aW, B, aX, C, aY, aZ, Q, a0, R, S, a1, a2, a3, a4 int32
	var a5, a6, t, a7, a8, a9, T, ba, U, V, bb, D, E, F, bc, bd int32
	var be, bf, bg, bh, h, bi, bj, bk int32
	var W int64
	i = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	j = l0
	e = l1
	G = i
	H = i
	I = i
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	k = i
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	c = G
	n = H
	u = I
i:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(k == J) != 0 {
		goto j
	}
	v = n
k:
	at = m.G1
	if at != 0 {
		goto l
	}
	o = base.B2i32(v == 0)
m:
	au = m.G1
	if au == 0 {
		goto n
	}
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	w = e
q:
	ay = m.G1
	if ay == 0 {
		V = w
		goto r
	}
	p = w
s:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	U = p
u:
	V = U
r:
	bb = m.G1
	if bb == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = ac
	e = ag
	G = ad
	H = ae
	I = af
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
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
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
	l = ap - 32
	m.G0 = l
	c = l
	n = l + 24
	u = l + 16
	goto i
j:
	K = 0
	m.StepsLeft = b - 1
	ar = Fn529(m, j, e, n, u, K)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		D = e
		E = n
		F = K
		goto a
	}
	v = ar
	goto k
l:
	o = v
	goto m
n:
	if o != 0 {
		p = e
		goto s
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	ax = m.G1
	if ax == L {
		D = e
		E = o
		F = L
		goto a
	}
	w = aw
	goto q
t:
	N = 0
	aA = m.G1
	if aA == 2 {
		goto w
	}
	x = j
	y = p
	z = 37
	O = N
x:
	aJ = m.G1
	if aJ == 2 {
		goto y
	}
	A = N
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
	r = x
	s = y
	d = O
B:
	aS = m.G1
	P = 0
	if base.B2i32(aS == P)|base.B2i32(A == P) != 0 {
		goto C
	}
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	B = r
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
	Q = s
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = m.G1
	if ba == 1 {
		D = p
		E = o
		F = 2
		goto a
	}
	U = T
	goto u
w:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	x = aF
	y = aG
	z = aH
	O = aI
	goto x
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = S
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 16
	T = 0
	goto b
y:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	A = aP
	goto z
A:
	aR = m.G0
	f = aR - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	r = f + 12
	s = f + 8
	d = f
	goto B
C:
	m.StepsLeft = b - 1
	Fn5883(m, r, s)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		R = r
		S = 0
		goto c
	}
	goto D
E:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = aW
	goto F
G:
	C = 1
	m.StepsLeft = b - 1
	aY = Fn8625(m, B, z, C, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == C {
		R = B
		S = C
		goto c
	}
	Q = aY
	goto H
I:
	m.G0 = d + 16
	T = Q
	goto b
v:
	m.G0 = c + 32
	m.StepsLeft = b
	return V
}
func Fn551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, O, q, P, g, r, Q, s, R, t, j, u, v, S int64
	var w, x, k int64
	var y, z, d, l, A, B, c, C, D, E, F, G, H, I, h, J int32
	var K, T, U, n, e, V, L, N, i int32
	o = 0
	y = l0 + 20
	z = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= z {
		goto a
	}
	l = d
b:
	A = l & 3
	f = base.I64_extend_i32_s(l1)
	if 4 <= d {
		goto c
	}
	I = y
	u = o
d:
	h = I
	J = A
	v = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	w = S*f + v
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(w)
	x = int64(uint64(w) >> 32)
	K = J - 1
	if K != 0 {
		h = h + 4
		J = K
		v = x
		goto e
	}
	k = x
f:
	if k == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < T {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = U + 1
	m.StepsLeft = b - 1
	e = Fn9848(m, int32(int64(int32(4)<<(uint(n)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(1) << (uint(n) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = V<<2 + 8
	if L != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn9849(m, l0)
	a = m.M
	b = m.StepsLeft
	i = e
l:
	*(*uint32)(unsafe.Add(a, uint32(i+d<<2+20))) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d + 1
	m.StepsLeft = b
	return i
a:
	l = z
	goto b
c:
	B = l & 2147483644
	c = y
	p = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	q = O*f + p
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(q)
	C = 4
	D = c + C
	P = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	g = 32
	r = P*f + int64(uint64(q)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(r)
	E = c + 8
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	s = Q*f + int64(uint64(r)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(s)
	F = c + 12
	R = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	t = R*f + int64(uint64(s)>>(uint(g)%64))
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(t)
	j = int64(uint64(t) >> (uint(g) % 64))
	G = c + 16
	H = B - C
	if H != 0 {
		B = H
		c = G
		p = j
		goto m
	}
	if A == 0 {
		k = j
		goto f
	}
	I = G
	u = j
	goto d
g:
	m.StepsLeft = b
	return l0
h:
	i = l0
	goto l
i:
	m.StepsLeft = b - 1
	Fn9849(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	N = 12
	base.MemoryCopy(m, e+N, l0+N, L)
	goto k
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, z, A, B, C, d, D, E, F, G, H, e, k, l, h, f int32
	var I, J, K, L, N, O, P, n, Q, R, i, q, o, S, r, T int32
	var U, p, V, W, j, X, Y, s, Z, b, aa, t, ab, ac, u, v int32
	var w, ad, ae, af, ag, ah, ai, g, aj, ak, al int32
	var x, am, an int64
	y = m.G1
	if y == 2 {
		goto b
	}
	e = l0
	k = l1
	l = l2
	h = l3
	f = l4
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	n = 0
e:
	Q = m.G1
	R = m.G1
	if R != 0 {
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
	S = m.G1
	if base.B2i32(S == o)|base.B2i32(n == o) != 0 {
		goto j
	}
	r = o
k:
	if r != 0 {
		goto l
	}
	p = h
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	j = i
o:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	b = j
q:
	aa = m.G1
	if aa == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 20
	C = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = D
	k = E
	l = F
	h = G
	f = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = w
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
	m.StepsLeft = c
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = P
	goto e
f:
	i = l
	goto g
h:
	q = Q
	goto i
j:
	r = q
	goto k
l:
	m.StepsLeft = c - 1
	T = Fn7929(m, h)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = i
		v = h
		w = 0
		goto a
	}
	p = T
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(e)+204))
	j = W
	goto o
p:
	m.StepsLeft = c - 1
	Y = Fn5868(m, j, 103, 36)
	a = m.M
	c = m.StepsLeft
	s = 1
	Z = m.G1
	if Z == s {
		u = j
		v = p
		w = s
		goto a
	}
	b = Y
	goto q
r:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = x
	*(*int64)(unsafe.Add(a, uint32(b+12))) = x
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	am = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	t = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = t + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab&32767 | ac<<15
	m.StepsLeft = c
	return b
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, v, w, x, y, z, c, A, B, C, D, E, F, G, f, j int32
	var k, h, l, g, o, H, I, J, K, L, N, O, p, P, Q, i int32
	var R, q, S, T, b, U, r, s, t, V, W, X, Y, Z, aa, ab int32
	var ac, d, ad, ae, af int32
	var u, ag, ah int64
	n = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	f = l0
	j = l1
	k = l2
	h = l3
	l = l4
	g = l5
	o = n
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	p = n
d:
	P = m.G1
	if P == 0 {
		goto e
	}
	i = o
f:
	R = m.G1
	q = 0
	if base.B2i32(R == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	b = i
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 28
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = A
	j = B
	k = C
	h = D
	l = E
	g = F
	o = G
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 28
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
	p = O
	goto d
e:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+204))
	i = Q
	goto f
g:
	m.StepsLeft = e - 1
	S = Fn5868(m, i, 105, 40)
	a = m.M
	e = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto j
	}
	b = S
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26880
	ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V&32767 | W<<15
	m.StepsLeft = e
	return b
k:
	r = h
	goto l
m:
	s = r
	goto n
}
func Fn868(m *base.Module, l0 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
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
	bM = *(*int32)(unsafe.Add(a, uint32(j)+28))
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
	bV = *(*int32)(unsafe.Add(a, uint32(j)+32))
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
	bu = *(*int32)(unsafe.Add(a, uint32(j)+28))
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
	bD = *(*int32)(unsafe.Add(a, uint32(j)+32))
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
	bk = *(*int32)(unsafe.Add(a, uint32(ap)+24))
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
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+32))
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
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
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
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cq) <= uint32(u) {
		an = E
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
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
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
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
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cg) <= uint32(t) {
		ah = B
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cR = Fn868(m, cQ)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		goto bh
	}
	goto H
aW:
	br = 1
	cM = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cN = Fn868(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		c = br
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cP = Fn868(m, cO)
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
	cI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	m.StepsLeft = b - 1
	cJ = Fn868(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		c = bq
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cL = Fn868(m, cK)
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
	cG = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	m.StepsLeft = b - 1
	cH = Fn868(m, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto H
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aw)+32))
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
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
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
	au = Fn7930(m, I)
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
	H = *(*int32)(unsafe.Add(a, uint32(k)+24))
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
	as = Fn7930(m, H)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c8 = Fn868(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 == 0 {
		goto bk
	}
	goto J
aF:
	bB = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c4 = Fn868(m, c3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		d = bB
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c6 = Fn868(m, c5)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	m.StepsLeft = b - 1
	c0 = Fn868(m, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		d = bA
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c2 = Fn868(m, c1)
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
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	m.StepsLeft = b - 1
	cY = Fn868(m, cX)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+32))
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
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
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
	aC = Fn7930(m, L)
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
	K = *(*int32)(unsafe.Add(a, uint32(l)+24))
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
	aA = Fn7930(m, K)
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
	do = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dp = Fn868(m, do)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto bn
	}
	goto L
aN:
	bK = 1
	dk = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dl = Fn868(m, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		e = bK
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dn = Fn868(m, dm)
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
	dg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	dh = Fn868(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		e = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dj = Fn868(m, di)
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
	de = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	m.StepsLeft = b - 1
	df = Fn868(m, de)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL)+32))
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
	P = *(*int32)(unsafe.Add(a, uint32(n)+24))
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
	aJ = Fn7930(m, P)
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
	O = *(*int32)(unsafe.Add(a, uint32(n)+24))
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
	aH = Fn7930(m, O)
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
	dF = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dG = Fn868(m, dF)
	a = m.M
	b = m.StepsLeft
	if dG == 0 {
		goto bq
	}
	goto N
ap:
	bT = 1
	dB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dC = Fn868(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		f = bT
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dE = Fn868(m, dD)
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
	dx = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	dy = Fn868(m, dx)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		f = bS
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dA = Fn868(m, dz)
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
	dv = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	m.StepsLeft = b - 1
	dw = Fn868(m, dv)
	a = m.M
	b = m.StepsLeft
	if dw != 0 {
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aT)+32))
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
	S = *(*int32)(unsafe.Add(a, uint32(o)+24))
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
	aR = Fn7930(m, S)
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
	R = *(*int32)(unsafe.Add(a, uint32(o)+24))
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
	aP = Fn7930(m, R)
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
	dW = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dX = Fn868(m, dW)
	a = m.M
	b = m.StepsLeft
	if dX == 0 {
		goto bt
	}
	goto P
ax:
	b2 = 1
	dS = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dT = Fn868(m, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		g = b2
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dV = Fn868(m, dU)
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
	dO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	dP = Fn868(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		g = b1
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dR = Fn868(m, dQ)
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
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	m.StepsLeft = b - 1
	dN = Fn868(m, dM)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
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
	V = *(*int32)(unsafe.Add(a, uint32(p)+24))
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
	aY = Fn7930(m, V)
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
	U = *(*int32)(unsafe.Add(a, uint32(p)+24))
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
	aW = Fn7930(m, U)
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
	ed = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	ee = Fn868(m, ed)
	a = m.M
	b = m.StepsLeft
	if ee == 0 {
		goto bw
	}
	goto R
ah:
	cb = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	ea = Fn868(m, d9)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = cb
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	ec = Fn868(m, eb)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.StepsLeft = b - 1
	d6 = Fn868(m, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = ca
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	d8 = Fn868(m, d7)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	m.StepsLeft = b - 1
	d4 = Fn868(m, d3)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a7)+32))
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
	Y = *(*int32)(unsafe.Add(a, uint32(q)+24))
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
	a5 = Fn7930(m, Y)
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
	X = *(*int32)(unsafe.Add(a, uint32(q)+24))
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
	a3 = Fn7930(m, X)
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
func Fn924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, N, O, P, Q, c, R, S, T, U, V, d, k, e, x int32
	var y, W, X, Y, Z, aa, ab, ac, z, ad, A, l, n, o, p, B int32
	var ae, af, C, q, D, E, r, s, F, g, ag, t, G, ah, h, u int32
	var i, v, ai, H, aj, ak, I, al, J, K, w, am, an, ao, ap, aq int32
	var ar, as, f, at, au, av int32
	j = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	d = l0
	k = l1
	e = l2
	x = j
	y = j
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	z = j
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	r = k
	s = e
	F = x
	g = y
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	h = d
	u = r
	i = s
	v = F
i:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(z == H) != 0 {
		goto j
	}
	I = h
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	K = i
m:
	w = K
a:
	am = m.G1
	if am == 0 {
		goto n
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
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = R
	k = V
	e = S
	x = T
	y = U
	goto c
o:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	A = *(*int32)(unsafe.Add(a, uint32(d)+44))
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n = l + e
	if uint32(A) <= uint32(n-1) {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	E = 0
s:
	if E != 0 {
		goto t
	}
	r = base.B2i32(uint32(A) <= uint32(n))
	s = 1
	F = l
	g = n
	goto g
p:
	m.StepsLeft = b
	return 0
q:
	o = l
	p = k
	B = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = ae - af
	if C != 0 {
		E = C
		goto s
	}
	q = 1
	D = B - q
	if D != 0 {
		o = o + q
		p = p + q
		B = D
		goto u
	}
	goto r
t:
	m.StepsLeft = b
	return 0
h:
	if r != 0 {
		w = s
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 33 {
		goto v
	}
	if t == 63 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+48))
	h = G
	u = t
	i = 0
	v = ah
	goto i
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	aj = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, u, 13, h)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto o
	}
	I = aj
	goto k
l:
	if I != 0 {
		w = i
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	K = base.B2i32(J&255 != 95) & base.B2i32(0 <= J)
	goto m
n:
	m.StepsLeft = b
	return w
}
func Fn957(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, W, X, Y, Z, aa, q, ab, ac, ad, c, e, C, ae, af, ag int32
	var ah, ai, aj, ak, k, al, d, am, an, D, E, F, f, g, ao, r int32
	var G, ap, H, aq, ar, as, I, at, J, au, av, l, aw, K, ax, ay int32
	var az, aA, aB, L, aC, aD, n, N, aE, aF, aG, aH, aI, aJ, aK, O int32
	var aL, aM, P, h, aN, aO, s, Q, aP, t, R, u, aQ, S, aR, aS int32
	var v, aT, aU, aV, aW, aX, aY, aZ, T, a0, a1, a2, U, V, a3, w int32
	var a4, i, o, p, a5, a6, a7, x, y, z, A, a8, a9, ba, bb, bc int32
	var bd, B, be, bf, bg int32
	j = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	e = j
	C = j
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	k = j
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	F = j
	f = e
	g = d
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(k == H) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	l = c
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	w = l
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	i = w
	o = f
	p = g
a:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ab
	e = ad
	C = ac
	goto f
b:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = A
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 12
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto h
i:
	d = C
	goto j
k:
	if d != 0 {
		i = c
		o = e
		p = d
		goto a
	}
	if c&3 != 0 {
		i = c
		o = e
		p = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		i = c
		o = e
		p = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = D & -2
	F = E
	f = D
	g = E
	goto l
m:
	r = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 17313032 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if G != 0 {
		r = G
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, g, 17313032)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		x = c
		y = f
		z = g
		A = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	I = c + 20
	if f&1 != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at
C:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	av = *(*int32)(unsafe.Add(a, uint32(au+156)))
	l = av
	goto t
B:
	J = I
	goto C
u:
	K = 0
	ax = m.G1
	if ax == 2 {
		goto D
	}
	n = l
	N = K
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	O = K
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	h = N
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	u = n
K:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(O == S) != 0 {
		goto L
	}
M:
	aS = m.G1
	if aS == 0 {
		goto N
	}
	v = u
c:
	aT = m.G1
	if aT == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = 1
	a3 = m.G1
	if a3 == V {
		x = l
		y = f
		z = g
		A = V
		goto b
	}
	w = U
	goto v
D:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = aC
	N = aD
	goto E
P:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto d
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto G
H:
	aM = m.G0
	P = aM - 16
	m.G0 = P
	h = P
	goto I
J:
	if n == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n+68)))
	s = aO & 16777215
	Q = base.B2i32(255 < uint32(s))
	if Q == 0 {
		goto R
	}
	R = Q
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	u = R
	goto K
Q:
	v = 2
	goto c
R:
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	t = Fn3087(m, aP, s)
	a = m.M
	b = m.StepsLeft
	if t != 2 {
		v = t
		goto c
	}
	R = t
	goto S
L:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, h)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto P
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = h + 16
	U = v
	goto d
w:
	m.StepsLeft = b
	return w
x:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16828354)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		x = i
		y = o
		z = p
		A = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1028(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aa, ab, ac, ad, ae, E, af, ag, c, F, ah, ai, aj, ak, al int32
	var am, an, g, ao, h, ap, x, i, aq, G, y, ar, H, as, at, l int32
	var au, av, aw, ax, ay, n, az, aA, aB, aC, d, e, j, I, aD, aE int32
	var aF, aG, aH, aI, aJ, z, aK, f, aL, aM, J, K, L, o, p, aN int32
	var A, N, aO, O, aP, aQ, aR, P, aS, Q, q, r, aT, aU, B, aV int32
	var R, aW, aX, S, T, U, V, aY, aZ, a0, a1, a2, a3, s, a4, a5 int32
	var a6, W, X, a7, t, a8, a9, k, ba, bb, bc, Y, bd, be, C, bf int32
	var bg, bh, u, v, w, bi, bj, bk, bl, bm, bn, Z, bo, bp, bq int32
	D = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	c = l0
	F = D
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	g = D
i:
	ao = m.G1
	if ao != 0 {
		goto j
	}
	h = base.B2i32(c == 0)
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	i = h
m:
	aq = m.G1
	if i != 0 {
		goto n
	}
	G = 1
o:
	y = 0
	ar = m.G1
	if base.B2i32(ar == y)|base.B2i32(g == y) != 0 {
		goto p
	}
	H = y
q:
	if H != 0 {
		goto r
	}
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	t = i
u:
	a8 = m.G1
	if a8 == 0 {
		goto v
	}
	k = t
b:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc == 0 {
		goto y
	}
	Y = k
z:
	bd = m.G1
	if bd == 0 {
		goto A
	}
	C = c
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = af
	F = ag
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = v
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	g = an
	goto i
j:
	h = F
	goto k
l:
	if h != 0 {
		k = h
		goto b
	}
	if c&3 != 0 {
		k = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&2048 != 0 {
		k = x
		goto b
	}
	i = base.B2i32(x&16415 != 16389)
	goto m
n:
	G = aq
	goto o
p:
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		u = c
		v = i
		w = 0
		goto a
	}
	goto s
t:
	l = 0
	au = m.G1
	if au == 2 {
		goto F
	}
	d = c
	e = 17317276
	j = l
	I = l
G:
	aD = m.G1
	if aD == 2 {
		goto H
	}
	z = l
I:
	aK = m.G1
	if aK != 0 {
		goto J
	}
	f = base.B2i32(d == 0)
K:
	aL = m.G1
	if aL == 0 {
		goto L
	}
	L = l
	o = j
	p = f
M:
	aN = m.G1
	if aN == 0 {
		goto N
	}
O:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(z == O) != 0 {
		goto P
	}
Q:
	aQ = m.G1
	if aQ == 0 {
		goto R
	}
S:
	aR = m.G1
	if aR == 0 {
		goto T
	}
	q = o
	r = p
c:
	aT = m.G1
	if aT == 0 {
		goto U
	}
	B = e
V:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(z == 1) != 0 {
		goto W
	}
X:
	aX = m.G1
	if aX == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	a7 = m.G1
	if a7 == X {
		u = c
		v = i
		w = X
		goto a
	}
	t = W
	goto u
F:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = az
	e = aA
	j = aC
	I = aB
	goto G
e:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = T
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	W = 0
	goto d
H:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto I
J:
	f = I
	goto K
L:
	if f != 0 {
		q = j
		r = f
		goto c
	}
	if d&3 != 0 {
		q = j
		r = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM&31 != 12 {
		q = j
		r = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	K = J & -2
	L = K
	o = J
	p = K
	goto M
N:
	A = L
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == A {
		goto S
	}
	N = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if N != 0 {
		A = N
		goto Z
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4019(m, p, e)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		S = e
		T = o
		U = p
		V = 0
		goto e
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	P = d + 20
	if o&1 != 0 {
		goto aa
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aS
ab:
	W = Q
	goto d
aa:
	Q = P
	goto ab
U:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aU
	goto V
W:
	m.StepsLeft = b - 1
	Fn4020(m, d, B)
	a = m.M
	b = m.StepsLeft
	R = 1
	aW = m.G1
	if aW == R {
		S = B
		T = q
		U = r
		V = R
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if t == 0 {
		Y = t
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 & -196609
	m.StepsLeft = b
	return 2
w:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		u = c
		v = k
		w = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	C = be
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		u = C
		v = Y
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1034(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ab, ac, ad, ae, af, u, ag, ah, ai, d, v, w, aj, ak, al int32
	var am, an, ao, ap, i, aq, H, j, ar, as, at, au, av, k, aw, ax int32
	var ay, az, c, e, h, I, aA, aB, aC, aD, aE, aF, aG, x, aH, f int32
	var aI, aJ, J, K, L, l, n, aK, y, N, aL, O, aM, aN, aO, P int32
	var aP, Q, o, p, aQ, aR, z, aS, R, aT, aU, S, T, U, V, aV int32
	var aW, aX, aY, aZ, a0, q, a1, a2, a3, W, a4, g, a5, r, a6, a7 int32
	var a8, X, a9, Y, ba, bb, Z, bc, s, bd, aa, be, bf, A, bg, bh int32
	var B, bi, bj, bk, C, D, E, F, bl, bm, bn, bo, bp, bq, G, br int32
	var bs, bt int32
	t = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = l0
	v = t
	w = t
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	i = t
i:
	aq = m.G1
	H = 0
	if base.B2i32(aq == H)|base.B2i32(i == H) != 0 {
		goto j
	}
	g = v
k:
	a5 = m.G1
	if a5 != 0 {
		goto l
	}
	r = base.B2i32(g == 0)
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	s = d
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	A = s
c:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	B = A
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
v:
	bk = m.G1
	if bk == 0 {
		goto w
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
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = ag
	v = ai
	w = ah
	goto g
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 12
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
	j = 0
	ar = m.G1
	if ar == 2 {
		goto x
	}
	c = d
	e = 17317276
	h = j
	I = j
y:
	aA = m.G1
	if aA == 2 {
		goto z
	}
	x = j
A:
	aH = m.G1
	if aH != 0 {
		goto B
	}
	f = base.B2i32(c == 0)
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
	L = j
	l = h
	n = f
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
G:
	aL = m.G1
	O = 0
	if base.B2i32(aL == O)|base.B2i32(x == O) != 0 {
		goto H
	}
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	o = l
	p = n
b:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	z = e
N:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(x == 1) != 0 {
		goto O
	}
P:
	aU = m.G1
	if aU == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a4 = m.G1
	if a4 == 1 {
		C = d
		D = v
		E = w
		F = 0
		goto a
	}
	g = W
	goto k
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c = aw
	e = ax
	h = az
	I = ay
	goto y
e:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = V
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	W = 0
	goto d
z:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = aG
	goto A
B:
	f = I
	goto C
D:
	if f != 0 {
		o = h
		p = f
		goto b
	}
	if c&3 != 0 {
		o = h
		p = f
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		o = h
		p = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	if e == y {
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
	Fn4019(m, n, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		S = e
		T = l
		U = n
		V = 0
		goto e
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	P = c + 20
	if l&1 != 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP
T:
	W = Q
	goto d
S:
	Q = P
	goto T
M:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aR
	goto N
O:
	m.StepsLeft = b - 1
	Fn4020(m, c, z)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		S = z
		T = o
		U = p
		V = R
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	r = w
	goto m
n:
	if r != 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[3]))
		s = bc
		goto o
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a7&1 == 0 {
		A = d
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+16)))
	a9 = base.B2i32(X&1 == 0)
	if X&1 == 0 {
		A = a9
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y != 2 {
		goto U
	}
V:
	Z = 6
W:
	m.StepsLeft = b
	return Z
U:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb < ba {
		Z = 0
		goto W
	}
	goto V
p:
	m.StepsLeft = b - 1
	Fn3993(m, s, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	be = m.G1
	if be == aa {
		C = s
		D = g
		E = r
		F = aa
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	B = bh
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, B, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		C = B
		D = g
		E = r
		F = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ag, ah, ai, aj, ak, al, am, p, an, ao, ap, aq, ar, as, at int32
	var q, au, C, av, aw, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG int32
	var aH, aI, r, aJ, D, h, aK, aL, aM, aN, aO, i, aP, aQ, aR, aS int32
	var c, d, f, E, aT, aU, aV, aW, aX, aY, aZ, s, a0, e, a1, a2 int32
	var F, G, H, j, k, a3, t, I, a4, J, a5, a6, a7, K, a8, L int32
	var l, n, a9, ba, u, bb, N, bc, bd, O, P, Q, R, be, bf, bg int32
	var bh, bi, bj, o, bk, bl, bm, S, bn, v, bo, bp, w, bq, T, br int32
	var bs, U, V, bt, bu, bv, bw, bx, W, by, bz, bA, bB, bC, bD, bE int32
	var x, bF, bG, bH, bI, bJ, X, bK, bL, Y, Z, bM, bN, bO, bP, bQ int32
	var bR, bS, aa, bT, bU, y, bV, bW, bX, z, A, bY, ab, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ac, b7, b8, b9, ad, ca, cb, ae, cc, cd, ce int32
	var cf, cg, af, ch, ci, cj, ck, cl int32
	B = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	p = l2
h:
	an = m.G1
	if an == 2 {
		goto i
	}
	q = B
j:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(q == C) != 0 {
		goto k
	}
l:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	cb = m.G1
	if cb == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto h
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ae
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + af
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = p
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + af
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
	q = at
	goto j
k:
	av = m.G1
	if av == 2 {
		goto p
	}
	g = p
q:
	aC = m.G1
	if aC == 2 {
		goto r
	}
	r = B
s:
	aJ = m.G1
	D = 0
	if base.B2i32(aJ == D)|base.B2i32(r == D) != 0 {
		goto t
	}
	v = g
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	w = v
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 1) != 0 {
		goto x
	}
y:
	bs = m.G1
	if bs == 0 {
		goto z
	}
c:
	bD = m.G1
	if bD == 1 {
		ae = 0
		goto b
	}
	goto l
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto q
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = V
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + W
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = U
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + W
	goto c
r:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	goto s
t:
	h = 0
	aK = m.G1
	if aK == 2 {
		goto A
	}
	c = g
	d = 17317276
	f = h
	E = h
B:
	aT = m.G1
	if aT == 2 {
		goto C
	}
	s = h
D:
	a0 = m.G1
	if a0 != 0 {
		goto E
	}
	e = base.B2i32(c == 0)
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	H = h
	j = f
	k = e
H:
	a3 = m.G1
	if a3 == 0 {
		goto I
	}
J:
	a4 = m.G1
	J = 0
	if base.B2i32(a4 == J)|base.B2i32(s == J) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	l = j
	n = k
a:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	u = d
Q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = m.G1
	if bn == 1 {
		U = g
		V = 0
		goto d
	}
	v = S
	goto u
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aP
	d = aQ
	f = aS
	E = aR
	goto B
f:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = R
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	S = 0
	goto e
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto D
E:
	e = E
	goto F
G:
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
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2&31 != 12 {
		l = f
		n = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = F & -2
	H = G
	j = F
	k = G
	goto H
I:
	t = H
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if I != 0 {
		t = I
		goto U
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4019(m, k, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		O = d
		P = j
		Q = k
		R = 0
		goto f
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	K = c + 20
	if j&1 != 0 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a8
W:
	S = L
	goto e
V:
	L = K
	goto W
P:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	u = ba
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4020(m, c, u)
	a = m.M
	b = m.StepsLeft
	N = 1
	bc = m.G1
	if bc == N {
		O = u
		P = l
		Q = n
		R = N
		goto f
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if v != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[3]))
	w = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	T = 1
	br = m.G1
	if br == T {
		U = w
		V = T
		goto d
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = 0
	bF = m.G1
	if bF == 2 {
		goto X
	}
	Y = x
	Z = x
Y:
	bM = m.G1
	if bM == 2 {
		goto Z
	}
	aa = x
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	z = Y
	A = Z
ac:
	bY = m.G1
	ab = 0
	if base.B2i32(bY == ab)|base.B2i32(aa == ab) != 0 {
		goto ad
	}
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
ag:
	ad = 1
	ca = m.G1
	if ca == ad {
		ae = ad
		goto b
	}
	goto n
X:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	bL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = bL
	Z = bK
	goto Y
ah:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = z
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto ag
Z:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aa = bS
	goto aa
ab:
	bU = m.G0
	y = bU - 16
	m.G0 = y
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	bW = Fn4151(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bX = Fn7930(m, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = bX
	z = bV
	A = y
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16876861, A)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto ah
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ap, aq, ar, as, at, d, au, av, aw, ax, ay, h, t, u, v int32
	var I, az, aA, aB, aC, aD, aE, aF, w, aG, i, aH, J, K, j, e int32
	var L, k, aI, aJ, l, aK, N, aL, aM, x, aN, O, P, y, n, Q int32
	var o, z, A, B, aO, R, C, S, T, U, aP, V, p, W, X, Y int32
	var aQ, D, aR, aS, aT, aU, aV, E, aW, aX, aY, f, Z, aa, aZ, a0 int32
	var a1, a2, a3, a4, a5, ab, a6, ac, a7, q, r, a8, ad, F, a9, ba int32
	var c, bb, G, ae, bc, af, ag, bd, be, bf, bg, bh, bi, H, bj, bk int32
	var bl, ah, ai, bm, aj, bn, ak, al, am, an, ao, bo, bp, bq, br, bs int32
	var bt, g, bu, bv, bw int32
	s = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	t = l1
	u = l2
	v = s
	I = s
d:
	az = m.G1
	if az == 2 {
		goto e
	}
	w = s
f:
	aG = m.G1
	if aG != 0 {
		goto g
	}
	i = base.B2i32(0 < h)
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	J = h
	K = i
j:
	j = J
	e = t
	L = v
	k = K
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = m.G1
	if aI == 0 {
		goto l
	}
	l = L
m:
	aK = m.G1
	N = 0
	if base.B2i32(aK == N)|base.B2i32(w == N) != 0 {
		goto n
	}
	x = l
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	o = j
	z = e
	A = x
	B = k
q:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)&base.B2i32(o+1073741824 < R) != 0 {
		p = o
		W = z
		X = A
		Y = B
		goto r
	}
	C = o
	S = z
	T = A
	U = B
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	p = C
	W = S
	X = T
	Y = U
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	aj = p
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = au
	t = ay
	u = av
	v = ax
	I = aw
	goto d
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ao
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	w = aF
	goto f
g:
	i = I
	goto h
i:
	if i != 0 {
		J = 0
		K = h + 1
		goto j
	}
	C = 0
	S = t
	T = v
	U = i
	goto s
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = aJ
	goto m
n:
	m.StepsLeft = b - 1
	aL = Fn1079(m, u, l)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		ak = j
		al = e
		am = l
		an = k
		ao = 0
		goto a
	}
	x = aL
	goto o
p:
	O = j + x
	P = e + 4
	y = 1
	n = k - y
	Q = base.B2i32(uint32(y) < uint32(n))
	if uint32(y) < uint32(n) {
		j = O
		e = P
		L = Q
		k = n
		goto k
	}
	o = O
	z = P
	A = Q
	B = n
	goto q
t:
	V = 1
	m.StepsLeft = b
	return C<<(uint(V)%32) | V
u:
	D = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	f = p
	Z = D
	aa = D
y:
	aZ = m.G1
	if aZ == 2 {
		goto z
	}
	ab = D
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	q = Z
	r = aa
C:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(ab == ad) != 0 {
		goto D
	}
	c = q
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ai = 1
	bm = m.G1
	if bm == ai {
		ak = p
		al = W
		am = X
		an = Y
		ao = ai
		goto a
	}
	aj = ah
	goto v
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = aW
	Z = aX
	aa = aY
	goto y
G:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	ah = 0
	goto b
z:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ab = a5
	goto A
B:
	ac = f >> 31
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	q = a7
	r = ac ^ f - ac
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	a9 = Fn3252(m, q, F, F)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == F {
		goto G
	}
	c = a9
	goto E
F:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&16384 != 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = r
	af = G
	ag = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	if f < 0 {
		goto J
	}
K:
	ah = c
	goto b
H:
	ae = G&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	af = ae
	ag = r
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = af & -8193
	goto K
w:
	m.StepsLeft = b
	return aj
}
func Fn1129(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, l, G, H, n, aR int32
	var aS, aT, aU, aV, aW, aX, o, aY, Z, p, aZ, a0, a1, a2, a3, q int32
	var a4, a5, a6, a7, c, e, g, aa, a8, a9, ba, bb, bc, bd, be, I int32
	var bf, f, bg, bh, ab, ac, ad, r, s, bi, J, ae, bj, af, bk, bl int32
	var bm, ag, bn, ah, t, u, bo, bp, K, bq, ai, br, bs, aj, ak, al int32
	var am, bt, bu, bv, bw, bx, by, v, bz, bA, bB, an, bC, h, bD, ao int32
	var w, x, bE, ap, aq, y, z, A, B, bF, L, ar, C, bG, N, bH int32
	var bI, bJ, bK, bL, O, bM, bN, bO, i, as, at, bP, bQ, bR, bS, bT int32
	var bU, bV, au, bW, av, bX, D, E, bY, aw, P, bZ, b0, d, b1, Q int32
	var ax, b2, ay, az, b3, b4, b5, b6, b7, b8, R, b9, ca, cb, aA, aB int32
	var cc, aC, aD, S, cd, aE, aF, aG, aH, ce, cf, T, cg, ch, ci, U int32
	var V, W, X, Y, cj, ck, cl, cm, cn, co, F, cp, cq, cr int32
	j = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	l = l0
	G = j
	H = j
	n = j
g:
	aR = m.G1
	if aR == 2 {
		goto h
	}
	o = j
i:
	aY = m.G1
	Z = 0
	if base.B2i32(aY == Z)|base.B2i32(o == Z) != 0 {
		goto j
	}
	h = l
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	w = G
	x = H
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	y = h
	z = w
	A = x
	B = n
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	C = y
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	aC = z
s:
	aD = C
	S = aC
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	aE = aD
	aF = S
	aG = A
	aH = B
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	T = aE
x:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 16
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aN
	G = aQ
	H = aO
	n = aP
	goto g
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = Y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	o = aX
	goto i
j:
	p = 0
	aZ = m.G1
	if aZ == 2 {
		goto B
	}
	c = l
	e = 17317340
	g = p
	aa = p
C:
	a8 = m.G1
	if a8 == 2 {
		goto D
	}
	I = p
E:
	bf = m.G1
	if bf != 0 {
		goto F
	}
	f = base.B2i32(c == 0)
G:
	bg = m.G1
	if bg == 0 {
		goto H
	}
	ad = p
	r = g
	s = f
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
K:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(I == af) != 0 {
		goto L
	}
M:
	bl = m.G1
	if bl == 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto P
	}
	t = r
	u = s
b:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
	K = e
R:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(I == 1) != 0 {
		goto S
	}
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		U = l
		V = G
		W = H
		X = n
		Y = 0
		goto a
	}
	h = an
	goto k
B:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = a4
	e = a5
	g = a7
	aa = a6
	goto C
d:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = am
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	an = 0
	goto c
D:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	I = be
	goto E
F:
	f = aa
	goto G
H:
	if f != 0 {
		t = g
		u = f
		goto b
	}
	if c&3 != 0 {
		t = g
		u = f
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		t = g
		u = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	ad = ac
	r = ab
	s = ac
	goto I
J:
	J = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == J {
		goto O
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ae != 0 {
		J = ae
		goto V
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn4019(m, s, e)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = e
		ak = r
		al = s
		am = 0
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ag = c + 20
	if r&1 != 0 {
		goto W
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bn
X:
	an = ah
	goto c
W:
	ah = ag
	goto X
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	K = bp
	goto R
S:
	m.StepsLeft = b - 1
	Fn4020(m, c, K)
	a = m.M
	b = m.StepsLeft
	ai = 1
	br = m.G1
	if br == ai {
		aj = K
		ak = t
		al = u
		am = ai
		goto d
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = base.B2i32(ao == 2)
	x = ao
	goto m
n:
	if w != 0 {
		aE = h
		aF = w
		aG = x
		aH = n
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ap
	z = 1
	A = aq
	B = base.B2i32(aq <= ap)
	goto o
p:
	if B != 0 {
		aD = y
		S = z
		goto t
	}
	L = A - y
	if !(0 <= L+1073741824) {
		C = L
		goto q
	}
	ar = 1
	m.StepsLeft = b
	return L<<(uint(ar)%32) | ar
r:
	N = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	i = C
	as = N
	at = N
Z:
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	au = N
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	D = as
	E = at
ad:
	bY = m.G1
	aw = 0
	if base.B2i32(bY == aw)|base.B2i32(au == aw) != 0 {
		goto ae
	}
	d = D
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = 1
	cc = m.G1
	if cc == aB {
		U = C
		V = z
		W = A
		X = B
		Y = aB
		goto a
	}
	aC = aA
	goto s
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	i = bM
	as = bN
	at = bO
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
	R = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = E
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aA = 0
	goto e
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	au = bV
	goto ab
ac:
	av = i >> 31
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	D = bX
	E = av ^ i - av
	goto ad
ae:
	P = 1
	m.StepsLeft = b - 1
	bZ = Fn3252(m, D, P, P)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == P {
		goto ah
	}
	d = bZ
	goto af
ag:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&16384 != 0 {
		goto ai
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = E
	ay = Q
	az = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = az
	if i < 0 {
		goto ak
	}
al:
	aA = d
	goto e
ai:
	ax = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = ax
	az = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = ay & -8193
	goto al
u:
	m.StepsLeft = b
	return S
w:
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	T = cf
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		U = T
		V = aF
		W = aG
		X = aH
		Y = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, U, V, W, X, Y, r, Z, aa, ab, c, g, B, ac, ad, ae int32
	var af, ag, ah, ai, l, aj, d, ak, al, C, D, E, h, i, am, s int32
	var F, an, G, ao, ap, aq, H, ar, I, as, n, at, J, au, av, aw int32
	var ax, ay, K, az, aA, e, L, aB, aC, aD, aE, aF, aG, aH, N, aI int32
	var O, aJ, o, aK, P, t, aL, aM, f, aN, Q, aO, R, aP, aQ, aR int32
	var aS, aT, aU, S, aV, aW, aX, u, T, aY, v, aZ, j, p, q, a0 int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, A, a9, ba, bb int32
	k = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	c = l0
	g = k
	B = k
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	l = k
g:
	aj = m.G1
	if aj != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	E = k
	h = g
	i = d
k:
	am = m.G1
	if am == 0 {
		goto l
	}
m:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(l == G) != 0 {
		goto n
	}
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	n = c
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	v = n
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	j = v
	p = h
	q = i
a:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 2) != 0 {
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
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = Z
	g = ab
	B = aa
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
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	l = ai
	goto g
h:
	d = B
	goto i
j:
	if d != 0 {
		j = c
		p = g
		q = d
		goto a
	}
	if c&3 != 0 {
		j = c
		p = g
		q = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&31 != 12 {
		j = c
		p = g
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C & -2
	E = D
	h = C
	i = D
	goto k
l:
	s = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 17924504 {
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
	Fn4019(m, i, 17924504)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		w = c
		x = h
		y = i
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
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ar
B:
	as = *(*int32)(unsafe.Add(a, uint32(I)+36))
	n = as
	goto s
A:
	I = H
	goto B
t:
	J = 0
	au = m.G1
	if au == 2 {
		goto C
	}
	e = n
	L = J
D:
	aB = m.G1
	if aB == 2 {
		goto E
	}
	N = J
F:
	aI = m.G1
	if aI == 0 {
		goto G
	}
	o = L
H:
	aK = m.G1
	P = 0
	if base.B2i32(aK == P)|base.B2i32(N == P) != 0 {
		goto I
	}
	f = o
J:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = 1
	aY = m.G1
	if aY == T {
		w = n
		x = h
		y = i
		z = T
		goto b
	}
	v = u
	goto u
C:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e = az
	L = aA
	goto D
L:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	u = 0
	goto c
E:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	N = aH
	goto F
G:
	if !(uint32(e) <= 1073741823) {
		aJ = *(*int32)(unsafe.Add(a, _consts[5]))
		o = aJ
		goto H
	}
	O = 1
	u = e<<(uint(O)%32) | O
	goto c
I:
	t = 1
	m.StepsLeft = b - 1
	aL = Fn3252(m, o, t, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == t {
		goto L
	}
	f = aL
	goto J
K:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q&16384 != 0 {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = e
	R = 1
N:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = R
	u = f
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q&-16744449 | 32768
	R = e
	goto N
v:
	m.StepsLeft = b
	return v
w:
	m.StepsLeft = b - 1
	Fn4020(m, j, 16848381)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		w = j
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
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, d, I, J, K, L, N, r, e, g, h int32
	var l, O, P, Q, R, S, T, U, n, V, W, s, c, X, Y, i int32
	var j, Z, t, aa, ab, o, ac, ad, u, k, v, w, ae, af, p, ag int32
	var ah, x, ai, y, aj, ak, z, A, B, C, al, am, an, ao, ap, aq int32
	var f, ar, as, at int32
	var au int64
	q = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	r = l0
	e = l1
	g = l2
	h = l3
	l = q
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	n = q
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	c = r
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	i = g
	j = l
j:
	Z = m.G1
	t = 0
	if base.B2i32(Z == t)|base.B2i32(n == t) != 0 {
		goto k
	}
	o = e
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	k = o
	v = i
	w = j
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	p = v
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	y = k
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
a:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = I
	e = N
	g = J
	h = K
	l = L
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 20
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
	n = U
	goto f
g:
	W = m.G0
	s = W - 144
	m.G0 = s
	c = s
	goto h
i:
	if g != 0 {
		k = e
		v = g
		w = l
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	i = 0
	j = Y
	goto j
k:
	m.StepsLeft = b - 1
	aa = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		z = e
		A = i
		B = j
		C = 0
		goto b
	}
	o = aa
	goto l
m:
	if o != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int64)(unsafe.Add(a, uint32(c)+48))
	u = base.B2i32(ad&61440 != 32768) | base.B2i32(0 < au)
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	goto a
u:
	u = i
	goto v
o:
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	p = af
	goto p
q:
	m.StepsLeft = b - 1
	ah = m.T0[p].(func(*base.Module, int32, int32) int32)(m, k, 6)
	a = m.M
	b = m.StepsLeft
	x = 1
	ai = m.G1
	if ai == x {
		z = k
		A = p
		B = w
		C = x
		goto b
	}
	y = ah
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = base.B2i32(y == 0)
	goto a
t:
	m.G0 = c + 144
	m.StepsLeft = b
	return 0
}
func Fn1763(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, L, N, O, P, Q, l, R, S, T, c, y, z, U, V, W int32
	var X, Y, Z, aa, g, ab, ac, ad, h, e, ae, A, B, C, D, n int32
	var o, af, E, ag, ah, p, ai, f, q, d, aj, ak, i, al, am, F int32
	var an, j, G, H, ao, ap, I, aq, r, ar, s, as, at, au, J, K int32
	var av, t, u, v, w, aw, ax, ay, az, aA, aB, x, aC, aD, aE int32
	k = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	c = l0
	y = k
	z = k
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	g = k
f:
	ab = m.G1
	if ab == 0 {
		goto g
	}
	h = y
	e = z
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	n = h
	o = e
j:
	af = m.G1
	E = 0
	if base.B2i32(af == E)|base.B2i32(g == E) != 0 {
		goto k
	}
	p = c
l:
	ai = m.G1
	if ai == 0 {
		goto m
	}
	f = p
	q = n
	d = o
b:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	i = q
o:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto p
	}
	if i != 0 {
		K = i
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+156))
	an = *(*int32)(unsafe.Add(a, uint32(d)+168))
	j = F
	G = base.B2i32(uint32(F) <= uint32(an))
r:
	if G != 0 {
		goto s
	}
	H = 1
t:
	if H != 0 {
		goto u
	}
	s = f
v:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	J = j
x:
	K = J
q:
	av = m.G1
	if av == 0 {
		goto y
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
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = R
	y = T
	z = S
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
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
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
	g = aa
	goto f
g:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	h = base.B2i32(ad&4 == 0)
	e = ac
	goto h
i:
	if h != 0 {
		f = c
		q = h
		d = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = base.B2i32(uint32(A) < uint32(B))
	if uint32(A) < uint32(B) {
		f = c
		q = C
		d = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if D != 0 {
		n = C
		o = D
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	ag = Fn1753(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		t = c
		u = n
		v = o
		w = 0
		goto a
	}
	p = ag
	goto l
m:
	m.StepsLeft = b
	return p
n:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = ak
	goto o
p:
	j = i
	G = d
	goto r
s:
	H = al
	goto t
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	r = f
A:
	ar = m.G1
	if ar == 0 {
		goto B
	}
	s = r
	goto v
z:
	m.StepsLeft = b - 1
	ap = Fn1754(m, f)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		t = f
		u = j
		v = d
		w = I
		goto a
	}
	r = ap
	goto A
B:
	m.StepsLeft = b
	return r
w:
	m.StepsLeft = b - 1
	at = Fn1755(m, s)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		t = s
		u = j
		v = d
		w = 2
		goto a
	}
	J = at
	goto x
y:
	m.StepsLeft = b
	return K
}
func Fn1960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, C, D, E, F, f, G, H, I, J, n, e, r, s, K int32
	var L, N, O, P, Q, R, t, S, T, u, U, c, d, g, V, o int32
	var W, h, X, v, Y, Z, p, aa, i, w, ab, x, ac, y, z, ad int32
	var ae, af, ag, ah, ai, aj, j, ak, al, am int32
	var an, A, q, ao, k int64
	l = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	n = l0
	e = l2
	r = l
	s = l
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = l
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	c = n
	d = r
	g = s
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	h = g
i:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(t == v) != 0 {
		goto j
	}
	p = c
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	i = p
	w = h
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
o:
	x = w
p:
	ac = m.G1
	if ac != 0 {
		goto q
	}
	y = 0
r:
	z = y
s:
	ad = m.G1
	if ad == 0 {
		goto t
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
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = G
	e = H
	r = J
	s = I
	goto c
u:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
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
	t = R
	goto e
f:
	T = m.G0
	u = T - 16
	m.G0 = u
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = U
	d = u
	g = base.B2i32(l1 == 36)
	goto g
h:
	if g != 0 {
		i = c
		w = g
		goto m
	}
	o = 12
	if l1 != o {
		z = o
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	h = o
	goto i
j:
	m.StepsLeft = b - 1
	Y = Fn1689(m, 16968406, d)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto u
	}
	p = Y
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	x = h
	goto p
n:
	A = *(*int64)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	if A <= q {
		goto v
	}
	if 0 <= q {
		k = A
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(i)+16))
	k = ao
a:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	goto o
v:
	k = q
	goto a
q:
	y = x
	goto r
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
}
func Fn1971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, A, B, C, D, E, b, F, G, H, I, J, K, L, N, h int32
	var g, k, s, t, i, u, v, O, P, Q, R, S, T, U, w, V int32
	var W, l, x, X, n, o, p, j, Y, y, Z, aa, q, ab, r, d int32
	var ac, ad, z, ae, af, ag, ah, ai, aj, c, ak, al, am int32
	f = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	h = l0
	g = l1
	k = l2
	s = f
	t = f
	i = f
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
	n = s
	o = t
	p = u
	j = v
f:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(w == y) != 0 {
		goto g
	}
	q = i
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 32
	E = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = F
	g = G
	k = H
	s = N
	t = J
	i = I
	u = K
	v = L
	goto b
j:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 32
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
	W = m.G0
	l = W - 16
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(x)+220))
	n = X
	o = x
	p = l + 12
	j = l
	goto f
g:
	m.StepsLeft = e - 1
	Z = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, g, p, i)
	a = m.M
	e = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto j
	}
	q = Z
	goto h
i:
	if q == 0 {
		goto k
	}
l:
	m.G0 = j + 16
	m.StepsLeft = e
	return q
k:
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != ac {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	if g == 1 {
		goto o
	}
	z = 0
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(z)
	goto n
o:
	z = 100
	goto p
}
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, b, v, w int32
	var n, o, p, q, r, s, t, u, x, c int64
	d = l1 + 4
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	n = base.I64_extend_i32_u(e) & 255
	if 0 <= e {
		c = n
		b = d
	} else {
		f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		o = base.I64_extend_i32_u(f)&255 ^ n<<7
		if f < 0 {
			g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			p = base.I64_extend_i32_u(g)&255 ^ o<<7
			if g < 0 {
				h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				q = base.I64_extend_i32_u(h)&255 ^ p<<7 ^ 270548992
				if 0 <= h {
					c = q
					b = l1 + 7
				} else {
					i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					r = base.I64_extend_i32_u(i)&255 ^ q<<7 ^ 16384
					if 0 <= i {
						c = r
						b = l1 + 8
					} else {
						j = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						s = base.I64_extend_i32_u(j)&255 ^ r<<7 ^ 16384
						if 0 <= j {
							c = s
							b = l1 + 9
						} else {
							k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = base.I64_extend_i32_u(k)&255 ^ s<<7 ^ 16384
							if 0 <= k {
								c = t
								b = l1 + 10
							} else {
								l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								u = base.I64_extend_i32_u(l)&255 ^ t<<7 ^ 16384
								if 0 <= l {
									c = u
									b = l1 + 11
								} else {
									x = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									c = x | u<<8 ^ 32768
									b = l1 + 12
								}
							}
						}
					}
				}
			} else {
				c = p ^ 2113536
				b = l1 + 6
			}
		} else {
			c = o & 16383
			b = l1 + 5
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 0
	w = (b-d+1)&255 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(w)
	return
}
func Fn2028(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, B, C, D, E, o, F, G, c, p, H, I, J, K, L int32
	var N, O, d, P, q, e, r, Q, R, f, S, s, T, U, t, V int32
	var u, W, X, g, Y, Z, h, aa, ab, v, ac, j, ad, ae, af, ag int32
	var ah, w, x, y, ai, aj, k, ak, al, l, n, am, an, ao, ap, aq int32
	var ar, z, as, at, au int32
	_, _ = ae, ag
	i = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	p = i
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	d = i
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	e = p
	r = i
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	f = e
j:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(d == s) != 0 {
		goto k
	}
	t = f
l:
	V = m.G1
	if V == 0 {
		goto m
	}
n:
	u = t
o:
	W = m.G1
	if W == 0 {
		goto p
	}
	g = u
q:
	Y = m.G1
	if Y == 0 {
		goto r
	}
	h = g
s:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	j = h
u:
	ad = m.G1
	if ad == 0 {
		goto v
	}
	x = j
w:
	y = x
x:
	ai = m.G1
	if ai == 0 {
		goto y
	}
	k = y
z:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = F
	p = G
	goto d
a:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 8
	m.StepsLeft = b
	return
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = q
	r = base.B2i32(q == 0)
	goto h
i:
	if r != 0 {
		u = e
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = R
	goto j
k:
	m.StepsLeft = b - 1
	T = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		l = f
		n = 0
		goto a
	}
	t = T
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto n
p:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	g = base.B2i32(X == 0)
	goto q
r:
	if g != 0 {
		y = g
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	h = Z
	goto s
t:
	m.StepsLeft = b - 1
	ab = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		l = h
		n = v
		goto a
	}
	j = ab
	goto u
v:
	ae = 18699368
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = af - j
	ag = 18699404
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	w = ah - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = w
	x = w
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	k = aj
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		l = k
		n = 2
		goto a
	}
	goto b
	goto b
}
func Fn2202(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, C, D, E, F, G, d, H, I, J, K, L, b, k, s, t int32
	var u, N, O, P, Q, R, S, T, v, U, V, l, n, W, w, X int32
	var Y, Z, o, aa, ab, p, q, r, g, ac, x, ad, ae, h, af, ag int32
	var y, i, ah, ai, aj, ak, al, am, an, e, ao, ap, aq int32
	var ar, z, A, B, j int64
	f = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	b = l0
	k = l1
	s = f
	t = f
	u = f
	z = 0
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	v = f
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	l = t
	n = u
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	p = k
	q = s
	r = l
	g = n
	j = z
i:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(v == x) != 0 {
		goto j
	}
	h = p
k:
	af = m.G1
	if af == 0 {
		goto l
	}
m:
	i = g
a:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 28
	G = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = H
	k = I
	s = L
	t = J
	u = K
	z = ar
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
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 28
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
	v = T
	goto e
f:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	l = V
	n = 0
	goto g
h:
	if l != 0 {
		i = n
		goto a
	}
	w = 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X != 0 {
		i = w
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Z + k
	A = 100
	aa = base.B2i32(100 < uint32(o))
	if 100 < uint32(o) {
		goto p
	}
	B = A
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aa
	q = ab
	r = Y
	g = w
	j = B
	goto i
p:
	B = base.I64_extend_i32_u(o) + A
	goto q
j:
	m.StepsLeft = c - 1
	ad = Fn1684(m, q, j)
	a = m.M
	c = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto o
	}
	h = ad
	goto k
l:
	if h == 0 {
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		i = g
		goto a
	}
	base.MemoryCopy(m, h, r, y)
	goto m
r:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(ag)
	m.StepsLeft = c
	return 0
n:
	m.StepsLeft = c
	return i
}
func Fn2204(m *base.Module, l0 int32, l1 int32) int32 {
	r := m.StepsLeft
	a := m.M
	var l, aC, d, e, Q, R, v, S, aD, s, w, T, aE, h, n, U int32
	var V, aF, W, X, x, aG, aH, aI, Y, Z, aa, f, aJ, ab, aK, ac int32
	var aL, ad, aM, aN, aO, aP, y, z, o, aQ, A, aR, B, C, ae, i int32
	var aS, t, D, E, af, ag, b, u, ah, F, ai, aT, G, H, aU, aj int32
	var j, p, ak, al, aV, am, an, I, aW, aX, aY, ao, ap, aq, g, aZ int32
	var ar, a0, as, a1, at, a2, a3, a4, a5, J, K, q, a6, L, a7, N int32
	var O, au, k, a8, P, av, aw, ax, c int32
	var ay, az, aA, aB int64
	l = 0
	aC = m.G0
	d = aC - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(l1) {
		c = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l1))))
	v = int32(uint32(R) >> 4)
	if 192 <= uint32(R) {
		goto l
	}
	s = 1
	w = v
m:
	T = w & 255
	ay = base.I64_extend_i32_u(s) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(w)&255)
	if uint64(ay) <= uint64(base.I64_extend_i32_u(e)) {
		t = s
		D = T
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(ay) <= uint64(base.I64_extend_i32_u(e-aE)) {
		t = s
		D = T
		goto d
	}
	c = l
a:
	m.G0 = d + 16
	m.StepsLeft = r
	return c
d:
	if t == 0 {
		c = l
		goto a
	}
	E = l1 + t
	af = E + D
	if uint32(af) <= uint32(E) {
		c = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = E
	u = 1
n:
	r--
	if r < 0 {
		r = base.StepsOut(m, r)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+ag))))
	F = int32(uint32(ah) >> 4)
	if uint32(ah) < 192 {
		goto o
	}
	if F != 12 {
		goto p
	}
	ai = b + 1
	if uint32(e) <= uint32(ai) {
		c = u
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ag))))
	G = aT
	H = 2
q:
	aA = base.I64_extend_i32_u(H) + (base.I64_extend_i32_u(b) + base.I64_extend_i32_u(G)&255)
	if uint64(base.I64_extend_i32_u(e)) < uint64(aA) {
		goto r
	}
s:
	aj = G & 255
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	P = H
	av = aj
t:
	aw = u + 1
	if P != 0 {
		goto u
	}
g:
	c = aw - 1
	goto a
v:
	h = d + 12
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v - 13 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	Y = l1 + 8
	if uint32(n) <= uint32(Y) {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aa + l1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if aJ != 0 {
		goto z
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if aK != 0 {
		goto A
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if aL != 0 {
		goto B
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if aM != 0 {
		B = 0
		C = 0
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	y = aN<<16 | aO<<24 | aP<<8
	z = Y + aa
	o = 9
i:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = y | aQ
	az = base.I64_extend_i32_u(o) + (base.I64_extend_i32_u(A) + base.I64_extend_i32_u(l1))
	if uint64(az) <= uint64(base.I64_extend_i32_u(n)) {
		B = o
		C = A
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(n-aR)) < uint64(az) {
		goto e
	}
	B = o
	C = A
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	i = B
b:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = i
	D = aS
	goto d
l:
	if v != 12 {
		goto v
	}
	S = l1 + 1
	if uint32(e) <= uint32(S) {
		c = l
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S+Q))))
	s = 2
	w = aD
	goto m
e:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	i = ae
	goto b
x:
	W = l1 + 4
	if uint32(n) <= uint32(W) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = X + l1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	y = aG<<16 | aH<<24 | aI<<8
	z = W + X
	o = 5
	goto i
w:
	U = l1 + 2
	if uint32(n) <= uint32(U) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V+1))))
	y = aF << 8
	z = V + U
	o = 3
	goto i
y:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	i = Z
	goto b
z:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	i = ab
	goto b
A:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	i = ac
	goto b
B:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	i = ad
	goto b
p:
	j = d + 12
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch F - 13 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	ao = b + 8
	if uint32(p) <= uint32(ao) {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aq + b
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if aZ != 0 {
		goto F
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if a0 != 0 {
		goto G
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if a1 != 0 {
		goto H
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if a2 != 0 {
		N = 0
		O = 0
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	J = a3<<16 | a4<<24 | a5<<8
	K = ao + aq
	q = 9
k:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = J | a6
	aB = base.I64_extend_i32_u(q) + (base.I64_extend_i32_u(L) + base.I64_extend_i32_u(b))
	if uint64(aB) <= uint64(base.I64_extend_i32_u(p)) {
		N = q
		O = L
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(p-a7)) < uint64(aB) {
		goto f
	}
	N = q
	O = L
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	k = N
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = k
	av = a8
	goto t
o:
	G = F
	H = 1
	goto q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(e-aU)) < uint64(aA) {
		c = u
		goto a
	}
	goto s
f:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	k = au
	goto c
D:
	am = b + 4
	if uint32(p) <= uint32(am) {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = an + b
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	J = aW<<16 | aX<<24 | aY<<8
	K = am + an
	q = 5
	goto k
C:
	ak = b + 2
	if uint32(p) <= uint32(ak) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+al+1))))
	J = aV << 8
	K = al + ak
	q = 3
	goto k
E:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	k = ap
	goto c
F:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	k = ar
	goto c
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	k = as
	goto c
H:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	k = at
	goto c
u:
	ax = b + P + av
	if uint32(ax) < uint32(af) {
		b = ax
		u = aw
		goto n
	}
	goto g
	goto g
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, as, at, au, av, aw, i, ax, ay, az, aA, aB, r, d, j, z int32
	var A, aC, aD, aE, aF, aG, aH, aI, B, aJ, aK, s, aL, V, W, aM int32
	var aN, aO, aP, aQ, C, aR, aS, aT, t, k, D, aU, aV, aW, aX, aY int32
	var aZ, a0, E, a1, X, a2, a3, e, a4, a5, Y, a6, a7, a8, a9, Z int32
	var aa, ba, bb, bc, bd, be, bf, F, bg, bh, bi, G, bj, H, bk, I int32
	var bl, ab, bm, u, J, bn, bo, v, bp, K, bq, br, bs, bt, bu, l int32
	var bv, bw, bx, by, f, c, n, ac, bz, bA, bB, bC, bD, bE, bF, w int32
	var bG, ad, bH, g, ae, bI, bJ, bK, bL, bM, af, bN, bO, h, bP, ag int32
	var bQ, ah, bR, bS, bT, x, ai, bU, bV, bW, L, N, bX, aj, o, bY int32
	var ak, O, P, Q, R, bZ, b0, b1, b2, b3, b4, p, b5, b6, b7, S int32
	var al, b8, am, b9, ca, T, an, ao, ap, aq, cb, cc, cd, ce, cf, cg int32
	var q, ch, ci, cj int32
	var ck, ar, U int64
	y = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	r = l0
	d = l1
	j = l2
	z = y
	A = y
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	B = y
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	s = r
n:
	aL = m.G1
	V = 0
	if base.B2i32(aL == V)|base.B2i32(B == V) != 0 {
		goto o
	}
	H = s
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	I = H
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	u = z
	J = A
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	v = I
v:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(B == 1) != 0 {
		goto w
	}
	am = v
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
z:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = ax
	d = aB
	j = ay
	z = az
	A = aA
	goto j
e:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aq
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ap
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	B = aI
	goto l
m:
	if d != 0 {
		I = r
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aK
	goto n
o:
	W = 0
	aM = m.G1
	if aM == 2 {
		goto B
	}
	t = s
	k = j
	D = W
C:
	aU = m.G1
	if aU == 2 {
		goto D
	}
	E = W
E:
	a1 = m.G1
	X = 0
	if base.B2i32(a1 == X)|base.B2i32(E == X) != 0 {
		goto F
	}
	e = D
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
I:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(E == 1) != 0 {
		goto J
	}
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
M:
	a8 = m.G1
	if a8 == 0 {
		goto N
	}
f:
	a9 = m.G1
	if a9 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bj = m.G1
	if bj == 1 {
		an = s
		ao = z
		ap = A
		aq = 0
		goto e
	}
	H = G
	goto p
B:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 12
	aQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	t = aR
	k = aT
	D = aS
	goto C
g:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(F))) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Z
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 12
	G = 0
	goto a
D:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	E = a0
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn1684(m, t, 72)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		Z = D
		aa = 0
		goto g
	}
	e = a2
	goto G
H:
	if e != 0 {
		goto M
	}
	if k == 0 {
		goto f
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1664(m, t, k)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		Z = e
		aa = Y
		goto g
	}
	goto K
L:
	G = e
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	goto f
O:
	G = e
	goto a
q:
	m.StepsLeft = b
	return H
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = ab
	J = base.B2i32(ab < bm)
	goto t
u:
	if J != 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	v = bo
	goto v
w:
	K = 0
	bq = m.G1
	if bq == 2 {
		goto P
	}
	f = v
	c = d
	n = j
	ac = K
	ar = 0
Q:
	bz = m.G1
	if bz == 2 {
		goto R
	}
	w = K
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
	g = ac
	ae = K
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	U = ar
W:
	bM = m.G1
	af = 0
	if base.B2i32(bM == af)|base.B2i32(w == af) != 0 {
		goto X
	}
	h = g
Y:
	bP = m.G1
	if h != 0 {
		goto Z
	}
	ag = 1
aa:
	if ag == 0 {
		o = h
		goto ab
	}
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 1) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto ae
	}
	x = base.B2i32(n == 0)
af:
	if x != 0 {
		goto ag
	}
	ai = 1
ah:
	if ai != 0 {
		goto ai
	}
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	L = x
	N = h
h:
	bX = m.G1
	if bX != 0 {
		goto al
	}
	aj = L
am:
	o = aj
ab:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	al = 1
	b8 = m.G1
	if b8 == al {
		an = v
		ao = u
		ap = J
		aq = al
		goto e
	}
	am = S
	goto x
P:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int64)(unsafe.Add(a, uint32(l)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = bv
	c = by
	n = bw
	ac = bx
	ar = ck
	goto Q
c:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = R
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = U
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	S = 0
	goto b
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	w = bF
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad << 1
	bH = *(*int32)(unsafe.Add(a, uint32(f)+380))
	g = ad<<5 | 8
	ae = base.B2i32(uint32(bH) <= uint32(c))
	goto U
V:
	if ae != 0 {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(bJ) <= uint32(c) {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(c) < uint32(bK) {
		goto d
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint32(g) <= uint32(bL) {
		L = c
		N = g
		goto h
	}
d:
	U = base.I64_extend_i32_u(g)
	goto W
ao:
	if 129 <= uint32(g) {
		goto d
	}
	L = c
	N = g
	goto h
X:
	m.StepsLeft = b - 1
	bN = Fn1685(m, f, c, U)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		P = c
		Q = g
		R = 0
		goto c
	}
	h = bN
	goto Y
Z:
	ag = bP
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn1864(m, f, c)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bR = m.G1
	if bR == ah {
		P = c
		Q = h
		R = ah
		goto c
	}
	goto ad
ae:
	x = c
	goto af
ag:
	ai = bS
	goto ah
ai:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(w == 2) != 0 {
		goto ap
	}
aq:
	goto aj
ap:
	m.StepsLeft = b - 1
	Fn1664(m, f, n)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		P = x
		Q = h
		R = 2
		goto c
	}
	goto aq
ak:
	S = 0
	goto b
al:
	aj = N
	goto am
an:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	O = o + ak<<4
	*(*int32)(unsafe.Add(a, uint32(O+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(O+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(O+8))) = n
	S = o
	goto b
y:
	m.StepsLeft = b
	return am
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	T = d + u<<4
	*(*int32)(unsafe.Add(a, uint32(T+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(T+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(T+8))) = j
	m.StepsLeft = b
	return d
}
func Fn2247(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var h, c, l, n, o, d, p, q, r, s, t, u, v, w, x, y int32
	var z, i, A, B, C, D, E, f, F, G, H, I, J, K, L, N int32
	var j, e, R, O, k, g, P, S, T, Q int32
	h = 0
	if l0 == h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < 2 {
		goto a
	}
	l = c - 1
	n = 3
	o = l & n
	if uint32(n) <= uint32(c-2) {
		goto b
	}
	D = h
	E = c
c:
	f = E*48 + l0 - 76
	F = D
	G = o
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(f+H))) = uint8(I)
	J = F | I
	K = G - 1
	if K != 0 {
		f = f - H
		F = J
		G = K
		goto d
	}
	L = J
e:
	N = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+20)) = uint8(N)
	if L&16 == N {
		goto a
	}
	j = c*48 + l0 - 28
	e = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 2 <= e {
		goto g
	}
h:
	O = 1
	if e <= O {
		goto i
	}
	k = e
j:
	g = l0 + k*48 - 76
	P = k - 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	T = S | 64
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(T)
	Q = P - 1
	if 0 < Q {
		g = g - 48
		P = Q
		goto k
	}
a:
	m.StepsLeft = a
	return
b:
	d = c*48 + l0 - 220
	p = h
	q = c
	r = l & -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 192
	t = d + 144
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(u)
	v = d + 96
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	x = d + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(w)
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(z)
	i = z | (y | (w | (p | u)))
	A = 4
	B = q - A
	C = r - A
	if C != 0 {
		d = d - s
		p = i
		q = B
		r = C
		goto l
	}
	if o == 0 {
		L = i
		goto e
	}
	D = i
	E = B
	goto c
g:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if R&16 == 0 {
		j = j - 48
		e = e - 1
		goto f
	}
	goto h
i:
	k = O
	goto j
}
func Fn2264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, w, x, y, z, A, f, B, C, D, E, g, h, e, c, F int32
	var G, H, I, J, K, L, k, N, i, O, q, l, P, r, Q, R int32
	var S, n, T, s, U, V, d, W, X, Y, Z, o, aa, ab, t, u int32
	var v, ac, ad, ae, af, ag, ah, j, ai, aj, ak int32
	p = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	g = l0
	h = l1
	e = l2
	c = p
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	k = p
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	i = h
h:
	O = m.G1
	if i != 0 {
		goto i
	}
	q = 1
j:
	l = 0
	P = m.G1
	if base.B2i32(P == l)|base.B2i32(k == l) != 0 {
		goto k
	}
	r = l
l:
	if r != 0 {
		goto m
	}
n:
	R = m.G1
	if R == 0 {
		goto o
	}
	n = i
p:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	V = m.G1
	if V == 0 {
		goto s
	}
	d = n
t:
	W = m.G1
	if W == 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
c:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = B
	h = C
	e = D
	c = E
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
	m.StepsLeft = b
	return
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	k = L
	goto f
g:
	if h != 0 {
		d = h
		goto t
	}
	i = base.B2i32(e == 0)
	goto h
i:
	q = O
	goto j
k:
	r = q
	goto l
m:
	m.StepsLeft = b - 1
	Fn1664(m, g, e)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		u = i
		v = 0
		goto b
	}
	goto n
o:
	S = base.B2i32(c == 0)
	if c == 0 {
		goto a
	}
	n = S
	goto p
q:
	m.StepsLeft = b - 1
	Fn1664(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = 1
	U = m.G1
	if U == s {
		u = n
		v = s
		goto b
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	if c != 0 {
		goto v
	}
	o = 1
w:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa | ab&4194824
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t < o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t + 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X | Y&4194824
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = Z + 1
	goto w
}
func Fn2326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, h, E, u, v, c, w, F, G, i, x, d, j, f, H, k int32
	var I, l, y, n, o, p, z, J, K, A, e, B, g, L, N, O int32
	var P, Q, R, S, q, r, s, C, T, U, D int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t != 0 {
		goto d
	}
	h = l0
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if E&8 != 0 {
		goto f
	}
	c = 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	i = *(*int32)(unsafe.Add(a, uint32(G)+28))
	x = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if x != 0 {
		goto h
	}
	g = w
i:
	if c == 0 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 151 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if P == Q {
		goto c
	}
	m.StepsLeft = b
	return g
d:
	h = t
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if u != 0 {
		goto l
	}
	v = 0
m:
	c = v
	goto g
l:
	v = u + 8
	goto m
h:
	d = w
	j = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if H != 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if k != I {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y != 0 {
		goto o
	}
	if l != 0 {
		e = d
		goto a
	}
	if i == k {
		e = d
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d
	e = f
a:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		d = e
		j = B
		goto n
	}
	g = e
	goto i
o:
	if l == 0 {
		e = d
		goto a
	}
	n = l
	o = y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == z {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))))
	if J != K {
		e = d
		goto a
	}
s:
	A = 1
	n = n + A
	o = o + A
	goto q
r:
	if p != 0 {
		goto s
	}
	if i != k {
		goto p
	}
	e = d
	goto a
j:
	m.StepsLeft = b
	return g
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = R
	r = S
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if s == C {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	if T == U {
		goto b
	}
	m.StepsLeft = b
	return g
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	goto c
b:
	D = 1
	q = q + D
	r = r + D
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	m.StepsLeft = b
	return c
u:
	if s == 0 {
		goto v
	}
	goto b
	goto b
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, E, F, G, H, I, c, J, K, L, N, O, P, Q, d, l int32
	var h, f, t, u, n, R, S, T, U, V, W, X, o, Y, Z, v int32
	var aa, p, i, ab, ac, j, ad, w, ae, af, q, ag, ah, x, ai, k int32
	var r, s, aj, ak, y, al, am, an, z, A, B, C, D, ao, ap, aq int32
	var ar, as, at, e, au, av, aw int32
	_ = ak
	g = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	d = l0
	l = l1
	h = l2
	f = l3
	t = g
	u = g
	n = g
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	o = g
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	p = t
	i = u
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	j = p
j:
	ad = m.G1
	w = 0
	if base.B2i32(ad == w)|base.B2i32(o == w) != 0 {
		goto k
	}
	q = f
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	k = h
	r = j
	s = n
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
p:
	am = m.G1
	if am == 0 {
		goto q
	}
a:
	an = m.G1
	if an == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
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
	d = J
	l = Q
	h = K
	f = L
	t = N
	u = O
	n = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = D
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 28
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
	o = X
	goto f
g:
	Z = m.G0
	v = Z - 16
	m.G0 = v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+241)))
	p = base.B2i32(aa != 2)
	i = v
	goto h
i:
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	j = ac
	goto j
k:
	m.StepsLeft = b - 1
	ae = Fn1740(m, j, h, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		z = h
		A = f
		B = j
		C = n
		D = 0
		goto b
	}
	q = ae
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+252))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(x)+108))
	k = ai
	r = x
	s = ah
	goto n
o:
	m.StepsLeft = b - 1
	ak = Fn2289(m, r, 192, k, s, 0, q, -7)
	a = m.M
	b = m.StepsLeft
	y = 1
	al = m.G1
	if al == y {
		z = k
		A = q
		B = r
		C = s
		D = y
		goto b
	}
	goto p
q:
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = k
	goto a
r:
	m.G0 = i + 16
	goto s
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, D, E, F, G, H, e, I, J, K, L, b, d, l, s, N int32
	var O, P, Q, R, S, T, n, U, V, t, W, f, u, v, X, w int32
	var o, Y, Z, p, aa, g, ab, ac, h, x, i, ad, ae, af, q, ag int32
	var ah, ai, y, r, aj, z, ak, A, B, C, al, am, an, ao, ap, aq int32
	var j, ar, as, at int32
	k = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	b = l0
	d = l1
	l = l2
	s = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = k
f:
	U = m.G1
	V = m.G1
	if V != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = t
	u = base.B2i32(t < W)
h:
	if u != 0 {
		goto i
	}
	v = 1
j:
	if v != 0 {
		goto k
	}
	g = f
l:
	ab = m.G1
	if ab == 0 {
		goto m
	}
n:
	i = g
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	q = d
q:
	ag = m.G1
	if ag == 0 {
		goto r
	}
	r = q
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = c
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = I
	d = L
	l = J
	s = K
	goto d
b:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
	m.StepsLeft = c
	return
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
	f = s
	u = k
	goto h
i:
	v = U
	goto j
k:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(n == w) != 0 {
		goto u
	}
	p = f
v:
	aa = m.G1
	if aa == 0 {
		i = p
		goto o
	}
	g = p
	goto l
u:
	o = 0
	m.StepsLeft = c - 1
	Y = Fn1858(m, b, 118, o, d, o)
	a = m.M
	c = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = d
		B = f
		C = o
		goto b
	}
	p = Y
	goto v
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = ac + g*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(h))) = 118
	goto n
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+83)))
	q = af
	goto q
r:
	if q != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i < 0 {
		goto w
	}
	y = i
x:
	r = ah + y*20
	goto s
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	y = ai - 1
	goto x
t:
	m.StepsLeft = c - 1
	Fn1848(m, b, r, l, 0)
	a = m.M
	c = m.StepsLeft
	z = 1
	ak = m.G1
	if ak == z {
		A = r
		B = i
		C = z
		goto b
	}
	goto a
	goto a
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, w, x, y, z, d, A, B, C, D, E, F, G, g, h int32
	var i, j, k, p, q, H, I, J, K, L, N, O, n, P, Q, c int32
	var R, r, S, e, o, T, s, U, V, W, t, X, Y, u, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	l = 0
	v = m.G1
	if v == 2 {
		goto c
	}
	g = l0
	h = l1
	i = l2
	j = l3
	k = l4
	p = l
	q = l
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	n = l
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	e = p
	o = q
h:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(n == s) != 0 {
		goto i
	}
j:
	V = m.G1
	if V == 0 {
		goto k
	}
l:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(n == 1) != 0 {
		goto m
	}
a:
	Y = m.G1
	if Y == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
c:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 28
	z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(d)+24))
	g = A
	h = B
	i = C
	j = D
	k = E
	p = F
	q = G
	goto d
b:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = u
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 28
	m.StepsLeft = b
	return
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = O
	goto f
g:
	Q = m.G0
	c = Q - 48
	m.G0 = c
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g)+27)))
	r = 32
	S = R | r
	*(*uint16)(unsafe.Add(a, uint32(g)+27)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c+r))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	e = c
	o = c + 16
	goto h
i:
	m.StepsLeft = b - 1
	Fn2308(m, g, 16988272, o)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		u = 0
		goto b
	}
	goto j
k:
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto l
m:
	m.StepsLeft = b - 1
	Fn2308(m, g, 16988447, e)
	a = m.M
	b = m.StepsLeft
	t = 1
	X = m.G1
	if X == t {
		u = t
		goto b
	}
	goto a
n:
	m.G0 = e + 48
	goto o
}
func Fn2652(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var t, b, i, j, k, l, n, o, p, q, r int32
	var s int64
	var c, d, u, v, w, x, y, e, f, z, A, B, C, D, g, h float64
	var E, F, G, H, I float64
	t = m.G0
	b = t - 32
	if uint64(l1-4503599627370496) <= 18437736874454810624 {
		s = base.I64_rem_s(l1, int64(16384))
		c = base.F64_convert_i64_s(l1 - s)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
		d = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d, c)
		i = base.F64_gt(base.F64_abs(d), base.F64_abs(c))
		if i != 0 {
			j = b + 16
		} else {
			j = b + 24
		}
		u = *(*float64)(unsafe.Add(a, uint32(j)))
		v = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if i != 0 {
			k = b + 24
		} else {
			k = b + 16
		}
		w = *(*float64)(unsafe.Add(a, uint32(k)))
		x = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(v, base.F64_add(w, base.F64_sub(u, x)))
		y = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = y
		e = base.F64_convert_i64_s(s)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(f, e)
		l = base.F64_gt(base.F64_abs(f), base.F64_abs(e))
		if l != 0 {
			n = b + 16
		} else {
			n = b + 24
		}
		z = *(*float64)(unsafe.Add(a, uint32(n)))
		A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if l != 0 {
			o = b + 24
		} else {
			o = b + 16
		}
		B = *(*float64)(unsafe.Add(a, uint32(o)))
		C = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(A, base.F64_add(B, base.F64_sub(z, C)))
		D = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = D
		return
	}
	g = base.F64_convert_i64_s(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(h, g)
	p = base.F64_gt(base.F64_abs(h), base.F64_abs(g))
	if p != 0 {
		q = b + 16
	} else {
		q = b + 24
	}
	E = *(*float64)(unsafe.Add(a, uint32(q)))
	F = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		r = b + 24
	} else {
		r = b + 16
	}
	G = *(*float64)(unsafe.Add(a, uint32(r)))
	H = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(F, base.F64_add(G, base.F64_sub(E, H)))
	I = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	return
}
func Fn2692(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, au, av, aw, ax, ay, j, az, aA, aB, f, H, I, aC, aD, aE int32
	var aF, aG, aH, aI, w, aJ, J, aK, k, l, aL, K, aM, L, x, aN int32
	var aO, aP, aQ, aR, n, aS, aT, aU, aV, o, d, N, O, aW, aX, aY int32
	var aZ, a0, a1, a2, y, a3, a4, p, b, a5, a6, q, a7, P, a8, Q int32
	var a9, ba, bb, bc, bd, R, z, be, bf, h, bg, S, bh, bi, T, bj int32
	var U, bk, bl, V, bm, W, X, A, bn, bo, bp, bq, Y, Z, aa, br int32
	var bs, bt, bu, bv, bw, r, bx, by, bz, s, bA, B, bB, C, bC, bD int32
	var ab, e, bE, D, bF, bG, ac, bH, i, ad, ae, bI, af, bJ, bK, bL int32
	var bM, bN, ag, bO, g, bP, bQ, bR, bS, bT, bU, bV, ah, bW, bX, bY int32
	var ai, aj, E, bZ, ak, b0, b1, b2, b3, b4, b5, b6, b7, b8, al, b9 int32
	var ca, cb, am, cc, cd, ce, cf, an, ao, ap, cg, ch, ci, cj, ck, cl int32
	var t, cm, cn, co int32
	var cp, F, aq, cq, ar, as, u, cr, G, at int64
	v = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	f = l0
	H = v
	I = v
	F = 0
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	w = v
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	k = H
	l = I
l:
	aL = m.G1
	if l != 0 {
		goto m
	}
	K = 1
n:
	if K != 0 {
		goto o
	}
	C = k
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	ab = C
r:
	e = ab
s:
	bE = m.G1
	if bE != 0 {
		goto t
	}
	D = base.B2i32(e == 0)
u:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto v
	}
	if D != 0 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	cq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if cq != 0 {
		goto w
	}
	as = aq
x:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	i = ac
	u = as
	ad = base.B2i32(bH&144 == 0)
y:
	if ad != 0 {
		goto z
	}
	ae = 1
A:
	if ae != 0 {
		goto B
	}
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
b:
	m.StepsLeft = c
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = az
	H = aB
	I = aA
	F = cp
	goto h
c:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = at
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	m.StepsLeft = c
	return
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	w = aI
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(J)+16)))
	k = J
	l = base.B2i32(aK < 0)
	goto l
m:
	K = aL
	goto n
o:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(w == L) != 0 {
		goto E
	}
	B = k
F:
	bB = m.G1
	if bB == 0 {
		e = B
		goto s
	}
	C = B
	goto p
E:
	x = 0
	aN = m.G1
	if aN == 2 {
		goto G
	}
	o = f
	d = 24
	N = x
	O = x
H:
	aW = m.G1
	if aW == 2 {
		goto I
	}
	y = x
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	p = N
	b = O
L:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	q = o
N:
	a7 = m.G1
	if q != 0 {
		goto O
	}
	P = 1
P:
	if P != 0 {
		goto Q
	}
R:
	bb = m.G1
	if bb == 0 {
		goto S
	}
d:
	bd = m.G1
	if bd == 0 {
		goto T
	}
	z = q
U:
	be = m.G1
	if be == 0 {
		goto V
	}
	h = p
W:
	bg = m.G1
	if h != 0 {
		goto X
	}
	S = 1
Y:
	if S != 0 {
		goto Z
	}
	V = h
aa:
	bm = m.G1
	if bm == 0 {
		goto ab
	}
	X = V
ac:
	A = X
ad:
	bn = m.G1
	if bn == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bA = m.G1
	if bA == 1 {
		an = k
		ao = l
		at = F
		ap = 0
		goto c
	}
	B = s
	goto F
G:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aS
	d = aT
	N = aV
	O = aU
	goto H
e:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aa
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	s = 0
	goto a
I:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	y = a2
	goto J
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(0 < d)
	b = a4
	goto L
M:
	if p != 0 {
		z = o
		goto U
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	q = base.B2i32(a6&144 == 0)
	goto N
O:
	P = a7
	goto P
Q:
	a8 = m.G1
	Q = 0
	if base.B2i32(a8 == Q)|base.B2i32(y == Q) != 0 {
		goto af
	}
ag:
	ba = m.G1
	if ba == 0 {
		goto d
	}
	goto R
af:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		Y = q
		Z = p
		aa = 0
		goto e
	}
	goto ag
S:
	bc = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bc)
	goto d
T:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	s = R
	goto a
V:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(d <= bf)
	goto W
X:
	S = bg
	goto Y
Z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(y == 1) != 0 {
		goto ah
	}
	U = h
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	V = U
	goto aa
ah:
	m.StepsLeft = c - 1
	bi = Fn1726(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	T = 1
	bj = m.G1
	if bj == T {
		Y = z
		Z = h
		aa = T
		goto e
	}
	U = bi
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = bl
	goto ad
ab:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = W
	goto ac
ae:
	bo = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	if A == 0 {
		goto ak
	}
	if d != 0 {
		goto al
	}
am:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = bq
	goto a
ak:
	s = 0
	goto a
al:
	base.MemoryFill(m, A, int32(0), d)
	goto am
q:
	bD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ab = bD
	goto r
t:
	D = l
	goto u
v:
	i = e
	u = F
	ad = f
	goto y
w:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ar = aq + 1
	*(*int64)(unsafe.Add(a, uint32(e))) = ar
	as = ar
	goto x
z:
	ae = bF
	goto A
B:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(w == 1) != 0 {
		goto an
	}
ao:
	cd = m.G1
	if cd == 0 {
		goto ap
	}
	goto C
an:
	af = 0
	bJ = m.G1
	if bJ == 2 {
		goto aq
	}
	g = i
	G = u
ar:
	bP = m.G1
	if bP == 2 {
		goto as
	}
	ah = af
at:
	bW = m.G1
	bX = m.G1
	if bX != 0 {
		goto au
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	ai = base.B2i32(bY&144 == 0)
av:
	if ai != 0 {
		goto aw
	}
	aj = 1
ax:
	E = 0
	bZ = m.G1
	if base.B2i32(bZ == E)|base.B2i32(ah == E) != 0 {
		goto ay
	}
	ak = E
az:
	if ak != 0 {
		goto aA
	}
aB:
	b1 = m.G1
	if b1 == 0 {
		goto aC
	}
f:
	am = 1
	cc = m.G1
	if cc == am {
		an = i
		ao = D
		at = u
		ap = am
		goto c
	}
	goto ao
aq:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	cr = *(*int64)(unsafe.Add(a, uint32(ag)+4))
	g = bO
	G = cr
	goto ar
aD:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = g
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = G
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto f
as:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ah = bV
	goto at
au:
	ai = af
	goto av
aw:
	aj = bW
	goto ax
ay:
	ak = aj
	goto az
aA:
	m.StepsLeft = c - 1
	Fn1730(m, g)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto aD
	}
	goto aB
aC:
	b2 = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	goto f
ap:
	m.StepsLeft = c
	return
D:
	cf = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(cf)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	goto b
}
func Fn2698(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, ai, aj, ak, al, am, j, an, ao, ap, e, E, F, aq, ar, as int32
	var at, au, av, aw, w, ax, G, ay, k, l, az, H, aA, I, n, aB int32
	var aC, aD, aE, aF, o, aG, aH, aI, aJ, p, d, J, K, aK, aL, aM int32
	var aN, aO, aP, aQ, x, aR, aS, q, b, aT, aU, r, aV, L, aW, N int32
	var aX, aY, aZ, a0, a1, O, y, a2, a3, h, a4, P, a5, a6, Q, a7 int32
	var R, a8, a9, S, ba, T, U, z, bb, bc, bd, be, V, W, X, bf int32
	var bg, bh, bi, bj, bk, s, bl, bm, bn, t, bo, A, bp, B, bq, br int32
	var Y, f, bs, C, bt, bu, Z, bv, g, aa, ab, bw, ac, bx, by, bz int32
	var bA, bB, bC, ad, ae, af, ag, bD, bE, bF, bG, bH, bI, u, bJ, bK int32
	var bL int32
	var bM, D, i, ah float64
	var bN, bO int64
	v = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = l0
	E = v
	F = v
	D = float64(0)
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	w = v
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	k = E
	l = F
l:
	az = m.G1
	if l != 0 {
		goto m
	}
	H = 1
n:
	if H != 0 {
		goto o
	}
	B = k
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	Y = B
r:
	f = Y
s:
	bs = m.G1
	if bs != 0 {
		goto t
	}
	C = base.B2i32(f == 0)
u:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto v
	}
	if C != 0 {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	g = Z
	i = base.F64_div(base.F64_convert_i64_s(bN), base.F64_convert_i64_s(bO))
	aa = base.B2i32(bv&144 == 0)
w:
	if aa != 0 {
		goto x
	}
	ab = 1
y:
	if ab != 0 {
		goto z
	}
A:
	bz = m.G1
	if bz == 0 {
		goto B
	}
c:
	bB = m.G1
	if bB == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = an
	E = ap
	F = ao
	D = bM
	goto h
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ag
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(u)+12)) = ah
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = c
	return
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = aw
	goto j
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(G)+16)))
	k = G
	l = base.B2i32(ay < 0)
	goto l
m:
	H = az
	goto n
o:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(w == I) != 0 {
		goto D
	}
	A = k
E:
	bp = m.G1
	if bp == 0 {
		f = A
		goto s
	}
	B = A
	goto p
D:
	n = 0
	aB = m.G1
	if aB == 2 {
		goto F
	}
	p = e
	d = n
	J = n
	K = n
G:
	aK = m.G1
	if aK == 2 {
		goto H
	}
	x = n
I:
	aR = m.G1
	if aR == 0 {
		goto J
	}
	q = J
	b = K
K:
	aT = m.G1
	if aT == 0 {
		goto L
	}
	r = p
M:
	aV = m.G1
	if r != 0 {
		goto N
	}
	L = 1
O:
	if L != 0 {
		goto P
	}
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
e:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	y = r
T:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	h = q
V:
	a4 = m.G1
	if h != 0 {
		goto W
	}
	P = 1
X:
	if P != 0 {
		goto Y
	}
	S = h
Z:
	ba = m.G1
	if ba == 0 {
		goto aa
	}
	U = S
ab:
	z = U
ac:
	bb = m.G1
	if bb == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bo = m.G1
	if bo == 1 {
		ad = e
		ae = k
		af = l
		ah = D
		ag = 0
		goto d
	}
	A = t
	goto E
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aG
	d = aH
	J = aJ
	K = aI
	goto G
f:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = X
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	t = 0
	goto a
H:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	x = aQ
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(0 < d)
	b = aS
	goto K
L:
	if q != 0 {
		y = p
		goto T
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	r = base.B2i32(aU&144 == 0)
	goto M
N:
	L = aV
	goto O
P:
	aW = m.G1
	N = 0
	if base.B2i32(aW == N)|base.B2i32(x == N) != 0 {
		goto ae
	}
af:
	aY = m.G1
	if aY == 0 {
		goto e
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		V = r
		W = q
		X = 0
		goto f
	}
	goto af
R:
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a0)
	goto e
S:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	t = O
	goto a
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = base.B2i32(d <= a3)
	goto V
W:
	P = a4
	goto X
Y:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(x == 1) != 0 {
		goto ag
	}
	R = h
ah:
	a8 = m.G1
	if a8 == 0 {
		goto ai
	}
	S = R
	goto Z
ag:
	m.StepsLeft = c - 1
	a6 = Fn1726(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	Q = 1
	a7 = m.G1
	if a7 == Q {
		V = y
		W = h
		X = Q
		goto f
	}
	R = a6
	goto ah
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = a9
	goto ac
aa:
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	U = T
	goto ab
ad:
	bc = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	if z == 0 {
		goto aj
	}
	if d != 0 {
		goto ak
	}
al:
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = be
	goto a
aj:
	t = 0
	goto a
ak:
	base.MemoryFill(m, z, int32(0), d)
	goto al
q:
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Y = br
	goto r
t:
	C = l
	goto u
v:
	g = e
	i = D
	aa = f
	goto w
x:
	ab = bt
	goto y
z:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(w == 1) != 0 {
		goto am
	}
an:
	by = m.G1
	if by == 0 {
		goto c
	}
	goto A
am:
	m.StepsLeft = c - 1
	Fn1730(m, g)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bx = m.G1
	if bx == ac {
		ad = g
		ae = f
		af = C
		ah = i
		ag = ac
		goto d
	}
	goto an
B:
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bA)
	goto c
C:
	if base.F64_ne(i, i) != 0 {
		goto b
	}
	bC = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bC)
	*(*float64)(unsafe.Add(a, uint32(g))) = i
	goto b
}
func Fn2770(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, B, C, D, E, F, e, G, H, I, J, f, d, j, u, K int32
	var L, N, O, P, Q, R, v, S, c, T, k, U, V, g, W, X int32
	var Y, l, n, w, Z, x, aa, y, o, p, q, ab, z, ac, ad, r int32
	var s, h, ae, A, af, ag, ah, ai, aj, ak, al, i, am, an, ao int32
	t = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	f = l0
	d = l1
	j = l2
	u = t
b:
	K = m.G1
	if K == 2 {
		goto c
	}
	v = t
d:
	S = m.G1
	if S != 0 {
		goto e
	}
	c = d - 8
f:
	T = m.G1
	if T == 0 {
		goto g
	}
	o = f
	p = d
	q = j
h:
	ab = m.G1
	z = 0
	if base.B2i32(ab == z)|base.B2i32(v == z) != 0 {
		goto i
	}
j:
	ad = m.G1
	if ad == 0 {
		goto k
	}
	r = o
	s = p
	h = q
l:
	ae = m.G1
	if ae == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = G
	d = H
	j = I
	u = J
	goto b
o:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
	m.StepsLeft = b
	return
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = R
	goto d
e:
	c = u
	goto f
g:
	if j == 0 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+56))
	X = *(*int32)(unsafe.Add(a, uint32(d-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+52))
	l = W + X&(Y-1)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	w = n + 16
	Z = base.B2i32(n != c)
	if n != c {
		l = w
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	aa = *(*int32)(unsafe.Add(a, uint32(g)+48))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	o = y
	p = x
	q = Z
	goto h
p:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(U) <= uint32(V) {
		r = f
		s = d
		h = k
		goto l
	}
	goto q
i:
	m.StepsLeft = b - 1
	Fn2771(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		goto o
	}
	goto j
k:
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = h + 20
	A = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = A
	af = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = c
	goto n
}
func Fn2861(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, c, h, o, t, u, d, i, p, v, w, e, j, q, x, y int32
	var f, k, r, z, A, g, l, s, B, C int32
	n = 0
	if l0 == n {
		goto c
	}
	c = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[15]))))
	if h == o {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[14]))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[14]))))
	if t == u {
		goto b
	}
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0+d))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[16]))))
	if i != p {
		goto g
	}
	if i == 0 {
		goto a
	}
h:
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 0
b:
	c = c + 1
	goto d
a:
	m.StepsLeft = a
	return 1
e:
	if h == 0 {
		goto a
	}
	goto b
i:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[17]))))
	if j == q {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[14]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[14]))))
	if x != y {
		goto l
	}
m:
	e = e + 1
	goto j
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[14]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[14]))))
	if v == w {
		goto h
	}
	goto i
l:
	f = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[18]))))
	if k == r {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[14]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[14]))))
	if z != A {
		goto p
	}
q:
	f = f + 1
	goto n
k:
	if j == 0 {
		goto a
	}
	goto m
p:
	g = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[19]))))
	if l != s {
		goto s
	}
	if l == 0 {
		goto a
	}
t:
	g = g + 1
	goto r
o:
	if k == 0 {
		goto a
	}
	goto q
s:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[14]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[14]))))
	if B == C {
		goto t
	}
	m.StepsLeft = a
	return 0
}
func Fn2865(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, i, D, E, F, c, q, r, G, H, I int32
	var J, K, L, N, d, O, P, s, Q, R, e, j, S, t, T, U int32
	var V, f, W, X, g, Y, Z, u, aa, k, ab, ac, ad, ae, af, v int32
	var w, x, ag, ah, l, ai, aj, n, o, ak, al, am, an, ao, ap, p int32
	var aq, ar, as int32
	_, _ = ac, ae
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	q = h
	r = h
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	d = h
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	e = q
	j = r
h:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(d == t) != 0 {
		goto i
	}
j:
	U = m.G1
	if U == 0 {
		goto k
	}
	f = e
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	g = f
n:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	k = g
p:
	ab = m.G1
	if ab == 0 {
		goto q
	}
	w = k
r:
	x = w
s:
	ag = m.G1
	if ag == 0 {
		goto t
	}
	l = x
u:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
a:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = D
	q = F
	r = E
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = o
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	d = N
	goto f
g:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto w
	}
	s = 8
x:
	Q = *(*int32)(unsafe.Add(a, uint32(s+c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = R
	j = Q
	goto h
w:
	s = 24
	goto x
i:
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		n = e
		o = 0
		goto b
	}
	goto j
k:
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	f = base.B2i32(V == 0)
	goto l
m:
	if f != 0 {
		x = f
		goto s
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	g = X
	goto n
o:
	m.StepsLeft = b - 1
	Z = m.T0[g].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	u = 1
	aa = m.G1
	if aa == u {
		n = g
		o = u
		goto b
	}
	k = Z
	goto p
q:
	ac = 18699368
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = ad - k
	ae = 18699404
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	v = af - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = v
	w = v
	goto r
t:
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	l = ah
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		n = l
		o = 2
		goto b
	}
	goto a
	goto a
}
func Fn3014(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, k, G, H, I, c, t, u, J, K, L int32
	var N, O, P, Q, d, R, v, e, f, S, T, g, U, w, V, l int32
	var W, X, h, Y, Z, i, aa, ab, x, ac, n, ad, ae, af, ag, ah int32
	var y, z, A, ai, aj, o, ak, al, p, q, r, am, an, ao, ap, aq int32
	var ar, s, as, at, au int32
	_, _ = ae, ag
	j = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	c = l0
	t = j
	u = j
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	d = j
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	e = t
	f = u
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	g = f
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(d == w) != 0 {
		goto k
	}
l:
	l = g
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	h = e
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
	i = h
q:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	n = i
s:
	ad = m.G1
	if ad == 0 {
		goto t
	}
	z = n
u:
	A = z
v:
	ai = m.G1
	if ai == 0 {
		goto w
	}
	o = A
x:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
a:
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
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = G
	t = I
	u = H
	goto d
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = r
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	d = Q
	goto f
g:
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = v
	f = base.B2i32(v == 0)
	goto h
i:
	if f != 0 {
		l = f
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = T
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		p = e
		q = g
		r = 0
		goto b
	}
	goto l
n:
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	h = base.B2i32(X == 0)
	goto o
p:
	if h != 0 {
		A = h
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	i = Z
	goto q
r:
	m.StepsLeft = b - 1
	ab = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = 1
	ac = m.G1
	if ac == x {
		p = i
		q = l
		r = x
		goto b
	}
	n = ab
	goto s
t:
	ae = 18699368
	af = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = af - n
	ag = 18699404
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
	y = ah - 1
	*(*int32)(unsafe.Add(a, _consts[13])) = y
	z = y
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	o = aj
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		p = o
		q = l
		r = 2
		goto b
	}
	goto a
	goto a
}
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, F, G, H, c, I, J, K, L, N, O, P, f, k int32
	var q, r, s, t, u, Q, R, S, T, U, V, W, v, X, w, x int32
	var y, h, l, z, g, i, Y, A, Z, aa, B, ab, j, n, o, ac int32
	var C, ad, ae, p, af, ag, ah, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	e = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	f = l0
	k = l1
	q = e
	r = e
	s = e
	t = e
	u = e
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	v = e
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	x = r
	y = s
	h = t
	l = u
g:
	z = q
	g = x
	i = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = z
	n = g
	o = i
j:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	p = j
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 28
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = I
	k = P
	q = J
	r = K
	s = L
	t = N
	u = O
	goto c
p:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 28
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
	v = W
	goto e
f:
	w = 0
	x = w
	y = w
	h = f + 12
	l = f + 20
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&8192 == 0 {
		goto q
	}
	if uint32(g) < uint32(int32(uint32(A)>>15)&127) {
		B = h
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	ab = *(*int32)(unsafe.Add(a, uint32(B+i)))
	j = ab
	n = g + 1
	o = i + 4
	goto j
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	B = aa
	goto a
q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if g < Z {
		goto r
	}
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	ad = Fn3123(m, j, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto p
	}
	p = ad
	goto l
m:
	ag = base.B2i32(p == 0)
	if p == 0 {
		z = ag
		g = n
		i = o
		goto h
	}
	goto n
o:
	m.StepsLeft = b
	return 6
}
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, j, ac, ad, ae, af, c, e, d, D, ag int32
	var ah, ai, aj, ak, al, am, k, an, ao, E, f, ap, F, G, H, I int32
	var q, l, aq, J, ar, as, g, at, au, K, r, L, av, aw, n, ax int32
	var N, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, s, t, u, v int32
	var O, aI, aJ, aK, aL, aM, aN, aO, P, aP, aQ, Q, w, x, R, aR int32
	var aS, aT, S, aU, y, aV, T, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var i, a5, a6, a7, U, a8, a9, z, V, ba, bb, bc, W, bd, A, B int32
	var C, be, bf, bg, bh, bi, bj, o, bk, bl, bm int32
	_ = aW
	p = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	e = l1
	d = l2
	D = p
e:
	ag = m.G1
	if ag == 2 {
		goto f
	}
	k = p
g:
	an = m.G1
	if an == 0 {
		goto h
	}
	E = p
	f = D
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	l = f
k:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(k == J) != 0 {
		goto l
	}
	g = d
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	n = l
o:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	z = g
	V = n
s:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
	W = c
u:
	bd = m.G1
	if bd == 0 {
		goto v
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
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = ac
	e = ad
	d = ae
	D = af
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = C
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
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
	k = am
	goto g
h:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	E = base.B2i32(ao != d)
	f = 0
	goto i
j:
	if E != 0 {
		z = d
		V = f
		goto s
	}
	if c <= 0 {
		q = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&1 == 0 {
		q = f
		goto b
	}
	G = F >> 1
	H = 0
	if H < G {
		goto w
	}
	I = H
x:
	q = I
b:
	l = q
	goto k
w:
	I = G
	goto x
l:
	m.StepsLeft = b - 1
	ar = Fn3063(m, d, l)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		A = d
		B = l
		C = 0
		goto a
	}
	g = ar
	goto m
n:
	au = m.G0
	K = 16
	r = au - K
	m.G0 = r
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	aw = Fn8587(m, av)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + K
	n = base.B2i32(aw != 0)
	goto o
p:
	N = 0
	ay = m.G1
	if ay == 2 {
		goto y
	}
	s = g
	t = c
	u = e
	v = n
	O = N
z:
	aI = m.G1
	if aI == 2 {
		goto A
	}
	P = N
B:
	aP = m.G1
	if aP == 0 {
		goto C
	}
	y = O
D:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(P == T) != 0 {
		goto E
	}
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
c:
	U = 1
	a8 = m.G1
	if a8 == U {
		A = g
		B = n
		C = U
		goto a
	}
	goto q
y:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = aD
	t = aE
	u = aF
	v = aG
	O = aH
	goto z
H:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	goto c
A:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto B
C:
	aQ = m.G0
	Q = 16
	w = aQ - Q
	m.G0 = w
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	R = x + 8
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	aS = Fn8588(m, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x+80))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(aT+Q)))
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aU | 2048
	y = w
	goto D
E:
	m.StepsLeft = b - 1
	aW = Fn8769(m, s, 3281, t, u, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto H
	}
	goto F
G:
	m.G0 = y + 16
	goto c
r:
	m.StepsLeft = b
	return g
t:
	m.StepsLeft = b - 1
	bb = Fn6085(m, c, e, z)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		A = z
		B = V
		C = 2
		goto a
	}
	W = bb
	goto u
v:
	m.StepsLeft = b
	return W
}
func Fn3148(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, T, U, V, W, X, l, Y, Z, aa, d, b, x, ab, ac, ad int32
	var ae, af, ag, ah, y, ai, n, z, aj, f, o, A, B, ak, C, D int32
	var al, E, F, am, G, an, H, p, ao, I, J, ap, aq, ar, as, at int32
	var g, au, av, aw, ax, ay, i, q, j, r, s, az, aA, aB, aC, aD int32
	var aE, aF, t, aG, K, aH, aI, u, aJ, aK, v, aL, aM, L, aN, N int32
	var aO, O, P, Q, aP, aQ, aR, aS, aT, aU, h, aV, aW, aX, R, aY int32
	var S, e, aZ, a0, a1, a2, a3, a4, a5, w, a6, a7, a8 int32
	k = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	d = l0
	b = l1
	x = k
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	y = k
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	n = x
	z = k
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	p = n
k:
	ao = m.G1
	I = 0
	if base.B2i32(ao == I)|base.B2i32(y == I) != 0 {
		goto l
	}
	S = p
m:
	e = S
a:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = Y
	b = aa
	x = Z
	goto e
o:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	m.StepsLeft = c
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = ah
	goto g
h:
	n = 6
	z = base.B2i32(d == b)
	goto i
j:
	if z != 0 {
		e = n
		goto a
	}
	f = 0
	if b == f {
		e = f
		goto a
	}
	if b&3 != 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&31 != 7 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = A & 8192
	if B != 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	C = ak
q:
	D = o & 8192
	if D != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = al
s:
	if E != C {
		e = f
		goto a
	}
	F = 6
	if B != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+20)))
	G = am
u:
	if D != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = an
w:
	if G == H {
		e = F
		goto a
	}
	p = F
	goto k
p:
	C = int32(uint32(A)>>15) & 127
	goto q
r:
	E = int32(uint32(o)>>15) & 127
	goto s
t:
	G = d + 12
	goto u
v:
	H = b + 12
	goto w
l:
	J = 0
	ap = m.G1
	if ap == 2 {
		goto x
	}
	i = 1744
	q = d
	j = b
	r = b
	s = J
y:
	az = m.G1
	if az == 2 {
		goto z
	}
	t = J
A:
	aG = m.G1
	K = 0
	if base.B2i32(aG == K)|base.B2i32(t == K) != 0 {
		goto B
	}
	u = j
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
	v = s
E:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(t == 1) != 0 {
		goto F
	}
	N = i
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		goto o
	}
	S = R
	goto m
x:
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
	i = au
	q = ay
	j = av
	r = aw
	s = ax
	goto y
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Q
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	R = 0
	goto b
z:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = aF
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn4500(m, j)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		O = j
		P = s
		Q = 0
		goto c
	}
	u = aH
	goto C
D:
	m.StepsLeft = c - 1
	aK = Fn4153(m)
	a = m.M
	c = m.StepsLeft
	v = aK
	goto E
F:
	m.StepsLeft = c - 1
	aM = Fn8127(m, i, q, u, r, 0, v)
	a = m.M
	c = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		O = u
		P = v
		Q = L
		goto c
	}
	N = aM
	goto G
H:
	R = N
	goto b
n:
	m.StepsLeft = c
	return e
}
func Fn3238(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, t, b, u, v, N int32
	var O, P, Q, R, S, T, w, U, k, V, l, n, f, x, o, W int32
	var X, g, p, Y, y, Z, aa, z, ab, ac, A, q, h, ad, r, B int32
	var ae, s, af, C, ag, i, ah, ai, aj, ak, al, am, j, an, ao, ap int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	t = l0
	b = l1
	u = d
	v = d
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	w = d
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	n = t
	f = u
	x = d
	o = v
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	g = n
	p = o
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(w == y) != 0 {
		goto j
	}
	z = f
k:
	ab = m.G1
	if ab == 0 {
		goto l
	}
	A = g
m:
	q = A
	h = z
n:
	ad = m.G1
	if ad == 0 {
		goto o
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
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = I
	b = J
	u = L
	v = K
	goto c
p:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	w = T
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = V
r:
	n = k
	f = 0
	x = base.B2i32(l < 2)
	o = l
	goto g
q:
	l = int32(uint32(k)>>15) & 127
	goto r
h:
	if x != 0 {
		q = n
		h = f
		goto n
	}
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	g = X
	p = o - 1
	goto i
j:
	m.StepsLeft = c - 1
	Z = Fn6779(m, g, p)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		goto p
	}
	z = Z
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ac
	goto m
o:
	r = 2
	B = q & 8192
	if B != 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ae
t:
	if s == 0 {
		i = r
		goto a
	}
	if h < 0 {
		i = r
		goto a
	}
	if s <= h {
		i = r
		goto a
	}
	if B != 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = af
v:
	ag = *(*int32)(unsafe.Add(a, uint32(C+h<<2)))
	i = ag
a:
	m.StepsLeft = c
	return i
s:
	s = int32(uint32(q)>>15) & 127
	goto t
u:
	C = b + 12
	goto v
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, C, D, E, F, G, e, H, I, J, K, s, b, k, t, L int32
	var N, O, P, Q, R, S, u, T, l, U, n, o, f, v, w, V int32
	var g, W, x, X, Y, y, Z, aa, z, p, h, ab, q, A, ac, r int32
	var ad, B, ae, i, af, ag, ah, ai, aj, ak, j, al, am, an int32
	d = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	s = l0
	b = l1
	k = l2
	t = d
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	u = d
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	o = s
	f = t
	v = d
	w = d
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	g = o
i:
	W = m.G1
	x = 0
	if base.B2i32(W == x)|base.B2i32(u == x) != 0 {
		goto j
	}
	y = f
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	z = g
m:
	p = z
	h = y
n:
	ab = m.G1
	if ab == 0 {
		goto o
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
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = H
	b = I
	k = J
	t = K
	goto c
p:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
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
	u = S
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&8192 != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	n = U
r:
	o = l
	f = 0
	v = base.B2i32(n < 2)
	w = n
	goto g
q:
	n = int32(uint32(l)>>15) & 127
	goto r
h:
	if v != 0 {
		p = o
		h = f
		goto n
	}
	g = w - 1
	goto i
j:
	m.StepsLeft = c - 1
	X = Fn6779(m, k, g)
	a = m.M
	c = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto p
	}
	y = X
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	z = aa
	goto m
o:
	q = 2
	A = p & 8192
	if A != 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = ac
t:
	if r == 0 {
		i = q
		goto a
	}
	if h < 0 {
		i = q
		goto a
	}
	if r <= h {
		i = q
		goto a
	}
	if A != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	B = ad
v:
	ae = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	i = ae
a:
	m.StepsLeft = c
	return i
s:
	r = int32(uint32(p)>>15) & 127
	goto t
u:
	B = b + 12
	goto v
}
func Fn3289(m *base.Module, l0 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, v, w, x, y, z, g, A, j, B, C, D, E, F, G, H int32
	var k, I, l, J, f, K, n, o, L, N, b, O, p, q, r, P int32
	var s, Q, R, S, T, U, V, W, h, X, Y, Z int32
	var aa, ab, e, t, u, c int64
	i = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	e = l0
	j = i
	t = 0
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = i
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	f = j
	c = t
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(k == n) != 0 {
		goto g
	}
	b = f
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 20
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = aa
	j = A
	t = ab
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
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = c
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = d
	return 0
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
	if !(uint64(e+1073741824) <= 2147483647) {
		u = e >> 63
		J = *(*int32)(unsafe.Add(a, _consts[5]))
		f = J
		c = u ^ e - u
		goto f
	}
	l = 1
	m.StepsLeft = d
	return base.I32_wrap_i64(e)<<(uint(l)%32) | l
g:
	o = 1
	m.StepsLeft = d - 1
	L = Fn3252(m, f, 2, o)
	a = m.M
	d = m.StepsLeft
	N = m.G1
	if N == o {
		goto j
	}
	b = L
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&16384 != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int64)(unsafe.Add(a, uint32(P))) = c
	if 4294967296 <= uint64(c) {
		goto l
	}
	s = base.B2i32(base.I32_wrap_i64(c) != 0)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
n:
	if e < 0 {
		goto o
	}
p:
	m.StepsLeft = d
	return b
k:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = c
	if base.I32_wrap_i64(c) != 0 {
		goto q
	}
	q = 0
r:
	if 4294967296 <= uint64(c) {
		goto s
	}
	r = q
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = p&-16744449 | r
	goto n
q:
	q = 32768
	goto r
s:
	r = 65536
	goto t
l:
	s = 2
	goto m
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q & -8193
	goto p
}
func Fn3350(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, b, V, W, t, u, X, Y, Z, h, v, aV, w, aa, ab, ac int32
	var ad, i, d, j, ae, af, ag, ah, ai, x, y, f, k, l, n, aj int32
	var z, A, B, ak, C, al, D, E, F, am, an, ao, ap, e, G, H int32
	var aq, ar, I, J, aW, as, at, K, au, L, av, N, o, p, aX, O int32
	var aY, aw, aZ, ax, a0, ay, az, q, aA, aB, r, aC, P, Q int32
	var a1, a2, aD, aE, R, a3, a4, aF, aG, aH, aI, aJ, aK, a5, S, aL int64
	var a6, a7, aM, a8, a9, aN, aO, T, aP, ba, bb, aQ, s, aR, bc, aS int64
	var aT, U, aU int64
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 2
	W = b << (uint(V) % 32)
	t = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	Y = 1
	if uint32(b) <= uint32(Y) {
		goto g
	}
	Z = b
h:
	h = X
	v = u + (X<<(uint(V)%32) - W) - t
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aV != 0 {
		goto j
	}
	w = u + h<<2
	aa = w - 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+W-t)))
	if ab == ac {
		i = -1
		goto c
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(w-8))))
	a2 = base.I64_div_u_s(a1|base.I64_extend_i32_u(ab)<<32, base.I64_extend_i32_u(ac))
	ad = base.I32_wrap_i64(a2)
	if ad != 0 {
		i = ad
		goto c
	}
	P = 0
d:
	Q = h - 1
	*(*int32)(unsafe.Add(a, uint32(u+Q<<2))) = P
	if uint32(b) < uint32(Q) {
		h = Q
		v = v - 4
		goto i
	}
	m.StepsLeft = c
	return 0
g:
	Z = Y
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = h
	m.StepsLeft = c
	return 0
c:
	d = w + (b^-1)<<2
	aD = 0
	j = 0
	ae = Z
	aE = aD
	R = aD
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = j + v
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(af))))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(j+g))))
	aF = a4*base.I64_extend_i32_u(i) + aE
	aG = aF & 4294967295
	aH = a3 + (R - aG)
	if R != aG {
		goto l
	}
m:
	aI = 32
	aJ = int64(uint64(aF) >> (uint(aI) % 64))
	aK = aH >> (uint(aI) % 64)
	ag = ae - 1
	if ag != 0 {
		j = j + 4
		ae = ag
		aE = aJ
		R = aK
		goto k
	}
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	if aK-aJ == 0-a5 {
		P = i
		goto d
	}
	ah = i
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = ah - 1
	x = 0
	if uint32(b) <= uint32(b) {
		goto o
	}
	y = g
	f = d
p:
	S = base.I64_extend_i32_u(x)
	if b == 0 {
		s = S
		goto e
	}
	if b != 1 {
		goto q
	}
	ak = x
	aP = S
r:
	C = ak << 2
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(C+f))))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(y+C))))
	aQ = ba + (aP + bb)
	*(*uint32)(unsafe.Add(a, uint32(d+C))) = uint32(aQ)
	s = int64(uint64(aQ) >> 32)
e:
	if uint32(b) < uint32(b) {
		goto s
	}
	U = s
t:
	if uint32(b) < uint32(b) {
		goto u
	}
	aU = U
v:
	r = base.B2i32(aU != 0)
a:
	aC = r
w:
	if aC == 0 {
		ah = ai
		goto n
	}
	P = ai
	goto d
l:
	*(*uint32)(unsafe.Add(a, uint32(af))) = uint32(aH)
	goto m
o:
	y = d
	f = g
	goto p
q:
	k = y
	l = d
	n = f
	aj = x
	aL = S
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	aM = a6 + (aL + a7)
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aM)
	z = 4
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(n+z))))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(k+z))))
	aN = 32
	aO = a8 + (a9 + int64(uint64(aM)>>(uint(aN)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l+z))) = uint32(aO)
	T = int64(uint64(aO) >> (uint(aN) % 64))
	A = 8
	B = aj + 2
	if b&-2 != B {
		k = k + A
		l = l + A
		n = n + A
		aj = B
		aL = T
		goto x
	}
	if b&1 == 0 {
		s = T
		goto e
	}
	ak = B
	aP = T
	goto r
b:
	G = 0
	if base.B2i32(d == f)&base.B2i32(b == b) != 0 {
		r = G
		goto a
	}
	if uint32(e) < uint32(b) {
		goto y
	}
	q = e
z:
	if uint32(b) <= uint32(q) {
		r = G
		goto a
	}
	aA = (b - q) << 2
	if aA == 0 {
		r = G
		goto a
	}
	aB = 0
	base.MemoryFill(m, d+q<<2, aB, aA)
	aC = aB
	goto w
s:
	al = b << 2
	D = f + al
	E = d + al
	F = b
	aR = s
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aR == 0 {
		e = F
		goto b
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aS = bc + 1
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(aS)
	am = 4
	aT = int64(uint64(aS) >> 32)
	an = F + 1
	if b != an {
		D = D + am
		E = E + am
		F = an
		aR = aT
		goto A
	}
	U = aT
	goto t
u:
	if U == 0 {
		e = b
		goto b
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = ao
	ap = b + ao
	if ap != b {
		e = ap
		goto b
	}
	aU = 0
	goto v
y:
	H = (b - e) & 3
	if H != 0 {
		goto B
	}
	K = e
C:
	if uint32(e-b) <= 4294967292 {
		goto D
	}
f:
	q = b
	goto z
B:
	aq = e << 2
	ar = H
	I = f + aq
	J = d + aq
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aW
	as = 4
	at = ar - 1
	if at != 0 {
		ar = at
		I = I + as
		J = J + as
		goto E
	}
	K = H + e
	goto C
D:
	au = K << 2
	L = d
	av = b - K
	N = f
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = L + au
	p = au + N
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	O = 4
	aY = *(*int32)(unsafe.Add(a, uint32(p+O)))
	*(*int32)(unsafe.Add(a, uint32(o+O))) = aY
	aw = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(p+aw)))
	*(*int32)(unsafe.Add(a, uint32(o+aw))) = aZ
	ax = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(p+ax)))
	*(*int32)(unsafe.Add(a, uint32(o+ax))) = a0
	ay = 16
	az = av - O
	if az != 0 {
		L = L + ay
		av = az
		N = N + ay
		goto F
	}
	goto f
	goto f
}
func Fn3514(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, B, af, ag, b, C, ah, ai, aj, ak, al int32
	var am, an, D, ao, E, ap, aq, ar, as, k, F, at, e, G, au, av int32
	var t, u, aw, H, l, ax, ay, az, aA, aB, g, aC, aD, aE, aF, aG int32
	var f, n, I, J, K, aH, aI, aJ, aK, aL, aM, aN, v, aO, aP, d int32
	var L, h, o, p, aQ, N, aR, aS, i, aT, w, aU, x, q, aV, aW int32
	var O, r, P, aX, y, aY, aZ, z, a0, Q, R, S, a1, T, U, V int32
	var a2, a3, a4, a5, a6, a7, j, a8, a9, ba, W, bb, X, bc, Y, A int32
	var bd, be, bf, bg, bh, bi, bj, Z, bk, bl, bm int32
	var bn float64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto g
	}
	b = l0
	C = s
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	D = s
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	k = C
	F = s
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	u = k
n:
	aw = m.G1
	H = 0
	if base.B2i32(aw == H)|base.B2i32(D == H) != 0 {
		goto o
	}
	X = b
p:
	bc = m.G1
	if bc != 0 {
		goto q
	}
	Y = base.B2i32(X != 0)
r:
	A = Y
c:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = af
	C = ag
	goto h
t:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	m.StepsLeft = c
	return 0
i:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	D = an
	goto j
k:
	if b&1 == 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return base.B2i32(b == 1)
b:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	k = as & 32
	F = E
	goto l
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aq&31 - 4 {
	case 0:
		goto x
	default:
		goto b
	case 11:
		goto y
	}
u:
	E = b & 2
	if b == 0 {
		goto b
	}
	if E != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap&31 != 10 {
		goto w
	}
	goto v
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return base.B2i32(ar == 1)
x:
	bn = *(*float64)(unsafe.Add(a, uint32(b+12)))
	m.StepsLeft = c
	return base.F64_eq(bn, float64(0))
m:
	if k != 0 {
		t = k
		goto d
	}
	e = 0
	if base.B2i32(F == e) == base.B2i32(b == e) {
		A = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	if G == au {
		t = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	if av == G {
		A = e
		goto c
	}
	t = e
d:
	u = t
	goto n
o:
	l = 0
	ax = m.G1
	if ax == 2 {
		goto z
	}
	f = b
	n = 1
	I = l
	J = l
	K = l
A:
	aH = m.G1
	if aH == 2 {
		goto B
	}
	v = l
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	h = I
	o = J
	p = K
E:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(v == N) != 0 {
		goto F
	}
	i = o
G:
	aT = m.G1
	if aT != 0 {
		goto H
	}
	w = base.B2i32(i == 0)
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	P = i
K:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(v == 1) != 0 {
		goto L
	}
	z = f
M:
	a0 = m.G1
	if a0 != 0 {
		goto N
	}
	if z&-3 != 0 {
		goto O
	}
	Q = 0
P:
	R = Q
Q:
	S = R
R:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = m.G1
	if bb == 1 {
		goto t
	}
	X = W
	goto p
z:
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
	f = aC
	n = aG
	I = aD
	J = aE
	K = aF
	goto A
f:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	W = 0
	goto e
B:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	v = aN
	goto C
D:
	aP = m.G0
	d = aP - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 303130
	h = d
	o = L
	p = d + 8
	goto E
F:
	m.StepsLeft = c - 1
	aR = Fn8624(m, o, f, 140, p)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		T = o
		U = p
		V = 0
		goto f
	}
	i = aR
	goto G
H:
	w = p
	goto I
J:
	if w != 0 {
		r = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if x == 0 {
		r = x
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV&15 != 1 {
		r = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aW != 3406 {
		r = q
		goto a
	}
	if f == n {
		goto T
	}
	O = 0
U:
	S = O
	goto R
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	P = r
	goto K
T:
	O = 6
	goto U
L:
	y = 1
	m.StepsLeft = c - 1
	aY = Fn8625(m, f, 140, y, h)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == y {
		T = P
		U = w
		V = y
		goto f
	}
	z = aY
	goto M
N:
	R = z
	goto Q
O:
	Q = 6
	goto P
S:
	m.G0 = h + 32
	W = S
	goto e
q:
	Y = u
	goto r
s:
	m.StepsLeft = c
	return A
}
func Fn3516(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, ae int32
	var l, af, x, ag, y, n, o, ah, p, ai, z, aj, ak, f, al, q int32
	var am, A, e, an, g, ao, ap, aq, ar, as, h, at, au, av, B, C int32
	var D, aw, ax, ay, az, aA, aB, aC, r, aD, aE, s, E, aF, i, j int32
	var t, aG, F, aH, aI, d, aJ, u, aK, aL, aM, G, aN, aO, H, I int32
	var J, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX, K, L, aY, N, aZ int32
	var O, P, a0, a1, a2, a3, a4, Q, a5, a6, a7, a8, a9 int32
	var ba, bb, v float64
	w = 0
	R = m.G1
	if R == 2 {
		goto g
	}
	c = l0
h:
	Y = m.G1
	if Y == 2 {
		goto i
	}
	l = w
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	x = c & 1
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
n:
	ai = m.G1
	z = 0
	if base.B2i32(ai == z)|base.B2i32(l == z) != 0 {
		goto o
	}
	f = c
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	q = f
r:
	am = m.G1
	if am == 0 {
		goto s
	}
	e = q
a:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
	N = e
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	c = X
	goto h
d:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + Q
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = O
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + Q
	m.StepsLeft = b
	return 0
i:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	l = ae
	goto j
k:
	x = w
	goto l
m:
	if x == 0 {
		goto w
	}
	n = int32(uint32(c) >> 31)
x:
	if n != 0 {
		e = n
		goto a
	}
	m.StepsLeft = b
	return 1
c:
	goto n
y:
	o = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if o&1 != 0 {
		goto z
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	p = base.B2i32(ah&32 == 0)
A:
	if p != 0 {
		e = p
		goto a
	}
	m.StepsLeft = b
	return 1
B:
	n = base.B2i32(y&8192 == 0)
	goto x
w:
	if c == 0 {
		goto c
	}
	if c&2 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y&31 - 4 {
	case 0:
		q = c
		goto r
	default:
		goto c
	case 6:
		goto B
	case 11:
		goto y
	}
z:
	p = int32(uint32(o) >> 31)
	goto A
o:
	m.StepsLeft = b - 1
	aj = Fn5881(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		O = c
		P = 0
		goto d
	}
	f = aj
	goto p
q:
	if f != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b
	return 1
s:
	ba = *(*float64)(unsafe.Add(a, uint32(q+12)))
	A = base.F64_lt(ba, float64(0))
	if A != 0 {
		e = A
		goto a
	}
	m.StepsLeft = b
	return 1
t:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto C
	}
	v = float64(3.141592653589793)
	B = g
	C = g
	D = g
D:
	aw = m.G1
	if aw == 2 {
		goto E
	}
	r = g
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	i = B
	j = C
	t = D
H:
	aG = m.G1
	F = 0
	if base.B2i32(aG == F)|base.B2i32(r == F) != 0 {
		goto I
	}
	d = i
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
	u = j
L:
	aK = m.G1
	if aK == 0 {
		goto M
	}
N:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto O
	}
b:
	aO = m.G1
	if aO == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 1
	aY = m.G1
	if aY == L {
		O = e
		P = L
		goto d
	}
	N = K
	goto u
C:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	bb = *(*float64)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = bb
	B = av
	C = at
	D = au
	goto D
f:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	K = 0
	goto e
E:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto F
G:
	aE = m.G0
	s = aE - 16
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	aF = *(*int32)(unsafe.Add(a, _consts[26]))
	i = E
	j = aF
	t = s
	goto H
I:
	m.StepsLeft = b - 1
	aH = Fn4462(m, i, j, 4, 20)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		H = i
		I = j
		J = 0
		goto f
	}
	d = aH
	goto J
K:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = v
	u = base.B2i32(d == 0)
	goto L
M:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aL&8 != 0 {
		goto b
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	G = 1
	aN = m.G1
	if aN == G {
		H = d
		I = u
		J = G
		goto f
	}
	goto b
P:
	m.G0 = t + 16
	K = d
	goto e
v:
	m.StepsLeft = b
	return N
}
func Fn3663(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, a6, a7, a8, a9, ba, O, bb, bc, bd, i, at, P, be, bf, bg int32
	var bh, bi, bj, bk, j, bl, bm, au, Q, av, bn, bo, t, bp, bq, R int32
	var aw, br, ax, bs, bt, u, ay, az, bu, aA, v, S, bv, aB, w, bw int32
	var bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, x, T, U, V, W int32
	var aC, bH, bI, bJ, bK, bL, bM, bN, aD, bO, bP, X, bQ, aE, bR, bS int32
	var aF, bT, bU, bV, bW, bX, bY, bZ, g, b0, b1, b2, aG, b3, Y, b4 int32
	var k, Z, y, b5, h, b6, b7, b8, b9, ca, l, cb, cc, cd, ce, cf int32
	var aH, aI, aJ, aa, z, cg, ch, ci, cj, ck, cl, cm, A, cn, co, aK int32
	var cp, cq, n, B, C, cr, aL, cs, aM, ct, cu, ab, cv, D, cw, aN int32
	var E, cx, cy, aO, cz, o, cA, aP, aQ, ac, ad, cB, cC, cD, aR, cE int32
	var aS, cF, ae, af, ag, ah, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var aT, aU, cP, q, cQ, cR, cS, ai, aV, cT, aj, cU, ak, cV, cW, cX int32
	var cY, cZ, c, c0, c1, c2, c3, c4, c5, c6, al, am, an, F, aW, G int32
	var H, c7, c8, c9, da, db, dc, dd, ao, de, df, d, aX, ap, r, dg int32
	var aY, aZ, dh, di, s, dj, dk, a0, aq, ar, dl, dm, a1, dn, do, a2 int32
	var a3, a4, a5, dp, dq, dr, ds, dt, du, e, dv, dw, dx, dy, dz, I int32
	var J, K, L, dA, dB, dC, dD, dE, dF, as, dG, dH, dI int32
	_ = dm
	N = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	i = l0
	at = N
	P = N
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	j = N
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	t = at
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	v = t
	S = P
n:
	bv = m.G1
	aB = 0
	if base.B2i32(bv == aB)|base.B2i32(j == aB) != 0 {
		goto o
	}
	Y = i
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	k = Y
	Z = v
	y = S
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = Z
t:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	ai = y
v:
	if ai != 0 {
		goto w
	}
	aV = 0
x:
	cT = m.G1
	if cT != 0 {
		goto y
	}
	aj = aV
z:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = bb
	at = bd
	P = bc
	goto h
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = L
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = I
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = K
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto j
k:
	bm = m.G0
	au = 16
	Q = bm - au
	m.G0 = Q
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn8588(m, bn)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + au
	t = base.B2i32(bo != 0)
	goto l
m:
	if t != 0 {
		k = i
		Z = t
		y = P
		goto r
	}
	bq = m.G0
	R = bq - 16
	m.G0 = R
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn8605(m, br)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto D
	}
	u = 0
E:
	m.G0 = R + 16
	ay = 0
	az = base.B2i32(u&1 == ay)
	if az == ay {
		goto F
	}
	m.StepsLeft = b - 1
	bu = Fn7945(m, u)
	a = m.M
	b = m.StepsLeft
	aA = bu
G:
	v = aA
	S = az
	goto n
D:
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	u = bt
	goto E
F:
	aA = u<<8 | 14
	goto G
o:
	w = 0
	bw = m.G1
	if bw == 2 {
		goto H
	}
	x = i
	T = v
	U = w
	V = w
	W = 1976
	aC = w
I:
	bH = m.G1
	if bH == 2 {
		goto J
	}
	aD = w
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	X = aC
M:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(aD == aE) != 0 {
		goto N
	}
	aF = x
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		I = i
		J = v
		K = S
		L = 0
		goto a
	}
	Y = aG
	goto p
H:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = bB
	T = bC
	U = bD
	V = bE
	W = bF
	aC = bG
	goto I
Q:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aG = 0
	goto c
J:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aD = bN
	goto K
L:
	m.StepsLeft = b - 1
	bP = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	X = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn3843(m, x, T, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Q
	}
	aF = bR
	goto O
P:
	aG = aF
	goto c
q:
	m.StepsLeft = b
	return Y
s:
	h = 0
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	aH = h
	aI = h
	aJ = h
	aa = h
	z = h
S:
	cg = m.G1
	if cg == 2 {
		goto T
	}
	A = h
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	n = aH
	B = aI
	C = aJ
W:
	cr = m.G1
	if B != 0 {
		goto X
	}
	aL = 1
Y:
	if aL != 0 {
		goto Z
	}
	D = n
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	E = B
ac:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(A == 1) != 0 {
		goto ad
	}
	o = D
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	ac = E
	ad = z
ag:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 2) != 0 {
		goto ah
	}
	aR = aa
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
ak:
	aS = o
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cP = m.G1
	if cP == aU {
		I = k
		J = Z
		K = y
		L = aU
		goto a
	}
	q = aT
	goto t
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = cb
	aI = cc
	aJ = cd
	aa = cf
	z = ce
	goto S
b:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ah
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aT = 0
	goto d
T:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto U
V:
	co = m.G0
	aK = co - 16
	m.G0 = aK
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	cq = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	n = cp
	B = base.B2i32(cq == 0)
	C = aK
	goto W
X:
	aL = cr
	goto Y
Z:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(A == aM) != 0 {
		goto an
	}
	ab = n
ao:
	cv = m.G1
	if cv == 0 {
		aS = ab
		goto al
	}
	D = ab
	goto aa
an:
	m.StepsLeft = b - 1
	ct = Fn4463(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ae = n
		af = B
		ag = z
		ah = 0
		goto b
	}
	ab = ct
	goto ao
ab:
	aN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn4462(m, E, D, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cz = m.G1
	if cz == aO {
		ae = D
		af = E
		ag = z
		ah = aO
		goto b
	}
	o = cy
	goto ae
af:
	aP = o + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = o + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	ac = aP
	ad = aQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cC = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ae = o
		af = ac
		ag = ad
		ah = 2
		goto b
	}
	aR = cC
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR
	goto ak
am:
	m.G0 = C + 16
	aT = aS
	goto d
u:
	m.StepsLeft = b - 1
	cR = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		I = k
		J = q
		K = y
		L = 2
		goto a
	}
	ai = cR
	goto v
w:
	aV = 2
	goto x
y:
	aj = ai
	goto z
A:
	ak = 0
	cV = m.G1
	if cV == 2 {
		goto ap
	}
	al = k
	am = 1988
	an = q
	F = aj
	aW = ak
	G = ak
	H = 3169
aq:
	c7 = m.G1
	if c7 == 2 {
		goto ar
	}
	ao = ak
as:
	de = m.G1
	if de == 0 {
		goto at
	}
	ap = al
	r = aW
au:
	dg = m.G1
	aY = 0
	if base.B2i32(dg == aY)|base.B2i32(ao == aY) != 0 {
		goto av
	}
	s = G
aw:
	dj = m.G1
	if dj == 0 {
		goto ax
	}
	aq = ap
	ar = H
ay:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ao == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		I = k
		J = q
		K = aj
		L = 3
		goto a
	}
	goto B
ap:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = c0
	am = c3
	an = c4
	F = c5
	aW = c6
	G = c2
	H = c1
	goto aq
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 28
	goto e
ar:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ao = dd
	goto as
at:
	df = m.G0
	d = df - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	aX = F & 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	ap = aX
	r = d
	goto au
av:
	aZ = 0
	m.StepsLeft = b - 1
	dh = Fn6413(m, am, an, aZ, -1)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a2 = ap
		a3 = G
		a4 = H
		a5 = aZ
		goto f
	}
	s = dh
	goto aw
ax:
	if F&2 != 0 {
		goto aC
	}
aD:
	a0 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a0
	aq = r + 8
	ar = a0
	goto ay
aC:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dk | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dm = Fn8784(m, 4743, aq, s, ar)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dn = m.G1
	if dn == a1 {
		a2 = aq
		a3 = s
		a4 = ar
		a5 = a1
		goto f
	}
	goto aA
aB:
	m.G0 = r + 32
	goto e
C:
	m.StepsLeft = b
	return q
}
func Fn3666(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, a6, a7, a8, a9, ba, O, bb, bc, bd, i, at, P, be, bf, bg int32
	var bh, bi, bj, bk, j, bl, bm, au, Q, av, bn, bo, t, bp, bq, R int32
	var aw, br, ax, bs, bt, u, ay, az, bu, aA, v, S, bv, aB, w, bw int32
	var bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, x, T, U, V, W int32
	var aC, bH, bI, bJ, bK, bL, bM, bN, aD, bO, bP, X, bQ, aE, bR, bS int32
	var aF, bT, bU, bV, bW, bX, bY, bZ, g, b0, b1, b2, aG, b3, Y, b4 int32
	var k, Z, y, b5, h, b6, b7, b8, b9, ca, l, cb, cc, cd, ce, cf int32
	var aH, aI, aJ, aa, z, cg, ch, ci, cj, ck, cl, cm, A, cn, co, aK int32
	var cp, cq, n, B, C, cr, aL, cs, aM, ct, cu, ab, cv, D, cw, aN int32
	var E, cx, cy, aO, cz, o, cA, aP, aQ, ac, ad, cB, cC, cD, aR, cE int32
	var aS, cF, ae, af, ag, ah, cG, cH, cI, cJ, cK, cL, p, cM, cN, cO int32
	var aT, aU, cP, q, cQ, cR, cS, ai, aV, cT, aj, cU, ak, cV, cW, cX int32
	var cY, cZ, c, c0, c1, c2, c3, c4, c5, c6, al, am, an, F, aW, G int32
	var H, c7, c8, c9, da, db, dc, dd, ao, de, df, d, aX, ap, r, dg int32
	var aY, aZ, dh, di, s, dj, dk, a0, aq, ar, dl, dm, a1, dn, do, a2 int32
	var a3, a4, a5, dp, dq, dr, ds, dt, du, e, dv, dw, dx, dy, dz, I int32
	var J, K, L, dA, dB, dC, dD, dE, dF, as, dG, dH, dI int32
	_ = dm
	N = 0
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	i = l0
	at = N
	P = N
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	j = N
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	t = at
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	v = t
	S = P
n:
	bv = m.G1
	aB = 0
	if base.B2i32(bv == aB)|base.B2i32(j == aB) != 0 {
		goto o
	}
	Y = i
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	k = Y
	Z = v
	y = S
r:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	q = Z
t:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	ai = y
v:
	if ai != 0 {
		goto w
	}
	aV = 0
x:
	cT = m.G1
	if cT != 0 {
		goto y
	}
	aj = aV
z:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = bb
	at = bd
	P = bc
	goto h
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = L
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = I
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = K
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto j
k:
	bm = m.G0
	au = 16
	Q = bm - au
	m.G0 = Q
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn8588(m, bn)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + au
	t = base.B2i32(bo != 0)
	goto l
m:
	if t != 0 {
		k = i
		Z = t
		y = P
		goto r
	}
	bq = m.G0
	R = bq - 16
	m.G0 = R
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn8605(m, br)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto D
	}
	u = 0
E:
	m.G0 = R + 16
	ay = 0
	az = base.B2i32(u&1 == ay)
	if az == ay {
		goto F
	}
	m.StepsLeft = b - 1
	bu = Fn7945(m, u)
	a = m.M
	b = m.StepsLeft
	aA = bu
G:
	v = aA
	S = az
	goto n
D:
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	u = bt
	goto E
F:
	aA = u<<8 | 14
	goto G
o:
	w = 0
	bw = m.G1
	if bw == 2 {
		goto H
	}
	x = i
	T = v
	U = w
	V = w
	W = 1976
	aC = w
I:
	bH = m.G1
	if bH == 2 {
		goto J
	}
	aD = w
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	X = aC
M:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(aD == aE) != 0 {
		goto N
	}
	aF = x
O:
	bT = m.G1
	if bT == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		I = i
		J = v
		K = S
		L = 0
		goto a
	}
	Y = aG
	goto p
H:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = bB
	T = bC
	U = bD
	V = bE
	W = bF
	aC = bG
	goto I
Q:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = X
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aG = 0
	goto c
J:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aD = bN
	goto K
L:
	m.StepsLeft = b - 1
	bP = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	X = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn3843(m, x, T, U, V, W, X)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto Q
	}
	aF = bR
	goto O
P:
	aG = aF
	goto c
q:
	m.StepsLeft = b
	return Y
s:
	h = 0
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	aH = h
	aI = h
	aJ = h
	aa = h
	z = h
S:
	cg = m.G1
	if cg == 2 {
		goto T
	}
	A = h
U:
	cn = m.G1
	if cn == 0 {
		goto V
	}
	n = aH
	B = aI
	C = aJ
W:
	cr = m.G1
	if B != 0 {
		goto X
	}
	aL = 1
Y:
	if aL != 0 {
		goto Z
	}
	D = n
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	E = B
ac:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(A == 1) != 0 {
		goto ad
	}
	o = D
ae:
	cA = m.G1
	if cA == 0 {
		goto af
	}
	ac = E
	ad = z
ag:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(A == 2) != 0 {
		goto ah
	}
	aR = aa
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
ak:
	aS = o
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aU = 1
	cP = m.G1
	if cP == aU {
		I = k
		J = Z
		K = y
		L = aU
		goto a
	}
	q = aT
	goto t
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = cb
	aI = cc
	aJ = cd
	aa = cf
	z = ce
	goto S
b:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ah
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aT = 0
	goto d
T:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	A = cm
	goto U
V:
	co = m.G0
	aK = co - 16
	m.G0 = aK
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	cq = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	n = cp
	B = base.B2i32(cq == 0)
	C = aK
	goto W
X:
	aL = cr
	goto Y
Z:
	cs = m.G1
	aM = 0
	if base.B2i32(cs == aM)|base.B2i32(A == aM) != 0 {
		goto an
	}
	ab = n
ao:
	cv = m.G1
	if cv == 0 {
		aS = ab
		goto al
	}
	D = ab
	goto aa
an:
	m.StepsLeft = b - 1
	ct = Fn4463(m, n, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ae = n
		af = B
		ag = z
		ah = 0
		goto b
	}
	ab = ct
	goto ao
ab:
	aN = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn4462(m, E, D, 7, 24)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cz = m.G1
	if cz == aO {
		ae = D
		af = E
		ag = z
		ah = aO
		goto b
	}
	o = cy
	goto ae
af:
	aP = o + 20
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = o + 12
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 0
	ac = aP
	ad = aQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cC = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ae = o
		af = ac
		ag = ad
		ah = 2
		goto b
	}
	aR = cC
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR
	goto ak
am:
	m.G0 = C + 16
	aT = aS
	goto d
u:
	m.StepsLeft = b - 1
	cR = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		I = k
		J = q
		K = y
		L = 2
		goto a
	}
	ai = cR
	goto v
w:
	aV = 2
	goto x
y:
	aj = ai
	goto z
A:
	ak = 0
	cV = m.G1
	if cV == 2 {
		goto ap
	}
	al = k
	am = 1991
	an = q
	F = aj
	aW = ak
	G = ak
	H = 3169
aq:
	c7 = m.G1
	if c7 == 2 {
		goto ar
	}
	ao = ak
as:
	de = m.G1
	if de == 0 {
		goto at
	}
	ap = al
	r = aW
au:
	dg = m.G1
	aY = 0
	if base.B2i32(dg == aY)|base.B2i32(ao == aY) != 0 {
		goto av
	}
	s = G
aw:
	dj = m.G1
	if dj == 0 {
		goto ax
	}
	aq = ap
	ar = H
ay:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ao == 1) != 0 {
		goto az
	}
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		I = k
		J = q
		K = aj
		L = 3
		goto a
	}
	goto B
ap:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = c0
	am = c3
	an = c4
	F = c5
	aW = c6
	G = c2
	H = c1
	goto aq
f:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a5
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 28
	goto e
ar:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ao = dd
	goto as
at:
	df = m.G0
	d = df - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	aX = F & 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX
	ap = aX
	r = d
	goto au
av:
	aZ = 0
	m.StepsLeft = b - 1
	dh = Fn6413(m, am, an, aZ, -1)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a2 = ap
		a3 = G
		a4 = H
		a5 = aZ
		goto f
	}
	s = dh
	goto aw
ax:
	if F&2 != 0 {
		goto aC
	}
aD:
	a0 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a0
	aq = r + 8
	ar = a0
	goto ay
aC:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dk | 262144
	goto aD
az:
	m.StepsLeft = b - 1
	dm = Fn8784(m, 4743, aq, s, ar)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dn = m.G1
	if dn == a1 {
		a2 = aq
		a3 = s
		a4 = ar
		a5 = a1
		goto f
	}
	goto aA
aB:
	m.G0 = r + 32
	goto e
C:
	m.StepsLeft = b
	return q
}
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, e, Z, aa, ab, ac, ad, D, g, h, i, E int32
	var ae, af, ag, ah, ai, aj, ak, j, al, F, am, u, k, an, ao, l int32
	var n, ap, aq, o, ar, G, as, at, H, au, v, av, w, aw, ax, ay int32
	var az, aA, p, aB, aC, aD, aE, d, q, I, x, aF, aG, aH, aI, aJ int32
	var aK, aL, y, aM, aN, r, aO, J, aP, aQ, c, aR, z, aS, aT, K int32
	var aU, aV, L, aW, N, O, P, aX, aY, aZ, a0, a1, a2, s, a3, a4 int32
	var a5, A, Q, a6, R, t, a7, a8, a9, S, ba, T, bb, B, C, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	U = m.G1
	if U == 2 {
		goto e
	}
	D = l0
	g = l1
	h = l2
	i = l3
	E = l4
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	j = 0
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	u = D
	k = E
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	l = u
	n = g
l:
	ap = m.G1
	if ap == 0 {
		goto m
	}
	o = l
n:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(j == G) != 0 {
		goto o
	}
	H = o
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	v = H
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	R = v
t:
	t = R
u:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	S = t
w:
	ba = m.G1
	if ba == 0 {
		goto x
	}
	T = S
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = Z
	g = aa
	h = ab
	i = ac
	E = ad
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = C
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 20
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	j = ak
	goto h
i:
	F = g + 12
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	u = F
	k = am
	goto j
k:
	if k != 0 {
		T = u
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = 2
	n = ao
	goto l
m:
	switch h {
	case 0:
		t = l
		goto u
	case 1:
	default:
		v = l
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	o = aq
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn3077(m, n, o)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		B = o
		C = 0
		goto a
	}
	H = as
	goto p
q:
	m.StepsLeft = b
	return 2
s:
	w = 0
	aw = m.G1
	if aw == 2 {
		goto A
	}
	d = h
	q = i
	I = w
	x = w
B:
	aF = m.G1
	if aF == 2 {
		goto C
	}
	y = w
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	r = I
F:
	aO = m.G1
	J = 0
	if base.B2i32(aO == J)|base.B2i32(y == J) != 0 {
		goto G
	}
	c = r
H:
	aR = m.G1
	if aR != 0 {
		goto I
	}
	z = base.B2i32(d <= 0)
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
L:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(y == 1) != 0 {
		goto M
	}
N:
	aV = m.G1
	if aV == 0 {
		goto O
	}
b:
	aW = m.G1
	if aW == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	a6 = m.G1
	if a6 == Q {
		B = v
		C = Q
		goto a
	}
	R = A
	goto t
A:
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
	d = aB
	q = aE
	I = aC
	x = aD
	goto B
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	A = 0
	goto c
C:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	y = aL
	goto D
E:
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	r = aN
	goto F
G:
	m.StepsLeft = b - 1
	aP = Fn3063(m, r, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		N = r
		O = x
		P = 0
		goto d
	}
	c = aP
	goto H
I:
	z = x
	goto J
K:
	if z != 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, q, c)
	a = m.M
	b = m.StepsLeft
	K = 1
	aU = m.G1
	if aU == K {
		N = c
		O = z
		P = K
		goto d
	}
	goto N
O:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L&-4161537 | d<<15
	A = c
	goto c
P:
	A = c
	goto c
v:
	m.StepsLeft = b - 1
	a8 = Fn3077(m, n, t)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		B = t
		C = 2
		goto a
	}
	S = a8
	goto w
x:
	m.StepsLeft = b
	return 2
z:
	*(*int32)(unsafe.Add(a, uint32(T))) = k - 1
	m.StepsLeft = b
	return 2
}
func Fn3868(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, h, ai, aj, ak, al, d, H, I, J, am int32
	var an, ao, ap, aq, ar, as, i, at, au, av, K, p, L, aw, ax, ay int32
	var j, q, r, az, N, s, aA, aB, aC, aD, aE, e, aF, aG, aH, aI int32
	var aJ, t, u, k, O, P, aK, aL, aM, aN, aO, aP, aQ, Q, aR, aS int32
	var v, R, aT, aU, aV, w, x, aW, S, aX, aY, T, aZ, a0, a1, a2 int32
	var a3, a4, a5, f, a6, a7, a8, U, a9, c, ba, V, bb, bc, W, bd int32
	var X, be, Y, bf, l, bg, bh, y, bi, Z, bj, bk, bl, bm, bn, z int32
	var bo, bp, bq, n, A, B, br, bs, bt, bu, bv, bw, bx, C, by, aa int32
	var bz, bA, bB, ab, bC, bD, ac, bE, bF, bG, bH, bI, bJ, D, bK, bL int32
	var bM, bN, bO, E, F, G, bP, bQ, bR, bS, bT, bU, o, bV, bW, bX int32
	_ = bB
	g = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	d = l0
	H = g
	I = g
	J = g
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	i = g
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	j = H
	q = I
	r = J
j:
	az = m.G1
	N = 0
	if base.B2i32(az == N)|base.B2i32(i == N) != 0 {
		goto k
	}
	c = j
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
n:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	l = c
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	y = d
r:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	bO = m.G1
	if bO == 0 {
		goto u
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
	h = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ai
	H = al
	I = aj
	J = ak
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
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
	i = as
	goto h
i:
	au = *(*int32)(unsafe.Add(a, _consts[27]))
	av = m.G0
	K = 16
	p = av - K
	m.G0 = p
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	ax = Fn8587(m, aw)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + K
	ay = *(*int32)(unsafe.Add(a, _consts[28]))
	j = ay
	q = au
	r = ax
	goto j
k:
	s = 0
	aA = m.G1
	if aA == 2 {
		goto v
	}
	t = j
	u = 48
	k = 17966032
	O = s
	P = s
w:
	aK = m.G1
	if aK == 2 {
		goto x
	}
	Q = s
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	w = O
	x = P
A:
	aW = m.G1
	S = 0
	if base.B2i32(aW == S)|base.B2i32(Q == S) != 0 {
		goto B
	}
	T = k
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		E = d
		F = j
		G = 0
		goto a
	}
	c = U
	goto l
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aF
	u = aG
	k = aH
	O = aJ
	P = aI
	goto w
E:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	U = 0
	goto b
x:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = aQ
	goto y
z:
	aS = m.G0
	v = aS - 16
	m.G0 = v
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	aT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	w = aV
	x = v
	goto A
B:
	m.StepsLeft = b - 1
	aX = Fn4474(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto E
	}
	T = aX
	goto C
D:
	m.G0 = x + 16
	U = T
	goto b
m:
	V = c + 20
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bb&1 != 0 {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bc
G:
	*(*int32)(unsafe.Add(a, uint32(W))) = 10
	goto n
F:
	W = V
	goto G
o:
	X = 0
	m.StepsLeft = b - 1
	be = Fn3845(m, c, d, q, X, X, 2171, 2, r)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		E = d
		F = c
		G = Y
		goto a
	}
	l = be
	goto p
q:
	bh = *(*int32)(unsafe.Add(a, _consts[29]))
	y = bh
	goto r
s:
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto H
	}
	n = l
	A = y
	B = Z
I:
	br = m.G1
	if br == 2 {
		goto J
	}
	C = Z
K:
	by = m.G1
	aa = 0
	if base.B2i32(by == aa)|base.B2i32(C == aa) != 0 {
		goto L
	}
M:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		E = y
		F = l
		G = 2
		goto a
	}
	goto t
H:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	n = bo
	A = bp
	B = bq
	goto I
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ac
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	goto c
J:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	C = bx
	goto K
L:
	m.StepsLeft = b - 1
	Fn8498(m, n)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ac = 0
		goto d
	}
	goto M
N:
	m.StepsLeft = b - 1
	bB = Fn8501(m, n, A, B)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bC = m.G1
	if bC == ab {
		ac = ab
		goto d
	}
	goto O
u:
	m.StepsLeft = b
	return l
}
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, Y, Z, aa, ab, i, ac, ad, ae, af, b, s, d, t, ag, ah int32
	var ai, aj, ak, al, am, e, an, ao, f, ap, u, aq, ar, H, j, as int32
	var v, I, at, au, w, J, av, aw, x, K, ax, ay, L, k, az, y int32
	var z, l, aA, A, g, aB, B, N, aC, aD, C, O, aE, aF, D, P int32
	var aG, aH, Q, n, aI, E, R, S, h, aJ, T, U, aK, aL, aM, aN int32
	var V, aO, W, F, aP, aQ, aR, G, aS, o, aT, aU, aV, p, q, aW int32
	var aX, aY, aZ, a0, a1, r, a2, a3, a4 int32
	_ = aK
	X = m.G1
	if X == 2 {
		goto i
	}
	b = l0
	s = l1
	d = l2
	t = l4
j:
	ag = m.G1
	if ag == 2 {
		goto k
	}
	e = 0
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	h = b
n:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(e == T) != 0 {
		goto o
	}
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	W = h
r:
	F = W
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	G = F
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	o = G
c:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	aV = m.G1
	if aV == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = ac
	s = ad
	d = ae
	t = af
	goto j
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = q
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = c
	return 0
k:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	e = am
	goto l
m:
	switch b {
	case 0:
		F = b
		goto s
	default:
	case 2:
		goto z
	}
	if b&255 != 14 {
		goto A
	}
B:
	f = 0
	ap = m.G0
	u = ap - 16
	if b == f {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq&31 != 20 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = ar
d:
	S = z
C:
	h = S
	goto n
z:
	l = 0
	aA = m.G0
	A = aA - 16
	if 174 < uint32(l3) {
		goto D
	}
	g = l3
E:
	if g == 0 {
		E = l
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB) <= uint32(g) {
		E = l
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	N = B + 20
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if aC&1 == 0 {
		goto F
	}
	C = N
G:
	O = int32(uint32(g) >> 9)
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aE) <= uint32(O) {
		n = l
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = *(*int32)(unsafe.Add(a, uint32(aF+O<<2)))
	if D == 0 {
		n = l
		goto f
	}
	P = D + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if aG&1 != 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aH
I:
	n = Q + g&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	if n == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n+4)))
	E = aI
e:
	R = E
K:
	S = R
	goto C
A:
	if b&3 != 0 {
		o = b
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao&31 != 20 {
		o = b
		goto c
	}
	goto B
b:
	if 44799 < uint32(b) {
		goto L
	}
	H = 8
M:
	j = int32(uint32(b) >> (uint(H) % 32))
	if j == 0 {
		y = f
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as) <= uint32(j) {
		y = f
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	I = v + 20
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if at&1 == 0 {
		goto N
	}
	w = I
O:
	J = int32(uint32(j) >> 9)
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(av) <= uint32(J) {
		k = f
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = *(*int32)(unsafe.Add(a, uint32(aw+J<<2)))
	if x == 0 {
		k = f
		goto h
	}
	K = x + 20
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if ax&1 != 0 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ay
Q:
	k = L + j&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	if k == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(k+4)))
	y = az
g:
	z = y
	goto d
L:
	H = 12
	goto M
N:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	w = au
	goto O
P:
	L = K
	goto Q
R:
	z = 0
	goto d
D:
	g = int32(uint32(l3) >> 4)
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	C = aD
	goto G
H:
	Q = P
	goto I
J:
	R = 0
	goto K
o:
	U = 1
	m.StepsLeft = c - 1
	aK = Fn7565(m, d, 16945813, U)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == U {
		p = h
		q = 0
		goto a
	}
	goto p
q:
	m.StepsLeft = c - 1
	aN = Fn7633(m, d, h)
	a = m.M
	c = m.StepsLeft
	V = 1
	aO = m.G1
	if aO == V {
		p = h
		q = V
		goto a
	}
	W = aN
	goto r
t:
	m.StepsLeft = c - 1
	aQ = Fn3949(m, s, d, t)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		p = F
		q = 2
		goto a
	}
	G = aQ
	goto u
v:
	m.StepsLeft = c
	return G
w:
	m.StepsLeft = c - 1
	Fn3996(m, o, 20)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		p = o
		q = 3
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4048(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, u, aB, aC, aD, c, v, w, aE, aF, aG int32
	var aH, aI, aJ, aK, f, aL, S, aM, aN, aO, aP, aQ, T, aR, aS, g int32
	var x, aT, aU, aV, aW, aX, aY, aZ, a0, U, a1, a2, V, a3, a4, a5 int32
	var a6, a7, a8, a9, W, ba, bb, bc, X, bd, h, be, i, bf, Y, d int32
	var bg, j, y, bh, k, bi, bj, bk, bl, bm, l, bn, bo, bp, bq, z int32
	var Z, aa, ab, br, bs, bt, bu, bv, bw, bx, A, by, bz, B, bA, n int32
	var o, C, p, bB, ac, bC, bD, q, bE, bF, ad, ae, bG, bH, af, bI int32
	var ag, ah, bJ, ai, aj, bK, bL, bM, bN, bO, bP, r, bQ, bR, bS, ak int32
	var al, bT, D, bU, E, F, bV, G, bW, bX, bY, bZ, b0, H, b1, b2 int32
	var b3, s, I, J, b4, b5, b6, b7, b8, b9, ca, K, cb, am, cc, cd int32
	var e, ce, cf, an, ao, cg, ch, ap, ci, aq, ar, cj, as, at, ck, cl int32
	var cm, cn, co, cp, L, cq, cr, cs, au, ct, av, cu, N, O, P, Q int32
	var cv, cw, cx, cy, cz, cA, R, cB, cC, cD int32
	t = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	c = l0
	v = t
	w = t
j:
	aE = m.G1
	if aE == 2 {
		goto k
	}
	f = t
l:
	aL = m.G1
	S = 0
	if base.B2i32(aL == S)|base.B2i32(f == S) != 0 {
		goto m
	}
	h = v
n:
	be = m.G1
	if be != 0 {
		goto o
	}
	i = base.B2i32(h != 2)
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	j = c
	y = h
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	D = j
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	E = D
	F = y
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	av = E
x:
	cu = m.G1
	if cu == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = aB
	v = aD
	w = aC
	goto j
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = Q
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	m.StepsLeft = b
	return 0
k:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto l
m:
	aM = m.G1
	if aM == 2 {
		goto z
	}
	g = c
	x = 3601
A:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto B
	}
	U = 0
C:
	if base.B2i32(aT == 0)|base.B2i32(U == 0) != 0 {
		goto D
	}
	V = g
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bd = m.G1
	if bd == 1 {
		N = c
		O = v
		P = w
		Q = 0
		goto b
	}
	h = X
	goto n
z:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g = aR
	x = aS
	goto A
G:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	X = 0
	goto c
B:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	U = a0
	goto C
D:
	m.StepsLeft = b - 1
	a1 = Fn8485(m, g, x, 2)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto G
	}
	V = a1
	goto E
F:
	X = V
	goto c
o:
	i = w
	goto p
q:
	if i != 0 {
		E = c
		F = h
		goto v
	}
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	d = c + 4
a:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	j = bg
	y = d
	goto r
d:
	switch c {
	case 0:
		d = 18725124
		goto a
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if c&1 != 0 {
		goto J
	}
	Y = 18726620
K:
	d = Y
	goto a
I:
	d = 18725120
	goto a
H:
	d = 18725116
	goto a
J:
	Y = 18725052
	goto K
s:
	k = 0
	bi = m.G1
	if bi == 2 {
		goto L
	}
	z = j
	Z = k
	aa = k
	ab = k
M:
	br = m.G1
	if br == 2 {
		goto N
	}
	A = k
O:
	by = m.G1
	if by == 0 {
		goto P
	}
	n = z
	o = Z
	C = aa
	p = ab
Q:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(A == ac) != 0 {
		goto R
	}
	q = n
S:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto T
	}
	ad = base.B2i32(q == 2)
U:
	if ad != 0 {
		goto V
	}
	ae = 1
W:
	if ae != 0 {
		goto X
	}
	ah = o
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = 1
	bT = m.G1
	if bT == al {
		N = j
		O = y
		P = i
		Q = al
		goto b
	}
	D = ak
	goto t
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	z = bn
	Z = bq
	aa = bo
	ab = bp
	goto M
f:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aj
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	ak = 0
	goto e
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = bx
	goto O
P:
	bz = m.G0
	B = bz - 16
	m.G0 = B
	m.StepsLeft = b - 1
	bA = Fn6056(m, z)
	a = m.M
	b = m.StepsLeft
	n = bA
	o = 2
	C = B
	p = B + 15
	goto Q
R:
	m.StepsLeft = b - 1
	bC = Fn8430(m, n, p, 4644)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ai = n
		aj = 0
		goto f
	}
	q = bC
	goto S
T:
	ad = p
	goto U
V:
	ae = bE
	goto W
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(A == 1) != 0 {
		goto aa
	}
	ag = o
ab:
	ah = ag
	goto Y
aa:
	m.StepsLeft = b - 1
	bH = Fn7560(m, q)
	a = m.M
	b = m.StepsLeft
	af = 1
	bI = m.G1
	if bI == af {
		ai = q
		aj = af
		goto f
	}
	ag = bH
	goto ab
Z:
	m.G0 = C + 16
	ak = ah
	goto e
u:
	m.StepsLeft = b
	return D
w:
	G = 0
	bW = m.G1
	if bW == 2 {
		goto ac
	}
	s = F
	I = G
	J = G
ad:
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	K = G
af:
	cb = m.G1
	am = 0
	if base.B2i32(cb == am)|base.B2i32(K == am) != 0 {
		goto ag
	}
	e = I
ah:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto ai
	}
	an = base.B2i32(e != 2)
aj:
	if an != 0 {
		goto ak
	}
	ao = 1
al:
	if ao != 0 {
		goto am
	}
	ar = e
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ct = m.G1
	if ct == 1 {
		N = E
		O = F
		P = i
		Q = 2
		goto b
	}
	av = au
	goto x
ac:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = b1
	I = b3
	J = b2
	goto ad
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = at
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = J
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	au = 0
	goto g
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	K = ca
	goto af
ag:
	m.StepsLeft = b - 1
	cc = Fn7618(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		as = I
		at = 0
		goto h
	}
	e = cc
	goto ah
ai:
	an = J
	goto aj
ak:
	ao = ce
	goto al
am:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(K == 1) != 0 {
		goto ap
	}
	aq = e
aq:
	ar = aq
	goto an
ap:
	m.StepsLeft = b - 1
	ch = Fn6094(m, s, 5, 16860765, 3473)
	a = m.M
	b = m.StepsLeft
	ap = 1
	ci = m.G1
	if ci == ap {
		as = e
		at = ap
		goto h
	}
	aq = ch
	goto aq
ao:
	au = ar
	goto g
y:
	m.StepsLeft = b
	return av
}
func Fn4110(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aH, aI, aJ, aK, aL, q, aM, aN, aO, aP, f, U, z, A, aQ int32
	var aR, aS, aT, aU, aV, aW, g, aX, aY, h, aZ, V, W, X, r, a0 int32
	var a1, a2, a3, a4, B, a5, a6, a7, C, Y, D, a8, a9, ba, bb, bc int32
	var bd, be, E, bf, bg, Z, c, aa, bh, ab, F, G, bi, H, bj, ac int32
	var bk, bl, I, bm, ad, bn, ae, bo, bp, af, ag, bq, br, bs, bt, bu int32
	var bv, J, bw, bx, by, ah, bz, i, bA, bB, ai, bC, d, bD, bE, aj int32
	var bF, bG, bH, bI, bJ, j, bK, bL, bM, bN, bO, k, bP, bQ, bR, bS int32
	var bT, K, L, l, ak, al, bU, bV, bW, bX, bY, bZ, b0, N, b1, b2 int32
	var O, am, b3, P, an, s, b4, b5, t, b6, ao, ap, b7, b8, Q, b9 int32
	var ca, cb, cc, R, cd, ce, aq, cf, ar, cg, as, at, au, ch, ci, cj int32
	var ck, cl, cm, n, cn, co, cp, av, cq, e, cr, cs, ct, S, cu, cv int32
	var o, cw, aw, u, ax, ay, az, aA, cx, cy, aB, T, cz, aC, aD, aE int32
	var v, w, x, cA, cB, cC, cD, cE, cF, y, cG, cH, cI int32
	var aF, aG, cJ int64
	p = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = l0
	U = p
	z = p
	A = p
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	g = p
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	h = U
l:
	aZ = m.G1
	V = 0
	if base.B2i32(aZ == V)|base.B2i32(g == V) != 0 {
		goto m
	}
	i = z
n:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	d = h
p:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto q
	}
	aj = base.B2i32(d != -1)
r:
	if base.B2i32(bD == 0)&aj == 0 {
		goto s
	}
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	e = d
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aM
	U = aP
	z = aN
	A = aO
	goto h
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = x
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = A
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	g = aW
	goto j
k:
	aY = *(*int32)(unsafe.Add(a, _consts[30]))
	h = aY
	goto l
m:
	W = 12
	X = 8
	r = 0
	a0 = m.G1
	if a0 == 2 {
		goto z
	}
	C = h
	Y = r
	D = r
A:
	a8 = m.G1
	if a8 == 2 {
		goto B
	}
	E = r
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
	c = Y
	aa = r
	aG = 0
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	H = D
G:
	bj = m.G1
	ac = 0
	if base.B2i32(bj == ac)|base.B2i32(E == ac) != 0 {
		goto H
	}
I:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	I = H
K:
	bm = m.G1
	if bm == 0 {
		goto L
	}
	ad = I
M:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(E == 1) != 0 {
		goto N
	}
O:
	bp = m.G1
	if bp == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		v = h
		w = z
		x = 0
		goto a
	}
	i = ah
	goto n
z:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = a5
	Y = a6
	D = a7
	goto A
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ag
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(J))) = C
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ah = 0
	goto c
B:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	E = be
	goto C
D:
	bg = m.G0
	Z = bg - 16
	m.G0 = Z
	aF = base.I64_extend_i32_u(W) * base.I64_extend_i32_u(f)
	c = Z
	aa = base.I32_wrap_i64(int64(uint64(aF) >> 32))
	aG = aF
	goto E
F:
	if aa == 0 {
		goto Q
	}
	G = D
R:
	m.StepsLeft = b - 1
	bi = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		ad = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	H = G
	goto G
Q:
	ab = base.I32_wrap_i64(aG)
	F = ab + X
	if uint32(ab) <= uint32(F) {
		I = F
		goto K
	}
	G = F
	goto R
H:
	m.StepsLeft = b - 1
	Fn4451(m, C, 16784132, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		af = H
		ag = 0
		goto d
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.G0 = c + 16
	ah = I
	goto c
N:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bo = m.G1
	if bo == ae {
		af = ad
		ag = ae
		goto d
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	bB = Fn9666(m, i, 3, 34, -1, 0)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bC = m.G1
	if bC == ai {
		v = h
		w = i
		x = ai
		goto a
	}
	d = bB
	goto p
q:
	aj = A
	goto r
s:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	goto t
S:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		v = d
		w = i
		x = 2
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	goto v
w:
	j = 0
	bK = m.G1
	if bK == 2 {
		goto V
	}
	K = j
	L = d
	l = 17967464
	ak = j
	al = j
W:
	bU = m.G1
	if bU == 2 {
		goto X
	}
	N = j
Y:
	b1 = m.G1
	if b1 == 0 {
		goto Z
	}
	P = ak
	an = j
	s = al
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	t = K
ac:
	b6 = m.G1
	ao = 0
	if base.B2i32(b6 == ao)|base.B2i32(N == ao) != 0 {
		goto ad
	}
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	Q = t
ag:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	R = s
ai:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(N == 1) != 0 {
		goto aj
	}
	ar = l
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		v = d
		w = i
		x = 3
		goto a
	}
	e = av
	goto x
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	K = bP
	L = bQ
	l = bR
	ak = bT
	al = bS
	goto W
f:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = au
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = P
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 20
	av = 0
	goto e
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	N = b0
	goto Y
Z:
	b2 = m.G0
	O = b2 - 16
	m.G0 = O
	am = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = am
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+60))))
	P = O
	an = base.B2i32(b3&2 == 0)
	s = am
	goto aa
ab:
	if an != 0 {
		Q = K
		goto ag
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[31]))
	t = b5
	goto ac
ad:
	ap = 0
	m.StepsLeft = b - 1
	Fn3993(m, t, 16910086, ap)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		as = t
		at = s
		au = ap
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(s+28)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+328)))
	R = cc
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = Fn4471(m, R, Q, 0, L, l, 24)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cf = m.G1
	if cf == aq {
		as = Q
		at = R
		au = aq
		goto f
	}
	ar = ce
	goto ak
al:
	m.G0 = P + 16
	av = ar
	goto e
y:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cs | 256
	ct = m.G0
	S = ct - 16
	m.G0 = S
	cu = *(*int32)(unsafe.Add(a, _consts[32]))
	if cu == 0 {
		goto am
	}
an:
	o = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	cJ = *(*int64)(unsafe.Add(a, uint32(o+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aw = base.I32_wrap_i64(int64(uint64(cJ*base.I64_extend_i32_u(e-cw)) >> 48))
	u = int32(1) << (uint(aw) % 32)
	ax = o + int32(uint32(aw)>>5)<<2
	ay = ax + 1340
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if u&az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = int32(int64(u) | int64(az))
	aA = o + 28
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cy = cx | 16
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cy)
	aB = *(*int32)(unsafe.Add(a, uint32(o+36)))
	T = aB + 512
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = cz + 1
	aC = ax + 1596
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD & int32(int64(u)^int64(int32(-1)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB+512))) = aE - 1
b:
	m.G0 = S + 16
	m.StepsLeft = b
	return e
am:
	cv = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cv
	goto an
}
func Fn4242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, d, Z, aa, ab, ac, ad, p, i, e, q, r int32
	var ae, af, ag, ah, ai, aj, ak, j, al, F, s, am, an, ao, ap, aq int32
	var f, ar, as, at, au, av, t, u, k, G, H, aw, ax, ay, az, aA int32
	var aB, aC, I, aD, aE, v, J, aF, aG, aH, w, x, aI, K, aJ, aK int32
	var L, aL, aM, aN, aO, aP, aQ, aR, g, aS, aT, aU, N, aV, c, aW int32
	var O, aX, aY, P, l, aZ, a0, Q, a1, n, a2, y, a3, R, a4, S int32
	var z, T, a5, o, A, a6, a7, a8, B, C, D, E, a9, ba, bb, bc int32
	var bd, be, h, bf, bg, bh int32
	U = m.G1
	if U == 2 {
		goto d
	}
	p = l0
	i = l1
	e = l2
	q = l3
	r = l4
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	j = 0
g:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(j == F) != 0 {
		goto h
	}
	c = i
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	l = p
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	n = c
m:
	a2 = m.G1
	if a2 != 0 {
		goto n
	}
	y = base.B2i32(r&-3 == 0)
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	A = l
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = Z
	i = aa
	e = ab
	q = ac
	r = ad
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
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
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
	j = ak
	goto g
h:
	s = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	t = i
	u = 20
	k = 17967856
	G = s
	H = s
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	I = s
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	w = G
	x = H
y:
	aI = m.G1
	K = 0
	if base.B2i32(aI == K)|base.B2i32(I == K) != 0 {
		goto z
	}
	L = k
A:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = m.G1
	if aV == 1 {
		B = p
		C = i
		D = e
		E = 0
		goto b
	}
	c = N
	goto i
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = ar
	u = as
	k = at
	G = av
	H = au
	goto u
C:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	N = 0
	goto c
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = aC
	goto w
x:
	aE = m.G0
	v = aE - 16
	m.G0 = v
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	aF = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	w = aH
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4474(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto C
	}
	L = aJ
	goto A
B:
	m.G0 = x + 16
	N = L
	goto c
j:
	O = c + 20
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&1 != 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aY
E:
	l = P
	goto k
D:
	P = O
	goto E
l:
	m.StepsLeft = b - 1
	a0 = Fn4243(m, c, c, e, q)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a1 = m.G1
	if a1 == Q {
		B = l
		C = c
		D = e
		E = Q
		goto b
	}
	n = a0
	goto m
n:
	y = e
	goto o
p:
	if y != 0 {
		goto a
	}
	R = 8
	a4 = m.G0
	S = 16
	z = a4 - S
	m.G0 = z
	T = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(T+28)))
	o = *(*int32)(unsafe.Add(a, uint32(a5+R)))
	m.G0 = z + S
	*(*int32)(unsafe.Add(a, uint32(l+R))) = o
	if o == 0 {
		goto a
	}
	if o&3 != 0 {
		goto a
	}
	A = o
	goto q
r:
	m.StepsLeft = b - 1
	Fn4467(m, n, A)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		B = A
		C = n
		D = y
		E = 2
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return n
}
func Fn4265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, r, W, X, c, j, Y, Z, aa, ab, ac, ad int32
	var ae, k, af, e, ag, ah, f, ai, s, aj, ak, al, am, an, ao, ap int32
	var d, aq, ar, as, at, au, av, aw, t, ax, ay, az, aA, g, aB, u int32
	var aC, aD, v, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM, aN, aO, x int32
	var aP, h, aQ, y, aR, z, A, l, B, aS, aT, C, aU, D, E, aV int32
	var aW, n, aX, aY, aZ, a0, a1, a2, F, a3, a4, i, o, a5, a6, a7 int32
	var a8, a9, ba, bb, p, bc, G, bd, be, q, bf, H, bg, bh, I, J int32
	var bi, bj, bk, bl, bm, bn, K, bo, bp, bq, L, br, bs, N, O, P int32
	var bt, bu, bv, bw, bx, by, Q, bz, bA, bB int32
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	j = l1
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	k = 0
g:
	af = m.G1
	if af != 0 {
		goto h
	}
	e = base.B2i32(j&64 == 0)
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	f = e
k:
	ai = m.G1
	s = 0
	if base.B2i32(ai == s)|base.B2i32(k == s) != 0 {
		goto l
	}
	h = f
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	y = h
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	E = y
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	n = c
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	m.StepsLeft = b
	return
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = W
	j = X
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = P
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	m.StepsLeft = b
	return
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	goto g
h:
	e = j
	goto i
j:
	if e != 0 {
		y = e
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ah
	goto k
l:
	aj = m.G1
	if aj == 2 {
		goto w
	}
	d = f
x:
	aq = m.G1
	if aq == 2 {
		goto y
	}
	t = 0
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
	g = d
B:
	aB = m.G1
	u = 0
	if base.B2i32(aB == u)|base.B2i32(t == u) != 0 {
		goto C
	}
	v = g
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		N = c
		O = f
		P = 0
		goto a
	}
	h = x
	goto m
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = ap
	goto x
F:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + w
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = g
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + w
	x = 0
	goto b
y:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	t = aw
	goto z
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9849(m, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn9849(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	g = ay
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn9709(m, g)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto F
	}
	v = aC
	goto D
E:
	x = v
	goto b
n:
	if h < 0 {
		E = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return
p:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != 0 {
		goto I
	}
	D = z
J:
	m.StepsLeft = b - 1
	Fn9849(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto H
I:
	l = 0
	B = A
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+l)))
	m.StepsLeft = b - 1
	Fn9849(m, aT)
	a = m.M
	b = m.StepsLeft
	C = B - 1
	if C != 0 {
		l = l + 4
		B = C
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = aU
	goto J
r:
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	n = aW
	goto s
t:
	aY = m.G1
	if aY == 2 {
		goto L
	}
	i = n
	o = 16825775
M:
	a5 = m.G1
	if a5 == 2 {
		goto N
	}
	p = 0
O:
	bc = m.G1
	G = 0
	if base.B2i32(bc == G)|base.B2i32(p == G) != 0 {
		goto P
	}
	q = i
Q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(p == 1) != 0 {
		goto R
	}
S:
	bh = m.G1
	if bh == 0 {
		goto T
	}
U:
	L = 1
	br = m.G1
	if br == L {
		N = n
		O = E
		P = L
		goto a
	}
	goto u
L:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = a3
	o = a4
	goto M
c:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = J
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto U
N:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	p = bb
	goto O
P:
	m.StepsLeft = b - 1
	bd = Fn4092(m, i, o)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		I = i
		J = 0
		goto c
	}
	q = bd
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4122(m, q)
	a = m.M
	b = m.StepsLeft
	H = 1
	bg = m.G1
	if bg == H {
		I = q
		J = H
		goto c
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
}
func Fn4352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, g, T, U, V, W, c, d, x, y, X int32
	var Y, Z, aa, ab, ac, ad, h, ae, af, z, i, e, ag, A, f, B int32
	var ah, ai, C, aj, ak, al, am, an, ao, ap, j, aq, ar, as, at, au int32
	var av, aw, ax, D, E, ay, az, F, aA, aB, aC, aD, aE, aF, G, aG int32
	var aH, aI, aJ, aK, H, aL, I, q, aM, k, l, n, aN, aO, J, aP int32
	var r, aQ, s, K, L, aR, N, aS, aT, t, u, v, w, aU, aV, aW int32
	var aX, aY, aZ, o, a0, a1, a2 int32
	p = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	c = l0
	d = l1
	x = l2
	y = p
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	h = p
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	i = x
	e = y
h:
	ag = m.G1
	if ag != 0 {
		goto i
	}
	if i != 0 {
		s = c
		K = d
		L = i
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	f = A
	B = base.B2i32(A&1 == 0)
k:
	ah = m.G1
	if B|ah == 0 {
		goto l
	}
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(h == C) != 0 {
		goto m
	}
	I = f
n:
	q = I
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	k = c
	l = d
	n = q
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	r = k
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	s = r
	K = l
	L = n
j:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
v:
	aT = m.G1
	if aT == 0 {
		goto w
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
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = T
	d = U
	x = V
	y = W
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	h = ad
	goto f
g:
	af = m.G0
	z = af - 16
	m.G0 = z
	i = base.B2i32(c <= 0)
	e = z
	goto h
i:
	f = i
	B = p
	goto k
l:
	q = f >> 1
	goto o
m:
	aj = m.G1
	if aj == 2 {
		goto x
	}
	j = f
y:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto z
	}
	D = 0
A:
	if base.B2i32(aq == 0)|base.B2i32(D == 0) != 0 {
		goto B
	}
	F = j
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G1
	if aL == 1 {
		t = c
		u = d
		v = f
		w = 0
		goto a
	}
	I = H
	goto n
x:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	j = ap
	goto y
E:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = E
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + G
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + G
	H = 0
	goto b
z:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ax
	goto A
B:
	E = 0
	m.StepsLeft = b - 1
	ay = Fn5926(m, j, E)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto E
	}
	F = ay
	goto C
D:
	H = F
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	k = c - 1
	l = d + 4
	n = e + 12
	goto q
r:
	m.StepsLeft = b - 1
	aO = Fn4427(m, 2505, k, l, n, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	aP = m.G1
	if aP == J {
		t = k
		u = l
		v = n
		w = J
		goto a
	}
	r = aO
	goto s
t:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
u:
	N = 1
	m.StepsLeft = b - 1
	Fn8601(m, s, N, -1)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == N {
		t = s
		u = K
		v = L
		w = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4518(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, G, b, q, r, s, H int32
	var I, J, K, L, N, O, t, P, l, f, Q, R, S, T, U, i int32
	var n, d, V, u, W, X, o, Y, j, v, p, Z, w, c, aa, ab int32
	var ac, ad, ae, af, ag, k, ah, ai, aj int32
	var x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	q = g
	r = g
	s = g
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = g
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	l = q
	f = s
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = l
	n = r
	d = f
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(t == u) != 0 {
		goto j
	}
	o = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	w = d
m:
	c = w
a:
	aa = m.G1
	if aa == 0 {
		goto n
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
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = D
	q = E
	r = G
	s = F
	goto c
o:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = e
	return 0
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
	l = b & 3
	f = 0
	goto g
h:
	if l != 0 {
		c = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(b) < uint32(R) {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[35]))
	if uint32(S) < uint32(b) {
		c = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[36]))
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	i = U
	n = T
	d = 0
	goto i
j:
	m.StepsLeft = e - 1
	W = Fn9821(m, b, i, n, 4, 2528)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto o
	}
	o = W
	goto k
l:
	if o == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j+18))))
	if v == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(b) < uint32(p) {
		c = d
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if uint32(Z*v+p) <= uint32(b) {
		c = d
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(uint64(x*base.I64_extend_i32_u(b-p)&281474976710655) < uint64(x))
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn4563(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aj, ak, al, am, an, z, ao, ap, A, B, aq, ar, as, at, au int32
	var av, aw, r, ax, ay, C, az, g, e, aA, h, aB, D, f, aC, aD int32
	var aE, aF, aG, i, aH, aI, aJ, aK, j, E, F, G, aL, aM, aN, aO int32
	var aP, aQ, aR, H, aS, aT, s, I, J, K, L, N, aU, k, aV, O int32
	var l, P, n, aW, Q, aX, R, S, T, U, V, aY, t, u, aZ, W int32
	var a0, a1, a2, a3, a4, a5, a6, a7, o, a8, a9, ba, bb, bc, X, v int32
	var w, Y, bd, Z, c, be, bf, bg, d, bh, bi, bj, aa, bk, bl, bm int32
	var bn, ab, bo, ac, ad, x, bp, ae, bq, br, bs, p, bt, bu, y, bv int32
	var af, bw, ag, ah, bx, by, bz, bA, bB, bC, ai, bD, bE, bF int32
	q = 0
	aj = m.G1
	if aj == 2 {
		goto h
	}
	A = q
	B = q
i:
	aq = m.G1
	if aq == 2 {
		goto j
	}
	r = q
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	g = A
	e = B
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	h = g
o:
	aB = m.G1
	D = 0
	if base.B2i32(aB == D)|base.B2i32(r == D) != 0 {
		goto p
	}
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	Z = h
s:
	c = Z
b:
	be = m.G1
	if be == 0 {
		goto t
	}
	d = c
a:
	bh = m.G1
	if bh != 0 {
		goto u
	}
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if bi == 1 {
		goto v
	}
w:
	if d == 0 {
		goto x
	}
	ab = d + 328
y:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo
z:
	ad = ac
A:
	x = ad
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
D:
	br = m.G1
	if br == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = ao
	B = ap
	goto i
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ah
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = e
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	m.StepsLeft = b
	return
j:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	r = aw
	goto k
l:
	ay = m.G0
	C = ay - 16
	m.G0 = C
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	g = az
	e = C
	goto m
n:
	if g != 0 {
		c = g
		goto b
	}
	h = e + 8
	goto o
p:
	f = 0
	aC = m.G1
	if aC == 2 {
		goto G
	}
	j = h
	E = f
	F = f
	G = f
H:
	aL = m.G1
	if aL == 2 {
		goto I
	}
	H = f
J:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	O = f
	l = E
	P = F
	n = G
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	u = P
N:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(H == W) != 0 {
		goto O
	}
d:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
e:
	bb = m.G1
	if bb == 1 {
		ag = h
		ah = 0
		goto c
	}
	goto q
G:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aH
	E = aK
	F = aI
	G = aJ
	goto H
Q:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	goto e
I:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	H = aR
	goto J
K:
	aT = m.G0
	s = aT - 16
	m.G0 = s
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	if J != 0 {
		k = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if N == L {
		k = L
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(N+12)))
	k = aU
f:
	aV = *(*int32)(unsafe.Add(a, uint32(I+44)))
	O = base.B2i32(k != aV)
	l = s
	P = k
	n = I
	goto L
M:
	if O == 0 {
		goto R
	}
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if S != 0 {
		t = S
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if V == U {
		t = U
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V+12)))
	t = aY
g:
	u = t
	goto N
R:
	Q = n + 48
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aX + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	goto d
O:
	m.StepsLeft = b - 1
	Fn9086(m, u, n, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto Q
	}
	goto d
P:
	m.G0 = l + 16
	goto e
r:
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	if X != 0 {
		c = X
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = 0
	if v == w {
		d = w
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if Y == 0 {
		d = w
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = bd
	goto s
t:
	if c == 0 {
		d = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[40]))
	if bf != 0 {
		d = c
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+328)))
	x = bg
	goto B
u:
	ad = d
	goto A
v:
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	aa = bj + 616
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bk != 0 {
		ab = aa
		goto y
	}
	goto w
x:
	bl = *(*int32)(unsafe.Add(a, _consts[39]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	ac = bn
	goto z
C:
	m.StepsLeft = b - 1
	Fn4497(m, x)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		ag = x
		ah = ae
		goto c
	}
	goto D
E:
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
	if bs == 0 {
		goto S
	}
T:
	m.G0 = e + 16
	goto F
S:
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	bt = *(*int32)(unsafe.Add(a, uint32(p+184)))
	bu = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if bt == bu {
	}
	y = p + 48
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	af = bv - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(e+8))) = af
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if bw == 0 {
		goto U
	}
V:
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(p+44))) = 0
	goto V
}
func Fn4595(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, i, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g & 31
c:
	switch c {
	case 0:
		f = 16930049
		goto b
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	default:
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	case 20:
		goto v
	case 21:
		goto w
	case 22:
		goto x
	case 26:
		goto y
	case 28:
		goto z
	case 29:
		goto A
	case 30:
		goto B
	}
	return 16837158
b:
	return f
C:
	i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	f = i
	goto b
a:
	b = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(b) <= 5)&(int32(base.Ui32(int32(43))>>(uint(b)%32))&1) != 0 {
		goto C
	}
	c = l0&1 | 20
	goto c
o:
	if l0 == 0 {
		goto D
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(h&-2)))
	if d != 0 {
		goto E
	}
	e = 16937949
F:
	return e
A:
	return 16930895
B:
	return 16936521
z:
	return 16918474
y:
	return 16922946
x:
	return 16928763
w:
	return 16925460
v:
	return 16925686
u:
	return 16929653
t:
	return 16929284
s:
	return 16926050
r:
	return 16926758
q:
	return 16914471
p:
	return 16927518
n:
	return 16930603
m:
	return 16925469
l:
	return 16917447
k:
	return 16927486
j:
	return 16914181
i:
	return 16922629
h:
	return 16927898
g:
	return 16917587
f:
	return 16930526
e:
	return 16918418
d:
	return 16917571
D:
	return 16937949
E:
	e = d
	goto F
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, al, am, an, ao, i, ap, aq, ar, as, d, P, Q, u, at int32
	var au, av, aw, ax, ay, az, j, aA, aB, R, aC, v, c, S, aD, T int32
	var w, x, y, aE, z, aF, U, A, V, aG, k, aH, B, aI, aJ, W int32
	var aK, X, C, aL, Y, Z, aM, aN, aO, aP, aQ, l, aR, aS, aT, aU int32
	var D, n, o, aa, aV, aW, aX, aY, aZ, a0, a1, p, a2, a3, e, a4 int32
	var g, q, a5, ab, a6, ac, a7, a8, ad, a9, E, ba, bb, h, bc, F int32
	var bd, be, ae, bf, bg, G, bh, bi, bj, bk, H, I, J, bl, bm, bn int32
	var bo, bp, bq, r, br, bs, bt, bu, bv, s, bw, bx, af, by, K, bz int32
	var ag, ah, bA, bB, bC, L, N, O, bD, bE, bF, bG, bH, bI, t, bJ int32
	var bK, bL int32
	var ai, aj int64
	_ = bi
	f = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l1
	P = f
	Q = f
	u = f
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	j = f
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	v = P
	c = Q
	S = f
	aj = 0
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	C = u
k:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(j == Y) != 0 {
		goto l
	}
m:
	bv = m.G1
	if bv == 0 {
		goto n
	}
	s = C
o:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	K = d
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	ag = K
	ah = s
s:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = ap
	P = as
	Q = aq
	u = ar
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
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
	j = az
	goto g
h:
	aB = m.G0
	R = aB - 16
	m.G0 = R
	ai = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(d)
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	v = aC
	c = R
	S = base.I32_wrap_i64(int64(uint64(ai) >> 32))
	aj = ai
	goto i
j:
	if S == 0 {
		goto w
	}
	x = u
x:
	y = 0
	aE = m.G0
	z = aE - 16
	m.G0 = z
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
	if aF != 0 {
		goto y
	}
	X = y
z:
	m.G0 = z + 16
	if X != 0 {
		ag = d
		ah = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	C = x
	goto k
w:
	T = base.I32_wrap_i64(aj)
	w = T + l2
	if uint32(T) <= uint32(w) {
		s = w
		goto o
	}
	x = w
	goto x
y:
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	if U == 0 {
		goto A
	}
	k = U
B:
	if k != 0 {
		goto C
	}
D:
	B = k
c:
	m.StepsLeft = b - 1
	aI = Fn4448(m, B)
	a = m.M
	b = m.StepsLeft
	W = aI
E:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(W+16))))
	X = int32(uint32(aK)>>6) & 1
	goto z
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+328)))
	W = aJ
	goto E
A:
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if V == 0 {
		B = y
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(V+12)))
	k = aG
	goto B
C:
	aH = *(*int32)(unsafe.Add(a, _consts[40]))
	if aH == 0 {
		goto F
	}
	goto D
l:
	Z = 0
	aM = m.G1
	if aM == 2 {
		goto G
	}
	D = v
	n = 16784132
	o = c
	aa = Z
H:
	aV = m.G1
	if aV == 2 {
		goto I
	}
	p = Z
J:
	a2 = m.G1
	if a2 == 0 {
		goto K
	}
	g = D
	q = aa
L:
	a5 = m.G1
	if g != 0 {
		goto M
	}
	ab = 1
N:
	if ab != 0 {
		goto O
	}
	E = g
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	h = o
R:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	ae = E
T:
	bf = m.G1
	if bf == 0 {
		goto U
	}
	G = ae
V:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 2) != 0 {
		goto W
	}
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
Z:
	bu = m.G1
	if bu == 1 {
		L = d
		N = C
		O = 0
		goto a
	}
	goto m
G:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 16
	aQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = aR
	n = aU
	o = aS
	aa = aT
	goto H
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = J
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	goto Z
I:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = a1
	goto J
K:
	a3 = m.G0
	e = a3 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	a4 = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(a4 == 0)
	q = e
	goto L
M:
	ab = a5
	goto N
O:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(p == ac) != 0 {
		goto aa
	}
	ad = g
ab:
	a9 = m.G1
	if a9 == 0 {
		goto ac
	}
	E = ad
	goto P
aa:
	m.StepsLeft = b - 1
	a7 = Fn8105(m, 2521, q)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		H = g
		I = o
		J = 0
		goto b
	}
	ad = a7
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = *(*int32)(unsafe.Add(a, _consts[42]))
	h = bb
	goto R
S:
	F = 1
	m.StepsLeft = b - 1
	bd = Fn9814(m, 16988211, 8, F, h)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == F {
		H = E
		I = h
		J = F
		goto b
	}
	ae = bd
	goto T
U:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = bg
	goto V
W:
	m.StepsLeft = b - 1
	bi = Fn9677(m, h, n, G)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		H = G
		I = h
		J = 2
		goto b
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	bx = Fn4592(m, s)
	a = m.M
	b = m.StepsLeft
	af = 1
	by = m.G1
	if by == af {
		L = d
		N = s
		O = af
		goto a
	}
	K = bx
	goto q
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return K
t:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		L = ag
		N = ah
		O = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ai, aj, ak, al, am, i, an, ao, ap, aq, d, N, O, P, ar int32
	var as, at, au, av, aw, ax, j, ay, az, Q, aA, v, c, aB, R, k int32
	var w, aC, x, aD, S, y, T, aE, l, aF, z, aG, aH, U, aI, V int32
	var W, A, aJ, X, Y, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, B int32
	var o, p, Z, aT, aU, aV, aW, aX, aY, aZ, q, a0, a1, e, a2, f int32
	var r, a3, aa, a4, ab, a5, a6, ac, a7, C, a8, a9, g, ba, D, bb int32
	var bc, ad, bd, be, E, bf, bg, bh, bi, F, G, H, bj, bk, bl, bm int32
	var bn, bo, s, bp, bq, br, bs, bt, t, bu, bv, ae, bw, I, bx, af int32
	var ag, by, bz, bA, J, K, L, bB, bC, bD, bE, bF, bG, u, bH, bI int32
	var bJ int32
	var ah int64
	_ = bg
	h = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	d = l0
	N = h
	O = h
	P = h
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	j = h
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	v = N
	c = O
	ah = 0
i:
	aB = m.G1
	if aB == 0 {
		goto j
	}
	A = P
k:
	aJ = m.G1
	X = 0
	if base.B2i32(aJ == X)|base.B2i32(j == X) != 0 {
		goto l
	}
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	t = A
o:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	I = d
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	af = I
	ag = t
s:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
u:
	bA = m.G1
	if bA == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = an
	N = aq
	O = ao
	P = ap
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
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
	j = ax
	goto g
h:
	az = m.G0
	Q = az - 32
	m.G0 = Q
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	v = aA
	c = Q
	ah = base.I64_extend_i32_u(d)
	goto i
j:
	R = base.I32_wrap_i64(ah)
	k = l1 + R
	if uint32(R) <= uint32(k) {
		t = k
		goto o
	}
	w = 0
	aC = m.G0
	x = aC - 16
	m.G0 = x
	aD = *(*int32)(unsafe.Add(a, _consts[39]))
	if aD != 0 {
		goto w
	}
	V = w
x:
	m.G0 = x + 16
	if V != 0 {
		af = d
		ag = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	W = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	A = k
	goto k
w:
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	if S == 0 {
		goto y
	}
	l = S
z:
	if l != 0 {
		goto A
	}
B:
	z = l
c:
	m.StepsLeft = b - 1
	aG = Fn4448(m, z)
	a = m.M
	b = m.StepsLeft
	U = aG
C:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(U+16))))
	V = int32(uint32(aI)>>6) & 1
	goto x
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l+328)))
	U = aH
	goto C
y:
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	if y == 0 {
		z = w
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(y+28)))
	if T == 0 {
		z = w
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T+12)))
	l = aE
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, _consts[40]))
	if aF == 0 {
		goto D
	}
	goto B
l:
	Y = 0
	aK = m.G1
	if aK == 2 {
		goto E
	}
	B = v
	o = 16891142
	p = c
	Z = Y
F:
	aT = m.G1
	if aT == 2 {
		goto G
	}
	q = Y
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	f = B
	r = Z
J:
	a3 = m.G1
	if f != 0 {
		goto K
	}
	aa = 1
L:
	if aa != 0 {
		goto M
	}
	C = f
N:
	a8 = m.G1
	if a8 == 0 {
		goto O
	}
	g = p
P:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 1) != 0 {
		goto Q
	}
	ad = C
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	E = ad
T:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto U
	}
V:
	bi = m.G1
	if bi == 0 {
		goto W
	}
X:
	bs = m.G1
	if bs == 1 {
		J = d
		K = A
		L = 0
		goto a
	}
	goto m
E:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	B = aP
	o = aS
	p = aQ
	Z = aR
	goto F
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = H
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 16
	goto X
G:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	q = aZ
	goto H
I:
	a1 = m.G0
	e = a1 - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.StepsLeft = b - 1
	a2 = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(a2 == 0)
	r = e
	goto J
K:
	aa = a3
	goto L
M:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(q == ab) != 0 {
		goto Y
	}
	ac = f
Z:
	a7 = m.G1
	if a7 == 0 {
		goto aa
	}
	C = ac
	goto N
Y:
	m.StepsLeft = b - 1
	a5 = Fn8105(m, 2521, r)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		F = f
		G = p
		H = 0
		goto b
	}
	ac = a5
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a9 = *(*int32)(unsafe.Add(a, _consts[42]))
	g = a9
	goto P
Q:
	D = 1
	m.StepsLeft = b - 1
	bb = Fn9814(m, 16988211, 8, D, g)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == D {
		F = C
		G = g
		H = D
		goto b
	}
	ad = bb
	goto R
S:
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = be
	goto T
U:
	m.StepsLeft = b - 1
	bg = Fn9677(m, g, o, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		F = E
		G = g
		H = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	bv = Fn4592(m, t)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bw = m.G1
	if bw == ae {
		J = d
		K = t
		L = ae
		goto a
	}
	I = bv
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
t:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		J = af
		K = ag
		L = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, c, K, L, N, O, P, Q, g, d, t int32
	var u, v, w, R, S, T, U, V, W, X, n, Y, x, Z, aa, ab int32
	var h, i, o, p, ac, y, ad, ae, j, af, q, ag, ah, ai, r, k int32
	var aj, ak, z, al, A, s, am, l, an, B, C, D, E, ao, ap, aq int32
	var ar, as, at, e, au, av, aw int32
	f = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	g = l0
	d = l1
	t = f
	u = f
	v = f
	w = f
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	n = f
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	h = t
	i = u
	o = v
	p = w
h:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(n == y) != 0 {
		goto i
	}
	j = h
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	q = base.B2i32(j != 4)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	r = d
	k = j
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	A = k
p:
	s = A
q:
	am = m.G1
	if am == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	g = K
	d = Q
	t = L
	u = N
	v = O
	w = P
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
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
	n = X
	goto f
g:
	x = d + 8
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ab
	i = Z
	o = x
	p = aa
	goto h
i:
	m.StepsLeft = b - 1
	ad = m.T0[p].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		B = d
		C = h
		D = i
		E = 0
		goto b
	}
	j = ad
	goto j
k:
	q = i
	goto l
m:
	if q != 0 {
		s = j
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = ai
	k = ah
	goto n
o:
	m.StepsLeft = b - 1
	ak = m.T0[r].(func(*base.Module, int32, int32) int32)(m, g, k)
	a = m.M
	b = m.StepsLeft
	z = 1
	al = m.G1
	if al == z {
		B = r
		C = k
		D = q
		E = z
		goto b
	}
	A = ak
	goto p
r:
	if s != 2 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto a
	}
	if l&3 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an & -536870913
a:
	m.StepsLeft = b
	return s
}
func Fn4765(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, x, y, z, A, B, l, C, D, E, b, d, r, F, G, H int32
	var I, J, K, L, f, N, e, O, P, g, h, s, t, Q, u, R int32
	var S, T, v, n, U, i, V, W, w, X, Y, j, Z, aa, ab, o int32
	var p, ac, ad, ae, af, ag, ah, q, ai, aj, ak int32
	k = 0
	x = m.G1
	if x == 2 {
		goto d
	}
	b = l0
	d = l1
	r = k
e:
	F = m.G1
	if F == 2 {
		goto f
	}
	f = k
g:
	N = m.G1
	if N != 0 {
		goto h
	}
	e = base.B2i32(b == 0)
i:
	O = m.G1
	P = m.G1
	if P != 0 {
		goto j
	}
	if e != 0 {
		j = e
		goto a
	}
	if b&3 != 0 {
		j = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&2048 != 0 {
		j = g
		goto a
	}
	h = g
	s = base.B2i32(g&16415 != 16389)
k:
	if s != 0 {
		goto l
	}
	t = 1
m:
	if t != 0 {
		goto n
	}
	n = h
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	i = n
q:
	V = m.G1
	if V == 0 {
		goto r
	}
s:
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
b:
	Y = m.G1
	if Y == 0 {
		goto u
	}
	j = i
a:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	ab = m.G1
	if ab == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b = C
	d = D
	r = E
	goto e
c:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = p
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = c
	return 0
f:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = L
	goto g
h:
	e = r
	goto i
j:
	h = e
	s = k
	goto k
l:
	t = O
	goto m
n:
	Q = m.G1
	u = 0
	if base.B2i32(Q == u)|base.B2i32(f == u) != 0 {
		goto y
	}
z:
	S = m.G1
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	v = T
B:
	n = v
	goto o
y:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		o = h
		p = 0
		goto c
	}
	goto z
A:
	v = h
	goto B
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = n & -16385
	i = base.B2i32(d == 0)
	goto q
r:
	if i != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn4467(m, b, d)
	a = m.M
	c = m.StepsLeft
	w = 1
	X = m.G1
	if X == w {
		o = i
		p = w
		goto c
	}
	goto b
u:
	m.StepsLeft = c
	return d
v:
	m.StepsLeft = c - 1
	Fn4103(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		o = j
		p = 2
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, C, D, E, F, G, g, H, I, J, K, h, c, d, y, L int32
	var N, O, P, Q, R, S, i, T, U, j, k, V, z, W, X, q int32
	var Y, e, Z, f, A, r, s, aa, B, ab, t, l, ac, n, o, ad int32
	var ae, af, u, v, w, ag, ah, ai, aj, ak, al, p, am, an, ao int32
	x = 0
	C = m.G1
	if C == 2 {
		goto d
	}
	h = l0
	c = l1
	d = l2
	y = x
e:
	L = m.G1
	if L == 2 {
		goto f
	}
	i = x
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	k = y
i:
	V = m.G1
	z = 0
	if base.B2i32(V == z)|base.B2i32(i == z) != 0 {
		goto j
	}
	q = h
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	e = q & -3
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	r = e
	s = c
o:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	t = r
	l = s
c:
	ac = m.G1
	if ac == 0 {
		goto r
	}
	n = t
	o = l
a:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	af = m.G1
	if af == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 16
	G = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = H
	c = K
	d = I
	y = J
	goto e
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 16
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
	i = S
	goto g
h:
	U = m.G0
	j = U - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	k = j
	goto i
j:
	m.StepsLeft = b - 1
	W = Fn8779(m, 2, k)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		u = h
		v = c
		w = 0
		goto b
	}
	q = W
	goto k
l:
	e = q
	goto m
n:
	if e == 0 {
		goto v
	}
	if d == 0 {
		n = e
		o = c
		goto a
	}
	if d&3 != 0 {
		n = e
		o = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&2048 != 0 {
		n = f
		o = c
		goto a
	}
	A = 2
	if f&16415 != 16389 {
		t = f
		l = A
		goto c
	}
	r = f
	s = A
	goto o
v:
	t = e
	l = 0
	goto c
p:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	ab = m.G1
	if ab == B {
		u = r
		v = s
		w = B
		goto b
	}
	goto q
r:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
s:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		u = n
		v = o
		w = 2
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, D, E, F, G, H, g, I, J, K, L, h, q, c, z, N int32
	var O, P, Q, R, S, T, i, U, V, j, d, k, W, A, X, Y int32
	var r, Z, e, aa, f, B, s, t, ab, C, ac, u, l, ad, n, o int32
	var ae, af, ag, v, w, x, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	y = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	h = l0
	q = l1
	c = l2
	z = y
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	i = y
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	d = q
	k = z
i:
	W = m.G1
	A = 0
	if base.B2i32(W == A)|base.B2i32(i == A) != 0 {
		goto j
	}
	r = h
k:
	Z = m.G1
	if Z != 0 {
		goto l
	}
	e = r & -3
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	s = e
	t = d
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	u = s
	l = t
c:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	n = u
	o = l
a:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
t:
	ag = m.G1
	if ag == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	q = L
	c = J
	z = K
	goto e
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	V = m.G0
	j = V - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	d = 0
	k = j
	goto i
j:
	m.StepsLeft = b - 1
	X = Fn8779(m, 2, k)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		v = h
		w = d
		x = 0
		goto b
	}
	r = X
	goto k
l:
	e = r
	goto m
n:
	if e != 0 {
		u = e
		l = d
		goto c
	}
	if c == 0 {
		n = e
		o = d
		goto a
	}
	if c&3 != 0 {
		n = e
		o = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&2048 != 0 {
		n = f
		o = d
		goto a
	}
	B = 2
	if f&16415 != 16389 {
		u = f
		l = B
		goto c
	}
	s = f
	t = B
	goto o
p:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	ac = m.G1
	if ac == C {
		v = s
		w = t
		x = C
		goto b
	}
	goto q
r:
	m.G0 = k + 16
	m.StepsLeft = b
	return l
s:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		v = n
		w = o
		x = 2
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, H, I, J, K, c, L, N, O, P, Q, R, f, g, h int32
	var u, v, w, S, T, U, V, W, X, Y, n, Z, aa, o, ab, i int32
	var j, p, ac, x, ad, ae, q, af, k, ag, r, ah, l, s, ai, aj int32
	var y, ak, z, al, A, t, am, B, C, an, D, E, F, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	e = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	f = l0
	g = l1
	h = l2
	u = e
	v = e
	w = e
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = e
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = u
	j = v
	p = w
h:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(n == x) != 0 {
		goto i
	}
	q = f
j:
	af = m.G1
	if af != 0 {
		goto k
	}
	k = base.B2i32(q == 0)
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	l = k
	s = i
n:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	z = g
p:
	al = m.G1
	if z != 0 {
		goto q
	}
	A = 1
r:
	if A == 0 {
		C = l
		goto s
	}
	t = l
a:
	am = m.G1
	if am == 0 {
		goto t
	}
	B = t
u:
	C = B
s:
	an = m.G1
	if an == 0 {
		goto v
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
	f = L
	g = R
	h = N
	u = O
	v = P
	w = Q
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
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 24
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
	o = aa - 16
	m.G0 = o
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ab
	j = o
	p = o + 12
	goto h
i:
	m.StepsLeft = b - 1
	ad = Fn4759(m, i, f, p)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		D = f
		E = i
		F = 0
		goto b
	}
	q = ad
	goto j
k:
	k = q
	goto l
m:
	if k != 0 {
		t = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = base.B2i32(r == 10)
	if r == 10 {
		t = ah
		goto a
	}
	l = 0
	s = r
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn3123(m, g, s)
	a = m.M
	b = m.StepsLeft
	y = 1
	ak = m.G1
	if ak == y {
		D = l
		E = s
		F = y
		goto b
	}
	z = aj
	goto p
q:
	A = al
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	B = 1
	goto u
v:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
}
func Fn5003(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, I, J, K, L, N, h, O, P, Q, R, c, s, n, t, S int32
	var T, U, V, W, X, Y, o, Z, aa, u, i, e, ab, j, v, p int32
	var f, ac, w, x, ad, ae, k, af, ag, y, ah, d, z, A, B, q int32
	var r, ai, C, D, aj, ak, E, al, am, F, G, H, an, ao, ap, aq int32
	var ar, as, l, at, au, av int32
	_ = ah
	g = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	s = g
	n = g
	t = g
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	o = g
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	i = s
	e = t
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	p = i
	f = n
j:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(o == w) != 0 {
		goto k
	}
	k = p
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	A = k
	B = f
n:
	q = A
	r = B
a:
	ai = m.G1
	if ai == 0 {
		goto o
	}
	C = q
	D = r
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	m.StepsLeft = b
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 16
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = O
	s = R
	n = P
	t = Q
	goto d
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = H
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = b
	return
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
	aa = m.G0
	u = aa - 16
	m.G0 = u
	i = base.B2i32(c < 0)
	e = u
	goto h
i:
	if i != 0 {
		q = i
		r = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	v = base.B2i32(uint32(c) <= uint32(j))
	if uint32(c) <= uint32(j) {
		q = v
		r = j
		goto a
	}
	p = v
	f = j
	goto j
k:
	x = 0
	m.StepsLeft = b - 1
	ad = Fn9687(m, c, 3, x)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		F = p
		G = f
		H = x
		goto b
	}
	k = ad
	goto l
m:
	if k == -1 {
		goto v
	}
w:
	y = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 18691288
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if y == d {
		goto y
	}
	z = d
z:
	*(*int32)(unsafe.Add(a, _consts[43])) = z
	if uint32(d) < uint32(c) {
		y = d
		goto x
	}
	A = d
	B = d
	goto n
v:
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	if ag == 8 {
		C = k
		D = f
		goto p
	}
	goto w
y:
	z = c
	goto z
o:
	m.G0 = e + 16
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto r
s:
	m.StepsLeft = b - 1
	Fn4013(m, 16954997, e)
	a = m.M
	b = m.StepsLeft
	E = 1
	al = m.G1
	if al == E {
		F = C
		G = D
		H = E
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, z, A, e, B, C, D, E, f, c, d, o, F int32
	var G, H, I, J, K, L, p, N, q, r, O, P, Q, R, s, i int32
	var j, g, t, k, l, S, u, T, U, v, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae int32
	n = 0
	w = m.G1
	if w == 2 {
		goto c
	}
	f = l0
	c = l1
	d = l2
	o = n
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	p = n
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	k = c
	l = o
h:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(p == u) != 0 {
		goto i
	}
	v = f
j:
	V = m.G1
	if V == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = B
	c = E
	d = C
	o = D
	goto d
l:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	p = L
	goto f
g:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if d == q {
		i = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 45 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if R != 0 {
		goto n
	}
	s = r
o:
	i = s
b:
	j = c & 503316480
	if j != 335544320 {
		goto p
	}
	g = 3
a:
	t = int32(uint32(c) >> 4)
	k = g | (int32(uint32(c)>>5)&128 | (t&2048 | c<<6&64) | t&1024)
	l = i
	goto h
m:
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	i = P
	goto b
n:
	s = Q
	goto o
p:
	if j == 268435456 {
		g = 2
		goto a
	}
	if j != 67108864 {
		g = q
		goto a
	}
	g = 1
	goto a
i:
	m.StepsLeft = b - 1
	T = Fn5025(m, f, k, l, d)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto l
	}
	v = T
	goto j
k:
	m.StepsLeft = b
	return v
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aA, aB, aC, aD, aE, e, aF, aG, aH, aI, aJ, L, f, p, q int32
	var N, aK, aL, aM, aN, aO, aP, aQ, r, aR, aS, O, P, aT, Q, R int32
	var aU, S, aV, s, k, t, aW, T, c, aX, aY, aZ, a0, a1, g, a2 int32
	var a3, a4, a5, a6, u, v, U, V, W, a7, a8, a9, ba, bb, bc, bd int32
	var w, be, bf, X, x, y, bg, Y, Z, aa, ab, d, z, A, B, ac int32
	var bh, ad, bi, C, ae, l, D, E, h, F, bj, af, ag, bk, bl, n int32
	var bm, o, bn, ah, bo, ai, bp, aj, ak, bq, br, bs, bt, bu, bv, i int32
	var bw, bx, by, al, bz, G, bA, am, bB, H, an, bC, bD, bE, ao, bF int32
	var bG, bH, bI, bJ, ap, bK, bL, aq, I, bM, bN, bO, bP, bQ, bR, bS int32
	var ar, bT, bU, as, at, J, bV, au, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var av, b4, b5, b6, aw, b7, b8, b9, ax, ay, az, ca, cb, cc, cd, ce int32
	var cf, j, cg, ch, ci int32
	K = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	L = l0
	f = l1
	p = l2
	q = l3
	N = K
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	r = K
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	s = L
	k = f
	t = N
j:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(r == T) != 0 {
		goto k
	}
	G = s
l:
	bA = m.G1
	if bA != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am+40))))
	H = am
	an = base.B2i32(bB == 255)
n:
	bC = m.G1
	if an|bC == 0 {
		goto o
	}
p:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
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
	e = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = aF
	f = aJ
	p = aG
	q = aH
	N = aI
	goto f
b:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = az
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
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
	r = aQ
	goto h
i:
	aS = *(*int32)(unsafe.Add(a, _consts[46]))
	if aS != f {
		goto v
	}
w:
	R = f + 20
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aU + 4
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	s = S
	k = R
	t = aV
	goto j
v:
	O = *(*int32)(unsafe.Add(a, uint32(f+20)))
	P = O + 12
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aT + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(O+8))) = Q
	goto w
k:
	c = 0
	aX = m.G1
	if aX == 2 {
		goto x
	}
	u = p
	v = q
	U = c
	V = c
	W = c
y:
	a7 = m.G1
	if a7 == 2 {
		goto z
	}
	w = c
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	ab = c
	d = U
	z = V
	A = c
	B = W
	ac = c
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	F = d
E:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(w == af) != 0 {
		goto F
	}
G:
	bl = m.G1
	if bl == 0 {
		goto H
	}
	n = F
I:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(w == 1) != 0 {
		goto J
	}
	ai = n
K:
	bp = m.G1
	if bp == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		ax = s
		ay = k
		az = 0
		goto b
	}
	G = al
	goto l
x:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = a2
	v = a3
	U = a4
	V = a6
	W = a5
	goto y
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	al = 0
	goto c
z:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	w = bd
	goto A
B:
	bf = m.G0
	X = 16
	x = bf - X
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	bg = *(*int32)(unsafe.Add(a, uint32(y+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(bg+X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Z & 2147418113
	ab = base.B2i32(aa == 858980353)
	d = Y
	z = y
	A = aa
	B = x
	ac = Z
	goto C
D:
	if ab != 0 {
		h = d
		goto a
	}
	if A == 1145307137 {
		h = d
		goto a
	}
	if ac&2 == 0 {
		goto M
	}
	l = d
	D = A
N:
	if D == 858980353 {
		h = l
		goto a
	}
	if D == 1145307137 {
		h = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l-4)))
	if E != 0 {
		n = E
		goto I
	}
	h = E
a:
	F = h
	goto E
M:
	ad = d
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	C = bi & -4
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if ae&2 == 0 {
		ad = C
		goto O
	}
	l = C
	D = ae & 2147418113
	goto N
F:
	ag = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, ag)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = F
		ak = ag
		goto d
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	o = 0
	m.StepsLeft = b - 1
	bn = Fn8776(m, z, n, u, v, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bo = m.G1
	if bo == ah {
		aj = n
		ak = ah
		goto d
	}
	ai = bn
	goto K
L:
	m.G0 = B + 16
	al = ai
	goto c
m:
	H = k
	an = G
	goto n
o:
	bD = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if t == bD {
		goto t
	}
	goto p
q:
	ao = 0
	bF = m.G1
	if bF == 2 {
		goto P
	}
	aq = ao
	I = 10
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	ar = ao
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	J = aq
U:
	bV = m.G1
	au = 0
	if base.B2i32(bV == au)|base.B2i32(ar == au) != 0 {
		goto V
	}
W:
	bX = m.G1
	if bX == 0 {
		goto X
	}
Y:
	aw = 1
	b7 = m.G1
	if b7 == aw {
		ax = G
		ay = H
		az = aw
		goto b
	}
	goto r
P:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bL
	I = bK
	goto Q
Z:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto Y
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ar = bS
	goto S
T:
	bU = m.G0
	as = bU - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	J = at
	goto U
V:
	m.StepsLeft = b - 1
	Fn8856(m, J, I)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return 2
}
func Fn5613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, h, e, z, c, i, p, d, A, N, q, r, O, B, s, t int32
	var f, C, D, E, F, G, u, v, w, P, H, j, Q, I, k, x int32
	var l, n, R, o, y, J, S, K, g int32
	_ = R
	L = m.G0
	h = L - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1 - -64)))
	z = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	p = *(*int32)(unsafe.Add(a, uint32(i+z)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	A = p + d<<2
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(N) <= uint32(c) {
		goto c
	}
	F = d - 8
	if uint32(F) <= uint32(d) {
		goto d
	}
	G = 0
e:
	u = A - 4
	v = d
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(G) {
		goto b
	}
	w = v - 1
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(c) < uint32(P) {
		u = u - 4
		v = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = w
	g = w + e
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
b:
	H = 8
	j = h + H
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(i+H)))
	k = 0
	x = Q - 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(uint32(x-k)>>1) + k
	n = *(*int32)(unsafe.Add(a, uint32(I+l<<2)))
	if c == n {
		goto h
	}
	R = base.B2i32(uint32(n) < uint32(c))
	if uint32(n) < uint32(c) {
		goto i
	}
	o = k
j:
	if uint32(n) < uint32(c) {
		goto k
	}
	y = l - 1
l:
	if uint32(o) <= uint32(y) {
		k = o
		x = y
		goto g
	}
	J = o - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J + e
	S = *(*int32)(unsafe.Add(a, uint32(I+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c - S
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = K - e
	g = K
	goto a
c:
	q = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(q) < uint32(r) {
		goto n
	}
o:
	g = d + e
	goto a
p:
	B = d + 9
	if uint32(B) < uint32(r) {
		goto q
	}
	s = r
r:
	if uint32(s) <= uint32(q) {
		goto b
	}
	t = d<<2 + p + 4
	f = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) < uint32(C) {
		goto t
	}
	if C == c {
		goto u
	}
	E = f + 1
	if s-1 != E {
		t = t + 4
		f = E
		goto s
	}
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(O) <= uint32(c) {
		goto p
	}
	goto o
q:
	s = B
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = f
	g = f + e
	goto a
u:
	D = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1+112))) = D
	g = D + e
	goto a
d:
	G = F
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = e + l
	goto m
i:
	o = l + 1
	goto j
k:
	y = x
	goto l
}
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, F, G, H, I, d, J, K, L, N, O, P, l, f, n int32
	var o, u, v, Q, R, S, T, U, V, W, w, X, p, Y, x, y int32
	var q, c, z, i, Z, r, aa, A, j, g, ab, B, ac, C, ad, ae int32
	var af, s, D, h, ag, t, ah, ai, aj, ak, al, am, an, ao, e, ap int32
	var aq, ar int32
	k = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	l = l0
	f = l1
	n = l2
	o = l3
	u = k
	v = k
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	w = k
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	p = base.B2i32(l == f)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	y = o
	q = p
j:
	c = l
	z = y
	i = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = m.G1
	if Z != 0 {
		goto l
	}
	r = base.B2i32(c == 0)
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = r
	g = i
o:
	ab = m.G1
	B = 0
	if g&base.B2i32(ab == B) == B {
		goto p
	}
q:
	af = m.G1
	if af == 0 {
		goto r
	}
	D = g
s:
	h = D
a:
	ag = m.G1
	if ag == 0 {
		goto t
	}
b:
	ai = m.G1
	if ai == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 24
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = J
	f = K
	n = L
	o = N
	u = P
	v = O
	goto d
v:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 24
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
	w = W
	goto f
g:
	p = v
	goto h
i:
	if p != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	y = x
	q = x
	goto j
l:
	r = z
	goto m
n:
	if r != 0 {
		h = i
		goto a
	}
	if c&3 != 0 {
		h = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A
	g = base.B2i32(A&127007 != 28698)
	goto o
p:
	ac = m.G1
	C = 0
	if base.B2i32(ac == C)|base.B2i32(w == C) != 0 {
		goto w
	}
x:
	ae = m.G1
	if ae == 0 {
		h = g
		goto a
	}
	goto q
w:
	m.StepsLeft = b - 1
	Fn5652(m, c, q)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto v
	}
	goto x
r:
	s = base.B2i32(j&389151 == 307226)
	if base.B2i32(s == 0)&base.B2i32(j&651295 != 569370) != 0 {
		h = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 4695
	D = s
	goto s
t:
	t = c + n
	ah = base.B2i32(f != t)
	if f != t {
		c = t
		z = ah
		i = h
		goto k
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, F, G, H, I, g, J, K, L, N, c, n, t, u, O int32
	var P, Q, R, S, T, U, h, V, W, v, d, i, X, w, Y, x int32
	var Z, j, e, aa, y, ab, ac, f, ad, ae, af, z, ag, A, o, ah int32
	var p, B, ai, C, D, aj, ak, q, r, s, al, am, an, ao, ap, aq int32
	var k, ar, as, at int32
	l = 0
	E = m.G1
	if E == 2 {
		goto b
	}
	c = l0
	n = l2
	t = l
	u = l
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	h = l
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	d = t
	i = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	j = c
	e = i
i:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(h == y) != 0 {
		goto j
	}
	f = j
k:
	ad = m.G1
	if ad|f != 0 {
		goto l
	}
	o = 2
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	p = o
	B = e
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	c = J
	n = K
	t = N
	u = L
	goto c
a:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 16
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
	h = U
	goto e
f:
	W = m.G0
	v = W - 16
	m.G0 = v
	d = v
	i = base.B2i32(uint32(c-3) <= 4294967293)
	goto g
h:
	if i != 0 {
		p = c
		B = i
		goto o
	}
	w = 1
	if c != w {
		goto s
	}
	x = w
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	j = d + 12
	e = x
	goto i
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = base.B2i32(Y&-3 != 0)
	goto t
j:
	m.StepsLeft = b - 1
	ab = Fn7957(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		q = j
		r = e
		s = 0
		goto a
	}
	f = ab
	goto k
l:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	A = f
v:
	o = A
	goto m
u:
	m.StepsLeft = b - 1
	af = Fn8534(m, n, f, e)
	a = m.M
	b = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		q = f
		r = e
		s = z
		goto a
	}
	A = af
	goto v
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
p:
	C = 1
	D = 2
	m.StepsLeft = b - 1
	Fn8601(m, p, C, D)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == C {
		q = p
		r = B
		s = D
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, ap, aq, t, ar, as, u, v, at, au, av, aw, ax, ay int32
	var az, w, aA, J, aB, aC, x, k, aD, l, aE, aF, aG, aH, aI, n int32
	var aJ, aK, aL, K, L, N, aM, aN, aO, aP, aQ, aR, aS, y, aT, aU int32
	var z, O, aV, o, p, A, aW, P, aX, aY, d, aZ, B, a0, a1, a2 int32
	var Q, a3, a4, R, S, T, a5, a6, a7, a8, a9, ba, q, bb, bc, bd int32
	var U, V, be, W, bf, X, bg, bh, bi, bj, bk, bl, C, bm, bn, bo int32
	var bp, D, bq, e, f, br, Y, bs, Z, aa, c, E, r, ab, ac, ad float64
	var g, ae, af, F, ag, G, h, ah, s, i, ai, H, bt, I, aj float64
	var ak, j, al int64
	am = m.G1
	if am == 2 {
		goto j
	}
	u = l0
	v = l1
	D = float64(0)
k:
	at = m.G1
	if at == 2 {
		goto l
	}
	w = 0
m:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(w == J) != 0 {
		goto n
	}
	e = D
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	H = e
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
	W = u
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*float64)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ar
	v = as
	D = bp
	goto k
d:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = X
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = u
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = aj
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
	m.StepsLeft = b
	return 0
l:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	w = az
	goto m
n:
	m.StepsLeft = b - 1
	bq = Fn6117(m, v)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		aj = D
		X = 0
		goto d
	}
	e = bq
	goto o
p:
	f = base.F64_abs(e)
	ak = base.I64_reinterpret_f64(e)
	x = base.I32_wrap_i64(int64(uint64(ak)>>52)) & 2047
	if 1049 <= uint32(x) {
		goto u
	}
	if 1024 <= uint32(x) {
		goto v
	}
	if uint32(x) < 997 {
		i = f
		goto b
	}
	Z = base.F64_mul(e, e)
	aa = float64(1)
	c = base.F64_add(f, base.F64_div(Z, base.F64_add(base.F64_sqrt(base.F64_add(Z, aa)), aa)))
	E = float64(0)
	j = base.I64_reinterpret_f64(c)
	if j <= 4601133429810003967 {
		goto w
	}
	if uint64(j) <= 9218868437227405311 {
		goto e
	}
	s = c
c:
	i = s
b:
	if ak < 0 {
		goto x
	}
	ai = i
y:
	H = ai
	goto q
u:
	m.StepsLeft = b - 1
	br = Fn9784(m, f)
	a = m.M
	b = m.StepsLeft
	i = base.F64_add(br, float64(0.6931471805599453))
	goto b
v:
	Y = float64(1)
	m.StepsLeft = b - 1
	bs = Fn9784(m, base.F64_add(base.F64_add(f, f), base.F64_div(Y, base.F64_add(f, base.F64_sqrt(base.F64_add(base.F64_mul(e, e), Y))))))
	a = m.M
	b = m.StepsLeft
	i = bs
	goto b
f:
	s = ah
	goto c
g:
	F = base.F64_div(g, base.F64_add(g, float64(2)))
	ag = base.F64_mul(g, base.F64_mul(g, float64(0.5)))
	G = base.F64_mul(F, F)
	h = base.F64_mul(G, G)
	ah = base.F64_add(base.F64_mul(ae, float64(0.6931471803691238)), base.F64_add(g, base.F64_sub(base.F64_add(base.F64_mul(F, base.F64_add(ag, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(G, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), af), ag)))
	goto f
e:
	r = base.F64_add(c, float64(1))
	al = base.I64_reinterpret_f64(r)
	k = base.I32_wrap_i64(int64(uint64(al)>>32)) + 614242
	if uint32(k) <= 1129316351 {
		goto z
	}
	ac = E
A:
	ad = base.F64_convert_i32_s(int32(uint32(k)>>20) - 1023)
	g = base.F64_add(base.F64_reinterpret_i64(al&4294967295|base.I64_extend_i32_u(k&1048575+1072079006)<<32), float64(-1))
	ae = ad
	af = base.F64_add(base.F64_mul(ad, float64(1.9082149292705877e-10)), ac)
	goto g
w:
	if 13830554455654793216 <= uint64(j) {
		goto B
	}
	if uint32(base.I32_wrap_i64(int64(uint64(j)>>31))) < 2034237440 {
		goto C
	}
	if 13822319959671308288 <= uint64(j) {
		goto e
	}
	g = c
	ae = E
	af = E
	goto g
B:
	if base.F64_eq(c, float64(-1)) != 0 {
		ah = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	s = base.F64_div(base.F64_sub(c, c), float64(0))
	goto c
C:
	s = c
	goto c
z:
	if 1074790399 < uint32(k) {
		goto D
	}
	ab = base.F64_sub(c, base.F64_add(r, float64(-1)))
E:
	ac = base.F64_div(ab, r)
	goto A
D:
	ab = base.F64_add(base.F64_sub(c, r), float64(1))
	goto E
x:
	ai = base.F64_neg(i)
	goto y
r:
	l = 0
	aE = m.G1
	if aE == 2 {
		goto F
	}
	I = H
	K = l
	L = l
	N = l
G:
	aM = m.G1
	if aM == 2 {
		goto H
	}
	y = l
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	o = K
	p = L
	A = N
K:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(y == P) != 0 {
		goto L
	}
	d = o
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	B = p
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
Q:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto R
	}
a:
	a4 = m.G1
	if a4 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	V = 1
	be = m.G1
	if be == V {
		aj = H
		X = V
		goto d
	}
	W = U
	goto s
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	bt = *(*float64)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = bt
	K = aL
	L = aJ
	N = aK
	goto G
i:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = T
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*float64)(unsafe.Add(a, uint32(q))) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	U = 0
	goto h
H:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto I
J:
	aU = m.G0
	z = aU - 16
	m.G0 = z
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = O
	aV = *(*int32)(unsafe.Add(a, _consts[26]))
	o = O
	p = aV
	A = z
	goto K
L:
	m.StepsLeft = b - 1
	aX = Fn4462(m, o, p, 4, 20)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		R = o
		S = p
		T = 0
		goto i
	}
	d = aX
	goto M
N:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = I
	B = base.B2i32(d == 0)
	goto O
P:
	if B != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a1&8 != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a3 = m.G1
	if a3 == Q {
		R = d
		S = B
		T = Q
		goto i
	}
	goto a
S:
	m.G0 = A + 16
	U = d
	goto h
t:
	m.StepsLeft = b
	return W
}
func Fn5884(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aD, aE, aF, aG, aH, u, aI, aJ, aK, aL, f, d, Y, Z, aM int32
	var aN, aO, aP, aQ, aR, aS, I, aT, aU, aa, v, n, aV, aW, ab, aX int32
	var J, w, x, aY, ac, K, aZ, a0, a1, a2, a3, L, a4, a5, a6, y int32
	var z, o, a7, a8, a9, ba, bb, bc, bd, e, be, ad, N, bf, bg, A int32
	var bh, bi, ae, bj, c, bk, bl, p, bm, af, bn, bo, bp, ag, l, bq int32
	var br, O, bs, ah, ai, B, bt, bu, bv, C, bw, q, P, bx, by, bz int32
	var r, bA, bB, Q, bC, bD, bE, R, bF, aj, ak, al, bG, bH, bI, am int32
	var D, bJ, g, h, i, j, bK, bL, bM, bN, bO, bP, S, bQ, bR, bS int32
	var an, bT, T, bU, k, ao, bV, ap, s, E, bW, aq, U, bX, ar, as int32
	var at, V, au, bY, bZ, av, t, F, b0, aw, W, b1, ax, ay, X, b2 int32
	var az, b3, b4, aA, aB, aC, b5, b6, b7, b8, b9, ca, G, cb, cc, cd int32
	H = 0
	aD = m.G1
	if aD == 2 {
		goto j
	}
	f = l0
	d = l1
	Y = H
	Z = H
k:
	aM = m.G1
	if aM == 2 {
		goto l
	}
	I = H
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	v = Y
	n = Z
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	x = v
q:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(I == ac) != 0 {
		goto r
	}
	T = d
s:
	bU = m.G1
	if bU == 0 {
		V = T
		au = x
		goto t
	}
	k = T
	ao = x
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	at = k
w:
	V = at
	au = ao
t:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	X = au
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(I == 1) != 0 {
		goto z
	}
A:
	b4 = m.G1
	if b4 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = aI
	d = aL
	Y = aJ
	Z = aK
	goto k
f:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aC
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	m.StepsLeft = b
	return
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	I = aS
	goto m
n:
	aU = m.G0
	aa = aU - 16
	m.G0 = aa
	v = base.B2i32(d&255 == 14)
	n = aa
	goto o
p:
	if v != 0 {
		w = v
		goto d
	}
	aW = base.B2i32(d == 0)
	if d == 0 {
		w = aW
		goto d
	}
	ab = d & 3
	if ab != 0 {
		w = ab
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aX&31 - 4
	switch J {
	case 0, 16:
		w = J
	default:
		k = d
		ao = J
		goto u
	}
d:
	x = w
	goto q
r:
	K = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	y = d
	z = K
	o = K
D:
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	e = K
F:
	be = m.G1
	ad = 0
	if base.B2i32(be == ad)|base.B2i32(e == ad) != 0 {
		goto G
	}
	A = y
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto I
	}
	c = A
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	p = z
L:
	bm = m.G1
	if p != 0 {
		goto M
	}
	af = 1
N:
	if af != 0 {
		goto O
	}
	l = p
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	O = o
R:
	bs = m.G1
	if bs|O == 0 {
		goto S
	}
	B = O
T:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	C = l
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	q = C
	P = B
X:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	r = P
Z:
	bA = m.G1
	if bA == 0 {
		goto aa
	}
	Q = q
ab:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	R = Q
ad:
	bF = m.G1
	if R != 0 {
		goto ae
	}
	aj = 1
af:
	if aj == 0 {
		D = c
		goto e
	}
	ak = R
	al = r
ag:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	am = c
ai:
	D = am
e:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = m.G1
	if bT == 1 {
		aA = d
		aB = x
		aC = 0
		goto f
	}
	T = an
	goto s
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y = a4
	z = a6
	o = a5
	goto D
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = i
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	an = 0
	goto g
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	e = bd
	goto F
G:
	N = 0
	m.StepsLeft = b - 1
	bf = Fn8712(m, y, 2865, N, N)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = y
		h = z
		i = o
		j = N
		goto a
	}
	A = bf
	goto H
I:
	m.StepsLeft = b - 1
	bi = Fn7586(m, A)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bj = m.G1
	if bj == ae {
		g = A
		h = z
		i = o
		j = ae
		goto a
	}
	c = bi
	goto J
K:
	m.StepsLeft = b - 1
	bl = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	p = bl
	goto L
M:
	af = bm
	goto N
O:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 2) != 0 {
		goto ak
	}
	ag = p
al:
	l = ag
	goto P
ak:
	m.StepsLeft = b - 1
	bo = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = c
		h = p
		i = o
		j = 2
		goto a
	}
	ag = bo
	goto al
Q:
	br = *(*int32)(unsafe.Add(a, uint32(l+12)))
	O = base.B2i32(br != 1)
	goto R
S:
	m.StepsLeft = b - 1
	ah = Fn3565(m, l)
	a = m.M
	b = m.StepsLeft
	ai = base.B2i32(ah == 0)
	if ah == 0 {
		q = l
		P = ai
		goto X
	}
	B = ai
	goto T
U:
	m.StepsLeft = b - 1
	bu = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = c
		h = l
		i = B
		j = 3
		goto a
	}
	C = bu
	goto V
W:
	if C == 0 {
		ak = C
		al = B
		goto ag
	}
	D = c
	goto e
Y:
	m.StepsLeft = b - 1
	by = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = c
		h = q
		i = P
		j = 4
		goto a
	}
	r = by
	goto Z
aa:
	bB = base.B2i32(q == r)
	if q == r {
		D = c
		goto e
	}
	Q = bB
	goto ab
ac:
	m.StepsLeft = b - 1
	bD = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = c
		h = Q
		i = r
		j = 5
		goto a
	}
	R = bD
	goto ad
ae:
	aj = bF
	goto af
ah:
	m.StepsLeft = b - 1
	bH = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = c
		h = ak
		i = al
		j = 6
		goto a
	}
	am = bH
	goto ai
aj:
	an = D
	goto g
v:
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	s = k + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		goto am
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bW&8220 != 0 {
		goto an
	}
	ar = E
ao:
	as = ar
ap:
	at = as
	goto w
h:
	switch k {
	case 0:
		s = 18725124
		goto b
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if k&1 != 0 {
		goto as
	}
	ap = 18726620
at:
	s = ap
	goto b
ar:
	s = 18725120
	goto b
aq:
	s = 18725116
	goto b
as:
	ap = 18725052
	goto at
am:
	as = 0
	goto ap
an:
	aq = E
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bX&8220 != 0 {
		aq = U
		goto au
	}
	ar = U
	goto ao
x:
	bZ = *(*int32)(unsafe.Add(a, _consts[31]))
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	t = f + 4
c:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F == 0 {
		goto av
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if b0&8220 != 0 {
		goto aw
	}
	ax = F
ax:
	ay = ax
ay:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	X = bZ
	goto y
i:
	switch f {
	case 0:
		t = 18725124
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if f&1 != 0 {
		goto aB
	}
	av = 18726620
aC:
	t = av
	goto c
aA:
	t = 18725120
	goto c
az:
	t = 18725116
	goto c
aB:
	av = 18725052
	goto aC
av:
	ay = 0
	goto ay
aw:
	aw = F
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(aw+20)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if b1&8220 != 0 {
		aw = W
		goto aD
	}
	ax = W
	goto ax
z:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16995685, n)
	a = m.M
	b = m.StepsLeft
	az = 1
	b3 = m.G1
	if b3 == az {
		aA = V
		aB = X
		aC = az
		goto f
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6068(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, N, O, P, Q, R, x, S, T, b, y, U, V, W, X, Y int32
	var Z, aa, e, ab, f, ac, h, z, A, i, j, ad, B, ae, af, p int32
	var ag, d, g, ah, C, ai, aj, D, q, ak, al, k, am, an, ao, r int32
	var E, ap, F, aq, ar, as, at, au, G, av, aw, s, H, ax, ay, az int32
	var aA, aB, aC, aD, I, aE, aF, t, aG, u, v, aH, J, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, K, aQ, aR, aS, aT, aU, l, n, o, aV, aW int32
	var aX, aY, aZ, a0, L, a1, a2, a3 int32
	w = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	b = l0
	y = w
d:
	U = m.G1
	if U == 2 {
		goto e
	}
	e = w
f:
	ab = m.G1
	if ab != 0 {
		goto g
	}
	f = base.B2i32(b == 0)
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	j = f
j:
	ad = m.G1
	B = 0
	if base.B2i32(ad == B)|base.B2i32(e == B) != 0 {
		goto k
	}
	p = b
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	d = p
	g = j
b:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	D = d
	q = g
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	k = D
s:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
u:
	ao = m.G1
	if ao == 0 {
		goto v
	}
	r = k
	E = q
w:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	aU = m.G1
	if aU == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 8
	R = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	y = T
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = o
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	m.StepsLeft = c
	return 0
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	e = aa
	goto f
g:
	f = y
	goto h
i:
	if f != 0 {
		d = b
		g = f
		goto b
	}
	if b&3 != 0 {
		d = b
		g = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h&31 != 2 {
		d = b
		g = h
		goto b
	}
	z = 8194
	if h&z == z {
		D = b
		q = h
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if A != -1 {
		goto A
	}
	i = 0
B:
	if i == 0 {
		r = b
		E = i
		goto w
	}
	j = i
	goto j
A:
	i = A
	goto B
k:
	m.StepsLeft = c - 1
	ae = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	af = m.G1
	if af == 1 {
		l = b
		n = j
		o = 0
		goto a
	}
	p = ae
	goto l
m:
	m.StepsLeft = c
	return p
n:
	m.StepsLeft = c - 1
	Fn3996(m, d, 2)
	a = m.M
	c = m.StepsLeft
	C = 1
	ai = m.G1
	if ai == C {
		l = d
		n = g
		o = C
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	al = *(*int32)(unsafe.Add(a, _consts[31]))
	k = al
	goto s
t:
	m.StepsLeft = c - 1
	Fn3993(m, k, 16803726, 0)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		l = k
		n = q
		o = 2
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	F = 0
	aq = m.G1
	if aq == 2 {
		goto C
	}
	s = r
	H = F
D:
	ax = m.G1
	if ax == 2 {
		goto E
	}
	I = F
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	u = s
	v = H
H:
	aH = m.G1
	J = 0
	if base.B2i32(aH == J)|base.B2i32(I == J) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if aJ == 0 {
		goto K
	}
L:
	aT = m.G1
	if aT == 1 {
		l = r
		n = E
		o = 3
		goto a
	}
	goto y
C:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 8
	au = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = av
	H = aw
	goto D
M:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = v
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
	goto L
E:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	I = aD
	goto F
G:
	aF = m.G0
	t = aF - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	aG = *(*int32)(unsafe.Add(a, _consts[31]))
	u = aG
	v = t
	goto H
I:
	m.StepsLeft = c - 1
	Fn3993(m, u, 16995594, v)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto M
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, c, A, B, C, D, E, F, G, i int32
	var H, I, j, k, l, d, n, e, J, o, f, K, g, p, L, h int32
	var N, q, r, O, P, Q, R, S, T, U, s, V, W, X, Y, Z int32
	t = m.G1
	if t == 2 {
		goto e
	}
	c = l0
f:
	A = m.G1
	if A == 2 {
		goto g
	}
	i = 0
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	h = c
j:
	N = m.G1
	q = 0
	if base.B2i32(N == q)|base.B2i32(i == q) != 0 {
		goto k
	}
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = z
	goto f
n:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(S))) = U + s
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + s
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
	i = G
	goto h
i:
	if l1 == 0 {
		goto b
	}
	if l1&3 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = I & 31
	k = 2
	if base.B2i32(uint32(k) <= uint32(j-k))&base.B2i32(j != 28) != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	d = c + 4
a:
	n = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == n {
		g = n
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J&8220 == 0 {
		goto o
	}
	o = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(o+20)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if K&8220 != 0 {
		o = f
		goto p
	}
	g = f
d:
	if g == l1 {
		goto q
	}
	p = 0
r:
	m.StepsLeft = b
	return p
b:
	L = *(*int32)(unsafe.Add(a, _consts[31]))
	h = L
	goto j
c:
	switch c {
	case 0:
		d = 18725124
		goto a
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	if c&1 != 0 {
		goto u
	}
	l = 18726620
v:
	d = l
	goto a
t:
	d = 18725120
	goto a
s:
	d = 18725116
	goto a
u:
	l = 18725052
	goto v
o:
	g = e
	goto d
q:
	p = 6
	goto r
k:
	r = 0
	m.StepsLeft = b - 1
	Fn3993(m, h, 16899645, r)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto n
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ah, ai, aj, ak, al, i, am, an, ao, ap, d, u, c, L, aq int32
	var ar, as, at, au, av, aw, e, ax, ay, j, az, N, k, l, aA, O int32
	var aB, aC, f, aD, aE, P, v, Q, aF, aG, n, aH, R, aI, aJ, aK int32
	var aL, aM, g, aN, aO, aP, aQ, aR, w, x, y, z, S, aS, aT, aU int32
	var aV, aW, aX, aY, T, aZ, a0, U, A, B, V, a1, a2, a3, W, a4 int32
	var C, a5, X, a6, a7, a8, a9, ba, bb, bc, bd, be, h, bf, bg, bh int32
	var Y, bi, bj, D, E, bk, bl, o, bm, bn, bo, Z, F, aa, bp, ab int32
	var bq, br, bs, bt, bu, ac, bv, bw, G, ad, bx, by, bz, bA, bB, bC int32
	var bD, ae, bE, bF, H, bG, I, J, bH, af, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, ag, bQ, bR, bS, bT, bU, p, q, r, s, bV, bW, bX, bY int32
	var bZ, b0, t, b1, b2, b3 int32
	_ = a6
	K = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	d = l0
	u = l1
	c = l2
	L = K
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	e = K
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	j = L
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	l = j
j:
	aA = m.G1
	O = 0
	if base.B2i32(aA == O)|base.B2i32(e == O) != 0 {
		goto k
	}
	f = c
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	n = l
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	D = f
	E = n
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	o = d
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	bo = m.G1
	if bo == 0 {
		goto w
	}
	Z = o
	F = D
	aa = E
x:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = am
	u = ap
	c = an
	L = ao
	goto d
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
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
	e = aw
	goto f
g:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	j = base.B2i32(ay&8223 == 8194)
	goto h
i:
	if j != 0 {
		D = c
		E = j
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if N != -1 {
		goto B
	}
	k = 0
C:
	if k == 0 {
		Z = d
		F = c
		aa = k
		goto x
	}
	l = k
	goto j
B:
	k = N
	goto C
k:
	m.StepsLeft = b - 1
	aB = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		p = d
		q = c
		r = l
		s = 0
		goto a
	}
	f = aB
	goto l
m:
	aE = m.G0
	P = 16
	v = aE - P
	m.G0 = v
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	aF = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	m.StepsLeft = b - 1
	aG = Fn8587(m, aF)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + P
	n = base.B2i32(aG != 0)
	goto n
o:
	R = 0
	aI = m.G1
	if aI == 2 {
		goto D
	}
	w = f
	x = d
	y = u
	z = n
	S = R
E:
	aS = m.G1
	if aS == 2 {
		goto F
	}
	T = R
G:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	C = S
I:
	a5 = m.G1
	X = 0
	if base.B2i32(a5 == X)|base.B2i32(T == X) != 0 {
		goto J
	}
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
b:
	Y = 1
	bi = m.G1
	if bi == Y {
		p = d
		q = f
		r = n
		s = Y
		goto a
	}
	goto p
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = aN
	x = aO
	y = aP
	z = aQ
	S = aR
	goto E
M:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	goto b
F:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = aY
	goto G
H:
	a0 = m.G0
	U = 16
	A = a0 - U
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	V = B + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	a2 = Fn8588(m, a1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B+80))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(a3+U)))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a4 | 2048
	C = A
	goto I
J:
	m.StepsLeft = b - 1
	a6 = Fn8769(m, w, 3281, x, y, z)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto M
	}
	goto K
L:
	m.G0 = C + 16
	goto b
q:
	m.StepsLeft = b
	return f
s:
	bl = *(*int32)(unsafe.Add(a, _consts[31]))
	o = bl
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16803726, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		p = o
		q = D
		r = E
		s = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ab = 0
	bq = m.G1
	if bq == 2 {
		goto N
	}
	G = F
	ad = ab
O:
	bx = m.G1
	if bx == 2 {
		goto P
	}
	ae = ab
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
	I = G
	J = ad
S:
	bH = m.G1
	af = 0
	if base.B2i32(bH == af)|base.B2i32(ae == af) != 0 {
		goto T
	}
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
W:
	bT = m.G1
	if bT == 1 {
		p = Z
		q = F
		r = aa
		s = 3
		goto a
	}
	goto z
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	G = bv
	ad = bw
	goto O
X:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = I
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = J
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	goto W
P:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ae = bD
	goto Q
R:
	bF = m.G0
	H = bF - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	bG = *(*int32)(unsafe.Add(a, _consts[31]))
	I = bG
	J = H
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, I, 16995594, J)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6105(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, C, D, E, F, d, G, H, I, J, e, s, f, t, K int32
	var L, N, O, P, Q, R, k, S, T, l, c, n, U, u, v, V int32
	var W, o, X, p, Y, Z, g, h, aa, ab, q, ac, w, ad, ae, af int32
	var x, r, ag, y, z, A, ah, ai, aj, ak, al, am, i, an, ao, ap int32
	j = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	e = l0
	s = j
	f = 1
	t = j
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	k = j
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	c = s
	n = t
h:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(k == u) != 0 {
		goto i
	}
	o = e
j:
	X = m.G1
	if X != 0 {
		goto k
	}
	p = base.B2i32(o == 0)
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	g = p
	h = f
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
	q = g
p:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
t:
	af = m.G1
	if af != 0 {
		goto u
	}
	x = 0
v:
	r = x
a:
	ag = m.G1
	if ag == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 16
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = G
	s = J
	f = I
	t = H
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = A
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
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
	k = R
	goto f
g:
	T = m.G0
	l = T - 16
	m.G0 = l
	c = l
	n = l + 12
	goto h
i:
	v = 1
	m.StepsLeft = b - 1
	V = Fn3477(m, e, 17977476, v, n)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == v {
		y = e
		z = f
		A = 0
		goto b
	}
	o = V
	goto j
k:
	p = o
	goto l
m:
	if p != 0 {
		r = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Z
	h = 1
	goto n
o:
	switch g {
	case 0:
		goto t
	default:
	case 6:
		r = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838567
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	q = ab
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, q, 17977440, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	ad = m.G1
	if ad == w {
		y = q
		z = h
		A = w
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	x = h
	goto v
w:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
}
func Fn6116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aa, ab, ac, ad, ae, F, af, ag, c, G, ah, ai, aj, ak, al int32
	var am, an, i, ao, j, ap, H, aq, ar, k, as, I, at, au, l, av int32
	var s, aw, ax, n, ay, az, J, aA, o, aB, K, aC, aD, L, aE, t int32
	var aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, p, q, u, r int32
	var v, N, aQ, g, aR, aS, aT, aU, aV, aW, aX, w, aY, O, x, aZ int32
	var a0, d, a1, a2, P, h, a3, y, z, Q, a4, A, R, a5, S, a6 int32
	var a7, T, U, V, W, a8, a9, ba, bb, bc, bd, f, be, bf, bg, X int32
	var bh, Y, B, bi, C, D, bj, bk, bl, bm, bn, bo, Z, bp, bq, br int32
	E = 0
	aa = m.G1
	if aa == 2 {
		goto h
	}
	c = l0
	G = E
i:
	ah = m.G1
	if ah == 2 {
		goto j
	}
	i = E
k:
	ao = m.G1
	if ao != 0 {
		goto l
	}
	j = base.B2i32(c == 0)
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	k = j
o:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(i == I) != 0 {
		goto p
	}
	l = k
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	s = l
b:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	n = s
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	o = n
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	K = o
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
z:
	L = K
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	Y = c
C:
	B = Y
c:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 8
	ae = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = af
	G = ag
	goto i
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = D
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = C
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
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
	i = an
	goto k
l:
	j = G
	goto m
n:
	if j != 0 {
		s = j
		goto b
	}
	H = c & 3
	if H != 0 {
		s = H
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&31 == 4 {
		B = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[47]))
	k = ar
	goto o
p:
	m.StepsLeft = b - 1
	at = Fn6075(m, c, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = k
		D = 0
		goto a
	}
	l = at
	goto q
r:
	if l != 0 {
		K = l
		goto x
	}
	m.StepsLeft = b
	return 2
s:
	ax = *(*int32)(unsafe.Add(a, _consts[47]))
	n = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn6075(m, c, n)
	a = m.M
	b = m.StepsLeft
	J = 1
	aA = m.G1
	if aA == J {
		C = n
		D = J
		goto a
	}
	o = az
	goto v
w:
	if o != 0 {
		L = o
		goto A
	}
	m.StepsLeft = b
	return 2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 == 4 {
		B = c
		goto c
	}
	goto z
B:
	t = 0
	aF = m.G1
	if aF == 2 {
		goto E
	}
	p = c
	q = 4
	u = 16798879
	r = 3505
	v = t
	N = t
F:
	aQ = m.G1
	if aQ != 0 {
		goto G
	}
	g = 2
H:
	aR = m.G1
	if aR == 2 {
		goto I
	}
	w = t
J:
	aY = m.G1
	O = 0
	if base.B2i32(aY == O)|base.B2i32(w == O) != 0 {
		goto K
	}
	d = v
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	A = q
	R = g
N:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
P:
	a7 = m.G1
	if a7 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		C = L
		D = 2
		goto a
	}
	Y = X
	goto C
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = W
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	X = 0
	goto d
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = aK
	q = aL
	u = aM
	r = aN
	v = aO
	N = aP
	goto F
G:
	g = N
	goto H
I:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	w = aX
	goto J
K:
	x = 0
	m.StepsLeft = b - 1
	aZ = Fn8762(m, p, r, x, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		T = q
		U = g
		V = v
		W = x
		goto e
	}
	d = aZ
	goto L
M:
	switch d - 2 {
	case 0, 8:
		Q = g
		goto R
	default:
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	y = g
	z = a2 & 31
g:
	if z != q {
		goto S
	}
	Q = d
R:
	X = Q
	goto d
S:
	m.StepsLeft = b - 1
	a4 = Fn7947(m, r)
	a = m.M
	b = m.StepsLeft
	A = a4
	R = y
	goto N
f:
	P = 1
	h = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(h) <= 5)&(int32(base.Ui32(int32(43))>>(uint(h)%32))&P) == 0 {
		y = h
		z = d&P | 20
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[48])))
	y = h
	z = a3
	goto g
O:
	m.StepsLeft = b - 1
	Fn4040(m, p, u, A, d)
	a = m.M
	b = m.StepsLeft
	S = 1
	a6 = m.G1
	if a6 == S {
		T = A
		U = R
		V = d
		W = S
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b
	return B
}
func Fn6221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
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
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	f = B
	h = C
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn5868(m, i, 83, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 21248
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn6230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, v, w, x, y, d, z, A, B, C, D, E, g, i, j int32
	var k, f, n, F, G, H, I, J, K, L, o, N, O, h, P, p int32
	var q, Q, R, b, S, r, s, T, U, V, W, X, Y, Z, aa, e int32
	var ab, ac, ad int32
	var t, ae, af int64
	l = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	k = l3
	f = l4
	n = l
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	o = l
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	h = n
f:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(o == p) != 0 {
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
	i = A
	j = B
	k = C
	f = D
	n = E
	goto b
j:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 24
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
	h = O
	goto f
g:
	q = 0
	m.StepsLeft = c - 1
	Q = Fn5868(m, h, q, 40)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ae = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = af
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	r = g + 208
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T&32767 | U<<15
	m.StepsLeft = c
	return b
}
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, j, v, n, k int32
	var w, an, ao, ap, aq, ar, as, at, x, au, G, o, av, aw, ax, ay int32
	var az, y, aA, aB, aC, p, e, H, aD, aE, aF, aG, aH, aI, aJ, z int32
	var aK, I, J, A, K, aL, L, q, aM, r, B, g, N, aN, s, O int32
	var P, aO, Q, R, f, aP, aQ, t, C, aR, S, aS, h, d, aT, D int32
	var aU, T, aV, U, V, W, aW, aX, aY, aZ, a0, a1, E, a2, a3, a4 int32
	var a5, a6, a7, u, a8, a9, X, ba, b, bb, Y, Z, bc, bd, aa, ab int32
	var be, bf, bg, bh, bi, bj, l, bk, bl, bm int32
	var ac, bn, bo int64
	F = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	j = l0
	v = l1
	n = l2
	k = l3
	w = F
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	x = F
h:
	au = m.G1
	G = 0
	if base.B2i32(au == G)|base.B2i32(x == G) != 0 {
		goto i
	}
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	u = w
l:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(x == 1) != 0 {
		goto m
	}
	b = u
n:
	bb = m.G1
	if bb == 0 {
		goto o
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
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = ai
	v = aj
	n = ak
	k = al
	w = am
	goto f
c:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ab
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = c
	return 0
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	x = at
	goto h
i:
	o = 0
	av = m.G1
	if av == 2 {
		goto p
	}
	p = j
	e = n
	H = o
q:
	aD = m.G1
	if aD == 2 {
		goto r
	}
	z = o
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	J = o
	A = H
	K = o
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	t = e
	C = A
w:
	aR = m.G1
	S = 0
	if base.B2i32(aR == S)|base.B2i32(z == S) != 0 {
		goto x
	}
y:
	h = t
	d = C
a:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	D = h
A:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(z == 1) != 0 {
		goto B
	}
b:
	a5 = m.G1
	if a5 == 1 {
		aa = w
		ab = 0
		goto c
	}
	goto j
p:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	p = aA
	e = aB
	H = aC
	goto q
d:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	goto b
r:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	z = aJ
	goto s
t:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = I
	A = 0
	K = base.B2i32(I&32512 == 20224)
	goto u
v:
	if K != 0 {
		goto C
	}
	r = e
	B = J
	g = A
D:
	switch int32(uint32(B)>>8)&127 - 76 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		s = r
		O = B
	}
G:
	if O&32512 != 11008 {
		h = s
		d = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+32)))
	if P != 0 {
		goto H
	}
	Q = s
I:
	R = Q + 24
J:
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == 0 {
		h = f
		d = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP&32512 != 11520 {
		h = f
		d = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if aQ != 0 {
		h = f
		d = g
		goto a
	}
	t = f + 4
	C = g
	goto w
C:
	L = *(*int32)(unsafe.Add(a, uint32(e+28)))
	q = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if q == 0 {
		h = q
		d = L
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	r = q
	B = aM
	g = L
	goto D
E:
	N = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(N)))
	s = N
	O = aN
	goto G
F:
	R = r + 28
	goto J
H:
	aO = *(*int32)(unsafe.Add(a, uint32(P+28)))
	Q = aO
	goto I
x:
	m.StepsLeft = c - 1
	Fn6219(m, p, t, 16791280)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		U = t
		V = C
		W = 0
		goto d
	}
	goto y
z:
	if d == 0 {
		goto b
	}
	D = d + 4
	goto A
B:
	m.StepsLeft = c - 1
	Fn6219(m, p, D, 16791244)
	a = m.M
	c = m.StepsLeft
	T = 1
	aV = m.G1
	if aV == T {
		U = D
		V = d
		W = T
		goto d
	}
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+204)))
	u = a7
	goto l
m:
	m.StepsLeft = c - 1
	a9 = Fn5868(m, u, 103, 36)
	a = m.M
	c = m.StepsLeft
	X = 1
	ba = m.G1
	if ba == X {
		aa = u
		ab = X
		goto c
	}
	b = a9
	goto n
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 26368
	bn = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = bo
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 146
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	Y = j + 208
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc&32767 | bd<<15
	m.StepsLeft = c
	return b
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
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
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	f = B
	h = C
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn5868(m, i, 90, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23040
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn6271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, g, j, k int32
	var f, h, n, E, F, G, H, I, J, K, o, L, N, i, O, p int32
	var P, Q, b, R, q, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae, af, ag int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	j = l1
	k = l2
	f = l3
	h = l4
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
	i = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = i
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
	f = B
	h = C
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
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
	i = N
	goto f
g:
	m.StepsLeft = c - 1
	P = Fn5868(m, i, 91, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23296
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	q = g + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ag
	m.StepsLeft = c
	return b
}
func Fn6308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, x, y, z, A, f, B, C, D, E, e, g, h, d, F, G int32
	var H, I, J, K, L, l, N, n, o, O, P, i, Q, R, j, S int32
	var T, p, U, b, V, q, r, W, X, s, t, u, Y, Z, aa, ab int32
	var ac, ad, k, ae, af, ag int32
	var v, ah, ai int64
	w = m.G1
	if w == 2 {
		goto b
	}
	e = l0
	g = l1
	h = l2
	d = l3
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	l = 0
e:
	N = m.G1
	n = 0
	if base.B2i32(N == n)|base.B2i32(l == n) != 0 {
		goto f
	}
	i = g
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	j = h
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(l == 1) != 0 {
		goto j
	}
	b = j
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = B
	g = C
	h = D
	d = E
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
	m.StepsLeft = c
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto e
f:
	o = 0
	m.StepsLeft = c - 1
	O = Fn6215(m, e, g, h, o, d)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		s = g
		t = h
		u = o
		goto a
	}
	i = O
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(e+204)))
	j = R
	goto i
j:
	m.StepsLeft = c - 1
	T = Fn5868(m, j, 11, 32)
	a = m.M
	c = m.StepsLeft
	p = 1
	U = m.G1
	if U == p {
		s = i
		t = j
		u = p
		goto a
	}
	b = T
	goto k
l:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = v
	*(*int64)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2816
	ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(i+32))) = b
	q = e + 208
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	m.StepsLeft = c
	return b
}
func Fn6317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, S, T, U, V, W, e, X, Y, Z, aa, ab, f, j, t, B int32
	var C, ac, ad, ae, af, ag, ah, ai, g, aj, D, ak, c, k, al, E int32
	var am, F, u, an, ao, ap, aq, ar, G, as, at, v, w, au, av, aw int32
	var ax, ay, az, aA, x, aB, H, aC, aD, y, aE, aF, I, aG, d, aH int32
	var J, K, aI, aJ, aK, aL, aM, aN, L, aO, aP, aQ, N, aR, l, aS int32
	var h, aT, aU, O, aV, n, aW, aX, P, o, z, aY, aZ, a0, Q, a1 int32
	var A, R, a2, a3, p, q, r, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	s = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	f = l0
	j = l1
	t = l2
	B = s
	C = s
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	g = s
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	c = B
	k = C
j:
	al = m.G1
	if k != 0 {
		goto k
	}
	E = 1
l:
	if E != 0 {
		goto m
	}
	h = f
n:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	n = c
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	P = h
r:
	o = P
	z = n
s:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
	Q = o
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	A = Q
	R = z
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto x
	}
b:
	m.StepsLeft = b
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = X
	j = ab
	t = Y
	B = Z
	C = aa
	goto f
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = r
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = b
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto h
i:
	D = f + 136
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	c = D
	k = ak
	goto j
k:
	E = al
	goto l
m:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(g == F) != 0 {
		goto y
	}
	l = f
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	h = l
	goto n
y:
	u = 0
	an = m.G1
	if an == 2 {
		goto B
	}
	v = u
	w = u
C:
	au = m.G1
	if au == 2 {
		goto D
	}
	x = u
E:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(x == H) != 0 {
		goto F
	}
	y = w
G:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(x == 1) != 0 {
		goto H
	}
	d = v
I:
	aH = m.G1
	if aH == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		p = f
		q = c
		r = 0
		goto a
	}
	l = N
	goto z
B:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	at = *(*int32)(unsafe.Add(a, uint32(G)+4))
	v = as
	w = at
	goto C
d:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 8
	N = 0
	goto c
D:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	x = aA
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		J = w
		K = 0
		goto d
	}
	y = aC
	goto G
H:
	m.StepsLeft = b - 1
	aF = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	I = 1
	aG = m.G1
	if aG == I {
		J = y
		K = I
		goto d
	}
	d = aF
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(d))) = 770
	N = d
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	o = l
	z = c
	goto s
o:
	m.StepsLeft = b - 1
	aU = Fn7464(m, k, j, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aV = m.G1
	if aV == O {
		p = h
		q = c
		r = O
		goto a
	}
	n = aU
	goto p
q:
	if n != 0 {
		A = h
		R = n
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+136)))
	P = aX
	goto r
t:
	m.StepsLeft = b - 1
	aZ = Fn7467(m, o, j, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		p = o
		q = z
		r = 2
		goto a
	}
	Q = aZ
	goto u
v:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn6219(m, A, t, 16877726)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		p = A
		q = R
		r = 3
		goto a
	}
	goto b
	goto b
}
func Fn6366(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, z, A, B, C, D, d, E, F, G, H, b, o, p, e, I int32
	var J, K, L, N, O, P, q, Q, r, R, f, l, S, T, s, U int32
	var g, V, t, W, X, u, Y, Z, v, h, w, aa, n, x, ab, ac int32
	var y, i, ad, ae, af, ag, ah, ai, aj, j, ak, al, am int32
	k = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	b = l0
	o = k
	p = k
	e = 1
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	q = k
f:
	Q = m.G1
	if Q == 0 {
		goto g
	}
	f = o
	l = p
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	g = l
j:
	V = m.G1
	t = 0
	if base.B2i32(V == t)|base.B2i32(q == t) != 0 {
		goto k
	}
	u = e
l:
	Y = m.G1
	if Y == 0 {
		goto m
	}
	v = f
n:
	h = v
	w = g
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	y = w
q:
	i = y
a:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = E
	o = H
	p = G
	e = F
	goto d
s:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
	m.StepsLeft = c
	return 0
e:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+40)))
	R = *(*int32)(unsafe.Add(a, uint32(b+44)))
	f = r
	l = base.B2i32(uint32(R) <= uint32(r))
	goto h
i:
	if l != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+240))))
	if T&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+32)))
	U = base.B2i32(uint32(s) < 2)
	if uint32(s) < 2 {
		h = f
		w = U
		goto o
	}
b:
	g = -1
	goto j
k:
	m.StepsLeft = c - 1
	W = Fn6365(m, b, e)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto s
	}
	u = W
	goto l
m:
	if u != 0 {
		i = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+40)))
	v = Z
	goto n
p:
	n = h + 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != 13 {
		i = x
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if uint32(ab) <= uint32(n) {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ac != 10 {
		i = 13
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = h + 2
	y = 10
	goto q
t:
	m.StepsLeft = c
	return 13
r:
	m.StepsLeft = c
	return i
}
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, N, O, P, Q, c, R, S, T, U, V, d, k, e, x int32
	var y, W, X, Y, Z, aa, ab, ac, z, ad, A, l, n, o, p, B int32
	var ae, af, C, q, D, E, r, s, F, g, ag, t, G, ah, h, u int32
	var i, v, ai, H, aj, ak, I, al, J, K, w, am, an, ao, ap, aq int32
	var ar, as, f, at, au, av int32
	j = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	d = l0
	k = l1
	e = l2
	x = j
	y = j
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	z = j
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	r = k
	s = e
	F = x
	g = y
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	h = d
	u = r
	i = s
	v = F
i:
	ai = m.G1
	H = 0
	if base.B2i32(ai == H)|base.B2i32(z == H) != 0 {
		goto j
	}
	I = h
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	K = i
m:
	w = K
a:
	am = m.G1
	if am == 0 {
		goto n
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
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = R
	k = V
	e = S
	x = T
	y = U
	goto c
o:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 20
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
	A = *(*int32)(unsafe.Add(a, uint32(d+44)))
	l = *(*int32)(unsafe.Add(a, uint32(d+40)))
	n = l + e
	if uint32(A) <= uint32(n-1) {
		goto p
	}
	if e != 0 {
		goto q
	}
r:
	E = 0
s:
	if E != 0 {
		goto t
	}
	r = base.B2i32(uint32(A) <= uint32(n))
	s = 1
	F = l
	g = n
	goto g
p:
	m.StepsLeft = b
	return 0
q:
	o = l
	p = k
	B = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = ae - af
	if C != 0 {
		E = C
		goto s
	}
	q = 1
	D = B - q
	if D != 0 {
		o = o + q
		p = p + q
		B = D
		goto u
	}
	goto r
t:
	m.StepsLeft = b
	return 0
h:
	if r != 0 {
		w = s
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == 33 {
		goto v
	}
	if t == 63 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+156)))
	ah = *(*int32)(unsafe.Add(a, uint32(G+48)))
	h = G
	u = t
	i = 0
	v = ah
	goto i
v:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	aj = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, u, 13, h)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto o
	}
	I = aj
	goto k
l:
	if I != 0 {
		w = i
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	K = base.B2i32(J&255 != 95) & base.B2i32(0 <= J)
	goto m
n:
	m.StepsLeft = b
	return w
}
func Fn6433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, as, at, au, av, aw, w, ax, ay, az, k, O, x, aA, aB, aC int32
	var aD, aE, aF, aG, l, aH, aI, P, f, aJ, Q, R, aK, aL, h, aM int32
	var aN, g, S, aO, T, aP, U, aQ, V, i, n, W, aR, aS, y, aT int32
	var aU, aV, aW, aX, z, aY, aZ, a0, j, X, Y, a1, a2, a3, a4, a5 int32
	var a6, a7, Z, a8, aa, a9, o, p, ba, ab, A, bb, bc, d, bd, B int32
	var ac, be, ad, ae, bf, bg, bh, bi, bj, bk, C, bl, bm, bn, af, ag int32
	var bo, ah, D, bp, q, bq, ai, E, br, bs, bt, bu, bv, r, bw, bx int32
	var by, bz, e, s, aj, F, bA, bB, bC, bD, bE, bF, bG, G, bH, bI int32
	var t, bJ, ak, bK, bL, c, bM, H, bN, bO, al, bP, bQ, am, bR, an int32
	var ao, ap, bS, bT, bU, bV, bW, bX, u, bY, bZ, b0, I, b1, aq, ar int32
	var b2, J, K, L, b3, b4, b5, b6, b7, b8, N, b9, ca, cb int32
	v = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	k = l0
	O = v
	x = v
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	l = v
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	f = O
l:
	aJ = m.G1
	Q = 0
	if base.B2i32(aJ == Q)|base.B2i32(l == Q) != 0 {
		goto m
	}
	h = k
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	i = h
	n = x
p:
	W = 1
	aR = m.G1
	if aR|n == 0 {
		D = i<<(uint(W)%32) | W
		goto q
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	ah = i
s:
	D = ah
q:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	q = D
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	aq = q
w:
	ar = aq
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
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
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = ax
	O = az
	x = ay
	goto h
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = L
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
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
	l = aG
	goto j
k:
	aI = m.G0
	P = aI - 16
	m.G0 = P
	f = P
	goto l
m:
	R = 0
	m.StepsLeft = b - 1
	aK = Fn6429(m, k, R)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		J = k
		K = x
		L = R
		goto a
	}
	h = aK
	goto n
o:
	if h == 0 {
		ar = 2
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	g = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if g == 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	if S&31 == 5 {
		U = g
		goto z
	}
d:
	if S&8192 != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+20)))
	T = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aP
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	V = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	i = V
	n = base.B2i32(V+1073741824 < 0)
	goto p
A:
	T = g + 12
	goto B
r:
	y = 0
	aT = m.G1
	if aT == 2 {
		goto C
	}
	j = i
	X = y
	Y = y
D:
	a1 = m.G1
	if a1 == 2 {
		goto E
	}
	Z = y
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
	o = X
	p = Y
H:
	ba = m.G1
	ab = 0
	if base.B2i32(ba == ab)|base.B2i32(Z == ab) != 0 {
		goto I
	}
	d = o
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = 1
	bo = m.G1
	if bo == ag {
		J = i
		K = n
		L = ag
		goto a
	}
	ah = af
	goto s
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j = aY
	X = aZ
	Y = a0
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
	C = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	af = 0
	goto e
E:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = a7
	goto F
G:
	aa = j >> 31
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	o = a9
	p = aa ^ j - aa
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	bb = Fn3252(m, o, A, A)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == A {
		goto L
	}
	d = bb
	goto J
K:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&16384 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = p
	ad = B
	ae = 1
N:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ae
	if j < 0 {
		goto O
	}
P:
	af = d
	goto e
M:
	ac = B&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ad = ac
	ae = p
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d))) = ad & -8193
	goto P
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	q = f + 8
	goto u
v:
	ai = 2
	E = 0
	br = m.G1
	if br == ai {
		goto Q
	}
	e = ai
	s = q
	aj = E
	F = E
R:
	bA = m.G1
	if bA == 2 {
		goto S
	}
	G = E
T:
	bH = m.G1
	if bH == 0 {
		goto U
	}
	t = aj
V:
	bJ = m.G1
	ak = 0
	if base.B2i32(bJ == ak)|base.B2i32(G == ak) != 0 {
		goto W
	}
	c = t
X:
	bM = m.G1
	if bM != 0 {
		goto Y
	}
	H = base.B2i32(e <= 0)
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
ab:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(G == 1) != 0 {
		goto ac
	}
ad:
	bQ = m.G1
	if bQ == 0 {
		goto ae
	}
b:
	bR = m.G1
	if bR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		J = q
		K = n
		L = 2
		goto a
	}
	aq = I
	goto w
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = bw
	s = bz
	aj = bx
	F = by
	goto R
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ao
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	I = 0
	goto c
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	G = bG
	goto T
U:
	bI = *(*int32)(unsafe.Add(a, _consts[20]))
	t = bI
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn3063(m, t, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		an = t
		ao = F
		ap = 0
		goto f
	}
	c = bK
	goto X
Y:
	H = F
	goto Z
aa:
	if H != 0 {
		goto b
	}
	if s == 0 {
		goto b
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, s, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bP = m.G1
	if bP == al {
		an = c
		ao = H
		ap = al
		goto f
	}
	goto ad
ae:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am&-4161537 | e<<15
	I = c
	goto c
af:
	I = c
	goto c
y:
	m.G0 = f + 16
	m.StepsLeft = b
	return ar
}
func Fn6490(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, x, ab, o, ac, i, j, ad, y int32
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
	if n == 18074624 {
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
	Fn4019(m, h, 18074624)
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
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(x+16)))
	o = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if o&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ac = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ac
v:
	x = w
	goto w
x:
	m.StepsLeft = b
	return o<<8 | 14
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16892237)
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
func Fn6491(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, k, H, I, J, c, e, q, K, L, N int32
	var O, P, Q, R, l, S, d, T, U, r, s, t, g, h, V, n int32
	var u, W, v, X, Y, Z, w, aa, x, ab, ac, o, ad, i, j, ae int32
	var y, af, ag, z, A, B, ah, ai, aj, ak, al, am, p, an, ao, ap int32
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
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ag = m.G1
	if ag == 0 {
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
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	if n == 18074624 {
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
	Fn4019(m, h, 18074624)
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
	if g&1 != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa
w:
	ab = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	o = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	if o&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ad = Fn7945(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ad
v:
	x = w
	goto w
x:
	m.StepsLeft = b
	return o<<8 | 14
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16892237)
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
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, y, z, A, B, C, h, D, E, F, b, i, l, G, H, I int32
	var J, K, L, N, j, O, P, n, c, o, p, Q, R, S, e, q int32
	var T, r, U, s, t, V, W, X, g, Y, Z, u, aa, v, ab, w int32
	var x, ac, ad, ae, af, ag, ah, k, ai, aj, ak int32
	f = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	i = l2
	l = f
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	j = f
e:
	O = m.G1
	if O == 0 {
		goto f
	}
	c = l
	o = f
	p = f
g:
	Q = m.G1
	if Q|p == 0 {
		goto h
	}
i:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(j == s) != 0 {
		goto j
	}
k:
	W = m.G1
	if W == 0 {
		goto l
	}
m:
	X = m.G1
	if X == 0 {
		goto n
	}
	g = b
o:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
	v = g
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = D
	i = E
	l = F
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 12
	m.StepsLeft = d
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
	P = m.G0
	n = P - 16
	m.G0 = n
	c = n
	o = 1
	p = base.B2i32(b <= 0)
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if b != 1 {
		goto s
	}
	e = o
	q = 2
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if uint32(b) <= uint32(e) {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(e<<2+l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	r = e + 1
v:
	if b == r {
		goto m
	}
	goto i
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = 2
	q = S
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	r = e
	goto v
j:
	t = 1
	m.StepsLeft = d - 1
	Fn8601(m, b, t, 3)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == t {
		w = b
		x = 0
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	g = b + 1
	goto o
p:
	m.StepsLeft = d - 1
	Z = Fn8789(m, g, c, 2)
	a = m.M
	d = m.StepsLeft
	u = 1
	aa = m.G1
	if aa == u {
		w = g
		x = u
		goto a
	}
	v = Z
	goto q
r:
	m.G0 = c + 16
	m.StepsLeft = d
	return v
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, P, Q, R, S, T, d, U, V, W, X, Y, Z, f, o, p int32
	var q, r, s, aa, ab, ac, ad, ae, af, ag, j, ah, D, k, ai, aj int32
	var ak, al, am, g, an, ao, ap, aq, ar, t, u, l, E, F, as, at int32
	var au, av, aw, ax, ay, G, az, aA, v, H, aB, aC, aD, w, x, aE int32
	var I, aF, aG, J, aH, aI, aJ, aK, aL, aM, aN, h, aO, aP, aQ, K int32
	var aR, c, aS, L, aT, aU, N, n, aV, O, aW, aX, aY, aZ, y, a0 int32
	var a1, a2, a3, z, A, B, C, a4, a5, a6, a7, a8, a9, e, ba, bb int32
	var bc int32
	i = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	f = l0
	o = l1
	p = l2
	q = i
	r = i
	s = i
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	j = i
g:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(j == D) != 0 {
		goto h
	}
	c = r
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	n = q
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	y = f
o:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = U
	o = Z
	p = V
	q = X
	r = Y
	s = W
	goto e
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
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
	k = 0
	ai = m.G1
	if ai == 2 {
		goto t
	}
	t = k
	u = 96
	l = 18074892
	E = k
	F = k
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	G = k
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	w = E
	x = F
y:
	aE = m.G1
	I = 0
	if base.B2i32(aE == I)|base.B2i32(G == I) != 0 {
		goto z
	}
	J = l
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		z = f
		A = q
		B = r
		C = 0
		goto a
	}
	c = K
	goto i
t:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = an
	u = ao
	l = ap
	E = ar
	F = aq
	goto u
C:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 20
	K = 0
	goto c
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	G = ay
	goto w
x:
	aA = m.G0
	v = aA - 16
	m.G0 = v
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	aB = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	w = aD
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aF = Fn4474(m, w, t, u, l)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto C
	}
	J = aF
	goto A
B:
	m.G0 = x + 16
	K = J
	goto c
j:
	L = c + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aT&1 != 0 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aU
E:
	n = N
	goto k
D:
	N = L
	goto E
l:
	m.StepsLeft = b - 1
	Fn6545(m, f, o, p, c)
	a = m.M
	b = m.StepsLeft
	O = 1
	aW = m.G1
	if aW == O {
		z = f
		A = n
		B = c
		C = O
		goto a
	}
	goto m
n:
	if s != 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n+33))))
	if aY&32 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	y = aZ
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, y, 16896338, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		z = y
		A = n
		B = c
		C = 2
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return c
}
func Fn6553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aj, ak, al, am, an, g, ao, ap, aq, ar, h, i, c, J, as int32
	var at, au, av, aw, ax, ay, d, az, K, L, aA, aB, N, r, s, aC int32
	var O, P, aD, aE, aF, aG, aH, t, aI, aJ, aK, u, e, v, aL, aM int32
	var aN, aO, aP, aQ, aR, w, aS, aT, j, aU, Q, R, aV, aW, k, aX int32
	var aY, x, aZ, a0, S, a1, T, a2, U, V, W, a3, a4, a5, a6, a7 int32
	var a8, y, a9, ba, bb, X, bc, z, bd, A, be, bf, Y, bg, Z, bh int32
	var bi, aa, l, bj, ab, bk, bl, bm, bn, bo, B, bp, bq, br, C, f int32
	var D, bs, bt, bu, bv, bw, bx, by, E, bz, bA, n, bB, ac, ad, bC int32
	var bD, F, bE, bF, G, bG, bH, ae, bI, bJ, af, ag, ah, bK, bL, bM int32
	var bN, bO, bP, H, bQ, bR, bS, bT, bU, ai, bV, bW, bX, o, p, bY int32
	var bZ, b0, b1, b2, b3, q, b4, b5, b6 int32
	_, _ = bH, bV
	I = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	h = l0
	i = l1
	c = l2
	J = I
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	d = I
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = h
	s = J
k:
	aC = m.G1
	O = 0
	if base.B2i32(aC == O)|base.B2i32(d == O) != 0 {
		goto l
	}
	z = r
m:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
	Y = z
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	l = Y
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 3) != 0 {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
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
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ao
	i = ar
	c = ap
	J = aq
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = p
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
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
	d = ay
	goto i
j:
	K = h + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aA = base.B2i32(L&32 == 0)
	if L&32 == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	N = aB
x:
	r = aA
	s = N
	goto k
w:
	N = K
	goto x
l:
	P = 0
	aD = m.G1
	if aD == 2 {
		goto y
	}
	u = c
	e = s
	v = P
z:
	aL = m.G1
	if aL == 2 {
		goto A
	}
	w = P
B:
	aS = m.G1
	if aS == 0 {
		goto C
	}
	j = u
D:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(w == Q) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	k = j
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	x = v
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(w == 1) != 0 {
		goto K
	}
	T = k
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		o = r
		p = 0
		goto a
	}
	z = X
	goto m
y:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = aI
	e = aJ
	v = aK
	goto z
c:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = W
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	X = 0
	goto b
A:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto B
C:
	if e != 0 {
		k = u
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	j = aT
	goto D
E:
	R = 0
	m.StepsLeft = b - 1
	Fn3993(m, j, 16845420, R)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = j
		V = v
		W = R
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	aY = Fn9840(m, e)
	a = m.M
	b = m.StepsLeft
	x = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn7565(m, k, e, x)
	a = m.M
	b = m.StepsLeft
	S = 1
	a1 = m.G1
	if a1 == S {
		U = k
		V = x
		W = S
		goto c
	}
	T = a0
	goto L
M:
	X = T
	goto b
n:
	A = 1
	m.StepsLeft = b - 1
	be = Fn7565(m, c, 16942858, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == A {
		o = z
		p = A
		goto a
	}
	Y = be
	goto o
p:
	Z = i + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bh&32 != 0 {
		goto N
	}
	aa = Z
O:
	l = aa
	goto q
N:
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi
	goto O
r:
	ab = 0
	bk = m.G1
	if bk == 2 {
		goto P
	}
	C = c
	f = l
	D = ab
Q:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	E = ab
S:
	bz = m.G1
	if bz == 0 {
		goto T
	}
	n = C
U:
	bB = m.G1
	ac = 0
	if base.B2i32(bB == ac)|base.B2i32(E == ac) != 0 {
		goto V
	}
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	F = n
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	G = D
aa:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
ac:
	bJ = m.G1
	if bJ == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		o = l
		p = 2
		goto a
	}
	goto s
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = bp
	f = bq
	D = br
	goto Q
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	goto d
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	E = by
	goto S
T:
	if f != 0 {
		F = C
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, _consts[6]))
	n = bA
	goto U
V:
	ad = 0
	m.StepsLeft = b - 1
	Fn3993(m, n, 16845420, ad)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		af = n
		ag = D
		ah = ad
		goto e
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	bF = Fn9840(m, f)
	a = m.M
	b = m.StepsLeft
	G = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	bH = Fn7565(m, F, f, G)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bI = m.G1
	if bI == ae {
		af = F
		ag = G
		ah = ae
		goto e
	}
	goto ac
t:
	ai = 1
	m.StepsLeft = b - 1
	bV = Fn7565(m, c, 17013876, ai)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == ai {
		o = l
		p = 3
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 0
}
func Fn6592(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, k, I, J, K, c, e, p, L, N, O int32
	var P, Q, R, S, l, T, d, U, V, q, r, s, g, h, W, n int32
	var t, X, u, Y, Z, aa, v, ab, w, x, y, i, j, ac, z, ad int32
	var ae, A, B, C, af, ag, ah, ai, aj, ak, o, al, am, an int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	L = m.G1
	if L == 2 {
		goto e
	}
	l = f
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
	s = f
	g = e
	h = d
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(l == u) != 0 {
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
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 12
	H = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = I
	e = K
	p = J
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 12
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
	l = S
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
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 12 {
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
	if n == 18074828 {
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
	Fn4019(m, h, 18074828)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		A = g
		B = h
		C = 0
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
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab
w:
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x&255 != 127 {
		goto x
	}
	y = int32(uint32(x)>>7)&510 | 1
y:
	m.StepsLeft = b
	return y
v:
	w = v
	goto w
x:
	y = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16799999)
	a = m.M
	b = m.StepsLeft
	z = 1
	ad = m.G1
	if ad == z {
		A = i
		B = j
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6594(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, F, G, H, I, k, J, K, L, c, e, q, N, O, P int32
	var Q, R, S, T, l, U, d, V, W, r, s, t, g, h, X, n int32
	var u, Y, v, Z, aa, ab, w, ac, x, ad, y, o, z, i, j, ae int32
	var A, af, ag, B, C, D, ah, ai, aj, ak, al, am, p, an, ao, ap int32
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	e = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = f
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	d = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	t = f
	g = e
	h = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(l == v) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa == 0 {
		goto o
	}
p:
	ab = m.G1
	if ab == 0 {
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
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = J
	e = L
	q = K
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = D
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = B
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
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
	if n == 18074828 {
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
	Fn4019(m, h, 18074828)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		B = g
		C = h
		D = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = c + 20
	if g&1 != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ad & 127
	o = 1
	if 126 <= uint32(y-o) {
		goto x
	}
	z = y<<(uint(o)%32) | o
y:
	m.StepsLeft = b
	return z
v:
	x = w
	goto w
x:
	z = 2
	goto y
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16799999)
	a = m.M
	b = m.StepsLeft
	A = 1
	af = m.G1
	if af == A {
		B = i
		C = j
		D = A
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, ak, al, am, an, f, ao, ap, aq, ar, as, k, l, g, K int32
	var L, at, au, av, aw, ax, ay, az, n, aA, aB, u, N, aC, v, O int32
	var aD, aE, c, w, aF, P, aG, aH, d, aI, aJ, o, aK, aL, aM, aN int32
	var aO, aP, Q, aQ, aR, p, x, aS, aT, aU, aV, aW, aX, aY, aZ, R int32
	var a0, a1, S, a2, a3, a4, a5, a6, a7, a8, T, a9, ba, bb, U, V int32
	var bc, q, bd, y, be, bf, r, bg, bh, bi, bj, bk, h, bl, bm, bn int32
	var bo, bp, z, s, W, A, X, bq, br, bs, bt, bu, bv, bw, B, bx int32
	var Y, C, D, E, by, Z, bz, bA, e, bB, aa, bC, bD, ab, F, bE int32
	var ac, bF, bG, ad, ae, af, bH, bI, bJ, bK, bL, bM, i, bN, bO, bP int32
	var ag, bQ, ah, ai, bR, G, H, I, J, bS, bT, bU, bV, bW, bX, j int32
	var bY, bZ, b0 int32
	t = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = l0
	l = l1
	g = l2
	K = t
	L = t
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	n = t
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	c = K
	w = L
j:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(n == P) != 0 {
		goto k
	}
	d = l
l:
	aI = m.G1
	if aI == 0 {
		goto m
	}
	o = k
n:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	q = o
p:
	bd = m.G1
	if bd != 0 {
		goto q
	}
	y = base.B2i32(q == 2)
r:
	be = m.G1
	if be == 0 {
		goto s
	}
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
	ah = d
v:
	ai = ah
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = ao
	l = as
	g = ap
	K = aq
	L = ar
	goto f
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = J
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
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
	n = az
	goto h
i:
	aB = m.G0
	u = 16
	N = aB - u
	m.G0 = N
	aC = m.G0
	v = aC - u
	m.G0 = v
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	aD = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	aE = Fn8587(m, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + u
	c = N
	w = base.B2i32(aE != 0)
	goto j
k:
	m.StepsLeft = b - 1
	aG = Fn8697(m, k, l, w)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		G = k
		H = l
		I = g
		J = 0
		goto a
	}
	d = aG
	goto l
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[49]))
	o = aJ
	goto n
o:
	aL = m.G1
	if aL == 2 {
		goto y
	}
	p = g
	x = o
z:
	aS = m.G1
	aT = m.G1
	if aT == 2 {
		goto A
	}
	R = 0
B:
	if base.B2i32(aS == 0)|base.B2i32(R == 0) != 0 {
		goto C
	}
	S = p
D:
	a2 = m.G1
	if a2 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = 1
	bc = m.G1
	if bc == V {
		G = o
		H = d
		I = g
		J = V
		goto a
	}
	q = U
	goto p
y:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	p = aQ
	x = aR
	goto z
F:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = x
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	U = 0
	goto b
A:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	R = aZ
	goto B
C:
	m.StepsLeft = b - 1
	a0 = Fn8485(m, p, x, 2)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto F
	}
	S = a0
	goto D
E:
	U = S
	goto b
q:
	y = g
	goto r
s:
	if y != 0 {
		ai = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto t
u:
	r = 0
	bg = m.G1
	if bg == 2 {
		goto G
	}
	z = 16997739
	s = c
	W = r
	A = r
	X = r
H:
	bq = m.G1
	if bq == 2 {
		goto I
	}
	B = r
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	D = W
	E = X
L:
	by = m.G1
	Z = 0
	if base.B2i32(by == Z)|base.B2i32(B == Z) != 0 {
		goto M
	}
	e = D
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	F = A
P:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(B == 1) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bQ = m.G1
	if bQ == 1 {
		G = q
		H = d
		I = y
		J = 2
		goto a
	}
	ah = ag
	goto v
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = bl
	s = bp
	W = bm
	A = bn
	X = bo
	goto H
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	ag = 0
	goto c
I:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	B = bw
	goto J
K:
	Y = m.G0
	C = Y - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = s
	D = Y
	E = C
	goto L
M:
	m.StepsLeft = b - 1
	bz = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ad = D
		ae = A
		af = 0
		goto d
	}
	e = bz
	goto N
O:
	aa = e + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bC&32 != 0 {
		goto T
	}
	ab = aa
U:
	F = ab
	goto P
T:
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bD
	goto U
Q:
	m.StepsLeft = b - 1
	Fn7445(m, e, F, z, s)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bF = m.G1
	if bF == ac {
		ad = e
		ae = F
		af = ac
		goto d
	}
	goto R
S:
	m.G0 = E + 16
	ag = e
	goto c
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return ai
}
func Fn6668(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, E, F, G, H, I, e, J, K, L, N, b, f, j, d, O int32
	var P, Q, R, S, T, U, g, V, v, W, X, k, Y, l, Z, aa int32
	var n, ab, w, x, y, z, ac, o, ad, p, ae, af, A, ag, q, ah int32
	var r, B, ai, aj, ak, C, al, am, D, an, ao, s, t, u, ap, aq int32
	var ar, as, at, au, h, av, aw, ax int32
	i = 0
	E = m.G1
	if E == 2 {
		goto d
	}
	b = l0
	f = l1
	j = i
	d = i
e:
	O = m.G1
	if O == 2 {
		goto f
	}
	g = i
g:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(g == v) != 0 {
		goto h
	}
	k = j
i:
	Y = m.G1
	if Y != 0 {
		goto j
	}
	l = base.B2i32(k == 0)
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	p = l
m:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	q = d
o:
	ah = m.G1
	if ah|q == 0 {
		goto a
	}
	r = p
	B = q
p:
	ai = m.G1
	if ai == 0 {
		goto q
	}
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	D = b
t:
	an = m.G1
	if an == 0 {
		goto u
	}
a:
	m.StepsLeft = c
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = J
	f = N
	j = K
	d = L
	goto e
b:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = c
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	g = U
	goto g
h:
	m.StepsLeft = c - 1
	W = Fn4493(m, b)
	a = m.M
	c = m.StepsLeft
	X = m.G1
	if X == 1 {
		s = j
		t = d
		u = 0
		goto b
	}
	k = W
	goto i
j:
	l = k
	goto k
l:
	if l == 0 {
		goto v
	}
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	aa = m.G0
	n = aa - 16
	m.G0 = n
	ab = *(*int32)(unsafe.Add(a, _consts[39]))
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	if w != 0 {
		o = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if z == y {
		o = y
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z+12)))
	o = ac
c:
	ad = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	m.G0 = n + 16
	if base.B2i32(ad == o) == 0 {
		goto a
	}
	p = 0
	goto m
v:
	r = base.B2i32(b&3 != 0)
	B = d
	goto p
n:
	m.StepsLeft = c - 1
	af = Fn4554(m, b)
	a = m.M
	c = m.StepsLeft
	A = 1
	ag = m.G1
	if ag == A {
		s = p
		t = d
		u = A
		goto b
	}
	q = af
	goto o
q:
	if b == 0 {
		goto a
	}
	if r != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aj&1 != 0 {
		goto a
	}
	goto r
s:
	C = 0
	m.StepsLeft = c - 1
	al = Fn6660(m, b, 3716, C, C)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		s = r
		t = B
		u = 2
		goto b
	}
	D = al
	goto t
u:
	if D == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	goto a
}
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, K, L, N, O, e, P, Q, R, S, T, v, d, w, x int32
	var y, U, V, W, X, Y, Z, aa, z, ab, A, n, B, ac, C, D int32
	var c, E, F, ad, o, G, H, p, ae, h, f, q, i, af, r, s int32
	var j, k, ag, I, ah, ai, t, u, aj, ak, al, am, an, ao, ap, aq int32
	var ar, g, as, at, au int32
	l = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	v = l0
	d = l1
	w = l2
	x = l
	y = l
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	z = l
e:
	ab = m.G1
	if ab == 0 {
		goto f
	}
	n = v
	B = w
g:
	ac = m.G1
	if n != 0 {
		goto h
	}
	C = 1
i:
	if C != 0 {
		goto j
	}
k:
	al = m.G1
	if al == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 20
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = P
	d = Q
	w = R
	x = T
	y = S
	goto c
m:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = j
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 20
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
	z = aa
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = base.B2i32(A == d)
	B = A
	goto g
h:
	C = ac
	goto i
j:
	D = n
	c = B
	E = x
	F = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = m.G1
	if ad == 0 {
		goto o
	}
	h = D
	f = c
	q = E
	i = F
p:
	af = m.G1
	if af == 0 {
		goto q
	}
	j = q
	k = i
r:
	ag = m.G1
	I = 0
	if base.B2i32(ag == I)|base.B2i32(z == I) != 0 {
		goto s
	}
t:
	ai = m.G1
	if ai == 0 {
		goto u
	}
v:
	t = j
	u = k
a:
	aj = m.G1
	if aj == 0 {
		goto w
	}
x:
	goto k
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	G = 4
	H = c + G
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(o+G))) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	h = c
	f = o
	q = p
	i = base.B2i32(ae != 1)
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
	ah = m.G1
	if ah == 1 {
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
	ak = base.B2i32(d != f)
	if d != f {
		D = ak
		c = f
		E = t
		F = u
		goto n
	}
	goto x
l:
	m.StepsLeft = b - 1
	Fn4615(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn6753(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, g, ae, af, ag, ah, c, y, z, A, ai int32
	var aj, ak, al, am, an, ao, B, ap, aq, h, C, l, ar, D, E, F int32
	var n, as, G, o, p, d, at, H, I, au, av, aw, ax, ay, i, az int32
	var aA, aB, aC, q, r, s, J, aD, aE, aF, aG, aH, aI, aJ, K, aK int32
	var aL, e, t, u, aM, L, v, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var j, aW, aX, aY, aZ, a0, N, O, P, Q, R, S, a1, w, T, x int32
	var a2, U, V, W, X, a3, a4, Y, a5, a6, a7, a8, a9, ba, bb, bc int32
	var k, bd, be, bf int32
	_ = aN
	f = 0
	Z = m.G1
	if Z == 2 {
		goto b
	}
	c = l0
	y = f
	z = f
	A = f
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	B = f
e:
	ap = m.G1
	if ap == 0 {
		goto f
	}
	o = y
	p = z
	d = A
g:
	at = m.G1
	H = 0
	if base.B2i32(at == H)|base.B2i32(B == H) != 0 {
		goto h
	}
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ae
	y = ah
	z = af
	A = ag
	goto c
k:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	m.StepsLeft = b
	return 0
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	B = ao
	goto e
f:
	aq = m.G0
	h = aq - 16
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if C != 0 {
		goto l
	}
	E = 312
m:
	F = c + 36
	n = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 5 <= uint32(n) {
		goto n
	}
	G = 0
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E + (int32(int64(G)+int64(int32(12)<<(uint(n)%32))) + 24)
	o = F
	p = h + 12
	d = h
	goto g
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 5 <= uint32(l) {
		goto p
	}
	D = 0
q:
	E = int32(int64(D)+int64(int32(12)<<(uint(l)%32))) + 336
	goto m
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[50])))
	D = ar << 2
	goto q
n:
	as = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[50])))
	G = as << 2
	goto o
h:
	I = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	q = o
	r = 3752
	s = p
	J = I
s:
	aD = m.G1
	if aD == 2 {
		goto t
	}
	K = I
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	t = r
	u = J
w:
	aM = m.G1
	L = 0
	if base.B2i32(aM == L)|base.B2i32(K == L) != 0 {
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
a:
	aZ = m.G1
	if aZ == 1 {
		goto k
	}
	goto i
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = az
	r = aA
	s = aB
	J = aC
	goto s
A:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = v
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	goto a
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	K = aJ
	goto u
v:
	aL = m.G0
	e = aL - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	t = e + 8
	u = e
	goto w
x:
	v = 0
	m.StepsLeft = b - 1
	aN = Fn7479(m, q, 4158, v, t, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto A
	}
	goto y
z:
	m.G0 = u + 16
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if N == 0 {
		goto B
	}
	O = 0
	P = N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = O + 28
	R = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if R != 0 {
		O = Q
		P = R
		goto C
	}
	S = Q
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = S + a1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	T = *(*int32)(unsafe.Add(a, uint32(c+288)))
	if T != 0 {
		goto E
	}
	W = w
F:
	X = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if X != 0 {
		goto G
	}
	Y = W
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+136)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c+148)))
	m.G0 = d + 16
	m.StepsLeft = b
	return Y + (a6+a5)<<2
B:
	S = 0
	goto D
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 5 <= uint32(x) {
		goto I
	}
	U = 0
J:
	V = int32(int64(U)+int64(int32(12)<<(uint(x)%32))) + 24 + w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	W = V
	goto F
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[50])))
	U = a2 << 2
	goto J
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = a3<<3 + 16 + a4
	goto H
}
func Fn6861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, k, ad, ae, af, ag, e, d, J, K, ah int32
	var ai, aj, ak, al, am, an, l, ao, ap, L, N, O, f, g, aq, ar int32
	var P, Q, as, at, R, n, au, o, av, aw, ax, t, ay, az, aA, aB int32
	var aC, u, aD, aE, aF, v, S, w, aG, aH, aI, aJ, aK, aL, aM, p int32
	var aN, aO, h, q, x, aP, T, U, aQ, aR, i, aS, r, aT, y, z int32
	var aU, V, aV, aW, c, aX, aY, aZ, a0, a1, A, a2, B, C, D, a3 int32
	var a4, a5, a6, a7, a8, E, a9, ba, bb, W, X, bc, F, bd, be, bf int32
	var bg, G, H, I, bh, bi, bj, bk, bl, bm, s, bn, bo, bp int32
	_ = be
	j = 0
	Y = m.G1
	if Y == 2 {
		goto g
	}
	e = l0
	d = l1
	J = j
	K = j
h:
	ah = m.G1
	if ah == 2 {
		goto i
	}
	l = j
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	O = j
	f = J
	g = K
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
n:
	ar = m.G1
	P = 0
	if base.B2i32(ar == P)|base.B2i32(l == P) != 0 {
		goto o
	}
	R = f
p:
	n = R
q:
	au = m.G1
	if au == 0 {
		goto r
	}
	o = n
s:
	av = m.G1
	if av == 0 {
		goto t
	}
u:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	F = e
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
c:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = ad
	d = ae
	J = af
	K = ag
	goto h
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = I
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 16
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
	l = an
	goto j
k:
	ap = m.G0
	L = ap - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.B2i32(N&1 == 0)
	f = N
	g = L
	goto l
m:
	if O == 0 {
		n = f - 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	goto n
o:
	Q = 1
	m.StepsLeft = b - 1
	as = Fn8625(m, f, 45, Q, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == Q {
		G = e
		H = f
		I = 0
		goto a
	}
	R = as
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = base.B2i32(n != 1)
	goto s
t:
	if o != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	goto u
v:
	t = 0
	ay = m.G1
	if ay == 2 {
		goto z
	}
	v = e
	S = t
	w = t
A:
	aG = m.G1
	if aG == 2 {
		goto B
	}
	p = t
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	q = v
	x = S
E:
	aP = m.G1
	T = 0
	if base.B2i32(aP == T)|base.B2i32(p == T) != 0 {
		goto F
	}
	i = q
G:
	aS = m.G1
	if aS != 0 {
		goto H
	}
	r = base.B2i32(i&1 == 0)
I:
	aT = m.G1
	if aT == 0 {
		goto J
	}
	z = i
K:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
M:
	aW = m.G1
	if aW == 0 {
		goto N
	}
	c = z
O:
	aX = m.G1
	if aX == 0 {
		goto P
	}
Q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
	A = c
d:
	a2 = m.G1
	if a2 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	bc = m.G1
	if bc == X {
		G = e
		H = o
		I = X
		goto a
	}
	F = W
	goto w
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = aD
	S = aF
	w = aE
	goto A
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = D
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 12
	W = 0
	goto e
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = aM
	goto C
D:
	aO = m.G0
	h = aO - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	q = h + 8 | 1
	x = h
	goto E
F:
	U = 1
	m.StepsLeft = b - 1
	aQ = Fn7513(m, 18691688, q, U)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == U {
		B = q
		C = w
		D = 0
		goto b
	}
	i = aQ
	goto G
H:
	r = w
	goto I
J:
	if r != 0 {
		c = i
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(i&-2)))
	if y&255 == 14 {
		A = y
		goto d
	}
	z = y
	goto K
L:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	aV = m.G1
	if aV == V {
		B = z
		C = r
		D = V
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if c == 0 {
		goto f
	}
	if c&2 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 == 20 {
		A = c
		goto d
	}
f:
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4013(m, 16847113, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		B = c
		C = r
		D = 2
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = x + 16
	W = A
	goto e
x:
	m.StepsLeft = b - 1
	be = Fn8777(m, F)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		G = F
		H = o
		I = 2
		goto a
	}
	goto c
y:
	m.G0 = g + 16
	m.StepsLeft = b
	return 0
}
func Fn6924(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, be, bf, bg, bh, bi, am, bj, bk, f, an, bl, bm, bn, bo, bp int32
	var bq, br, k, bs, ao, ap, e, bt, bu, bv, aq, ar, bw, bx, by, bz int32
	var bA, as, bB, bC, l, at, bD, bE, bF, bG, bH, bI, bJ, R, bK, r int32
	var bL, au, av, aw, ax, ay, S, s, bM, az, bN, bO, T, bP, t, aA int32
	var bQ, bR, aB, bS, aC, bT, aD, aE, aF, bU, bV, bW, bX, bY, bZ, aG int32
	var b0, b1, b2, u, b3, n, b4, b5, v, b6, aH, b7, b8, b9, ca, cb int32
	var U, cc, cd, ce, g, o, aI, cf, cg, ch, ci, cj, ck, cl, w, cm int32
	var aJ, cn, x, aK, co, aL, cp, cq, V, cr, c, cs, y, ct, cu, cv int32
	var cw, aM, cx, W, cy, h, cz, cA, cB, aN, cC, X, Y, Z, cD, cE int32
	var cF, cG, cH, cI, aa, cJ, cK, cL, z, aO, cM, A, cN, aP, cO, cP int32
	var cQ, cR, cS, aQ, cT, cU, p, aR, cV, cW, cX, cY, cZ, c0, c1, ab int32
	var c2, B, c3, aS, aT, aU, aV, aW, ac, C, c4, aX, c5, c6, ad, c7 int32
	var D, aY, c8, c9, aZ, da, a0, db, a1, a2, a3, dc, dd, de, df, dg int32
	var dh, a4, di, dj, dk, E, dl, ae, dm, F, G, dn, do, H, dp, a5 int32
	var dq, dr, ds, dt, du, af, dv, dw, dx, i, q, a6, dy, dz, dA, dB int32
	var dC, dD, dE, I, dF, a7, dG, J, a8, dH, a9, dI, dJ, ag, dK, d int32
	var dL, K, dM, dN, dO, dP, ba, dQ, ah, dR, j, dS, dT, dU, bb, dV int32
	var ai, aj, ak, dW, dX, dY, dZ, d0, d1, al, d2, d3, d4, L, d5, bc int32
	var d6, N, O, P, d7, d8, d9, ea, eb, ec, bd, ed, ee, ef int32
	Q = 0
	be = m.G1
	if be == 2 {
		goto m
	}
	f = l0
	an = Q
n:
	bl = m.G1
	if bl == 2 {
		goto o
	}
	k = Q
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	ap = Q
	e = an
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
t:
	bv = m.G1
	aq = 0
	if base.B2i32(bv == aq)|base.B2i32(k == aq) != 0 {
		goto u
	}
	n = e
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	v = f
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	A = v
z:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ae = A
B:
	dm = m.G1
	if dm == 0 {
		goto C
	}
	F = ae
	G = n
j:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	H = F
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	bc = H
G:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f = bj
	an = bk
	goto n
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = P
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = N
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = O
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	m.StepsLeft = b
	return 0
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	k = br
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ap = base.B2i32(ao&1 == 0)
	e = ao
	goto r
s:
	if ap == 0 {
		goto I
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bu&32 != 0 {
		F = f
		G = e
		goto j
	}
J:
	goto t
I:
	if e < 0 {
		goto J
	}
	F = f
	G = e
	goto j
u:
	ar = 0
	bw = m.G1
	if bw == 2 {
		goto K
	}
	l = e
	at = ar
L:
	bD = m.G1
	if bD == 2 {
		goto M
	}
	R = ar
N:
	bK = m.G1
	if bK != 0 {
		goto O
	}
	r = base.B2i32(l&1 == 0)
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	S = l
	s = r
R:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(R == az) != 0 {
		goto S
	}
	T = S
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	t = T
	aA = s
V:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(R == 1) != 0 {
		goto W
	}
	aC = t
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b3 = m.G1
	if b3 == 1 {
		N = f
		O = e
		P = 0
		goto a
	}
	n = u
	goto v
K:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	bC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	l = bB
	at = bC
	goto L
k:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aF
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	u = 0
	goto b
M:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	R = bJ
	goto N
O:
	r = at
	goto P
Q:
	if r != 0 {
		t = l
		aA = r
		goto V
	}
	au = 0
	av = l >> 1
	aw = au - av
	ax = base.B2i32(av == -1073741824)
	if ax != au {
		S = ax
		s = aw
		goto R
	}
	ay = 1
	u = aw<<(uint(ay)%32) | ay
	goto b
S:
	m.StepsLeft = b - 1
	bN = Fn3269(m, s)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aD = S
		aE = s
		aF = 0
		goto k
	}
	T = bN
	goto T
U:
	u = T
	goto b
W:
	m.StepsLeft = b - 1
	bR = Fn3308(m, t)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bS = m.G1
	if bS == aB {
		aD = t
		aE = aA
		aF = aB
		goto k
	}
	aC = bR
	goto X
Y:
	u = aC
	goto b
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	v = b5
	goto x
y:
	aH = 0
	b7 = m.G1
	if b7 == 2 {
		goto Z
	}
	g = n
	o = v
	aI = aH
aa:
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	w = aH
ac:
	cm = m.G1
	aJ = 1
	cn = m.G1
	if cn != 0 {
		goto ad
	}
	x = base.B2i32(g&aJ == 0)
ae:
	if x != 0 {
		goto af
	}
	aK = aJ
ag:
	if aK != 0 {
		goto ah
	}
	c = g
ai:
	cs = m.G1
	if cs != 0 {
		goto aj
	}
	y = base.B2i32(c == 0)
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
am:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(w == 1) != 0 {
		goto an
	}
	W = c
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	h = W
f:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(w == 2) != 0 {
		goto aq
	}
	aN = h
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cM = m.G1
	if cM == aO {
		N = v
		O = n
		P = aO
		goto a
	}
	A = z
	goto z
Z:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = cc
	o = ce
	aI = cd
	goto aa
g:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = Z
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	z = 0
	goto c
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	w = cl
	goto ac
ad:
	x = aI
	goto ae
af:
	aK = cm
	goto ag
ah:
	co = m.G1
	aL = 0
	if base.B2i32(co == aL)|base.B2i32(w == aL) != 0 {
		goto at
	}
	V = g
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	c = V
	goto ai
at:
	m.StepsLeft = b - 1
	cp = Fn5912(m, g, o, 3697)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		X = g
		Y = x
		Z = 0
		goto g
	}
	V = cp
	goto au
av:
	z = V
	goto c
aj:
	y = x
	goto ak
al:
	if y != 0 {
		h = c
		goto f
	}
	if c&2 != 0 {
		h = c
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if cu&31 != 10 {
		h = c
		goto f
	}
	goto am
an:
	m.StepsLeft = b - 1
	cw = Fn3321(m, c, o)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cx = m.G1
	if cx == aM {
		X = c
		Y = y
		Z = aM
		goto g
	}
	W = cw
	goto ao
ap:
	z = W
	goto c
aq:
	m.StepsLeft = b - 1
	cA = Fn5943(m, h, o)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = h
		Y = y
		Z = 2
		goto g
	}
	aN = cA
	goto ar
as:
	z = aN
	goto c
A:
	aP = 0
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	p = A
	aR = aP
ax:
	cV = m.G1
	if cV == 2 {
		goto ay
	}
	ab = aP
az:
	c2 = m.G1
	if c2 != 0 {
		goto aA
	}
	B = base.B2i32(p&1 == 0)
aB:
	c3 = m.G1
	if c3 == 0 {
		goto aC
	}
	ac = p
	C = B
aD:
	c4 = m.G1
	aX = 0
	if base.B2i32(c4 == aX)|base.B2i32(ab == aX) != 0 {
		goto aE
	}
	ad = ac
aF:
	c7 = m.G1
	if c7 == 0 {
		goto aG
	}
	D = ad
	aY = C
aH:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a0 = D
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dl = m.G1
	if dl == 1 {
		N = A
		O = n
		P = 2
		goto a
	}
	ae = E
	goto B
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	p = cT
	aR = cU
	goto ax
l:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a3
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a2
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	E = 0
	goto d
ay:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	ab = c1
	goto az
aA:
	B = aR
	goto aB
aC:
	if B != 0 {
		D = p
		aY = B
		goto aH
	}
	aS = 0
	aT = p >> 1
	aU = aS - aT
	aV = base.B2i32(aT == -1073741824)
	if aV != aS {
		ac = aV
		C = aU
		goto aD
	}
	aW = 1
	E = aU<<(uint(aW)%32) | aW
	goto d
aE:
	m.StepsLeft = b - 1
	c5 = Fn3269(m, C)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		a1 = ac
		a2 = C
		a3 = 0
		goto l
	}
	ad = c5
	goto aF
aG:
	E = ad
	goto d
aI:
	m.StepsLeft = b - 1
	c9 = Fn3308(m, D)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	da = m.G1
	if da == aZ {
		a1 = D
		a2 = aY
		a3 = aZ
		goto l
	}
	a0 = c9
	goto aJ
aK:
	E = a0
	goto d
C:
	m.StepsLeft = b
	return ae
D:
	do = *(*int32)(unsafe.Add(a, uint32(F+16)))
	H = do
	goto E
F:
	a5 = 0
	dq = m.G1
	if dq == 2 {
		goto aL
	}
	i = G
	q = H
	a6 = a5
aM:
	dy = m.G1
	if dy == 2 {
		goto aN
	}
	I = a5
aO:
	dF = m.G1
	a7 = 1
	dG = m.G1
	if dG != 0 {
		goto aP
	}
	J = base.B2i32(i&a7 == 0)
aQ:
	if J != 0 {
		goto aR
	}
	a8 = a7
aS:
	if a8 != 0 {
		goto aT
	}
	d = i
aU:
	dL = m.G1
	if dL != 0 {
		goto aV
	}
	K = base.B2i32(d == 0)
aW:
	dM = m.G1
	if dM == 0 {
		goto aX
	}
aY:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(I == 1) != 0 {
		goto aZ
	}
	ah = d
a0:
	dR = m.G1
	if dR == 0 {
		goto a1
	}
	j = ah
h:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(I == 2) != 0 {
		goto a2
	}
	bb = j
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d5 = m.G1
	if d5 == 1 {
		N = H
		O = G
		P = 3
		goto a
	}
	bc = L
	goto G
aL:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	dw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = dv
	q = dx
	a6 = dw
	goto aM
i:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = ak
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 12
	L = 0
	goto e
aN:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	I = dE
	goto aO
aP:
	J = a6
	goto aQ
aR:
	a8 = dF
	goto aS
aT:
	dH = m.G1
	a9 = 0
	if base.B2i32(dH == a9)|base.B2i32(I == a9) != 0 {
		goto a5
	}
	ag = i
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	d = ag
	goto aU
a5:
	m.StepsLeft = b - 1
	dI = Fn5912(m, i, q, 3697)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		ai = i
		aj = J
		ak = 0
		goto i
	}
	ag = dI
	goto a6
a7:
	L = ag
	goto e
aV:
	K = J
	goto aW
aX:
	if K != 0 {
		j = d
		goto h
	}
	if d&2 != 0 {
		j = d
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if dN&31 != 10 {
		j = d
		goto h
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	dP = Fn3321(m, d, q)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dQ = m.G1
	if dQ == ba {
		ai = d
		aj = K
		ak = ba
		goto i
	}
	ah = dP
	goto a0
a1:
	L = ah
	goto e
a2:
	m.StepsLeft = b - 1
	dT = Fn5943(m, j, q)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		ai = j
		aj = K
		ak = 2
		goto i
	}
	bb = dT
	goto a3
a4:
	L = bb
	goto e
H:
	m.StepsLeft = b
	return bc
}
func Fn6963(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, W, X, Y, Z, aa, q, ab, ac, ad, b, z, A, ae, af, ag int32
	var ah, ai, aj, ak, r, al, B, d, e, am, an, ao, s, ap, aq, ar int32
	var as, at, C, D, E, au, F, g, h, i, av, G, aw, ax, ay, az int32
	var aA, t, aB, aC, aD, j, u, k, aE, aF, aG, aH, aI, aJ, aK, v int32
	var aL, H, aM, aN, l, aO, I, aP, aQ, J, K, aR, aS, aT, aU, aV int32
	var aW, w, aX, aY, aZ, L, a0, N, n, f, o, a1, O, P, Q, a2 int32
	var a3, x, a4, R, a5, a6, S, T, U, V, a7, a8, a9, ba, bb, bc int32
	var y, bd, be, bf int32
	p = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	b = l0
	z = p
	A = p
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = p
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	d = z
	e = A
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	g = b
	h = d
	i = e
l:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(r == G) != 0 {
		goto m
	}
	N = h
n:
	n = g
	f = N
	o = i
a:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	O = n
	P = f
	Q = o
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	x = O
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b = ab
	z = ad
	A = ac
	goto f
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = V
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	m.StepsLeft = c
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = ak
	goto h
i:
	B = 2
	d = B
	e = base.B2i32(b == B)
	goto j
k:
	if e != 0 {
		n = b
		f = d
		o = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if an == 0 {
		O = b
		P = d
		Q = e
		goto p
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ao&32 == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+44)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		n = b
		f = d
		o = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+48)))
	C = at
w:
	D = 12
	E = *(*int32)(unsafe.Add(a, uint32(b+D)))
	au = *(*int32)(unsafe.Add(a, uint32(E+D)))
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	g = E
	h = F
	i = au - F
	goto l
v:
	s = b + 36
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap == -1 {
		n = b
		f = d
		o = s
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	C = aq<<2 + s
	goto w
m:
	aw = m.G1
	if aw == 2 {
		goto x
	}
	j = g
	u = h
	k = i
y:
	aE = m.G1
	if aE == 2 {
		goto z
	}
	v = 0
A:
	aL = m.G1
	H = 0
	if base.B2i32(aL == H)|base.B2i32(v == H) != 0 {
		goto B
	}
	l = k
C:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(v == 1) != 0 {
		goto D
	}
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		S = g
		T = h
		U = i
		V = 0
		goto b
	}
	N = L
	goto n
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = aB
	u = aC
	k = aD
	goto y
d:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	L = 0
	goto c
z:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	v = aK
	goto A
B:
	m.StepsLeft = c - 1
	aM = Fn7622(m, j, u, k)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		J = k
		K = 0
		goto d
	}
	l = aM
	goto C
D:
	m.StepsLeft = c - 1
	Fn7608(m, l, j)
	a = m.M
	c = m.StepsLeft
	I = 1
	aP = m.G1
	if aP == I {
		J = l
		K = I
		goto d
	}
	goto E
F:
	L = l
	goto c
o:
	m.StepsLeft = c
	return f
q:
	a3 = *(*int32)(unsafe.Add(a, _consts[31]))
	x = a3
	goto r
s:
	m.StepsLeft = c - 1
	Fn3993(m, x, 16910062, 0)
	a = m.M
	c = m.StepsLeft
	R = 1
	a5 = m.G1
	if a5 == R {
		S = x
		T = P
		U = Q
		V = R
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6980(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bc, bd, be, bf, bg, au, bh, bi, k, av, bj, bk, bl, bm, bn int32
	var bo, bp, l, bq, br, i, bs, e, bt, bu, bv, bw, aw, bx, by, L int32
	var bz, ax, bA, N, bB, bC, ay, j, bD, bE, az, bF, bG, aA, aB, O int32
	var bH, bI, t, c, aC, bJ, bK, bL, aD, aE, u, bM, bN, bO, bP, bQ int32
	var v, bR, bS, bT, bU, P, aF, aG, aH, bV, bW, bX, bY, bZ, b0, b1 int32
	var aI, b2, b3, Q, n, b4, f, b5, b6, b7, b8, b9, ca, aJ, cb, cc int32
	var R, cd, aK, ce, S, cf, w, T, U, V, cg, aL, aM, ch, ci, cj int32
	var ck, cl, cm, cn, co, x, cp, cq, cr, cs, ct, cu, W, X, cv, cw int32
	var o, cx, aN, cy, y, cz, cA, cB, cC, cD, p, cE, cF, cG, cH, cI int32
	var d, g, Y, Z, aa, cJ, cK, cL, cM, cN, cO, cP, z, cQ, aO, cR int32
	var cS, ab, cT, A, cU, cV, aP, ac, cW, ad, aQ, aR, B, C, ae, D int32
	var aS, aT, cX, cY, aU, cZ, aV, af, c0, c1, c2, ag, E, c3, c4, c5 int32
	var aW, ah, c6, ai, aj, ak, al, am, an, c7, c8, c9, da, db, dc, q int32
	var dd, de, df, aX, dg, r, dh, aY, aZ, a0, ao, di, ap, dj, dk, dl int32
	var dm, dn, aq, do, dp, dq, s, a1, a2, dr, ds, dt, du, dv, dw, dx int32
	var a3, dy, a4, dz, F, G, dA, a5, ar, dB, dC, h, dD, as, a6, dE int32
	var a7, a8, dF, dG, dH, dI, dJ, dK, at, dL, dM, dN, a9, dO, ba, dP int32
	var H, I, J, dQ, dR, dS, dT, dU, dV, bb, dW, dX, dY int32
	K = 0
	bc = m.G1
	if bc == 2 {
		goto m
	}
	k = l0
	av = K
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	l = K
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	c = av
	aC = K
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
t:
	bL = m.G1
	aD = 0
	if base.B2i32(bL == aD)|base.B2i32(l == aD) != 0 {
		goto u
	}
v:
	ct = m.G1
	if ct == 0 {
		goto w
	}
x:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	o = k
z:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)&base.B2i32(o < aN) != 0 {
		goto A
	}
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	r = c
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	ao = o
E:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 3) != 0 {
		goto F
	}
	ba = ao
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k = bh
	av = bi
	goto n
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = J
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = H
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = I
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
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
	l = bp
	goto p
q:
	br = m.G0
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(br-16)+12)) = i
	bs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e = bs
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if bt != 0 {
		goto J
	}
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw&2147418113 == 1717960705 {
		goto L
	}
	aw = e + 28
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	by = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(aw) < uint32(bx+by<<2) {
		e = aw
		goto I
	}
b:
	aA = i + 68
M:
	aB = 2
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O == 0 {
		t = aB
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if bH&126976 != 8192 {
		t = aB
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O+8)))
	t = bI
f:
	c = t
	aC = base.B2i32(t == 0)
	goto r
g:
	aA = j - 8
	goto M
c:
	bD = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if bD == j {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	az = 5
	if bE&az != az {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	if bG&1 == 0 {
		goto g
	}
	goto b
L:
	bC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if ay == 0 {
		goto b
	}
	j = ay
	goto c
N:
	L = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bz&2 != 0 {
		j = L
		goto c
	}
	ax = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	N = bA & -4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bB&2 == 0 {
		ax = N
		goto O
	}
	j = N
	goto c
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bu != 0 {
		goto N
	}
	goto K
s:
	if aC != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 == 5 {
		goto x
	}
h:
	goto t
u:
	aE = 2
	u = 0
	bM = m.G1
	if bM == aE {
		goto P
	}
	P = aE
	aF = u
	aG = u
	aH = u
Q:
	bV = m.G1
	if bV == 2 {
		goto R
	}
	aI = u
S:
	b2 = m.G1
	if b2 == 0 {
		goto T
	}
	T = aF
	U = aG
	V = aH
U:
	cg = m.G1
	aL = 0
	if base.B2i32(cg == aL)|base.B2i32(aI == aL) != 0 {
		goto V
	}
W:
	ci = m.G1
	if ci == 0 {
		goto X
	}
i:
	cs = m.G1
	if cs == 1 {
		H = k
		I = c
		J = 0
		goto a
	}
	goto v
P:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bR
	aF = bS
	aG = bU
	aH = bT
	goto Q
Y:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	goto i
R:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aI = b1
	goto S
T:
	b3 = m.G0
	Q = b3 - 16
	m.G0 = Q
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	b4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	f = b4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b5 != 0 {
		goto aa
	}
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8&2147418113 == 1717960705 {
		goto ac
	}
	aJ = f + 28
	cb = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(aJ) < uint32(cb+cc<<2) {
		f = aJ
		goto Z
	}
	w = 0
d:
	T = w
	U = n
	V = Q
	goto U
ad:
	R = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cd&2 != 0 {
		w = R
		goto d
	}
	aK = R
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	S = ce & -4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cf&2 == 0 {
		aK = S
		goto ae
	}
	w = S
	goto d
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b6 != 0 {
		goto ad
	}
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	w = ca
	goto d
V:
	aM = 1
	m.StepsLeft = b - 1
	Fn8653(m, U, T, aM, P)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aM {
		goto Y
	}
	goto W
X:
	m.G0 = V + 16
	goto i
w:
	m.StepsLeft = b
	return 2
y:
	W = 0
	X = 1
	m.StepsLeft = b - 1
	cv = Fn6956(m, k, c, W, W, X, W)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == X {
		H = k
		I = c
		J = X
		goto a
	}
	o = cv
	goto z
A:
	m.StepsLeft = b
	return 2
B:
	y = 0
	cz = m.G1
	if cz == 2 {
		goto af
	}
	d = c
	g = o
	Y = y
	Z = y
	aa = y
ag:
	cJ = m.G1
	if cJ == 2 {
		goto ah
	}
	z = y
ai:
	cQ = m.G1
	aO = 0
	if base.B2i32(cQ == aO)|base.B2i32(z == aO) != 0 {
		goto aj
	}
	ab = Y
ak:
	cT = m.G1
	if cT != 0 {
		goto al
	}
	A = base.B2i32(g < 0)
am:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto an
	}
	if A != 0 {
		ah = g
		goto j
	}
	if ab != 0 {
		ah = g
		goto j
	}
	aP = d + 16
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac&8192 != 0 {
		goto ao
	}
	ad = aP
ap:
	aQ = 127
	aR = int32(uint32(ac)>>22) & aQ
	B = aR
	C = ad
	ae = ac
	D = g + ad
	aS = base.B2i32(aR != aQ)
aq:
	if aS != 0 {
		goto ar
	}
	aT = 1
as:
	if aT != 0 {
		goto at
	}
	af = B
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	ag = d
	E = af
aw:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(z == 2) != 0 {
		goto ax
	}
	aW = E
ay:
	ah = aW
j:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dg = m.G1
	if dg == 1 {
		H = o
		I = c
		J = 2
		goto a
	}
	r = aX
	goto C
af:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 20
	cD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = cE
	g = cI
	Y = cF
	Z = cG
	aa = cH
	goto ag
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = an
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	aX = 0
	goto k
ah:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	z = cP
	goto ai
aj:
	m.StepsLeft = b - 1
	cR = Fn7602(m, d)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ai = d
		aj = g
		ak = Y
		al = Z
		am = aa
		an = 0
		goto e
	}
	ab = cR
	goto ak
al:
	A = Z
	goto am
an:
	B = g
	C = ab
	ae = A
	D = aa
	aS = A
	goto aq
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(aP)))
	ad = cW
	goto ap
ar:
	aT = cU
	goto as
at:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(z == 1) != 0 {
		goto aA
	}
	aV = B
aB:
	af = aV
	goto au
aA:
	m.StepsLeft = b - 1
	cY = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cZ = m.G1
	if cZ == aU {
		ai = d
		aj = B
		ak = C
		al = ae
		am = D
		an = aU
		goto e
	}
	aV = cY
	goto aB
av:
	m.StepsLeft = b - 1
	c1 = Fn3575(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = c2 & 3145728
	E = c1
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn7600(m, C, D, E, ag)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		ai = ag
		aj = E
		ak = C
		al = ae
		am = D
		an = 2
		goto e
	}
	aW = c4
	goto ay
az:
	aX = ah
	goto k
D:
	aY = 0
	aZ = base.B2i32(r+1073741824 < aY)
	if aZ != aY {
		ao = aZ
		goto E
	}
	a0 = 1
	m.StepsLeft = b
	return r<<(uint(a0)%32) | a0
F:
	ap = 0
	dj = m.G1
	if dj == 2 {
		goto aC
	}
	s = r
	a1 = ap
	a2 = ap
aD:
	dr = m.G1
	if dr == 2 {
		goto aE
	}
	a3 = ap
aF:
	dy = m.G1
	if dy == 0 {
		goto aG
	}
	F = a1
	G = a2
aH:
	dA = m.G1
	a5 = 0
	if base.B2i32(dA == a5)|base.B2i32(a3 == a5) != 0 {
		goto aI
	}
	h = F
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dO = m.G1
	if dO == 1 {
		H = ao
		I = r
		J = 3
		goto a
	}
	ba = a9
	goto G
aC:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	s = do
	a1 = dp
	a2 = dq
	goto aD
aL:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(at))) = s
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	a9 = 0
	goto l
aE:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	a3 = dx
	goto aF
aG:
	a4 = s >> 31
	dz = *(*int32)(unsafe.Add(a, _consts[5]))
	F = dz
	G = a4 ^ s - a4
	goto aH
aI:
	ar = 1
	m.StepsLeft = b - 1
	dB = Fn3252(m, F, ar, ar)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == ar {
		goto aL
	}
	h = dB
	goto aJ
aK:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as&16384 != 0 {
		goto aM
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = G
	a7 = as
	a8 = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
	if s < 0 {
		goto aO
	}
aP:
	a9 = h
	goto l
aM:
	a6 = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	a7 = a6
	a8 = G
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 & -8193
	goto aP
H:
	m.StepsLeft = b
	return ba
}
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, G, H, I, J, K, d, L, N, O, P, Q, R, f, i, c int32
	var u, v, w, S, T, U, V, W, X, Y, p, Z, aa, ab, ac, j int32
	var g, k, ad, ae, af, l, n, ag, x, ah, ai, q, aj, o, r, y int32
	var ak, z, s, t, al, am, A, an, B, ao, C, D, E, F, ap, aq int32
	var ar, as, at, au, e, av, aw, ax int32
	h = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	f = l0
	i = l1
	c = l2
	u = h
	v = h
	w = h
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	p = h
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	j = u
	g = v
	k = w
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	l = c
	n = j
i:
	ag = m.G1
	x = 0
	if base.B2i32(ag == x)|base.B2i32(p == x) != 0 {
		goto j
	}
	q = f
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	o = q
	r = l
	y = n
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	s = r
	t = y
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	B = o
q:
	ao = m.G1
	if ao == 0 {
		goto r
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
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = L
	i = R
	c = N
	u = O
	v = P
	w = Q
	goto c
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 24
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
	p = Y
	goto e
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	j = base.B2i32(ac&32 == 0)
	g = aa
	k = ab
	goto g
h:
	if j != 0 {
		o = f
		r = c
		y = j
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(c+48)))
	l = af
	n = ae
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn6986(m, f, i, k, g, n, l)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		C = f
		D = l
		E = n
		F = 0
		goto a
	}
	q = ah
	goto k
l:
	m.StepsLeft = b
	return q
n:
	z = r + 36
	s = z
	t = z + g<<2
	goto o
p:
	m.StepsLeft = b - 1
	am = Fn6986(m, o, i, k, g, s, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	an = m.G1
	if an == A {
		C = o
		D = s
		E = t
		F = A
		goto a
	}
	B = am
	goto q
r:
	m.StepsLeft = b
	return B
}
func Fn7004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, az, aA, aB, aC, aD, u, aE, aF, aG, j, c, R, aH, aI, aJ int32
	var aK, aL, aM, aN, k, aO, l, aP, aQ, S, aR, n, T, g, aS, v int32
	var aT, aU, U, o, aV, w, V, aW, aX, x, W, aY, aZ, y, X, a0 int32
	var a1, Y, p, a2, z, A, B, C, a3, Z, aa, a4, a5, a6, a7, a8 int32
	var a9, ba, d, bb, bc, bd, be, bf, bg, bh, ab, bi, ac, bj, bk, bl int32
	var ad, bm, bn, ae, af, bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx int32
	var by, ah, bz, ai, f, h, bA, bB, aj, ak, bC, al, q, bD, bE, bF int32
	var bG, bH, r, bI, bJ, bK, bL, D, am, an, ao, bM, bN, bO, bP, bQ int32
	var bR, bS, ap, bT, bU, E, i, bV, e, bW, bX, bY, bZ, b0, b1, aq int32
	var b2, b3, F, b4, ar, b5, G, b6, s, H, I, J, b7, as, at, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, t, cg, ch, ci, au, cj, ck, cl, K int32
	var av, cm, cn, aw, co, ax, ay, L, N, O, cp, cq, cr, cs, ct, cu int32
	var P, cv, cw, cx int32
	Q = 0
	az = m.G1
	if az == 2 {
		goto m
	}
	j = l0
	c = l1
	R = Q
n:
	aH = m.G1
	if aH == 2 {
		goto o
	}
	k = Q
p:
	aO = m.G1
	if aO != 0 {
		goto q
	}
	l = base.B2i32(c&255 == 14)
r:
	aP = m.G1
	if aP == 0 {
		goto s
	}
	C = l
t:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(k == Z) != 0 {
		goto u
	}
	ai = c
v:
	f = ai
	h = C
d:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto w
	}
	aj = base.B2i32(f != 2)
x:
	if aj != 0 {
		goto y
	}
	ak = 1
z:
	if ak != 0 {
		goto A
	}
B:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aw = j
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = aE
	c = aG
	R = aF
	goto n
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = O
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	m.StepsLeft = b
	return 0
o:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto p
q:
	l = R
	goto r
s:
	if l != 0 {
		T = l
		goto e
	}
	aQ = base.B2i32(c == 0)
	if c == 0 {
		B = aQ
		goto f
	}
	S = c & 3
	if S != 0 {
		B = S
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aR&31 - 5
	switch n {
	case 0:
		f = c
		h = n
		goto d
	default:
		B = n
	case 15:
		T = n
		goto e
	}
f:
	C = B
	goto t
e:
	g = 0
	aS = m.G0
	v = aS - 16
	if c == g {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 20 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = aU
g:
	f = A
	h = T
	goto d
b:
	if 44799 < uint32(c) {
		goto F
	}
	U = 8
G:
	o = int32(uint32(c) >> (uint(U) % 32))
	if o == 0 {
		z = g
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV) <= uint32(o) {
		z = g
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	V = w + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aW&1 == 0 {
		goto H
	}
	x = V
I:
	W = int32(uint32(o) >> 9)
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aY) <= uint32(W) {
		p = g
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aZ+W<<2)))
	if y == 0 {
		p = g
		goto i
	}
	X = y + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if a0&1 != 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a1
K:
	p = Y + o&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	if p == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = a2
h:
	A = z
	goto g
F:
	U = 12
	goto G
H:
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	x = aX
	goto I
J:
	Y = X
	goto K
L:
	A = 0
	goto g
u:
	aa = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	d = c
N:
	bb = m.G1
	if bb == 2 {
		goto O
	}
	ab = aa
P:
	bi = m.G1
	if bi != 0 {
		goto Q
	}
	ac = base.B2i32(d == 0)
R:
	bj = m.G1
	if bj == 0 {
		goto S
	}
T:
	bl = m.G1
	ad = 0
	if base.B2i32(bl == ad)|base.B2i32(ab == ad) != 0 {
		goto U
	}
	ae = d
V:
	af = ae
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = m.G1
	if bz == 1 {
		L = c
		N = C
		O = 0
		goto a
	}
	ai = ah
	goto v
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	d = ba
	goto N
Y:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + ag
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = d
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ag
	ah = 0
	goto j
O:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ab = bh
	goto P
Q:
	ac = aa
	goto R
S:
	if ac != 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk&31 == 5 {
		af = d
		goto W
	}
k:
	goto T
U:
	m.StepsLeft = b - 1
	bm = Fn6096(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Y
	}
	ae = bm
	goto V
X:
	ah = af
	goto j
w:
	aj = h
	goto x
y:
	ak = bA
	goto z
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(k == 1) != 0 {
		goto Z
	}
aa:
	ck = m.G1
	if ck == 0 {
		goto ab
	}
	goto B
Z:
	al = 2
	q = 0
	bD = m.G1
	if bD == al {
		goto ac
	}
	D = al
	am = q
	an = q
	ao = q
ad:
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	ap = q
af:
	bT = m.G1
	if bT == 0 {
		goto ag
	}
	H = am
	I = an
	J = ao
ah:
	b7 = m.G1
	as = 0
	if base.B2i32(b7 == as)|base.B2i32(ap == as) != 0 {
		goto ai
	}
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
l:
	au = 1
	cj = m.G1
	if cj == au {
		L = f
		N = h
		O = au
		goto a
	}
	goto aa
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	D = bI
	am = bJ
	an = bL
	ao = bK
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	goto l
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ap = bS
	goto af
ag:
	bU = m.G0
	E = bU - 16
	m.G0 = E
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	bV = *(*int32)(unsafe.Add(a, uint32(i+8)))
	e = bV
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW != 0 {
		goto an
	}
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ&2147418113 == 1717960705 {
		goto ap
	}
	aq = e + 28
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(aq) < uint32(b2+b3<<2) {
		e = aq
		goto am
	}
	s = 0
c:
	H = s
	I = i
	J = E
	goto ah
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&2 != 0 {
		s = F
		goto c
	}
	ar = F
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	G = b5 & -4
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b6&2 == 0 {
		ar = G
		goto ar
	}
	s = G
	goto c
an:
	bX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bX != 0 {
		goto aq
	}
	goto ao
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	s = b1
	goto c
ai:
	at = 1
	m.StepsLeft = b - 1
	Fn8653(m, I, H, at, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == at {
		goto al
	}
	goto aj
ak:
	m.G0 = J + 16
	goto l
ab:
	m.StepsLeft = b
	return 0
C:
	K = 0
	av = 1
	m.StepsLeft = b - 1
	cm = Fn6956(m, j, f, K, K, av, K)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == av {
		L = f
		N = h
		O = 2
		goto a
	}
	aw = cm
	goto D
E:
	ax = 0
	if ax <= aw {
		goto as
	}
	ay = ax
at:
	m.StepsLeft = b
	return ay
as:
	ay = 6
	goto at
}
func Fn7237(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, T, U, V, W, X, p, Y, Z, aa, c, f, D, ab, ac, ad int32
	var ae, af, ag, ah, k, ai, d, aj, ak, E, F, g, h, G, al, q int32
	var H, am, I, an, ao, ap, J, aq, K, ar, l, as, r, at, au, av int32
	var aw, ax, s, ay, az, aA, t, u, v, aB, aC, aD, aE, aF, aG, aH int32
	var w, aI, L, N, aJ, aK, e, aL, aM, aN, O, aO, P, aP, Q, R int32
	var aQ, aR, aS, aT, aU, aV, x, aW, aX, aY, S, aZ, a0, i, n, o int32
	var a1, a2, a3, y, z, A, B, a4, a5, a6, a7, a8, a9, C, ba, bb int32
	var bc int32
	j = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	f = j
	D = j
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	k = j
h:
	ai = m.G1
	if ai != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	aj = m.G1
	if aj == 0 {
		goto k
	}
	g = f
	h = d
	G = j
l:
	al = m.G1
	if al == 0 {
		goto m
	}
n:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(k == I) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	l = c
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	i = l
	n = g
	o = h
a:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = Y
	f = aa
	D = Z
	goto f
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = B
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	m.StepsLeft = b
	return
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
	goto h
i:
	d = D
	goto j
k:
	if d != 0 {
		i = c
		n = f
		o = d
		goto a
	}
	if c&3 != 0 {
		i = c
		n = f
		o = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&31 != 12 {
		i = c
		n = f
		o = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	g = E
	h = F
	G = F
	goto l
m:
	q = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 18080924 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if H != 0 {
		q = H
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, h, 18080924)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		y = c
		z = g
		A = h
		B = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = c + 20
	if g&1 != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aq
C:
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	l = ar
	goto t
B:
	K = J
	goto C
u:
	r = 0
	at = m.G1
	if at == 2 {
		goto D
	}
	t = l
	u = r
	v = r
E:
	aB = m.G1
	if aB == 2 {
		goto F
	}
	w = r
G:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(w == L) != 0 {
		goto H
	}
	e = u
I:
	aL = m.G1
	if aL == 0 {
		goto J
	}
K:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(w == 1) != 0 {
		goto L
	}
	P = v
M:
	aP = m.G1
	if aP == 0 {
		goto N
	}
c:
	S = 1
	aZ = m.G1
	if aZ == S {
		y = l
		z = g
		A = h
		B = S
		goto b
	}
	goto v
D:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ay
	u = aA
	v = az
	goto E
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = R
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	goto c
F:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto G
H:
	N = 1
	m.StepsLeft = b - 1
	aJ = Fn4475(m, N, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == N {
		Q = u
		R = 0
		goto d
	}
	e = aJ
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	goto K
L:
	m.StepsLeft = b - 1
	aN = Fn4475(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	O = 1
	aO = m.G1
	if aO == O {
		Q = e
		R = O
		goto d
	}
	P = aN
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(t+264))) = e
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn4020(m, i, 16828281)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		y = i
		z = n
		A = o
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7265(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, Q, R, S, T, U, k, V, W, X, Y, b, A, e, B, Z int32
	var aa, ab, ac, ad, ae, af, s, ag, f, d, ah, ai, C, D, t, g int32
	var h, aj, l, u, v, ak, E, al, am, F, an, G, w, ao, H, I int32
	var x, n, y, z, ap, i, o, p, q, aq, J, ar, as, K, L, N int32
	var O, P, at, au, av, aw, ax, ay, r, az, aA, aB int32
	j = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	b = l0
	A = j
	e = j
	B = j
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	s = j
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	f = A
	d = B
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	t = f
	g = e
	h = d
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	v = t
m:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(s == E) != 0 {
		goto n
	}
o:
	am = m.G1
	if am == 0 {
		goto p
	}
	F = v
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	H = b
	I = F
s:
	x = H
	n = I
	y = g
	z = h
b:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	i = x
	o = n
	p = y
	q = z
a:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	as = m.G1
	if as == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = V
	A = W
	e = Y
	B = X
	goto e
c:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = P
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
	m.StepsLeft = c
	return 0
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	s = af
	goto g
h:
	f = 0
	d = base.B2i32(b == 2)
	goto i
j:
	if d != 0 {
		x = b
		n = f
		y = e
		z = d
		goto b
	}
	if b == 0 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	if b&3 != 0 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai&31 != 12 {
		i = b
		o = f
		p = e
		q = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	D = C & -2
	t = D
	g = C
	h = D
	goto k
l:
	l = t
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l == 18080988 {
		F = l
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+52)))
	if u != 0 {
		l = u
		goto x
	}
	v = u
	goto m
n:
	m.StepsLeft = c - 1
	Fn4019(m, h, 18080988)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == 1 {
		K = b
		L = v
		N = g
		O = h
		P = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	G = b + 20
	w = g & 1
	if w != 0 {
		x = w
		n = G
		y = g
		z = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	H = w
	I = ao
	goto s
t:
	m.StepsLeft = c
	return n
u:
	m.StepsLeft = c - 1
	Fn4020(m, i, 16916253)
	a = m.M
	c = m.StepsLeft
	J = 1
	ar = m.G1
	if ar == J {
		K = i
		L = o
		N = p
		O = q
		P = J
		goto c
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aw, ax, ay, az, aA, v, aB, aC, aD, c, l, O, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, aM, n, aN, P, aO, Q, o, aP, aQ, aR int32
	var aS, aT, p, aU, aV, aW, aX, g, R, S, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, w, a5, a6, e, a7, x, y, z, a8, U, V, a9, ba, q int32
	var bb, A, bc, bd, W, be, X, Y, bf, bg, bh, bi, bj, bk, r, bl int32
	var bm, bn, Z, bo, aa, bp, bq, h, br, bs, bt, bu, bv, bw, ab, bx int32
	var by, s, B, bz, bA, bB, bC, bD, bE, bF, bG, ac, C, ad, bH, bI int32
	var ae, bJ, bK, bL, bM, bN, bO, bP, af, bQ, bR, bS, ag, ah, bT, f int32
	var bU, bV, bW, bX, bY, bZ, ai, b0, b1, D, E, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, aj, ak, ca, cb, cc, cd, ce, cf, cg, al, ch, ci, cj int32
	var ck, cl, cm, t, cn, co, cp, cq, cr, cs, am, ct, cu, u, F, cv int32
	var cw, cx, cy, cz, cA, cB, cC, an, G, ao, cD, cE, ap, cF, cG, cH int32
	var cI, cJ, cK, cL, aq, cM, cN, cO, ar, cP, H, cQ, cR, cS, cT, cU int32
	var cV, as, cW, cX, I, J, cY, cZ, c0, c1, c2, c3, c4, c5, at, au int32
	var c6, c7, c8, c9, da, db, dc, dd, av, de, df, dg, dh, di, i, j int32
	var k, dj, dk, dl, dm, dn, do, K, dp, dq, dr int32
	var L int64
	_ = c6
	N = 0
	aw = m.G1
	if aw == 2 {
		goto h
	}
	c = l0
	l = l1
	O = N
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	d = N
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	n = O
m:
	aN = m.G1
	if n != 0 {
		goto n
	}
	P = 1
o:
	if P != 0 {
		goto p
	}
q:
	di = m.G1
	if di == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aB
	l = aD
	O = aC
	goto i
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = k
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	m.StepsLeft = b
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = aK
	goto k
l:
	aM = *(*int32)(unsafe.Add(a, _consts[51]))
	n = base.B2i32(aM != c)
	goto m
n:
	P = aN
	goto o
p:
	aO = m.G1
	Q = 0
	if base.B2i32(aO == Q)|base.B2i32(d == Q) != 0 {
		goto s
	}
	aa = n
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	h = aa
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	f = c
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	t = h
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
	H = f
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	goto q
s:
	o = 0
	aP = m.G1
	if aP == 2 {
		goto G
	}
	g = 16909661
	R = o
	S = o
	T = o
H:
	aY = m.G1
	if aY == 2 {
		goto I
	}
	w = o
J:
	a5 = m.G1
	if a5 == 0 {
		goto K
	}
	x = R
	y = S
	z = T
L:
	a8 = m.G1
	U = 0
	if base.B2i32(a8 == U)|base.B2i32(w == U) != 0 {
		goto M
	}
	q = g
N:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	W = q
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = m.G1
	if bo == 1 {
		i = c
		j = n
		k = 0
		goto a
	}
	aa = Z
	goto t
G:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = aU
	R = aX
	S = aV
	T = aW
	goto H
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	Z = 0
	goto b
I:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	w = a4
	goto J
K:
	a6 = m.G0
	e = a6 - 32
	m.G0 = e
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	m.StepsLeft = b - 1
	a7 = Fn9840(m, g)
	a = m.M
	b = m.StepsLeft
	x = e
	y = e + 8
	z = a7
	goto L
M:
	V = 0
	m.StepsLeft = b - 1
	a9 = Fn7535(m, y, g, z, V)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = g
		Y = V
		goto c
	}
	q = a9
	goto N
O:
	A = 1
	m.StepsLeft = b - 1
	bc = Fn5739(m, q, A)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == A {
		X = q
		Y = A
		goto c
	}
	W = bc
	goto P
Q:
	m.G0 = x + 32
	Z = W
	goto b
u:
	bq = *(*int32)(unsafe.Add(a, _consts[52]))
	h = bq
	goto v
w:
	bs = m.G1
	if bs == 2 {
		goto R
	}
	s = c
	B = h
S:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto T
	}
	ac = 0
U:
	if base.B2i32(bz == 0)|base.B2i32(ac == 0) != 0 {
		goto V
	}
	ae = s
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = 1
	bT = m.G1
	if bT == ah {
		i = c
		j = h
		k = ah
		goto a
	}
	f = ag
	goto x
R:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 8
	bw = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s = bx
	B = by
	goto S
Y:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = C
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = B
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	ag = 0
	goto d
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ac = bG
	goto U
V:
	C = 0
	ad = 1
	m.StepsLeft = b - 1
	bH = Fn8538(m, s, B, C, ad, C)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == ad {
		goto Y
	}
	ae = bH
	goto W
X:
	ag = ae
	goto d
y:
	bV = m.G1
	if bV == 2 {
		goto Z
	}
	D = l
	E = f
aa:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	aj = 0
ac:
	if base.B2i32(b2 == 0)|base.B2i32(aj == 0) != 0 {
		goto ad
	}
e:
	ck = m.G1
	if ck == 1 {
		i = f
		j = h
		k = 2
		goto a
	}
	goto z
Z:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = b0
	E = b1
	goto aa
ae:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = E
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto e
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = b9
	goto ac
ad:
	ak = 0
	m.StepsLeft = b - 1
	Fn3430(m, D, E, ak)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ae
	}
	goto e
A:
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	t = cm
	goto B
C:
	co = m.G1
	if co == 2 {
		goto af
	}
	u = f
	F = t
ag:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto ah
	}
	an = 0
ai:
	if base.B2i32(cv == 0)|base.B2i32(an == 0) != 0 {
		goto aj
	}
	ap = u
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cP = m.G1
	if cP == 1 {
		i = f
		j = t
		k = 3
		goto a
	}
	H = ar
	goto D
af:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = ct
	F = cu
	goto ag
am:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = G
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = F
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	ar = 0
	goto f
ah:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	an = cC
	goto ai
aj:
	G = 0
	ao = 1
	m.StepsLeft = b - 1
	cD = Fn8538(m, u, F, G, ao, G)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ao {
		goto am
	}
	ap = cD
	goto ak
al:
	ar = ap
	goto f
E:
	cR = m.G1
	if cR == 2 {
		goto an
	}
	I = l
	J = H
ao:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto ap
	}
	at = 0
aq:
	if base.B2i32(cY == 0)|base.B2i32(at == 0) != 0 {
		goto ar
	}
g:
	dh = m.G1
	if dh == 1 {
		i = H
		j = t
		k = 4
		goto a
	}
	goto F
an:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(as)))
	cX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	I = cW
	J = cX
	goto ao
as:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	goto g
ap:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	at = c5
	goto aq
ar:
	au = 1
	m.StepsLeft = b - 1
	c6 = Fn3433(m, I, au, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == au {
		goto as
	}
	goto g
r:
	m.StepsLeft = b
	return 2
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, z, A, B, C, D, e, E, F, G, H, I, J, c, g, j int32
	var k, r, s, K, L, N, O, P, Q, R, t, S, T, u, h, b int32
	var U, v, w, V, x, l, n, o, W, y, X, Y, p, Z, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, ai, f, aj, ak, al int32
	i = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	g = l1
	j = l2
	k = l3
	r = i
	s = i
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = i
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	h = r
	b = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = g
	o = h
i:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	p = o
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	q = p
a:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = E
	g = F
	j = G
	k = H
	r = J
	s = I
	goto c
o:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
	m.StepsLeft = d
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = R
	goto e
f:
	T = m.G0
	u = T - 32
	m.G0 = u
	h = base.B2i32(c == 0)
	b = u
	goto g
h:
	if h == 0 {
		goto p
	}
	w = h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4155
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if c != 0 {
		goto r
	}
	l = x
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = b + 4
	o = w
	goto i
p:
	v = -1
	if g <= 0 {
		q = v
		goto a
	}
	w = v
	goto q
r:
	l = g - 1
	goto s
j:
	m.StepsLeft = d - 1
	X = Fn7443(m, n, j, k)
	a = m.M
	d = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	p = X
	goto k
l:
	if c == 0 {
		q = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	goto m
n:
	m.G0 = b + 32
	m.StepsLeft = d
	return q
}
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, z, A, B, C, D, e, E, F, G, H, I, J, c, g, k int32
	var h, r, s, K, L, N, O, P, Q, R, t, S, T, u, i, b int32
	var U, v, w, V, x, l, n, o, W, y, X, Y, p, Z, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, ai, f, aj, ak, al int32
	j = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	g = l1
	k = l2
	h = l3
	r = j
	s = j
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	t = j
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	i = r
	b = s
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	n = g
	o = i
i:
	W = m.G1
	y = 0
	if base.B2i32(W == y)|base.B2i32(t == y) != 0 {
		goto j
	}
	p = o
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	q = p
a:
	ac = m.G1
	if ac == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 24
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = E
	g = F
	k = G
	h = H
	r = J
	s = I
	goto c
o:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 24
	m.StepsLeft = d
	return 0
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = R
	goto e
f:
	T = m.G0
	u = T - 32
	m.G0 = u
	i = base.B2i32(c == 0)
	b = u
	goto g
h:
	if i == 0 {
		goto p
	}
	w = i
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4155
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if c != 0 {
		goto r
	}
	l = x
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = b + 4
	o = w
	goto i
p:
	v = -1
	if g <= 0 {
		q = v
		goto a
	}
	w = v
	goto q
r:
	l = g - 1
	goto s
j:
	m.StepsLeft = d - 1
	X = Fn7443(m, n, k, h)
	a = m.M
	d = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto o
	}
	p = X
	goto k
l:
	if c == 0 {
		q = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	goto m
n:
	m.G0 = b + 32
	m.StepsLeft = d
	return q
}
func Fn7522(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ap, aq, ar, as, at, j, au, av, aw, ax, d, O, P, Q, ay int32
	var az, aA, aB, aC, aD, aE, k, aF, u, l, f, v, aG, R, S, w int32
	var n, aH, T, x, aI, U, aJ, aK, o, aL, V, W, aM, aN, y, X int32
	var aO, Y, Z, aa, p, aP, aQ, g, aR, q, aS, aT, aU, aV, aW, z int32
	var aX, aY, aZ, c, ab, ac, a0, a1, a2, a3, a4, a5, a6, ad, a7, ae int32
	var r, A, af, a8, ag, ah, B, s, a9, ai, C, ba, aj, bb, bc, D int32
	var bd, be, bf, bg, ak, al, e, E, bh, am, bi, F, an, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, G, bs, bt, bu, h, ao, bv, H, bw, I int32
	var bx, by, J, K, L, N, bz, bA, bB, bC, bD, bE, t, bF, bG, bH int32
	i = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	d = l0
	O = i
	P = i
	Q = i
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	k = i
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	l = O
	f = P
	v = Q
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	w = l
	n = v
m:
	aH = m.G1
	if n != 0 {
		goto n
	}
	T = 1
o:
	x = 0
	aI = m.G1
	if base.B2i32(aI == x)|base.B2i32(k == x) != 0 {
		goto p
	}
	U = x
q:
	if U != 0 {
		goto r
	}
	o = w
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	Y = o
	Z = n
u:
	aa = Y
	p = Z
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	g = aa
x:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	H = f
z:
	bw = m.G1
	if bw != 0 {
		goto A
	}
	I = H - g
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
c:
	m.StepsLeft = b
	return
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = au
	O = ax
	P = av
	Q = aw
	goto g
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = N
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = L
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 16
	m.StepsLeft = b
	return
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = aE
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u&8192 != 0 {
		goto c
	}
	l = u
	f = base.B2i32(uint32(u&532676608) < 12582912)
	v = 1
	goto k
l:
	if f != 0 {
		aa = l
		p = v
		goto v
	}
	R = 127
	S = int32(uint32(l)>>22) & R
	w = S
	n = base.B2i32(S != R)
	goto m
n:
	T = aH
	goto o
p:
	U = T
	goto q
r:
	m.StepsLeft = b - 1
	aJ = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		J = w
		K = f
		L = n
		N = 0
		goto d
	}
	o = aJ
	goto s
t:
	V = 0
	if o < V {
		y = V
		goto e
	}
	W = o & 16777215
	aM = *(*int32)(unsafe.Add(a, _consts[54]))
	if aM <= W {
		y = 0
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W<<4)+uint32(_consts[55])))
	y = aN
e:
	X = y + 12
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = X
	Z = aO
	goto u
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = aQ
	goto x
y:
	q = 0
	aS = m.G1
	if aS == 2 {
		goto D
	}
	c = d
	ab = q
	ac = q
E:
	a0 = m.G1
	if a0 == 2 {
		goto F
	}
	ad = q
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	r = ab
	A = ac
	af = q
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	B = r
	s = A
K:
	a9 = m.G1
	if s != 0 {
		goto L
	}
	ai = 1
M:
	C = 0
	ba = m.G1
	if base.B2i32(ba == C)|base.B2i32(ad == C) != 0 {
		goto N
	}
	aj = C
O:
	if aj != 0 {
		goto P
	}
	D = B
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	ak = D
	al = s
S:
	e = ak
	E = al
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ao = 1
	bv = m.G1
	if bv == ao {
		J = g
		K = f
		L = p
		N = ao
		goto d
	}
	H = h
	goto z
D:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = aX
	ab = aY
	ac = aZ
	goto E
V:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = s
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	h = 0
	goto a
F:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ad = a6
	goto G
H:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ae
	A = -17
	af = base.B2i32(uint32(ae&532676608) < 12582912)
	goto I
J:
	if af != 0 {
		e = r
		E = A
		goto T
	}
	ag = 127
	ah = int32(uint32(r)>>22) & ag
	B = ah
	s = base.B2i32(ah != ag)
	goto K
L:
	ai = a9
	goto M
N:
	aj = ai
	goto O
P:
	m.StepsLeft = b - 1
	bb = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto V
	}
	D = bb
	goto Q
R:
	m.StepsLeft = b - 1
	be = Fn3575(m, D)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = bg
	al = -16 - bf
	goto S
U:
	if e&8192 == 0 {
		goto W
	}
	if e&1073745920 != 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	h = bl
	goto a
W:
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if e&31 != 26 {
		goto b
	}
	if e&118810 == 53274 {
		goto b
	}
	if e&131072 != 0 {
		goto Y
	}
	am = 1610612736
Z:
	F = am
aa:
	an = 66584576
	if F&an != an {
		goto ab
	}
	m.StepsLeft = b - 1
	bj = Fn4458(m, c)
	a = m.M
	b = m.StepsLeft
	h = bj + E
	goto a
b:
	bi = *(*int32)(unsafe.Add(a, uint32(c+8)))
	F = bi
	goto aa
Y:
	am = 1879048193
	goto Z
ab:
	h = E + (int32(uint32(F)>>17)&508 + 12)
	goto a
X:
	bk = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h = bk
	goto a
A:
	I = H
	goto B
C:
	m.StepsLeft = b - 1
	Fn7521(m, d, g, I, p)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		J = g
		K = I
		L = p
		N = 2
		goto d
	}
	goto c
	goto c
}
func Fn7610(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, A, B, C, D, l, E, F, G, f, t, n, H, I, J int32
	var K, L, N, O, g, P, Q, u, e, R, v, S, T, c, U, h int32
	var V, w, x, W, X, d, Y, Z, aa, i, ab, y, ac, ad, j, ae int32
	var af, ag, o, ah, ai, aj, p, q, r, ak, al, am, an, ao, ap, s int32
	var aq, ar, as int32
	k = 0
	z = m.G1
	if z == 2 {
		goto d
	}
	f = l0
	t = k
	n = k
e:
	H = m.G1
	if H == 2 {
		goto f
	}
	g = k
g:
	P = m.G1
	if P == 0 {
		goto h
	}
	e = t
i:
	R = m.G1
	v = 0
	if base.B2i32(R == v)|base.B2i32(g == v) != 0 {
		goto j
	}
	c = f
k:
	U = m.G1
	if U != 0 {
		goto l
	}
	h = base.B2i32(c == -1)
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	i = c
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	j = i
b:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	o = j
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	aj = m.G1
	if aj == 0 {
		goto w
	}
	m.StepsLeft = b
	return
d:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 12
	D = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	t = G
	n = F
	goto e
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = r
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(s))) = p
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
	m.StepsLeft = b
	return
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	g = O
	goto g
h:
	Q = m.G0
	u = Q - 16
	m.G0 = u
	e = u
	goto i
j:
	m.StepsLeft = b - 1
	S = Fn3568(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		p = f
		q = n
		r = 0
		goto a
	}
	c = S
	goto k
l:
	h = n
	goto m
n:
	if h != 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[31]))
		i = aa
		goto o
	}
	if 3 <= uint32(c) {
		goto x
	}
y:
	m.G0 = e + 16
	m.StepsLeft = b
	return
x:
	w = 0
	if c < w {
		d = w
		goto c
	}
	x = c & 16777215
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	if W <= x {
		d = 0
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[55])))
	d = X
c:
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if Y != 1 {
		j = d
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if Z&1 != 0 {
		j = d
		goto b
	}
	goto y
p:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	y = 1
	ac = m.G1
	if ac == y {
		p = i
		q = h
		r = y
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = *(*int32)(unsafe.Add(a, _consts[56]))
	o = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn3993(m, o, 16816984, e)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = o
		q = h
		r = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, H, d, I, J, K, L, N, c, f, q, y int32
	var r, O, P, Q, R, S, T, U, g, V, W, h, i, j, X, z int32
	var Y, Z, k, aa, A, ab, ac, ad, s, l, t, n, ae, af, B, ag int32
	var o, ah, ai, C, aj, u, v, w, x, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	p = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	f = l1
	q = l2
	y = p
	r = p
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	g = p
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	i = q
	j = y
g:
	X = m.G1
	z = 0
	if base.B2i32(X == z)|base.B2i32(g == z) != 0 {
		goto h
	}
	k = f
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = k
	t = i
	n = r
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	o = t
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(g == 2) != 0 {
		goto n
	}
o:
	C = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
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
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = I
	f = N
	q = J
	y = K
	r = L
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = x
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	g = U
	goto e
f:
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	i = h + 12
	j = h
	goto g
h:
	m.StepsLeft = b - 1
	Y = Fn7623(m, c, f, i)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		u = f
		v = i
		w = r
		x = 0
		goto a
	}
	k = Y
	goto i
j:
	if k == 0 {
		goto r
	}
	A = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto s
	}
	s = A
t:
	l = k - s
	t = s
	n = ab
	goto k
r:
	C = 2
	goto p
s:
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	s = ad
	goto t
l:
	m.StepsLeft = b - 1
	af = Fn7622(m, c, l, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		u = l
		v = t
		w = n
		x = B
		goto a
	}
	o = af
	goto m
n:
	m.StepsLeft = b - 1
	Fn7608(m, o, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = l
		v = o
		w = n
		x = 2
		goto a
	}
	goto o
q:
	m.G0 = j + 16
	m.StepsLeft = b
	return C
}
func Fn7642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, L, N, O, P, Q, g, R, S, T, U, V, e, c, v, w int32
	var x, W, X, Y, Z, aa, ab, ac, y, ad, l, n, ae, f, af, z int32
	var o, A, ag, p, j, k, ah, B, ai, aj, C, ak, D, al, am, q int32
	var E, an, ao, r, s, t, F, ap, aq, G, u, H, I, J, K, d int32
	var ar, as, at, au, av, aw, ax, h, ay, az, aA int32
	i = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	e = l0
	c = l1
	v = i
	w = i
	x = i
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	y = i
e:
	ad = m.G1
	if ad == 0 {
		goto f
	}
	l = v
	n = x
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	p = l
	j = w
	k = n
i:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(y == B) != 0 {
		goto j
	}
	C = p
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	K = k
m:
	d = K
a:
	ar = m.G1
	if ar == 0 {
		goto n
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
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = R
	c = S
	v = T
	w = V
	x = U
	goto c
o:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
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
	y = ac
	goto e
f:
	l = base.B2i32(e == c)
	n = 6
	goto g
h:
	if l != 0 {
		d = n
		goto a
	}
	f = 0
	if c == f {
		d = f
		goto a
	}
	if c&3 != 0 {
		d = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af&31 != 5 {
		d = f
		goto a
	}
	z = 12
	o = *(*int32)(unsafe.Add(a, uint32(e+z)))
	A = *(*int32)(unsafe.Add(a, uint32(c+z)))
	ag = base.B2i32(o != A)
	if o != A {
		d = f
		goto a
	}
	p = ag
	j = o
	k = f
	goto i
j:
	m.StepsLeft = b - 1
	ai = Fn7639(m, e, c)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto o
	}
	C = ai
	goto k
l:
	if C == 0 {
		d = k
		goto a
	}
	D = e + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if al&32 != 0 {
		goto p
	}
	q = D
q:
	E = c + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an&32 != 0 {
		goto r
	}
	r = E
s:
	if r == q {
		d = 6
		goto a
	}
	if j != 0 {
		goto t
	}
u:
	I = 0
v:
	if I != 0 {
		goto w
	}
	J = 6
x:
	K = J
	goto m
p:
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	q = am
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	r = ao
	goto s
t:
	s = q
	t = r
	F = j
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = ap - aq
	if G != 0 {
		I = G
		goto v
	}
	u = 1
	H = F - u
	if H != 0 {
		s = s + u
		t = t + u
		F = H
		goto y
	}
	goto u
w:
	J = 0
	goto x
n:
	m.StepsLeft = b
	return d
}
func Fn7696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, u, ah, ai, aj, d, c, K, ak, al, am int32
	var an, ao, ap, aq, j, ar, as, L, v, g, at, au, N, av, aw, k int32
	var ax, O, P, ay, az, l, aA, Q, aB, aC, aD, aE, aF, w, aG, aH int32
	var aI, n, x, R, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, p, q int32
	var r, aS, S, y, aT, aU, h, aV, z, aW, aX, s, aY, aZ, T, a0 int32
	var e, U, a1, V, a2, a3, a4, W, A, a5, B, C, D, a6, a7, a8 int32
	var a9, ba, bb, E, bc, bd, be, X, Y, bf, F, bg, i, f, bh, bi int32
	var Z, bj, bk, aa, ab, bl, G, H, I, bm, bn, bo, bp, bq, br, J int32
	var bs, bt, bu int32
	t = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	d = l0
	c = l1
	K = t
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	j = t
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	v = t
	g = K
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	N = v
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	k = d
o:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(j == O) != 0 {
		goto p
	}
q:
	az = m.G1
	if az == 0 {
		goto r
	}
	l = k
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	F = c
u:
	bg = m.G1
	if bg == 0 {
		ab = F
		goto v
	}
	i = l
	f = F
a:
	bh = m.G1
	if bh == 0 {
		goto w
	}
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	aa = f
z:
	ab = aa
v:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = ah
	c = ai
	K = aj
	goto g
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = I
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = g
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = b
	return 0
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	j = aq
	goto i
j:
	as = m.G0
	L = as - 16
	m.G0 = L
	v = base.B2i32(c == 0)
	g = L
	goto k
l:
	if v != 0 {
		i = d
		f = c
		goto a
	}
	if c&3 != 0 {
		i = d
		f = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	N = au&31 - 5
	goto m
n:
	switch N {
	case 0:
	case 1:
		l = d
		goto s
	default:
		i = d
		f = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[31]))
	k = aw
	goto o
p:
	P = 0
	m.StepsLeft = b - 1
	Fn3993(m, k, 16845585, P)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		G = k
		H = c
		I = P
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Q = 0
	aB = m.G1
	if aB == 2 {
		goto B
	}
	n = c
	x = l
	R = Q
C:
	aJ = m.G1
	if aJ == 2 {
		goto D
	}
	o = Q
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	q = x
	r = R
G:
	aS = m.G1
	S = 0
	if base.B2i32(aS == S)|base.B2i32(o == S) != 0 {
		goto H
	}
	h = q
I:
	aV = m.G1
	if aV != 0 {
		goto J
	}
	z = base.B2i32(0 <= h)
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	s = z
M:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto N
	}
	e = h
O:
	U = 1
	a1 = m.G1
	V = 0
	if base.B2i32(a1 == V)&base.B2i32(V <= e+1073741824) != 0 {
		A = e<<(uint(U)%32) | U
		goto d
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	W = e
Q:
	A = W
d:
	a5 = m.G1
	if a5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	bf = m.G1
	if bf == Y {
		G = l
		H = c
		I = Y
		goto b
	}
	F = X
	goto u
B:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = aG
	x = aI
	R = aH
	goto C
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = r
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	X = 0
	goto e
D:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	o = aP
	goto E
F:
	aR = m.G0
	p = aR - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	q = p + 12
	r = p
	goto G
H:
	y = 0
	m.StepsLeft = b - 1
	aT = Fn6979(m, n, q, y, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		B = n
		C = q
		D = y
		goto c
	}
	h = aT
	goto I
J:
	z = n
	goto K
L:
	if z == 0 {
		A = 2
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aX
	goto M
N:
	m.StepsLeft = b - 1
	aZ = Fn7620(m, s, h)
	a = m.M
	b = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		B = s
		C = h
		D = T
		goto c
	}
	e = aZ
	goto O
P:
	m.StepsLeft = b - 1
	a3 = Fn3269(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		B = s
		C = e
		D = 2
		goto c
	}
	W = a3
	goto Q
R:
	m.G0 = r + 16
	X = A
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto x
y:
	Z = 1
	m.StepsLeft = b - 1
	bj = Fn8625(m, f, 143, Z, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == Z {
		G = i
		H = f
		I = 2
		goto b
	}
	aa = bj
	goto z
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return ab
}
func Fn7706(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, E, F, G, H, e, I, J, K, L, N, c, v, w, p int32
	var q, O, P, Q, R, S, T, U, h, V, W, i, j, k, X, x int32
	var y, Y, Z, f, aa, z, ab, ac, ad, A, l, n, ae, af, B, ag int32
	var o, ah, ai, C, aj, r, s, t, u, ak, al, am, an, ao, ap, g int32
	var aq, ar, as int32
	d = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	c = l0
	v = d
	w = d
	p = d
	q = d
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	h = d
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	j = v
	k = w
g:
	X = m.G1
	x = 0
	if base.B2i32(X == x)|base.B2i32(h == x) != 0 {
		goto h
	}
	f = p
i:
	aa = m.G1
	if aa == 0 {
		goto j
	}
	l = j
	n = q
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	o = l
m:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(h == 2) != 0 {
		goto n
	}
o:
	C = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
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
	c = I
	v = N
	w = J
	p = K
	q = L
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
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	h = U
	goto e
f:
	W = m.G0
	i = W - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1
	j = i + 12
	k = i
	goto g
h:
	y = 0
	m.StepsLeft = b - 1
	Y = Fn7623(m, c, y, j)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		r = j
		s = p
		t = q
		u = y
		goto a
	}
	f = Y
	goto i
j:
	if f == 0 {
		goto r
	}
	z = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto s
	}
	A = z
t:
	l = f - A
	n = ab
	goto k
r:
	C = 2
	goto p
s:
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ad
	goto t
l:
	m.StepsLeft = b - 1
	af = Fn7622(m, c, l, n)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		r = l
		s = f
		t = n
		u = B
		goto a
	}
	o = af
	goto m
n:
	m.StepsLeft = b - 1
	Fn7608(m, o, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		r = o
		s = f
		t = n
		u = 2
		goto a
	}
	goto o
q:
	m.G0 = k + 16
	m.StepsLeft = b
	return C
}
func Fn7753(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, V, W, X, Y, Z, h, aa, ab, ac, ad, c, y, z, A, ae int32
	var af, ag, ah, ai, aj, ak, i, al, B, C, am, p, an, D, E, q int32
	var r, s, F, ao, j, ap, aq, ar, g, as, G, H, at, au, t, k int32
	var av, aw, I, ax, d, ay, J, az, K, aA, aB, aC, aD, aE, L, aF int32
	var aG, l, N, aH, aI, aJ, aK, aL, aM, aN, O, aO, aP, n, aQ, P int32
	var u, aR, aS, e, aT, Q, aU, R, aV, aW, aX, aY, aZ, a0, S, a1 int32
	var a2, a3, T, a4, U, a5, v, w, x, a6, a7, a8, a9, ba, bb, o int32
	var bc, bd, be int32
	f = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	y = f
	z = f
	A = f
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	i = f
g:
	al = m.G1
	if al != 0 {
		goto h
	}
	B = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&8192 != 0 {
		goto i
	}
	p = B
j:
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	D = 127
	E = int32(uint32(C)>>22) & D
	q = p + an
	r = E
	s = p
	F = base.B2i32(E != D)
k:
	ao = m.G1
	j = 0
	ap = m.G1
	if base.B2i32(F&base.B2i32(ao == j) == j)&(base.B2i32(ap == j)|base.B2i32(i == j)) != 0 {
		goto l
	}
	g = r
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	k = c
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	d = k
q:
	ay = m.G1
	if base.B2i32(ay == 0)&base.B2i32(uint32(d) <= 1073741823) != 0 {
		goto r
	}
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	U = d
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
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
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = aa
	y = ad
	z = ac
	A = ab
	goto e
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	i = ak
	goto g
h:
	q = y
	r = z
	s = A
	F = f
	goto k
i:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	p = am
	goto j
l:
	m.StepsLeft = b - 1
	aq = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		v = c
		w = r
		x = 0
		goto a
	}
	g = aq
	goto m
n:
	G = 0
	if g < G {
		t = G
		goto b
	}
	H = g & 16777215
	at = *(*int32)(unsafe.Add(a, _consts[54]))
	if at <= H {
		t = 0
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[55])))
	t = au
b:
	k = t
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn3611(m, s, q, 0, k)
	a = m.M
	b = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		v = k
		w = g
		x = I
		goto a
	}
	d = aw
	goto q
r:
	J = 1
	m.StepsLeft = b
	return d<<(uint(J)%32) | J
s:
	K = 0
	aA = m.G1
	if aA == 2 {
		goto v
	}
	l = d
	N = K
w:
	aH = m.G1
	if aH == 2 {
		goto x
	}
	O = K
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	n = N
A:
	aQ = m.G1
	P = 0
	if base.B2i32(aQ == P)|base.B2i32(O == P) != 0 {
		goto B
	}
	e = n
C:
	aT = m.G1
	if aT == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		v = d
		w = g
		x = 2
		goto a
	}
	U = T
	goto t
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 8
	aE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = aF
	N = aG
	goto w
E:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 8
	T = 0
	goto c
x:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	O = aN
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	n = aP
	goto A
B:
	u = 1
	m.StepsLeft = b - 1
	aR = Fn3252(m, n, u, u)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == u {
		goto E
	}
	e = aR
	goto C
D:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = l
	R = 1
G:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = R
	T = e
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q&-16744449 | 32768
	R = l
	goto G
u:
	m.StepsLeft = b
	return U
}
func Fn7808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, as, at, au, av, aw, y, ax, ay, az, d, c, V, aA, aB, aC int32
	var aD, aE, aF, aG, l, aH, aI, W, X, e, aJ, z, aK, aL, Y, n int32
	var aM, A, Z, aN, aO, B, aa, aP, aQ, C, ab, aR, aS, ac, o, aT int32
	var D, E, f, F, i, aU, aV, ad, aW, aX, p, aY, ae, af, aZ, a0 int32
	var q, a1, ag, a2, a3, a4, a5, a6, G, a7, a8, a9, r, H, ah, ba int32
	var bb, bc, bd, be, bf, bg, s, bh, bi, t, u, v, bj, ai, I, bk int32
	var bl, j, bm, J, bn, bo, w, bp, bq, aj, br, g, ak, bs, al, bt int32
	var bu, bv, am, K, bw, L, N, O, bx, by, bz, bA, bB, bC, P, bD int32
	var bE, bF, an, ao, bG, Q, bH, k, h, bI, bJ, ap, bK, bL, aq, ar int32
	var bM, R, S, T, bN, bO, bP, bQ, bR, bS, U, bT, bU, bV int32
	x = 0
	as = m.G1
	if as == 2 {
		goto j
	}
	d = l0
	c = l1
	V = x
k:
	aA = m.G1
	if aA == 2 {
		goto l
	}
	l = x
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	f = d
	F = x
	i = V
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ad = F
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	p = f
s:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(l == ae) != 0 {
		goto t
	}
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	q = p
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = c
y:
	bH = m.G1
	if bH == 0 {
		ar = Q
		goto z
	}
	k = q
	h = Q
a:
	bI = m.G1
	if bI == 0 {
		goto A
	}
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	aq = h
D:
	ar = aq
z:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)+4))
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = ax
	c = ay
	V = az
	goto k
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = T
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = i
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	m.StepsLeft = b
	return 0
l:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	l = aG
	goto m
n:
	aI = m.G0
	W = 16
	X = aI - W
	m.G0 = X
	e = 0
	aJ = m.G0
	z = aJ - W
	if d == e {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK&31 != 20 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = aL
e:
	f = E
	F = base.B2i32(c == e)
	i = X
	goto o
c:
	if 44799 < uint32(d) {
		goto F
	}
	Y = 8
G:
	n = int32(uint32(d) >> (uint(Y) % 32))
	if n == 0 {
		D = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aM) <= uint32(n) {
		D = e
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	Z = A + 20
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aN&1 == 0 {
		goto H
	}
	B = Z
I:
	aa = int32(uint32(n) >> 9)
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aP) <= uint32(aa) {
		o = e
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aQ+aa<<2)))
	if C == 0 {
		o = e
		goto g
	}
	ab = C + 20
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if aR&1 != 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aS
K:
	o = ac + n&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	if o == 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	D = aT
f:
	E = D
	goto e
F:
	Y = 12
	goto G
H:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = aO
	goto I
J:
	ac = ab
	goto K
L:
	E = 0
	goto e
p:
	if F != 0 {
		k = f
		h = c
		goto a
	}
	if c&3 != 0 {
		k = f
		h = c
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = aV&31 - 5
	goto q
r:
	switch ad {
	case 0:
	case 1:
		q = f
		goto w
	default:
		k = f
		h = c
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[31]))
	p = aX
	goto s
t:
	af = 0
	m.StepsLeft = b - 1
	Fn3993(m, p, 16845585, af)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		R = p
		S = c
		T = af
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ag = 0
	a2 = m.G1
	if a2 == 2 {
		goto M
	}
	r = c
	H = q
	ah = ag
N:
	ba = m.G1
	if ba == 2 {
		goto O
	}
	s = ag
P:
	bh = m.G1
	if bh == 0 {
		goto Q
	}
	u = H
	v = ah
R:
	bj = m.G1
	ai = 0
	if base.B2i32(bj == ai)|base.B2i32(s == ai) != 0 {
		goto S
	}
	j = u
T:
	bm = m.G1
	if bm != 0 {
		goto U
	}
	J = base.B2i32(0 <= j)
V:
	bn = m.G1
	if bn == 0 {
		goto W
	}
	w = J
X:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto Y
	}
	g = j
Z:
	ak = 1
	bs = m.G1
	al = 0
	if base.B2i32(bs == al)&base.B2i32(al <= g+1073741824) != 0 {
		K = g<<(uint(ak)%32) | ak
		goto h
	}
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(s == 2) != 0 {
		goto aa
	}
	am = g
ab:
	K = am
h:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ao = 1
	bG = m.G1
	if bG == ao {
		R = q
		S = c
		T = ao
		goto b
	}
	Q = an
	goto y
M:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = a7
	H = a9
	ah = a8
	goto N
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = O
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	an = 0
	goto i
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	s = bg
	goto P
Q:
	bi = m.G0
	t = bi - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = H
	u = t + 12
	v = t
	goto R
S:
	I = 0
	m.StepsLeft = b - 1
	bk = Fn6979(m, r, u, I, I)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		L = r
		N = u
		O = I
		goto d
	}
	j = bk
	goto T
U:
	J = r
	goto V
W:
	if J == 0 {
		K = 2
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bo
	goto X
Y:
	m.StepsLeft = b - 1
	bq = Fn7620(m, w, j)
	a = m.M
	b = m.StepsLeft
	aj = 1
	br = m.G1
	if br == aj {
		L = w
		N = j
		O = aj
		goto d
	}
	g = bq
	goto Z
aa:
	m.StepsLeft = b - 1
	bu = Fn3269(m, g)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		L = w
		N = g
		O = 2
		goto d
	}
	am = bu
	goto ab
ac:
	m.G0 = v + 16
	an = K
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto B
C:
	ap = 1
	m.StepsLeft = b - 1
	bK = Fn8625(m, h, 143, ap, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == ap {
		R = k
		S = h
		T = 2
		goto b
	}
	aq = bK
	goto D
E:
	m.G0 = i + 16
	m.StepsLeft = b
	return ar
}
func Fn7856(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, N, O, P, Q, R, d, S, T, U, V, u, b, v, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, w, n, e, ae, x, y, o, f int32
	var af, z, p, ag, A, ah, ai, g, aj, B, C, D, ak, al, q, am int32
	var an, ao, E, r, h, s, ap, aq, F, ar, t, as, at, G, au, H int32
	var I, J, K, L, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	u = l0
	b = l1
	v = j
	k = j
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = j
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = u
	e = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	o = n
	f = e
j:
	af = m.G1
	if f != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	g = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	r = g
	h = f
	s = k
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = h
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	G = t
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
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S
	b = V
	v = T
	k = U
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = c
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
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	n = w
	e = w & 3145728
	goto h
i:
	if e != 0 {
		G = e
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	o = y
	f = base.B2i32(y != x)
	goto j
k:
	z = af
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ah = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = o
		J = f
		K = k
		L = 0
		goto a
	}
	g = ah
	goto p
q:
	B = b + 16
	C = 0
	if g < C {
		q = C
		goto b
	}
	D = g & 16777215
	ak = *(*int32)(unsafe.Add(a, _consts[54]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[55])))
	q = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an&32 != 0 {
		goto y
	}
	E = B
z:
	r = q
	h = E
	s = am
	goto r
y:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	E = ao
	goto z
s:
	m.StepsLeft = c - 1
	aq = Fn7540(m, h, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		I = r
		J = h
		K = s
		L = F
		goto a
	}
	t = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | at&-3145729
	goto v
x:
	if G != 3145728 {
		goto A
	}
	H = 0
B:
	m.StepsLeft = c
	return H
A:
	H = 6
	goto B
}
func Fn7857(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, N, O, P, Q, R, d, S, T, U, V, u, b, v, k, W int32
	var X, Y, Z, aa, ab, ac, l, ad, w, n, e, ae, x, y, o, f int32
	var af, z, p, ag, A, ah, ai, g, aj, B, C, D, ak, al, q, am int32
	var an, ao, E, r, h, s, ap, aq, F, ar, t, as, at, G, au, H int32
	var I, J, K, L, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	u = l0
	b = l1
	v = j
	k = j
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	l = j
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	n = u
	e = v
h:
	ae = m.G1
	if ae == 0 {
		goto i
	}
	o = n
	f = e
j:
	af = m.G1
	if f != 0 {
		goto k
	}
	z = 1
l:
	p = 0
	ag = m.G1
	if base.B2i32(ag == p)|base.B2i32(l == p) != 0 {
		goto m
	}
	A = p
n:
	if A != 0 {
		goto o
	}
	g = o
p:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	r = g
	h = f
	s = k
r:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	t = h
t:
	as = m.G1
	if as == 0 {
		goto u
	}
v:
	G = t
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
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = S
	b = V
	v = T
	k = U
	goto d
a:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 16
	m.StepsLeft = c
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
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	n = w
	e = w & 3145728
	goto h
i:
	if e != 0 {
		G = e
		goto w
	}
	x = 127
	y = int32(uint32(n)>>22) & x
	o = y
	f = base.B2i32(y != x)
	goto j
k:
	z = af
	goto l
m:
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	ah = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = o
		J = f
		K = k
		L = 0
		goto a
	}
	g = ah
	goto p
q:
	B = b + 16
	C = 0
	if g < C {
		q = C
		goto b
	}
	D = g & 16777215
	ak = *(*int32)(unsafe.Add(a, _consts[54]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[55])))
	q = al
b:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if an&32 != 0 {
		goto y
	}
	E = B
z:
	r = q
	h = E
	s = am
	goto r
y:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	E = ao
	goto z
s:
	m.StepsLeft = c - 1
	aq = Fn7540(m, h, s, r)
	a = m.M
	c = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		I = r
		J = h
		K = s
		L = F
		goto a
	}
	t = aq
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t | at&-3145729
	goto v
x:
	if G == 1048576 {
		goto A
	}
	H = 0
B:
	m.StepsLeft = c
	return H
A:
	H = 6
	goto B
}
func Fn7922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, R, S, T, U, V, n, W, X, Y, c, e, o, Z, aa, ab int32
	var ac, ad, ae, af, h, ag, ah, A, f, B, ai, aj, C, p, ak, al int32
	var am, an, ao, q, ap, aq, ar, g, D, E, as, at, au, av, aw, ax int32
	var ay, F, az, G, aA, i, j, aB, H, r, aC, aD, d, aE, s, I int32
	var aF, J, K, aG, aH, aI, aJ, aK, aL, t, aM, aN, aO, L, aP, N int32
	var O, u, aQ, k, aR, aS, P, aT, l, aU, aV, aW, Q, aX, aY, v int32
	var aZ, a0, a1, w, x, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	z = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	e = l1
	o = z
d:
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = z
f:
	ag = m.G1
	if ag != 0 {
		goto g
	}
	ah = m.G0
	A = ah - 16
	m.G0 = A
	f = A
	B = base.B2i32(e+1073741824 < 0)
h:
	ai = m.G1
	if B|ai != 0 {
		goto i
	}
	O = 1
	u = e<<(uint(O)%32) | O
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	k = u
l:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(h == 1) != 0 {
		goto m
	}
	l = k
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	v = l
p:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = W
	e = Y
	o = X
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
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
	h = af
	goto f
g:
	f = o
	B = o
	goto h
i:
	aj = m.G1
	C = 0
	if base.B2i32(aj == C)|base.B2i32(h == C) != 0 {
		goto t
	}
	N = e
u:
	u = N
	goto j
t:
	p = 0
	ak = m.G1
	if ak == 2 {
		goto v
	}
	g = e
	D = p
	E = p
w:
	as = m.G1
	if as == 2 {
		goto x
	}
	F = p
y:
	az = m.G1
	if az == 0 {
		goto z
	}
	i = D
	j = E
A:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(F == H) != 0 {
		goto B
	}
	d = i
C:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aP = m.G1
	if aP == 1 {
		w = e
		x = 0
		goto a
	}
	N = L
	goto u
v:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	g = ap
	D = aq
	E = ar
	goto w
E:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	L = 0
	goto b
x:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	F = ay
	goto y
z:
	G = g >> 31
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	i = aA
	j = G ^ g - G
	goto A
B:
	r = 1
	m.StepsLeft = b - 1
	aC = Fn3252(m, i, r, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == r {
		goto E
	}
	d = aC
	goto C
D:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&16384 != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = j
	J = s
	K = 1
G:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = K
	if g < 0 {
		goto H
	}
I:
	L = d
	goto b
F:
	I = s&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = I
	K = j
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -8193
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	k = f + 12
	goto l
m:
	m.StepsLeft = b - 1
	aS = Fn7892(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aT = m.G1
	if aT == P {
		w = k
		x = P
		goto a
	}
	l = aS
	goto n
o:
	if !(0 <= l) {
		aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
		v = aY
		goto p
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if aV&4064 != 0 {
		goto J
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = aW
K:
	aX = *(*int32)(unsafe.Add(a, uint32(Q+l<<2)))
	m.G0 = f + 16
	m.StepsLeft = b
	return aX
J:
	Q = c + 16
	goto K
q:
	m.StepsLeft = b - 1
	Fn7893(m, c, v)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = v
		x = 2
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, H, I, J, K, g, L, N, O, c, e, s, P, Q, R int32
	var S, T, U, V, q, W, d, X, Y, t, u, v, h, i, Z, r int32
	var w, aa, x, ab, ac, ad, y, ae, z, A, j, k, af, B, ag, ah int32
	var C, D, E, ai, aj, ak, al, am, an, l, ao, ap, aq int32
	var ar, f, as, n, at, o, F int64
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	c = l1
	e = p
	s = p
	f = 0
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	q = p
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
	v = l0
	h = e
	i = d
	n = f
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
l:
	aa = m.G1
	x = 0
	if base.B2i32(aa == x)|base.B2i32(q == x) != 0 {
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
	j = h
	k = i
	o = n
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
s:
	ah = m.G1
	if ah == 0 {
		goto t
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
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int64)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = L
	e = O
	s = N
	f = ar
	goto d
b:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 20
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
	q = V
	goto f
g:
	d = s
	goto h
i:
	if d != 0 {
		j = e
		k = d
		o = f
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		o = f
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		j = e
		k = d
		o = f
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	u = t & -2
	v = u
	h = t
	i = u
	n = as
	goto j
k:
	r = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18084512 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if w != 0 {
		r = w
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4019(m, i, 18084512)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		C = h
		D = i
		F = n
		E = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	y = c + 20
	if h&1 != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae
w:
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	if at == n {
		goto x
	}
	A = 0
y:
	m.StepsLeft = b
	return A
v:
	z = y
	goto w
x:
	A = 6
	goto y
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16782526)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		C = j
		D = k
		F = o
		E = B
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8107(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, E, F, c, G, H, I, J, K, L, N int32
	var d, O, k, P, Q, R, S, T, U, V, e, W, X, Y, Z, aa int32
	var ab, ac, l, ad, ae, f, af, n, ag, ah, ai, aj, ak, al, am, o int32
	var an, ao, ap, aq, ar, as, at, p, au, av, q, g, aw, ax, ay, az int32
	var aA, aB, aC, aD, h, aE, aF, aG, aH, aI, aJ, aK, r, aL, s, aM int32
	var i, aN, t, aO, aP, aQ, aR, aS, aT, aU, u, aV, aW, aX, aY, aZ int32
	var v, a0, a1, w, x, a2, a3, a4, a5, a6, y, a7, a8, a9, ba, bb int32
	_ = ag
	j = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	d = j
f:
	O = m.G1
	k = 0
	if base.B2i32(O == k)|base.B2i32(d == k) != 0 {
		goto g
	}
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	g = c
j:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = F
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = x
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + y
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = w
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + y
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
	d = N
	goto f
g:
	P = m.G1
	if P == 2 {
		goto n
	}
	e = c
o:
	W = m.G1
	if W == 2 {
		goto p
	}
	l = j
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	f = e
s:
	af = m.G1
	n = 0
	if base.B2i32(af == n)|base.B2i32(l == n) != 0 {
		goto t
	}
b:
	as = m.G1
	if as == 1 {
		w = c
		x = 0
		goto a
	}
	goto h
n:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
	goto o
u:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + o
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = f
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + o
	goto b
p:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ac
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(e+180)))
	f = ae
	goto s
t:
	m.StepsLeft = b - 1
	ag = Fn3126(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto u
	}
	goto b
i:
	p = c + 160
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	av = au&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(av)
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(q+76))) = 17
	g = q
	goto j
k:
	ax = m.G1
	if ax == 2 {
		goto v
	}
	h = g
w:
	aE = m.G1
	if aE == 2 {
		goto x
	}
	r = 0
y:
	aL = m.G1
	if aL == 0 {
		goto z
	}
	i = h
A:
	aN = m.G1
	t = 0
	if base.B2i32(aN == t)|base.B2i32(r == t) != 0 {
		goto B
	}
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
E:
	v = 1
	a0 = m.G1
	if a0 == v {
		w = g
		x = v
		goto a
	}
	goto l
v:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto w
F:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + u
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = i
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + u
	goto E
x:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	r = aK
	goto y
z:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = 8
	aM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	i = aM
	goto A
B:
	m.StepsLeft = b - 1
	Fn9661(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aj, ak, al, am, an, z, ao, ap, aq, r, d, A, ar, as, at int32
	var au, av, aw, ax, s, ay, T, f, az, aA, aB, aC, aD, g, aE, aF int32
	var aG, aH, aI, c, h, i, U, V, aJ, aK, aL, aM, aN, aO, aP, t int32
	var aQ, aR, W, e, j, aS, aT, X, Y, B, k, l, aU, u, C, D int32
	var aV, Z, aW, aX, aa, aY, ab, aZ, v, a0, n, o, p, a1, ac, a2 int32
	var a3, ad, ae, af, a4, a5, a6, E, a7, a8, a9, F, G, H, I, ba int32
	var bb, bc, bd, be, bf, q, bg, bh, bi, ag, bj, w, bk, J, bl, bm int32
	var bn, x, ah, bo, y, bp, K, bq, br, L, bs, ai, bt, bu, N, bv int32
	var bw, bx, O, P, Q, by, bz, bA, bB, bC, bD, R, bE, bF, bG int32
	S = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	r = l0
	d = l1
	A = S
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	s = S
i:
	ay = m.G1
	T = 0
	if base.B2i32(ay == T)|base.B2i32(s == T) != 0 {
		goto j
	}
	w = A
k:
	bk = m.G1
	if bk != 0 {
		goto l
	}
	J = base.B2i32(d == 0)
m:
	bl = m.G1
	if bl == 0 {
		goto n
	}
	y = J
o:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	L = y
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ai = L
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	N = ai
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	r = ao
	d = aq
	A = ap
	goto g
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = P
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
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
	s = ax
	goto i
j:
	f = 0
	az = m.G1
	if az == 2 {
		goto y
	}
	c = r
	h = f
	i = f
	U = f
	V = f
z:
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	t = f
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	e = U
	j = V
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	B = h
	k = i
	l = e
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	D = B
H:
	aV = m.G1
	Z = 0
	if base.B2i32(aV == Z)|base.B2i32(t == Z) != 0 {
		goto I
	}
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	aa = D
L:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	n = aa
	o = k
	p = l
b:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	ad = n
	ae = o
	af = p
Q:
	a4 = m.G1
	if a4 == 0 {
		goto R
	}
	E = ad
S:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(t == 2) != 0 {
		goto T
	}
U:
	a9 = m.G1
	if a9 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G1
	if bj == 1 {
		O = r
		P = A
		Q = 0
		goto a
	}
	w = ag
	goto k
y:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aE
	h = aF
	i = aI
	U = aG
	V = aH
	goto z
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = I
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 20
	ag = 0
	goto e
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	t = aP
	goto B
C:
	aR = m.G0
	W = aR - 16
	m.G0 = W
	e = base.B2i32(c == 0)
	j = W
	goto D
E:
	if e != 0 {
		n = h
		o = i
		p = e
		goto b
	}
	if c&3 != 0 {
		n = h
		o = i
		p = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT&31 != 12 {
		n = h
		o = i
		p = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	B = Y
	k = X
	l = Y
	goto F
G:
	u = B
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18085776 {
		aa = u
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if C != 0 {
		u = C
		goto W
	}
	D = C
	goto H
I:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18085776)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		F = D
		G = k
		H = l
		I = 0
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ab = c + 20
	if k&1 == 0 {
		goto X
	}
	v = ab
Y:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a0&14336 == 6144 {
		ad = v
		ae = k
		af = l
		goto Q
	}
	m.G0 = j + 16
	ag = v
	goto e
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	v = aZ
	goto Y
N:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a2 = m.G1
	if a2 == ac {
		F = n
		G = o
		H = p
		I = ac
		goto c
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	a6 = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	E = a5
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, E, 16996176, j)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		F = E
		G = ae
		H = af
		I = 2
		goto c
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = r
	goto m
n:
	if J != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm&31 != 12 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = bn & -2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 18085776 {
		ai = x
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if ah != 0 {
		x = ah
		goto Z
	}
d:
	bo = *(*int32)(unsafe.Add(a, _consts[57]))
	y = bo
	goto o
p:
	K = 1
	m.StepsLeft = b - 1
	bq = Fn8297(m, y, w, d, K)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == K {
		O = y
		P = w
		Q = K
		goto a
	}
	L = bq
	goto q
r:
	m.StepsLeft = b
	return L
t:
	bu = *(*int32)(unsafe.Add(a, _consts[31]))
	N = bu
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16939826, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		O = N
		P = w
		Q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8263(m *base.Module, l0 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[31]))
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
	bE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b
	return bE
}
func Fn8286(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, az, aA, aB, aC, aD, D, aE, aF, aG, u, E, F, aH, aI, aJ int32
	var aK, aL, aM, aN, G, aO, Y, f, aP, aQ, aR, aS, aT, g, aU, aV int32
	var aW, aX, aY, c, h, i, Z, aa, aZ, a0, a1, a2, a3, a4, a5, v int32
	var a6, a7, ab, d, j, a8, a9, ac, ad, H, k, l, ba, w, I, J int32
	var bb, ae, bc, bd, af, be, ag, bf, x, bg, n, o, p, bh, ah, bi int32
	var bj, ai, aj, ak, bk, bl, bm, K, bn, bo, bp, L, N, O, P, bq int32
	var br, bs, bt, bu, bv, q, bw, bx, by, al, bz, e, bA, bB, Q, bC int32
	var R, bD, bE, bF, bG, bH, r, bI, bJ, bK, bL, bM, S, T, y, am int32
	var an, bN, bO, bP, bQ, bR, bS, bT, ao, bU, bV, U, ap, bW, bX, bY int32
	var V, W, bZ, aq, b0, b1, ar, b2, b3, b4, b5, b6, b7, b8, s, b9 int32
	var ca, cb, as, at, cc, z, cd, A, au, ce, cf, B, av, cg, ch, ci int32
	var cj, t, aw, ax, ay, ck, cl, cm, cn, co, cp, X, cq, cr, cs int32
	var ct, cu, cv, cw int64
	C = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	u = l0
	E = C
	F = C
g:
	aH = m.G1
	if aH == 2 {
		goto h
	}
	G = C
i:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(G == Y) != 0 {
		goto j
	}
	e = E
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	Q = u
m:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(G == 1) != 0 {
		goto n
	}
	z = F
o:
	cd = m.G1
	if cd == 0 {
		goto p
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
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = aE
	E = aG
	F = aF
	goto g
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ay
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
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
	G = aN
	goto i
j:
	f = 0
	aP = m.G1
	if aP == 2 {
		goto q
	}
	c = u
	h = f
	i = f
	Z = f
	aa = f
r:
	aZ = m.G1
	if aZ == 2 {
		goto s
	}
	v = f
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	d = Z
	j = aa
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	H = h
	k = i
	l = d
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	J = H
z:
	bb = m.G1
	ae = 0
	if base.B2i32(bb == ae)|base.B2i32(v == ae) != 0 {
		goto A
	}
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	af = J
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	n = af
	o = k
	p = l
a:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(v == 1) != 0 {
		goto F
	}
G:
	bj = m.G1
	if bj == 0 {
		goto H
	}
	ai = n
	aj = o
	ak = p
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	K = ai
K:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(v == 2) != 0 {
		goto L
	}
M:
	bp = m.G1
	if bp == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		aw = u
		ax = E
		ay = 0
		goto c
	}
	e = al
	goto k
q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aU
	h = aV
	i = aY
	Z = aW
	aa = aX
	goto r
b:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = P
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	al = 0
	goto d
s:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	v = a5
	goto t
u:
	a7 = m.G0
	ab = a7 - 16
	m.G0 = ab
	d = base.B2i32(c == 0)
	j = ab
	goto v
w:
	if d != 0 {
		n = h
		o = i
		p = d
		goto a
	}
	if c&3 != 0 {
		n = h
		o = i
		p = d
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&31 != 12 {
		n = h
		o = i
		p = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	H = ad
	k = ac
	l = ad
	goto x
y:
	w = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18085776 {
		af = w
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if I != 0 {
		w = I
		goto O
	}
	J = I
	goto z
A:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18085776)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		L = J
		N = k
		O = l
		P = 0
		goto b
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ag = c + 20
	if k&1 == 0 {
		goto P
	}
	x = ag
Q:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(x+28))))
	if bg&14336 == 6144 {
		ai = x
		aj = k
		ak = l
		goto I
	}
	m.G0 = j + 16
	al = x
	goto d
P:
	bf = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = bf
	goto Q
F:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bi = m.G1
	if bi == ah {
		L = n
		N = o
		O = p
		P = ah
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bl = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	bm = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	K = bl
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16996176, j)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		L = K
		N = aj
		O = ak
		P = 2
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = *(*int32)(unsafe.Add(a, _consts[57]))
	Q = bB
	goto m
n:
	R = 0
	bD = m.G1
	if bD == 2 {
		goto R
	}
	S = Q
	T = 32
	y = 18085776
	am = R
	an = R
S:
	bN = m.G1
	if bN == 2 {
		goto T
	}
	ao = R
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	V = am
	W = an
W:
	bZ = m.G1
	aq = 0
	if base.B2i32(bZ == aq)|base.B2i32(ao == aq) != 0 {
		goto X
	}
	ar = y
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = 1
	cc = m.G1
	if cc == at {
		aw = Q
		ax = e
		ay = at
		goto c
	}
	z = as
	goto o
R:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	S = bI
	T = bJ
	y = bK
	am = bM
	an = bL
	goto S
aa:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	as = 0
	goto e
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto U
V:
	bV = m.G0
	U = bV - 16
	m.G0 = U
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	bW = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	V = bY
	W = U
	goto W
X:
	m.StepsLeft = b - 1
	b0 = Fn4474(m, V, S, T, y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto aa
	}
	ar = b0
	goto Y
Z:
	m.G0 = W + 16
	as = ar
	goto e
p:
	A = z + 20
	au = z + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ce&1 == 0 {
		goto ab
	}
	B = A
ac:
	*(*int64)(unsafe.Add(a, uint32(B))) = 1
	*(*int32)(unsafe.Add(a, uint32(B+20))) = 2
	av = B + 28
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	ch = cg&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ci&1 == 0 {
		goto ad
	}
	t = A
ae:
	ct = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cw
	m.StepsLeft = b
	return z
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	B = cf
	goto ac
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	t = cj
	goto ae
}
func Fn8416(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, aF, P, h, z, Q, R, S, e, T, U, V, W, X int32
	var Y, Z, t, aa, ab, aG, ac, aH, A, j, ad, ae, aI, B, u, v int32
	var i, af, ag, ah, f, aJ, k, ai, C, D, aj, ak, al, am, E, F int32
	var l, w, n, G, o, an, H, ao, I, g, c, p, ap, d, q, aq int32
	var ar, r, x, as, at, au int32
	var s, av, aw, aK, ax, aL, y, ay, aM, az, aN, aA, J, aB, aC, aO int64
	var aD, aE, K int64
	_ = aJ
	L = 0
	N = l1 & 3
	if N != 0 {
		goto i
	}
	i = l0
j:
	af = int32(uint32(l1) >> 2)
	if af == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[58]))
	if ag != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[58]))
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	f = Fn9848(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto n
	}
	if i != 0 {
		at = i
		goto d
	}
a:
	au = 0
o:
	m.StepsLeft = b
	return au
i:
	O = 0
	aF = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[59])))
	P = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h <= P {
		goto p
	}
	z = h
q:
	Q = z & 3
	R = l0 + 20
	s = base.I64_extend_i32_s(aF)
	av = base.I64_extend_i32_s(O)
	if 4 <= h {
		goto r
	}
	Z = R
	aB = av
s:
	t = Z
	aa = Q
	aC = aB
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	aD = aO*s + aC
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(aD)
	aE = int64(uint64(aD) >> 32)
	ab = aa - 1
	if ab != 0 {
		t = t + 4
		aa = ab
		aC = aE
		goto t
	}
	K = aE
u:
	if K == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < aG {
		goto w
	}
	ac = 4
	aH = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	A = aH + 1
	m.StepsLeft = b - 1
	j = Fn9848(m, int32(int64(ac<<(uint(A)%32))+int64(int32(20))))
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto x
	}
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(j+ad))) = int32(1) << (uint(A) % 32)
	*(*int32)(unsafe.Add(a, uint32(j+4))) = A
	ae = j + 12
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = aI<<2 + ad
	if B == 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	base.MemoryCopy(m, ae, l0+12, B)
e:
	m.StepsLeft = b - 1
	Fn9849(m, l0)
	a = m.M
	b = m.StepsLeft
	u = j
y:
	*(*uint32)(unsafe.Add(a, uint32(u+h<<2+20))) = uint32(K)
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h + 1
	v = u
f:
	if v == 0 {
		au = O
		goto o
	}
	i = v
	goto j
p:
	z = P
	goto q
r:
	S = z & 2147483644
	e = R
	aw = av
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ax = aK*s + aw
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(ax)
	T = 4
	U = e + T
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
	y = 32
	ay = aL*s + int64(uint64(ax)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(ay)
	V = e + 8
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	az = aM*s + int64(uint64(ay)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(az)
	W = e + 12
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	aA = aN*s + int64(uint64(az)>>(uint(y)%64))
	*(*uint32)(unsafe.Add(a, uint32(W))) = uint32(aA)
	J = int64(uint64(aA) >> (uint(y) % 64))
	X = e + 16
	Y = S - T
	if Y != 0 {
		S = Y
		e = X
		aw = J
		goto z
	}
	if Q == 0 {
		K = J
		goto u
	}
	Z = X
	aB = J
	goto s
v:
	v = l0
	goto f
w:
	u = l0
	goto y
x:
	m.StepsLeft = b - 1
	Fn9849(m, l0)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
k:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn9849(m, at)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	E = i
	l = i
	n = aj
	o = al
	H = ak
	I = af
	am = E
	F = l
	w = n
	G = o
	an = H
	ao = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto A
	}
	g = F
	c = w
	p = ao
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p&1 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ap = Fn8417(m, g, c)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto C
	}
D:
	if ap == 0 {
		goto a
	}
	d = ap
E:
	q = int32(uint32(p) >> 1)
	if q == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq != 0 {
		g = d
		c = aq
		p = q
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		g = d
		c = ar
		p = q
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn8417(m, c, c)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto G
	}
	if d == 0 {
		goto a
	}
	at = d
	goto d
c:
	aj = C
	ak = D
	al = 1
	goto g
l:
	C = ag
	D = L
	goto c
m:
	C = ah
	D = L
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 2
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 2684354560001
	aJ = 18727104
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	if k != 0 {
		goto H
	}
	ai = f
I:
	*(*int32)(unsafe.Add(a, _consts[58])) = ai
	if k == 0 {
		C = f
		D = k
		goto c
	}
	aj = f
	ak = k
	al = 0
	goto g
H:
	ai = k
	goto I
A:
	m.StepsLeft = b - 1
	Fn9849(m, w)
	a = m.M
	b = m.StepsLeft
	l = am
	n = an
	o = 1
	F = l
	w = n
	G = o
	goto h
J:
	E = d
	l = d
	n = r
	o = 0
	H = x
	I = q
	am = E
	F = l
	w = n
	G = o
	an = H
	ao = I
	goto h
B:
	d = g
	goto E
C:
	m.StepsLeft = b - 1
	Fn9849(m, g)
	a = m.M
	b = m.StepsLeft
	goto D
F:
	m.StepsLeft = b
	return d
G:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto K
	}
	as = r
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if x != 0 {
		goto J
	}
	g = d
	c = r
	p = q
	goto b
K:
	as = x
	goto L
}
func Fn8440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, C, D, E, F, f, G, H, I, J, c, r, s, t, K int32
	var L, N, O, P, Q, R, u, S, T, k, v, d, g, U, w, l int32
	var V, x, y, n, h, o, p, W, z, X, Y, i, Z, A, aa, ab int32
	var q, ac, ad, ae, af, ag, ah, j, ai, aj, ak int32
	e = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	c = l0
	r = e
	s = e
	t = e
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	u = e
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	n = c
	h = r
	o = s
	p = t
i:
	W = m.G1
	z = 0
	if base.B2i32(W == z)|base.B2i32(u == z) != 0 {
		goto j
	}
	i = h
k:
	Z = m.G1
	if Z == 0 {
		goto l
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
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = G
	r = H
	s = J
	t = I
	goto e
m:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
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
	u = R
	goto g
h:
	T = m.G0
	k = T - 16
	m.G0 = k
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	d = c + 4
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto n
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if U&8220 != 0 {
		goto o
	}
	x = g
p:
	y = x
q:
	n = 0
	h = y
	o = k + 15
	p = k
	goto i
b:
	switch c {
	case 0:
		d = 18725124
		goto a
	default:
	case 2:
		goto r
	case 6:
		goto s
	}
	if c&1 != 0 {
		goto t
	}
	v = 18726620
u:
	d = v
	goto a
s:
	d = 18725120
	goto a
r:
	d = 18725116
	goto a
t:
	v = 18725052
	goto u
n:
	y = 0
	goto q
o:
	w = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w+20)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if V&8220 != 0 {
		w = l
		goto v
	}
	x = l
	goto p
j:
	m.StepsLeft = b - 1
	X = Fn8430(m, h, o, 4644)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		goto m
	}
	i = X
	goto k
l:
	if i == 2 {
		q = n
		goto c
	}
	A = i + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aa&32 == 0 {
		q = A
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	q = ab
c:
	m.G0 = p + 16
	m.StepsLeft = b
	return q
}
func Fn8471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, N, O, P, Q, h, R, S, T, U, c, d, g, t, V int32
	var W, X, Y, Z, aa, ab, j, ac, ad, u, v, f, w, k, e, ae int32
	var x, af, ag, y, ah, l, ai, aj, ak, n, al, z, A, B, C, am int32
	var o, an, p, D, E, ao, F, q, G, ap, aq, ar, as, at, H, au int32
	var r, av, I, aw, ax, J, K, ay, az, aA, aB, aC, aD, i, aE, aF int32
	var aG int32
	s = 0
	L = m.G1
	if L == 2 {
		goto h
	}
	c = l0
	d = l1
	g = l2
	t = s
i:
	V = m.G1
	if V == 2 {
		goto j
	}
	j = s
k:
	ac = m.G1
	if ac == 0 {
		goto l
	}
	k = d
	e = t
m:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(j == x) != 0 {
		goto n
	}
	y = c
o:
	ah = m.G1
	if ah != 0 {
		goto p
	}
	l = base.B2i32(e == 0)
q:
	ai = m.G1
	if ai == 0 {
		goto r
	}
s:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
b:
	ax = m.G1
	if ax == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = R
	d = S
	g = T
	t = U
	goto i
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = K
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
j:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto k
l:
	if d == 0 {
		goto v
	}
	if d&3 != 0 {
		goto w
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ad&1 != 0 {
		goto x
	}
	u = 18
	if c == 0 {
		f = u
		goto a
	}
	if base.B2i32(c&14 == 2)&base.B2i32(174 < uint32(c)) != 0 {
		f = u
		goto a
	}
	if base.B2i32(c&14 == 12)&base.B2i32(174 < uint32(c)) != 0 {
		goto y
	}
	v = d
z:
	f = v
a:
	if g != 0 {
		goto A
	}
	w = 0
B:
	k = w
	e = f
	goto m
v:
	f = d
	goto a
w:
	f = d
	goto a
x:
	f = d
	goto a
y:
	v = 18
	goto z
A:
	w = g + 12
	goto B
n:
	m.StepsLeft = b - 1
	af = Fn7467(m, k, c, e)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		J = c
		K = 0
		goto c
	}
	y = af
	goto o
p:
	l = y
	goto q
r:
	if l != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aj&1 != 0 {
		goto d
	}
	ak = m.G0
	n = ak - 16
	m.G0 = n
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	if z != 0 {
		o = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if C == B {
		o = B
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(C+12)))
	o = am
e:
	an = *(*int32)(unsafe.Add(a, uint32(al+44)))
	m.G0 = n + 16
	if base.B2i32(an == o) == 0 {
		goto d
	}
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	E = D + 584
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if ao == p {
		r = p
		goto f
	}
	F = 0
	q = F
	G = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if ap == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D+580)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+q)))
	as = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	at = *(*int32)(unsafe.Add(a, uint32(as+36)))
	if ar == at {
		goto g
	}
	H = G + 1
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(H) < uint32(au) {
		q = q + 12
		G = H
		goto C
	}
	r = p
f:
	if r != 0 {
		goto b
	}
d:
	goto s
D:
	r = 1
	goto f
g:
	goto D
t:
	m.StepsLeft = b - 1
	Fn4467(m, g, e)
	a = m.M
	b = m.StepsLeft
	I = 1
	aw = m.G1
	if aw == I {
		J = l
		K = I
		goto c
	}
	goto b
u:
	m.StepsLeft = b
	return 0
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, D, E, F, G, H, f, I, J, K, L, b, e, g, q, N int32
	var O, P, Q, R, S, T, j, U, V, r, d, s, W, X, Y, Z int32
	var k, l, t, u, aa, ab, ac, ad, n, v, w, ae, af, x, ag, y int32
	var z, ah, ai, aj, o, ak, p, al, am, A, B, an, ao, ap, aq, ar int32
	var as, h, at, au, av int32
	var C, aw int64
	i = 0
	D = m.G1
	if D == 2 {
		goto e
	}
	b = l0
	e = l1
	g = l2
	q = i
f:
	N = m.G1
	if N == 2 {
		goto g
	}
	j = i
h:
	U = m.G1
	if U == 0 {
		goto i
	}
	d = q
	s = i
j:
	W = m.G1
	if W == 0 {
		goto k
	}
l:
	ag = m.G1
	y = 0
	if base.B2i32(ag == y)|base.B2i32(j == y) != 0 {
		goto m
	}
n:
	ai = m.G1
	if ai == 0 {
		goto b
	}
c:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	o = e
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
b:
	am = m.G1
	if am == 0 {
		goto r
	}
s:
	m.StepsLeft = c
	return
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = I
	e = J
	g = K
	q = L
	goto f
d:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
	m.StepsLeft = c
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	j = T
	goto h
i:
	V = m.G0
	r = V - 16
	m.G0 = r
	d = r
	s = base.B2i32(b == 0)
	goto j
k:
	if s != 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X&30 != 2 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b+80)))
	if C == 0 {
		goto t
	}
	ad = m.G0
	n = ad - 16
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	if v != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	ae = *(*int32)(unsafe.Add(a, uint32(w+28)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	x = af
v:
	aw = *(*int64)(unsafe.Add(a, uint32(x+8)))
	m.G0 = n + 16
	if base.B2i32(C == aw) == 0 {
		goto c
	}
a:
	goto l
t:
	Y = *(*int32)(unsafe.Add(a, _consts[32]))
	if Y != 0 {
		goto a
	}
	Z = m.G0
	k = 16
	l = Z - k
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(u+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(u+k)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+32)))
	m.G0 = l + k
	if ac == aa {
		goto a
	}
	goto c
u:
	x = v
	goto v
m:
	z = 1
	m.StepsLeft = c - 1
	Fn8493(m, b, e, g, z)
	a = m.M
	c = m.StepsLeft
	ah = m.G1
	if ah == z {
		A = e
		B = 0
		goto d
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	o = d + 4
	goto p
q:
	p = 1
	m.StepsLeft = c - 1
	Fn8493(m, b, 4672, o, p)
	a = m.M
	c = m.StepsLeft
	al = m.G1
	if al == p {
		A = o
		B = p
		goto d
	}
	goto b
r:
	m.G0 = d + 16
	goto s
}
func Fn8668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, r, k, c, W int32
	var X, a4, a5, a6, a7, a8, a9, ba, s, bb, bc, Y, Z, t, e, l int32
	var bd, u, aa, be, bf, v, w, n, ab, ac, ad, ae, af, x, ag, ah int32
	var ai, y, aj, z, ak, al, bg, A, bh, am, bi, an, bj, ao, bk, bl int32
	var d, bm, B, ap, bn, bo, g, C, o, aq, ar, D, as, at, E, F int32
	var G, au, av, aw, H, I, J, ax, ay, az, aA, bp, aB, bq, aC, br int32
	var K, L, bs, aD, bt, bu, p, N, bv, aE, bw, bx, h, O, q, aF int32
	var aG, P, aH, aI, Q, R, S, aJ, aK, aL, T, U, V, aM, aN, aO int32
	var by, aP, bz, aQ, bA, bB, aR, aS, aT, bC, bD, bE, bF, bG, bH, i int32
	var bI, bJ, bK int32
	j = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	r = l0
	k = l1
	c = l2
	W = j
	X = j
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	s = j
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	t = j
	e = W
	l = X
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	am = t
m:
	bi = m.G1
	if am != 0 {
		goto n
	}
	an = 1
o:
	if an != 0 {
		goto p
	}
	p = c
	N = e
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
a:
	bB = m.G1
	if bB == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = aZ
	k = a0
	c = a1
	W = a2
	X = a3
	goto g
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aT
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	s = ba
	goto i
j:
	bc = m.G0
	Y = bc - 16
	m.G0 = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k+24)))
	t = base.B2i32(Z == 0)
	e = Z
	l = Y
	goto k
l:
	if t != 0 {
		goto a
	}
	u = 0
	aa = e + 20
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if be&1 == u {
		goto u
	}
	v = aa
v:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w <= 0 {
		A = u
		goto c
	}
	if 174 < uint32(c) {
		goto w
	}
	n = c
x:
	ab = *(*int32)(unsafe.Add(a, uint32(v+12)))
	ac = 2
	ad = ab + w<<(uint(ac)%32)
	ae = 1
	af = w - ae
	x = n & af
	ag = *(*int32)(unsafe.Add(a, uint32(ad+x<<(uint(ac)%32))))
	if n != int32(uint32(ag)>>(uint(ae)%32)) {
		goto y
	}
	al = x
z:
	bg = *(*int32)(unsafe.Add(a, uint32(ab+al<<2)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bg
	A = 1
c:
	if A == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	am = bh
	goto m
u:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = bf
	goto v
w:
	n = int32(uint32(c) >> 4)
	goto x
y:
	ah = x
	ai = ag
	y = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai&1 == 0 {
		A = u
		goto c
	}
	aj = 1
	z = (ah + y) & af
	ak = *(*int32)(unsafe.Add(a, uint32(ad+z<<2)))
	if n != int32(uint32(ak)>>(uint(aj)%32)) {
		ah = z
		ai = ak
		y = y + aj
		goto A
	}
	al = z
	goto z
n:
	an = bi
	goto o
p:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(s == ao) != 0 {
		goto B
	}
	d = e
C:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	L = c
E:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 1) != 0 {
		goto F
	}
G:
	bu = m.G1
	if bu == 0 {
		goto a
	}
	p = L
	N = d
	goto q
B:
	m.StepsLeft = b - 1
	bk = Fn7998(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aR = c
		aS = e
		aT = 0
		goto b
	}
	d = bk
	goto C
D:
	B = 0
	ap = d + 20
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if bn&1 == B {
		goto H
	}
	g = ap
I:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C <= 0 {
		K = B
		goto d
	}
	if 174 < uint32(c) {
		goto J
	}
	o = c
K:
	aq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ar = 2
	D = aq + C<<(uint(ar)%32)
	as = 1
	at = C - as
	E = o & at
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<(uint(ar)%32))))
	if o != int32(uint32(F)>>(uint(as)%32)) {
		goto L
	}
	J = E
	ax = F
M:
	ay = D + J<<2
	az = 1
	if ax&az == 0 {
		goto N
	}
O:
	aB = g + 4
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq - aC
	*(*int32)(unsafe.Add(a, uint32(aq+J<<2))) = 0
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = br & aC
	K = az
d:
	*(*int32)(unsafe.Add(a, uint32(k+24))) = d
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	L = K
	goto E
H:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	g = bo
	goto I
J:
	o = int32(uint32(c) >> 4)
	goto K
L:
	G = 1
	au = E
	av = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av&1 == 0 {
		K = B
		goto d
	}
	aw = 1
	H = (G + au) & at
	I = *(*int32)(unsafe.Add(a, uint32(D+H<<2)))
	if o != int32(uint32(I)>>(uint(aw)%32)) {
		G = G + aw
		au = H
		av = I
		goto P
	}
	J = H
	ax = I
	goto M
N:
	aA = g + 8
	bp = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bp - 1
	goto O
F:
	m.StepsLeft = b - 1
	Fn4467(m, r, d)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		aR = L
		aS = d
		aT = aD
		goto b
	}
	goto G
r:
	aE = N + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bw&1 == 0 {
		goto Q
	}
	h = aE
R:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O <= 0 {
		goto e
	}
	if 174 < uint32(p) {
		goto S
	}
	q = p
T:
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aG = 2
	P = aF + O<<(uint(aG)%32)
	aH = 1
	aI = O - aH
	Q = q & aI
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<(uint(aG)%32))))
	if q != int32(uint32(R)>>(uint(aH)%32)) {
		goto U
	}
	V = Q
	aM = R
V:
	aN = P + V<<2
	if aM&1 == 0 {
		goto W
	}
X:
	aP = h + 4
	bz = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bz - aQ
	*(*int32)(unsafe.Add(a, uint32(aF+V<<2))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & aQ
e:
	goto a
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = bx
	goto R
S:
	q = int32(uint32(p) >> 4)
	goto T
U:
	S = 1
	aJ = Q
	aK = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK&1 == 0 {
		goto e
	}
	aL = 1
	T = (S + aJ) & aI
	U = *(*int32)(unsafe.Add(a, uint32(P+T<<2)))
	if q != int32(uint32(U)>>(uint(aL)%32)) {
		S = S + aL
		aJ = T
		aK = U
		goto Y
	}
	V = T
	aM = U
	goto V
W:
	aO = h + 8
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = by - 1
	goto X
s:
	m.G0 = l + 16
	goto t
}
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, H, h, I, J, K, L, i, j, k, r, N int32
	var d, O, P, Q, R, S, T, U, n, V, s, t, W, X, c, Y int32
	var o, Z, u, aa, p, e, ab, ac, ad, v, ae, f, af, w, ag, x int32
	var ah, y, g, ai, z, A, B, C, aj, ak, al, am, an, ao, l, ap int32
	var aq, ar int32
	q = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	i = l0
	j = l1
	k = l2
	r = q
e:
	N = m.G1
	if N != 0 {
		goto f
	}
	d = 0
g:
	O = m.G1
	if O == 2 {
		goto h
	}
	n = q
i:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(n == s) != 0 {
		goto j
	}
	c = j
k:
	Y = m.G1
	if Y != 0 {
		goto l
	}
	o = base.B2i32(c == 0)
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	p = o
	e = d
o:
	ab = m.G1
	if ab == 0 {
		goto p
	}
q:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	f = e
s:
	af = m.G1
	if af == 0 {
		goto t
	}
	x = f
u:
	ah = m.G1
	if ah != 0 {
		goto v
	}
	y = c
w:
	g = y
a:
	ai = m.G1
	if ai == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	i = I
	j = L
	k = J
	r = K
	goto e
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return 0
f:
	d = r
	goto g
h:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	n = U
	goto i
j:
	t = 0
	m.StepsLeft = b - 1
	W = Fn8669(m, i, j, k, t)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		z = i
		A = j
		B = d
		C = t
		goto b
	}
	c = W
	goto k
l:
	o = i
	goto m
n:
	if o != 0 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if u == 0 {
		g = d
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	p = aa&15 - 7
	e = 0
	goto o
p:
	switch p {
	case 0:
		g = e
		goto a
	default:
		x = e
		goto u
	case 4:
	}
	goto q
r:
	m.StepsLeft = b - 1
	ad = Fn8716(m, 2, c, k)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		z = p
		A = c
		B = e
		C = v
		goto b
	}
	f = ad
	goto s
t:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag&15 != 7 {
		g = f
		goto a
	}
c:
	m.StepsLeft = b
	return 0
v:
	y = x
	goto w
x:
	m.StepsLeft = b
	return g
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, k int32
	var f, l, v, S, T, U, V, W, X, Y, n, Z, aa, c, o, i int32
	var p, g, ab, w, q, ac, x, y, ad, ae, r, af, z, s, t, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	u = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	k = l3
	f = l4
	l = l5
	v = u
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = u
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	p = k
	g = v
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	q = 0
	ac = m.G1
	if base.B2i32(ac == q)|base.B2i32(n == q) != 0 {
		goto j
	}
	x = q
k:
	if x != 0 {
		goto l
	}
	r = p
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	s = i
	t = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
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
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	k = O
	f = P
	l = Q
	v = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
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
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	i = base.B2i32(f == o)
	p = o
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn6413(m, f, l, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = p
		F = y
		goto a
	}
	r = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn8784(m, 4743, s, r, t)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = s
		D = t
		E = r
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn8783(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, G, H, I, J, K, c, L, N, O, P, Q, R, S, T, e int32
	var r, s, t, u, v, w, x, U, V, W, X, Y, Z, aa, y, ab int32
	var ac, z, h, A, ad, B, ae, C, af, ag, ah, i, ai, aj, D, g int32
	var j, k, l, n, o, p, q, ak, E, al, am, F, an, ao, ap, aq int32
	var ar, as, at, d, au, av, aw int32
	b = 0
	G = m.G1
	if G == 2 {
		goto a
	}
	e = l0
	r = b
	s = b
	t = b
	u = b
	v = b
	w = b
	x = b
b:
	U = m.G1
	if U == 2 {
		goto c
	}
	y = b
d:
	ab = m.G1
	if ab == 0 {
		goto e
	}
	g = e
	j = r
	k = s
	l = t
	n = u
	o = v
	p = w
	q = x
f:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(y == E) != 0 {
		goto g
	}
	F = g
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 32
	K = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = L
	r = T
	s = O
	t = N
	u = P
	v = Q
	w = R
	x = S
	goto b
j:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 32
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
	y = aa
	goto d
e:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	A = 12
	ad = *(*int32)(unsafe.Add(a, uint32(e+A)))
	B = 8
	ae = *(*int32)(unsafe.Add(a, uint32(e+B)))
	C = 4
	af = *(*int32)(unsafe.Add(a, uint32(e+C)))
	ag = *(*int32)(unsafe.Add(a, uint32(e+z)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	ai = *(*int32)(unsafe.Add(a, uint32(i+B)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+A)))
	if ag != 0 {
		goto k
	}
	D = 1
l:
	g = ah
	j = i
	k = D
	l = h
	n = aj
	o = ad
	p = ae
	q = af
	goto f
k:
	D = C
	goto l
g:
	m.StepsLeft = f - 1
	al = Fn8768(m, j, g, q, p, o, k, n)
	a = m.M
	f = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto j
	}
	F = al
	goto h
i:
	m.G0 = l + 16
	m.StepsLeft = f
	return F
}
func Fn8785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, G, H, I, J, K, d, L, N, O, P, Q, R, j, h, f int32
	var k, l, u, S, T, U, V, W, X, Y, n, Z, aa, c, v, i int32
	var o, g, ab, w, p, ac, x, y, ad, ae, q, af, z, r, s, ag int32
	var ah, A, ai, B, aj, C, D, E, F, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	t = 0
	G = m.G1
	if G == 2 {
		goto b
	}
	j = l0
	h = l1
	f = l4
	k = l5
	l = l6
	u = t
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	n = t
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	i = j
	o = l
	g = u
g:
	ab = m.G1
	if i != 0 {
		goto h
	}
	w = 1
i:
	p = 0
	ac = m.G1
	if base.B2i32(ac == p)|base.B2i32(n == p) != 0 {
		goto j
	}
	x = p
k:
	if x != 0 {
		goto l
	}
	q = o
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	r = i
	s = h
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	B = f
q:
	aj = m.G1
	if aj == 0 {
		goto r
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
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = L
	h = N
	f = O
	k = P
	l = Q
	u = R
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 24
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
	n = Y
	goto e
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	v = 0
	i = base.B2i32(f == v)
	o = v
	g = c
	goto g
h:
	w = ab
	goto i
j:
	x = w
	goto k
l:
	y = 0
	m.StepsLeft = b - 1
	ad = Fn6413(m, f, k, y, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		C = i
		D = h
		E = o
		F = y
		goto a
	}
	q = ad
	goto m
n:
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	r = g + 8
	s = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn8784(m, 4743, r, q, s)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		C = r
		D = s
		E = q
		F = A
		goto a
	}
	B = ah
	goto q
r:
	m.G0 = g + 32
	m.StepsLeft = b
	return B
}
func Fn8869(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, O, P, Q, R, n, S, T, U, c, y, z, V, W, X int32
	var Y, Z, aa, ab, o, ac, ad, A, ae, e, d, af, B, h, ag, p int32
	var ah, C, q, r, D, ai, f, aj, ak, i, al, E, am, an, ao, s int32
	var ap, F, t, u, G, aq, g, ar, as, j, at, k, au, H, av, aw int32
	var v, w, ax, ay, I, az, aA, J, K, L, aB, aC, aD, aE, aF, aG int32
	var x, aH, aI, aJ int32
	l = 0
	N = m.G1
	if N == 2 {
		goto g
	}
	c = l0
	y = l
	z = l
h:
	V = m.G1
	if V == 2 {
		goto i
	}
	o = l
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	e = y
	d = z
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = c
n:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(o == H) != 0 {
		goto o
	}
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	v = k
	w = e
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	m.StepsLeft = b
	return
g:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 12
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = S
	y = U
	z = T
	goto h
e:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	m.StepsLeft = b
	return
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	o = ab
	goto j
k:
	ad = m.G0
	A = ad - 32
	m.G0 = A
	ae = *(*int32)(unsafe.Add(a, uint32(c+204)))
	e = ae
	d = A
	goto l
m:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		k = d + 16
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+208)))
	if B != 0 {
		v = c
		w = B
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+256)))
	ag = m.G0
	p = ag - 16
	m.G0 = p
	if h == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[39]))
	if ah != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9849(m, h)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = p + 16
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if E != 0 {
		goto y
	}
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	if an&4 != 0 {
		goto f
	}
	ao = m.G0
	s = ao - 16
	m.G0 = s
	if c == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	if ap != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = s + 16
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return
x:
	C = *(*int32)(unsafe.Add(a, _consts[32]))
	if C == 0 {
		goto B
	}
	f = C
C:
	if f == 0 {
		i = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	if aj != 0 {
		i = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+328)))
	m.StepsLeft = b - 1
	Fn4538(m, ak, h)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	al = Fn4448(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, al, h)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	r = 0
	if q == r {
		i = r
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if D == 0 {
		i = r
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+12)))
	f = ai
	goto C
y:
	am = *(*int32)(unsafe.Add(a, uint32(E+36)))
	if am == c {
		goto f
	}
	goto z
A:
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	if F == 0 {
		goto D
	}
	g = F
E:
	if g == 0 {
		j = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[40]))
	if ar != 0 {
		j = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn4538(m, as, c)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	at = Fn4448(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, at, c)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	u = 0
	if t == u {
		j = u
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if G == 0 {
		j = u
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G+12)))
	g = aq
	goto E
o:
	m.StepsLeft = b - 1
	Fn4013(m, 16964198, k)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		J = k
		K = e
		L = 0
		goto e
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	goto t
u:
	m.StepsLeft = b - 1
	Fn4013(m, 16964246, d)
	a = m.M
	b = m.StepsLeft
	I = 1
	az = m.G1
	if az == I {
		J = v
		K = w
		L = I
		goto e
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if !(uint32(U<<(uint(q)%32)+b+48) < uint32(g)) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	s = 12
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	X = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = X
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = 2
	G = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b+h))) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*int32)(unsafe.Add(a, uint32(d-s))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = R
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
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
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8597(m, i, E)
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
func Fn8984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, A, B, C, D, E, b, F, G, H, I, J, K, L, N, O int32
	var P, g, h, d, i, r, s, t, u, v, w, Q, R, S, T, U int32
	var V, W, x, X, Y, Z, aa, ab, ac, ad, ae, j, k, l, n, o int32
	var p, q, af, y, ag, ah, z, ai, aj, ak, al, am, an, ao, c, ap int32
	var aq, ar int32
	e = 0
	A = m.G1
	if A == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	r = e
	s = e
	t = e
	u = e
	v = e
	w = e
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	x = e
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	j = d
	k = r
	l = s
	n = t
	o = u
	p = v
	q = w
f:
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(x == y) != 0 {
		goto g
	}
	z = g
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
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 40
	E = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = F
	h = G
	d = H
	i = I
	r = P
	s = J
	t = K
	u = L
	v = N
	w = O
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
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 40
	m.StepsLeft = f
	return 0
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	x = W
	goto d
e:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+24)))
	j = ae
	k = ad
	l = Y
	n = Z
	o = aa
	p = ab
	q = ac
	goto f
g:
	m.StepsLeft = f - 1
	ag = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, q, k, j)
	a = m.M
	f = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto j
	}
	z = ag
	goto h
i:
	m.StepsLeft = f
	return z
}
func Fn9030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, B, C, D, E, F, b, G, H, I, J, K, L, N, O, P int32
	var Q, g, r, c, h, s, t, u, v, w, x, R, S, T, U, V int32
	var W, X, y, Y, Z, aa, ab, ac, ad, ae, af, ag, i, j, k, l int32
	var n, o, p, q, ah, z, ai, aj, A, ak, al, am, an, ao, ap, aq int32
	var d, ar, as, at int32
	e = 0
	B = m.G1
	if B == 2 {
		goto a
	}
	g = l0
	r = l1
	c = l2
	h = l3
	s = e
	t = e
	u = e
	v = e
	w = e
	x = e
b:
	R = m.G1
	if R == 2 {
		goto c
	}
	y = e
d:
	Y = m.G1
	if Y == 0 {
		goto e
	}
	i = r
	j = c
	k = s
	l = t
	n = u
	o = v
	p = w
	q = x
f:
	ah = m.G1
	z = 0
	if base.B2i32(ah == z)|base.B2i32(y == z) != 0 {
		goto g
	}
	A = g
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 40
	F = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = G
	r = H
	c = I
	h = J
	s = Q
	t = K
	u = L
	v = N
	w = O
	x = P
	goto b
j:
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 4
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 40
	m.StepsLeft = f
	return 0
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	y = X
	goto d
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+20)))
	af = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ag = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = Z
	j = ag
	k = af
	l = aa
	n = ab
	o = ac
	p = ad
	q = ae
	goto f
g:
	m.StepsLeft = f - 1
	ai = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, k, j)
	a = m.M
	f = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto j
	}
	A = ai
	goto h
i:
	m.StepsLeft = f
	return A
}
func Fn9125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, r, L, N, O, P, Q, R, S, s int32
	var T, U, i, t, c, V, d, u, W, v, w, x, j, X, k, l int32
	var Y, Z, n, aa, y, f, ab, o, ac, e, ad, ae, af, ag, z, g int32
	var ah, ai, A, h, aj, p, ak, q, al, B, C, am, an, ao, ap, aq int32
	var ar, as, D, at, au, av, aw, ax int32
	E = m.G1
	if E == 2 {
		goto f
	}
	r = l0
g:
	L = m.G1
	if L == 2 {
		goto h
	}
	s = 0
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	q = r
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(s == B) != 0 {
		goto l
	}
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = K
	goto g
o:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + D
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + D
	m.StepsLeft = b
	return 0
h:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto i
j:
	U = m.G0
	i = U - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if c == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[30]))
		q = ak
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if V == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if h == 0 {
		p = 2
		goto c
	}
	if h&1 != 0 {
		p = h<<8 | 14
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn7945(m, h)
	a = m.M
	b = m.StepsLeft
	p = aj
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return p
p:
	d = c + 24
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 0 {
		g = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = 16
	w = c + v
	x = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(W+v)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		goto r
	}
	y = j
s:
	f = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(ab)>>12)&31 - 2 {
	case 0:
		goto t
	default:
	case 4:
		e = f
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		g = z
		goto d
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
e:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	goto q
d:
	if g&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah&31 != 28 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = ai
	goto u
b:
	if w != 0 {
		goto v
	}
w:
	if x != 0 {
		goto x
	}
y:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	goto a
r:
	k = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if l != 0 {
		goto A
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	n = Z & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa&2 == 0 {
		k = n
		goto z
	}
	y = n
	goto s
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y&126976 == 24576 {
		e = l
		goto b
	}
	goto B
t:
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac&126976 != 24576 {
		goto a
	}
	e = o
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	goto y
l:
	C = 0
	m.StepsLeft = b - 1
	Fn3993(m, q, 16888673, C)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto o
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, J, K, r, L, N, O, P, Q, R, S, s int32
	var T, U, i, t, c, V, d, u, W, v, w, x, j, X, k, l int32
	var Y, Z, n, aa, y, f, ab, o, ac, e, ad, ae, af, ag, z, g int32
	var ah, ai, A, h, aj, p, ak, q, al, B, C, am, an, ao, ap, aq int32
	var ar, as, D, at, au, av, aw, ax int32
	E = m.G1
	if E == 2 {
		goto f
	}
	r = l0
g:
	L = m.G1
	if L == 2 {
		goto h
	}
	s = 0
i:
	T = m.G1
	if T == 0 {
		goto j
	}
	q = r
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(s == B) != 0 {
		goto l
	}
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = K
	goto g
o:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + D
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = q
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + D
	m.StepsLeft = b
	return 0
h:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	s = S
	goto i
j:
	U = m.G0
	i = U - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if c == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[30]))
		q = ak
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if V == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if h == 0 {
		p = 2
		goto c
	}
	if h&1 != 0 {
		p = h<<8 | 14
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn7945(m, h)
	a = m.M
	b = m.StepsLeft
	p = aj
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return p
p:
	d = c + 24
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 0 {
		g = u
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = 16
	w = c + v
	x = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(W+v)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X&2 == 0 {
		goto r
	}
	y = j
s:
	f = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(ab)>>12)&31 - 2 {
	case 0:
		goto t
	default:
	case 4:
		e = f
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		g = z
		goto d
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
e:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	goto q
d:
	if g&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah&31 != 28 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	A = ai
	goto u
b:
	if w != 0 {
		goto v
	}
w:
	if x != 0 {
		goto x
	}
y:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	goto a
r:
	k = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if l != 0 {
		goto A
	}
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	n = Z & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa&2 == 0 {
		k = n
		goto z
	}
	y = n
	goto s
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y&126976 == 24576 {
		e = l
		goto b
	}
	goto B
t:
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac&126976 != 24576 {
		goto a
	}
	e = o
	goto b
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto w
x:
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	goto y
l:
	C = 0
	m.StepsLeft = b - 1
	Fn3993(m, q, 16888673, C)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		goto o
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9180(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, S, T, U, V, W, h, X, Y, Z, aa, c, b, f, z, ab int32
	var ac, ad, ae, af, ag, ah, o, ai, i, aj, e, ak, al, am, j, k int32
	var an, A, ao, ap, g, aq, B, p, ar, C, D, E, q, r, s, t int32
	var as, u, v, w, x, at, F, au, av, aw, ax, ay, az, aA, G, aB int32
	var aC, aD, aE, aF, aG, aH, H, aI, aJ, y, aK, I, J, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, K, aT, aU, aV, aW, aX, L, aY, aZ, N, O int32
	var P, Q, R, a0, a1, a2, a3, a4, a5, l, a6, a7, a8 int32
	_ = aL
	n = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	b = l1
	f = n
	z = n
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	o = n
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	i = base.B2i32(uint32(b) < 8193)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	j = f
	k = i
k:
	an = m.G1
	A = 0
	if base.B2i32(an == A)|base.B2i32(o == A) != 0 {
		goto l
	}
	g = j
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	D = c
	E = b
o:
	q = D
	r = E
	s = g
	t = k
a:
	as = m.G1
	if as == 0 {
		goto p
	}
	u = q
	v = r
	w = s
	x = t
b:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	m.StepsLeft = d
	return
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
	c = X
	b = aa
	f = Y
	z = Z
	goto e
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = d
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	o = ah
	goto g
h:
	i = z
	goto i
j:
	if i != 0 {
		q = c
		r = b
		s = f
		t = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == -1 {
		u = c
		v = b
		w = f
		x = e
		goto b
	}
	if 4294967284 <= uint32(b) {
		u = c
		v = b
		w = f
		x = e
		goto b
	}
	j = b + 12
	k = e
	goto k
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(b) <= uint32(ak-al) {
		q = c
		r = b
		s = f
		t = e
		goto a
	}
	goto u
l:
	m.StepsLeft = d - 1
	ao = Fn4592(m, j)
	a = m.M
	d = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		N = c
		O = b
		P = j
		Q = k
		R = 0
		goto c
	}
	g = ao
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	B = 8
	*(*int32)(unsafe.Add(a, uint32(g+B))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+4))) = b
	p = c + B
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ar + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	D = C
	E = p
	goto o
p:
	m.StepsLeft = d
	return
q:
	F = 0
	au = m.G1
	if au == 2 {
		goto v
	}
	G = F
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	H = F
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	y = G
A:
	aK = m.G1
	I = 0
	if base.B2i32(aK == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
E:
	L = 1
	aY = m.G1
	if aY == L {
		N = u
		O = v
		P = w
		Q = x
		R = L
		goto c
	}
	goto r
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	G = aA
	goto w
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + K
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = y
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + K
	goto E
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = aH
	goto y
z:
	aJ = *(*int32)(unsafe.Add(a, _consts[42]))
	y = aJ
	goto A
B:
	J = 1
	m.StepsLeft = d - 1
	aL = Fn9814(m, 17003065, 33, J, y)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == J {
		goto F
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah, ai int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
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
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, g, 24, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn9270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 51
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn9271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 63
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, p, y, z, A, B, C, e, D, E, F, G, H, I, g, j int32
	var k, l, q, n, J, K, L, N, O, P, Q, r, R, s, b, t int32
	var S, T, o, u, v, h, U, w, V, W, x, c, X, Y, Z, aa int32
	var ab, ac, ad, ae, f, af, ag, ah int32
	var ai int64
	i = 0
	p = 2
	y = m.G1
	if y == p {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	q = i
	n = p
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	r = i
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	b = q
	t = i
g:
	S = m.G1
	if S == 0 {
		goto h
	}
i:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(r == w) != 0 {
		goto j
	}
	x = b
k:
	c = x
l:
	X = m.G1
	if X == 0 {
		goto m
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
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = D
	j = I
	k = F
	l = G
	q = H
	n = E
	goto c
n:
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 4
	ae = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 24
	m.StepsLeft = d
	return 0
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 4
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	r = Q
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	b = s
	t = base.B2i32(s == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	u = T - o
	v = b + o
	h = (-12 - v) & 3
	if uint32(u) < uint32(h) {
		goto a
	}
	if !(uint32(u-h) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 20
		c = h + (v + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	V = Fn9182(m, g, 20, 4)
	a = m.M
	d = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto n
	}
	x = V
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	Y = 69
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
	ai = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn9276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 70
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn9278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah, ai int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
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
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, g, 24, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 91
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn9287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, x, y, z, A, B, e, C, D, E, F, G, H, h, j, k int32
	var l, p, n, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, i, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	g = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	h = l0
	j = l1
	k = l2
	l = l3
	p = g
	n = g
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = g
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = g
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = C
	j = H
	k = E
	l = F
	p = G
	n = D
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	b = r
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	i = (-12 - u) & 3
	if uint32(t) < uint32(i) {
		goto a
	}
	if !(uint32(t-i) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = i + o + 20
		c = i + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, h, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	X = 128
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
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
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 20
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, g, 20, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 135
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = d
	return c
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, x, y, z, A, B, e, C, D, E, F, G, H, g, j, k int32
	var l, n, p, I, J, K, L, N, O, P, q, Q, r, b, s, R int32
	var S, o, t, u, h, T, v, U, V, w, c, W, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	var ah, ai int64
	i = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	g = l0
	j = l1
	k = l2
	l = l3
	n = l4
	p = i
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = i
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	b = p
	s = i
g:
	R = m.G1
	if R == 0 {
		goto h
	}
i:
	T = m.G1
	v = 0
	if base.B2i32(T == v)|base.B2i32(q == v) != 0 {
		goto j
	}
	w = b
k:
	c = w
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 24
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	j = H
	k = D
	l = E
	n = F
	p = G
	goto c
n:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = d
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = P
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
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = S - o
	u = b + o
	h = (-12 - u) & 3
	if uint32(t) < uint32(h) {
		goto a
	}
	if !(uint32(t-h) < 24) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = h + o + 24
		c = h + (u + 12)
		goto l
	}
a:
	goto i
j:
	m.StepsLeft = d - 1
	U = Fn9182(m, g, 24, 4)
	a = m.M
	d = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	w = U
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(k)
	X = 141
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	ah = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = d
	return c
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, C, D, E, F, G, c, H, I, J, K, L, N, O, P, f int32
	var g, h, k, u, v, w, x, Q, R, S, T, U, V, W, y, X int32
	var l, z, Y, Z, aa, ab, ac, i, j, n, o, p, q, ad, A, ae int32
	var af, r, ag, s, t, ah, B, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	e = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	k = l3
	u = e
	v = e
	w = e
	x = e
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	y = e
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	i = g
	j = h
	n = u
	o = v
	p = w
	q = x
f:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(y == A) != 0 {
		goto g
	}
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 32
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = H
	g = I
	h = J
	k = K
	u = P
	v = L
	w = N
	x = O
	goto b
k:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = b
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = W
	goto d
e:
	l = 4
	z = f + l
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+l)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+l)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ac
	j = ab
	n = aa
	o = z
	p = Y
	q = Z
	goto f
g:
	m.StepsLeft = b - 1
	Fn9346(m, p, q, i, n, j, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto k
	}
	goto h
i:
	r = i + j
	if r != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	s = r
	t = ag + r<<2 - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah != 0 {
		goto o
	}
	B = s - 1
	if B != 0 {
		s = B
		t = t - 4
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	m.StepsLeft = b
	return
}
func Fn9347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, C, D, E, F, G, c, H, I, J, K, L, N, O, P, f int32
	var g, h, k, u, v, w, x, Q, R, S, T, U, V, W, y, X int32
	var l, z, Y, Z, aa, ab, ac, i, j, n, o, p, q, ad, A, ae int32
	var af, r, ag, s, t, ah, B, ai, aj, ak, al, am, an, d, ao, ap int32
	var aq int32
	e = 0
	C = m.G1
	if C == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	k = l3
	u = e
	v = e
	w = e
	x = e
b:
	Q = m.G1
	if Q == 2 {
		goto c
	}
	y = e
d:
	X = m.G1
	if X == 0 {
		goto e
	}
	i = g
	j = h
	n = u
	o = v
	p = w
	q = x
f:
	ad = m.G1
	A = 0
	if base.B2i32(ad == A)|base.B2i32(y == A) != 0 {
		goto g
	}
h:
	af = m.G1
	if af == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 32
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = H
	g = I
	h = J
	k = K
	u = P
	v = L
	w = N
	x = O
	goto b
k:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = b
	return
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = W
	goto d
e:
	l = 4
	z = f + l
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+l)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+l)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	i = ac
	j = ab
	n = aa
	o = z
	p = Y
	q = Z
	goto f
g:
	m.StepsLeft = b - 1
	Fn9348(m, p, q, i, n, j, k)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto k
	}
	goto h
i:
	r = i + j
	if r != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	s = r
	t = ag + r<<2 - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah != 0 {
		goto o
	}
	B = s - 1
	if B != 0 {
		s = B
		t = t - 4
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	m.StepsLeft = b
	return
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, K, L, N, O, P, h, Q, R, S, T, f, d, c, q, U int32
	var V, W, X, Y, Z, aa, l, ab, ac, ad, r, e, ae, af, i, ag int32
	var s, ah, ai, n, aj, t, ak, u, v, w, al, am, x, o, an, ao int32
	var ap, aq, ar, as, at, au, y, av, z, A, aw, ax, B, ay, az, C int32
	var aA, aB, D, E, aC, aD, aE, p, aF, F, aG, aH, aI, aJ, aK, aL int32
	var aM, g, G, aN, H, aO, I, J, aP, aQ, aR, aS, aT, aU, j, aV int32
	var aW, aX int32
	k = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	f = l0
	d = l1
	c = l2
	q = k
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	l = k
h:
	ab = m.G1
	if ab == 0 {
		goto i
	}
	r = k
	e = q
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	i = f
l:
	ag = m.G1
	s = 0
	if base.B2i32(ag == s)|base.B2i32(l == s) != 0 {
		goto m
	}
	n = i
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	t = n
p:
	ak = m.G1
	if ak == 0 {
		goto q
	}
	v = t
r:
	w = v
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	o = w
u:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	H = o
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 16
	P = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = Q
	d = R
	c = S
	q = T
	goto f
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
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
	l = aa
	goto h
i:
	if !(c <= 0) {
		ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+486))))
		r = base.B2i32(ad != 1)
		e = ac
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	if r != 0 {
		t = f
		goto p
	}
	if 0 <= e {
		w = f
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+336)))
	i = af
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn9237(m, i, d, c)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		I = i
		J = 0
		goto c
	}
	n = ah
	goto n
o:
	m.StepsLeft = b
	return n
q:
	u = base.B2i32(e < 0)
	if e < 0 {
		o = u
		goto u
	}
	v = u
	goto r
t:
	if e != 95 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))))
		x = 1
		m.StepsLeft = b
		return int32(uint32(am)>>(uint(x)%32)) & x
	}
	m.StepsLeft = b
	return 1
v:
	ao = m.G1
	if ao == 2 {
		goto y
	}
	y = 0
z:
	av = m.G1
	z = 0
	if base.B2i32(av == z)&base.B2i32(z <= c) != 0 {
		goto A
	}
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(y == F) != 0 {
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
a:
	G = 1
	aN = m.G1
	if aN == G {
		I = o
		J = G
		goto c
	}
	H = g
	goto w
E:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	g = 0
	goto a
y:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	y = au
	goto z
A:
	A = 0
	if c == A {
		p = A
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[61]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[62]))))
	if B == 0 {
		goto F
	}
	if c == 1 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[61]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(az+B<<4)+uint32(_consts[62]))))
	if C == 0 {
		goto G
	}
	if c == 2 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[61]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aB+C<<4)+uint32(_consts[62]))))
	if D == 0 {
		goto H
	}
	if c == 3 {
		goto b
	}
	E = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[61]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+D<<(uint(E)%32))+uint32(_consts[62]))))
	if aE == 0 {
		p = E
		goto d
	}
b:
	p = 0
d:
	g = p
	goto a
F:
	g = 1
	goto a
G:
	g = 2
	goto a
H:
	g = 3
	goto a
B:
	m.StepsLeft = b - 1
	Fn9753(m, 16951989, 16908904, 365, 16856397)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		goto E
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return H
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, Y, Z, aa, ab, ac, i, ad, ae, af, ag, ah, c, l, t, h int32
	var n, ai, aj, ak, al, am, an, ao, o, ap, p, aq, q, ar, I, as int32
	var at, r, s, au, J, j, av, aw, ax, ay, az, e, aA, aB, aC, aD int32
	var aE, aF, aG, f, u, v, K, L, N, O, aH, aI, aJ, aK, aL, aM int32
	var aN, P, aO, aP, Q, R, S, w, x, d, y, aQ, z, aR, aS, A int32
	var B, aT, T, aU, aV, aW, aX, aY, aZ, a0, a1, a2, g, a3, a4, a5 int32
	var a6, C, D, a7, U, a8, a9, V, W, ba, bb, bc, X, bd, E, F int32
	var G, be, bf, bg, bh, bi, bj, k, bk, bl, bm int32
	var bn int64
	H = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	l = l1
	t = l2
	h = l3
	n = H
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	o = H
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	p = t & 8
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	q = p
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	r = q
	s = n
m:
	au = m.G1
	J = 0
	if base.B2i32(au == J)|base.B2i32(o == J) != 0 {
		goto n
	}
o:
	C = r
	D = s
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	V = C
	W = D
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
v:
	bc = m.G1
	X = 0
	if base.B2i32(bc == X)&base.B2i32(base.I32_extend8_s(h) < X) != 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = ad
	l = ae
	t = af
	h = ag
	n = ah
	goto e
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return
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
	p = t
	goto i
j:
	if p != 0 {
		V = p
		W = n
		goto t
	}
	q = base.B2i32(0 <= base.I32_extend8_s(h))
	goto k
l:
	if q != 0 {
		C = q
		D = n
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+200)))
	as = *(*int32)(unsafe.Add(a, uint32(c+172)))
	at = *(*int32)(unsafe.Add(a, uint32(c+204)))
	r = at - I
	s = I - as
	goto m
n:
	j = 0
	av = m.G1
	if av == 2 {
		goto y
	}
	f = c
	u = s
	v = r
	K = j
	L = j
	N = j
	O = j
z:
	aH = m.G1
	if aH == 2 {
		goto A
	}
	P = j
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	w = K
	x = L
	d = N
	y = O
D:
	aQ = m.G1
	if aQ == 0 {
		goto E
	}
	A = x
	B = y
F:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(P == T) != 0 {
		goto G
	}
b:
	aV = m.G1
	if aV == 0 {
		goto H
	}
c:
	a6 = m.G1
	if a6 == 1 {
		E = r
		F = s
		G = 0
		goto a
	}
	goto o
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = aA
	u = aB
	v = aC
	K = aG
	L = aD
	N = aE
	O = aF
	goto z
I:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	goto c
A:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto B
C:
	aP = m.G0
	Q = aP - 16
	m.G0 = Q
	R = f + 456
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = R
	x = base.B2i32(S == 0)
	d = Q
	y = S
	goto D
E:
	if x != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+336)))
	if y == z {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z+9))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bn
	A = f + 4
	B = f + 276
	goto F
G:
	m.StepsLeft = b - 1
	Fn9231(m, A, B, u, v, 187, d)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, uint32(f+336)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	m.G0 = d + 16
	goto c
q:
	m.StepsLeft = b - 1
	Fn9198(m, l, h)
	a = m.M
	b = m.StepsLeft
	U = 1
	a8 = m.G1
	if a8 == U {
		E = C
		F = D
		G = U
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn9194(m, l, h)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		E = V
		F = W
		G = 2
		goto a
	}
	goto v
w:
	bd = *(*int32)(unsafe.Add(a, uint32(c+336)))
	*(*int32)(unsafe.Add(a, uint32(c+456))) = bd
	goto x
}
func Fn9446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ad, ae, af, ag, ah, k, ai, aj, ak, al, h, e, A, B, am int32
	var an, ao, ap, aq, ar, as, s, at, au, C, av, l, c, aw, D, ax int32
	var E, F, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, aK int32
	var aL, H, aM, aN, f, t, aO, I, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, a3, a4, K, a5, L, a6, N, a7, a8 int32
	var n, u, a9, v, O, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj int32
	var o, w, x, P, y, bk, bl, bm, bn, bo, bp, bq, Q, br, R, d int32
	var S, bs, bt, z, T, U, p, bu, V, bv, bw, W, g, bx, by, bz int32
	var bA, bB, bC, bD, bE, j, bF, bG, bH, X, Y, bI, Z, bJ, aa, ab int32
	var ac, bK, bL, bM, bN, bO, bP, q, bQ, bR, bS int32
	var bT, bU int64
	_ = aP
	r = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	h = l0
	e = l1
	A = r
	B = r
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	s = r
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	l = A
	c = B
i:
	aw = m.G1
	if l != 0 {
		goto j
	}
	D = 1
k:
	if D != 0 {
		goto l
	}
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	n = e
	u = l
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	Z = n
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = ai
	e = aj
	A = al
	B = ak
	goto e
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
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
	au = m.G0
	C = au - 16
	m.G0 = C
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	l = base.B2i32(av == 104)
	c = C
	goto i
j:
	D = aw
	goto k
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(s == E) != 0 {
		goto s
	}
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	goto m
s:
	F = 0
	ay = m.G1
	if ay == 2 {
		goto v
	}
	G = F
w:
	aF = m.G1
	if aF == 2 {
		goto x
	}
	H = F
y:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	t = G
A:
	aO = m.G1
	I = 0
	if base.B2i32(aO == I)|base.B2i32(H == I) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
E:
	a2 = m.G1
	if a2 == 1 {
		aa = e
		ab = l
		ac = 0
		goto a
	}
	goto t
v:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto w
F:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	J = 4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + J
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = t
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + J
	goto E
x:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	H = aL
	goto y
z:
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 6992
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16869995
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(f))) = 16929301
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn9809(m, 18694048, 17011899, t)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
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
n:
	K = h + 28
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 - N
	a7 = *(*int32)(unsafe.Add(a, uint32(h+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N - a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	bT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bT
	n = a8
	u = L
	goto o
p:
	v = 0
	O = 2
	ba = m.G1
	if ba == O {
		goto G
	}
	o = n
	w = u
	x = c
	P = v
	y = O
H:
	bk = m.G1
	if bk == 2 {
		goto I
	}
	Q = v
J:
	br = m.G1
	if br == 0 {
		goto K
	}
	d = P
	S = v
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
N:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(Q == V) != 0 {
		goto O
	}
	W = d
P:
	g = W
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	bI = m.G1
	if bI == Y {
		aa = n
		ab = u
		ac = Y
		goto a
	}
	Z = X
	goto q
G:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = bf
	w = bj
	x = bh
	P = bi
	y = bg
	goto H
S:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	X = 0
	goto b
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	Q = bq
	goto J
K:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	d = R
	S = base.B2i32(R == 0)
	goto L
M:
	if S != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = bt - z
	U = d + z
	p = (-12 - U) & 3
	if uint32(T) < uint32(p) {
		goto c
	}
	if !(uint32(T-p) < 16) {
		*(*int32)(unsafe.Add(a, uint32(d+8))) = p + z + 16
		g = p + (U + 12)
		goto Q
	}
c:
	goto N
O:
	m.StepsLeft = b - 1
	bv = Fn9182(m, o, 16, 4)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto S
	}
	W = bv
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(y)
	by = 145
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(by)
	bU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bU
	X = g
	goto b
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return Z
}
func Fn9508(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, e, g, n, o, h, i, p, q, r, j, s, t, k, u, f int32
	var v, w, l, x, y, z, A, B, C, d int32
	a = l0
	e = 0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	switch g - 107 {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		d = e
		goto a
	case 22:
		goto e
	case 26:
		goto f
	case 36:
		goto g
	case 45:
		goto h
	default:
	}
	switch g - 17 {
	case 0:
		goto i
	default:
		d = e
	case 2:
		goto j
	}
a:
	m.StepsLeft = c
	return d
f:
	C = *(*int32)(unsafe.Add(b, uint32(a+24)))
	d = base.B2i32(C != 0)
	goto a
e:
	B = *(*int32)(unsafe.Add(b, uint32(a+16)))
	a = B
	goto c
h:
	z = *(*int32)(unsafe.Add(b, uint32(a+28)))
	if z != 0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a+32)))
	m.StepsLeft = c
	return base.B2i32(A != 0)
g:
	w = *(*int32)(unsafe.Add(b, uint32(a+28)))
	if w != 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a+44)))
	if l == 0 {
		goto k
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = c
	return base.B2i32(y != 14)
j:
	h = *(*int32)(unsafe.Add(b, uint32(a+44)))
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a+68)))
	if i != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(b, uint32(a+48)))
	if q == 0 {
		goto b
	}
m:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if r&16 != 0 {
		goto b
	}
	j = 1
	s = *(*int32)(unsafe.Add(b, uint32(a+16)))
	if s == 0 {
		d = j
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+24)))
	if t != 0 {
		d = j
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(a+16)))
	if k == 0 {
		goto n
	}
	if h != 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(b, uint32(a+48)))
	if u != 0 {
		goto p
	}
	f = 0
	v = *(*int32)(unsafe.Add(b, uint32(a+24)))
	if v == f {
		a = k
		e = f
		goto c
	}
	d = f
	goto a
d:
	o = *(*int32)(unsafe.Add(b, uint32(a+16)))
	m.StepsLeft = c
	return base.B2i32(o != 0)
i:
	n = *(*int32)(unsafe.Add(b, uint32(a+16)))
	m.StepsLeft = c
	return base.B2i32(n != 0)
l:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if p == 12 {
		goto m
	}
	goto b
n:
	m.StepsLeft = c
	return 0
o:
	m.StepsLeft = c
	return 0
p:
	m.StepsLeft = c
	return 0
k:
	x = *(*int32)(unsafe.Add(b, uint32(a+32)))
	m.StepsLeft = c
	return base.B2i32(x != 0)
}
func Fn9537(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, an, L, ao, N, ap, n, o, g, O, aq, P, ar, Q, as, p int32
	var q, at, r, R, au, S, av, s, T, t, u, aw, ax, ay, az, aA int32
	var U, c, h, V, aB, W, aC, v, X, w, x, aD, i, Y, aE, Z int32
	var aF, aa, aG, y, z, aH, A, ab, aI, ac, aJ, B, ad, C, D, aK int32
	var aL, aM, aN, aO, ae, d, k, j, af, aP, ag, aQ, ah, aR, E, F int32
	var aS, G, ai, aT, aj, aU, H, ak, I, J, aV, aW, aX, aY, aZ, al int32
	var e, l, am, f int32
	K = 1
	an = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch an - 6 {
	case 0:
		goto h
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		f = K
		goto a
	case 60:
		goto i
	}
	f = 0
a:
	m.StepsLeft = a
	return f
i:
	V = 2
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l0+V))))
	if aB&V != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if W == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	v = aC
	X = W
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	x = *(*int32)(unsafe.Add(b, uint32(v)))
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(x))))
	if aD != 8 {
		f = w
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(x+16)))
	Y = 1
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	switch aE - 6 {
	case 0:
		goto m
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		d = Y
		goto b
	case 60:
		goto n
	}
	d = 0
b:
	k = d
e:
	if k == 0 {
		f = w
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(x+20)))
	af = 1
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	switch aP - 6 {
	case 0:
		goto o
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		e = af
		goto c
	case 60:
		goto p
	}
	e = 0
c:
	l = e
f:
	if l == 0 {
		f = w
		goto a
	}
	am = X - 1
	if am != 0 {
		v = v + 4
		X = am
		goto l
	}
	m.StepsLeft = a
	return 1
h:
	L = 2
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0+L))))
	if ao&L != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if N == 0 {
		f = K
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	n = ap
	o = N - 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(n)))
	O = 1
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	switch aq - 6 {
	case 0:
		goto s
	default:
	case 46, 49, 63, 77, 102, 118, 120, 131, 132, 133, 136, 138, 139:
		c = O
		goto d
	case 60:
		goto t
	}
	c = 0
d:
	h = c
g:
	if h == 0 {
		f = h
		goto a
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto r
	}
	f = h
	goto a
q:
	m.StepsLeft = a
	return 1
t:
	R = 2
	au = int32(*(*uint8)(unsafe.Add(b, uint32(g+R))))
	if au&R != 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(b, uint32(g+24)))
	if S == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(b, uint32(g+28)))
	s = av
	T = S
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 0
	u = *(*int32)(unsafe.Add(b, uint32(s)))
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	if aw != 8 {
		c = t
		goto d
	}
	ax = *(*int32)(unsafe.Add(b, uint32(u+16)))
	m.StepsLeft = a - 1
	ay = Fn9537(m, ax)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		c = t
		goto d
	}
	az = *(*int32)(unsafe.Add(b, uint32(u+20)))
	m.StepsLeft = a - 1
	aA = Fn9537(m, az)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		c = t
		goto d
	}
	U = T - 1
	if U != 0 {
		s = s + 4
		T = U
		goto w
	}
	h = 1
	goto g
s:
	P = 2
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(g+P))))
	if ar&P != 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(b, uint32(g+16)))
	if Q == 0 {
		c = O
		goto d
	}
	as = *(*int32)(unsafe.Add(b, uint32(g+20)))
	p = as
	q = Q - 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	r = Fn9537(m, at)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		c = r
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto y
	}
	c = r
	goto d
x:
	h = 1
	goto g
u:
	h = 1
	goto g
v:
	h = 1
	goto g
j:
	m.StepsLeft = a
	return 1
k:
	m.StepsLeft = a
	return 1
n:
	ab = 2
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(i+ab))))
	if aI&ab != 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(b, uint32(i+24)))
	if ac == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(i+28)))
	B = aJ
	ad = ac
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, uint32(B)))
	aK = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	if aK != 8 {
		d = C
		goto b
	}
	aL = *(*int32)(unsafe.Add(b, uint32(D+16)))
	m.StepsLeft = a - 1
	aM = Fn9537(m, aL)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		d = C
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(D+20)))
	m.StepsLeft = a - 1
	aO = Fn9537(m, aN)
	b = m.M
	a = m.StepsLeft
	if aO == 0 {
		d = C
		goto b
	}
	ae = ad - 1
	if ae != 0 {
		B = B + 4
		ad = ae
		goto B
	}
	k = 1
	goto e
m:
	Z = 2
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(i+Z))))
	if aF&Z != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(b, uint32(i+16)))
	if aa == 0 {
		d = Y
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(i+20)))
	y = aG
	z = aa - 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = *(*int32)(unsafe.Add(b, uint32(y)))
	m.StepsLeft = a - 1
	A = Fn9537(m, aH)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		d = A
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto D
	}
	d = A
	goto b
C:
	k = 1
	goto e
z:
	k = 1
	goto e
A:
	k = 1
	goto e
p:
	ai = 2
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(j+ai))))
	if aT&ai != 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(b, uint32(j+24)))
	if aj == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(b, uint32(j+28)))
	H = aU
	ak = aj
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	J = *(*int32)(unsafe.Add(b, uint32(H)))
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(J))))
	if aV != 8 {
		e = I
		goto c
	}
	aW = *(*int32)(unsafe.Add(b, uint32(J+16)))
	m.StepsLeft = a - 1
	aX = Fn9537(m, aW)
	b = m.M
	a = m.StepsLeft
	if aX == 0 {
		e = I
		goto c
	}
	aY = *(*int32)(unsafe.Add(b, uint32(J+20)))
	m.StepsLeft = a - 1
	aZ = Fn9537(m, aY)
	b = m.M
	a = m.StepsLeft
	if aZ == 0 {
		e = I
		goto c
	}
	al = ak - 1
	if al != 0 {
		H = H + 4
		ak = al
		goto G
	}
	l = 1
	goto f
o:
	ag = 2
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(j+ag))))
	if aQ&ag != 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(b, uint32(j+16)))
	if ah == 0 {
		e = af
		goto c
	}
	aR = *(*int32)(unsafe.Add(b, uint32(j+20)))
	E = aR
	F = ah - 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = *(*int32)(unsafe.Add(b, uint32(E)))
	m.StepsLeft = a - 1
	G = Fn9537(m, aS)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		e = G
		goto c
	}
	if F != 0 {
		E = E + 4
		F = F - 1
		goto I
	}
	e = G
	goto c
H:
	l = 1
	goto f
E:
	l = 1
	goto f
F:
	l = 1
	goto f
}
func Fn9680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, F, G, H, I, J, j, K, L, N, c, e, s, O, P, Q int32
	var R, S, T, U, k, V, W, t, d, u, X, f, l, Y, n, v int32
	var o, Z, w, x, g, aa, ab, ac, y, z, p, ad, A, ae, af, ag int32
	var h, ah, B, q, ai, aj, ak, al, C, am, an, D, E, ao, ap, aq int32
	var ar, as, at, r, au, av, aw int32
	_, _ = ae, al
	i = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = l3
	s = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	k = i
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	d = s
	u = i
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	v = l2
	o = e
j:
	Z = m.G1
	if v != 0 {
		goto k
	}
	w = 1
l:
	if w != 0 {
		goto m
	}
	q = o
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
a:
	an = m.G1
	if an == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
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
	c = K
	e = L
	s = N
	goto d
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = E
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 12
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
	k = U
	goto f
g:
	W = m.G0
	t = W - 256
	m.G0 = t
	d = t
	u = base.B2i32(l2 <= e)
	goto h
i:
	if u != 0 {
		goto a
	}
	if l4&73728 != 0 {
		goto a
	}
	f = l2 - e
	l = 256
	Y = base.B2i32(uint32(f) < uint32(l))
	if uint32(f) < uint32(l) {
		goto t
	}
	n = l
u:
	if n != 0 {
		goto v
	}
w:
	v = Y
	o = f
	goto j
t:
	n = f
	goto u
v:
	base.MemoryFill(m, d, l1, n)
	goto w
k:
	w = Z
	goto l
m:
	x = l1
	g = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = m.G1
	ab = m.G1
	if ab != 0 {
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = ac & 32
z:
	if y != 0 {
		goto A
	}
	z = 1
B:
	p = 0
	ad = m.G1
	if base.B2i32(ad == p)|base.B2i32(k == p) != 0 {
		goto C
	}
	A = p
D:
	if A != 0 {
		goto E
	}
F:
	ag = m.G1
	if ag == 0 {
		goto G
	}
	B = g
H:
	q = B
	goto n
y:
	y = x
	goto z
A:
	z = aa
	goto B
C:
	A = z
	goto D
E:
	m.StepsLeft = b - 1
	ae = Fn9813(m, d, 256, c)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		D = g
		E = 0
		goto b
	}
	goto F
G:
	h = g - 256
	ah = base.B2i32(255 < uint32(h))
	if 255 < uint32(h) {
		x = ah
		g = h
		goto x
	}
	B = h
	goto H
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj&32 != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	al = Fn9813(m, d, q, c)
	a = m.M
	b = m.StepsLeft
	C = 1
	am = m.G1
	if am == C {
		D = q
		E = C
		goto b
	}
	goto a
r:
	m.G0 = d + 256
	goto s
}
func Fn9681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, c, q, d, z int32
	var h, ai, aj, ak, al, am, an, ao, r, ap, i, aq, j, ar, A, k int32
	var l, as, B, at, au, n, av, C, s, D, E, aw, F, G, H, I int32
	var ax, f, ay, az, aA, aB, aC, aD, aE, aF, J, aG, aH, aI, aJ, aK int32
	var aL, aM, K, aN, aO, aP, aQ, aR, aS, aT, L, aU, aV, t, u, aW int32
	var N, aX, aY, aZ, a0, a1, v, a2, a3, a4, O, o, w, a5, a6, a7 int32
	var a8, a9, ba, bb, P, bc, bd, Q, be, x, bf, R, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, y, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var S, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, T, bL, bM int32
	var U, V, W, X, bN, bO, bP, bQ, bR, bS, g, bT, bU, bV int32
	_ = bg
	p = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	c = l0
	q = l1
	d = l2
	z = p
	h = p
c:
	ai = m.G1
	if ai == 2 {
		goto d
	}
	r = p
e:
	ap = m.G1
	if ap != 0 {
		goto f
	}
	i = base.B2i32(2147483639 <= uint32(d))
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	j = i
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	k = j
	l = h
k:
	as = m.G1
	B = 0
	if base.B2i32(as == B)|base.B2i32(r == B) != 0 {
		goto l
	}
	n = k
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	C = c
o:
	s = C
	D = n
	E = l
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	G = s
	H = D
	I = E
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	m.StepsLeft = b
	return
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ad
	q = ah
	d = ae
	z = af
	h = ag
	goto c
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = X
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	m.StepsLeft = b
	return
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	r = ao
	goto e
f:
	i = z
	goto g
h:
	if i != 0 {
		G = c
		H = i
		I = h
		goto r
	}
	j = base.B2i32(10 < uint32(d))
	goto i
j:
	if j != 0 {
		A = d & 2147483640
		k = A + 8
		l = A
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(d)
	s = c
	D = j
	E = h
	goto p
l:
	m.StepsLeft = b - 1
	at = Fn9682(m, k)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		U = c
		V = k
		W = l
		X = 0
		goto a
	}
	n = at
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l - 2147483640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	C = n
	goto o
q:
	F = d + 1
	if F != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
v:
	base.MemoryCopy(m, s, q, F)
	goto w
s:
	f = 0
	ay = m.G1
	az = m.G1
	if az == 2 {
		goto x
	}
	J = 0
y:
	if base.B2i32(ay == f)|base.B2i32(J == 0) != 0 {
		goto z
	}
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
C:
	T = 1
	bL = m.G1
	if bL == T {
		U = G
		V = H
		W = I
		X = T
		goto a
	}
	goto t
D:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	goto C
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = aF
	goto y
z:
	aG = m.G1
	if aG == 2 {
		goto E
	}
	K = f
F:
	aN = m.G1
	if aN == 2 {
		goto G
	}
	L = f
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	u = K
J:
	aW = m.G1
	N = 0
	if base.B2i32(aW == N)|base.B2i32(L == N) != 0 {
		goto K
	}
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
N:
	bE = m.G1
	if bE == 1 {
		goto D
	}
	goto A
E:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	K = aM
	goto F
O:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + S
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = u
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + S
	goto N
G:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	L = aT
	goto H
I:
	aV = m.G0
	t = aV - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = 16859547
	u = t
	goto J
K:
	aX = m.G1
	if aX == 2 {
		goto P
	}
	O = f
	o = u
	w = 16982302
Q:
	a5 = m.G1
	if a5 == 2 {
		goto R
	}
	P = f
S:
	bc = m.G1
	if bc == 0 {
		goto T
	}
	x = O
U:
	bf = m.G1
	R = 0
	if base.B2i32(bf == R)|base.B2i32(P == R) != 0 {
		goto V
	}
W:
	bi = m.G1
	if bi == 0 {
		goto X
	}
Y:
	bs = m.G1
	if bs == 1 {
		goto O
	}
	goto L
P:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = a4
	o = a3
	w = a2
	goto Q
Z:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	goto Y
R:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	P = bb
	goto S
T:
	bd = m.G0
	Q = bd - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = o
	be = *(*int32)(unsafe.Add(a, _consts[42]))
	x = be
	goto U
V:
	m.StepsLeft = b - 1
	bg = Fn9677(m, x, w, o)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto Z
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, B, C, D, E, F, d, G, H, I, J, K, L, g, h, i int32
	var j, e, r, N, O, P, Q, R, S, T, l, U, V, s, c, t int32
	var W, u, n, X, v, Y, Z, o, aa, p, ab, ac, w, ad, x, q int32
	var ae, y, z, af, ag, ah, ai, aj, ak, f, al, am, an int32
	var A, ao int64
	k = 0
	B = m.G1
	if B == 2 {
		goto c
	}
	g = l0
	h = l1
	i = l2
	j = l3
	e = l4
	r = k
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	l = k
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	c = r
	t = k
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	n = e
j:
	X = m.G1
	v = 0
	if base.B2i32(X == v)|base.B2i32(l == v) != 0 {
		goto k
	}
	o = n
l:
	aa = m.G1
	if aa == 0 {
		q = o
		goto a
	}
	p = o
m:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	x = p
o:
	q = x
a:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 24
	F = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = G
	h = H
	i = I
	j = J
	e = K
	r = L
	goto d
b:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 24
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
	s = V - 16
	m.G0 = s
	c = s
	t = base.B2i32(e == 0)
	goto h
i:
	if t != 0 {
		p = e
		goto m
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(1000000 <= uint64(A)) {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		ao = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c))) = ao
		u = base.I32_wrap_i64(A) * 1000
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
		n = u
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	q = -1
	goto a
k:
	m.StepsLeft = b - 1
	Y = Fn9690(m, g, h, i, j, c)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		y = n
		z = 0
		goto b
	}
	o = Y
	goto l
n:
	m.StepsLeft = b - 1
	ac = Fn9690(m, g, h, i, j, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	ad = m.G1
	if ad == w {
		y = p
		z = w
		goto b
	}
	x = ac
	goto o
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
}
func Fn9859(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
