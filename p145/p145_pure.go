package p145

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p135"
	"math"
	"unsafe"
)

func Fn81(m *base.Module, l0 int32) int32 {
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
	if o == 17196560 {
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
	Fn3989(m, c, 16828012)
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
func Fn248(m *base.Module, l0 int32) int32 {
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
	if p == 17199156 {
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
	Fn3988(m, g, 17199156)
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
	af = Fn353(m, k)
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
	Fn3989(m, h, 16870980)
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
func Fn253(m *base.Module, l0 int32) int32 {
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
	if p == 17199156 {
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
	Fn3988(m, g, 17199156)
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
	af = Fn358(m, k)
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
	Fn3989(m, h, 16870980)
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
func Fn258(m *base.Module, l0 int32) int32 {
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
	if p == 17199156 {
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
	Fn3988(m, g, 17199156)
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
	af = Fn362(m, k)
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
	Fn3989(m, h, 16870980)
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
func Fn394(m *base.Module, l0 int32) int32 {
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
	bY = Fn360(m, c)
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
	b0 = Fn360(m, b)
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
	Fn361(m, z, aB, f+12, f+8, f+ao)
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
func Fn395(m *base.Module, l0 int32) int32 {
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
	bY = Fn360(m, c)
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
	b0 = Fn360(m, b)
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
	Fn361(m, z, aB, f+12, f+8, f+ao)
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
func Fn477(m *base.Module, l0 int32, l1 int32) int32 {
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
	ar = Fn523(m, j, e, n, u, K)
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
	aw = Fn511(m, c)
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
	Fn5852(m, r, s)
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
	aY = Fn8594(m, B, z, C, d)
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
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn9833(m, int32(int64(int32(4)<<(uint(n)%32))+int64(int32(20))))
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
	Fn9834(m, l0)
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
	Fn9834(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	N = 12
	base.MemoryCopy(m, e+N, l0+N, L)
	goto k
}
func Fn637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, C, k, D, E int32
	var F, ak, al, am, an, ao, ap, aq, p, ar, as, G, H, d, q, f int32
	var r, at, au, s, t, av, I, aw, ax, u, ay, v, w, J, l, K int32
	var az, x, aA, aB, aC, aD, aE, y, aF, aG, aH, g, L, N, aI, aJ int32
	var aK, aL, aM, aN, aO, O, aP, P, aQ, n, o, aR, Q, z, aS, aT int32
	var c, aU, A, R, aV, S, T, aW, aX, aY, aZ, a0, a1, B, a2, a3 int32
	var a4, U, V, a5, W, h, a6, X, Y, Z, a7, a8, a9, ba, bb, bc int32
	var i, bd, be, bf int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	C = l0
	k = l1
	D = j
	E = j
	F = j
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	p = j
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	d = C
	q = D
	f = E
	r = F
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	s = q
	t = r
k:
	av = m.G1
	I = 0
	if base.B2i32(av == I)|base.B2i32(p == I) != 0 {
		goto l
	}
	u = k
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	l = d
	K = u
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	W = l
q:
	h = W
a:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	C = af
	k = aj
	D = ag
	E = ah
	F = ai
	goto e
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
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
	p = aq
	goto g
h:
	as = m.G0
	G = as - 16
	m.G0 = G
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	d = 2
	q = H
	f = G
	r = base.B2i32(H == 0)
	goto i
j:
	if r != 0 {
		h = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = au
	t = f + 12
	goto k
l:
	m.StepsLeft = b - 1
	aw = Fn7433(m, s, k, t)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		X = d
		Y = k
		Z = 0
		goto b
	}
	u = aw
	goto m
n:
	if u == 0 {
		h = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(0 <= w+1073741824) {
		l = w
		K = v
		goto o
	}
	J = 1
	h = w<<(uint(J)%32) | J
	goto a
p:
	x = 0
	aA = m.G1
	if aA == 2 {
		goto s
	}
	g = l
	L = x
	N = x
t:
	aI = m.G1
	if aI == 2 {
		goto u
	}
	O = x
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	n = L
	o = N
x:
	aR = m.G1
	Q = 0
	if base.B2i32(aR == Q)|base.B2i32(O == Q) != 0 {
		goto y
	}
	c = n
z:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a5 = m.G1
	if a5 == V {
		X = l
		Y = K
		Z = V
		goto b
	}
	W = U
	goto q
s:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 12
	aE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g = aF
	L = aG
	N = aH
	goto t
B:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 12
	U = 0
	goto c
u:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	O = aO
	goto v
w:
	P = g >> 31
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aQ
	o = P ^ g - P
	goto x
y:
	z = 1
	m.StepsLeft = b - 1
	aS = Fn3221(m, n, z, z)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == z {
		goto B
	}
	c = aS
	goto z
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&16384 != 0 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = o
	S = A
	T = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = T
	if g < 0 {
		goto E
	}
F:
	U = c
	goto c
C:
	R = A&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	T = o
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = S & -8193
	goto F
r:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
}
func Fn676(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, R, S, T, U, n, V, W, X, c, h, z, Y, Z, aa int32
	var ab, ac, ad, ae, i, af, ag, ah, e, ai, aj, A, B, j, ak, C int32
	var o, al, am, an, ao, ap, p, aq, ar, as, f, D, E, at, au, av int32
	var aw, ax, ay, az, F, aA, aB, aC, q, r, aD, G, H, aE, aF, I int32
	var aG, aH, aI, aJ, aK, aL, aM, s, aN, aO, aP, J, aQ, g, aR, K int32
	var aS, L, k, d, aT, aU, N, aV, l, aW, O, P, t, aX, aY, aZ int32
	var u, v, w, a0, a1, a2, a3, a4, a5, x, a6, a7, a8 int32
	_ = aY
	y = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	c = l0
	h = l1
	z = y
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	i = y
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	e = z
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	j = c
l:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(i == C) != 0 {
		goto m
	}
	g = j
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	L = e
p:
	k = g
	d = L
c:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	l = k
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	t = l
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
a:
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = V
	h = X
	z = W
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = w
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = u
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	m.StepsLeft = b
	return
g:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&31 != 12 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ah
	goto j
k:
	if e != 0 {
		k = c
		d = e
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	A = *(*int32)(unsafe.Add(a, uint32(aj&-2)))
	if A != 0 {
		goto v
	}
	B = 16836811
w:
	j = B
	goto l
v:
	B = A
	goto w
m:
	o = 0
	al = m.G1
	if al == 2 {
		goto x
	}
	f = j
	D = o
	E = o
y:
	at = m.G1
	if at == 2 {
		goto z
	}
	F = o
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	q = D
	r = E
C:
	aD = m.G1
	G = 0
	if base.B2i32(aD == G)|base.B2i32(F == G) != 0 {
		goto D
	}
	I = f
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = m.G1
	if aQ == 1 {
		u = j
		v = e
		w = 0
		goto b
	}
	g = J
	goto n
x:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = aq
	D = as
	E = ar
	goto y
G:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = H
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 12
	J = 0
	goto d
z:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	F = az
	goto A
B:
	m.StepsLeft = b - 1
	aB = Fn9825(m, f)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	q = aB
	r = aC
	goto C
D:
	H = 0
	m.StepsLeft = b - 1
	aE = Fn7907(m, f, q, r, H)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto G
	}
	I = aE
	goto E
F:
	J = I
	goto d
o:
	if g&1 == 0 {
		m.StepsLeft = b - 1
		aS = Fn7914(m, g)
		a = m.M
		b = m.StepsLeft
		L = aS
		goto p
	}
	K = g << 8
	k = K
	d = K | 14
	goto c
q:
	m.StepsLeft = b - 1
	aU = Fn4729(m, h, d)
	a = m.M
	b = m.StepsLeft
	N = 1
	aV = m.G1
	if aV == N {
		u = k
		v = d
		w = N
		goto b
	}
	l = aU
	goto r
s:
	O = 2
	if l == O {
		goto H
	}
	P = l | 1 + O
I:
	t = P
	goto t
H:
	P = 3
	goto I
u:
	m.StepsLeft = b - 1
	aY = Fn4744(m, h, d, t)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		u = t
		v = d
		w = 2
		goto b
	}
	goto a
	goto a
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, t, u, v, w, d, x, y, z, A, B, C, f, k, g int32
	var h, i, n, D, E, F, G, H, I, J, o, K, L, j, N, p int32
	var O, P, b, Q, q, R, S, T, U, V, W, X, Y, e, Z, aa int32
	var ab int32
	var r, ac, ad, ae, af, ag, ah int64
	l = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	k = l1
	g = l2
	h = l3
	i = l4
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
	j = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = j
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
	k = y
	g = z
	h = A
	i = B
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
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
	j = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn5837(m, j, 89, 60)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 22784
	ac = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	q = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q + 1
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ah
	m.StepsLeft = c
	return b
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, v, w, x, y, z, d, A, B, C, D, E, F, e, g, j int32
	var k, h, l, G, H, I, J, K, L, N, n, O, p, P, Q, R int32
	var i, S, T, q, U, b, V, r, W, X, s, t, Y, Z, aa, ab int32
	var ac, ad, f, ae, af, ag int32
	var u, ah, ai int64
	o = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	e = l0
	g = l1
	j = l2
	k = l3
	h = l4
	l = o
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	n = o
e:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(n == p) != 0 {
		goto f
	}
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = l
i:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(n == 1) != 0 {
		goto j
	}
	b = i
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 24
	z = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = A
	g = B
	j = C
	k = D
	h = E
	l = F
	goto c
a:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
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
	n = N
	goto e
f:
	m.StepsLeft = c - 1
	Fn797(m, e, g)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		s = l
		t = 0
		goto a
	}
	goto g
h:
	R = *(*int32)(unsafe.Add(a, uint32(e)+204))
	i = R
	goto i
j:
	m.StepsLeft = c - 1
	T = Fn5837(m, i, 37, 36)
	a = m.M
	c = m.StepsLeft
	q = 1
	U = m.G1
	if U == q {
		s = i
		t = q
		goto a
	}
	b = T
	goto k
l:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = u
	*(*int64)(unsafe.Add(a, uint32(b+12))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 9472
	ah = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	r = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = r + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W&32767 | X<<15
	m.StepsLeft = c
	return b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	T = Fn7898(m, h)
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
	Y = Fn5837(m, j, 103, 36)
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
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	S = Fn5837(m, i, 105, 40)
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
func Fn862(m *base.Module, l0 int32) int32 {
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
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cq) <= uint32(u) {
		an = E
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cg) <= uint32(t) {
		ah = B
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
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
	cR = Fn862(m, cQ)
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
	cN = Fn862(m, cM)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		c = br
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cP = Fn862(m, cO)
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
	cJ = Fn862(m, cI)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		c = bq
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	cL = Fn862(m, cK)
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
	cH = Fn862(m, cG)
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
	au = Fn7899(m, I)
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
	as = Fn7899(m, H)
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
	c8 = Fn862(m, c7)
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
	c4 = Fn862(m, c3)
	a = m.M
	b = m.StepsLeft
	if c4 != 0 {
		d = bB
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c6 = Fn862(m, c5)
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
	c0 = Fn862(m, cZ)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		d = bA
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	c2 = Fn862(m, c1)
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
	cY = Fn862(m, cX)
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
	aC = Fn7899(m, L)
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
	aA = Fn7899(m, K)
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
	dp = Fn862(m, do)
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
	dl = Fn862(m, dk)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		e = bK
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dn = Fn862(m, dm)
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
	dh = Fn862(m, dg)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		e = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	dj = Fn862(m, di)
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
	df = Fn862(m, de)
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
	aJ = Fn7899(m, P)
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
	aH = Fn7899(m, O)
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
	dG = Fn862(m, dF)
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
	dC = Fn862(m, dB)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		f = bT
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dE = Fn862(m, dD)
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
	dy = Fn862(m, dx)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		f = bS
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	dA = Fn862(m, dz)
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
	dw = Fn862(m, dv)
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
	aR = Fn7899(m, S)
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
	aP = Fn7899(m, R)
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
	dX = Fn862(m, dW)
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
	dT = Fn862(m, dS)
	a = m.M
	b = m.StepsLeft
	if dT != 0 {
		g = b2
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dV = Fn862(m, dU)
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
	dP = Fn862(m, dO)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		g = b1
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	dR = Fn862(m, dQ)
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
	dN = Fn862(m, dM)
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
	aY = Fn7899(m, V)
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
	aW = Fn7899(m, U)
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
	ee = Fn862(m, ed)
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
	ea = Fn862(m, d9)
	a = m.M
	b = m.StepsLeft
	if ea != 0 {
		h = cb
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	ec = Fn862(m, eb)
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
	d6 = Fn862(m, d5)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		h = ca
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	m.StepsLeft = b - 1
	d8 = Fn862(m, d7)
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
	d4 = Fn862(m, d3)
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
	a5 = Fn7899(m, Y)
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
	a3 = Fn7899(m, X)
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
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn953(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, E, F, G, H, g, I, J, K, L, c, h, e, q, N int32
	var O, P, Q, R, S, T, o, U, d, V, W, r, s, t, i, j int32
	var X, p, u, Y, v, Z, aa, ab, w, ac, x, ad, y, ae, af, k int32
	var l, ag, z, ah, ai, A, B, C, aj, ak, al, am, an, ao, n, ap int32
	var aq, ar int32
	f = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	h = l1
	e = f
	q = f
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	o = f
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
	i = e
	j = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	v = 0
	if base.B2i32(Y == v)|base.B2i32(o == v) != 0 {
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
	k = i
	l = j
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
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
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = I
	h = J
	e = L
	q = K
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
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
	Z = m.G1
	if Z == 1 {
		A = i
		B = j
		C = 0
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
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad + 240
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	af = ae&65279 | base.B2i32(h&-3 != 0)<<8&256
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(af)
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
	z = 1
	ah = m.G1
	if ah == z {
		A = k
		B = l
		C = z
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, B, C, D, E, e, F, G, H, I, J, c, f, g, o int32
	var p, K, L, N, O, P, Q, R, q, S, T, U, h, r, s, V int32
	var W, l, t, X, d, j, u, Y, v, Z, w, aa, ab, x, y, ac int32
	var n, z, ad, ae, af, ag, ah, ai, i, aj, ak, al int32
	k = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	c = l1
	f = l2
	g = l3
	o = k
	p = k
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	q = k
e:
	S = m.G1
	if S != 0 {
		goto f
	}
	if uint32(c) <= uint32(l0) {
		goto g
	}
	if uint32(f) <= uint32(c) {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))))
	if U == 0 {
		l = c
		goto a
	}
	h = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(l0) {
		l = h
		goto a
	}
	r = 1
	s = h - r
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[6])))
	if r < W {
		h = s
		goto i
	}
	l = h
a:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = l
	j = t
	u = base.B2i32(t != X)
j:
	Y = m.G1
	if u|Y == 0 {
		goto k
	}
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(q == w) != 0 {
		goto l
	}
	x = j
m:
	y = x
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = F
	f = G
	g = H
	o = J
	p = I
	goto c
p:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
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
	q = R
	goto e
f:
	d = o
	j = p
	u = l0
	goto j
g:
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b
	return c
k:
	if uint32(d) < uint32(f) {
		goto q
	}
	v = 0
r:
	y = v
	goto n
q:
	v = j
	goto r
l:
	m.StepsLeft = b - 1
	aa = Fn7071(m, d, f, g)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto p
	}
	x = aa
	goto m
o:
	n = d + y
	if uint32(n) <= uint32(c) {
		goto s
	}
	z = d
t:
	m.StepsLeft = b
	return z
s:
	z = n + (c-n)&-2
	goto t
}
func Fn1027(m *base.Module, l0 int32) int32 {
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
	e = 17315356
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
	Fn3988(m, n, e)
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
	Fn3989(m, c, z)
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
		bc = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn3962(m, s, 16848051, 0)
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
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	B = bh
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16861819, 0)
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
func Fn1039(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, V, W, X, Y, Z, q, aa, ab, ac, c, C, r, ad, ae, af int32
	var ag, ah, ai, aj, f, ak, al, D, s, E, am, an, g, ao, F, ap int32
	var G, aq, ar, i, as, at, H, j, au, av, I, aw, t, ax, ay, az int32
	var k, aA, J, aB, K, aC, aD, u, L, aE, N, aF, aG, O, aH, v int32
	var aI, h, aJ, aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, l, w int32
	var x, y, z, P, aU, aV, aW, aX, aY, aZ, a0, Q, a1, a2, A, a3 int32
	var R, a4, a5, S, a6, a7, a8, a9, ba, bb, bc, e, bd, be, bf, T int32
	var bg, U, bh, n, o, bi, bj, bk, bl, bm, bn, B, bo, bp, bq int32
	p = 0
	V = m.G1
	if V == 2 {
		goto c
	}
	c = l0
	C = p
	r = p
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = p
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	g = C
h:
	ao = m.G1
	if g != 0 {
		goto i
	}
	F = 1
j:
	if F != 0 {
		goto k
	}
	K = g
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	v = K
n:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 3) != 0 {
		goto o
	}
	U = c
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aa
	C = ac
	r = ab
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = o
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = r
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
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
	f = aj
	goto f
g:
	al = m.G0
	D = 16
	s = al - D
	m.G0 = s
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	am = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	an = Fn8557(m, am)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + D
	g = base.B2i32(base.B2i32(an != 0) == 0)
	goto h
i:
	F = ao
	goto j
k:
	ap = m.G1
	G = 0
	if base.B2i32(ap == G)|base.B2i32(f == G) != 0 {
		goto r
	}
	i = g
s:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto t
	}
	H = base.B2i32(i == 2)
u:
	if base.B2i32(as == 0)&H == 0 {
		goto v
	}
	J = i
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	K = J
	goto l
r:
	m.StepsLeft = b - 1
	aq = Fn1041(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		n = g
		o = 0
		goto a
	}
	i = aq
	goto s
t:
	H = r
	goto u
v:
	j = i
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	t = j
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	k = t
C:
	aA = m.G1
	if base.B2i32(aA == 0)&base.B2i32(k != 2) != 0 {
		j = k
		goto y
	}
	J = k
	goto w
z:
	m.StepsLeft = b - 1
	av = Fn8746(m, j)
	a = m.M
	b = m.StepsLeft
	I = 1
	aw = m.G1
	if aw == I {
		n = j
		o = I
		goto a
	}
	t = av
	goto A
B:
	m.StepsLeft = b - 1
	ay = Fn1041(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = t
		o = 2
		goto a
	}
	k = ay
	goto C
x:
	m.StepsLeft = b
	return c
m:
	aD = m.G0
	u = aD - 16
	m.G0 = u
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	aE = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	N = Fn8574(m, aE)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto D
	}
	O = 0
E:
	m.G0 = u + 16
	m.StepsLeft = b - 1
	aH = Fn7914(m, O)
	a = m.M
	b = m.StepsLeft
	v = aH
	goto n
D:
	aF = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	O = aG
	goto E
o:
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto F
	}
	l = c
	w = v
	x = h
	y = h
	z = h
	P = h
G:
	aU = m.G1
	if aU == 2 {
		goto H
	}
	Q = h
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
	A = P
K:
	a3 = m.G1
	R = 0
	if base.B2i32(a3 == R)|base.B2i32(Q == R) != 0 {
		goto L
	}
	S = l
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bg = m.G1
	if bg == 1 {
		n = v
		o = 3
		goto a
	}
	U = T
	goto p
F:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = aO
	w = aP
	x = aQ
	y = aR
	z = aS
	P = aT
	goto G
O:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 24
	T = 0
	goto b
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Q = a0
	goto I
J:
	m.StepsLeft = b - 1
	a2 = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	A = a2
	goto K
L:
	m.StepsLeft = b - 1
	a4 = Fn3812(m, l, w, x, y, z, A)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		goto O
	}
	S = a4
	goto M
N:
	T = S
	goto b
q:
	m.StepsLeft = b
	return U
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = Fn1072(m, u, l)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	q = a7
	r = ac ^ f - ac
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	a9 = Fn3221(m, q, F, F)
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
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, B, C, D, E, e, F, G, H, I, J, c, f, g, o int32
	var p, K, L, N, O, P, Q, R, q, S, T, U, h, r, s, V int32
	var W, l, t, X, d, j, u, Y, v, Z, w, aa, ab, x, y, ac int32
	var n, z, ad, ae, af, ag, ah, ai, i, aj, ak, al int32
	k = 0
	A = m.G1
	if A == 2 {
		goto b
	}
	c = l1
	f = l2
	g = l3
	o = k
	p = k
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	q = k
e:
	S = m.G1
	if S != 0 {
		goto f
	}
	if uint32(c) <= uint32(l0) {
		goto g
	}
	if uint32(f) <= uint32(c) {
		goto h
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[9]))))
	if U == 0 {
		l = c
		goto a
	}
	h = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(l0) {
		l = h
		goto a
	}
	r = 1
	s = h - r
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = *(*int32)(unsafe.Add(a, uint32(V<<2)+uint32(_consts[10])))
	if r < W {
		h = s
		goto i
	}
	l = h
a:
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = l
	j = t
	u = base.B2i32(t != X)
j:
	Y = m.G1
	if u|Y == 0 {
		goto k
	}
	Z = m.G1
	w = 0
	if base.B2i32(Z == w)|base.B2i32(q == w) != 0 {
		goto l
	}
	x = j
m:
	y = x
n:
	ac = m.G1
	if ac == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 20
	E = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = F
	f = G
	g = H
	o = J
	p = I
	goto c
p:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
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
	q = R
	goto e
f:
	d = o
	j = p
	u = l0
	goto j
g:
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b
	return c
k:
	if uint32(d) < uint32(f) {
		goto q
	}
	v = 0
r:
	y = v
	goto n
q:
	v = j
	goto r
l:
	m.StepsLeft = b - 1
	aa = Fn7071(m, d, f, g)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto p
	}
	x = aa
	goto m
o:
	n = d + y
	if uint32(n) <= uint32(c) {
		goto s
	}
	z = d
t:
	m.StepsLeft = b
	return z
s:
	z = n + (c-n)&-2
	goto t
}
func Fn1411(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, J, K, L, N, O, g, P, Q, R, S, c, x, y, z, T int32
	var U, V, W, X, Y, Z, d, aa, A, B, u, h, i, ab, C, e int32
	var D, ac, ad, j, ae, E, af, ag, k, F, G, H, v, l, ah, ai int32
	var n, aj, I, ak, al, am, o, an, ao, ap, aq, w, ar, as, p, q int32
	var r, s, at, au, av, aw, ax, ay, t, az, aA, aB int32
	f = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	x = f
	y = f
	z = f
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	d = f
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	u = x
	h = y
	i = z
h:
	ab = m.G1
	if i != 0 {
		goto i
	}
	C = 1
j:
	if C != 0 {
		goto k
	}
	v = u
	l = i
l:
	ah = m.G1
	if ah == 0 {
		goto m
	}
	n = v
n:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	al = m.G1
	if al == 0 {
		goto q
	}
	o = n
r:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	ap = m.G1
	if ap == 0 {
		goto u
	}
	w = c
v:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
b:
	m.StepsLeft = b
	return
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = P
	x = Q
	y = S
	z = R
	goto d
a:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 16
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
	d = Z
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = c + 8
	u = A
	h = B
	i = base.B2i32(A == B)
	goto h
i:
	C = ab
	goto j
k:
	e = u
	D = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = m.G1
	if ac == 0 {
		goto y
	}
	j = D
z:
	ae = m.G1
	E = 0
	if base.B2i32(ae == E)|base.B2i32(d == E) != 0 {
		goto A
	}
B:
	ag = m.G1
	if ag == 0 {
		goto C
	}
	G = e
	H = j
D:
	v = G
	l = H
	goto l
y:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = ad
	goto z
A:
	m.StepsLeft = b - 1
	Fn4483(m, j)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		p = c
		q = e
		r = j
		s = 0
		goto a
	}
	goto B
C:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = base.B2i32(h != k)
	if h != k {
		e = k
		D = F
		goto x
	}
	G = k
	H = F
	goto D
m:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+16))
	n = ai
	goto n
o:
	m.StepsLeft = b - 1
	Fn4483(m, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	ak = m.G1
	if ak == I {
		p = c
		q = n
		r = l
		s = I
		goto a
	}
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = am
	goto r
s:
	m.StepsLeft = b - 1
	Fn4483(m, o)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = c
		q = o
		r = l
		s = 2
		goto a
	}
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn4483(m, w)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		p = w
		q = o
		r = l
		s = 3
		goto a
	}
	goto b
	goto b
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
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
	af = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn1682(m, 16966666, d)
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
func Fn1992(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2021(m *base.Module, l0 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	g = base.B2i32(X == 0)
	goto q
r:
	if g != 0 {
		y = g
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ae = 18705640
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = af - j
	ag = 18705676
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	w = ah - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = w
	x = w
	goto w
y:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn2195(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = Fn1677(m, q, j)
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
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a2 = Fn1677(m, t, 72)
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
	Fn1657(m, t, k)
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
	bN = Fn1678(m, f, c, U)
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
	Fn1857(m, f, c)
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
	Fn1657(m, f, n)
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
func Fn2240(m *base.Module, l0 int32) {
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
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1657(m, g, e)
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
	Fn1657(m, g, c)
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
func Fn2305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, D, E, F, G, H, c, I, J, K, L, N, n, d, s, t int32
	var u, O, P, Q, R, S, T, U, o, V, W, v, X, p, e, f int32
	var Y, w, x, Z, aa, ab, j, k, l, ac, y, q, ad, ae, r, af int32
	var ag, z, ah, ai, A, g, aj, B, C, ak, al, am, an, ao, ap, h int32
	var aq, ar, as int32
	i = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	n = l0
	d = l1
	s = i
	t = i
	u = i
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	o = i
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	p = s
	e = t
	f = u
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	j = n
	k = p
	l = e
j:
	ac = m.G1
	y = 0
	if base.B2i32(ac == y)|base.B2i32(o == y) != 0 {
		goto k
	}
	r = j
l:
	af = m.G1
	if af == 0 {
		goto m
	}
n:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
p:
	ai = m.G1
	if ai != 0 {
		goto q
	}
	A = 2
r:
	g = A
a:
	aj = m.G1
	if aj == 0 {
		goto s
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
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = I
	d = N
	s = J
	t = K
	u = L
	goto d
b:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = C
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	W = m.G0
	v = W - 16
	m.G0 = v
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = base.B2i32(X != 172)
	e = 0
	f = v
	goto h
i:
	if p != 0 {
		g = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+388))
	if Z == 0 {
		g = e
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+201)))
	if aa != 0 {
		g = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = ab
	k = w
	l = 0
	goto j
k:
	q = 0
	m.StepsLeft = b - 1
	ad = Fn2285(m, k, 31, q, j, q)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		B = j
		C = q
		goto b
	}
	r = ad
	goto l
m:
	if r == 0 {
		g = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	goto n
o:
	m.StepsLeft = b - 1
	Fn1718(m, k, 16916844, f)
	a = m.M
	b = m.StepsLeft
	z = 1
	ah = m.G1
	if ah == z {
		B = r
		C = z
		goto b
	}
	goto p
q:
	A = l
	goto r
s:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
}
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Y = Fn1851(m, b, 118, o, d, o)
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
	Fn1841(m, b, r, l, 0)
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
func Fn2507(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, c, h, W, y, z, A, r, o, s, B, C, D, t, g int32
	var d, i, X, E, F, G, u, p, v, H, I, Y, Z, J, K, w int32
	var L, N, O, P, j, k, e, Q, R, x, S, T, U, V, l, n int32
	q = 0
	if l0 == q {
		goto f
	}
	f = l0
	c = q
	h = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch W - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto g
	default:
	case 76:
		goto h
	case 78, 137, 143:
		goto i
	case 82:
		goto j
	case 86:
		l = c
		n = h
		goto b
	case 119:
		goto k
	case 121, 133, 136:
		goto l
	case 122:
		goto m
	}
	l = c
	n = 1
b:
	m.StepsLeft = a
	return l | n
f:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return c | 7
h:
	m.StepsLeft = a
	return c | 6
k:
	m.StepsLeft = a
	return c | 4
j:
	m.StepsLeft = a
	return c | 2
i:
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if V != 0 {
		f = V
		goto d
	}
	l = c
	n = h
	goto b
m:
	r = *(*int32)(unsafe.Add(b, uint32(f)+20))
	o = *(*int32)(unsafe.Add(b, uint32(r)))
	if 2 <= o {
		goto n
	}
	x = h
o:
	if o&1 == 0 {
		l = c
		n = x
		goto b
	}
	S = c | x
	T = 0
	U = *(*int32)(unsafe.Add(b, uint32(r+o<<4-8)))
	if U != 0 {
		f = U
		c = S
		h = T
		goto d
	}
	l = S
	n = T
	goto b
g:
	m.StepsLeft = a - 1
	y = Fn2385(m, f)
	b = m.M
	a = m.StepsLeft
	if y == 66 {
		goto p
	}
	z = 7
q:
	if 66 < y {
		goto r
	}
	A = z
s:
	m.StepsLeft = a
	return A | c
p:
	z = 6
	goto q
r:
	A = 5
	goto s
n:
	s = r + 24
	B = h
	C = 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(s)))
	t = 0
	if D == t {
		goto u
	}
	g = D
	d = t
	i = t
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch X - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto v
	default:
	case 76:
		goto w
	case 78, 137, 143:
		goto x
	case 82:
		goto y
	case 86:
		j = d
		k = i
		goto c
	case 119:
		goto z
	case 121, 133, 136:
		goto A
	case 122:
		goto B
	}
	j = d
	k = 1
c:
	e = j | k
a:
	Q = e | B
	R = C + 2
	if R < o {
		s = s + 32
		B = Q
		C = R
		goto t
	}
	x = Q
	goto o
u:
	e = 0
	goto a
A:
	e = d | 7
	goto a
w:
	e = d | 6
	goto a
z:
	e = d | 4
	goto a
y:
	e = d | 2
	goto a
x:
	P = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if P != 0 {
		g = P
		goto e
	}
	j = d
	k = i
	goto c
B:
	u = *(*int32)(unsafe.Add(b, uint32(g)+20))
	p = *(*int32)(unsafe.Add(b, uint32(u)))
	if 2 <= p {
		goto C
	}
	w = i
D:
	if p&1 == 0 {
		j = d
		k = w
		goto c
	}
	L = d | w
	N = 0
	O = *(*int32)(unsafe.Add(b, uint32(u+p<<4-8)))
	if O != 0 {
		g = O
		d = L
		i = N
		goto e
	}
	j = L
	k = N
	goto c
v:
	m.StepsLeft = a - 1
	E = Fn2385(m, g)
	b = m.M
	a = m.StepsLeft
	if E == 66 {
		goto E
	}
	F = 7
F:
	if 66 < E {
		goto G
	}
	G = F
H:
	e = G | d
	goto a
E:
	F = 6
	goto F
G:
	G = 5
	goto H
C:
	v = u + 24
	H = i
	I = 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	Z = Fn2507(m, Y)
	b = m.M
	a = m.StepsLeft
	J = Z | H
	K = I + 2
	if K < p {
		v = v + 32
		H = J
		I = K
		goto I
	}
	w = J
	goto D
}
func Fn2645(m *base.Module, l0 int32, l1 int64) {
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
func Fn2687(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, as, at, au, av, aw, j, ax, ay, az, e, H, I, aA, aB, aC int32
	var aD, aE, aF, aG, x, aH, J, aI, k, l, aJ, K, aK, L, y, aL int32
	var aM, aN, aO, aP, n, aQ, aR, aS, aT, o, d, N, O, aU, aV, aW int32
	var aX, aY, aZ, a0, z, a1, a2, p, b, a3, a4, q, a5, P, a6, Q int32
	var a7, a8, a9, ba, bb, R, A, bc, bd, g, be, S, bf, bg, T, bh int32
	var U, bi, bj, V, bk, W, X, B, bl, bm, bn, bo, Y, Z, aa, bp int32
	var bq, br, bs, bt, bu, r, bv, bw, bx, s, by, C, bz, D, bA, bB int32
	var ab, h, bC, t, bD, bE, ac, bF, i, ad, ae, bG, af, bH, bI, bJ int32
	var bK, bL, ag, bM, f, bN, bO, bP, bQ, bR, bS, bT, ah, bU, bV, bW int32
	var ai, aj, E, bX, ak, bY, bZ, b0, b1, b2, b3, b4, b5, b6, al, b7 int32
	var b8, b9, am, ca, cb, cc, cd, ce, an, ao, ap, aq, cf, cg, ch, ci int32
	var cj, ck, u, cl, cm, cn int32
	var co, F, cp, v, cq, G, ar int64
	w = 0
	as = m.G1
	if as == 2 {
		goto h
	}
	e = l0
	H = w
	I = w
	F = 0
i:
	aA = m.G1
	if aA == 2 {
		goto j
	}
	x = w
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
	k = H
	l = I
m:
	aJ = m.G1
	if l != 0 {
		goto n
	}
	K = 1
o:
	if K != 0 {
		goto p
	}
	D = k
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	ab = D
s:
	h = ab
t:
	bC = m.G1
	if bC != 0 {
		goto u
	}
	t = base.B2i32(h == 0)
v:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto w
	}
	if t != 0 {
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	i = ac
	v = cp
	ad = base.B2i32(bF&144 == 0)
x:
	if ad != 0 {
		goto y
	}
	ae = 1
z:
	if ae != 0 {
		goto A
	}
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
c:
	ce = m.G1
	if ce == 0 {
		goto D
	}
b:
	m.StepsLeft = c
	return
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int64)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ax
	H = az
	I = ay
	F = co
	goto i
d:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aq
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = ar
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	m.StepsLeft = c
	return
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	x = aG
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(J)+16)))
	k = J
	l = base.B2i32(aI < 0)
	goto m
n:
	K = aJ
	goto o
p:
	aK = m.G1
	L = 0
	if base.B2i32(aK == L)|base.B2i32(x == L) != 0 {
		goto E
	}
	C = k
F:
	bz = m.G1
	if bz == 0 {
		h = C
		goto t
	}
	D = C
	goto q
E:
	y = 0
	aL = m.G1
	if aL == 2 {
		goto G
	}
	o = e
	d = 24
	N = y
	O = y
H:
	aU = m.G1
	if aU == 2 {
		goto I
	}
	z = y
J:
	a1 = m.G1
	if a1 == 0 {
		goto K
	}
	p = N
	b = O
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	q = o
N:
	a5 = m.G1
	if q != 0 {
		goto O
	}
	P = 1
P:
	if P != 0 {
		goto Q
	}
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
e:
	bb = m.G1
	if bb == 0 {
		goto T
	}
	A = q
U:
	bc = m.G1
	if bc == 0 {
		goto V
	}
	g = p
W:
	be = m.G1
	if g != 0 {
		goto X
	}
	S = 1
Y:
	if S != 0 {
		goto Z
	}
	V = g
aa:
	bk = m.G1
	if bk == 0 {
		goto ab
	}
	X = V
ac:
	B = X
ad:
	bl = m.G1
	if bl == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	by = m.G1
	if by == 1 {
		an = e
		ao = k
		ap = l
		ar = F
		aq = 0
		goto d
	}
	C = s
	goto F
G:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 16
	aP = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aQ
	d = aR
	N = aT
	O = aS
	goto H
f:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Z
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 16
	s = 0
	goto a
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = a0
	goto J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(0 < d)
	b = a2
	goto L
M:
	if p != 0 {
		A = o
		goto U
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	q = base.B2i32(a4&144 == 0)
	goto N
O:
	P = a5
	goto P
Q:
	a6 = m.G1
	Q = 0
	if base.B2i32(a6 == Q)|base.B2i32(z == Q) != 0 {
		goto af
	}
ag:
	a8 = m.G1
	if a8 == 0 {
		goto e
	}
	goto R
af:
	m.StepsLeft = c - 1
	Fn1723(m, b)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		Y = q
		Z = p
		aa = 0
		goto f
	}
	goto ag
S:
	ba = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ba)
	goto e
T:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	s = R
	goto a
V:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(d <= bd)
	goto W
X:
	S = be
	goto Y
Z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(z == 1) != 0 {
		goto ah
	}
	U = g
ai:
	bi = m.G1
	if bi == 0 {
		goto aj
	}
	V = U
	goto aa
ah:
	m.StepsLeft = c - 1
	bg = Fn1719(m, b, d, 0)
	a = m.M
	c = m.StepsLeft
	T = 1
	bh = m.G1
	if bh == T {
		Y = A
		Z = g
		aa = T
		goto f
	}
	U = bg
	goto ai
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = bj
	goto ad
ab:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = W
	goto ac
ae:
	bm = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if B == 0 {
		goto ak
	}
	if d != 0 {
		goto al
	}
am:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = bo
	goto a
ak:
	s = 0
	goto a
al:
	base.MemoryFill(m, B, int32(0), d)
	goto am
r:
	bB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ab = bB
	goto s
u:
	t = l
	goto v
w:
	i = e
	v = F
	ad = t
	goto x
y:
	ae = bD
	goto z
A:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(x == 1) != 0 {
		goto an
	}
ao:
	cb = m.G1
	if cb == 0 {
		goto c
	}
	goto B
an:
	af = 0
	bH = m.G1
	if bH == 2 {
		goto ap
	}
	f = i
	G = v
aq:
	bN = m.G1
	if bN == 2 {
		goto ar
	}
	ah = af
as:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto at
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	ai = base.B2i32(bW&144 == 0)
au:
	if ai != 0 {
		goto av
	}
	aj = 1
aw:
	E = 0
	bX = m.G1
	if base.B2i32(bX == E)|base.B2i32(ah == E) != 0 {
		goto ax
	}
	ak = E
ay:
	if ak != 0 {
		goto az
	}
aA:
	bZ = m.G1
	if bZ == 0 {
		goto aB
	}
g:
	am = 1
	ca = m.G1
	if ca == am {
		an = i
		ao = h
		ap = t
		ar = v
		aq = am
		goto d
	}
	goto ao
ap:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+4))
	f = bM
	G = cq
	goto aq
aC:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = f
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = G
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	goto g
ar:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ah = bT
	goto as
at:
	ai = af
	goto au
av:
	aj = bU
	goto aw
ax:
	ak = aj
	goto ay
az:
	m.StepsLeft = c - 1
	Fn1723(m, f)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto aC
	}
	goto aA
aB:
	b0 = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b0)
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	goto g
C:
	cd = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(cd)
	*(*int64)(unsafe.Add(a, uint32(i))) = v
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto b
}
func Fn2691(m *base.Module, l0 int32) {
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
	Fn1723(m, b)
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
	a6 = Fn1719(m, b, d, 0)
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
	Fn1723(m, g)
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
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2764(m, c)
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
func Fn2854(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[18]))))
	if h == o {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[19]))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[19]))))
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
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[20]))))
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
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[21]))))
	if j == q {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[19]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[19]))))
	if x != y {
		goto l
	}
m:
	e = e + 1
	goto j
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[19]))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[19]))))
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[22]))))
	if k == r {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[19]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[19]))))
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
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[23]))))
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
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[19]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[19]))))
	if B == C {
		goto t
	}
	m.StepsLeft = a
	return 0
}
func Fn2858(m *base.Module, l0 int32) {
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
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	f = base.B2i32(V == 0)
	goto l
m:
	if f != 0 {
		x = f
		goto s
	}
	X = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ac = 18705640
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = ad - k
	ae = 18705676
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	v = af - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = v
	w = v
	goto r
t:
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, h, X, c, Y, Z, aa, v, w, x, k, y, ab, z, l, ac int32
	var ad, ae, b, A, n, B, C, D, d, o, E, F, G, p, H, f int32
	var I, i, J, q, K, L, r, j, N, O, P, Q, R, S, af, T int32
	var e, ag, s, t, u, U, V, ah, g int32
	W = m.G0
	h = W - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if X == 0 {
		goto e
	}
f:
	m.G0 = h + 16
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if Z == 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	b = ae + c
	A = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	n = A & 255
	if 0 <= A {
		goto h
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	C = B & 255
	if 0 <= B {
		goto i
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= D {
		goto j
	}
	d = h + 8
	o = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= o {
		goto k
	}
	E = 255
	F = o & E
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	p = G & E
	if 0 <= G {
		goto l
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	f = (H&127 | F<<14) & 2080895
	if 0 <= H {
		goto m
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	i = (p<<14 | I&127) & 2080895
	if 0 <= I {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	q = J | f<<14
	K = base.I32_extend8_s(J)
	if 0 <= K {
		goto o
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	r = L&255 | i<<14
	j = i | f<<7
	if 0 <= L {
		goto p
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	O = N&255 | q<<14
	if 0 <= N {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	R = Q&255 | r<<14
	S = O & 2080895
	if 0 <= Q {
		goto r
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	T = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R<<8&532709120|(af|S<<(uint(T)%32))) | base.I64_extend_i32_u(int32(uint32(K)>>3)&T|j<<4)<<32
	e = 9
a:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = e
	t = ag & 2147483647
c:
	u = t
	U = s + c
s:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(u) >> (uint(V) % 32))
	ah = u & V
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ah)
	g = U
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(g)
	goto f
g:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if v < x {
		goto t
	}
	k = x
u:
	if k <= c {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	if ab != 0 {
		goto w
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(z)
	l = c + z
	if k <= l {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	g = c + 2
	goto b
t:
	k = v
	goto u
v:
	g = c
	goto b
w:
	g = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	g = l
	goto b
h:
	u = n
	U = c + 1
	goto s
i:
	s = 2
	t = n<<7&16256 | C
	goto c
j:
	s = 3
	t = C<<7&16256 | n<<14&2080768 | D
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o) & 255
	e = 1
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F<<7&16256 | p)
	e = 2
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(f | p<<7&16256)
	e = 3
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i | f<<7)
	e = 4
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(q|i<<7) | base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
	e = 5
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	e = 6
	goto a
q:
	P = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(O&-266354561|r<<(uint(P)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	e = P
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R&-266354561|S<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	e = 8
	goto a
}
func Fn3002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var u, j, v, k, e, f, D, l, n, o, p, E, w, x, F, b int32
	var y, q, z, r, g, h, G, d, s, t, H, A, I, B, C, i int32
	_, _ = D, G
	if l0 <= 127 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	B = 40
	if uint32(l0-66560) < uint32(B) {
		goto e
	}
	C = l0
f:
	i = C
a:
	m.StepsLeft = a
	return i
c:
	if uint32(l0-65) < 26 {
		goto g
	}
	u = l0
h:
	m.StepsLeft = a
	return u
g:
	u = l0 | 32
	goto h
d:
	j = 0
	v = -1
	k = 162
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(uint32(j+k) >> 1)
	f = int32(*(*uint16)(unsafe.Add(c, uint32(e<<2)+uint32(_consts[24]))))
	D = base.B2i32(uint32(l0) < uint32(f))
	if uint32(l0) < uint32(f) {
		goto j
	}
	l = e
k:
	if uint32(l0) < uint32(f) {
		goto l
	}
	n = k
m:
	if uint32(l0) < uint32(f) {
		goto n
	}
	o = e + 1
o:
	if o <= n {
		j = o
		v = l
		k = n
		goto i
	}
	p = l << 2
	E = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[25]))))
	w = int32(*(*uint16)(unsafe.Add(c, uint32(p)+uint32(_consts[24]))))
	if uint32(E+w) <= uint32(l0) {
		b = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[26]))))
	if x&(l0^w)&1 != 0 {
		b = l0
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(c, uint32(x&254)+uint32(_consts[27]))))
	b = (F + l0) & 65535
b:
	if l1 == 0 {
		i = b
		goto a
	}
	y = 0
	q = 125
	z = y
	r = y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = base.I32_div_s(q+r, int32(2))
	h = int32(*(*uint16)(unsafe.Add(c, uint32(g<<1)+uint32(_consts[28]))))
	G = base.B2i32(uint32(b<<3|7) < uint32(h))
	if uint32(b<<3|7) < uint32(h) {
		goto q
	}
	d = g
r:
	if uint32(b<<3|7) < uint32(h) {
		goto s
	}
	s = q
t:
	if uint32(b<<3|7) < uint32(h) {
		goto u
	}
	t = g + 1
v:
	if t <= s {
		q = s
		z = d
		r = t
		goto p
	}
	if l1 != 2 {
		goto w
	}
x:
	A = int32(*(*uint16)(unsafe.Add(c, uint32(d<<1)+uint32(_consts[28]))))
	if uint32(int32(uint32(A)>>3)+A&7) < uint32(b) {
		i = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[29]))))
	m.StepsLeft = a
	return I & 127
j:
	l = v
	goto k
l:
	n = e - 1
	goto m
n:
	o = j
	goto o
q:
	d = z
	goto r
s:
	s = g - 1
	goto t
u:
	t = r
	goto v
w:
	H = int32(*(*int8)(unsafe.Add(c, uint32(d)+uint32(_consts[29]))))
	if H < 0 {
		i = b
		goto a
	}
	goto x
e:
	C = l0 + B
	goto f
}
func Fn3007(m *base.Module, l0 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[13]))
	h = base.B2i32(X == 0)
	goto o
p:
	if h != 0 {
		A = h
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ae = 18705640
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = af - n
	ag = 18705676
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	y = ah - 1
	*(*int32)(unsafe.Add(a, _consts[17])) = y
	z = y
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn3103(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = Fn3092(m, j, k)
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
func Fn3110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, _consts[30]))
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
	ar = Fn3032(m, d, l)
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	aw = Fn8556(m, av)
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
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	R = x + 8
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	aS = Fn8557(m, aR)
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
	aW = Fn8738(m, s, 3281, t, u, v)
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
	bb = Fn6054(m, c, e, z)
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
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 1721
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
	aH = Fn4469(m, j)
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
	aK = Fn4122(m)
	a = m.M
	c = m.StepsLeft
	v = aK
	goto E
F:
	m.StepsLeft = c - 1
	aM = Fn8096(m, i, q, u, r, 0, v)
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
func Fn3208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn6748(m, k, g)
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
func Fn3258(m *base.Module, l0 int64) int32 {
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
		J = *(*int32)(unsafe.Add(a, _consts[1]))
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
	L = Fn3221(m, f, 2, o)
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
func Fn3319(m *base.Module, l0 int32) int32 {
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
func Fn3468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, ad, ae, af, ag, D, ah, ai, u, E, aj, ak, al, am, an int32
	var ao, ap, F, aq, c, G, ar, as, at, e, l, H, au, f, I, av int32
	var aw, v, w, ax, J, n, ay, az, aA, aB, aC, h, aD, aE, aF, aG int32
	var aH, g, o, K, L, N, aI, aJ, aK, aL, aM, aN, aO, x, aP, aQ int32
	var d, O, i, p, q, aR, P, aS, aT, j, aU, y, aV, z, r, aW int32
	var aX, Q, s, R, aY, A, aZ, a0, B, a1, S, T, U, a2, V, W int32
	var X, a3, a4, a5, a6, a7, a8, k, a9, ba, bb, Y, bc, Z, bd, aa int32
	var C, be, bf, bg, bh, bi, bj, bk, ab, bl, bm, bn int32
	var bo float64
	t = 0
	ac = m.G1
	if ac == 2 {
		goto h
	}
	u = l0
	E = t
i:
	aj = m.G1
	if aj == 2 {
		goto j
	}
	F = t
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	e = u
	l = E
	H = t
m:
	au = m.G1
	if au == 0 {
		goto n
	}
	w = l
o:
	ax = m.G1
	J = 0
	if base.B2i32(ax == J)|base.B2i32(F == J) != 0 {
		goto p
	}
	Z = e
q:
	bd = m.G1
	if bd != 0 {
		goto r
	}
	aa = base.B2i32(Z != 0)
s:
	C = aa
b:
	be = m.G1
	if be == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+4))
	u = ah
	E = ai
	goto i
u:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = w
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	m.StepsLeft = b
	return 0
j:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = ap
	goto k
l:
	c = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if c&1 != 0 {
		goto c
	}
	G = c & 2
	if c == 0 {
		goto d
	}
	if G != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ar&31 - 4 {
	case 0:
		goto v
	default:
	case 6:
		goto c
	case 11:
		goto w
	}
d:
	at = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	e = c
	l = at & 32
	H = G
	goto m
w:
	as = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return base.B2i32(as == 1)
v:
	bo = *(*float64)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return base.F64_eq(bo, float64(0))
c:
	m.StepsLeft = b
	return base.B2i32(c == 1)
n:
	if l != 0 {
		v = l
		goto e
	}
	f = 0
	if base.B2i32(H == f) == base.B2i32(e == f) {
		C = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	av = *(*int32)(unsafe.Add(a, _consts[32]))
	if I == av {
		v = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[33]))
	if aw == I {
		C = f
		goto b
	}
	v = f
e:
	w = v
	goto o
p:
	n = 0
	ay = m.G1
	if ay == 2 {
		goto x
	}
	g = e
	o = 1
	K = n
	L = n
	N = n
y:
	aI = m.G1
	if aI == 2 {
		goto z
	}
	x = n
A:
	aP = m.G1
	if aP == 0 {
		goto B
	}
	i = K
	p = L
	q = N
C:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(x == P) != 0 {
		goto D
	}
	j = p
E:
	aU = m.G1
	if aU != 0 {
		goto F
	}
	y = base.B2i32(j == 0)
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	R = j
I:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(x == 1) != 0 {
		goto J
	}
	B = g
K:
	a1 = m.G1
	if a1 != 0 {
		goto L
	}
	if B&-3 != 0 {
		goto M
	}
	S = 0
N:
	T = S
O:
	U = T
P:
	a2 = m.G1
	if a2 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G1
	if bc == 1 {
		goto u
	}
	Z = Y
	goto q
x:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = aD
	o = aH
	K = aE
	L = aF
	N = aG
	goto y
g:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = X
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	Y = 0
	goto f
z:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	x = aO
	goto A
B:
	aQ = m.G0
	d = aQ - 32
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 303130
	i = d
	p = O
	q = d + 8
	goto C
D:
	m.StepsLeft = b - 1
	aS = Fn8593(m, p, g, 140, q)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		V = p
		W = q
		X = 0
		goto g
	}
	j = aS
	goto E
F:
	y = q
	goto G
H:
	if y != 0 {
		s = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if z == 0 {
		s = z
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aW&15 != 1 {
		s = r
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aX != 3383 {
		s = r
		goto a
	}
	if g == o {
		goto R
	}
	Q = 0
S:
	U = Q
	goto P
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	R = s
	goto I
R:
	Q = 6
	goto S
J:
	A = 1
	m.StepsLeft = b - 1
	aZ = Fn8594(m, g, 140, A, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == A {
		V = R
		W = y
		X = A
		goto g
	}
	B = aZ
	goto K
L:
	T = B
	goto O
M:
	S = 6
	goto N
Q:
	m.G0 = i + 32
	Y = U
	goto f
r:
	aa = w
	goto s
t:
	m.StepsLeft = b
	return C
}
func Fn3483(m *base.Module, l0 int32) int32 {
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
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
	au = *(*int32)(unsafe.Add(a, _consts[32]))
	if G == au {
		t = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[33]))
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aR = Fn8593(m, o, f, 140, p)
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
	if aW != 3383 {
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
	aY = Fn8594(m, f, 140, y, h)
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
func Fn3485(m *base.Module, l0 int32) int32 {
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
	aj = Fn5850(m, c)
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
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	aF = *(*int32)(unsafe.Add(a, _consts[34]))
	i = E
	j = aF
	t = s
	goto H
I:
	m.StepsLeft = b - 1
	aH = Fn4431(m, i, j, 4, 20)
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
	Fn8400(m, d)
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
func Fn3632(m *base.Module, l0 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn8557(m, bn)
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
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn8574(m, br)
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
	bu = Fn7914(m, u)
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
	W = 1953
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
	bP = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	X = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn3812(m, x, T, U, V, W, X)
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
	cp = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	cq = Fn4548(m, 24)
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
	ct = Fn4432(m, n, 8199, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn4431(m, E, D, 7, 24)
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
	cC = Fn4506(m, 0, 4)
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
	cR = Fn6396(m)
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
	am = 1965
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
	dh = Fn6382(m, am, an, aZ, -1)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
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
	dm = Fn8753(m, 4720, aq, s, ar)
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
func Fn3635(m *base.Module, l0 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bo = Fn8557(m, bn)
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
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn8574(m, br)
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
	bu = Fn7914(m, u)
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
	W = 1953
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
	bP = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	X = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn3812(m, x, T, U, V, W, X)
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
	cp = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	cq = Fn4548(m, 24)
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
	ct = Fn4432(m, n, 8199, 24)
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
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	E = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	cy = Fn4431(m, E, D, 7, 24)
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
	cC = Fn4506(m, 0, 4)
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
	cR = Fn6396(m)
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
	am = 1968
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
	dh = Fn6382(m, am, an, aZ, -1)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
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
	dm = Fn8753(m, 4720, aq, s, ar)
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
func Fn3662(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bh, bi, bj, bk, bl, S, bm, bn, bo, i, aC, T, bp, bq, br int32
	var bs, bt, bu, bv, j, bw, bx, aD, U, aE, by, bz, u, bA, bB, V int32
	var aF, bC, aG, bD, bE, v, aH, aI, bF, aJ, w, W, bG, aK, k, bH int32
	var bI, bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, x, X, Y, Z, aa int32
	var aL, bS, bT, bU, bV, bW, bX, bY, aM, bZ, b0, ab, b1, aN, b2, b3 int32
	var aO, b4, b5, b6, b7, b8, b9, ca, e, cb, cc, cd, aP, ce, ac, cf int32
	var l, ad, y, cg, f, ch, ci, cj, ck, cl, n, cm, cn, co, cp, cq int32
	var aQ, aR, aS, ae, z, cr, cs, ct, cu, cv, cw, cx, A, cy, cz, aT int32
	var cA, cB, o, B, C, cC, aU, cD, aV, cE, cF, af, cG, D, cH, aW int32
	var E, cI, cJ, aX, cK, p, cL, aY, aZ, ag, ah, cM, cN, cO, a0, cP int32
	var a1, cQ, ai, aj, ak, al, cR, cS, cT, cU, cV, cW, q, cX, cY, cZ int32
	var a2, a3, c0, r, c1, F, c2, c3, c4, c5, c6, G, c7, c8, c9, da int32
	var am, an, ao, ap, db, dc, dd, de, df, dg, dh, di, a4, a5, dj, dk int32
	var s, dl, dm, dn, do, dp, dq, dr, H, ds, dt, du, a6, dv, aq, dw int32
	var I, dx, dy, dz, dA, dB, g, dC, dD, dE, dF, dG, dH, ar, J, as int32
	var K, at, a7, dI, dJ, dK, dL, dM, dN, dO, au, dP, dQ, c, av, L int32
	var aw, t, dR, a8, ax, dS, a9, ba, dT, dU, ay, dV, bb, az, aA, dW int32
	var dX, bc, dY, dZ, bd, be, bf, bg, d0, d1, d2, d3, d4, d5, h, d6 int32
	var d7, d8, d9, ea, N, O, P, Q, eb, ec, ed, ee, ef, eg, aB, eh int32
	var ei, ej int32
	_ = dX
	R = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	i = l0
	aC = R
	T = R
i:
	bp = m.G1
	if bp == 2 {
		goto j
	}
	j = R
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	u = aC
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	w = u
	W = T
o:
	bG = m.G1
	aK = 0
	if base.B2i32(bG == aK)|base.B2i32(j == aK) != 0 {
		goto p
	}
	ac = i
q:
	cf = m.G1
	if cf == 0 {
		goto r
	}
	l = ac
	ad = w
	y = W
s:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	r = ad
u:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	aq = y
w:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto x
	}
y:
	ea = m.G1
	if ea == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	bn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = bm
	aC = bo
	T = bn
	goto i
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = Q
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = N
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = P
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	m.StepsLeft = b
	return 0
j:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	j = bv
	goto k
l:
	bx = m.G0
	aD = 16
	U = bx - aD
	m.G0 = U
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aE
	by = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bz = Fn8557(m, by)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aD
	u = base.B2i32(bz != 0)
	goto m
n:
	if u != 0 {
		l = i
		ad = u
		y = T
		goto s
	}
	bB = m.G0
	V = bB - 16
	m.G0 = V
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aF
	bC = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn8574(m, bC)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto A
	}
	v = 0
B:
	m.G0 = V + 16
	aH = 0
	aI = base.B2i32(v&1 == aH)
	if aI == aH {
		goto C
	}
	m.StepsLeft = b - 1
	bF = Fn7914(m, v)
	a = m.M
	b = m.StepsLeft
	aJ = bF
D:
	w = aJ
	W = aI
	goto o
A:
	bD = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+32)))
	v = bE
	goto B
C:
	aJ = v<<8 | 14
	goto D
p:
	k = 0
	bH = m.G1
	if bH == 2 {
		goto E
	}
	x = i
	X = w
	Y = k
	Z = k
	aa = k
	aL = k
F:
	bS = m.G1
	if bS == 2 {
		goto G
	}
	aM = k
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ab = aL
J:
	b1 = m.G1
	aN = 0
	if base.B2i32(b1 == aN)|base.B2i32(aM == aN) != 0 {
		goto K
	}
	aO = x
L:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ce = m.G1
	if ce == 1 {
		N = i
		O = w
		P = W
		Q = 0
		goto a
	}
	ac = aP
	goto q
E:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = bM
	X = bN
	Y = bO
	Z = bP
	aa = bQ
	aL = bR
	goto F
N:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	aP = 0
	goto c
G:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aM = bY
	goto H
I:
	m.StepsLeft = b - 1
	b0 = Fn4113(m)
	a = m.M
	b = m.StepsLeft
	ab = b0
	goto J
K:
	m.StepsLeft = b - 1
	b2 = Fn3812(m, x, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto N
	}
	aO = b2
	goto L
M:
	aP = aO
	goto c
r:
	m.StepsLeft = b
	return ac
t:
	f = 0
	ch = m.G1
	if ch == 2 {
		goto O
	}
	aQ = f
	aR = f
	aS = f
	ae = f
	z = f
P:
	cr = m.G1
	if cr == 2 {
		goto Q
	}
	A = f
R:
	cy = m.G1
	if cy == 0 {
		goto S
	}
	o = aQ
	B = aR
	C = aS
T:
	cC = m.G1
	if B != 0 {
		goto U
	}
	aU = 1
V:
	if aU != 0 {
		goto W
	}
	D = o
X:
	cH = m.G1
	if cH == 0 {
		goto Y
	}
	E = B
Z:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(A == 1) != 0 {
		goto aa
	}
	p = D
ab:
	cL = m.G1
	if cL == 0 {
		goto ac
	}
	ag = E
	ah = z
ad:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(A == 2) != 0 {
		goto ae
	}
	a0 = ae
af:
	cP = m.G1
	if cP == 0 {
		goto ag
	}
ah:
	a1 = p
ai:
	cQ = m.G1
	if cQ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = 1
	c0 = m.G1
	if c0 == a3 {
		N = l
		O = ad
		P = y
		Q = a3
		goto a
	}
	r = a2
	goto u
O:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 20
	cl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	co = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aQ = cm
	aR = cn
	aS = co
	ae = cq
	z = cp
	goto P
b:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = al
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	a2 = 0
	goto d
Q:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	A = cx
	goto R
S:
	cz = m.G0
	aT = cz - 16
	m.G0 = aT
	cA = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	cB = Fn4548(m, 24)
	a = m.M
	b = m.StepsLeft
	o = cA
	B = base.B2i32(cB == 0)
	C = aT
	goto T
U:
	aU = cC
	goto V
W:
	cD = m.G1
	aV = 0
	if base.B2i32(cD == aV)|base.B2i32(A == aV) != 0 {
		goto ak
	}
	af = o
al:
	cG = m.G1
	if cG == 0 {
		a1 = af
		goto ai
	}
	D = af
	goto X
ak:
	m.StepsLeft = b - 1
	cE = Fn4432(m, o, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ai = o
		aj = B
		ak = z
		al = 0
		goto b
	}
	af = cE
	goto al
Y:
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW
	E = aW
	goto Z
aa:
	m.StepsLeft = b - 1
	cJ = Fn4431(m, E, D, 7, 24)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cK = m.G1
	if cK == aX {
		ai = D
		aj = E
		ak = z
		al = aX
		goto b
	}
	p = cJ
	goto ab
ac:
	aY = p + 20
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = p + 12
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	ag = aY
	ah = aZ
	goto ad
ae:
	m.StepsLeft = b - 1
	cN = Fn4506(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		ai = p
		aj = ag
		ak = ah
		al = 2
		goto b
	}
	a0 = cN
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0
	goto ah
aj:
	m.G0 = C + 16
	a2 = a1
	goto d
v:
	F = 0
	c2 = m.G1
	if c2 == 2 {
		goto am
	}
	am = r
	an = F
	ao = F
	ap = F
an:
	db = m.G1
	dc = m.G1
	if dc == 2 {
		goto ao
	}
	a4 = F
ap:
	if base.B2i32(db == 0)|base.B2i32(a4 == 0) != 0 {
		goto aq
	}
	s = ap
ar:
	dl = m.G1
	if dl == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dv = m.G1
	if dv == 1 {
		N = l
		O = r
		P = y
		Q = 2
		goto a
	}
	aq = a6
	goto w
am:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = c7
	an = c8
	ao = c9
	ap = da
	goto an
at:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a5
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ap
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	a6 = 0
	goto e
ao:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a4 = di
	goto ap
aq:
	a5 = 0
	m.StepsLeft = b - 1
	dj = Fn4432(m, a5, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto at
	}
	s = dj
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = ao
	*(*int32)(unsafe.Add(a, uint32(s+8))) = an
	*(*int32)(unsafe.Add(a, uint32(s+4))) = am
	a6 = s
	goto e
x:
	I = 0
	dx = m.G1
	if dx == 2 {
		goto au
	}
	ar = l
	J = 3169
	as = I
	K = 2009
	at = aq
	a7 = I
av:
	dI = m.G1
	if dI == 2 {
		goto aw
	}
	au = I
ax:
	dP = m.G1
	if dP == 0 {
		goto ay
	}
	L = ar
	aw = as
	t = a7
az:
	dR = m.G1
	if L != 0 {
		goto aA
	}
	a8 = 1
aB:
	ax = 0
	dS = m.G1
	if base.B2i32(dS == ax)|base.B2i32(au == ax) != 0 {
		goto aC
	}
	a9 = ax
aD:
	if a9 != 0 {
		goto aE
	}
	ay = aw
aF:
	dV = m.G1
	if dV == 0 {
		goto aG
	}
	az = L
	aA = J
aH:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(au == 1) != 0 {
		goto aI
	}
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d9 = m.G1
	if d9 == 1 {
		N = l
		O = r
		P = aq
		Q = 3
		goto a
	}
	goto y
au:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 24
	dB = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ar = dC
	J = dD
	as = dE
	K = dF
	at = dG
	a7 = dH
	goto av
g:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bg
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	goto f
aw:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	au = dO
	goto ax
ay:
	dQ = m.G0
	c = dQ - 32
	m.G0 = c
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	L = base.B2i32(K == av)
	aw = av
	t = c
	goto az
aA:
	a8 = dR
	goto aB
aC:
	a9 = a8
	goto aD
aE:
	ba = 0
	m.StepsLeft = b - 1
	dT = Fn6382(m, K, at, ba, -1)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		bd = L
		be = J
		bf = aw
		bg = ba
		goto g
	}
	ay = dT
	goto aF
aG:
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = bb
	az = t + 8
	aA = bb
	goto aH
aI:
	m.StepsLeft = b - 1
	dX = Fn8753(m, 4720, az, ay, aA)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dY = m.G1
	if dY == bc {
		bd = az
		be = aA
		bf = ay
		bg = bc
		goto g
	}
	goto aJ
aK:
	m.G0 = t + 32
	goto f
z:
	m.StepsLeft = b
	return r
}
func Fn3837(m *base.Module, l0 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[35]))
	av = m.G0
	K = 16
	p = av - K
	m.G0 = p
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	ax = Fn8556(m, aw)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + K
	ay = *(*int32)(unsafe.Add(a, _consts[36]))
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
	k = 17959472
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
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = R
	aT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+328)))
	w = aV
	x = v
	goto A
B:
	m.StepsLeft = b - 1
	aX = Fn4443(m, w, t, u, k)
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
	be = Fn3814(m, c, d, q, X, X, 2148, 2, r)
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
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn8467(m, n)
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
	bB = Fn8470(m, n, A, B)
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
func Fn4211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	k = 17961296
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
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	aF = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	w = aH
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4443(m, w, t, u, k)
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
	a0 = Fn4212(m, c, c, e, q)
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn4436(m, n, A)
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
func Fn4234(m *base.Module, l0 int32, l1 int32) {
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
	Fn9834(m, az)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn9834(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9834(m, d)
	a = m.M
	b = m.StepsLeft
	g = ay
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn9677(m, g)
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
	Fn9834(m, D)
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
	Fn9834(m, aT)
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
	aW = *(*int32)(unsafe.Add(a, _consts[38]))
	n = aW
	goto s
t:
	aY = m.G1
	if aY == 2 {
		goto L
	}
	i = n
	o = 16825499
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
	bd = Fn4061(m, i, o)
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
	Fn4091(m, q)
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
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, z, A, B, C, D, f, E, F, G, H, l, g, h, u, I int32
	var J, K, L, N, O, P, i, Q, R, c, S, d, j, T, v, U int32
	var w, V, W, x, X, n, Y, Z, e, aa, o, ab, ac, y, ad, ae int32
	var p, af, ag, ah, ai, q, r, s, aj, ak, al, am, an, ao, k, ap int32
	var aq, ar int32
	_ = ag
	t = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	l = l0
	g = l1
	h = l2
	u = t
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	i = t
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	d = l
	j = u
g:
	T = m.G1
	if d != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
	n = d
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	e = h
m:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	y = n
o:
	ad = m.G1
	if ad == 0 {
		goto p
	}
	p = y
q:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(i == 2) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	m.StepsLeft = b
	return
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = E
	g = H
	h = F
	u = G
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
	m.StepsLeft = b
	return
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
	goto e
f:
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	S = *(*int32)(unsafe.Add(a, _consts[39]))
	d = base.B2i32(base.B2i32(S != 0) == 0)
	j = c
	goto g
h:
	v = T
	goto i
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(i == w) != 0 {
		goto u
	}
	x = d
v:
	X = m.G1
	if X == 0 {
		goto w
	}
	n = x
	goto k
u:
	m.StepsLeft = b - 1
	V = Fn8074(m, 2498, j)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		q = d
		r = h
		s = 0
		goto a
	}
	x = V
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	e = Z
	goto m
n:
	o = 1
	m.StepsLeft = b - 1
	ab = Fn9797(m, 16986356, 8, o, e)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == o {
		q = n
		r = e
		s = o
		goto a
	}
	y = ab
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = ae
	goto q
r:
	m.StepsLeft = b - 1
	ag = Fn9645(m, e, g, p)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		q = p
		r = e
		s = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, c, G, H, I, J, K, i, j, d, q int32
	var r, L, N, O, P, Q, R, S, k, T, U, l, s, V, n, t int32
	var g, W, X, h, Y, u, v, Z, aa, o, ab, ac, ad, ae, p, af int32
	var ag, w, ah, x, ai, y, z, A, aj, ak, al, am, an, ao, e, ap int32
	var aq, ar int32
	f = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	i = l0
	j = l1
	d = l2
	q = f
	r = f
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	k = f
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	n = q
	t = f
	g = r
g:
	W = m.G1
	if W == 0 {
		goto h
	}
	h = i
i:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(k == u) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	o = h
m:
	ab = m.G1
	if ab == 0 {
		goto n
	}
	p = g
o:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	x = d
q:
	ai = m.G1
	if ai == 0 {
		goto r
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
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = G
	j = H
	d = I
	q = K
	r = J
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = A
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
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
	U = m.G0
	l = U - 16
	m.G0 = l
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+60))))
	n = l
	t = base.B2i32(V&2 == 0)
	g = s
	goto g
h:
	if t != 0 {
		o = i
		goto m
	}
	X = *(*int32)(unsafe.Add(a, _consts[41]))
	h = X
	goto i
j:
	v = 0
	m.StepsLeft = b - 1
	Fn3962(m, h, 16909307, v)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		y = h
		z = g
		A = v
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+328)))
	p = ae
	goto o
p:
	m.StepsLeft = b - 1
	ag = Fn4440(m, p, o, 0, j, d, 24)
	a = m.M
	b = m.StepsLeft
	w = 1
	ah = m.G1
	if ah == w {
		y = o
		z = p
		A = w
		goto a
	}
	x = ag
	goto q
r:
	m.G0 = n + 16
	m.StepsLeft = b
	return x
}
func Fn4532(m *base.Module) {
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
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	az = *(*int32)(unsafe.Add(a, _consts[42]))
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
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	if J != 0 {
		k = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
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
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	if S != 0 {
		t = S
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn9054(m, u, n, j)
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
	X = *(*int32)(unsafe.Add(a, _consts[42]))
	if X != 0 {
		c = X
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[8]))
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
	bf = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[44]))
	aa = bj + 616
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bk != 0 {
		ab = aa
		goto y
	}
	goto w
x:
	bl = *(*int32)(unsafe.Add(a, _consts[44]))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+328)))
	ac = bn
	goto z
C:
	m.StepsLeft = b - 1
	Fn4466(m, x)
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
	bs = *(*int32)(unsafe.Add(a, _consts[42]))
	if bs == 0 {
		goto S
	}
T:
	m.G0 = e + 16
	goto F
S:
	p = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, E, F, G, H, g, I, J, p, q, K, L, N, O, P int32
	var Q, R, r, S, T, h, i, s, j, t, U, c, V, d, W, X int32
	var u, Y, Z, aa, ab, v, ac, w, ad, k, e, l, x, ae, af, y int32
	var ag, ah, z, A, ai, aj, ak, al, am, an, ao, n, ap, aq, ar int32
	var as, B, at, au, C, f int64
	o = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	p = l0
	q = o
	B = 0
c:
	K = m.G1
	if K == 2 {
		goto d
	}
	r = o
e:
	S = m.G1
	if S == 0 {
		goto f
	}
	e = p
	l = q
	f = B
g:
	x = 1
	ae = m.G1
	if ae|e == 0 {
		A = base.I32_wrap_i64(f)<<(uint(x)%32) | x
		goto h
	}
	af = m.G1
	y = 0
	if base.B2i32(af == y)|base.B2i32(r == y) != 0 {
		goto i
	}
	z = e
j:
	A = z
h:
	ai = m.G1
	if ai == 0 {
		goto k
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
	as = *(*int64)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = I
	q = J
	B = as
	goto c
l:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = f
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
	r = R
	goto e
f:
	T = m.G0
	h = T - 16
	m.G0 = h
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	if s == i {
		goto m
	}
	c = s
n:
	if c != 0 {
		goto o
	}
p:
	d = c
a:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if W == 1 {
		goto q
	}
r:
	if d == 0 {
		goto s
	}
	v = d + 328
t:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ac
u:
	k = w
v:
	at = *(*int64)(unsafe.Add(a, uint32(k+744)))
	au = *(*int64)(unsafe.Add(a, uint32(k+720)))
	C = at + au
	e = base.B2i32(1073741823 < uint64(C))
	l = h
	f = C
	goto g
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c+328)))
	k = ad
	goto v
m:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	if j == 0 {
		d = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if t == 0 {
		d = i
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(t+12)))
	c = U
	goto n
o:
	V = *(*int32)(unsafe.Add(a, _consts[45]))
	if V == 0 {
		goto w
	}
	goto p
q:
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	u = X + 616
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if Y != 0 {
		v = u
		goto t
	}
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+32)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+328)))
	w = ab
	goto u
i:
	m.StepsLeft = b - 1
	ag = Fn3257(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto l
	}
	z = ag
	goto j
k:
	m.G0 = l + 16
	m.StepsLeft = b
	return A
}
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7533(m, b)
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
	Fn4436(m, b, d)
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
	Fn4072(m, b)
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
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn8748(m, 2, k)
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
	Fn7533(m, d)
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
	Fn4072(m, d)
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
func Fn4882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn8748(m, 2, k)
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
	Fn7533(m, c)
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
	Fn4072(m, c)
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
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = Fn4728(m, i, f, p)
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
	aj = Fn3092(m, g, s)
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
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if d == q {
		i = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O != 45 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, _consts[47]))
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
	P = *(*int32)(unsafe.Add(a, _consts[47]))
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
	T = Fn4994(m, f, k, l, d)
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
func Fn5081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, S, T, U, V, W, g, X, Y, Z, aa, c, d, e, q, ab int32
	var ac, ad, ae, af, ag, ah, h, ai, aj, ak, B, f, C, D, al, E int32
	var am, F, an, ao, r, ap, G, aq, ar, H, i, as, at, j, k, au int32
	var av, aw, ax, ay, az, l, aA, aB, aC, aD, n, s, t, u, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, I, J, aM, aN, K, aO, aP, aQ, aR, aS int32
	var aT, aU, o, aV, aW, aX, L, N, aY, O, aZ, v, P, Q, a0, R int32
	var a1, a2, w, x, y, z, a3, a4, a5, a6, a7, a8, p, a9, ba, bb int32
	A = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	c = l0
	d = l1
	e = l2
	q = A
d:
	ab = m.G1
	if ab == 2 {
		goto e
	}
	h = A
f:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto g
	}
	ak = m.G0
	B = ak - 16
	m.G0 = B
	f = B
	C = base.B2i32(2 <= uint32(c))
h:
	if C != 0 {
		goto i
	}
	D = 1
j:
	if D != 0 {
		goto k
	}
	v = c
	P = d
	Q = e
l:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(h == 2) != 0 {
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
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = X
	d = aa
	e = Y
	q = Z
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = z
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 16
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
	f = q
	C = q
	goto h
i:
	D = ai
	goto j
k:
	al = m.G1
	if c != 0 {
		goto p
	}
	E = 1
q:
	if E != 0 {
		goto r
	}
	G = c
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	H = G
u:
	i = H
v:
	as = m.G1
	if as == 0 {
		goto w
	}
	j = d
	k = e
x:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	O = i
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	v = O
	P = j
	Q = k
	goto l
p:
	E = al
	goto q
r:
	am = m.G1
	F = 0
	if base.B2i32(am == F)|base.B2i32(h == F) != 0 {
		goto B
	}
	r = c
C:
	ap = m.G1
	if ap == 0 {
		i = r
		goto v
	}
	G = r
	goto s
B:
	m.StepsLeft = b - 1
	an = Fn6616(m)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		w = c
		x = d
		y = e
		z = 0
		goto a
	}
	r = an
	goto C
t:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ar
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	j = at
	k = f + 12
	goto x
y:
	av = m.G1
	if av == 2 {
		goto D
	}
	n = i
	s = j
	t = 1
	u = k
E:
	aE = m.G1
	aF = m.G1
	if aF == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(aE == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	K = n
I:
	aO = m.G1
	if aO == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = 1
	aY = m.G1
	if aY == N {
		w = i
		x = j
		y = k
		z = N
		goto a
	}
	O = L
	goto z
D:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aA
	s = aB
	t = aC
	u = aD
	goto E
K:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	L = 0
	goto b
F:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	I = aL
	goto G
H:
	J = 1
	m.StepsLeft = b - 1
	aM = Fn8618(m, n, s, t, u, J)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == J {
		goto K
	}
	K = aM
	goto I
J:
	L = K
	goto b
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
m:
	R = 1
	m.StepsLeft = b - 1
	Fn8570(m, v, 0, R)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == R {
		w = v
		x = P
		y = Q
		z = 2
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, _consts[49]))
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
	y = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8583(m, 16845135, 2, ag)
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
	bn = Fn8745(m, z, n, u, v, o, o, o, o)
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
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	J = at
	goto U
V:
	m.StepsLeft = b - 1
	Fn8824(m, J, I)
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
func Fn5552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, f, ag, ah, ai, s, H, t, aj, ak, al int32
	var am, an, ao, ap, g, aq, ar, I, J, K, as, u, e, d, L, at int32
	var au, h, av, N, aw, ax, i, ay, az, aA, j, aB, aC, aD, aE, aF int32
	var k, aG, aH, aI, O, P, Q, aJ, aK, aL, aM, aN, aO, aP, v, aQ int32
	var aR, w, R, aS, l, n, x, aT, S, aU, aV, c, aW, y, aX, aY int32
	var aZ, T, a0, a1, U, V, W, a2, a3, a4, a5, a6, a7, o, a8, a9 int32
	var ba, X, Y, bb, p, bc, bd, be, bf, bg, bh, bi, bj, z, bk, bl int32
	var bm, bn, bo, bp, bq, br, Z, bs, bt, bu, bv, bw, bx, by, aa, bz int32
	var bA, bB, bC, bD, bE, bF, A, B, C, bG, bH, bI, bJ, bK, bL, q int32
	var bM, bN, bO int32
	var bP, D, bQ, r, bR, E, F float64
	G = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = l0
	H = l1
	t = l2
	D = float64(0)
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	g = G
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	u = s
	e = H
	d = t
	L = G
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	h = u
m:
	av = m.G1
	N = 0
	if base.B2i32(av == N)|base.B2i32(g == N) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	i = h
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	r = D
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	p = d
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	bF = m.G1
	if bF == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*float64)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = ag
	H = ai
	t = ah
	D = bP
	goto g
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = C
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(q)+12)) = F
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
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
	g = ap
	goto i
j:
	ar = m.G0
	I = ar - 16
	m.G0 = I
	J = (t-1)&-8 + 8
	K = *(*int32)(unsafe.Add(a, uint32(s - -64)))
	as = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = K
	e = I
	d = J
	L = base.B2i32(uint32(J) < uint32(as))
	goto k
l:
	if L != 0 {
		i = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	h = au
	goto m
n:
	m.StepsLeft = b - 1
	Fn3962(m, h, 16890561, e)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = h
		B = d
		F = D
		C = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*float64)(unsafe.Add(a, uint32(d+az)))
	r = bQ
	goto s
t:
	j = 0
	aB = m.G1
	if aB == 2 {
		goto y
	}
	E = r
	O = j
	P = j
	Q = j
z:
	aJ = m.G1
	if aJ == 2 {
		goto A
	}
	v = j
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	l = O
	n = P
	x = Q
D:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(v == S) != 0 {
		goto E
	}
	c = l
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	y = n
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
J:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(v == 1) != 0 {
		goto K
	}
a:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	bb = m.G1
	if bb == Y {
		A = i
		B = d
		F = r
		C = Y
		goto b
	}
	p = X
	goto u
y:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = *(*float64)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	E = bR
	O = aI
	P = aG
	Q = aH
	goto z
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = W
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*float64)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	X = 0
	goto c
A:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	v = aP
	goto B
C:
	aR = m.G0
	w = aR - 16
	m.G0 = w
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = R
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	l = R
	n = aS
	x = w
	goto D
E:
	m.StepsLeft = b - 1
	aU = Fn4431(m, l, n, 4, 20)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		U = l
		V = n
		W = 0
		goto d
	}
	c = aU
	goto F
G:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = E
	y = base.B2i32(c == 0)
	goto H
I:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aY&8 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn8400(m, c)
	a = m.M
	b = m.StepsLeft
	T = 1
	a0 = m.G1
	if a0 == T {
		U = c
		V = y
		W = T
		goto d
	}
	goto a
L:
	m.G0 = x + 16
	X = c
	goto c
v:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	z = p
N:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(bk == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
R:
	bt = m.G1
	if bt == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bE = m.G1
	if bE == 1 {
		A = i
		B = p
		F = r
		C = 2
		goto b
	}
	goto w
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	z = bj
	goto N
S:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + aa
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + aa
	goto e
O:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	Z = br
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6599(m, z)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	goto R
x:
	m.G0 = e + 16
	m.StepsLeft = b
	return p
}
func Fn5582(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, c, Q, R, S, T, U, i, d, f, n int32
	var o, V, W, X, Y, Z, aa, ab, p, ac, q, j, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, g, k, l, ad, E, ae, af int32
	var F, ag, G, H, ah, ai, aj, ak, al, am, e, an, ao, ap int32
	var I, J int64
	h = 0
	K = m.G1
	if K == 2 {
		goto b
	}
	i = l0
	d = l1
	f = l2
	n = h
	o = h
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	p = h
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	g = i
	k = n
	l = o
g:
	ad = m.G1
	E = 0
	if base.B2i32(ad == E)|base.B2i32(p == E) != 0 {
		goto h
	}
	F = g
i:
	ag = m.G1
	if ag == 0 {
		goto j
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
	c = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Q
	d = R
	f = S
	n = U
	o = T
	goto c
k:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 20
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
	p = ab
	goto e
f:
	I = *(*int64)(unsafe.Add(a, uint32(i+16)))
	q = base.I32_wrap_i64(I)
	if q&1 == 0 {
		goto l
	}
	J = int64(uint64(I) >> 56)
	u = base.I32_wrap_i64(J)
	v = u + 1
	if J == 0 {
		goto m
	}
	w = v
n:
	x = u
	y = v
	z = w
o:
	A = 0
	if A < x {
		goto p
	}
	B = A
q:
	C = int32(uint32(d+31) >> 5)
	if f != 0 {
		goto r
	}
	D = 0
s:
	g = B + (D + d)
	k = z
	l = C
	goto g
l:
	j = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = j + 1
	s = 0
	if s < j {
		goto t
	}
	t = s
u:
	x = j
	y = r
	z = t
	goto o
t:
	t = r
	goto u
m:
	w = 0
	goto n
p:
	B = y
	goto q
r:
	D = C
	goto s
h:
	m.StepsLeft = b - 1
	ae = Fn4506(m, g, 4)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		goto k
	}
	F = ae
	goto i
j:
	G = k<<2 + F
	if f == 0 {
		goto a
	}
	H = l << 2
	if H == 0 {
		goto a
	}
	base.MemoryFill(m, d<<2+G, int32(0), H)
a:
	m.StepsLeft = b
	return G
}
func Fn5604(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, x, y, z, A, B, f, C, D, E, d, g, o, F, G, H int32
	var I, J, K, L, p, N, O, b, h, q, i, r, e, P, Q, R int32
	var S, s, t, u, v, j, k, T, w, U, V, W, X, Y, Z, aa int32
	var ab, l, ac, ad, ae int32
	n = 0
	x = m.G1
	if x == 2 {
		goto a
	}
	d = l0
	g = l1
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
	j = g
	k = o
f:
	T = m.G1
	w = 0
	if base.B2i32(T == w)|base.B2i32(p == w) != 0 {
		goto g
	}
h:
	V = m.G1
	if V == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
a:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = C
	g = D
	o = E
	goto b
k:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
	m.StepsLeft = c
	return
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
	O = m.G0
	b = O - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(d+4)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h+86))))
	if q&128 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+80)))
	P = *(*int32)(unsafe.Add(a, uint32(e+40)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+36)))
	R = *(*int32)(unsafe.Add(a, uint32(e+32)))
	S = *(*int32)(unsafe.Add(a, uint32(e+28)))
	s = R
	t = P
	u = Q
	v = S
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = b + 12
	k = b
	goto f
l:
	i = *(*int32)(unsafe.Add(a, uint32(h+88)))
	r = 127
	s = int32(uint32(i)>>13) & r
	t = int32(uint32(i) >> 23)
	u = int32(uint32(i)>>20) & 7
	v = int32(uint32(q)>>8) & r
	goto m
g:
	m.StepsLeft = c - 1
	Fn5605(m, d, j)
	a = m.M
	c = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto k
	}
	goto h
i:
	m.G0 = k + 32
	goto j
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, C, D, E, F, G, d, H, I, J, K, L, e, h, i, r int32
	var s, N, O, P, Q, R, S, T, n, U, V, o, j, k, W, t int32
	var X, Y, c, Z, u, f, p, aa, ab, v, ac, ad, ae, w, q, af int32
	var x, ag, ah, ai, y, z, A, B, aj, ak, al, am, an, ao, g, ap int32
	var aq, ar int32
	l = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	h = l1
	i = l2
	r = l
	s = l
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	n = l
f:
	U = m.G1
	if U == 0 {
		goto g
	}
	j = r
	k = s
h:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(n == t) != 0 {
		goto i
	}
	c = i
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	f = h
	p = j
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
	w = f
r:
	q = w
a:
	af = m.G1
	if af == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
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
	e = H
	h = L
	i = I
	r = J
	s = K
	goto d
b:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = B
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 20
	m.StepsLeft = b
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
	V = m.G0
	o = V - 16
	m.G0 = o
	j = o + 15
	k = o
	goto h
i:
	m.StepsLeft = b - 1
	X = Fn5617(m, h, i, j)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		y = h
		z = i
		A = j
		B = 0
		goto b
	}
	c = X
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(u+28))) = c
	f = u
	p = base.B2i32(c == 0)
	goto l
m:
	if p != 0 {
		q = f
		goto a
	}
	if c&3 != 0 {
		q = f
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4436(m, e, c)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		y = f
		z = c
		A = p
		B = v
		goto b
	}
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = ae
	goto r
s:
	x = q + 84
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	ai = ah<<6 | ag&191
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ai)
	m.G0 = k + 16
	goto t
}
func Fn5718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, h, av, aw, ax, ay, i, j, R, y, az int32
	var aA, aB, aC, aD, aE, aF, k, aG, aH, e, f, aI, S, T, aJ, aK int32
	var aL, aM, aN, l, aO, aP, aQ, aR, c, n, g, z, aS, aT, aU, aV int32
	var aW, aX, aY, U, aZ, a0, A, a1, V, B, a2, W, a3, a4, C, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, o, bd, be, bf, X, bg, p, bh, Y int32
	var bi, Z, aa, ab, ac, bj, D, bk, q, r, bl, bm, ad, bn, s, bo int32
	var ae, E, bp, bq, br, bs, bt, F, bu, bv, bw, d, af, ag, bx, by int32
	var bz, bA, bB, bC, bD, G, bE, bF, ah, H, t, bG, bH, u, bI, ai int32
	var bJ, bK, I, bL, bM, v, bN, aj, bO, bP, J, bQ, ak, al, am, an int32
	var bR, bS, bT, bU, bV, bW, K, bX, bY, bZ, b0, b1, ao, ap, L, N int32
	var O, P, b2, b3, b4, b5, b6, b7, w, b8, b9, ca int32
	var Q int64
	x = 0
	aq = m.G1
	if aq == 2 {
		goto h
	}
	i = l0
	j = l1
	R = x
	y = x
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	k = x
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	f = R
m:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(k == S) != 0 {
		goto n
	}
	p = j
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	q = i
	r = y
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	s = p
s:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 2) != 0 {
		goto t
	}
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = av
	j = ay
	R = aw
	y = ax
	goto i
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = P
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = O
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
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
	k = aF
	goto k
l:
	aH = m.G0
	e = aH - 32
	m.G0 = e
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	f = e
	goto m
n:
	T = 0
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	c = f
	n = i
	g = j
	z = T
x:
	aS = m.G1
	if aS == 2 {
		goto y
	}
	U = T
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	A = z
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
	B = n
D:
	a2 = m.G1
	W = 0
	if base.B2i32(a2 == W)|base.B2i32(U == W) != 0 {
		goto E
	}
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	C = B
b:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bg = m.G1
	if bg == 1 {
		L = i
		N = j
		O = y
		P = 0
		goto a
	}
	p = X
	goto o
w:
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
	c = aO
	n = aP
	g = aQ
	z = aR
	goto x
I:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	X = 0
	goto c
y:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	U = aY
	goto z
A:
	m.StepsLeft = b - 1
	a0 = Fn3533(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	A = a0
	goto B
C:
	if n != 0 {
		C = n
		goto b
	}
	V = 17012021
	if g == 0 {
		C = V
		goto b
	}
	B = V
	goto D
E:
	m.StepsLeft = b - 1
	Fn3986(m, 16908116, 755, 16820121, 16950392)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto I
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = A<<22 | -1073733627
	a6 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
	*(*int32)(unsafe.Add(a, uint32(c+16))) = C
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = a6
	X = c
	goto c
p:
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Y
	bi = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	if Z != 0 {
		D = Z
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(bi-16)+12)) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if ac == ab {
		D = ab
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	D = bj
d:
	bk = *(*int32)(unsafe.Add(a, uint32(D+312)))
	q = Y
	r = base.B2i32(bk&-3 != 0)
	goto q
r:
	m.StepsLeft = b - 1
	bm = Fn5709(m, q, p, 0, r)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bn = m.G1
	if bn == ad {
		L = q
		N = p
		O = r
		P = ad
		goto a
	}
	s = bm
	goto s
t:
	ae = 2
	E = 0
	bp = m.G1
	if bp == ae {
		goto J
	}
	d = ae
	af = E
	ag = E
K:
	bx = m.G1
	if bx == 2 {
		goto L
	}
	G = E
M:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	H = af
	t = ag
O:
	bG = m.G1
	if bG == 0 {
		goto P
	}
	u = H
Q:
	bI = m.G1
	ai = 0
	if base.B2i32(bI == ai)|base.B2i32(G == ai) != 0 {
		goto R
	}
	I = u
S:
	bL = m.G1
	if bL == 0 {
		goto T
	}
	v = d
U:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(G == 1) != 0 {
		goto V
	}
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	J = v
e:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
f:
	b0 = m.G1
	if b0 == 1 {
		L = q
		N = s
		O = r
		P = 2
		goto a
	}
	goto u
J:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d = bu
	af = bw
	ag = bv
	goto K
g:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = an
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = t
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 12
	goto f
L:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	G = bD
	goto M
N:
	bF = m.G0
	ah = bF - 16
	m.G0 = ah
	H = base.B2i32(d == 2)
	t = ah
	goto O
P:
	if H != 0 {
		J = d
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	u = bH
	goto Q
R:
	m.StepsLeft = b - 1
	bJ = Fn6044(m, d, u)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		al = d
		am = u
		an = 0
		goto g
	}
	I = bJ
	goto S
T:
	if I != 0 {
		J = d
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, _consts[41]))
	v = bM
	goto U
V:
	m.StepsLeft = b - 1
	Fn3962(m, v, 16985128, 0)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bO = m.G1
	if bO == aj {
		al = v
		am = I
		an = aj
		goto g
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak+76))) = J
	m.G0 = t + 16
	goto f
v:
	m.G0 = f + 32
	if s != 0 {
		goto Z
	}
	ao = 0
aa:
	if s == 1 {
		goto ab
	}
	ap = ao
ac:
	m.StepsLeft = b
	return ap
Z:
	ao = -1
	goto aa
ab:
	ap = 1
	goto ac
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn7926(m, j)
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
	af = Fn8503(m, n, f, e)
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
	Fn8570(m, p, C, D)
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
func Fn5788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, K, L, N, O, P, d, Q, R, S, T, U, g, h, y, z int32
	var A, V, W, X, Y, Z, aa, ab, o, ac, ad, p, B, c, q, r int32
	var ae, af, i, s, ag, C, ah, ai, aj, ak, al, j, am, an, ao, ap int32
	var k, t, u, v, aq, ar, as, at, au, av, aw, ax, D, E, ay, az int32
	var F, aA, aB, aC, aD, aE, aF, aG, l, aH, aI, aJ, G, aK, w, aL int32
	var aM, aN, n, aO, H, aP, aQ, x, aR, I, J, aS, aT, aU, aV, aW int32
	var aX, e, aY, aZ, a0 int32
	f = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	g = l0
	h = l1
	y = f
	z = f
	A = f
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	o = f
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	c = y
	q = z
	r = A
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	i = g
	s = q
k:
	ag = m.G1
	C = 0
	if base.B2i32(ag == C)|base.B2i32(o == C) != 0 {
		goto l
	}
	w = i
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	n = w
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	x = n
a:
	aR = m.G1
	if aR == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = Q
	h = U
	y = R
	z = S
	A = T
	goto e
b:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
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
	o = ab
	goto g
h:
	ad = m.G0
	p = ad - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	B = *(*int32)(unsafe.Add(a, uint32(h+96)))
	c = p
	q = base.B2i32(B == 0)
	r = B
	goto i
j:
	if q != 0 {
		x = g
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[52]))
	i = af
	s = c + 12
	goto k
l:
	ah = m.G1
	if ah == 2 {
		goto t
	}
	k = r
	t = i
	u = 1
	v = s
u:
	aq = m.G1
	ar = m.G1
	if ar == 2 {
		goto v
	}
	D = 0
w:
	if base.B2i32(aq == 0)|base.B2i32(D == 0) != 0 {
		goto x
	}
	F = k
y:
	aA = m.G1
	if aA == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G1
	if aK == 1 {
		I = i
		J = 0
		goto b
	}
	w = G
	goto m
t:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = am
	t = an
	u = ao
	v = ap
	goto u
A:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	G = 0
	goto c
v:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	D = ax
	goto w
x:
	E = 1
	m.StepsLeft = b - 1
	ay = Fn8618(m, k, t, u, v, E)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == E {
		goto A
	}
	F = ay
	goto y
z:
	G = F
	goto c
n:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h+124))))
	if aM != 0 {
		x = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16849300
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	n = aN
	goto o
p:
	m.StepsLeft = b - 1
	Fn3962(m, n, 16812678, c)
	a = m.M
	b = m.StepsLeft
	H = 1
	aP = m.G1
	if aP == H {
		I = n
		J = H
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
}
func Fn5853(m *base.Module, l0 int32, l1 int32) {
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
	bf = Fn8681(m, y, 2865, N, N)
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
	bi = Fn7555(m, A)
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
	bl = Fn3590(m)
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
	bo = Fn3586(m)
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
	ah = Fn3534(m, l)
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
	bu = Fn7511(m, c)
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
	by = Fn3539(m, c)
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
	bD = Fn7511(m, c)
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
	bH = Fn7628(m, c)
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
		s = 18731348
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
	ap = 18732892
at:
	s = ap
	goto b
ar:
	s = 18731344
	goto b
aq:
	s = 18731340
	goto b
as:
	ap = 18731276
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
	bZ = *(*int32)(unsafe.Add(a, _consts[41]))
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
		t = 18731348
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
	av = 18732892
aC:
	t = av
	goto c
aA:
	t = 18731344
	goto c
az:
	t = 18731340
	goto c
aB:
	av = 18731276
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
	Fn3962(m, X, 16993830, n)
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
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aB, aC, aD, aE, aF, g, aG, aH, aI, aJ, aK, l, c, n, ad int32
	var ae, aL, aM, aN, aO, aP, aQ, aR, I, aS, aT, af, o, aU, J, h int32
	var aV, K, ag, aW, aX, L, ah, aY, aZ, N, ai, a0, a1, aj, p, O int32
	var P, ak, a2, a3, e, al, a4, am, q, d, an, ao, a5, r, a6, ap int32
	var aq, a7, a8, a9, ba, bb, s, bc, bd, be, bf, t, u, v, ar, bg int32
	var bh, bi, bj, bk, bl, bm, w, bn, bo, Q, i, bp, as, bq, br, R int32
	var bs, bt, bu, x, y, bv, bw, at, bx, S, by, bz, bA, T, U, V int32
	var bB, bC, bD, bE, bF, bG, z, bH, bI, bJ, bK, bL, W, bM, bN, au int32
	var bO, bP, bQ, bR, bS, A, bT, bU, bV, bW, B, C, D, av, bX, bY int32
	var bZ, b0, b1, b2, b3, E, b4, b5, X, j, b6, aw, b7, b8, Y, b9 int32
	var ca, cb, F, G, cc, cd, ax, ce, Z, cf, cg, ch, aa, ab, ac, ci int32
	var cj, ck, cl, cm, cn, H, co, cp, cq, ay, cr, cs, az, aA, ct, cu int32
	var cv, cw, cx, cy, k, cz, cA, cB int32
	f = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	l = l0
	c = l1
	n = l2
	ad = f
	ae = f
g:
	aL = m.G1
	if aL == 2 {
		goto h
	}
	I = f
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	q = ad
	d = ae
	an = f
	ao = f
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	r = l
m:
	a6 = m.G1
	ap = 0
	if base.B2i32(a6 == ap)|base.B2i32(I == ap) != 0 {
		goto n
	}
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	W = r
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
s:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(I == 1) != 0 {
		goto t
	}
u:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	m.StepsLeft = b
	return
f:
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
	l = aG
	c = aH
	n = aI
	ad = aK
	ae = aJ
	goto g
d:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aA
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 20
	m.StepsLeft = b
	return
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	I = aR
	goto i
j:
	aT = m.G0
	af = aT - 32
	m.G0 = af
	o = 0
	aU = m.G0
	J = aU - 16
	if 174 < uint32(c) {
		goto w
	}
	h = c
x:
	if h == 0 {
		e = o
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aV) <= uint32(h) {
		e = o
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	ag = K + 20
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if aW&1 == 0 {
		goto y
	}
	L = ag
z:
	ah = int32(uint32(h) >> 9)
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(aY) <= uint32(ah) {
		p = o
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aZ+ah<<2)))
	if N == 0 {
		p = o
		goto e
	}
	ai = N + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if a0&1 != 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a1
B:
	p = aj + h&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = J + 12
	O = 0
	if p == O {
		e = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if P == 0 {
		e = O
		goto a
	}
	ak = P + 16
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if a2&32 == 0 {
		e = ak
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e = a3
a:
	al = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if c&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	a4 = Fn7914(m, c)
	a = m.M
	b = m.StepsLeft
	am = a4
D:
	q = am
	d = af
	an = al
	ao = base.B2i32(4294967269 < uint32(al&-33-91))
	goto k
w:
	h = int32(uint32(c) >> 4)
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = aX
	goto z
A:
	aj = ai
	goto B
C:
	am = c<<8 | 14
	goto D
l:
	if base.B2i32(ao == 0)&base.B2i32(uint32(an-58) < 4294967286) != 0 {
		W = l
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	r = d + 16
	goto m
n:
	aq = 0
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	t = c
	u = 16974409
	v = r
	ar = aq
F:
	bg = m.G1
	if bg == 2 {
		goto G
	}
	w = aq
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	i = ar
J:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(w == as) != 0 {
		goto K
	}
	R = u
L:
	bs = m.G1
	if bs == 0 {
		goto M
	}
	x = t
	y = R
N:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(w == 1) != 0 {
		goto O
	}
	S = x
P:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(w == 2) != 0 {
		goto Q
	}
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
T:
	bK = m.G1
	if bK == 1 {
		az = r
		aA = 0
		goto d
	}
	goto o
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bc
	u = bf
	v = bd
	ar = be
	goto F
b:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	goto T
G:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	w = bm
	goto H
I:
	bo = m.G0
	Q = bo - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = v
	i = Q
	goto J
K:
	m.StepsLeft = b - 1
	bq = Fn7417(m, u, v)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		T = t
		U = u
		V = 0
		goto b
	}
	R = bq
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	m.StepsLeft = b - 1
	bt = Fn3979(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bt
	bu = *(*int32)(unsafe.Add(a, _consts[54]))
	x = i + 8
	y = bu
	goto N
O:
	m.StepsLeft = b - 1
	bw = Fn6056(m, 2, x, y)
	a = m.M
	b = m.StepsLeft
	at = 1
	bx = m.G1
	if bx == at {
		T = x
		U = y
		V = at
		goto b
	}
	S = bw
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4091(m, S)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		T = S
		U = y
		V = 2
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	goto s
t:
	au = 0
	bO = m.G1
	if bO == 2 {
		goto U
	}
	B = c
	C = 16995880
	D = d
	av = au
V:
	bX = m.G1
	if bX == 2 {
		goto W
	}
	E = au
X:
	b4 = m.G1
	if b4 == 0 {
		goto Y
	}
	j = av
Z:
	b6 = m.G1
	aw = 0
	if base.B2i32(b6 == aw)|base.B2i32(E == aw) != 0 {
		goto aa
	}
	Y = C
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	F = B
	G = Y
ad:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(E == 1) != 0 {
		goto ae
	}
	Z = F
af:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(E == 2) != 0 {
		goto ag
	}
ah:
	ch = m.G1
	if ch == 0 {
		goto ai
	}
aj:
	ay = 1
	cr = m.G1
	if cr == ay {
		az = W
		aA = ay
		goto d
	}
	goto u
U:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = bT
	C = bW
	D = bU
	av = bV
	goto V
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ac
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	goto aj
W:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	E = b3
	goto X
Y:
	b5 = m.G0
	X = b5 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	j = X
	goto Z
aa:
	m.StepsLeft = b - 1
	b7 = Fn7417(m, C, D)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aa = B
		ab = C
		ac = 0
		goto c
	}
	Y = b7
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Y
	m.StepsLeft = b - 1
	ca = Fn3979(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[54]))
	F = j + 8
	G = cb
	goto ad
ae:
	m.StepsLeft = b - 1
	cd = Fn6056(m, 2, F, G)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ce = m.G1
	if ce == ax {
		aa = F
		ab = G
		ac = ax
		goto c
	}
	Z = cd
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4091(m, Z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aa = Z
		ab = G
		ac = 2
		goto c
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6037(m *base.Module, l0 int32) int32 {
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
	Fn3965(m, d, 2)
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
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	k = al
	goto s
t:
	m.StepsLeft = c - 1
	Fn3962(m, k, 16803500, 0)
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
	aG = *(*int32)(unsafe.Add(a, _consts[41]))
	u = aG
	v = t
	goto H
I:
	m.StepsLeft = c - 1
	Fn3962(m, u, 16993739, v)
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
func Fn6043(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[41]))
	h = L
	goto j
c:
	switch c {
	case 0:
		d = 18731348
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
	l = 18732892
v:
	d = l
	goto a
t:
	d = 18731344
	goto a
s:
	d = 18731340
	goto a
u:
	l = 18731276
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
	Fn3962(m, h, 16898955, r)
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
func Fn6066(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, E, ai, aj, e, g, ak, al, am, an, ao, ap int32
	var aq, r, ar, s, as, at, h, F, G, au, t, c, l, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, f, d, H, I, aH, aI, aJ int32
	var J, u, aK, aL, aM, aN, aO, v, aP, aQ, aR, k, K, L, aS, aT int32
	var aU, aV, aW, aX, aY, N, aZ, a0, a1, w, x, a2, O, P, a3, a4 int32
	var Q, a5, a6, a7, a8, a9, ba, bb, y, bc, bd, be, R, bf, S, n int32
	var bg, z, bh, bi, bj, bk, bl, o, bm, bn, bo, bp, p, A, B, C int32
	var bq, br, bs, bt, bu, bv, bw, bx, T, U, by, bz, V, bA, bB, bC int32
	var bD, bE, bF, bG, q, bH, bI, bJ, W, X, bK, i, bL, D, bM, Y int32
	var Z, j, bN, aa, ab, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW int32
	ad = m.G1
	if ad == 2 {
		goto l
	}
	e = l0
	g = 16789348
m:
	ak = m.G1
	if ak == 2 {
		goto n
	}
	r = 0
o:
	ar = m.G1
	if ar != 0 {
		goto p
	}
	s = e & 1
q:
	as = m.G1
	if as != 0 {
		goto r
	}
	if s != 0 {
		j = e
		goto c
	}
	if e == 0 {
		goto e
	}
	if e&2 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at&31 == 10 {
		j = e
		goto c
	}
e:
	h = 12
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F != 116 {
		goto s
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if G != 111 {
		goto t
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	t = 95 - au
f:
	if t != 0 {
		f = h
		goto b
	}
	c = g + 3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 105 {
		goto u
	}
	switch l - 97 {
	case 0:
		goto v
	default:
		f = h
	case 5:
		goto g
	case 7:
		goto w
	case 15:
		goto x
	case 17:
		goto h
	case 18:
		goto y
	}
b:
	d = f
a:
	H = d
	I = base.B2i32(11 < uint32(d))
z:
	aH = m.G1
	if I|aH == 0 {
		goto A
	}
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(r == J) != 0 {
		goto B
	}
	S = g
C:
	n = S
D:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
	i = n
F:
	bL = m.G1
	if bL == 0 {
		goto G
	}
	Z = e
H:
	j = Z
c:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e = ai
	g = aj
	goto m
i:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ab
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	m.StepsLeft = b
	return 0
n:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto o
p:
	s = 0
	goto q
r:
	H = s
	I = 0
	goto z
s:
	t = 116 - F
	goto f
t:
	t = 111 - G
	goto f
h:
	m.StepsLeft = b - 1
	aG = Fn9820(m, 17971272, c)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		f = h
		goto b
	}
	f = 11
	goto b
g:
	m.StepsLeft = b - 1
	aF = Fn9820(m, 17971264, c)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		f = h
		goto b
	}
	d = 10
	goto a
d:
	if l == 105 {
		goto J
	}
	switch l - 102 {
	case 0:
		goto g
	default:
		f = h
		goto b
	case 12:
		goto h
	}
K:
	m.StepsLeft = b - 1
	aD = Fn9820(m, 17971248, c)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto d
	}
	d = 8
	goto a
L:
	m.StepsLeft = b - 1
	aC = Fn9820(m, 17971240, c)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto d
	}
	d = 7
	goto a
M:
	m.StepsLeft = b - 1
	aB = Fn9820(m, 17971232, c)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto d
	}
	d = 6
	goto a
u:
	m.StepsLeft = b - 1
	av = Fn9820(m, 17971184, c)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto M
	}
	d = 0
	goto a
x:
	m.StepsLeft = b - 1
	aA = Fn9820(m, 17971224, c)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		f = h
		goto b
	}
	d = 5
	goto a
w:
	m.StepsLeft = b - 1
	az = Fn9820(m, 17971216, c)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		f = h
		goto b
	}
	d = 4
	goto a
y:
	m.StepsLeft = b - 1
	ax = Fn9820(m, 17971200, c)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	ay = Fn9820(m, 17971208, c)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto K
	}
	d = 3
	goto a
v:
	m.StepsLeft = b - 1
	aw = Fn9820(m, 17971192, c)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto L
	}
	d = 1
	goto a
N:
	d = 2
	goto a
J:
	m.StepsLeft = b - 1
	aE = Fn9820(m, 17971256, c)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		f = h
		goto b
	}
	d = 9
	goto a
A:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[55]))))
	n = aI
	goto D
B:
	u = 0
	aK = m.G1
	if aK == 2 {
		goto O
	}
	k = g
	K = u
	L = u
P:
	aS = m.G1
	if aS == 2 {
		goto Q
	}
	N = u
R:
	aZ = m.G1
	if aZ == 0 {
		goto S
	}
	w = K
	x = L
T:
	a2 = m.G1
	O = 0
	if base.B2i32(a2 == O)|base.B2i32(N == O) != 0 {
		goto U
	}
	Q = k
V:
	a5 = m.G1
	if a5 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G1
	if bf == 1 {
		aa = g
		ab = 0
		goto i
	}
	S = R
	goto C
O:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 12
	aO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	k = aP
	K = aR
	L = aQ
	goto P
X:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = P
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 12
	R = 0
	goto j
Q:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	N = aY
	goto R
S:
	m.StepsLeft = b - 1
	a0 = Fn9825(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	w = a0
	x = a1
	goto T
U:
	P = 0
	m.StepsLeft = b - 1
	a3 = Fn7907(m, k, w, x, P)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto X
	}
	Q = a3
	goto V
W:
	R = Q
	goto j
E:
	z = 0
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	p = e
	A = n
	B = z
	C = z
Z:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto aa
	}
	T = z
ab:
	if base.B2i32(bq == 0)|base.B2i32(T == 0) != 0 {
		goto ac
	}
	V = p
ad:
	bA = m.G1
	if bA == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = 1
	bK = m.G1
	if bK == X {
		aa = n
		ab = X
		goto i
	}
	i = W
	goto F
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = bm
	A = bn
	B = bo
	C = bp
	goto Z
af:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = U
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	W = 0
	goto k
aa:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto ab
ac:
	U = 0
	m.StepsLeft = b - 1
	by = Fn8606(m, p, A, B, C, 10, U)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto af
	}
	V = by
	goto ad
ae:
	W = V
	goto k
G:
	D = 2
	if i == 10 {
		j = D
		goto c
	}
	if i&1 != 0 {
		goto ag
	}
	if i == 0 {
		j = D
		goto c
	}
	if i&2 != 0 {
		j = D
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM&31 != 10 {
		goto ah
	}
	Y = i
ai:
	Z = Y
	goto H
ag:
	m.StepsLeft = b
	return i
ah:
	Y = 2
	goto ai
I:
	m.StepsLeft = b
	return j
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ab, ac, ad, ae, af, l, ag, ah, ai, aj, e, g, J, K, ak int32
	var al, am, an, ao, ap, aq, v, ar, as, L, h, c, at, au, N, n int32
	var av, aw, ax, ay, az, i, aA, aB, aC, aD, aE, j, f, O, P, w int32
	var aF, aG, aH, aI, aJ, aK, aL, o, aM, aN, Q, aO, aP, x, d, aQ int32
	var p, aR, R, aS, aT, q, aU, aV, r, aW, aX, S, aY, y, aZ, a0 int32
	var a1, z, A, B, a2, T, a3, a4, a5, C, D, E, F, G, a6, a7 int32
	var a8, a9, ba, bb, k, bc, bd, be, bf, bg, U, s, bh, V, bi, bj int32
	var H, I, bk, W, bl, bm, X, Y, Z, aa, bn, bo, bp, bq, br, bs int32
	var t, bt, bu, bv int32
	_ = a3
	u = 0
	ab = m.G1
	if ab == 2 {
		goto f
	}
	e = l0
	g = l1
	J = u
	K = u
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	v = u
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	h = J
	c = K
k:
	at = m.G1
	if at == 0 {
		goto l
	}
m:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(v == N) != 0 {
		goto n
	}
o:
	bg = m.G1
	if bg != 0 {
		goto p
	}
	U = base.B2i32(e != 2)
q:
	s = U
b:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	V = s
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	H = e
	I = g
u:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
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
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = ag
	g = ah
	J = aj
	K = ai
	goto g
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aa
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(t))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = Z
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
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
	v = aq
	goto i
j:
	as = m.G0
	L = as - 32
	m.G0 = L
	h = 1
	c = L
	goto k
l:
	switch e {
	case 0:
		goto y
	default:
	case 6:
		s = h
		goto b
	}
	if l2 != 0 {
		V = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	goto m
y:
	s = 0
	goto b
n:
	n = 0
	av = m.G1
	if av == 2 {
		goto z
	}
	j = 17970880
	f = c
	O = n
	P = n
	w = n
A:
	aF = m.G1
	if aF == 2 {
		goto B
	}
	o = n
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	x = O
	d = P
E:
	aQ = m.G1
	if aQ == 0 {
		goto F
	}
	p = x
G:
	aR = m.G1
	R = 0
	if base.B2i32(aR == R)|base.B2i32(o == R) != 0 {
		goto H
	}
	q = p
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	r = w
K:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(o == 1) != 0 {
		goto L
	}
	y = f
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	z = j
	A = y
	B = q
O:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
d:
	a5 = m.G1
	if a5 == 0 {
		goto Q
	}
e:
	bf = m.G1
	if bf == 1 {
		X = e
		Y = g
		Z = h
		aa = 0
		goto c
	}
	goto o
z:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = aA
	f = aE
	O = aB
	P = aC
	w = aD
	goto A
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = G
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 20
	goto e
B:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	o = aL
	goto C
D:
	aN = m.G0
	Q = aN - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	aO = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = base.B2i32(aP&-3 == 0)
	d = Q
	goto E
F:
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	p = d + 8
	goto G
H:
	m.StepsLeft = b - 1
	aS = Fn8798(m, p)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		C = j
		D = f
		E = p
		F = w
		G = 0
		goto a
	}
	q = aS
	goto I
J:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = aV
	goto K
L:
	m.StepsLeft = b - 1
	aX = Fn3969(m, 0, q, r, j, f)
	a = m.M
	b = m.StepsLeft
	S = 1
	aY = m.G1
	if aY == S {
		C = j
		D = f
		E = q
		F = r
		G = S
		goto a
	}
	y = aX
	goto M
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	z = a0
	A = a1
	B = d + 12
	goto O
P:
	T = 1
	m.StepsLeft = b - 1
	a3 = Fn8681(m, z, A, T, B)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == T {
		C = z
		D = A
		E = B
		F = r
		G = 2
		goto a
	}
	goto d
Q:
	m.G0 = d + 16
	goto e
p:
	U = h
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
	H = bj
	I = c + 16
	goto u
v:
	m.StepsLeft = b - 1
	Fn3962(m, H, 17970880, I)
	a = m.M
	b = m.StepsLeft
	W = 1
	bl = m.G1
	if bl == W {
		X = H
		Y = I
		Z = V
		aa = W
		goto c
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6074(m *base.Module, l0 int32) int32 {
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
	V = Fn3446(m, e, 17970916, v, n)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838220
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	ab = *(*int32)(unsafe.Add(a, _consts[56]))
	q = ab
	goto p
q:
	m.StepsLeft = b - 1
	Fn3962(m, q, 17970880, c)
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
func Fn6085(m *base.Module, l0 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, _consts[59]))
	k = ar
	goto o
p:
	m.StepsLeft = b - 1
	at = Fn6044(m, c, k)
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
	ax = *(*int32)(unsafe.Add(a, _consts[59]))
	n = ax
	goto t
u:
	m.StepsLeft = b - 1
	az = Fn6044(m, c, n)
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
	u = 16798824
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
	aZ = Fn8731(m, p, r, x, x)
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
	a4 = Fn7916(m, r)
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
	a3 = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[60])))
	y = h
	z = a3
	goto g
O:
	m.StepsLeft = b - 1
	Fn4009(m, p, u, A, d)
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
func Fn6163(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, al, am, an, ao, ap, N, aq, ar, p, O, as, at, au, av, aw int32
	var ax, ay, q, az, aA, r, aB, P, aC, aD, aE, aF, aG, Q, aH, aI int32
	var s, C, aJ, aK, aL, aM, aN, aO, aP, aQ, R, aR, aS, S, aT, aU int32
	var aV, aW, aX, aY, aZ, T, a0, a1, a2, U, a3, c, a4, t, a5, a6 int32
	var a7, u, a8, a9, ba, bb, bc, v, bd, be, bf, bg, d, V, W, w int32
	var bh, bi, bj, bk, bl, bm, bn, e, bo, bp, X, bq, h, f, br, Y int32
	var bs, Z, bt, bu, g, bv, aa, bw, D, ab, E, x, bx, by, ac, bz int32
	var y, bA, z, F, bB, bC, bD, i, j, bE, bF, bG, A, bH, bI, bJ int32
	var bK, ad, ae, af, bL, bM, G, bN, bO, bP, k, l, n, o, bQ, bR int32
	var bS, bT, bU, bV, B, bW, bX, bY, ag, bZ, b0, ah, b1, b2, ai, b3 int32
	var b4, aj, b5, b6, H, b7, b8, b9, I, J, K, ca, cb, cc, cd, ce int32
	var cf, ak, cg, ch, ci int32
	L = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	p = l0
	O = L
h:
	as = m.G1
	if as == 2 {
		goto i
	}
	q = L
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	r = O
l:
	aB = m.G1
	P = 0
	if base.B2i32(aB == P)|base.B2i32(q == P) != 0 {
		goto m
	}
	c = p
n:
	a4 = m.G1
	if a4 != 0 {
		goto o
	}
	t = base.B2i32(c == 0)
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
b:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	H = c
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
y:
	b9 = m.G1
	if b9 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = aq
	O = ar
	goto h
c:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = K
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = J
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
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
	q = ay
	goto j
k:
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
	r = aA
	goto l
m:
	aC = m.G1
	if aC == 2 {
		goto A
	}
	s = p
	C = r
B:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto C
	}
	R = 0
D:
	if base.B2i32(aJ == 0)|base.B2i32(R == 0) != 0 {
		goto E
	}
	S = s
F:
	aT = m.G1
	if aT == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a3 = m.G1
	if a3 == 1 {
		I = p
		J = r
		K = 0
		goto c
	}
	c = U
	goto n
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = aH
	C = aI
	goto B
H:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto d
C:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aQ
	goto D
E:
	m.StepsLeft = b - 1
	aR = Fn8454(m, s, C, 2)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto H
	}
	S = aR
	goto F
G:
	U = S
	goto d
o:
	t = r
	goto p
q:
	if t != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&31 != 5 {
		goto b
	}
	goto r
s:
	u = 0
	a8 = m.G1
	if a8 == 2 {
		goto I
	}
	d = c
	V = u
	W = u
	w = u
J:
	bh = m.G1
	if bh == 2 {
		goto K
	}
	e = u
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	h = V
	f = W
N:
	br = m.G1
	if h != 0 {
		goto O
	}
	Y = 1
P:
	if Y != 0 {
		goto Q
	}
	E = h
	x = w
R:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto S
	}
	y = E
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	z = y
	F = x
e:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	i = z
	j = F
W:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	A = d
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
aa:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	ad = A
	ae = i
	af = j
ae:
	bL = m.G1
	if bL == 0 {
		goto af
	}
	G = ad
ag:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
ai:
	bP = m.G1
	if bP == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 1
	bZ = m.G1
	if bZ == ag {
		I = c
		J = t
		K = ag
		goto c
	}
	goto t
I:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bd
	V = bg
	W = be
	w = bf
	goto J
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = o
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	goto f
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = bn
	goto L
M:
	bp = m.G0
	X = bp - 16
	m.G0 = X
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	h = base.B2i32(uint32(bq&532676608) < 12582912)
	f = X
	goto N
O:
	Y = br
	goto P
Q:
	bs = m.G1
	Z = 0
	if base.B2i32(bs == Z)|base.B2i32(e == Z) != 0 {
		goto ak
	}
	g = h
al:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	ab = w
an:
	E = g
	x = ab
	goto R
ak:
	m.StepsLeft = b - 1
	bt = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = d
		l = h
		n = w
		o = 0
		goto a
	}
	g = bt
	goto al
am:
	aa = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bw = base.B2i32(aa != 1)
	if aa != 1 {
		z = g
		F = bw
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn3534(m, g)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		z = g
		F = D
		goto e
	}
	ab = D
	goto an
S:
	m.StepsLeft = b - 1
	by = Fn7584(m, d)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		k = d
		l = E
		n = x
		o = ac
		goto a
	}
	y = by
	goto T
U:
	if y == 0 {
		ad = d
		ae = y
		af = x
		goto ae
	}
	m.G0 = f + 16
	goto f
V:
	bC = *(*int32)(unsafe.Add(a, _consts[62]))
	bD = *(*int32)(unsafe.Add(a, uint32(z+4)))
	i = bD
	j = bC
	goto W
X:
	m.StepsLeft = b - 1
	bF = Fn7629(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		k = d
		l = i
		n = j
		o = 2
		goto a
	}
	A = bF
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3962(m, j, 16995502, f)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = A
		l = i
		n = j
		o = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bM = *(*int32)(unsafe.Add(a, _consts[56]))
	G = bM
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn3962(m, G, 16867560, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		k = G
		l = ae
		n = af
		o = 4
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = c + 16
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b1&32 != 0 {
		goto ao
	}
	ai = ah
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if b3 <= 0 {
		goto aq
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if b4 == 47 {
		goto ar
	}
	aj = 0
as:
	m.StepsLeft = b
	return aj
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = b2
	goto ap
aq:
	m.StepsLeft = b
	return 0
ar:
	aj = 6
	goto as
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[41]))
	H = b6
	goto w
x:
	m.StepsLeft = b - 1
	Fn3962(m, H, 16856219, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		I = H
		J = t
		K = 2
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = Fn5837(m, h, q, 40)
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
func Fn6227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = Fn5837(m, i, 14, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 3584
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ae
	m.StepsLeft = c
	return b
}
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = Fn5837(m, i, 15, 48)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 3840
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	ad = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ae
	m.StepsLeft = c
	return b
}
func Fn6277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn6184(m, e, g, h, o, d)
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
	T = Fn5837(m, j, 11, 32)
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
func Fn6402(m *base.Module, l0 int32) int32 {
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
	aK = Fn6398(m, k, R)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	o = a9
	p = aa ^ j - aa
	goto H
I:
	A = 1
	m.StepsLeft = b - 1
	bb = Fn3221(m, o, A, A)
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
	bI = *(*int32)(unsafe.Add(a, _consts[30]))
	t = bI
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn3032(m, t, e)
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
	Fn3036(m, c, 0, e, s, c)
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
func Fn6459(m *base.Module, l0 int32) int32 {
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
	if n == 18068064 {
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
	Fn3988(m, h, 18068064)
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
	ac = Fn7914(m, o)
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
	Fn3989(m, c, 16891610)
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
func Fn6496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, au, av, aw, ax, ay, i, az, aA, aB, aC, j, e, E, F, aD int32
	var aE, aF, aG, aH, aI, aJ, f, aK, ac, aL, aM, c, aN, aO, G, g int32
	var aP, aQ, ad, k, aR, aS, aT, aU, aV, aW, H, aX, aY, aZ, l, I int32
	var J, a0, a1, a2, a3, a4, a5, a6, K, a7, ae, a8, a9, L, ba, af int32
	var bb, bc, ag, ah, bd, be, bf, bg, bh, bi, N, bj, bk, bl, ai, bm int32
	var bn, h, bo, n, bp, bq, br, bs, bt, o, bu, bv, bw, bx, O, aj int32
	var P, Q, by, bz, bA, bB, bC, bD, bE, p, bF, bG, q, r, d, bH int32
	var ak, bI, bJ, s, bK, al, bL, t, u, bM, bN, am, bO, v, bP, bQ int32
	var bR, an, bS, R, S, T, U, bT, bU, bV, bW, bX, bY, w, bZ, b0 int32
	var b1, ao, b2, V, b3, ap, b4, b5, b6, b7, b8, b9, W, ca, cb, cc int32
	var x, X, Y, cd, ce, cf, cg, ch, ci, cj, Z, ck, aq, cl, cm, aa int32
	var cn, ar, co, cp, as, at, cq, cr, cs, ct, cu, cv, ab, cw, cx, cy int32
	var cz, cA, cB, y, z, A, B, cC, cD, cE, cF, cG, cH, C, cI, cJ int32
	var cK int32
	D = 0
	au = m.G1
	if au == 2 {
		goto g
	}
	j = l0
	e = l1
	E = D
	F = D
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	f = D
j:
	aK = m.G1
	ac = 0
	if base.B2i32(aK == ac)|base.B2i32(f == ac) != 0 {
		goto k
	}
	c = E
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	G = e
	g = F
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	k = G
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	h = k
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	V = g
v:
	b3 = m.G1
	if V != 0 {
		goto w
	}
	ap = 1
x:
	if ap == 0 {
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 3) != 0 {
		goto y
	}
z:
	cA = m.G1
	if cA == 0 {
		goto A
	}
c:
	cB = m.G1
	if cB == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = az
	e = aC
	E = aA
	F = aB
	goto h
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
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
	f = aJ
	goto j
k:
	m.StepsLeft = b - 1
	aL = Fn7926(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = e
		z = E
		A = F
		B = 0
		goto a
	}
	c = aL
	goto l
m:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aO
	g = base.B2i32(c == 0)
	goto n
o:
	if g != 0 {
		h = G
		goto t
	}
	if base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) != 0 {
		goto c
	}
	if c&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aQ = Fn7914(m, c)
	a = m.M
	b = m.StepsLeft
	ad = aQ
D:
	k = ad
	goto p
C:
	ad = c<<8 | 14
	goto D
q:
	aS = m.G1
	if aS == 2 {
		goto E
	}
	l = 16819837
	I = j
	J = k
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	K = 0
H:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(K == ae) != 0 {
		goto I
	}
	L = l
J:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(K == 1) != 0 {
		goto K
	}
L:
	bc = m.G1
	if bc == 0 {
		goto M
	}
N:
	ai = 1
	bm = m.G1
	if bm == ai {
		y = k
		z = c
		A = g
		B = ai
		goto a
	}
	goto r
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 12
	aW = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	l = aX
	I = aY
	J = aZ
	goto F
d:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ah
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = J
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 12
	goto N
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	K = a6
	goto H
I:
	m.StepsLeft = b - 1
	a8 = Fn7507(m, l)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		ag = l
		ah = 0
		goto d
	}
	L = a8
	goto J
K:
	m.StepsLeft = b - 1
	Fn4090(m, L, I, J)
	a = m.M
	b = m.StepsLeft
	af = 1
	bb = m.G1
	if bb == af {
		ag = L
		ah = af
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	n = 0
	bp = m.G1
	if bp == 2 {
		goto O
	}
	O = h
	aj = n
	P = n
	Q = n
P:
	by = m.G1
	if by == 2 {
		goto Q
	}
	p = n
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	r = O
	d = aj
T:
	bH = m.G1
	ak = 0
	if base.B2i32(bH == ak)|base.B2i32(p == ak) != 0 {
		goto U
	}
	s = P
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
	t = r
	u = Q
X:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(p == 1) != 0 {
		goto Y
	}
	v = t
Z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(p == 2) != 0 {
		goto aa
	}
	an = v
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		y = h
		z = c
		A = g
		B = 2
		goto a
	}
	V = ao
	goto v
O:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	O = bu
	aj = bv
	P = bx
	Q = bw
	goto P
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	ao = 0
	goto e
Q:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	p = bE
	goto R
S:
	bG = m.G0
	q = bG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	r = q + 12
	d = q
	goto T
U:
	m.StepsLeft = b - 1
	bI = Fn7580(m, r)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		R = r
		S = P
		T = Q
		U = 0
		goto b
	}
	s = bI
	goto V
W:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(al+12)))
	t = al
	u = bL
	goto X
Y:
	m.StepsLeft = b - 1
	bN = Fn3539(m, t)
	a = m.M
	b = m.StepsLeft
	am = 1
	bO = m.G1
	if bO == am {
		R = t
		S = s
		T = u
		U = am
		goto b
	}
	v = bN
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn7904(m, s, u, v, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		R = v
		S = s
		T = u
		U = 2
		goto b
	}
	an = bQ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	ao = base.B2i32(an == 0)
	goto e
w:
	ap = b3
	goto x
y:
	b5 = m.G1
	if b5 == 2 {
		goto ad
	}
	x = 16819837
	X = j
	Y = h
ae:
	cd = m.G1
	if cd == 2 {
		goto af
	}
	Z = 0
ag:
	ck = m.G1
	aq = 0
	if base.B2i32(ck == aq)|base.B2i32(Z == aq) != 0 {
		goto ah
	}
	aa = x
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(Z == 1) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
am:
	cz = m.G1
	if cz == 1 {
		y = h
		z = c
		A = V
		B = 3
		goto a
	}
	goto z
ad:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	x = ca
	X = cb
	Y = cc
	goto ae
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = at
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = as
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	goto am
af:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	Z = cj
	goto ag
ah:
	m.StepsLeft = b - 1
	cl = Fn7507(m, x)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		as = x
		at = 0
		goto f
	}
	aa = cl
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4090(m, aa, X, Y)
	a = m.M
	b = m.StepsLeft
	ar = 1
	co = m.G1
	if co == ar {
		as = aa
		at = ar
		goto f
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b
	return c
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	j = aT
	goto D
E:
	R = 0
	m.StepsLeft = b - 1
	Fn3962(m, j, 16845058, R)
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
	aY = Fn9825(m, e)
	a = m.M
	b = m.StepsLeft
	x = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn7534(m, k, e, x)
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
	be = Fn7534(m, c, 16941167, A)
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
	bA = *(*int32)(unsafe.Add(a, _consts[56]))
	n = bA
	goto U
V:
	ad = 0
	m.StepsLeft = b - 1
	Fn3962(m, n, 16845058, ad)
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
	bF = Fn9825(m, f)
	a = m.M
	b = m.StepsLeft
	G = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	bH = Fn7534(m, F, f, G)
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
	bV = Fn7534(m, c, 17012021, ai)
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
func Fn6561(m *base.Module, l0 int32) int32 {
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
	Fn3989(m, c, 16799788)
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
func Fn6562(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, G, H, I, J, k, K, L, N, c, e, p, O, P, Q int32
	var R, S, T, U, l, V, d, W, X, q, r, s, g, h, Y, n int32
	var t, Z, u, aa, ab, ac, v, ad, w, ae, x, y, z, A, i, j int32
	var af, B, ag, ah, C, D, E, ai, aj, ak, al, am, an, o, ao, ap int32
	var aq int32
	f = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	l = f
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
	s = f
	g = e
	h = d
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
l:
	Z = m.G1
	u = 0
	if base.B2i32(Z == u)|base.B2i32(l == u) != 0 {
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
	i = g
	j = h
a:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(l == 1) != 0 {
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
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 12
	J = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = K
	e = N
	p = L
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
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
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
	l = U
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
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 12 {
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
	aa = m.G1
	if aa == 1 {
		C = g
		D = h
		E = 0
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
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad
w:
	ae = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = 127
	y = ae & x
	if y != x {
		goto x
	}
	z = 0
y:
	if y != 0 {
		goto z
	}
	A = 0
A:
	m.StepsLeft = b
	return A
v:
	w = v
	goto w
x:
	z = 6
	goto y
z:
	A = z
	goto A
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16799788)
	a = m.M
	b = m.StepsLeft
	B = 1
	ag = m.G1
	if ag == B {
		C = i
		D = j
		E = B
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6563(m *base.Module, l0 int32) int32 {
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
	if n == 18068268 {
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
	Fn3988(m, h, 18068268)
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
	Fn3989(m, c, 16799788)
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
func Fn6565(m *base.Module, l0 int32) int32 {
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
	if x&255 != 0 {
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
	Fn3989(m, c, 16799788)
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
func Fn6566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, E, F, G, H, I, k, J, K, L, c, e, p, N, O, P int32
	var Q, R, S, T, l, U, d, V, W, q, r, s, g, h, X, n int32
	var t, Y, u, Z, aa, ab, v, ac, w, x, y, z, i, j, ad, A int32
	var ae, af, B, C, D, ag, ah, ai, aj, ak, al, o, am, an, ao int32
	f = 0
	E = m.G1
	if E == 2 {
		goto c
	}
	c = l0
	e = f
	p = f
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
	s = f
	g = e
	h = d
j:
	X = m.G1
	if X == 0 {
		goto k
	}
l:
	Y = m.G1
	u = 0
	if base.B2i32(Y == u)|base.B2i32(l == u) != 0 {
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
	p = K
	goto d
b:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&31 != 12 {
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
	v = c + 20
	if g&1 != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ac
w:
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x&65280 != 0 {
		goto x
	}
	y = 6
y:
	if x&255 != 0 {
		goto z
	}
	z = y
A:
	m.StepsLeft = b
	return z
v:
	w = v
	goto w
x:
	y = 0
	goto y
z:
	z = 2
	goto A
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16799788)
	a = m.M
	b = m.StepsLeft
	A = 1
	ae = m.G1
	if ae == A {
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
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = O
	aD = *(*int32)(unsafe.Add(a, uint32(O+8)))
	m.StepsLeft = b - 1
	aE = Fn8556(m, aD)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + u
	c = N
	w = base.B2i32(aE != 0)
	goto j
k:
	m.StepsLeft = b - 1
	aG = Fn8666(m, k, l, w)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[63]))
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
	a0 = Fn8454(m, p, x, 2)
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
	z = 16995884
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
	bz = Fn7527(m, 120)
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
	Fn7414(m, e, F, z, s)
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
func Fn6637(m *base.Module, l0 int32, l1 int32) {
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
	W = Fn4462(m, b)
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
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	if w != 0 {
		o = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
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
	af = Fn4523(m, b)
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
	al = Fn6629(m, b, 3693, C, C)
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
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, aT, aU, aV, aW, l, aX, aY, aZ, a0, D, E, f, n, a1, a2 int32
	var a3, a4, a5, a6, a7, g, a8, ai, a9, aj, h, ba, ak, F, bb, bc int32
	var bd, be, bf, G, bg, bh, bi, c, al, am, bj, bk, bl, bm, bn, bo int32
	var bp, o, bq, br, an, p, i, bs, q, bt, H, bu, ao, bv, I, J int32
	var bw, ap, bx, by, r, bz, s, bA, bB, aq, bC, ar, t, K, bD, L int32
	var as, bE, bF, N, bG, bH, bI, O, P, Q, bJ, bK, bL, bM, bN, bO int32
	var R, bP, bQ, bR, at, bS, u, bT, bU, au, bV, v, bW, av, bX, j int32
	var w, bY, aw, bZ, ax, S, b0, b1, b2, b3, b4, T, b5, b6, b7, d int32
	var U, V, b8, b9, ca, cb, cc, cd, ce, W, cf, ay, cg, ch, e, ci int32
	var X, cj, Y, az, aA, aB, aC, aD, aE, aF, aG, x, aH, ck, Z, cl int32
	var cm, aI, cn, co, aJ, aK, aL, aM, cp, cq, cr, cs, ct, cu, aa, cv int32
	var cw, cx, aN, cy, ab, cz, ac, cA, cB, cC, cD, cE, cF, ad, cG, cH int32
	var cI, ae, k, af, cJ, cK, cL, cM, cN, cO, cP, aO, cQ, aP, ag, cR int32
	var aQ, cS, cT, cU, cV, cW, cX, cY, cZ, ah, c0, c1, c2, c3, c4, y int32
	var z, A, B, c5, c6, c7, c8, c9, da, C, db, dc, dd int32
	var aR int64
	aS = m.G1
	if aS == 2 {
		goto j
	}
	D = l0
	E = l1
	f = l2
	n = l3
k:
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	g = 0
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	h = D
o:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(g == ak) != 0 {
		goto p
	}
	u = E
q:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	v = f
s:
	bW = m.G1
	if bW == 0 {
		goto t
	}
	j = h
	w = u
u:
	bY = m.G1
	if j != 0 {
		goto v
	}
	aw = 1
w:
	if aw != 0 {
		goto x
	}
	ac = j
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 3) != 0 {
		goto z
	}
A:
	c4 = m.G1
	if c4 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 16
	aW = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	D = aX
	E = aY
	f = aZ
	n = a0
	goto k
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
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
	g = a7
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if ai != 0 {
		goto C
	}
	aj = 0
D:
	h = aj
	goto o
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	aj = a9
	goto D
p:
	F = 0
	bb = m.G1
	if bb == 2 {
		goto E
	}
	c = f
	al = F
	am = F
F:
	bj = m.G1
	if bj == 2 {
		goto G
	}
	o = F
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	p = al
	i = am
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	q = p
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	J = q
N:
	bw = m.G1
	ap = 0
	if base.B2i32(bw == ap)|base.B2i32(o == ap) != 0 {
		goto O
	}
	r = J
P:
	bz = m.G1
	if base.B2i32(bz == 0)&base.B2i32(r == 2) != 0 {
		L = c
		as = r
		goto Q
	}
	s = r
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 1) != 0 {
		goto S
	}
	ar = c
T:
	t = ar
	K = s
d:
	bD = m.G1
	if bD == 0 {
		goto U
	}
	L = t
	as = K
Q:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	N = L
W:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(o == 2) != 0 {
		goto X
	}
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bS = m.G1
	if bS == 1 {
		y = h
		z = E
		A = f
		B = 0
		goto a
	}
	u = at
	goto q
E:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 12
	bf = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = bg
	al = bi
	am = bh
	goto F
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = Q
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = O
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	at = 0
	goto e
G:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	o = bp
	goto H
I:
	br = m.G0
	an = br - 16
	m.G0 = an
	p = base.B2i32(c&255 == 14)
	i = an
	goto J
K:
	if p != 0 {
		t = c
		K = p
		goto d
	}
	q = base.B2i32(c == 0)
	goto L
M:
	if q != 0 {
		I = q
		goto c
	}
	H = c & 3
	if H != 0 {
		I = H
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 == 20 {
		t = c
		K = H
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = base.B2i32(ao&31 != 5)
	if ao&31 != 5 {
		I = bv
		goto c
	}
	s = c
	goto R
c:
	J = I
	goto N
O:
	m.StepsLeft = b - 1
	bx = Fn6065(m, c, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		O = c
		P = J
		Q = 0
		goto b
	}
	r = bx
	goto P
S:
	m.StepsLeft = b - 1
	bB = Fn7913(m, s)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bC = m.G1
	if bC == aq {
		O = c
		P = s
		Q = aq
		goto b
	}
	ar = bB
	goto T
U:
	m.G0 = i + 16
	at = t
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	bF = *(*int32)(unsafe.Add(a, _consts[41]))
	N = bF
	goto W
X:
	m.StepsLeft = b - 1
	Fn3962(m, N, 16860219, i)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		O = N
		P = as
		Q = 2
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	bU = Fn7901(m, u)
	a = m.M
	b = m.StepsLeft
	au = 1
	bV = m.G1
	if bV == au {
		y = h
		z = u
		A = f
		B = au
		goto a
	}
	v = bU
	goto s
t:
	av = h + 292
	bX = *(*int32)(unsafe.Add(a, uint32(av)))
	j = bX
	w = av
	goto u
v:
	aw = bY
	goto w
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 2) != 0 {
		goto aa
	}
	ab = j
ab:
	cz = m.G1
	if cz == 0 {
		goto ac
	}
ad:
	ac = ab
	goto y
aa:
	ax = 2
	S = 0
	b0 = m.G1
	if b0 == ax {
		goto ae
	}
	d = ax
	U = S
	V = S
af:
	b8 = m.G1
	if b8 == 2 {
		goto ag
	}
	W = S
ah:
	cf = m.G1
	ay = 0
	if base.B2i32(cf == ay)|base.B2i32(W == ay) != 0 {
		goto ai
	}
	e = V
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	X = U
al:
	cj = m.G1
	if cj == 0 {
		goto am
	}
	x = d
	aH = X
an:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
	aI = x
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
f:
	co = m.G1
	if co == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		y = j
		z = w
		A = v
		B = 2
		goto a
	}
	ab = aN
	goto ab
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d = b5
	U = b6
	V = b7
	goto af
h:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aM
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aL
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aN = 0
	goto g
ag:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	W = ce
	goto ah
ai:
	m.StepsLeft = b - 1
	cg = Fn4561(m, 16)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		aJ = d
		aK = U
		aL = V
		aM = 0
		goto h
	}
	e = cg
	goto aj
ak:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(e))) = aR
	X = base.B2i32(d <= 0)
	goto al
am:
	if X != 0 {
		goto f
	}
	Y = 2
	az = 3
	aA = int32(uint32(d) >> (uint(az) % 32))
	aB = aA | int32(uint32(int32(uint32(d)>>(uint(Y)%32))|d|aA)>>(uint(Y)%32))
	aC = 4
	aD = aB | int32(uint32(aB)>>(uint(aC)%32))
	aE = aD | int32(uint32(aD)>>8)
	aF = int32(uint32(aE) >> 16)
	aG = (aE|aF)<<(uint(Y)%32) + aC
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	x = aG << (uint(az) % 32)
	aH = aF
	goto an
ao:
	Z = 1
	m.StepsLeft = b - 1
	cl = Fn4444(m, Z, x)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == Z {
		aJ = x
		aK = aH
		aL = e
		aM = Z
		goto h
	}
	aI = cl
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	goto f
ar:
	aN = e
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	goto ad
z:
	cB = m.G1
	if cB == 2 {
		goto as
	}
	ae = ac
	k = v
	af = n
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	aO = 0
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ag = k
ax:
	cR = m.G1
	aQ = 0
	if base.B2i32(cR == aQ)|base.B2i32(aO == aQ) != 0 {
		goto ay
	}
az:
	cT = m.G1
	if cT == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c3 = m.G1
	if c3 == 1 {
		y = ac
		z = w
		A = v
		B = 3
		goto a
	}
	goto A
as:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	cH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = cG
	k = cH
	af = cI
	goto at
aA:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = af
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto i
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aO = cP
	goto av
aw:
	if 174 < uint32(k) {
		goto aB
	}
	aP = k
aC:
	ag = aP
	goto ax
aB:
	aP = int32(uint32(k) >> 4)
	goto aC
ay:
	m.StepsLeft = b - 1
	Fn7945(m, ae, ag, af)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aA
	}
	goto az
B:
	m.StepsLeft = b
	return n
}
func Fn6713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, d, E, F, G, H, I, g, e, h, q int32
	var r, J, K, L, N, O, P, Q, k, R, S, s, i, t, T, U int32
	var u, v, l, n, c, V, w, W, X, o, Y, p, Z, aa, ab, x int32
	var y, ac, ad, ae, af, ag, ah, f, ai, aj, ak int32
	j = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	g = l0
	e = l1
	h = l2
	q = j
	r = j
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	k = j
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	l = e
	n = q
	c = r
g:
	V = m.G1
	w = 0
	if base.B2i32(V == w)|base.B2i32(k == w) != 0 {
		goto h
	}
	o = g
i:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
k:
	aa = m.G1
	if aa == 0 {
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
	g = E
	e = F
	h = G
	q = I
	r = H
	goto c
a:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 20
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
	s = 16
	i = S - s
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	t = e + 20
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	if T&1 == 0 {
		goto m
	}
	u = t
n:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	if l3&-3 != 0 {
		goto o
	}
	v = 0
p:
	l = v
	n = u
	c = i
	goto g
m:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	u = U
	goto n
o:
	v = 3
	goto p
h:
	m.StepsLeft = b - 1
	W = Fn6606(m, g, h, l)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		x = g
		y = 0
		goto a
	}
	o = W
	goto i
j:
	p = 1
	m.StepsLeft = b - 1
	Fn6602(m, n, o, p)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == p {
		x = o
		y = p
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 4
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.G0 = c + 16
	m.StepsLeft = b
	return ab
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6597(m, j)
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
	Fn4584(m, h-12)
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
	Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
}
func Fn6722(m *base.Module, l0 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[64])))
	D = ar << 2
	goto q
n:
	as = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[64])))
	G = as << 2
	goto o
h:
	I = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	q = o
	r = 3729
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
	aN = Fn7448(m, q, 4135, v, t, v)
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
	a2 = *(*int32)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[64])))
	U = a2 << 2
	goto J
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = a3<<3 + 16 + a4
	goto H
}
func Fn6739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, D, E, F, G, g, H, I, J, K, c, n, e, q, L int32
	var N, O, P, Q, R, S, o, T, d, U, V, r, s, t, h, i int32
	var W, p, u, X, v, Y, Z, aa, w, ab, x, ac, j, k, ad, y int32
	var ae, af, z, A, B, ag, ah, ai, aj, ak, al, l, am, an, ao int32
	f = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
	n = l1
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
	h = e
	i = d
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
	j = h
	k = i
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
	n = I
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
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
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
		j = e
		k = d
		goto a
	}
	if c&3 != 0 {
		j = e
		k = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 12 {
		j = e
		k = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	h = r
	i = s
	goto j
k:
	p = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 18068736 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if u != 0 {
		p = u
		goto u
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn3988(m, i, 18068736)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == 1 {
		z = h
		A = i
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
	if h&1 != 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ab
w:
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(x+8))) = uint8(ac)
	m.StepsLeft = b
	return n
v:
	x = w
	goto w
r:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16873810)
	a = m.M
	b = m.StepsLeft
	y = 1
	ae = m.G1
	if ae == y {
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
func Fn6830(m *base.Module, l0 int32, l1 int32) int32 {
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
	as = Fn8594(m, f, 45, Q, g)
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
	aQ = Fn7482(m, 18697976, q, U)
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
	Fn3982(m, 16846666, 0)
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
	Fn3982(m, 16846666, 0)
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
	be = Fn8746(m, F)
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
func Fn6893(m *base.Module, l0 int32) int32 {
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
	bN = Fn3238(m, s)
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
	bR = Fn3277(m, t)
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
	cp = Fn5881(m, g, o, 3697)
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
	cw = Fn3290(m, c, o)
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
	cA = Fn5912(m, h, o)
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
	c5 = Fn3238(m, C)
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
	c9 = Fn3277(m, D)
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
	dI = Fn5881(m, i, q, 3697)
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
	dP = Fn3290(m, d, q)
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
	dT = Fn5912(m, j, q)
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
func Fn6949(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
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
	n = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8622(m, U, T, aM, P)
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
	cv = Fn6925(m, k, c, W, W, X, W)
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
	cR = Fn7571(m, d)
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
	cY = Fn3537(m, d)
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
	c1 = Fn3544(m, af)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = c2 & 3145728
	E = c1
	goto aw
ax:
	m.StepsLeft = b - 1
	c4 = Fn7569(m, C, D, E, ag)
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
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	F = dz
	G = a4 ^ s - a4
	goto aH
aI:
	ar = 1
	m.StepsLeft = b - 1
	dB = Fn3221(m, F, ar, ar)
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
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn6955(m, f, i, k, g, n, l)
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
	am = Fn6955(m, o, i, k, g, s, t)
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
func Fn6973(m *base.Module, l0 int32, l1 int32) int32 {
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
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aV) <= uint32(o) {
		z = g
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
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
	bm = Fn6065(m, d, 5, 16860276, 3377)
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8622(m, I, H, at, D)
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
	cm = Fn6925(m, j, f, K, K, av, K)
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
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, H, I, J, K, L, e, N, O, P, Q, c, f, o, y, R int32
	var S, T, U, V, W, X, g, Y, h, Z, i, p, aa, j, z, A int32
	var k, q, ab, B, ac, ad, C, r, d, ae, af, l, ag, ah, D, ai int32
	var s, aj, t, E, ak, F, G, al, am, u, v, w, an, ao, ap, aq int32
	var ar, as, n, at, au, av int32
	x = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	c = l0
	f = l1
	o = l2
	y = x
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	g = x
f:
	Y = m.G1
	if Y != 0 {
		goto g
	}
	h = base.B2i32(uint32(c-3) <= 4294967293)
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	i = c
	p = h
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	k = i
	q = p
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(g == B) != 0 {
		goto m
	}
	C = q
n:
	r = k
	d = C
b:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	l = r
p:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	s = l
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	t = s
	E = d
t:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(g == 2) != 0 {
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
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = N
	f = Q
	o = O
	y = P
	goto d
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = w
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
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
	g = X
	goto f
g:
	h = y
	goto h
i:
	if h != 0 {
		t = c
		E = h
		goto t
	}
	i = base.B2i32(uint32(c) < 2)
	p = 0
	goto j
k:
	if i != 0 {
		r = i
		d = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = 0
	A = base.B2i32(j&1 == z)
	if A != z {
		k = j
		q = A
		goto l
	}
	r = j
	d = j >> 1
	goto b
m:
	m.StepsLeft = b - 1
	ac = Fn5870(m, k)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		u = k
		v = q
		w = 0
		goto a
	}
	C = ac
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	l = af
	goto p
q:
	m.StepsLeft = b - 1
	ah = Fn6950(m, o, l, d)
	a = m.M
	b = m.StepsLeft
	D = 1
	ai = m.G1
	if ai == D {
		u = l
		v = d
		w = D
		goto a
	}
	s = ah
	goto r
s:
	m.StepsLeft = b
	return s
u:
	F = 1
	G = 2
	m.StepsLeft = b - 1
	Fn8570(m, t, F, G)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == F {
		u = t
		v = E
		w = G
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, D, E, F, G, H, b, I, J, K, L, N, O, P, Q, q int32
	var e, g, r, s, t, u, v, R, S, T, U, V, W, X, w, Y int32
	var x, y, Z, aa, z, ab, ac, A, ad, B, i, h, j, k, l, n int32
	var o, ae, C, af, ag, p, ah, ai, aj, ak, al, am, an, c, ao, ap int32
	var aq int32
	f = 0
	D = m.G1
	if D == 2 {
		goto a
	}
	q = l0
	e = l1
	g = l2
	r = f
	s = f
	t = f
	u = f
	v = f
b:
	R = m.G1
	if R == 2 {
		goto c
	}
	w = f
d:
	Y = m.G1
	if Y == 0 {
		goto e
	}
	i = q
	h = e
	j = r
	k = s
	l = t
	n = u
	o = v
f:
	ae = m.G1
	C = 0
	if base.B2i32(ae == C)|base.B2i32(w == C) != 0 {
		goto g
	}
	p = h
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 32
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
	q = I
	e = J
	g = K
	r = Q
	s = L
	t = N
	u = O
	v = P
	goto b
j:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 32
	m.StepsLeft = d
	return 0
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	w = X
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+y)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 8
	ab = *(*int32)(unsafe.Add(a, uint32(g+z)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+y)))
	A = *(*int32)(unsafe.Add(a, uint32(e+z)))
	if 2 <= A {
		goto k
	}
	B = e + 16
l:
	i = x
	h = B
	j = ab
	k = ac
	l = x + Z
	n = aa
	o = A
	goto f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = ad
	goto l
g:
	m.StepsLeft = d - 1
	af = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, l, o, h, k, j)
	a = m.M
	d = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto j
	}
	p = af
	goto h
i:
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = p
		m.StepsLeft = d
		return 1
	}
	m.StepsLeft = d
	return 0
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, H, aq, ar, v, I, as, at, au, av, aw, ax int32
	var ay, j, az, aA, J, aB, c, K, aC, aD, k, aE, L, N, aF, aG int32
	var w, aH, l, aI, n, aJ, aK, aL, aM, aN, x, aO, aP, aQ, f, O int32
	var P, aR, aS, aT, aU, aV, aW, aX, g, aY, aZ, Q, R, d, S, h int32
	var a0, a1, a2, T, a3, a4, y, a5, o, a6, i, a7, a8, U, a9, p int32
	var ba, V, bb, q, bc, bd, be, z, bf, A, bg, bh, bi, r, s, t int32
	var bj, bk, bl, bm, bn, bo, B, bp, bq, br, W, X, bs, C, bt, Y int32
	var bu, u, bv, Z, bw, bx, by, bz, bA, aa, bB, bC, e, ab, bD, bE int32
	var bF, bG, bH, bI, bJ, ac, bK, bL, D, bM, bN, E, bO, ad, ae, bP int32
	var bQ, af, ag, bR, bS, bT, bU, bV, bW, bX, ah, bY, bZ, b0, ai, b1 int32
	var aj, b2, b3, F, G, b4, b5, b6, b7, b8, b9, ak, ca, cb, cc int32
	al = m.G1
	if al == 2 {
		goto f
	}
	v = l0
	I = l1
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	j = 0
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	c = I
	K = l2
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	k = v
m:
	aE = m.G1
	L = 0
	if base.B2i32(aE == L)|base.B2i32(j == L) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	w = k
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	l = w
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	C = l
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	u = C
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	aj = u
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = aq
	I = ar
	goto g
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = G
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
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
	j = ay
	goto i
j:
	aA = m.G0
	J = aA - 16
	m.G0 = J
	aB = *(*int32)(unsafe.Add(a, _consts[65]))
	c = J
	K = aB
	goto k
l:
	if K != 0 {
		w = v
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[53]))
	k = aD
	goto m
n:
	N = 0
	m.StepsLeft = b - 1
	Fn3962(m, k, 16895215, N)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		F = k
		G = N
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	l = c + 12
	goto s
t:
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto B
	}
	f = l
	O = n
	P = n
C:
	aR = m.G1
	if aR == 2 {
		goto D
	}
	g = n
E:
	aY = m.G1
	if aY == 0 {
		goto F
	}
	d = O
	S = n
	h = P
G:
	a0 = m.G1
	if a0 == 0 {
		goto H
	}
I:
	a2 = m.G1
	T = 0
	if base.B2i32(a2 == T)|base.B2i32(g == T) != 0 {
		goto J
	}
	y = d
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
M:
	o = y
N:
	a6 = m.G1
	if a6 != 0 {
		goto O
	}
	i = h + 12
P:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	p = o
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
	q = p
T:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 2) != 0 {
		goto U
	}
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	z = q
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	A = z
Z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto aa
	}
ab:
	bi = m.G1
	if bi == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	bs = m.G1
	if bs == X {
		F = l
		G = X
		goto b
	}
	C = W
	goto u
B:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f = aO
	O = aP
	P = aQ
	goto C
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	W = 0
	goto c
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	g = aX
	goto E
F:
	aZ = m.G0
	Q = aZ - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	d = R
	S = base.B2i32(R == 0)
	h = Q
	goto G
H:
	if S != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1&31 == 5 {
		o = d
		goto N
	}
d:
	goto I
J:
	m.StepsLeft = b - 1
	a3 = Fn6063(m, d, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		r = f
		s = d
		t = 0
		goto a
	}
	y = a3
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	goto M
O:
	i = f
	goto P
Q:
	m.StepsLeft = b - 1
	a8 = Fn7583(m, o, i)
	a = m.M
	b = m.StepsLeft
	U = 1
	a9 = m.G1
	if a9 == U {
		r = i
		s = o
		t = U
		goto a
	}
	p = a8
	goto R
S:
	if p != 0 {
		z = p
		goto X
	}
	V = *(*int32)(unsafe.Add(a, _consts[56]))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bb != 0 {
		A = V
		goto Z
	}
	q = V
	goto T
U:
	m.StepsLeft = b - 1
	Fn3962(m, q, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		r = i
		s = q
		t = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = h + 16
	W = z
	goto c
aa:
	m.StepsLeft = b - 1
	Fn3962(m, A, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		r = i
		s = A
		t = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	u = Y
	goto w
x:
	Z = 0
	bw = m.G1
	if bw == 2 {
		goto ad
	}
	e = u
	ab = Z
ae:
	bD = m.G1
	if bD == 2 {
		goto af
	}
	ac = Z
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	D = ab
ai:
	bM = m.G1
	if bM == 0 {
		goto aj
	}
	E = D
ak:
	bO = m.G1
	ad = 0
	if base.B2i32(bO == ad)|base.B2i32(ac == ad) != 0 {
		goto al
	}
	af = e
am:
	ag = af
an:
	bR = m.G1
	if bR == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b1 = m.G1
	if b1 == 1 {
		F = u
		G = 2
		goto b
	}
	aj = ai
	goto y
ad:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	bC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e = bB
	ab = bC
	goto ae
ap:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = E
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 8
	ai = 0
	goto e
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ac = bJ
	goto ag
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	D = base.B2i32(bL&18432 == 2048)
	goto ai
aj:
	if D != 0 {
		ag = e
		goto an
	}
	m.StepsLeft = b - 1
	bN = Fn6026(m, e)
	a = m.M
	b = m.StepsLeft
	E = bN
	goto ak
al:
	ae = 1
	m.StepsLeft = b - 1
	bP = Fn7501(m, E, e, ae)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == ae {
		goto ap
	}
	af = bP
	goto am
ao:
	ai = ag
	goto e
z:
	b3 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b3+556))) = aj
	m.G0 = c + 16
	goto A
}
func Fn7206(m *base.Module, l0 int32) {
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
	if q == 18074364 {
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
	Fn3988(m, h, 18074364)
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
	aJ = Fn4444(m, N, 16)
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
	aN = Fn4444(m, 10, 4)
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
	Fn3989(m, i, 16828005)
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
func Fn7234(m *base.Module, l0 int32) int32 {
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
	if l == 18074428 {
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
	Fn3988(m, h, 18074428)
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
	Fn3989(m, i, 16915162)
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
func Fn7330(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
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
	g = 16908882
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
	a7 = Fn9825(m, g)
	a = m.M
	b = m.StepsLeft
	x = e
	y = e + 8
	z = a7
	goto L
M:
	V = 0
	m.StepsLeft = b - 1
	a9 = Fn7504(m, y, g, z, V)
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
	bc = Fn5708(m, q, A)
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
	bq = *(*int32)(unsafe.Add(a, _consts[67]))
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
	bH = Fn8507(m, s, B, C, ad, C)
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
	Fn3399(m, D, E, ak)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ae
	}
	goto e
A:
	cm = *(*int32)(unsafe.Add(a, _consts[68]))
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
	cD = Fn8507(m, u, F, G, ao, G)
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
	c6 = Fn3402(m, I, au, J)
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
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4132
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
	X = Fn7412(m, n, j, k)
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
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4132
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
	X = Fn7412(m, n, k, h)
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
func Fn7579(m *base.Module, l0 int32) {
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
	S = Fn3537(m, f)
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
		aa = *(*int32)(unsafe.Add(a, _consts[41]))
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
	W = *(*int32)(unsafe.Add(a, _consts[69]))
	if W <= x {
		d = 0
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[70])))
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
	Fn3962(m, i, 16798034, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[62]))
	o = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn3962(m, o, 16816717, e)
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
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn7592(m, c, f, i)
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
	af = Fn7591(m, c, l, n)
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
	Fn7577(m, o, c)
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
func Fn7657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aG, aH, aI, aJ, aK, o, aL, aM, aN, aO, e, d, Y, p, aP int32
	var aQ, aR, aS, aT, aU, aV, q, aW, r, aX, Z, aa, ab, D, E, F int32
	var G, aY, ac, H, aZ, a0, a1, a2, a3, f, a4, a5, a6, a7, a8, a9 int32
	var s, t, I, u, J, ad, ba, h, bb, bc, bd, be, bf, bg, bh, K int32
	var bi, ae, L, bj, bk, c, bl, bm, af, i, bn, N, O, ag, bo, P int32
	var ah, bp, ai, bq, br, aj, ak, al, am, bs, bt, bu, bv, bw, bx, g int32
	var by, bz, bA, an, bB, ao, v, j, bC, bD, ap, aq, bE, w, bF, bG int32
	var bH, bI, bJ, k, bK, bL, bM, bN, bO, l, x, ar, Q, R, bP, y int32
	var bQ, bR, bS, bT, bU, bV, bW, S, bX, as, bY, bZ, z, b0, b1, at int32
	var au, av, b2, b3, aw, b4, ax, b5, ay, az, b6, aA, aB, b7, b8, b9 int32
	var ca, cb, cc, n, cd, ce, cf, aC, aD, cg, T, ch, A, ci, cj, ck int32
	var aE, cl, aF, U, V, W, X, cm, cn, co, cp, cq, cr, B, cs, ct int32
	var cu int32
	C = 0
	aG = m.G1
	if aG == 2 {
		goto i
	}
	e = l0
	d = l1
	Y = C
	p = C
j:
	aP = m.G1
	if aP == 2 {
		goto k
	}
	q = C
l:
	aW = m.G1
	if aW != 0 {
		goto m
	}
	r = base.B2i32(d == 0)
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	F = r
	G = p
p:
	aY = m.G1
	ac = 0
	if base.B2i32(aY == ac)|base.B2i32(q == ac) != 0 {
		goto q
	}
	ao = F
r:
	v = G
	j = ao
s:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto t
	}
	ap = base.B2i32(j != 2)
u:
	if ap != 0 {
		goto v
	}
	aq = 1
w:
	if aq != 0 {
		goto x
	}
	A = e
y:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	aE = A
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 16
	aK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aL
	d = aO
	Y = aM
	p = aN
	goto j
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = X
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = W
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	m.StepsLeft = b
	return 0
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = aV
	goto l
m:
	r = Y
	goto n
o:
	if r != 0 {
		D = r
		E = p
		goto b
	}
	Z = d & 3
	if Z != 0 {
		D = Z
		E = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = base.B2i32(aa&31 == 5)
	if aa&31 == 5 {
		v = ab
		j = d
		goto s
	}
	D = d
	E = ab
b:
	F = D
	G = E
	goto p
q:
	H = 0
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	s = d
	t = 5
	I = 16860276
	u = 3377
	J = H
	ad = H
D:
	ba = m.G1
	if ba != 0 {
		goto E
	}
	h = 2
F:
	bb = m.G1
	if bb == 2 {
		goto G
	}
	K = H
H:
	bi = m.G1
	ae = 0
	if base.B2i32(bi == ae)|base.B2i32(K == ae) != 0 {
		goto I
	}
	c = J
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	P = t
	ah = h
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(K == 1) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		U = e
		V = F
		W = G
		X = 0
		goto a
	}
	ao = an
	goto r
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = am
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	an = 0
	goto c
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = a4
	t = a5
	I = a6
	u = a7
	J = a8
	ad = a9
	goto D
E:
	h = ad
	goto F
G:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	K = bh
	goto H
I:
	L = 0
	m.StepsLeft = b - 1
	bj = Fn8731(m, s, u, L, L)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		aj = t
		ak = h
		al = J
		am = L
		goto d
	}
	c = bj
	goto J
K:
	switch c - 2 {
	case 0, 8:
		ag = h
		goto P
	default:
	}
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	N = h
	O = bm & 31
f:
	if O != t {
		goto Q
	}
	ag = c
P:
	an = ag
	goto c
Q:
	m.StepsLeft = b - 1
	bo = Fn7916(m, u)
	a = m.M
	b = m.StepsLeft
	P = bo
	ah = N
	goto L
e:
	af = 1
	i = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(i) <= 5)&(int32(base.Ui32(int32(43))>>(uint(i)%32))&af) == 0 {
		N = i
		O = c&af | 20
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[60])))
	N = i
	O = bn
	goto f
M:
	m.StepsLeft = b - 1
	Fn4009(m, s, I, P, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bq = m.G1
	if bq == ai {
		aj = P
		ak = ah
		al = c
		am = ai
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = v
	goto u
v:
	aq = bC
	goto w
x:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto R
	}
	T = e
S:
	ch = m.G1
	if ch == 0 {
		goto T
	}
	A = T
	goto y
R:
	w = 0
	bF = m.G1
	if bF == 2 {
		goto U
	}
	l = e
	x = d
	ar = w
	Q = w
	R = w
V:
	bP = m.G1
	if bP != 0 {
		goto W
	}
	y = 2
X:
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	S = w
Z:
	bX = m.G1
	as = 0
	if base.B2i32(bX == as)|base.B2i32(S == as) != 0 {
		goto aa
	}
	z = Q
ab:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto ac
	}
	at = base.B2i32(z&-9 == 2)
ad:
	if at != 0 {
		goto ae
	}
	au = 1
af:
	if au != 0 {
		goto ag
	}
	az = y
ah:
	b6 = m.G1
	if b6 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = 1
	cg = m.G1
	if cg == aD {
		U = e
		V = j
		W = v
		X = aD
		goto a
	}
	T = aC
	goto S
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = bK
	x = bO
	ar = bL
	Q = bM
	R = bN
	goto V
h:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aB
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aC = 0
	goto g
W:
	y = ar
	goto X
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	S = bW
	goto Z
aa:
	m.StepsLeft = b - 1
	bY = Fn8095(m, 1812, l, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aA = Q
		aB = 0
		goto h
	}
	z = bY
	goto ab
ac:
	at = R
	goto ad
ae:
	au = b0
	goto af
ag:
	av = 1
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(S == av) != 0 {
		goto aj
	}
	ax = l
ak:
	b5 = m.G1
	if b5 != 0 {
		goto al
	}
	ay = av - ax<<1
am:
	az = ay
	goto ah
aj:
	m.StepsLeft = b - 1
	b3 = Fn3232(m, z, l, x)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b4 = m.G1
	if b4 == aw {
		aA = z
		aB = aw
		goto h
	}
	ax = b3
	goto ak
al:
	ay = y
	goto am
ai:
	aC = az
	goto g
T:
	m.StepsLeft = b
	return T
z:
	m.StepsLeft = b - 1
	cj = Fn7609(m, A, j)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		U = A
		V = j
		W = v
		X = 2
		goto a
	}
	aE = cj
	goto A
B:
	aF = 1
	m.StepsLeft = b
	return aE<<(uint(aF)%32) | aF
}
func Fn7665(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, _consts[41]))
	k = aw
	goto o
p:
	P = 0
	m.StepsLeft = b - 1
	Fn3962(m, k, 16845223, P)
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
	aT = Fn6948(m, n, q, y, y)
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
	aZ = Fn7589(m, s, h)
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
	a3 = Fn3238(m, e)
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
	bj = Fn8594(m, f, 143, Z, g)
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
func Fn7675(m *base.Module, l0 int32) int32 {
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
	Y = Fn7592(m, c, y, j)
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
	af = Fn7591(m, c, l, n)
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
	Fn7577(m, o, c)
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
func Fn7722(m *base.Module, l0 int32) int32 {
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
	aq = Fn3537(m, c)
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
	at = *(*int32)(unsafe.Add(a, _consts[69]))
	if at <= H {
		t = 0
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(H<<4)+uint32(_consts[70])))
	t = au
b:
	k = t
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn3580(m, s, q, 0, k)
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
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aP
	goto A
B:
	u = 1
	m.StepsLeft = b - 1
	aR = Fn3221(m, n, u, u)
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
func Fn7825(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = Fn3537(m, b)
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
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[70])))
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
	aq = Fn7509(m, h, s, r)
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
func Fn7826(m *base.Module, l0 int32, l1 int32) int32 {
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
	ah = Fn3537(m, b)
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
	ak = *(*int32)(unsafe.Add(a, _consts[69]))
	if ak <= D {
		q = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[70])))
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
	aq = Fn7509(m, h, s, r)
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
func Fn7854(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ac, ad, ae, af, ag, r, ah, ai, aj, c, s, t, ak, al, am int32
	var an, ao, ap, aq, u, ar, D, e, as, at, au, av, aw, f, ax, ay int32
	var az, aA, v, E, F, G, aB, aC, aD, aE, aF, aG, aH, w, aI, aJ int32
	var x, aK, g, h, y, i, aL, H, aM, aN, j, aO, aP, I, J, aQ int32
	var aR, K, aS, L, N, aT, O, P, aU, aV, aW, aX, aY, aZ, k, a0 int32
	var a1, a2, Q, a3, l, a4, a5, z, a6, d, a7, a8, R, A, a9, S int32
	var n, ba, B, bb, T, o, U, bc, bd, p, be, V, W, bf, bg, X int32
	var bh, bi, Y, Z, aa, ab, bj, bk, bl, bm, bn, bo, C, bp, bq, br int32
	_ = bg
	q = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	c = l0
	s = q
	t = q
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	u = q
h:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(u == D) != 0 {
		goto i
	}
	l = s
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	z = t
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	V = c
	W = z
n:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(u == 1) != 0 {
		goto o
	}
a:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = ah
	s = aj
	t = ai
	goto f
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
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
	u = aq
	goto h
i:
	e = 0
	as = m.G1
	if as == 2 {
		goto q
	}
	v = c
	E = e
	F = e
	G = e
r:
	aB = m.G1
	if aB == 2 {
		goto s
	}
	w = e
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	g = v
	h = E
	y = F
	i = G
v:
	aL = m.G1
	H = 0
	if base.B2i32(aL == H)|base.B2i32(w == H) != 0 {
		goto w
	}
	j = g
x:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto y
	}
	I = base.B2i32(j == 2)
z:
	if I != 0 {
		goto A
	}
	J = 1
B:
	if J != 0 {
		goto C
	}
	N = h
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		Y = c
		Z = s
		aa = t
		ab = 0
		goto b
	}
	l = Q
	goto j
q:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = ax
	E = aA
	F = ay
	G = az
	goto r
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = P
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	Q = 0
	goto c
s:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = aH
	goto t
u:
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	m.StepsLeft = b - 1
	aK = Fn6025(m, v)
	a = m.M
	b = m.StepsLeft
	g = aK
	h = 2
	y = x
	i = x + 15
	goto v
w:
	m.StepsLeft = b - 1
	aM = Fn8399(m, g, i, 4621)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		O = g
		P = 0
		goto d
	}
	j = aM
	goto x
y:
	I = i
	goto z
A:
	J = aO
	goto B
C:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto F
	}
	L = h
G:
	N = L
	goto D
F:
	m.StepsLeft = b - 1
	aR = Fn7529(m, j)
	a = m.M
	b = m.StepsLeft
	K = 1
	aS = m.G1
	if aS == K {
		O = j
		P = K
		goto d
	}
	L = aR
	goto G
E:
	m.G0 = y + 16
	Q = N
	goto c
k:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	z = a5 & 32
	goto l
m:
	if z == 0 {
		goto H
	}
	B = c
I:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bb&1 != 0 {
		goto J
	}
	T = 96
K:
	o = *(*int32)(unsafe.Add(a, uint32(T+B)))
	if o == 2 {
		goto a
	}
	U = o + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bc&1 == 0 {
		goto L
	}
	p = U
M:
	if p == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if be&-3 == 0 {
		goto a
	}
	V = p
	W = o
	goto n
H:
	d = c
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7&8223 != 8194 {
		goto a
	}
	if d == 0 {
		goto O
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if a8&8220 != 0 {
		goto P
	}
	S = d
Q:
	n = S
R:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n+94))))
	if ba&32 == 0 {
		d = n
		goto N
	}
	B = n
	goto I
O:
	n = 0
	goto R
P:
	R = d
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(R+20)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if a9&8220 != 0 {
		R = A
		goto S
	}
	S = A
	goto Q
J:
	T = 104
	goto K
L:
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	p = bd
	goto M
o:
	m.StepsLeft = b - 1
	bg = Fn7534(m, l, 16964895, 20)
	a = m.M
	b = m.StepsLeft
	X = 1
	bh = m.G1
	if bh == X {
		Y = V
		Z = l
		aa = W
		ab = X
		goto b
	}
	goto a
p:
	m.StepsLeft = b
	return l
}
func Fn7891(m *base.Module, l0 int32, l1 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aA
	j = G ^ g - G
	goto A
B:
	r = 1
	m.StepsLeft = b - 1
	aC = Fn3221(m, i, r, r)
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
	aS = Fn7861(m, c, k, 0)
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
	Fn7862(m, c, v)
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
func Fn7995(m *base.Module, l0 int32, l1 int32) int32 {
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
	if r == 18077952 {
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
	Fn3988(m, i, 18077952)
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
	Fn3989(m, c, 16782508)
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
func Fn8178(m *base.Module, l0 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var Q, b, v, f, w, x, y, z, A, k, B, R, p, g, C, D int32
	var q, S, T, E, U, c, F, h, G, H, I, J, K, l, L, V int32
	var r, i, N, O, s, W, X, P, Y, d, Z, t, n, e, aa, u int32
	var o int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	Q = m.G0
	b = Q - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f != 0 {
		goto h
	}
	w = -6
i:
	x = 7
	y = v + w + x
	z = base.I32_div_s(y, x)
	A = 0
	if A < z {
		goto j
	}
	k = A
k:
	B = 7
	R = base.I32_rem_s(v, B)
	p = f - R
	if p < 0 {
		goto l
	}
	g = p
m:
	if 6 < uint32(g) {
		e = k
		goto a
	}
	if int32(1)<<(uint(g)%32)&28 == 0 {
		goto n
	}
	e = k + 1
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa != 11 {
		o = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if base.B2i32(f == 1)&base.B2i32(uint32(u-29) < 3) != 0 {
		goto e
	}
	if base.B2i32(f == 2)&base.B2i32(u&-2 == 30) != 0 {
		goto e
	}
	if f != 3 {
		o = e
		goto c
	}
	if u != 31 {
		o = e
		goto c
	}
e:
	o = 1
c:
	m.G0 = b + 48
	m.StepsLeft = j
	return o
h:
	w = 1 - f
	goto i
j:
	k = z
	goto k
l:
	g = p + B
	goto m
n:
	if int32(1)<<(uint(g)%32)&97 == 0 {
		e = k
		goto a
	}
	if 6 < y {
		e = k
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 11
	if g != 0 {
		goto o
	}
	C = 6
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 31
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D - 1
	q = D + 1899
	S = base.I32_rem_s(q, int32(100))
	if q&3 == 0 {
		goto q
	}
r:
	T = base.I32_rem_s(q, int32(400))
	E = base.B2i32(T == 0) | 364
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	U = m.G0
	c = U - 48
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if h != 0 {
		goto t
	}
	G = -6
u:
	H = 7
	I = F + G + H
	J = base.I32_div_s(I, H)
	K = 0
	if K < J {
		goto v
	}
	l = K
w:
	L = 7
	V = base.I32_rem_s(F, L)
	r = h - V
	if r < 0 {
		goto x
	}
	i = r
y:
	if 6 < uint32(i) {
		d = l
		goto b
	}
	if int32(1)<<(uint(i)%32)&28 == 0 {
		goto z
	}
	d = l + 1
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Z != 11 {
		n = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if base.B2i32(h == 1)&base.B2i32(uint32(t-29) < 3) != 0 {
		goto f
	}
	if base.B2i32(h == 2)&base.B2i32(t&-2 == 30) != 0 {
		goto f
	}
	if h != 3 {
		n = d
		goto d
	}
	if t != 31 {
		n = d
		goto d
	}
f:
	n = 1
d:
	m.G0 = c + 48
	e = n
	goto a
o:
	C = g - 1
	goto p
q:
	if S != 0 {
		E = 365
		goto s
	}
	goto r
t:
	G = 1 - h
	goto u
v:
	l = J
	goto w
x:
	i = r + L
	goto y
z:
	if int32(1)<<(uint(i)%32)&97 == 0 {
		d = l
		goto b
	}
	if 6 < I {
		d = l
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 11
	if i != 0 {
		goto A
	}
	N = 6
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 31
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O - 1
	s = O + 1899
	W = base.I32_rem_s(s, int32(100))
	if s&3 == 0 {
		goto C
	}
g:
	X = base.I32_rem_s(s, int32(400))
	P = base.B2i32(X == 0) | 364
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	m.StepsLeft = j - 1
	Y = Fn8178(m, c)
	a = m.M
	j = m.StepsLeft
	d = Y
	goto b
A:
	N = i - 1
	goto B
C:
	if W != 0 {
		P = 365
		goto D
	}
	goto g
	goto g
}
func Fn8222(m *base.Module, l0 int32, l1 int32) int32 {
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
	if u == 18079216 {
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
	Fn3988(m, l, 18079216)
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
	Fn3989(m, c, 16876733)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	a6 = Fn6026(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	E = a5
	goto S
T:
	m.StepsLeft = b - 1
	Fn3962(m, E, 16994321, j)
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
	if x == 18079216 {
		ai = x
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if ah != 0 {
		x = ah
		goto Z
	}
d:
	bo = *(*int32)(unsafe.Add(a, _consts[71]))
	y = bo
	goto o
p:
	K = 1
	m.StepsLeft = b - 1
	bq = Fn8266(m, y, w, d, K)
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
	bu = *(*int32)(unsafe.Add(a, _consts[41]))
	N = bu
	goto u
v:
	m.StepsLeft = b - 1
	Fn3962(m, N, 16938127, 0)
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
func Fn8232(m *base.Module, l0 int32) int32 {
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
	if y == 18079216 {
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
	Fn3988(m, o, 18079216)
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
	Fn3989(m, c, 16876733)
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
	ba = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	bb = Fn6026(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	O = ba
	goto T
U:
	m.StepsLeft = b - 1
	Fn3962(m, O, 16994321, l)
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
	bt = Fn8184(m, d)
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
	bx = Fn8201(m, A)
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
	bB = Fn8202(m, U)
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
func Fn8255(m *base.Module, l0 int32) int32 {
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
	if w == 18079216 {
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
	Fn3988(m, l, 18079216)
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
	Fn3989(m, c, 16876733)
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
	bl = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	bm = Fn6026(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	K = bl
	goto K
L:
	m.StepsLeft = b - 1
	Fn3962(m, K, 16994321, j)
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
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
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
	y = 18079216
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
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	bW = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	V = bY
	W = U
	goto W
X:
	m.StepsLeft = b - 1
	b0 = Fn4443(m, V, S, T, y)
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
func Fn8385(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, _consts[72]))
	if ag != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[72]))
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	f = Fn9833(m, 28)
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
	aF = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[73])))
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
	j = Fn9833(m, int32(int64(ac<<(uint(A)%32))+int64(int32(20))))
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
	Fn9834(m, l0)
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
	Fn9834(m, l0)
	a = m.M
	b = m.StepsLeft
	v = 0
	goto f
k:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn9834(m, at)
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
	ap = Fn8386(m, g, c)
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
	r = Fn8386(m, c, c)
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
	aJ = 18733376
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	if k != 0 {
		goto H
	}
	ai = f
I:
	*(*int32)(unsafe.Add(a, _consts[72])) = ai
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
	Fn9834(m, w)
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
	Fn9834(m, g)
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
func Fn8409(m *base.Module, l0 int32) int32 {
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
		d = 18731348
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
	v = 18732892
u:
	d = v
	goto a
s:
	d = 18731344
	goto a
r:
	d = 18731340
	goto a
t:
	v = 18731276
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
	X = Fn8399(m, h, o, 4621)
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
func Fn8440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn7436(m, k, c, e)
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
	al = *(*int32)(unsafe.Add(a, _consts[44]))
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	if z != 0 {
		o = z
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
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
	D = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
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
	Fn4436(m, g, e)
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
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	if v != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	if Y != 0 {
		goto a
	}
	Z = m.G0
	k = 16
	l = Z - k
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn8462(m, b, e, g, z)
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
	Fn8462(m, b, 4649, o, p)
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
func Fn8637(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bh = *(*int32)(unsafe.Add(a, _consts[42]))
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
	bk = Fn7967(m, e)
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
	Fn4436(m, r, d)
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
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn8638(m, i, j, k, t)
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
	ad = Fn8685(m, 2, c, k)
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
func Fn8751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	ad = Fn6382(m, f, l, y, -1)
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	s = g + 8
	t = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn8753(m, 4720, s, r, t)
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
func Fn8752(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[8]))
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
	al = Fn8737(m, j, g, q, p, o, k, n)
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
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ad = Fn6382(m, f, k, y, -1)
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	r = g + 8
	s = z
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn8753(m, 4720, r, q, s)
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
func Fn8835(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aN, w, af, x, ag, aO, l, aP, y, aQ, aR, z, e, aS, aT int32
	var aU, aV, aW, ah, ai, A, aX, B, aj, C, ak, aY, n, aZ, D, a0 int32
	var a1, E, f, a2, a3, a4, a5, a6, al, am, F, a7, G, an, H, ao int32
	var a8, o, a9, I, ba, bb, J, g, bc, bd, be, bf, bg, ap, c, bh int32
	var aq, bi, ar, bj, d, bk, as, bl, at, bm, K, bn, L, au, N, av int32
	var bo, p, bp, q, bq, br, aw, bs, bt, bu, bv, ax, bw, ay, bx, O int32
	var by, r, az, h, bz, bA, bB, bC, bD, aA, aB, P, bE, Q, bF, R int32
	var aC, S, aD, bG, s, bH, T, bI, bJ, U, i, bK, bL, bM, bN, bO int32
	var aE, aF, V, bP, W, aG, X, aH, bQ, t, bR, Y, bS, bT, Z, j int32
	var bU, bV, bW, bX, bY, aI, aJ, aa, bZ, ab, aK, ac, aL, b0, u, b1 int32
	var ad, b2, b3, ae, k, b4, b5, b6, b7, b8, aM int32
	if l0 == 0 {
		goto h
	}
	v = 0
	aN = m.G0
	w = aN - 16
	m.G0 = w
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	if af == v {
		goto x
	}
	l = af
y:
	if l != 0 {
		goto z
	}
A:
	y = l
i:
	m.StepsLeft = b - 1
	aQ = Fn4417(m, y)
	a = m.M
	b = m.StepsLeft
	z = aQ
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if aS == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	if aU == z {
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if aV&128 == 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&31 != 30 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
a:
	m.G0 = w + 16
	ai = l0 + 552
	A = 0
	aX = m.G0
	B = aX - 16
	m.G0 = B
	aj = *(*int32)(unsafe.Add(a, _consts[42]))
	if aj == A {
		goto C
	}
	n = aj
D:
	if n != 0 {
		goto E
	}
F:
	D = n
k:
	m.StepsLeft = b - 1
	a0 = Fn4417(m, D)
	a = m.M
	b = m.StepsLeft
	E = a0
G:
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if a2 == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+36)))
	if a4 == E {
		goto l
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if a5&128 == 0 {
		goto b
	}
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6&31 != 30 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = al
b:
	m.G0 = B + 16
	am = l0 + 716
	F = 0
	a7 = m.G0
	G = a7 - 16
	m.G0 = G
	an = *(*int32)(unsafe.Add(a, _consts[42]))
	if an == F {
		goto H
	}
	o = an
I:
	if o != 0 {
		goto J
	}
K:
	I = o
m:
	m.StepsLeft = b - 1
	ba = Fn4417(m, I)
	a = m.M
	b = m.StepsLeft
	J = ba
L:
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bc == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+36)))
	if be == J {
		goto n
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if bf&128 == 0 {
		goto c
	}
n:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if bg&31 != 30 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ap == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
c:
	m.G0 = G + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	if c != 0 {
		goto M
	}
N:
	d = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if d != 0 {
		goto O
	}
P:
	K = 0
	bn = m.G0
	L = bn - 16
	m.G0 = L
	au = *(*int32)(unsafe.Add(a, _consts[42]))
	if au == K {
		goto Q
	}
	p = au
R:
	if p != 0 {
		goto S
	}
T:
	q = p
o:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if bq == 1 {
		goto U
	}
V:
	if q == 0 {
		goto W
	}
	ax = q + 328
X:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bw
Y:
	O = ay
Z:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	r = l0 + 260
	az = 65
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if bz&31 != 30 {
		goto g
	}
	if by&1 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+36)))
	if bB == O {
		goto p
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bC&128 == 0 {
		aA = h
		goto ab
	}
p:
	bD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aA = bD
ab:
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
g:
	aB = az - 1
	if aB != 0 {
		r = r + 4
		az = aB
		goto aa
	}
	m.G0 = L + 16
	P = l0 + 560
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if bE == 0 {
		goto h
	}
	Q = 0
	bF = m.G0
	R = bF - 16
	m.G0 = R
	aC = *(*int32)(unsafe.Add(a, _consts[42]))
	if aC == Q {
		goto ac
	}
	s = aC
ad:
	if s != 0 {
		goto ae
	}
af:
	T = s
q:
	m.StepsLeft = b - 1
	bI = Fn4417(m, T)
	a = m.M
	b = m.StepsLeft
	U = bI
ag:
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bK == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	if bM == U {
		goto r
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bN&128 == 0 {
		goto d
	}
r:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 30 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aE == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
d:
	m.G0 = R + 16
	aF = l0 + 564
	V = 0
	bP = m.G0
	W = bP - 16
	m.G0 = W
	aG = *(*int32)(unsafe.Add(a, _consts[42]))
	if aG == V {
		goto ah
	}
	t = aG
ai:
	if t != 0 {
		goto aj
	}
ak:
	Y = t
s:
	m.StepsLeft = b - 1
	bS = Fn4417(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = bS
al:
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bU == 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+36)))
	if bW == Z {
		goto t
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bX&128 == 0 {
		goto e
	}
t:
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY&31 != 30 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aI == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aI
e:
	m.G0 = W + 16
	aJ = l0 + 568
	aa = 0
	bZ = m.G0
	ab = bZ - 16
	m.G0 = ab
	aK = *(*int32)(unsafe.Add(a, _consts[42]))
	if aK == aa {
		goto am
	}
	u = aK
an:
	if u != 0 {
		goto ao
	}
u:
	ad = u
v:
	m.StepsLeft = b - 1
	b2 = Fn4417(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = b2
ap:
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if b4 == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+36)))
	if b6 == ae {
		goto w
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if b7&128 == 0 {
		goto f
	}
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b8&31 != 30 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aM
f:
	m.G0 = ab + 16
h:
	m.StepsLeft = b
	return
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(l+328)))
	z = aR
	goto B
x:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		y = v
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if ag == 0 {
		y = v
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	l = aO
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, _consts[45]))
	if aP == 0 {
		goto aq
	}
	goto A
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(n+328)))
	E = a1
	goto G
C:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	if C == 0 {
		D = A
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if ak == 0 {
		D = A
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	n = aY
	goto D
E:
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	if aZ == 0 {
		goto ar
	}
	goto F
as:
	bb = *(*int32)(unsafe.Add(a, uint32(o+328)))
	J = bb
	goto L
H:
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	if H == 0 {
		I = F
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if ao == 0 {
		I = F
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	o = a8
	goto I
J:
	a9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a9 == 0 {
		goto as
	}
	goto K
M:
	if c != 0 {
		goto at
	}
au:
	goto N
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh != 0 {
		goto av
	}
aw:
	aq = c + 8
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bi != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn4499(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c+16)
	a = m.M
	b = m.StepsLeft
	ar = c + 20
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn4499(m, c+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, c - -64)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn4499(m, c)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4499(m, aq)
	a = m.M
	b = m.StepsLeft
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4499(m, ar)
	a = m.M
	b = m.StepsLeft
	goto aA
O:
	if d != 0 {
		goto aB
	}
aC:
	goto P
aB:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk != 0 {
		goto aD
	}
aE:
	as = d + 8
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if bl != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn4499(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d+16)
	a = m.M
	b = m.StepsLeft
	at = d + 20
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if bm != 0 {
		goto aH
	}
aI:
	m.StepsLeft = b - 1
	Fn4499(m, d+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4499(m, d - -64)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4499(m, d)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4499(m, as)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4499(m, at)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	bx = *(*int32)(unsafe.Add(a, uint32(p+328)))
	O = bx
	goto Z
Q:
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N == 0 {
		q = K
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if av == 0 {
		q = K
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(av+12)))
	p = bo
	goto R
S:
	bp = *(*int32)(unsafe.Add(a, _consts[45]))
	if bp == 0 {
		goto aJ
	}
	goto T
U:
	br = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = br + 616
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bs != 0 {
		ax = aw
		goto X
	}
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, _consts[44]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+328)))
	ay = bv
	goto Y
aK:
	bJ = *(*int32)(unsafe.Add(a, uint32(s+328)))
	U = bJ
	goto ag
ac:
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aD == 0 {
		T = Q
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	s = bG
	goto ad
ae:
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	if bH == 0 {
		goto aK
	}
	goto af
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(t+328)))
	Z = bT
	goto al
ah:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aH == 0 {
		Y = V
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	t = bQ
	goto ai
aj:
	bR = *(*int32)(unsafe.Add(a, _consts[45]))
	if bR == 0 {
		goto aL
	}
	goto ak
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(u+328)))
	ae = b3
	goto ap
am:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	if ac == 0 {
		ad = aa
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aL == 0 {
		ad = aa
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	u = b0
	goto an
ao:
	b1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b1 == 0 {
		goto aM
	}
	goto u
	goto u
}
func Fn8837(m *base.Module, l0 int32) {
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
	ah = *(*int32)(unsafe.Add(a, _consts[44]))
	if ah != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn9834(m, h)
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
	ap = *(*int32)(unsafe.Add(a, _consts[44]))
	if ap != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn9834(m, c)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = s + 16
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return
x:
	C = *(*int32)(unsafe.Add(a, _consts[42]))
	if C == 0 {
		goto B
	}
	f = C
C:
	if f == 0 {
		i = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[45]))
	if aj != 0 {
		i = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+328)))
	m.StepsLeft = b - 1
	Fn4507(m, ak, h)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	al = Fn4417(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, al, h)
	a = m.M
	b = m.StepsLeft
	goto c
B:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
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
	F = *(*int32)(unsafe.Add(a, _consts[42]))
	if F == 0 {
		goto D
	}
	g = F
E:
	if g == 0 {
		j = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[45]))
	if ar != 0 {
		j = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn4507(m, as, c)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	at = Fn4417(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4507(m, at, c)
	a = m.M
	b = m.StepsLeft
	goto d
D:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn3982(m, 16962458, k)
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
	Fn3982(m, 16962506, d)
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
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, L, N, O, P, Q, d, R, S, T, U, V, e, f, c, l int32
	var r, W, X, Y, Z, aa, ab, ac, n, ad, ae, s, t, h, i, u int32
	var v, af, w, ag, ah, o, ai, j, aj, x, y, z, ak, al, A, am int32
	var an, p, q, B, C, ao, ap, D, aq, E, ar, F, G, H, I, J int32
	var K, as, at, au, av, aw, ax, g, ay, az, aA int32
	k = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	e = l0
	f = l1
	c = l2
	l = k
	r = k
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	n = k
e:
	ad = m.G1
	ae = m.G1
	if ae != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+12)))
	h = s
	i = t
	u = base.B2i32(t == 4782)
g:
	if u != 0 {
		goto h
	}
	v = 1
i:
	if v != 0 {
		goto j
	}
	j = e
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	p = f
	q = c
	B = h
	C = i
m:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	E = j
o:
	ar = m.G1
	if ar == 0 {
		goto p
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
	e = R
	f = V
	c = S
	l = T
	r = U
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = K
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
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
	n = ac
	goto e
f:
	h = l
	i = r
	u = l
	goto g
h:
	v = ad
	goto i
j:
	af = m.G1
	w = 0
	if base.B2i32(af == w)|base.B2i32(n == w) != 0 {
		goto q
	}
	o = e
r:
	ai = m.G1
	if ai == 0 {
		goto s
	}
	j = o
	goto k
q:
	m.StepsLeft = b - 1
	ag = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, f, c)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		F = e
		G = f
		H = c
		I = h
		J = i
		K = 0
		goto a
	}
	o = ag
	goto r
s:
	m.StepsLeft = b
	return o
l:
	x = 16
	y = *(*int32)(unsafe.Add(a, uint32(h+x)))
	z = f + 4
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(c+x)))
	A = ak + (al^-1)<<2
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	p = am
	q = an
	B = y
	C = A
	goto m
n:
	m.StepsLeft = b - 1
	ap = m.T0[q].(func(*base.Module, int32, int32) int32)(m, j, p)
	a = m.M
	b = m.StepsLeft
	D = 1
	aq = m.G1
	if aq == D {
		F = j
		G = p
		H = q
		I = B
		J = C
		K = D
		goto a
	}
	E = ap
	goto o
p:
	m.StepsLeft = b
	return E
}
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[8]))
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
func Fn8927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, H, I, J, K, L, N, j, O, e, P, f, k, l, Q, n int32
	var o, p, R, S, q, b, r, d, g, T, U, s, h, V, W, t int32
	var u, v, X, w, x, Y, Z, aa, ab, ac, ad, ae, y, af, ag, ah int32
	var ai, aj, ak, al, z, am, an, A, B, i, ao, C, D, ap, aq, ar int32
	var as, at, au, av, E, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH int32
	var F int64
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
	w = 0
	if base.B2i32(X == w)|base.B2i32(j == w) != 0 {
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
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d-s))) = 0
	h = 12
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	t = b + 28
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b+u))) = W
	v = 20
	*(*int32)(unsafe.Add(a, uint32(b+v))) = k
	F = 8589934594
	*(*int64)(unsafe.Add(a, uint32(b+h))) = F
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(d-h))) = t
	*(*int32)(unsafe.Add(a, uint32(d-v))) = Q
	*(*int32)(unsafe.Add(a, uint32(d-u))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(d-16))) = V
	m.StepsLeft = c
	return 10
e:
	x = 0
	Y = m.G1
	if Y == 2 {
		goto i
	}
	y = x
j:
	af = m.G1
	if af == 2 {
		goto k
	}
	z = x
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	i = y
n:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(z == C) != 0 {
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
	y = ae
	goto j
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = av + E
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + E
	goto r
k:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	z = al
	goto l
m:
	an = m.G0
	A = an - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	i = B
	goto n
o:
	D = 1
	m.StepsLeft = c - 1
	Fn8566(m, i, D)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == D {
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
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9035(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, l, L, N, O, c, f, q, P, Q, R int32
	var S, T, U, V, n, W, d, X, Y, r, s, t, h, i, Z, o int32
	var u, aa, v, ab, ac, ad, w, ae, x, af, y, ag, e, z, ah, A int32
	var ai, B, j, k, aj, C, ak, al, D, E, F, am, an, ao, ap, aq int32
	var ar, p, as, at, au int32
	g = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
	f = g
	q = g
e:
	P = m.G1
	if P == 2 {
		goto f
	}
	n = g
g:
	W = m.G1
	if W != 0 {
		goto h
	}
	d = base.B2i32(c == 0)
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	t = g
	h = f
	i = d
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	aa = m.G1
	v = 0
	if base.B2i32(aa == v)|base.B2i32(n == v) != 0 {
		goto n
	}
o:
	ac = m.G1
	if ac == 0 {
		goto p
	}
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	j = h
	k = i
a:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	al = m.G1
	if al == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = L
	f = O
	q = N
	goto e
b:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = F
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 12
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
	n = V
	goto g
h:
	d = q
	goto i
j:
	if d != 0 {
		j = f
		k = d
		goto a
	}
	if c&3 != 0 {
		j = f
		k = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		j = f
		k = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = r & -2
	t = s
	h = r
	i = s
	goto k
l:
	o = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18084408 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if u != 0 {
		o = u
		goto v
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn3988(m, i, 18084408)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		D = h
		E = i
		F = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	w = c + 20
	if h&1 != 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae
x:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if y == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y+4)))
	e = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	if z&31 == 5 {
		B = e
		goto z
	}
c:
	if z&8192 != 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+20)))
	A = ah
B:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai
z:
	m.StepsLeft = b
	return B
w:
	x = w
	goto x
y:
	m.StepsLeft = b
	return 2
A:
	A = e + 12
	goto B
s:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16836613)
	a = m.M
	b = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		D = j
		E = k
		F = C
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9036(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, I, J, K, L, l, N, O, P, c, f, r, Q, R, S int32
	var T, U, V, W, n, X, d, Y, Z, s, t, u, h, i, aa, o int32
	var v, ab, w, ac, ad, ae, x, af, y, ag, z, A, ah, e, B, ai int32
	var C, aj, p, j, k, ak, D, al, am, E, F, G, an, ao, ap, aq int32
	var ar, as, q, at, au, av int32
	g = 0
	H = m.G1
	if H == 2 {
		goto e
	}
	c = l0
	f = g
	r = g
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	n = g
h:
	X = m.G1
	if X != 0 {
		goto i
	}
	d = base.B2i32(c == 0)
j:
	Y = m.G1
	if Y == 0 {
		goto k
	}
	u = g
	h = f
	i = d
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
n:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(n == w) != 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 0 {
		goto q
	}
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	j = h
	k = i
a:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
u:
	am = m.G1
	if am == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = N
	f = P
	r = O
	goto f
b:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = G
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = E
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 12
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
	n = W
	goto h
i:
	d = r
	goto j
k:
	if d != 0 {
		j = f
		k = d
		goto a
	}
	if c&3 != 0 {
		j = f
		k = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&31 != 12 {
		j = f
		k = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = s & -2
	u = t
	h = s
	i = t
	goto l
m:
	o = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18084408 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if v != 0 {
		o = v
		goto w
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn3988(m, i, 18084408)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		E = h
		F = i
		G = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	x = c + 20
	if h&1 != 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af
y:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if z == 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A+84))))
	if ah&64 != 0 {
		p = 2
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(A+28)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	if B&31 == 5 {
		p = e
		goto c
	}
d:
	if B&8192 != 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+20)))
	C = ai
B:
	aj = *(*int32)(unsafe.Add(a, uint32(C+4)))
	p = aj
c:
	m.StepsLeft = b
	return p
x:
	y = x
	goto y
z:
	m.StepsLeft = b
	return 2
A:
	C = e + 12
	goto B
t:
	m.StepsLeft = b - 1
	Fn3989(m, c, 16836613)
	a = m.M
	b = m.StepsLeft
	D = 1
	al = m.G1
	if al == D {
		E = j
		F = k
		G = D
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9093(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if c == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aj = Fn7914(m, h)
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
	Fn3962(m, q, 16888061, C)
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
func Fn9094(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	c = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if c == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[53]))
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
	aj = Fn7914(m, h)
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
	Fn3962(m, q, 16888061, C)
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
func Fn9148(m *base.Module, l0 int32, l1 int32) {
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
	ao = Fn4561(m, j)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	y = aJ
	goto A
B:
	J = 1
	m.StepsLeft = d - 1
	aL = Fn9797(m, 17001210, 33, J, y)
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
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = Fn9150(m, h, 20, 4)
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
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = Fn9150(m, h, 20, 4)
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
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = Fn9150(m, h, 20, 4)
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
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = Fn9150(m, h, 20, 4)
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
func Fn9257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	U = Fn9150(m, g, 20, 4)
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
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, z, A, B, C, D, c, E, F, G, H, I, J, K, d, h int32
	var i, q, r, s, t, L, N, O, P, Q, R, S, u, T, U, v int32
	var w, x, j, k, b, l, V, n, W, X, o, p, Y, y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, e, ai, aj, ak int32
	var al int64
	g = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	h = l1
	i = l2
	q = g
	r = g
	s = g
	t = g
c:
	L = m.G1
	if L == 2 {
		goto d
	}
	u = g
e:
	T = m.G1
	if T == 0 {
		goto f
	}
	j = q
	k = r
	b = s
	l = t
g:
	V = m.G1
	if V == 0 {
		goto h
	}
	o = k
	p = l
i:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(u == y) != 0 {
		goto j
	}
a:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	m.StepsLeft = f
	return
b:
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
	d = E
	h = F
	i = G
	q = K
	r = H
	s = I
	t = J
	goto c
m:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 28
	m.StepsLeft = f
	return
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
	U = m.G0
	v = U - 16
	m.G0 = v
	w = d + 456
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	j = w
	k = base.B2i32(x == 0)
	b = v
	l = x
	goto g
h:
	if k != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+336)))
	if l == n {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	o = d + 4
	p = d + 276
	goto i
j:
	m.StepsLeft = f - 1
	Fn9199(m, o, p, h, i, 187, b)
	a = m.M
	f = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		goto m
	}
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(d+336)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	m.G0 = b + 16
	goto l
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9314(m, p, q, i, n, j, k)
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
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9316(m, p, q, i, n, j, k)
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
func Fn9351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = Fn9205(m, i, d, c)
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
		am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))))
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
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[75]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[76]))))
	if B == 0 {
		goto F
	}
	if c == 1 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[75]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(az+B<<4)+uint32(_consts[76]))))
	if C == 0 {
		goto G
	}
	if c == 2 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[75]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aB+C<<4)+uint32(_consts[76]))))
	if D == 0 {
		goto H
	}
	if c == 3 {
		goto b
	}
	E = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[75]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+D<<(uint(E)%32))+uint32(_consts[76]))))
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
	Fn9721(m, 16950255, 16908125, 365, 16855909)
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
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9199(m, A, B, u, v, 187, d)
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
	Fn9166(m, l, h)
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
	Fn9162(m, l, h)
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
func Fn9414(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16869462
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16908044
	*(*int32)(unsafe.Add(a, uint32(f))) = 16927648
	t = f
	goto A
B:
	m.StepsLeft = b - 1
	aP = Fn9792(m, 18700336, 17010044, t)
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
	bv = Fn9150(m, o, 16, 4)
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
func Fn9419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, e, f, d, c, l, g, n, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+316)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	e = j + k<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto c
	}
a:
	i = 0
d:
	m.StepsLeft = b
	return i
c:
	d = f
	c = e + 5
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 31 < uint32(g) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[78])))
	if int32(uint32(n)>>(uint(g)%32))&1 != 0 {
		i = d
		goto d
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c-13)))
	if h != 0 {
		d = h
		c = c - 8
		goto e
	}
	goto a
	goto a
}
func Fn9476(m *base.Module, l0 int32) int32 {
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
func Fn9505(m *base.Module, l0 int32) int32 {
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
	ay = Fn9505(m, ax)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		c = t
		goto d
	}
	az = *(*int32)(unsafe.Add(b, uint32(u+20)))
	m.StepsLeft = a - 1
	aA = Fn9505(m, az)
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
	r = Fn9505(m, at)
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
	aM = Fn9505(m, aL)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		d = C
		goto b
	}
	aN = *(*int32)(unsafe.Add(b, uint32(D+20)))
	m.StepsLeft = a - 1
	aO = Fn9505(m, aN)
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
	A = Fn9505(m, aH)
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
	aX = Fn9505(m, aW)
	b = m.M
	a = m.StepsLeft
	if aX == 0 {
		e = I
		goto c
	}
	aY = *(*int32)(unsafe.Add(b, uint32(J+20)))
	m.StepsLeft = a - 1
	aZ = Fn9505(m, aY)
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
	G = Fn9505(m, aS)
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
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ae = Fn9796(m, d, 256, c)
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
	al = Fn9796(m, d, q, c)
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
func Fn9649(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	at = Fn9650(m, k)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 16859058
	u = t
	goto J
K:
	aX = m.G1
	if aX == 2 {
		goto P
	}
	O = f
	o = u
	w = 16980447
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
	be = *(*int32)(unsafe.Add(a, _consts[40]))
	x = be
	goto U
V:
	m.StepsLeft = b - 1
	bg = Fn9645(m, x, w, o)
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
func Fn9749(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		goto h
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s-1072693248|D == 0 {
		goto i
	}
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) == 0 {
		goto j
	}
	q = s & 2147483647
	if q|D == 0 {
		goto k
	}
	if q == 2146435072 {
		goto l
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(q+67108864)) == 0 {
		goto m
	}
	if F != 0 {
		goto n
	}
o:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto p
	}
	if uint32(i) <= 1071382527 {
		goto q
	}
	g = base.F64_abs(f)
	if uint32(i) <= 1072889855 {
		goto r
	}
	if uint32(i) <= 1073971199 {
		goto s
	}
	c = base.F64_div(float64(-1), g)
	n = 3
a:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto t
	}
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[79])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[80])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto u
	}
	P = O
v:
	x = P
c:
	y = x
d:
	o = y
w:
	switch p - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		z = o
	}
e:
	return z
h:
	return base.F64_add(l0, l1)
i:
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto A
	}
	if uint32(h) <= 1071382527 {
		goto B
	}
	e = base.F64_abs(l0)
	if uint32(h) <= 1072889855 {
		goto C
	}
	if uint32(h) <= 1073971199 {
		goto D
	}
	a = base.F64_div(float64(-1), e)
	k = 3
b:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto E
	}
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[79])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[80])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto F
	}
	K = J
G:
	u = K
f:
	v = u
g:
	return v
A:
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto f
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
	goto g
B:
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto b
	}
	u = l0
	goto f
C:
	if !(uint32(h) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		k = 1
		goto b
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto b
D:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto b
E:
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto g
F:
	K = base.F64_neg(J)
	goto G
j:
	switch p - 2 {
	case 0:
		goto H
	case 1:
	default:
		z = l0
		goto e
	}
	return float64(-3.141592653589793)
H:
	return float64(3.141592653589793)
k:
	return base.F64_copysign(float64(1.5707963267948966), l0)
I:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[81])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[82])))
	return S
m:
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto w
	}
	goto o
p:
	if base.F64_ne(f, f) != 0 {
		x = f
		goto c
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
	goto d
q:
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto a
	}
	x = f
	goto c
r:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		n = 1
		goto a
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto a
s:
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto a
t:
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto d
u:
	P = base.F64_neg(O)
	goto v
z:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
y:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
x:
	return base.F64_neg(o)
}
