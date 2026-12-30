package p151

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p141"
	"math"
	"unsafe"
)

func Fn124(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, x, y, z, e, A, B, C, D, c, k, l, n, E int32
	var F, G, H, I, J, K, o, L, N, O, p, q, r, h, f, s int32
	var P, Q, R, i, S, t, T, U, j, u, V, W, X, Y, Z, aa int32
	var ab, g, ac, ad, ae int32
	d = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
	k = d
	l = d
	n = d
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	o = d
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	q = k
	r = l
g:
	h = q
	f = r
	s = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = m.G1
	if P == 0 {
		goto i
	}
	i = s
j:
	S = m.G1
	t = 0
	if base.B2i32(S == t)|base.B2i32(o == t) != 0 {
		goto k
	}
l:
	U = m.G1
	if U == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 16
	z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = A
	k = D
	l = B
	n = C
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
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
	m.StepsLeft = b
	return
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	o = K
	goto e
f:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto a
	}
	p = 0
	q = p
	r = p
	goto g
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q+f)))
	i = R
	goto j
k:
	m.StepsLeft = b - 1
	Fn4511(m, i)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto n
	}
	goto l
m:
	j = h + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = base.B2i32(uint32(j) < uint32(u))
	if uint32(j) < uint32(u) {
		h = j
		f = f + 4
		s = V
		goto h
	}
	goto a
	goto a
}
func Fn136(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, h, A, B, C, D, E, F, G, d int32
	var H, I, J, e, i, j, f, K, k, L, c, N, l, n, O, P int32
	var o, Q, R, g, S, p, T, U, q, r, V, W, X, Y, Z, s int32
	var aa, ab, ac, ad, ae int32
	t = m.G1
	if t == 2 {
		goto c
	}
	h = l0
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	d = 0
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	f = h
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	c = f
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(d == l) != 0 {
		goto k
	}
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	o = c
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	g = o
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
b:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + s
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + s
	m.StepsLeft = b
	return 0
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto f
g:
	if l1 == 0 {
		goto a
	}
	if l1&3 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I&31 != 12 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = J & -2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 18074496 {
		j = 6
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if i != 0 {
		e = i
		goto t
	}
a:
	j = 0
u:
	f = base.B2i32(j == 0)
	goto h
i:
	if f != 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		c = L
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		o = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = l1
	m.StepsLeft = b
	return l1
k:
	n = 0
	m.StepsLeft = b - 1
	Fn3993(m, c, 16907667, n)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		q = c
		r = n
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	g = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, g, 16888864, 0)
	a = m.M
	b = m.StepsLeft
	p = 1
	T = m.G1
	if T == p {
		q = g
		r = p
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, h, A, B, C, D, E, F, G, d int32
	var H, I, J, e, i, j, f, K, k, L, c, N, l, n, O, P int32
	var o, Q, R, g, S, p, T, U, q, r, V, W, X, Y, Z, s int32
	var aa, ab, ac, ad, ae int32
	t = m.G1
	if t == 2 {
		goto c
	}
	h = l0
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	d = 0
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	f = h
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	c = f
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(d == l) != 0 {
		goto k
	}
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	o = c
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	g = o
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
b:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + s
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + s
	m.StepsLeft = b
	return 0
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto f
g:
	if l1 == 0 {
		goto a
	}
	if l1&3 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I&31 != 12 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = J & -2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 18074496 {
		j = 6
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if i != 0 {
		e = i
		goto t
	}
a:
	j = 0
u:
	f = base.B2i32(j == 0)
	goto h
i:
	if f != 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		c = L
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if k != 0 {
		o = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = l1
	m.StepsLeft = b
	return l1
k:
	n = 0
	m.StepsLeft = b - 1
	Fn3993(m, c, 16907734, n)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		q = c
		r = n
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	g = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, g, 16888943, 0)
	a = m.M
	b = m.StepsLeft
	p = 1
	T = m.G1
	if T == p {
		q = g
		r = p
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, h, A, B, C, D, E, F, G, d int32
	var H, I, J, e, i, j, f, K, k, L, c, N, l, n, O, P int32
	var o, Q, R, g, S, p, T, U, q, r, V, W, X, Y, Z, s int32
	var aa, ab, ac, ad, ae int32
	t = m.G1
	if t == 2 {
		goto c
	}
	h = l0
d:
	A = m.G1
	if A == 2 {
		goto e
	}
	d = 0
f:
	H = m.G1
	if H == 0 {
		goto g
	}
	f = h
h:
	K = m.G1
	if K == 0 {
		goto i
	}
	c = f
j:
	N = m.G1
	l = 0
	if base.B2i32(N == l)|base.B2i32(d == l) != 0 {
		goto k
	}
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	o = c
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	g = o
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 4
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
	goto d
b:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + s
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = q
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + s
	m.StepsLeft = b
	return 0
e:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = G
	goto f
g:
	if l1 == 0 {
		goto a
	}
	if l1&3 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I&31 != 12 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = J & -2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 18074496 {
		j = 6
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if i != 0 {
		e = i
		goto t
	}
a:
	j = 0
u:
	f = base.B2i32(j == 0)
	goto h
i:
	if f != 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		c = L
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != 0 {
		o = k
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = l1
	m.StepsLeft = b
	return l1
k:
	n = 0
	m.StepsLeft = b - 1
	Fn3993(m, c, 16907696, n)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		q = c
		r = n
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	g = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, g, 16888899, 0)
	a = m.M
	b = m.StepsLeft
	p = 1
	T = m.G1
	if T == p {
		q = g
		r = p
		goto b
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn395(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, u, v, w, x, h, y, z, A, c, d, j, B, C, D int32
	var E, F, G, H, k, I, J, l, e, n, K, o, L, f, N, p int32
	var q, O, P, r, s, Q, R, S, T, U, V, W, i, X, Y, Z int32
	g = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	c = l0
	d = l1
	j = g
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	k = g
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	e = j
	n = g
f:
	K = m.G1
	if K == 0 {
		goto g
	}
	f = d
h:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(k == p) != 0 {
		goto i
	}
	r = f
j:
	s = r
k:
	Q = m.G1
	if Q == 0 {
		goto l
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
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = y
	d = z
	j = A
	goto b
m:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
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
	k = H
	goto d
e:
	J = m.G0
	l = J - 16
	m.G0 = l
	e = l
	n = base.B2i32(c&d&1 == 0)
	goto f
g:
	if uint32(c^d) < 2 {
		goto n
	}
	o = 0
o:
	if n == 0 {
		s = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	f = L
	goto h
n:
	o = 6
	goto o
i:
	q = 1
	m.StepsLeft = b - 1
	O = Fn8625(m, c, f, q, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == q {
		goto m
	}
	r = O
	goto j
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return s
}
func Fn432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, i, w, x, j, d, y, z, A, B, C, D int32
	var E, e, F, G, c, H, k, I, l, J, K, f, L, g, N, O int32
	var h, P, Q, n, R, S, o, p, T, U, V, W, X, Y, q, Z int32
	var aa, ab int32
	_ = Q
	r = m.G1
	if r == 2 {
		goto b
	}
	j = l0
	d = l1
c:
	y = m.G1
	if y == 2 {
		goto d
	}
	e = 0
e:
	F = m.G1
	if F == 0 {
		goto f
	}
	c = j
g:
	H = m.G1
	if c != 0 {
		goto h
	}
	k = 1
i:
	if k != 0 {
		goto j
	}
	g = c
k:
	N = m.G1
	if N == 0 {
		goto l
	}
	h = g
m:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
o:
	S = m.G1
	if S == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 8
	v = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = w
	d = x
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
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
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	c = G
	goto g
h:
	k = H
	goto i
j:
	I = m.G1
	l = 0
	if base.B2i32(I == l)|base.B2i32(e == l) != 0 {
		goto q
	}
	f = c
r:
	L = m.G1
	if L == 0 {
		goto s
	}
t:
	g = f
	goto k
q:
	m.StepsLeft = b - 1
	J = Fn7939(m, 16908462, 3)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		o = c
		p = 0
		goto a
	}
	f = J
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[6])) = f
	goto t
l:
	m.StepsLeft = b - 1
	O = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	h = O
	goto m
n:
	m.StepsLeft = b - 1
	Q = Fn4775(m, d, h, 6)
	a = m.M
	b = m.StepsLeft
	n = 1
	R = m.G1
	if R == n {
		o = h
		p = n
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return 1
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, q, r, c, s, t, u, v, w, d, x, e, y, f int32
	var z, A, B, C, D, E, g, F, G, H, I, J, h, K, i, L int32
	var j, N, O, P int32
	var Q, ae, R, af, S, k, T, U, V, W, X, ag, ah, ai, aj, Y int64
	var l, Z, aa, ab, ac, ad, ak, al, am, an int64
	if l4 <= 0 {
		C = l1
	} else {
		n = l4 - 1
		Q = base.I64_extend_i32_u(l5)
		ae = base.I64_rem_u_s(Q*Q, base.I64_extend_i32_u(l6))
		o = base.I32_wrap_i64(ae)
		if n <= 0 {
			p = l1
		} else {
			R = base.I64_extend_i32_u(o)
			af = base.I64_rem_u_s(R*R, base.I64_extend_i32_u(l6))
			m.StepsLeft = a - 1
			Fn547(m, l0, l1, l2, l3, n-1, base.I32_wrap_i64(af), l6)
			b = m.M
			a = m.StepsLeft
			p = l2
		}
		q = 1
		r = q << (uint(l0-q) % 32)
		c = l0 + (n ^ -1)
		s = int32(uint32(r) >> (uint(c) % 32))
		if s != 0 {
			t = 1
			u = t << (uint(c) % 32)
			v = 2
			S = base.I64_extend_i32_u(o)
			k = base.I64_extend_i32_u(l6)
			w = l6 - t
			d = 0
			T = 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				U = T & 4294967295
				x = 2
				V = base.I64_extend_i32_u(w)
				e = p + d<<1<<(uint(c)%32)<<(uint(x)%32)
				y = u
				f = l3 + d<<(uint(c)%32)<<(uint(x)%32)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					W = int64(*(*uint32)(unsafe.Add(b, uint32(e))))
					X = int64(*(*uint32)(unsafe.Add(b, uint32(e+u<<(uint(v)%32)))))
					ag = base.I64_rem_u_s(W+X*V, k)
					*(*uint32)(unsafe.Add(b, uint32(f+r<<(uint(v)%32)))) = uint32(ag)
					ah = base.I64_rem_u_s(W+X*U, k)
					*(*uint32)(unsafe.Add(b, uint32(f))) = uint32(ah)
					z = 4
					A = y - 1
					if A != 0 {
						e = e + z
						y = A
						f = f + z
						continue
					}
					break
					break
				}
				ai = base.I64_rem_u_s(S*U, k)
				aj = base.I64_rem_u_s(S*V, k)
				B = d + 1
				if B != s {
					w = base.I32_wrap_i64(aj)
					d = B
					T = ai
					continue
				}
				break
				break
			}
		} else {
		}
		C = l3
	}
	D = 1
	E = D << (uint(l0-D) % 32)
	g = l0 + (l4 ^ -1)
	F = int32(uint32(E) >> (uint(g) % 32))
	if F != 0 {
		G = 1
		H = G << (uint(g) % 32)
		I = 2
		Y = base.I64_extend_i32_u(l5)
		l = base.I64_extend_i32_u(l6)
		J = l6 - G
		h = 0
		Z = 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			aa = Z & 4294967295
			K = 2
			ab = base.I64_extend_i32_u(J)
			i = C + h<<1<<(uint(g)%32)<<(uint(K)%32)
			L = H
			j = l2 + h<<(uint(g)%32)<<(uint(K)%32)
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				ac = int64(*(*uint32)(unsafe.Add(b, uint32(i))))
				ad = int64(*(*uint32)(unsafe.Add(b, uint32(i+H<<(uint(I)%32)))))
				ak = base.I64_rem_u_s(ac+ad*ab, l)
				*(*uint32)(unsafe.Add(b, uint32(j+E<<(uint(I)%32)))) = uint32(ak)
				al = base.I64_rem_u_s(ac+ad*aa, l)
				*(*uint32)(unsafe.Add(b, uint32(j))) = uint32(al)
				N = 4
				O = L - 1
				if O != 0 {
					i = i + N
					L = O
					j = j + N
					continue
				}
				break
				break
			}
			am = base.I64_rem_u_s(Y*aa, l)
			an = base.I64_rem_u_s(Y*ab, l)
			P = h + 1
			if P != F {
				J = base.I32_wrap_i64(an)
				h = P
				Z = am
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, O, P, Q, R, S, f, T, U, V, W, g, p, y, z, X int32
	var Y, Z, aa, ab, ac, ad, q, ae, af, A, ag, d, r, ah, B, h int32
	var ai, aj, ak, al, am, i, an, ao, ap, aq, c, C, D, E, ar, as int32
	var at, au, av, aw, ax, F, ay, az, s, G, e, aA, aB, t, j, u int32
	var v, aC, H, aD, aE, k, aF, I, aG, aH, w, aI, aJ, aK, aL, aM int32
	var aN, l, aO, aP, aQ, J, aR, x, aS, aT, K, aU, aV, L, N, aW int32
	var aX, aY, aZ, a0, a1, n, a2, a3, a4 int32
	o = 0
	O = m.G1
	if O == 2 {
		goto f
	}
	g = l0
	p = l1
	y = o
	z = o
g:
	X = m.G1
	if X == 2 {
		goto h
	}
	q = o
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	d = y
	r = z
k:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(q == B) != 0 {
		goto l
	}
	x = g
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
o:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	m.StepsLeft = b
	return
f:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = T
	p = W
	y = U
	z = V
	goto g
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = N
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	m.StepsLeft = b
	return
h:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	q = ad
	goto i
j:
	af = m.G0
	A = af - 16
	m.G0 = A
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	d = A
	r = ag
	goto k
l:
	h = 0
	ai = m.G1
	if ai == 2 {
		goto s
	}
	c = g
	C = h
	D = h
	E = h
t:
	ar = m.G1
	if ar == 2 {
		goto u
	}
	F = h
v:
	ay = m.G1
	if ay == 0 {
		goto w
	}
	t = c
	j = C
	u = D
	v = E
x:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(F == H) != 0 {
		goto y
	}
	k = j
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aR = m.G1
	if aR == 1 {
		L = g
		N = 0
		goto b
	}
	x = J
	goto m
s:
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
	c = an
	C = ao
	D = aq
	E = ap
	goto t
B:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
	J = 0
	goto c
u:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	F = ax
	goto v
w:
	az = m.G0
	s = az - 16
	m.G0 = s
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	e = c + 4
a:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	aB = Fn6056(m, aA)
	a = m.M
	b = m.StepsLeft
	t = 0
	j = aB
	u = s + 15
	v = s
	goto x
d:
	switch c {
	case 0:
		e = 18725124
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
	G = 18726620
F:
	e = G
	goto a
D:
	e = 18725120
	goto a
C:
	e = 18725116
	goto a
E:
	G = 18725052
	goto F
y:
	m.StepsLeft = b - 1
	aD = Fn8430(m, j, u, 4644)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto B
	}
	k = aD
	goto z
A:
	if k == 2 {
		w = t
		goto e
	}
	I = k + 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aG&32 == 0 {
		w = I
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	w = aH
e:
	m.G0 = v + 16
	J = w
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	goto o
p:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16974383, d)
	a = m.M
	b = m.StepsLeft
	K = 1
	aU = m.G1
	if aU == K {
		L = x
		N = K
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn607(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, an, ao, ap, aq, ar, q, as, at, au, r, i, j, av, aw, ax int32
	var ay, az, aA, aB, k, aC, N, f, aD, aE, aF, aG, aH, aI, aJ, d int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, O, aS, aT, P, s, aU, t, Q int32
	var u, v, aV, R, aW, S, g, aX, aY, aZ, a0, a1, T, a2, a3, a4 int32
	var a5, a6, w, a7, c, a8, a9, x, ba, bb, bc, bd, be, U, bf, bg int32
	var y, V, bh, z, bi, bj, bk, bl, bm, bn, bo, bp, W, bq, br, A int32
	var bs, X, bt, bu, B, bv, bw, bx, by, bz, bA, Y, bB, bC, bD, Z int32
	var aa, bE, C, bF, bG, l, bH, n, bI, ab, o, bJ, D, e, ac, ad int32
	var ae, af, E, ag, ah, ai, F, aj, ak, bK, h, al, G, bL, bM, bN int32
	var am, bO, H, I, J, K, bP, bQ, bR, bS, bT, bU, L, bV, bW, bX int32
	p = 0
	an = m.G1
	if an == 2 {
		goto h
	}
	r = l0
	i = p
	j = p
i:
	av = m.G1
	if av == 2 {
		goto j
	}
	k = p
k:
	aC = m.G1
	N = 0
	if base.B2i32(aC == N)|base.B2i32(k == N) != 0 {
		goto l
	}
	c = r
m:
	a8 = m.G1
	if a8|c == 0 {
		goto n
	}
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 1) != 0 {
		goto o
	}
	C = i
p:
	bF = m.G1
	if bF == 0 {
		goto q
	}
	G = j
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(k == 2) != 0 {
		goto s
	}
	am = c
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = as
	i = au
	j = at
	goto i
d:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = K
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = I
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	m.StepsLeft = b
	return 0
j:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = aB
	goto k
l:
	f = 0
	aD = m.G1
	if aD == 2 {
		goto v
	}
	d = 16921297
w:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto x
	}
	O = f
y:
	if base.B2i32(aK == 0)|base.B2i32(O == 0) != 0 {
		goto z
	}
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = m.G1
	if a7 == 1 {
		H = r
		I = i
		J = j
		K = 0
		goto d
	}
	c = w
	goto m
v:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d = aJ
	goto w
C:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + T
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = d
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + T
	w = 0
	goto e
x:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	O = aR
	goto y
z:
	m.StepsLeft = b - 1
	Fn9730(m)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto C
	}
	goto A
B:
	m.StepsLeft = b - 1
	P = Fn9834(m, d, 61)
	a = m.M
	b = m.StepsLeft
	if d == P {
		goto D
	}
	s = P - d
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(s+d))))
	if aU != 0 {
		g = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if t == 0 {
		g = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q == 0 {
		g = f
		goto a
	}
	u = Q
	v = t + 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aV = Fn9842(m, d, u, s)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto F
	}
G:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if S != 0 {
		u = S
		v = v + 4
		goto E
	}
	g = f
a:
	w = g
	goto e
D:
	w = 0
	goto e
H:
	g = R + 1
	goto a
F:
	R = u + s
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aW == 61 {
		goto H
	}
	goto G
n:
	m.StepsLeft = b
	return 2
o:
	x = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	y = x
	V = x
J:
	bh = m.G1
	if bh != 0 {
		goto K
	}
	z = 0
L:
	bi = m.G1
	bj = m.G1
	if bj == 2 {
		goto M
	}
	W = x
N:
	if base.B2i32(bi == 0)|base.B2i32(W == 0) != 0 {
		goto O
	}
	A = y
P:
	bs = m.G1
	if bs == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = 1
	bE = m.G1
	if bE == aa {
		H = c
		I = i
		J = j
		K = aa
		goto d
	}
	C = Z
	goto p
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	bg = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y = bg
	V = bf
	goto J
R:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	Z = 0
	goto f
K:
	z = V
	goto L
M:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	W = bp
	goto N
O:
	m.StepsLeft = b - 1
	bq = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto R
	}
	A = bq
	goto P
Q:
	if A < 0 {
		B = z
		goto g
	}
	X = A & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	if bt <= X {
		B = 0
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(X<<4)+uint32(_consts[10])))
	B = bu
g:
	Z = B
	goto f
q:
	if c&3 == 0 {
		e = c
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bG == 0 {
		goto S
	}
	l = c + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bH == 0 {
		h = l
		goto c
	}
	n = c + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bI == 0 {
		h = n
		goto c
	}
	ab = 3
	o = c + ab
	if o&ab == 0 {
		e = o
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bJ == 0 {
		h = o
		goto c
	}
	D = c + 4
	if D&3 != 0 {
		h = D
		goto c
	}
	e = D
b:
	ac = e - 5
	ad = e - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 4
	af = ac + ae
	E = ad + ae
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = E
		goto T
	}
	ai = af
	F = E
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 1
	ak = ai + aj
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bK != 0 {
		ai = ak
		F = F + aj
		goto U
	}
	h = ak
c:
	al = h - c
V:
	G = al
	goto r
S:
	al = 0
	goto V
s:
	m.StepsLeft = b - 1
	bM = Fn7567(m, c, G, C)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		H = c
		I = C
		J = G
		K = 2
		goto d
	}
	am = bM
	goto t
u:
	m.StepsLeft = b
	return am
}
func Fn640(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aF, aG, aH, aI, aJ, aa, aK, aL, x, y, aM, aN, aO, aP, aQ int32
	var aR, aS, o, aT, ab, z, aU, aV, aW, aX, aY, ac, aZ, a0, A, ad int32
	var a1, a2, a3, a4, a5, a6, a7, e, a8, a9, f, ba, ae, bb, af, ag int32
	var bc, bd, c, be, ah, bf, bg, B, C, bh, ai, bi, bj, p, aj, bk int32
	var D, bl, bm, bn, q, bo, bp, bq, br, bs, E, bt, bu, bv, bw, bx int32
	var by, ak, al, bz, g, h, i, bA, bB, bC, bD, bE, bF, am, bG, bH int32
	var bI, an, bJ, d, bK, bL, r, bM, F, bN, bO, bP, bQ, bR, s, bS int32
	var bT, bU, bV, G, H, t, ao, bW, bX, bY, bZ, b0, b1, b2, ap, b3 int32
	var b4, j, I, J, b5, aq, K, b6, b7, ar, b8, b9, ca, cb, cc, cd int32
	var ce, u, cf, cg, ch, as, at, ci, au, cj, k, L, ck, av, cl, aw int32
	var ax, cm, cn, co, N, cp, O, cq, cr, cs, ct, cu, v, cv, cw, cx int32
	var cy, P, Q, R, ay, cz, cA, cB, cC, cD, cE, cF, az, cG, cH, l int32
	var S, T, cI, aA, U, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, w, cS int32
	var cT, cU, cV, cW, n, V, cX, aB, cY, aC, aD, cZ, c0, W, X, Y int32
	var c1, c2, c3, c4, c5, c6, aE, c7, c8, c9 int32
	_ = cJ
	Z = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	x = l0
	y = Z
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	o = Z
k:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(o == ab) != 0 {
		goto l
	}
	d = x
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	r = y
o:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	au = r
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	N = au
s:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	x = aK
	y = aL
	goto i
b:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = Y
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = W
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = X
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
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
	o = aS
	goto k
l:
	z = 0
	aU = m.G1
	if aU == 2 {
		goto w
	}
	A = z
	ad = z
x:
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	e = z
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	f = ad
B:
	ba = m.G1
	if f != 0 {
		goto C
	}
	ae = 1
D:
	if ae != 0 {
		goto E
	}
	al = f
F:
	bz = m.G1
	if bz == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bJ = m.G1
	if bJ == 1 {
		W = x
		X = y
		Y = 0
		goto b
	}
	d = an
	goto m
w:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	A = a0
	ad = aZ
	goto x
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = i
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = g
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	an = 0
	goto e
y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	e = a7
	goto z
A:
	a9 = *(*int32)(unsafe.Add(a, _consts[11]))
	f = a9
	goto B
C:
	ae = ba
	goto D
E:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(e == af) != 0 {
		goto H
	}
	c = f
I:
	be = m.G1
	if be == 0 {
		goto J
	}
	C = A
K:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
	D = C
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 2) != 0 {
		goto P
	}
	q = D
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
S:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	E = q
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	bx = m.G1
	if bx != 0 {
		goto Z
	}
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = by
aa:
	al = ak
	goto F
H:
	ag = 0
	m.StepsLeft = b - 1
	bc = Fn4473(m, ag, 24, 17218012)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = A
		h = f
		i = ag
		goto a
	}
	c = bc
	goto I
J:
	ah = c + 20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bf&1 == 0 {
		goto ab
	}
	B = ah
ac:
	*(*int32)(unsafe.Add(a, _consts[11])) = B
	C = B
	goto K
ab:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = bg
	goto ac
L:
	m.StepsLeft = b - 1
	Fn4551(m, c)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bi = m.G1
	if bi == ai {
		g = C
		h = c
		i = ai
		goto a
	}
	goto M
N:
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aj
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bk
	D = p
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn7454(m)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = D
		h = c
		i = 2
		goto a
	}
	q = bm
	goto Q
R:
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = q
	goto S
T:
	m.StepsLeft = b - 1
	br = Fn7456(m)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = q
		h = c
		i = 3
		goto a
	}
	E = br
	goto U
V:
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = E
	goto W
X:
	m.StepsLeft = b - 1
	Fn4477(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		g = E
		h = c
		i = 4
		goto a
	}
	goto Y
Z:
	ak = c
	goto aa
G:
	an = al
	goto e
n:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = bL
	goto o
p:
	F = 0
	bN = m.G1
	if bN == 2 {
		goto ad
	}
	G = r
	H = 469
	t = F
	ao = F
ae:
	bW = m.G1
	if bW == 2 {
		goto af
	}
	ap = F
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	I = H
	J = ao
ai:
	b5 = m.G1
	aq = 0
	if base.B2i32(b5 == aq)|base.B2i32(ap == aq) != 0 {
		goto aj
	}
	ar = t
ak:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = 1
	ci = m.G1
	if ci == at {
		W = d
		X = r
		Y = at
		goto b
	}
	au = as
	goto q
ad:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = bS
	H = bT
	t = bU
	ao = bV
	goto ae
am:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = K
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = J
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	as = 0
	goto f
af:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	ap = b2
	goto ag
ah:
	b4 = m.G0
	j = b4 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	I = j + 8
	J = j
	goto ai
aj:
	K = 0
	m.StepsLeft = b - 1
	b6 = Fn7479(m, G, 4158, K, I, K)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	ar = b6
	goto ak
al:
	m.G0 = J + 16
	as = ar
	goto f
r:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(L) < 5 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k+20)))
	av = int32(int64(ck) + int64(int32(12)<<(uint(L)%32)))
	if av == 0 {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[13])))
	aw = cl << 2
	if aw == 0 {
		goto c
	}
	base.MemoryFill(m, av, int32(0), aw)
c:
	ax = k + 3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cn = cm + 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = co
	goto s
t:
	O = 0
	cq = m.G1
	if cq == 2 {
		goto an
	}
	P = N
	Q = 470
	R = O
	ay = O
ao:
	cz = m.G1
	if cz == 2 {
		goto ap
	}
	az = O
aq:
	cG = m.G1
	if cG == 0 {
		goto ar
	}
	S = Q
	T = ay
as:
	cI = m.G1
	aA = 0
	if base.B2i32(cI == aA)|base.B2i32(az == aA) != 0 {
		goto at
	}
au:
	cL = m.G1
	if cL == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cV = m.G1
	if cV == 1 {
		W = d
		X = N
		Y = 2
		goto b
	}
	goto u
an:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = cv
	Q = cw
	R = cx
	ay = cy
	goto ao
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = U
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = T
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	goto g
ap:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	az = cF
	goto aq
ar:
	cH = m.G0
	l = cH - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	S = l + 8
	T = l
	goto as
at:
	U = 0
	m.StepsLeft = b - 1
	cJ = Fn7479(m, P, 4158, U, S, U)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aw
	}
	goto au
av:
	m.G0 = T + 16
	goto g
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(V) < 5 {
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n+20)))
	aB = int32(int64(cX) + int64(int32(12)<<(uint(V)%32)))
	if aB == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(V<<3)+uint32(_consts[13])))
	aC = cY << 2
	if aC == 0 {
		goto d
	}
	base.MemoryFill(m, aB, int32(0), aC)
d:
	aD = n + 3
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	c0 = cZ + 1
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(c0)
	m.StepsLeft = b
	return 2
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, aj, ak, al, am, an, d, ao, ap, aq, ar, as, b, i, q, N int32
	var O, at, au, av, aw, ax, ay, az, P, aA, aB, Q, e, r, aC, s int32
	var aD, t, R, u, S, aE, j, aF, v, aG, aH, w, aI, aJ, aK, aL int32
	var aM, aN, f, x, aO, y, T, z, U, aP, k, aQ, A, aR, aS, V int32
	var W, X, Y, aT, B, aU, C, Z, D, aa, aV, l, aW, E, aX, aY int32
	var F, aZ, a0, a1, a2, a3, a4, g, G, H, a5, ab, a6, a7, a8, ac int32
	var I, a9, J, ad, K, ae, ba, n, bb, L, bc, bd, af, ag, ah, be int32
	var bf, ai, o, bg, bh, bi, bj, bk, bl, bm, h, bn, bo, bp int32
	_ = a6
	p = 0
	aj = m.G1
	if aj == 2 {
		goto j
	}
	b = l0
	i = l1
	q = l2
	N = p
	O = p
k:
	at = m.G1
	if at == 2 {
		goto l
	}
	P = p
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	e = N
	r = O
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	G = b
	H = r
q:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(P == ab) != 0 {
		goto r
	}
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	ai = e
u:
	o = ai
c:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = ao
	i = ap
	q = aq
	N = as
	O = ar
	goto k
w:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = c
	return 0
l:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	P = az
	goto m
n:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 0
	e = Q
	r = base.B2i32(aB == Q)
	goto o
p:
	if r != 0 {
		o = e
		goto c
	}
	s = 0
	aD = m.G0
	t = aD - 16
	m.G0 = t
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	if R == s {
		goto x
	}
	j = R
y:
	if j != 0 {
		goto z
	}
A:
	v = j
d:
	m.StepsLeft = c - 1
	aG = Fn4448(m, v)
	a = m.M
	c = m.StepsLeft
	w = aG
B:
	if b == 0 {
		f = b
		goto a
	}
	if b&3 != 0 {
		f = b
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aI == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	if aK == w {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aL&128 == 0 {
		f = b
		goto a
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM&31 != 30 {
		f = b
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f = aN
a:
	m.G0 = t + 16
	if f == b {
		o = e
		goto c
	}
	x = 0
	aO = m.G0
	y = aO - 16
	m.G0 = y
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	if T == x {
		goto C
	}
	k = T
D:
	if k != 0 {
		goto E
	}
F:
	A = k
f:
	m.StepsLeft = c - 1
	aR = Fn4448(m, A)
	a = m.M
	c = m.StepsLeft
	V = aR
G:
	W = 16
	X = V + W
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aT = Y | 8
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aT)
	m.G0 = y + W
	B = 0
	aU = m.G0
	C = aU - 16
	m.G0 = C
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	if Z == B {
		goto H
	}
	l = Z
I:
	if l != 0 {
		goto J
	}
K:
	E = l
g:
	m.StepsLeft = c - 1
	aX = Fn4448(m, E)
	a = m.M
	c = m.StepsLeft
	F = aX
L:
	if b == 0 {
		g = b
		goto b
	}
	if b&3 != 0 {
		g = b
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aZ == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+36)))
	if a1 == F {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if a2&128 == 0 {
		g = b
		goto b
	}
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a3&31 != 30 {
		g = b
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = a4
b:
	m.G0 = C + 16
	G = g
	H = Y << 28 >> 31 & 6
	goto q
M:
	aH = *(*int32)(unsafe.Add(a, uint32(j+328)))
	w = aH
	goto B
x:
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	if u == 0 {
		v = s
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if S == 0 {
		v = s
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S+12)))
	j = aE
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	if aF == 0 {
		goto M
	}
	goto A
N:
	aS = *(*int32)(unsafe.Add(a, uint32(k+328)))
	V = aS
	goto G
C:
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	if z == 0 {
		A = x
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if U == 0 {
		A = x
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(U+12)))
	k = aP
	goto D
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	if aQ == 0 {
		goto N
	}
	goto F
O:
	aY = *(*int32)(unsafe.Add(a, uint32(l+328)))
	F = aY
	goto L
H:
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	if D == 0 {
		E = B
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if aa == 0 {
		E = B
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	l = aV
	goto I
J:
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	if aW == 0 {
		goto O
	}
	goto K
r:
	m.StepsLeft = c - 1
	a6 = Fn7467(m, q, G, i)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto w
	}
	goto s
t:
	ac = 2
	if H != 0 {
		o = ac
		goto c
	}
	I = 0
	a9 = m.G0
	J = a9 - 16
	m.G0 = J
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad == I {
		goto P
	}
	n = ad
Q:
	if n != 0 {
		goto R
	}
S:
	L = n
i:
	m.StepsLeft = c - 1
	bc = Fn4448(m, L)
	a = m.M
	c = m.StepsLeft
	af = bc
T:
	ag = 16
	ah = af + ag
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	bf = be & 65527
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bf)
	m.G0 = J + ag
	ai = ac
	goto u
U:
	bd = *(*int32)(unsafe.Add(a, uint32(n+328)))
	af = bd
	goto T
P:
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	if K == 0 {
		L = I
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if ae == 0 {
		L = I
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	n = ba
	goto Q
R:
	bb = *(*int32)(unsafe.Add(a, _consts[17]))
	if bb == 0 {
		goto U
	}
	goto S
v:
	m.StepsLeft = c
	return o
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, r, ah, ai, aj, i, j, G, ak, al, am, an int32
	var ao, ap, aq, s, ar, as, H, e, at, I, J, au, av, aw, ax, ay int32
	var K, az, aA, c, f, aB, aC, aD, aE, aF, aG, aH, g, aI, t, aJ int32
	var L, aK, h, aL, N, O, P, u, aM, k, v, aN, Q, R, aO, aP int32
	var w, x, aQ, aR, S, aS, y, aT, d, z, aU, aV, A, aW, T, B int32
	var U, V, aX, aY, aZ, l, C, a0, W, a1, a2, n, o, p, a3, a4 int32
	var a5, a6, a7, a8, X, a9, ba, bb, D, bc, q, bd, E, be, Y, bf int32
	var bg, Z, aa, ab, bh, bi, bj, bk, bl, bm, F, bn, bo, bp int32
	ac = m.G1
	if ac == 2 {
		goto f
	}
	i = l0
	j = l1
	G = l2
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	s = 0
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	e = G
k:
	at = m.G1
	I = 0
	if base.B2i32(at == I)|base.B2i32(s == I) != 0 {
		goto l
	}
	q = j
m:
	bd = m.G1
	if bd == 0 {
		goto n
	}
	E = i
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	bg = m.G1
	if bg == 0 {
		goto r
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
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	i = ah
	j = ai
	G = aj
	goto g
c:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = e
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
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
	s = aq
	goto i
j:
	as = m.G0
	H = as - 16
	m.G0 = H
	e = H
	goto k
l:
	J = 0
	au = m.G1
	if au == 2 {
		goto s
	}
	c = i
	f = j
t:
	aB = m.G1
	if aB == 2 {
		goto u
	}
	g = J
v:
	aI = m.G1
	if aI != 0 {
		goto w
	}
	t = base.B2i32(c < 0)
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	L = t
z:
	aK = m.G1
	if aK == 0 {
		goto A
	}
	k = c
	v = f
B:
	aN = m.G1
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(g == Q) != 0 {
		goto C
	}
D:
	aP = m.G1
	if aP == 0 {
		goto E
	}
	w = k
	x = v
F:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	y = w
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	d = y
	z = x
J:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto K
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A&32768 == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	T = aW
M:
	B = A
	U = base.B2i32(T == 0)
N:
	if U != 0 {
		goto O
	}
	V = 1
P:
	if V != 0 {
		goto Q
	}
R:
	aZ = m.G1
	if aZ == 0 {
		goto S
	}
	l = d
	C = B
d:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
U:
	a2 = m.G1
	if a2 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		Z = i
		aa = j
		ab = 0
		goto c
	}
	q = D
	goto m
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = az
	f = aA
	goto t
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	D = 0
	goto b
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto v
w:
	t = J
	goto x
y:
	if t != 0 {
		l = c
		C = f
		goto d
	}
	L = base.B2i32(c == 0)
	goto z
A:
	if L != 0 {
		w = c
		x = f
		goto F
	}
	if c != 1 {
		l = c
		C = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = base.B2i32(h == 0)
	if h == 0 {
		u = aL
		goto e
	}
	N = h & 3
	if N != 0 {
		u = N
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(O&31 == 8)
	if O&31 == 8 {
		d = h
		z = P
		goto J
	}
	u = P
e:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aM
	v = u
	goto B
C:
	R = 0
	m.StepsLeft = b - 1
	Fn3993(m, k, 16845570, R)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		n = k
		o = v
		p = R
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	aR = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	S = 1
	aS = m.G1
	if aS == S {
		n = w
		o = x
		p = S
		goto a
	}
	y = aR
	goto H
I:
	D = y
	goto b
K:
	B = z
	U = z
	goto N
L:
	T = int32(uint32(A)>>16) & 15
	goto M
O:
	V = aU
	goto P
Q:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
X:
	goto R
W:
	m.StepsLeft = b - 1
	Fn4734(m, d, 503, d)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		n = d
		o = B
		p = 2
		goto a
	}
	goto X
S:
	D = d
	goto b
T:
	W = 1
	m.StepsLeft = b - 1
	Fn8601(m, l, 0, W)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == W {
		n = l
		o = C
		p = 3
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 498
	E = e + 8
	goto o
p:
	m.StepsLeft = b - 1
	Fn4557(m, 495, E)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		Z = E
		aa = q
		ab = Y
		goto c
	}
	goto q
r:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
}
func Fn670(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, F, G, H, I, J, q, K, L, r, h, N, O, P, Q, R int32
	var S, T, f, U, V, s, e, W, t, i, X, Y, Z, aa, ab, u int32
	var ac, ad, v, j, ae, af, ag, ah, ai, aj, ak, k, al, am, g, an int32
	var w, ao, ap, c, aq, ar, l, as, at, x, au, av, aw, y, z, A int32
	var ax, ay, az, aA, aB, aC, B, aD, aE, aF, C, aG, d, aH, aI, D int32
	var aJ, aK, aL, aM, n, o, aN, aO, aP, aQ, aR, aS, E, aT, aU, aV int32
	_ = at
	p = 0
	F = m.G1
	if F == 2 {
		goto d
	}
	r = l0
	h = p
e:
	N = m.G1
	if N == 2 {
		goto f
	}
	f = p
g:
	U = m.G1
	if U == 0 {
		goto h
	}
	e = r
i:
	W = m.G1
	t = 0
	if base.B2i32(W == t)|base.B2i32(f == t) != 0 {
		goto j
	}
	d = h
k:
	aH = m.G1
	if aH == 0 {
		goto l
	}
m:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
q:
	aM = m.G1
	if aM == 0 {
		goto r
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
	h = L
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = o
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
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
	f = T
	goto g
h:
	V = m.G0
	s = V - 16
	m.G0 = s
	e = s
	goto i
j:
	i = 0
	X = m.G1
	if X == 2 {
		goto s
	}
	v = i
	j = i
t:
	ae = m.G1
	if ae == 2 {
		goto u
	}
	k = i
v:
	al = m.G1
	if al == 0 {
		goto w
	}
	g = v
x:
	an = m.G1
	w = 0
	if base.B2i32(an == w)|base.B2i32(k == w) != 0 {
		goto y
	}
	c = g
z:
	aq = m.G1
	if aq == 0 {
		goto A
	}
	l = j
B:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
D:
	av = m.G1
	if av == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = m.G1
	if aG == 1 {
		n = h
		o = 0
		goto a
	}
	d = C
	goto k
s:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = ac
	j = ad
	goto t
c:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = A
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	C = 0
	goto b
u:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	k = ak
	goto v
w:
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	g = am
	goto x
y:
	m.StepsLeft = b - 1
	ao = Fn4463(m, g, 8, 40)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = g
		z = j
		A = 0
		goto c
	}
	c = ao
	goto z
A:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar | 16777216
	l = c + 16
	goto B
C:
	m.StepsLeft = b - 1
	at = Fn7450(m, l, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	x = 1
	au = m.G1
	if au == x {
		y = c
		z = l
		A = x
		goto c
	}
	goto D
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	C = c
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	goto m
n:
	m.StepsLeft = b - 1
	Fn4598(m, 501, e)
	a = m.M
	b = m.StepsLeft
	D = 1
	aJ = m.G1
	if aJ == D {
		n = d
		o = D
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn4734(m, d, 502, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		n = d
		o = 2
		goto a
	}
	goto q
r:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
}
func Fn674(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ah, ai, aj, ak, al, q, am, an, ao, r, H, I, ap, aq, ar int32
	var as, at, au, av, s, aw, ax, J, K, ay, i, j, d, az, L, aA int32
	var aB, c, aC, f, aD, t, aE, aF, N, k, aG, u, O, aH, aI, v int32
	var P, aJ, aK, w, Q, aL, aM, R, l, aN, x, y, aO, n, aP, aQ int32
	var aR, aS, aT, g, aU, aV, aW, aX, aY, z, o, S, A, T, aZ, a0 int32
	var a1, a2, a3, a4, a5, B, a6, U, C, D, E, a7, V, a8, a9, e int32
	var ba, W, bb, bc, X, F, bd, Y, be, bf, Z, aa, ab, bg, bh, bi int32
	var bj, bk, bl, h, bm, bn, bo, ac, ad, bp, ae, bq, af, ag, br, bs int32
	var bt, bu, bv, bw, G, bx, by, bz int32
	p = 0
	ah = m.G1
	if ah == 2 {
		goto h
	}
	r = l0
	H = p
	I = p
i:
	ap = m.G1
	if ap == 2 {
		goto j
	}
	s = p
k:
	aw = m.G1
	if aw == 0 {
		goto l
	}
	i = r
	j = H
	d = I
m:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(s == L) != 0 {
		goto n
	}
	c = j
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
	ae = i
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = am
	H = ao
	I = an
	goto i
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = af
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	m.StepsLeft = b
	return 0
j:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto k
l:
	ax = m.G0
	J = ax - 16
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	i = K
	j = ay & 31
	d = J
	goto m
n:
	m.StepsLeft = b - 1
	aA = Fn680(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		af = j
		ag = 0
		goto b
	}
	c = aA
	goto o
p:
	f = 0
	aD = m.G0
	t = aD - 16
	if c == f {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 20 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = aF
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	goto q
a:
	if 44799 < uint32(c) {
		goto u
	}
	N = 8
v:
	k = int32(uint32(c) >> (uint(N) % 32))
	if k == 0 {
		x = f
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(aG) <= uint32(k) {
		x = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	O = u + 20
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if aH&1 == 0 {
		goto w
	}
	v = O
x:
	P = int32(uint32(k) >> 9)
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aJ) <= uint32(P) {
		l = f
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = *(*int32)(unsafe.Add(a, uint32(aK+P<<2)))
	if w == 0 {
		l = f
		goto e
	}
	Q = w + 20
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aL&1 != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aM
z:
	l = R + k&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = t + 12
	if l == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l+4)))
	x = aN
d:
	y = x
	goto c
u:
	N = 12
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	v = aI
	goto x
y:
	R = Q
	goto z
A:
	y = 0
	goto c
r:
	n = 0
	aP = m.G1
	if aP == 2 {
		goto B
	}
	z = 16941896
	o = d
	S = n
	A = n
	T = n
C:
	aZ = m.G1
	if aZ == 2 {
		goto D
	}
	B = n
E:
	a6 = m.G1
	if a6 == 0 {
		goto F
	}
	D = S
	E = T
G:
	a7 = m.G1
	V = 0
	if base.B2i32(a7 == V)|base.B2i32(B == V) != 0 {
		goto H
	}
	e = D
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	F = A
K:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(B == 1) != 0 {
		goto L
	}
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = 1
	bp = m.G1
	if bp == ad {
		af = c
		ag = ad
		goto b
	}
	ae = ac
	goto s
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = aU
	o = aY
	S = aV
	A = aW
	T = aX
	goto C
g:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ac = 0
	goto f
D:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a5
	goto E
F:
	U = m.G0
	C = U - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	D = U
	E = C
	goto G
H:
	m.StepsLeft = b - 1
	a8 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		Z = D
		aa = A
		ab = 0
		goto g
	}
	e = a8
	goto I
J:
	W = e + 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bb&32 != 0 {
		goto O
	}
	X = W
P:
	F = X
	goto K
O:
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bc
	goto P
L:
	m.StepsLeft = b - 1
	Fn7445(m, e, F, z, o)
	a = m.M
	b = m.StepsLeft
	Y = 1
	be = m.G1
	if be == Y {
		Z = e
		aa = F
		ab = Y
		goto g
	}
	goto M
N:
	m.G0 = E + 16
	ac = e
	goto f
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return ae
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, t, u, v, w, f, x, y, z, A, i, c, g, d, B int32
	var C, D, E, F, G, H, n, I, J, j, o, e, p, K, L, q int32
	var N, O, P, r, Q, R, k, S, T, U, V, W, X, Y, Z, h int32
	var aa, ab, ac int32
	l = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	i = l0
	c = l1
	g = l2
	d = l3
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	n = l
e:
	I = m.G1
	J = m.G1
	if J != 0 {
		goto f
	}
	j = base.B2i32(i == c)
g:
	if j != 0 {
		goto h
	}
	o = 1
i:
	if o != 0 {
		goto j
	}
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = x
	c = y
	g = z
	d = A
	goto c
m:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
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
	n = H
	goto e
f:
	j = l
	goto g
h:
	o = I
	goto i
j:
	e = i
	p = j
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = m.G1
	if K != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	q = L & 2
p:
	N = m.G1
	if q|N == 0 {
		goto q
	}
r:
	P = m.G1
	r = 0
	if base.B2i32(P == r)|base.B2i32(n == r) != 0 {
		goto s
	}
a:
	R = m.G1
	if R == 0 {
		goto t
	}
u:
	goto k
o:
	q = p
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn697(m, e, d)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto m
	}
	goto a
t:
	k = e + g
	S = base.B2i32(c != k)
	if c != k {
		e = k
		p = S
		goto n
	}
	goto u
l:
	m.StepsLeft = b
	return 0
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, J, K, L, N, O, f, P, Q, R, S, j, k, g, x, T int32
	var U, V, W, X, Y, Z, y, aa, ab, b, z, l, n, o, ac, A int32
	var p, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, q, r, s int32
	var h, B, C, ao, ap, aq, ar, as, at, au, D, av, aw, t, E, u int32
	var v, ax, F, ay, az, G, aA, aB, aC, aD, aE, aF, aG, e, aH, aI int32
	var aJ, H, aK, I, aL, aM, aN, aO, aP, aQ, aR, i, aS, aT, aU int32
	w = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	j = l0
	k = l1
	g = l3
	x = w
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	y = w
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	l = j
	n = k
	o = x
g:
	ac = m.G1
	A = 0
	if base.B2i32(ac == A)|base.B2i32(y == A) != 0 {
		goto h
	}
	I = g
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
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
	j = P
	k = Q
	g = R
	x = S
	goto c
k:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = c
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	y = Z
	goto e
f:
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	z = b + 12
	l = z
	n = z
	o = b
	goto g
h:
	p = 0
	ad = m.G1
	if ad == 2 {
		goto l
	}
	q = 537
	r = l
	s = 538
	h = n
	B = p
	C = p
m:
	ao = m.G1
	if ao == 2 {
		goto n
	}
	D = p
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	u = B
	v = C
q:
	ax = m.G1
	F = 0
	if base.B2i32(ax == F)|base.B2i32(D == F) != 0 {
		goto r
	}
	G = h
s:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = m.G1
	if aK == 1 {
		goto k
	}
	I = H
	goto i
l:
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
	q = ai
	r = aj
	s = ak
	h = al
	B = an
	C = am
	goto m
u:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	H = 0
	goto a
n:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	D = au
	goto o
p:
	aw = m.G0
	t = aw - 16
	m.G0 = t
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = E
	u = E
	v = t
	goto q
r:
	m.StepsLeft = c - 1
	ay = Fn4149(m, u, q, r, s, h)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto u
	}
	G = ay
	goto s
t:
	m.G0 = v + 16
	H = G
	goto a
j:
	m.G0 = o + 32
	m.StepsLeft = c
	return I
}
func Fn781(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, p, q, r, s, t, g, u, v, w, d, e, j, x, y, z int32
	var A, B, C, D, k, E, F, f, G, l, H, I, b, J, n, K int32
	var L, N, O, P, Q, R, S, h, T, U, V int32
	var o, W, X int64
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	e = l1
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
	f = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	b = f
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
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = u
	e = v
	j = w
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
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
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
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+204))
	f = F
	goto f
g:
	m.StepsLeft = c - 1
	H = Fn5868(m, f, 108, 24)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	b = H
	goto h
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = o
	*(*int64)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 27648
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	n = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = n + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K&32767 | L<<15
	m.StepsLeft = c
	return b
}
func Fn814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, R, S, T, U, V, q, W, X, Y, r, c, s, Z, aa, ab int32
	var ac, ad, ae, af, E, ag, ah, F, j, G, H, ai, I, k, aj, ak int32
	var al, am, an, d, ao, ap, aq, ar, as, e, l, f, J, t, at, au int32
	var av, aw, ax, ay, az, n, aA, aB, u, g, aC, K, aD, aE, o, aF int32
	var aG, aH, h, p, aI, L, aJ, aK, N, aL, v, aM, w, aN, aO, O int32
	var aP, aQ, aR, aS, aT, x, y, z, A, aU, aV, aW, aX, aY, aZ, i int32
	var a0, a1, a2, a3, a4, a5, P, Q, a6, a7, a8, B, a9, ba, bb, bc int32
	var bd, be, C, bf, bg, bh int32
	_ = aP
	D = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	r = l0
	c = l1
	s = D
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	E = D
g:
	ag = m.G1
	ah = m.G1
	if ah != 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = F
	G = base.B2i32(F&32512 != 20224)
j:
	if G != 0 {
		goto k
	}
	H = 1
l:
	if H != 0 {
		goto m
	}
	Q = j
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 12
	V = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = W
	c = X
	s = Y
	goto e
p:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	E = af
	goto g
h:
	j = s
	G = s
	goto j
i:
	m.StepsLeft = b
	return 0
k:
	H = ag
	goto l
m:
	ai = m.G1
	I = 0
	if base.B2i32(ai == I)|base.B2i32(E == I) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if a4 != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = a5
t:
	Q = P
	goto n
q:
	k = 0
	aj = m.G1
	if aj == 2 {
		goto u
	}
	e = r
	l = 16845688
	f = k
	J = k
	t = k
v:
	at = m.G1
	if at == 2 {
		goto w
	}
	n = k
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	g = J
z:
	aC = m.G1
	K = 0
	if base.B2i32(aC == K)|base.B2i32(n == K) != 0 {
		goto A
	}
	o = l
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	h = f
	p = t
D:
	aI = m.G1
	if h != 0 {
		goto E
	}
	L = 1
F:
	if L != 0 {
		goto G
	}
	w = h
H:
	aN = m.G1
	if aN == 0 {
		goto I
	}
J:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
L:
	aR = m.G1
	if aR == 0 {
		goto M
	}
b:
	a3 = m.G1
	if a3 == 1 {
		goto p
	}
	goto r
u:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 20
	an = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = ao
	l = as
	f = ap
	J = aq
	t = ar
	goto v
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = A
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	goto b
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	n = az
	goto x
y:
	aB = m.G0
	u = aB - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	g = u
	goto z
A:
	m.StepsLeft = b - 1
	aD = Fn7448(m, l, f)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		x = l
		y = f
		z = t
		A = 0
		goto a
	}
	o = aD
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	h = aH
	p = aG
	goto D
E:
	L = aI
	goto F
G:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 1) != 0 {
		goto N
	}
	v = h
O:
	aM = m.G1
	if aM == 0 {
		goto P
	}
Q:
	w = v
	goto H
N:
	m.StepsLeft = b - 1
	aK = Fn7939(m, 16824143, 13)
	a = m.M
	b = m.StepsLeft
	N = 1
	aL = m.G1
	if aL == N {
		x = o
		y = h
		z = p
		A = N
		goto a
	}
	v = aK
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[21])) = v
	goto Q
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto J
K:
	O = 1
	m.StepsLeft = b - 1
	aP = Fn8625(m, p, w, O, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == O {
		x = o
		y = w
		z = p
		A = 2
		goto a
	}
	goto L
M:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	aT = aS | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(aT)
	m.G0 = g + 16
	goto b
s:
	P = j
	goto t
o:
	if Q&32512 != 11008 {
		B = c
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if a7 != 0 {
		B = c
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = a8
c:
	m.StepsLeft = b
	return B
}
func Fn831(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, q, r, s, t, g, u, v, d, h, w, x, y, z, A, B int32
	var C, j, D, E, f, F, k, G, H, b, I, l, J, K, L, N int32
	var O, P, Q, i, R, S, T int32
	var U, n, V, e, o int64
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	h = l1
	n = 0
b:
	w = m.G1
	if w == 2 {
		goto c
	}
	j = 0
d:
	D = m.G1
	if D == 0 {
		goto e
	}
	f = h
	e = n
f:
	F = m.G1
	k = 0
	if base.B2i32(F == k)|base.B2i32(j == k) != 0 {
		goto g
	}
	b = f
h:
	I = m.G1
	if I == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = u
	h = v
	n = U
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
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = e
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 16
	m.StepsLeft = c
	return 0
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
	V = *(*int64)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	f = E
	e = V
	goto f
g:
	m.StepsLeft = c - 1
	G = Fn5868(m, f, 95, 24)
	a = m.M
	c = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto j
	}
	b = G
	goto h
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = o
	*(*int64)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 24320
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
	l = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J&32767 | base.I32_wrap_i64(e)<<15
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = l + 1
	m.StepsLeft = c
	return b
}
func Fn847(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, p, q, r, s, t, g, u, v, w, d, e, j, x, y, z int32
	var A, B, C, D, k, E, F, f, G, l, H, I, b, J, n, K int32
	var L, N, O, P, Q, R, S, h, T, U, V int32
	var o, W, X int64
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	d = l0
	e = l1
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
	f = j
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(k == l) != 0 {
		goto g
	}
	b = f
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
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = u
	e = v
	j = w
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
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 12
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
	k = D
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(d)+204))
	f = F
	goto f
g:
	m.StepsLeft = c - 1
	H = Fn5868(m, f, 44, 24)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	b = H
	goto h
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = o
	*(*int64)(unsafe.Add(a, uint32(b+12))) = o
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11264
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	n = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = n + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K&32767 | L<<15
	m.StepsLeft = c
	return b
}
func Fn862(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aD, aE, aF, aG, aH, I, aI, aJ, c, o, aK, aL, aM, aN, aO int32
	var aP, aQ, B, aR, aS, aT, aU, J, K, aV, L, j, aW, aX, aY, aZ int32
	var a0, p, a1, a2, a3, a4, d, N, O, P, a5, a6, a7, a8, a9, ba int32
	var bb, Q, bc, R, S, h, e, C, bd, be, bf, bg, q, T, bh, U int32
	var bi, V, W, bj, bk, X, bl, Y, Z, r, aa, bm, bn, ab, bo, ac int32
	var k, bp, s, bq, ad, br, D, t, bs, ae, bt, bu, bv, bw, bx, by int32
	var u, bz, bA, bB, bC, bD, E, af, ag, bE, ah, bF, l, bG, bH, bI int32
	var bJ, bK, v, bL, bM, bN, bO, f, ai, aj, ak, bP, bQ, bR, bS, bT int32
	var bU, bV, al, bW, am, an, i, g, F, bX, bY, bZ, b0, w, ao, b1 int32
	var ap, b2, aq, ar, b3, b4, as, b5, at, au, x, av, b6, b7, aw, b8 int32
	var ax, n, b9, y, ca, ay, cb, G, z, cc, az, cd, ce, cf, cg, ch int32
	var ci, A, cj, ck, cl, aA, cm, aB, cn, co, cp, cq, cr, cs, aC, ct int32
	var cu, cv int32
	H = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	c = l0
	o = l1
h:
	aK = m.G1
	if aK == 2 {
		goto i
	}
	B = H
j:
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	J = base.B2i32(aU == o)
l:
	if J != 0 {
		goto m
	}
	K = 1
n:
	if K != 0 {
		goto a
	}
o:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c = aI
	o = aJ
	goto h
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aB
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = c
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = o
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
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
	B = aQ
	goto j
k:
	J = H
	goto l
m:
	K = aR
	goto n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	L = 0
	if base.B2i32(aV == L)|base.B2i32(B == L) != 0 {
		goto r
	}
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
u:
	goto o
r:
	j = 0
	aW = m.G1
	if aW == 2 {
		goto v
	}
	d = c
	N = j
	O = j
	P = j
w:
	a5 = m.G1
	if a5 == 2 {
		goto x
	}
	Q = j
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	h = N
	e = O
	C = P
A:
	bd = m.G1
	if bd == 0 {
		goto B
	}
	q = C
	T = j
C:
	bh = m.G1
	U = 0
	if T&base.B2i32(bh == U) == U {
		goto D
	}
	r = h
	aa = q
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	ac = r
G:
	k = ac
c:
	bp = m.G1
	if bp == 0 {
		goto H
	}
d:
	bC = m.G1
	if bC == 1 {
		aB = 0
		goto b
	}
	goto s
v:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 16
	a0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = a1
	N = a2
	O = a3
	P = a4
	goto w
I:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = W
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	goto d
x:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Q = bb
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(d)+128))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h = R
	e = S
	C = base.B2i32(S == 0)
	goto A
B:
	if C != 0 {
		k = h
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	q = e
	T = base.B2i32(be == bg)
	goto C
D:
	bi = m.G1
	V = 0
	if base.B2i32(bi == V)|base.B2i32(Q == V) != 0 {
		goto J
	}
K:
	bk = m.G1
	if bk != 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = X
	Z = bl
M:
	r = Y
	aa = Z
	goto E
J:
	W = 0
	m.StepsLeft = b - 1
	Fn6343(m, d, 16805652, W)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto I
	}
	goto K
L:
	Y = h
	Z = q
	goto M
F:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bn
	if uint32(e) < 2 {
		k = r
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ac = bo
	goto G
N:
	m.StepsLeft = b - 1
	Fn4615(m, ab)
	a = m.M
	b = m.StepsLeft
	goto O
H:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if 2 <= uint32(s) {
		goto P
	}
	D = k
Q:
	t = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bs
	if 2 <= uint32(t) {
		goto R
	}
S:
	goto d
P:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if ad != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn4615(m, s)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(d)+128))
	D = br
	goto Q
T:
	m.StepsLeft = b - 1
	Fn4615(m, ad)
	a = m.M
	b = m.StepsLeft
	goto U
R:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4615(m, t)
	a = m.M
	b = m.StepsLeft
	goto S
V:
	m.StepsLeft = b - 1
	Fn4615(m, ae)
	a = m.M
	b = m.StepsLeft
	goto W
t:
	E = *(*int32)(unsafe.Add(a, uint32(c)+128))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af != 0 {
		goto X
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	Fn4615(m, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ag
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bE
Y:
	if ah != o {
		goto a
	}
	goto u
X:
	ah = af
	goto Y
p:
	l = 0
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	f = c
	ai = l
	aj = l
	ak = l
aa:
	bP = m.G1
	if bP == 2 {
		goto ab
	}
	al = l
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	i = ai
	g = aj
	F = ak
ae:
	bX = m.G1
	if bX == 0 {
		goto af
	}
	w = F
	ao = l
ag:
	b1 = m.G1
	ap = 0
	if ao&base.B2i32(b1 == ap) == ap {
		goto ah
	}
	x = i
	av = w
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	ax = x
ak:
	n = ax
e:
	b9 = m.G1
	if b9 == 0 {
		goto al
	}
f:
	aA = 1
	cm = m.G1
	if cm == aA {
		aB = aA
		goto b
	}
	goto q
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f = bL
	ai = bM
	aj = bN
	ak = bO
	goto aa
am:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ar
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = w
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto f
ab:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = bV
	goto ac
ad:
	am = *(*int32)(unsafe.Add(a, uint32(f)+128))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	i = am
	g = an
	F = base.B2i32(an == 0)
	goto ae
af:
	if F != 0 {
		n = i
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	w = g
	ao = base.B2i32(bY == b0)
	goto ag
ah:
	b2 = m.G1
	aq = 0
	if base.B2i32(b2 == aq)|base.B2i32(al == aq) != 0 {
		goto an
	}
ao:
	b4 = m.G1
	if b4 != 0 {
		goto ap
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+128))
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = as
	au = b5
aq:
	x = at
	av = au
	goto ai
an:
	ar = 0
	m.StepsLeft = b - 1
	Fn6343(m, f, 16805652, ar)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto am
	}
	goto ao
ap:
	at = i
	au = w
	goto aq
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b7
	if uint32(g) < 2 {
		n = x
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn4615(m, g)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ax = b8
	goto ak
ar:
	m.StepsLeft = b - 1
	Fn4615(m, aw)
	a = m.M
	b = m.StepsLeft
	goto as
al:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if 2 <= uint32(y) {
		goto at
	}
	G = n
au:
	z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cc
	if 2 <= uint32(z) {
		goto av
	}
aw:
	goto f
at:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn4615(m, y)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(f)+128))
	G = cb
	goto au
ax:
	m.StepsLeft = b - 1
	Fn4615(m, ay)
	a = m.M
	b = m.StepsLeft
	goto ay
av:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az != 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn4615(m, z)
	a = m.M
	b = m.StepsLeft
	goto aw
az:
	m.StepsLeft = b - 1
	Fn4615(m, az)
	a = m.M
	b = m.StepsLeft
	goto aA
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, n, w, x, y, o, f, p, g, z, L, q, A, h, r, N int32
	var O, P, s, B, Q, t, C, R, D, i, c, j, d, E, S, u int32
	var F, T, G, H, I, U, k, J, V, K, v, W, e int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if y == l {
		c = x
		j = w
		d = l
		goto b
	}
	o = x
	f = w
	p = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 2 <= uint32(g) {
		goto f
	}
	if g != 1 {
		c = o
		j = f
		d = p
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	h = 0
	if A == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(A+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r+86))))
	if N&32 != 0 {
		goto g
	}
	s = r
h:
	B = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if B == 0 {
		i = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s+24)))
	t = Q
	C = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if l1 != R {
		goto j
	}
	i = 1
c:
	m.StepsLeft = b
	return i
b:
	if uint32(c) < 2 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E <= 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	u = S
	F = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == T {
		goto l
	}
	G = F - 1
	if G != 0 {
		u = u + 4
		F = G
		goto k
	}
d:
	H = 0
	if uint32(d) < 2 {
		e = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I <= 0 {
		e = H
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 0
	J = I
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(k+U)))
	if V == l1 {
		goto n
	}
	K = J - 1
	if K != 0 {
		k = k + 4
		J = K
		goto m
	}
	m.StepsLeft = b
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if f != 0 {
		goto o
	}
	q = 0
p:
	if g != 0 {
		o = z
		f = q
		p = g
		goto e
	}
	c = z
	j = q
	d = l
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = L
	goto p
g:
	O = *(*int32)(unsafe.Add(a, uint32(r+108)))
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	s = P
	goto h
j:
	D = C - 1
	if D != 0 {
		t = t + 4
		C = D
		goto i
	}
	i = h
	goto c
l:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return e
n:
	v = 1
	if l2 == 0 {
		e = v
		goto a
	}
	if j == 0 {
		e = v
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + k
	e = v
	goto a
}
func Fn913(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, c, j, q, k, r, l, n, s, d, o, p int32
	var t, u, v, w, b int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = f + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(h) <= uint32(g) {
		b = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != 123 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	u = t | 32
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	b = 347
a:
	return b
c:
	if i != 64 {
		goto d
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if l != 64 {
		d = l
		goto b
	}
	n = f + 2
	if uint32(h) <= uint32(n) {
		b = e
		goto a
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	d = s
b:
	o = 348
	if 127 < uint32(d) {
		b = o
		goto a
	}
	if d == 95 {
		b = o
		goto a
	}
	if 4294967270 <= uint32(d&95-91) {
		goto e
	}
	p = 0
f:
	return p
d:
	if i != 36 {
		b = e
		goto a
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if c == 45 {
		goto g
	}
	if 4294967202 <= uint32(c-127) {
		goto h
	}
	if uint32(c-58) < 4294967286 {
		d = c
		goto b
	}
	b = 348
	goto a
g:
	j = f + 2
	if uint32(h) <= uint32(j) {
		b = e
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	d = q
	goto b
h:
	k = 348
	r = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c-32)>>3)&536870908)+uint32(_consts[22])))
	if int32(uint32(r)>>(uint(c)%32))&1 != 0 {
		b = k
		goto a
	}
	if uint32(c-58) < 4294967286 {
		d = c
		goto b
	}
	b = k
	goto a
e:
	p = 348
	goto f
}
func Fn920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, I, J, K, L, N, j, O, P, Q, d, k, x, R, S, T int32
	var U, V, W, X, l, Y, Z, e, f, c, aa, y, n, ab, ac, ad int32
	var ae, af, g, ag, ah, ai, aj, h, o, z, A, ak, al, am, an, ao int32
	var ap, aq, B, ar, as, at, p, q, au, C, av, aw, D, ax, ay, az int32
	var aA, aB, aC, aD, i, aE, aF, aG, E, aH, r, aI, aJ, aK, s, t int32
	var aL, u, aM, aN, aO, F, G, H, aP, aQ, aR, aS, aT, aU, v, aV int32
	var aW, aX int32
	_ = aM
	w = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	d = l0
	k = l1
	x = w
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	l = w
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	f = k
	c = x
h:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(l == y) != 0 {
		goto i
	}
	r = f
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	s = d
	t = r
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
c:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = O
	k = Q
	x = P
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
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
	e = Z - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	f = e + 15
	c = e
	goto h
i:
	n = 0
	ab = m.G1
	if ab == 2 {
		goto q
	}
	h = f
	o = 1
	z = n
	A = n
r:
	ak = m.G1
	if ak == 2 {
		goto s
	}
	B = n
t:
	ar = m.G1
	if ar == 0 {
		goto u
	}
	p = z
	q = A
v:
	au = m.G1
	C = 0
	if base.B2i32(au == C)|base.B2i32(B == C) != 0 {
		goto w
	}
	D = h
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aH = m.G1
	if aH == 1 {
		F = d
		G = f
		H = 0
		goto a
	}
	r = E
	goto j
q:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ag
	o = ah
	z = aj
	A = ai
	goto r
z:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	E = 0
	goto b
s:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	B = aq
	goto t
u:
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, _consts[24]))
	p = at
	q = as
	goto v
w:
	m.StepsLeft = b - 1
	av = Fn7527(m, p, h, o, q)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto z
	}
	D = av
	goto x
y:
	E = D
	goto b
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aK = *(*int32)(unsafe.Add(a, _consts[25]))
	s = aJ
	t = aK
	goto l
m:
	u = 1
	m.StepsLeft = b - 1
	aM = Fn8625(m, s, t, u, c)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == u {
		F = s
		G = t
		H = u
		goto a
	}
	goto n
o:
	m.G0 = c + 16
	goto p
}
func Fn928(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, C, D, E, F, G, f, H, I, J, b, g, r, K, L, N int32
	var O, P, Q, R, s, S, t, T, u, U, h, i, V, v, W, d int32
	var j, X, w, Y, Z, aa, ab, ac, k, ad, ae, af, e, l, n, ag int32
	var ah, ai, aj, ak, al, am, an, x, y, ao, ap, z, aq, ar, as, at int32
	var au, av, aw, o, ax, ay, az, A, aA, B, aB, aC, aD, aE, aF, aG int32
	var aH, p, aI, aJ, aK int32
	q = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	b = l0
	g = l1
	r = q
d:
	K = m.G1
	if K == 2 {
		goto e
	}
	s = q
f:
	S = m.G1
	if S == 0 {
		goto g
	}
	h = g
	i = r
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	d = h
	j = i
j:
	X = m.G1
	w = 0
	if base.B2i32(X == w)|base.B2i32(s == w) != 0 {
		goto k
	}
	B = d
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
a:
	m.StepsLeft = c
	return
c:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 12
	G = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = H
	g = I
	r = J
	goto d
n:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	m.StepsLeft = c
	return
e:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	s = R
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(T+t))) = uint8(g)
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = u
	i = base.B2i32(U < u)
	goto h
i:
	if i != 0 {
		goto a
	}
	v = h << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = v
	j = W
	goto j
k:
	Y = m.G1
	if Y == 2 {
		goto o
	}
	e = j
	l = d
	n = 1
p:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto q
	}
	x = 0
r:
	if base.B2i32(ag == 0)|base.B2i32(x == 0) != 0 {
		goto s
	}
	z = e
t:
	aq = m.G1
	if aq == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aA = m.G1
	if aA == 1 {
		goto n
	}
	B = A
	goto l
o:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 12
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = ad
	l = ae
	n = af
	goto p
v:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = y
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 12
	A = 0
	goto b
q:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	x = an
	goto r
s:
	y = 0
	m.StepsLeft = c - 1
	ao = Fn4613(m, e, l, n, y)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto v
	}
	z = ao
	goto t
u:
	A = z
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	goto a
}
func Fn972(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, l, as, at, R, S, e, T, U, n, V, W, X, o, Y int32
	var Z, aa, p, ab, ac, f, au, av, z, aw, ad, A, B, ae, ax, g int32
	var ay, az, q, aA, af, d, ag, aB, C, ah, D, aC, ai, aD, aE, E int32
	var aF, aj, F, G, ak, aG, h, aH, aI, r, aJ, s, aK, aL, t, aM int32
	var aN, u, aO, H, aP, al, I, J, am, aQ, i, aR, aS, v, aT, an int32
	var aU, K, aV, ao, L, N, ap, aW, j, aX, aY, w, aZ, a0, O, a1 int32
	var aq, P, Q, ar, a2, k, a3, a4, x, a5 int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto l
	}
m:
	a0 = m.G0
	O = a0 - 16
	m.G0 = O
	if l0 == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if a1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9849(m, l0)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = O + 16
	m.StepsLeft = b
	return
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if y != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if l != 0 {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if R != 0 {
		goto s
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if S != 0 {
		goto u
	}
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if f != 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if af != 0 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if s != 0 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if 2 <= uint32(t) {
		goto A
	}
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = m.G0
	H = aO - 16
	m.G0 = H
	if u == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, _consts[26]))
	if aP != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn9849(m, u)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = H + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	aU = m.G0
	K = aU - 16
	m.G0 = K
	if c == an {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, _consts[26]))
	if aV != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = K + 16
	goto m
o:
	m.StepsLeft = b - 1
	Fn5873(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, y)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	as = *(*int32)(unsafe.Add(a, uint32(l+20)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if !(5 <= uint32(at)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, as)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, l)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn4615(m, R)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	e = S
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 <= uint32(U) {
		goto F
	}
G:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(X) {
		goto H
	}
I:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 2 <= uint32(aa) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn4615(m, e)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		e = T
		goto E
	}
	goto k
F:
	n = U
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn4615(m, n)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(V) {
		n = V
		goto L
	}
	goto G
M:
	m.StepsLeft = b - 1
	Fn4615(m, W)
	a = m.M
	b = m.StepsLeft
	goto N
H:
	o = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn4615(m, o)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(Y) {
		o = Y
		goto O
	}
	goto I
P:
	m.StepsLeft = b - 1
	Fn4615(m, Z)
	a = m.M
	b = m.StepsLeft
	goto Q
J:
	p = aa
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn4615(m, p)
	a = m.M
	b = m.StepsLeft
	if 1 < uint32(ab) {
		p = ab
		goto R
	}
	goto K
S:
	m.StepsLeft = b - 1
	Fn4615(m, ac)
	a = m.M
	b = m.StepsLeft
	goto T
v:
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = au
	av = m.G0
	z = av - 16
	m.G0 = z
	if f == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	if aw != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn9849(m, f)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = z + 16
	goto k
U:
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad == 0 {
		goto V
	}
	g = ad
W:
	if g == 0 {
		q = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
	if ay != 0 {
		q = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+328)))
	m.StepsLeft = b - 1
	Fn4538(m, az, f)
	a = m.M
	b = m.StepsLeft
	goto i
a:
	m.StepsLeft = b - 1
	aA = Fn4448(m, q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aA, f)
	a = m.M
	b = m.StepsLeft
	goto i
V:
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	B = 0
	if A == B {
		q = B
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if ae == 0 {
		q = B
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	g = ax
	goto W
w:
	d = af
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < aB {
		goto Y
	}
Z:
	aE = m.G0
	E = aE - 16
	m.G0 = E
	if d == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, _consts[26]))
	if aF != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = E + 16
	if ag != 0 {
		d = ag
		goto X
	}
	goto x
Y:
	C = d + 12
	ah = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		goto ac
	}
ad:
	ai = ah + 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai < aD {
		C = C + 4
		ah = ai
		goto ab
	}
	goto Z
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(D+12)))
	m.StepsLeft = b - 1
	Fn4541(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4541(m, D)
	a = m.M
	b = m.StepsLeft
	goto ad
aa:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	if aj == 0 {
		goto ae
	}
	h = aj
af:
	if h == 0 {
		r = h
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	if aH != 0 {
		r = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aI, d)
	a = m.M
	b = m.StepsLeft
	goto j
b:
	m.StepsLeft = b - 1
	aJ = Fn4448(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aJ, d)
	a = m.M
	b = m.StepsLeft
	goto j
ae:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	G = 0
	if F == G {
		r = G
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if ak == 0 {
		r = G
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	h = aG
	goto af
y:
	aK = *(*int32)(unsafe.Add(a, uint32(s+20)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if !(5 <= uint32(aL)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, aK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, s)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	aM = *(*int32)(unsafe.Add(a, uint32(t+20)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if !(5 <= uint32(aN)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, t)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	if al == 0 {
		goto ag
	}
	i = al
ah:
	if i == 0 {
		v = i
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
	if aR != 0 {
		v = i
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aS, u)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	aT = Fn4448(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aT, u)
	a = m.M
	b = m.StepsLeft
	goto g
ag:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	J = 0
	if I == J {
		v = J
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if am == 0 {
		v = J
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(am+12)))
	i = aQ
	goto ah
D:
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if ao == 0 {
		goto ai
	}
	j = ao
aj:
	if j == 0 {
		w = j
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
	if aX != 0 {
		w = j
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aY, c)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	aZ = Fn4448(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, aZ, c)
	a = m.M
	b = m.StepsLeft
	goto h
ai:
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	N = 0
	if L == N {
		w = N
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if ap == 0 {
		w = N
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	j = aW
	goto aj
n:
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	if aq == 0 {
		goto ak
	}
	k = aq
al:
	if k == 0 {
		x = k
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a3 != 0 {
		x = k
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+328)))
	m.StepsLeft = b - 1
	Fn4538(m, a4, l0)
	a = m.M
	b = m.StepsLeft
	goto f
e:
	m.StepsLeft = b - 1
	a5 = Fn4448(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, a5, l0)
	a = m.M
	b = m.StepsLeft
	goto f
ak:
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	Q = 0
	if P == Q {
		x = Q
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if ar == 0 {
		x = Q
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	k = a2
	goto al
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, U, V, W, X, Y, f, Z, aa, ab, ac, g, k, h, z, ad int32
	var ae, af, ag, ah, ai, aj, l, ak, al, A, n, B, am, an, o, ao int32
	var C, ap, aq, c, ar, as, D, p, E, at, au, q, av, F, aw, r int32
	var ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, s, t, u, i int32
	var G, H, aI, aJ, aK, aL, aM, aN, aO, I, aP, aQ, v, J, w, x int32
	var aR, K, aS, aT, L, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2, a3 int32
	var N, O, a4, P, Q, a5, R, S, T, a6, a7, a8, a9, ba, bb, j int32
	var bc, bd, be int32
	y = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	g = l0
	k = l1
	h = l2
	z = y
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	l = y
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	o = z
h:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(l == C) != 0 {
		goto i
	}
	c = h
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	q = g
l:
	av = m.G1
	if q != 0 {
		goto m
	}
	F = 1
n:
	if F != 0 {
		goto o
	}
	Q = c
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = Z
	k = ac
	h = aa
	z = ab
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	al = m.G0
	A = 16
	n = al - A
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	m.StepsLeft = b - 1
	an = Fn8587(m, am)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + A
	o = base.B2i32(an != 0)
	goto h
i:
	m.StepsLeft = b - 1
	ap = Fn6086(m, g, k, h, o)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		R = g
		S = h
		T = 0
		goto a
	}
	c = ap
	goto j
k:
	as = m.G0
	D = 16
	p = as - D
	m.G0 = p
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	at = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	au = Fn8588(m, at)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + D
	q = base.B2i32(base.B2i32(au != 0) == 0)
	goto l
m:
	F = av
	goto n
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	P = c
s:
	Q = P
	goto p
r:
	r = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	s = 380
	t = c
	u = 679
	i = c
	G = r
	H = r
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	I = r
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	w = G
	x = H
y:
	aR = m.G1
	K = 0
	if base.B2i32(aR == K)|base.B2i32(I == K) != 0 {
		goto z
	}
	L = i
A:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 1
	a4 = m.G1
	if a4 == O {
		R = q
		S = c
		T = O
		goto a
	}
	P = N
	goto s
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aC
	t = aD
	u = aE
	i = aF
	G = aH
	H = aG
	goto u
C:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	N = 0
	goto b
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = aO
	goto w
x:
	aQ = m.G0
	v = aQ - 16
	m.G0 = v
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	w = J
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aS = Fn4149(m, w, s, t, u, i)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto C
	}
	L = aS
	goto A
B:
	m.G0 = x + 16
	N = L
	goto b
q:
	m.StepsLeft = b
	return Q
}
func Fn1031(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, U, V, W, X, Y, x, Z, aa, d, p, ab, ac, ad, ae, af int32
	var ag, ah, q, ai, y, h, aj, ak, al, am, an, i, ao, ap, aq, ar int32
	var c, e, g, z, as, at, au, av, aw, ax, ay, r, az, f, aA, aB int32
	var A, B, C, j, k, aC, s, D, aD, E, aE, aF, aG, F, aH, G int32
	var l, n, aI, aJ, t, aK, H, aL, aM, I, J, K, L, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, aV, N, aW, u, aX, aY, aZ, a0, O, a1 int32
	var v, a2, P, a3, a4, Q, R, S, a5, a6, a7, a8, a9, ba, T, bb int32
	var bc, bd int32
	w = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	d = l0
	p = w
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	q = w
h:
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(q == y) != 0 {
		goto i
	}
	u = p
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = d
l:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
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
	d = Z
	p = aa
	goto f
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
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
	q = ah
	goto h
i:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	c = d
	e = 17317276
	g = h
	z = h
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	r = h
s:
	az = m.G1
	if az != 0 {
		goto t
	}
	f = base.B2i32(c == 0)
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	C = h
	j = g
	k = f
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
y:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(r == E) != 0 {
		goto z
	}
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	l = j
	n = k
a:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	t = e
F:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		Q = d
		R = p
		S = 0
		goto b
	}
	u = N
	goto j
p:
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
	e = ap
	g = ar
	z = aq
	goto q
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
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = ay
	goto s
t:
	f = z
	goto u
v:
	if f != 0 {
		l = g
		n = f
		goto a
	}
	if c&3 != 0 {
		l = g
		n = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		l = g
		n = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	j = A
	k = B
	goto w
x:
	s = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == s {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if D != 0 {
		s = D
		goto J
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, k, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = e
		J = j
		K = k
		L = 0
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = c + 20
	if j&1 != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH
L:
	N = G
	goto c
K:
	G = F
	goto L
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn4020(m, c, t)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		I = t
		J = l
		K = n
		L = H
		goto d
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[27]))
		v = a1
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aY&3 != 0 {
		goto M
	}
N:
	O = 6
O:
	m.StepsLeft = b
	return O
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if a0&3 != 0 {
		O = 0
		goto O
	}
	goto N
m:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	a3 = m.G1
	if a3 == P {
		Q = v
		R = u
		S = P
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1032(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, U, V, W, X, Y, x, Z, aa, d, p, ab, ac, ad, ae, af int32
	var ag, ah, q, ai, y, h, aj, ak, al, am, an, i, ao, ap, aq, ar int32
	var c, e, g, z, as, at, au, av, aw, ax, ay, r, az, f, aA, aB int32
	var A, B, C, j, k, aC, s, D, aD, E, aE, aF, aG, F, aH, G int32
	var l, n, aI, aJ, t, aK, H, aL, aM, I, J, K, L, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, aV, N, aW, u, aX, aY, aZ, a0, O, a1 int32
	var v, a2, P, a3, a4, Q, R, S, a5, a6, a7, a8, a9, ba, T, bb int32
	var bc, bd int32
	w = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	d = l0
	p = w
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	q = w
h:
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(q == y) != 0 {
		goto i
	}
	u = p
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = d
l:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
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
	d = Z
	p = aa
	goto f
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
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
	q = ah
	goto h
i:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	c = d
	e = 17317276
	g = h
	z = h
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	r = h
s:
	az = m.G1
	if az != 0 {
		goto t
	}
	f = base.B2i32(c == 0)
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	C = h
	j = g
	k = f
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
y:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(r == E) != 0 {
		goto z
	}
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	l = j
	n = k
a:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	t = e
F:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		Q = d
		R = p
		S = 0
		goto b
	}
	u = N
	goto j
p:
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
	e = ap
	g = ar
	z = aq
	goto q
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
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = ay
	goto s
t:
	f = z
	goto u
v:
	if f != 0 {
		l = g
		n = f
		goto a
	}
	if c&3 != 0 {
		l = g
		n = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		l = g
		n = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	j = A
	k = B
	goto w
x:
	s = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == s {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if D != 0 {
		s = D
		goto J
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, k, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = e
		J = j
		K = k
		L = 0
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = c + 20
	if j&1 != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH
L:
	N = G
	goto c
K:
	G = F
	goto L
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn4020(m, c, t)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		I = t
		J = l
		K = n
		L = H
		goto d
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[27]))
		v = a1
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aY&1 != 0 {
		goto M
	}
N:
	O = 6
O:
	m.StepsLeft = b
	return O
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if a0&1 != 0 {
		O = 0
		goto O
	}
	goto N
m:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	a3 = m.G1
	if a3 == P {
		Q = v
		R = u
		S = P
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1033(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, U, V, W, X, Y, x, Z, aa, d, p, ab, ac, ad, ae, af int32
	var ag, ah, q, ai, y, h, aj, ak, al, am, an, i, ao, ap, aq, ar int32
	var c, e, g, z, as, at, au, av, aw, ax, ay, r, az, f, aA, aB int32
	var A, B, C, j, k, aC, s, D, aD, E, aE, aF, aG, F, aH, G int32
	var l, n, aI, aJ, t, aK, H, aL, aM, I, J, K, L, aN, aO, aP int32
	var aQ, aR, aS, o, aT, aU, aV, N, aW, u, aX, aY, aZ, a0, O, a1 int32
	var v, a2, P, a3, a4, Q, R, S, a5, a6, a7, a8, a9, ba, T, bb int32
	var bc, bd int32
	w = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	d = l0
	p = w
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	q = w
h:
	ai = m.G1
	y = 0
	if base.B2i32(ai == y)|base.B2i32(q == y) != 0 {
		goto i
	}
	u = p
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = d
l:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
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
	d = Z
	p = aa
	goto f
b:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 8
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
	q = ah
	goto h
i:
	h = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	c = d
	e = 17317276
	g = h
	z = h
q:
	as = m.G1
	if as == 2 {
		goto r
	}
	r = h
s:
	az = m.G1
	if az != 0 {
		goto t
	}
	f = base.B2i32(c == 0)
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	C = h
	j = g
	k = f
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
y:
	aD = m.G1
	E = 0
	if base.B2i32(aD == E)|base.B2i32(r == E) != 0 {
		goto z
	}
A:
	aF = m.G1
	if aF == 0 {
		goto B
	}
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	l = j
	n = k
a:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	t = e
F:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto G
	}
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G1
	if aW == 1 {
		Q = d
		R = p
		S = 0
		goto b
	}
	u = N
	goto j
p:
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
	e = ap
	g = ar
	z = aq
	goto q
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
r:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	r = ay
	goto s
t:
	f = z
	goto u
v:
	if f != 0 {
		l = g
		n = f
		goto a
	}
	if c&3 != 0 {
		l = g
		n = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		l = g
		n = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = A & -2
	C = B
	j = A
	k = B
	goto w
x:
	s = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == s {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if D != 0 {
		s = D
		goto J
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, k, e)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		I = e
		J = j
		K = k
		L = 0
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = c + 20
	if j&1 != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aH
L:
	N = G
	goto c
K:
	G = F
	goto L
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	t = aJ
	goto F
G:
	m.StepsLeft = b - 1
	Fn4020(m, c, t)
	a = m.M
	b = m.StepsLeft
	H = 1
	aL = m.G1
	if aL == H {
		I = t
		J = l
		K = n
		L = H
		goto d
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if u == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[27]))
		v = a1
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aY&2 != 0 {
		goto M
	}
N:
	O = 6
O:
	m.StepsLeft = b
	return O
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if a0&2 != 0 {
		O = 0
		goto O
	}
	goto N
m:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	a3 = m.G1
	if a3 == P {
		Q = v
		R = u
		S = P
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1051(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, S, T, U, V, W, r, X, Y, Z, s, t, E, aa, l, ab int32
	var ac, ad, ae, af, ag, ah, ai, F, G, aj, ak, al, am, an, H, ao int32
	var ap, c, I, aq, ar, as, at, au, av, aw, e, ax, f, ay, u, g int32
	var az, J, v, aA, K, aB, aC, aD, L, aE, d, aF, aG, aH, N, aI int32
	var h, aJ, aK, aL, w, aM, aN, n, aO, aP, aQ, x, y, aR, aS, z int32
	var aT, aU, aV, i, j, k, aW, aX, aY, aZ, a0, a1, O, a2, a3, a4 int32
	var P, a5, o, a6, p, A, a7, Q, a8, a9, R, B, ba, C, bb, bc int32
	var bd, be, bf, bg, D, bh, bi, bj int32
	q = 0
	S = m.G1
	if S == 2 {
		goto f
	}
	s = l0
	t = q
	E = q
g:
	aa = m.G1
	if aa != 0 {
		goto h
	}
	l = 2
i:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto j
	}
	F = q
k:
	if base.B2i32(ab == 0)|base.B2i32(F == 0) != 0 {
		goto l
	}
	o = t
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 12
	W = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = X
	t = Z
	E = Y
	goto g
o:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
	m.StepsLeft = b
	return 0
h:
	l = E
	goto i
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = ai
	goto k
l:
	G = 0
	aj = m.G1
	if aj == 2 {
		goto p
	}
	c = s
	I = G
q:
	aq = m.G1
	if aq == 2 {
		goto r
	}
	e = G
s:
	ax = m.G1
	if ax != 0 {
		goto t
	}
	f = base.B2i32(c == 0)
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	g = f
w:
	az = m.G1
	if g != 0 {
		goto x
	}
	J = 1
y:
	v = 0
	aA = m.G1
	if base.B2i32(aA == v)|base.B2i32(e == v) != 0 {
		goto z
	}
	K = v
A:
	if K != 0 {
		goto B
	}
C:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	d = g
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
	h = d
b:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	w = h
J:
	aM = m.G1
	if aM == 0 {
		goto K
	}
	n = c
L:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	aQ = m.G1
	if aQ == 0 {
		goto O
	}
	x = n
	y = w
c:
	aR = m.G1
	if aR == 0 {
		goto P
	}
	z = x
Q:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	aV = m.G1
	if aV == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = m.G1
	if a5 == 1 {
		goto o
	}
	o = P
	goto m
p:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = ao
	I = ap
	goto q
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = k
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = j
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	P = 0
	goto d
r:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto s
t:
	f = I
	goto u
v:
	if f != 0 {
		h = f
		goto b
	}
	if c&3 != 0 {
		h = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u&2048 != 0 {
		h = u
		goto b
	}
	g = base.B2i32(u&16415 != 16389)
	goto w
x:
	J = az
	goto y
z:
	K = J
	goto A
B:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = c
		j = g
		k = 0
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	aD = Fn4021(m, c, 17317276)
	a = m.M
	b = m.StepsLeft
	L = 1
	aE = m.G1
	if aE == L {
		i = c
		j = g
		k = L
		goto a
	}
	d = aD
	goto E
F:
	if d == 0 {
		w = d
		goto J
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aG&1 == 0 {
		x = c
		y = d
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	aI = base.B2i32(N&1 == 0)
	if N&1 == 0 {
		x = aI
		y = d
		goto c
	}
	P = d
	goto d
G:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = c
		j = h
		k = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aN = *(*int32)(unsafe.Add(a, _consts[27]))
	n = aN
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = n
		j = w
		k = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aS = *(*int32)(unsafe.Add(a, _consts[27]))
	z = aS
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16862308, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		i = z
		j = y
		k = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 2 {
		C = l
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a7 <= A {
		C = l
		goto e
	}
	Q = p + 16
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if a8&32 != 0 {
		goto U
	}
	R = Q
V:
	B = 1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A + B
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R+A))))
	C = ba<<(uint(B)%32) | B
e:
	m.StepsLeft = b
	return C
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = a9
	goto V
}
func Fn1118(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, V, W, X, Y, Z, y, aa, ab, g, r, ac, ad, ae, af, ag int32
	var ah, ai, s, aj, z, h, ak, al, am, an, ao, i, ap, aq, ar, as int32
	var c, d, f, A, at, au, av, aw, ax, ay, az, t, aA, e, aB, aC int32
	var B, C, D, j, k, aD, u, E, aE, F, aF, aG, aH, G, aI, H int32
	var l, n, aJ, aK, v, aL, I, aM, aN, J, K, L, N, aO, aP, aQ int32
	var aR, aS, aT, o, aU, aV, aW, O, aX, p, aY, aZ, w, a0, a1, q int32
	var a2, P, a3, a4, Q, a5, a6, R, S, T, a7, a8, a9, ba, bb, bc int32
	var U, bd, be, bf int32
	x = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	g = l0
	r = x
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	s = x
h:
	aj = m.G1
	z = 0
	if base.B2i32(aj == z)|base.B2i32(s == z) != 0 {
		goto i
	}
	p = g
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	w = r
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	q = p
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(s == 1) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	Q = q
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = aa
	r = ab
	goto f
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = T
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(U))) = R
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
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
	s = ai
	goto h
i:
	h = 0
	ak = m.G1
	if ak == 2 {
		goto t
	}
	c = g
	d = 17317340
	f = h
	A = h
u:
	at = m.G1
	if at == 2 {
		goto v
	}
	t = h
w:
	aA = m.G1
	if aA != 0 {
		goto x
	}
	e = base.B2i32(c == 0)
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	D = h
	j = f
	k = e
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
C:
	aE = m.G1
	F = 0
	if base.B2i32(aE == F)|base.B2i32(t == F) != 0 {
		goto D
	}
E:
	aG = m.G1
	if aG == 0 {
		goto F
	}
G:
	aH = m.G1
	if aH == 0 {
		goto H
	}
	l = j
	n = k
a:
	aJ = m.G1
	if aJ == 0 {
		goto I
	}
	v = d
J:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(t == 1) != 0 {
		goto K
	}
L:
	aN = m.G1
	if aN == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		R = g
		S = r
		T = 0
		goto b
	}
	p = O
	goto j
t:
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
	c = ap
	d = aq
	f = as
	A = ar
	goto u
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	O = 0
	goto c
v:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = az
	goto w
x:
	e = A
	goto y
z:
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
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		l = f
		n = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	j = B
	k = C
	goto A
B:
	u = D
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == u {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if E != 0 {
		u = E
		goto N
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn4019(m, k, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		J = d
		K = j
		L = k
		N = 0
		goto d
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	G = c + 20
	if j&1 != 0 {
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aI
P:
	O = H
	goto c
O:
	H = G
	goto P
I:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aK
	goto J
K:
	m.StepsLeft = b - 1
	Fn4020(m, c, v)
	a = m.M
	b = m.StepsLeft
	I = 1
	aM = m.G1
	if aM == I {
		J = v
		K = l
		L = n
		N = I
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = base.B2i32(aZ != 2)
	goto l
m:
	if w != 0 {
		Q = p
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	q = a1
	goto n
o:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	a3 = m.G1
	if a3 == P {
		R = q
		S = w
		T = P
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b
	return (0 - a6&1) & 6
}
func Fn1125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, V, W, X, Y, Z, x, aa, ab, h, y, ac, q, ad, ae, af int32
	var ag, ah, ai, aj, r, ak, z, i, al, am, an, ao, ap, j, aq, ar int32
	var as, at, c, d, f, A, au, av, aw, ax, ay, az, aA, s, aB, e int32
	var aC, aD, B, C, D, k, l, aE, t, E, aF, F, aG, aH, aI, G int32
	var aJ, H, n, o, aK, aL, u, aM, I, aN, aO, J, K, L, N, aP int32
	var aQ, aR, aS, aT, aU, p, aV, aW, aX, O, aY, g, aZ, a0, a1, a2 int32
	var P, Q, a3, v, a4, R, a5, a6, S, T, a7, a8, a9, ba, bb, bc int32
	var U, bd, be, bf int32
	w = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	h = l0
	y = w
f:
	ac = m.G1
	if ac != 0 {
		goto g
	}
	q = 2
h:
	ad = m.G1
	if ad == 2 {
		goto i
	}
	r = w
j:
	ak = m.G1
	z = 0
	if base.B2i32(ak == z)|base.B2i32(r == z) != 0 {
		goto k
	}
	g = h
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	v = g
n:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = T
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(U))) = S
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = q
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 8
	m.StepsLeft = b
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = aa
	y = ab
	goto f
g:
	q = y
	goto h
i:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = aj
	goto j
k:
	i = 0
	al = m.G1
	if al == 2 {
		goto r
	}
	c = h
	d = 17317340
	f = i
	A = i
s:
	au = m.G1
	if au == 2 {
		goto t
	}
	s = i
u:
	aB = m.G1
	if aB != 0 {
		goto v
	}
	e = base.B2i32(c == 0)
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	D = i
	k = f
	l = e
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
A:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(s == F) != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
E:
	aI = m.G1
	if aI == 0 {
		goto F
	}
	n = k
	o = l
a:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	u = d
H:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(s == 1) != 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = m.G1
	if aY == 1 {
		S = h
		T = 0
		goto b
	}
	g = O
	goto l
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = aq
	d = ar
	f = at
	A = as
	goto s
d:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = K
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	O = 0
	goto c
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	s = aA
	goto u
v:
	e = A
	goto w
x:
	if e != 0 {
		n = f
		o = e
		goto a
	}
	if c&3 != 0 {
		n = f
		o = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD&31 != 12 {
		n = f
		o = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+16)))
	C = B & -2
	D = C
	k = B
	l = C
	goto y
z:
	t = D
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if E != 0 {
		t = E
		goto L
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, l, d)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		J = d
		K = k
		L = l
		N = 0
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	G = c + 20
	if k&1 != 0 {
		goto M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aJ
N:
	O = H
	goto c
M:
	H = G
	goto N
G:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aL
	goto H
I:
	m.StepsLeft = b - 1
	Fn4020(m, c, u)
	a = m.M
	b = m.StepsLeft
	I = 1
	aN = m.G1
	if aN == I {
		J = u
		K = n
		L = o
		N = I
		goto d
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a0 == 2 {
		a3 = *(*int32)(unsafe.Add(a, _consts[2]))
		v = a3
		goto n
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a1&1 != 0 {
		goto O
	}
	Q = q
P:
	m.StepsLeft = b
	return Q
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	P = 1
	Q = a2<<(uint(P)%32) | P
	goto P
o:
	m.StepsLeft = b - 1
	Fn3993(m, v, 16797766, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	a5 = m.G1
	if a5 == R {
		S = v
		T = R
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, o, p, j, q, r, s, k, t, u, v, w, h, c, x int32
	var i, l, y, z, A, n, B, C, D, E, F, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(b)
	if 0 <= g {
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		d = p
		e = 2
		f = 1
	} else {
		if b&224 == 192 {
			j = 2
			q = int32(uint32(g)>>(uint(j)%32)) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(q)
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			d = r&63 | s<<6
			e = j
			f = 1
		} else {
			if b&240 == 224 {
				k = 2
				t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				u = int32(uint32(t)>>(uint(k)%32)) ^ 32 | g<<4
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(u)
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				d = v ^ -128 | w<<6
				e = k
				f = 1
			} else {
				h = 4
				c = 2
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				i = 3
				l = b<<(uint(c)%32)&28 | int32(uint32(x)>>(uint(h)%32))&i - 1
				y = int32(uint32(l)>>(uint(c)%32)) | 216
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(y)
				z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				n = 6
				B = int32(uint32(z)>>(uint(h)%32)) + 248 | (A<<(uint(c)%32)&60 | l<<(uint(n)%32))
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(B)
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				D = int32(uint32(C)>>(uint(c)%32))&i | 220
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(D)
				E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				d = E&127 | F<<(uint(n)%32)
				e = h
				f = i
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(f+l3))) = uint8(d)
	return e
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, U, V, W, X, Y, f, Z, aa, ab, ac, g, k, h, z, ad int32
	var ae, af, ag, ah, ai, aj, l, ak, al, A, n, B, am, an, o, ao int32
	var C, ap, aq, c, ar, as, D, p, E, at, au, q, av, F, aw, r int32
	var ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, s, t, u, i int32
	var G, H, aI, aJ, aK, aL, aM, aN, aO, I, aP, aQ, v, J, w, x int32
	var aR, K, aS, aT, L, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2, a3 int32
	var N, O, a4, P, Q, a5, R, S, T, a6, a7, a8, a9, ba, bb, j int32
	var bc, bd, be int32
	y = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	g = l0
	k = l1
	h = l2
	z = y
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	l = y
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	o = z
h:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(l == C) != 0 {
		goto i
	}
	c = h
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	q = g
l:
	av = m.G1
	if q != 0 {
		goto m
	}
	F = 1
n:
	if F != 0 {
		goto o
	}
	Q = c
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = Z
	k = ac
	h = aa
	z = ab
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	al = m.G0
	A = 16
	n = al - A
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	m.StepsLeft = b - 1
	an = Fn8587(m, am)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + A
	o = base.B2i32(an != 0)
	goto h
i:
	m.StepsLeft = b - 1
	ap = Fn6086(m, g, k, h, o)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		R = g
		S = h
		T = 0
		goto a
	}
	c = ap
	goto j
k:
	as = m.G0
	D = 16
	p = as - D
	m.G0 = p
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	at = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	au = Fn8588(m, at)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + D
	q = base.B2i32(base.B2i32(au != 0) == 0)
	goto l
m:
	F = av
	goto n
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	P = c
s:
	Q = P
	goto p
r:
	r = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	s = 380
	t = c
	u = 926
	i = c
	G = r
	H = r
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	I = r
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	w = G
	x = H
y:
	aR = m.G1
	K = 0
	if base.B2i32(aR == K)|base.B2i32(I == K) != 0 {
		goto z
	}
	L = i
A:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 1
	a4 = m.G1
	if a4 == O {
		R = q
		S = c
		T = O
		goto a
	}
	P = N
	goto s
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aC
	t = aD
	u = aE
	i = aF
	G = aH
	H = aG
	goto u
C:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	N = 0
	goto b
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = aO
	goto w
x:
	aQ = m.G0
	v = aQ - 16
	m.G0 = v
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	w = J
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aS = Fn4149(m, w, s, t, u, i)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto C
	}
	L = aS
	goto A
B:
	m.G0 = x + 16
	N = L
	goto b
q:
	m.StepsLeft = b
	return Q
}
func Fn1337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, af, ag, n, ah, ai, aj, ak, al, am, an, o int32
	var ao, G, p, ap, aq, ar, as, at, w, au, av, aw, c, g, H, ax int32
	var ay, az, aA, aB, aC, aD, h, aE, d, aF, aG, I, J, K, e, f int32
	var aH, x, L, aI, N, aJ, aK, aL, O, aM, i, P, j, k, aN, Q int32
	var aO, aP, R, y, z, aQ, aR, q, aS, aT, aU, S, T, U, aV, aW int32
	var A, aX, aY, aZ, r, s, t, u, a0, a1, a2, a3, a4, a5, B, a6 int32
	var a7, a8, V, a9, v, ba, C, bb, bc, l, bd, W, be, bf, X, bg int32
	var Y, bh, D, bi, bj, bk, E, F, bl, bm, bn, bo, bp, Z, bq, br int32
	var bs, bt, bu int32
	aa = m.G1
	if aa == 2 {
		goto e
	}
	n = l0
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	o = 0
h:
	ao = m.G1
	G = 0
	if base.B2i32(ao == G)|base.B2i32(o == G) != 0 {
		goto i
	}
	v = n
j:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(o == 1) != 0 {
		goto k
	}
	l = v
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	D = l
n:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(o == 2) != 0 {
		goto o
	}
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = F
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + Z
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + Z
	m.StepsLeft = b
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	o = an
	goto h
i:
	p = 0
	ap = m.G1
	if ap == 2 {
		goto r
	}
	c = n
	g = p
	H = p
s:
	ax = m.G1
	if ax == 2 {
		goto t
	}
	h = p
u:
	aE = m.G1
	if aE != 0 {
		goto v
	}
	d = base.B2i32(c == 0)
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	K = p
	e = g
	f = d
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
A:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(h == N) != 0 {
		goto B
	}
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
E:
	aL = m.G1
	if aL == 0 {
		goto F
	}
	j = e
	k = f
c:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	R = c
	y = j
	z = k
J:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
	q = R
L:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
N:
	aU = m.G1
	if aU == 0 {
		goto O
	}
	S = q
	T = y
	U = z
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
	A = S
R:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
T:
	aZ = m.G1
	if aZ == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = m.G1
	if a9 == 1 {
		E = n
		F = 0
		goto b
	}
	v = V
	goto j
r:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = au
	g = aw
	H = av
	goto s
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = u
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	V = 0
	goto d
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aD
	goto u
v:
	d = H
	goto w
x:
	if d != 0 {
		j = g
		k = d
		goto c
	}
	if c&3 != 0 {
		j = g
		k = d
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		j = g
		k = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I & -2
	K = J
	e = I
	f = J
	goto y
z:
	x = K
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 17924592 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if L != 0 {
		x = L
		goto V
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4019(m, f, 17924592)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = c
		s = e
		t = f
		u = 0
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	O = c + 20
	if e&1 == 0 {
		goto W
	}
	i = O
X:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if P&1 == 0 {
		R = i
		y = e
		z = f
		goto J
	}
	if P&64 != 0 {
		S = i
		T = e
		U = f
		goto P
	}
	V = i
	goto d
W:
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	i = aM
	goto X
G:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16879315)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aO = m.G1
	if aO == Q {
		r = c
		s = j
		t = k
		u = Q
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	q = aR
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		r = q
		s = y
		t = z
		u = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aW = *(*int32)(unsafe.Add(a, _consts[29]))
	A = aW
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, A, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		r = A
		s = T
		t = U
		u = 3
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = 1
	m.StepsLeft = b - 1
	bb = Fn1379(m, v, C, 2)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == C {
		E = v
		F = C
		goto b
	}
	l = bb
	goto l
m:
	if l == 2 {
		bh = *(*int32)(unsafe.Add(a, _consts[30]))
		D = bh
		goto n
	}
	W = l + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if be&32 != 0 {
		goto Y
	}
	X = W
Z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = 1
	m.StepsLeft = b
	return bg<<(uint(Y)%32) | Y
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bf
	goto Z
o:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16902570, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		E = D
		F = 2
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1358(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, x, y, e, z, A, B, C, c, l, n, o, D int32
	var E, F, G, H, I, J, h, K, L, N, O, i, j, k, P, p int32
	var Q, R, S, f, T, U, q, V, r, W, s, t, X, Y, Z, aa int32
	var ab, ac, g, ad, ae, af int32
	d = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	l = d
	n = d
	o = d
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	h = d
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	i = l
	j = n
	k = o
g:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(h == p) != 0 {
		goto h
	}
i:
	R = m.G1
	if R == 0 {
		goto j
	}
	f = c
k:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	r = f
m:
	W = m.G1
	if W == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = z
	l = C
	n = A
	o = B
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
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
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
	h = J
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
	j = N
	k = L
	goto g
h:
	m.StepsLeft = b - 1
	Fn1359(m, j, k, i)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		s = c
		t = 0
		goto a
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	f = S
	goto k
l:
	m.StepsLeft = b - 1
	U = Fn1353(m, f)
	a = m.M
	b = m.StepsLeft
	q = 1
	V = m.G1
	if V == q {
		s = f
		t = q
		goto a
	}
	r = U
	goto m
n:
	m.StepsLeft = b
	return r
}
func Fn1576(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, A, B, C, D, o, E, F, c, p, G, H, I, J, K int32
	var L, N, q, O, r, s, g, P, t, h, i, j, u, Q, R, v int32
	var S, T, U, V, W, k, X, w, l, n, x, Y, d, Z, aa, e int32
	var ab, ac, ad, ae, af, ag, ah, y, ai, aj, ak int32
	_ = S
	f = 0
	z = m.G1
	if z == 2 {
		goto e
	}
	c = l0
	p = f
f:
	G = m.G1
	if G == 2 {
		goto g
	}
	q = f
h:
	O = m.G1
	if O == 0 {
		goto i
	}
	s = f
	g = p
j:
	P = m.G1
	if P == 0 {
		goto k
	}
l:
	R = m.G1
	v = 0
	if base.B2i32(R == v)|base.B2i32(q == v) != 0 {
		goto m
	}
n:
	U = m.G1
	if U == 0 {
		goto o
	}
c:
	V = m.G1
	if V == 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 8
	D = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = E
	p = F
	goto f
r:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 8
	m.StepsLeft = b
	return
g:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 4
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	q = N
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = base.B2i32(r == 0)
	g = r
	goto j
k:
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if h == 0 {
		goto d
	}
	if c == h {
		goto s
	}
	i = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j == 0 {
		goto d
	}
	if c != j {
		i = j
		goto t
	}
	u = i + 16
u:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
d:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto l
s:
	u = t + 60
	goto u
m:
	m.StepsLeft = b - 1
	S = Fn1778(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto r
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto c
p:
	W = m.G0
	k = W - 16
	m.G0 = k
	if c == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	if X != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = k + 16
	goto q
v:
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	if w == 0 {
		goto w
	}
	d = w
x:
	if d == 0 {
		e = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	if Z != 0 {
		e = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn4538(m, aa, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	ab = Fn4448(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, ab, c)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		e = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if x == 0 {
		e = n
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	d = Y
	goto x
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, r, s, t, u, e, v, w, x, f, g, l, y, z, A int32
	var B, C, D, E, n, F, G, b, h, i, d, H, o, I, J, K int32
	var L, N, p, O, P, Q, R, S, T, j, U, V, W int32
	_ = I
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	f = l0
	g = l1
	l = k
b:
	y = m.G1
	if y == 2 {
		goto c
	}
	n = k
d:
	F = m.G1
	if F == 0 {
		goto e
	}
	h = f
	i = g
	d = l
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
	l = x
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
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 12
	m.StepsLeft = c
	return 0
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	n = E
	goto d
e:
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = b + 8
	i = b + 4
	d = b
	goto f
g:
	m.StepsLeft = c - 1
	I = Fn1560(m, 1070, h, i)
	a = m.M
	c = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto j
	}
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.G0 = d + 32
	if L != 0 {
		goto k
	}
	p = N
l:
	m.StepsLeft = c
	return p
k:
	p = 0
	goto l
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, r, s, t, u, v, d, w, x, y, z, e, h, i, o, A int32
	var B, C, D, E, F, G, p, H, I, b, J, K, j, k, l, f int32
	var L, q, N, O, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	_ = N
	n = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	h = l1
	i = l2
	o = n
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	p = n
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	j = e
	k = h
	l = i
	f = o
f:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(p == q) != 0 {
		goto g
	}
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
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 16
	v = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = w
	h = x
	i = y
	o = z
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
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = G
	goto d
e:
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = K
	k = b + 16
	l = b + 12
	f = b
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn1560(m, j, k, l)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 32
	m.StepsLeft = c
	return Q
}
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, E, F, G, H, f, I, J, K, L, N, c, i, d, t int32
	var o, O, P, Q, R, S, T, U, u, V, W, v, w, X, p, q int32
	var x, y, Y, z, Z, aa, ab, ac, ad, j, ae, af, ag, e, r, k int32
	var ah, ai, aj, ak, al, am, an, ao, ap, A, aq, ar, g, as, B, at int32
	var au, av, aw, ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR int32
	var aS, C, s int64
	n = 0
	D = m.G1
	if D == 2 {
		goto c
	}
	c = l0
	i = l1
	d = l2
	t = n
	o = n
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	u = n
f:
	V = m.G1
	W = m.G1
	if W != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = v + d
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = w
	q = v
	x = base.B2i32(uint32(w) < uint32(X))
h:
	if x != 0 {
		goto i
	}
	y = 1
j:
	if y != 0 {
		goto k
	}
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 20
	H = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = I
	i = J
	d = K
	t = N
	o = L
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
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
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
	u = U
	goto f
g:
	p = t
	q = o
	x = o
	goto h
i:
	y = V
	goto j
k:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(u == z) != 0 {
		goto p
	}
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	goto l
p:
	Z = m.G1
	if Z == 2 {
		goto s
	}
	e = c
	r = i
	k = d
	C = 0
t:
	ah = m.G1
	if ah != 0 {
		goto u
	}
	s = base.I64_extend_i32_s(k)
v:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto w
	}
	A = 0
x:
	if base.B2i32(ai == 0)|base.B2i32(A == 0) != 0 {
		goto y
	}
	g = k
z:
	as = m.G1
	B = 0
	if base.B2i32(as == B)&base.B2i32(B < g) != 0 {
		goto A
	}
a:
	aF = m.G1
	if aF == 1 {
		goto o
	}
	goto q
s:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ae
	r = ag
	k = af
	C = aS
	goto t
B:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = s
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	goto a
u:
	s = C
	goto v
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	A = ap
	goto x
y:
	m.StepsLeft = b - 1
	aq = Fn1678(m, e, s)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto B
	}
	g = aq
	goto z
A:
	if g != 0 {
		goto C
	}
D:
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g + av
	goto a
C:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, at+au, r, g)
	goto D
r:
	m.StepsLeft = b
	return
m:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	if d == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, q+aI, i, d)
b:
	goto n
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aX, j, aY, O, o, aZ, a0, a1, e, P, p, Q, a2, R, S, x int32
	var a3, T, U, y, a4, V, z, a5, W, X, A, a6, Y, Z, B, a7 int32
	var aa, C, a8, ab, ac, ad, D, a9, ae, f, g, ba, bb, k, bc, E int32
	var q, af, F, ag, d, G, ah, ai, aj, ak, al, am, an, ao, ap, bd int32
	var aq, be, bf, r, bg, s, bh, ar, t, bi, H, h, as, at, au, av int32
	var I, aw, ax, ay, J, az, aA, bj, l, aB, K, i, bk, bl, u, L int32
	var aC, aD, aE, bm, aF, v, aG, bn, bo, aH, aI, aJ, bp, aK, N, aL int32
	var n, w, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, c, aW int64
	aX = m.G0
	j = aX - 16
	m.G0 = j
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 246 <= uint32((aY-58)&255) {
		goto j
	}
	if l0&3 == 0 {
		h = l0
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bf == 0 {
		goto k
	}
	r = l0 + 1
	if r&3 == 0 {
		h = r
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bg == 0 {
		l = r
		goto e
	}
	s = l0 + 2
	if s&3 == 0 {
		h = s
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bh == 0 {
		l = s
		goto e
	}
	ar = 3
	t = l0 + ar
	if t&ar == 0 {
		h = t
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bi == 0 {
		l = t
		goto e
	}
	H = l0 + 4
	if H&3 != 0 {
		l = H
		goto e
	}
	h = H
d:
	as = h - 5
	at = h - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	I = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = I
		goto l
	}
	ay = av
	J = I
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bj != 0 {
		ay = aA
		J = J + az
		goto m
	}
	l = aA
e:
	aB = l - l0
n:
	K = aB & 1073741823
	i = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))))
	if K != bk {
		goto g
	}
	if K == 0 {
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))))
	u = l0
	L = bl + 17948320
	aC = K + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aD != 0 {
		goto q
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[33]))))
	aH = 0
	aI = bo
r:
	if aH != aI {
		goto g
	}
h:
	if 4294967293 < uint32(i|-8) {
		goto s
	}
	aJ = 0
t:
	if aJ != 0 {
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))))
	N = bp
i:
	m.G0 = j + 16
	m.StepsLeft = b
	return N & 255
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	n = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 45 {
		goto u
	}
	switch o - 43 {
	case 0:
		goto v
	default:
		E = l0
		q = o
		aM = n
	case 5:
		goto w
	}
x:
	if uint32((q-58)&255) < 246 {
		goto c
	}
	if q&255 == 48 {
		goto y
	}
	d = E
	G = q
z:
	if 10 <= uint32((G-48)&255) {
		c = n
		goto a
	}
	aN = base.I64_extend_i32_u(G) & 15
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((ah-48)&255) {
		c = aN
		goto a
	}
	aO = aN*10 + base.I64_extend_i32_u(ah)&15
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((ai-48)&255) {
		c = aO
		goto a
	}
	aP = aO*10 + base.I64_extend_i32_u(ai)&15
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 9 < uint32((aj-48)&255) {
		c = aP
		goto a
	}
	aQ = aP*10 + base.I64_extend_i32_u(aj)&15
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if 9 < uint32((ak-48)&255) {
		c = aQ
		goto a
	}
	aR = aQ*10 + base.I64_extend_i32_u(ak)&15
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if 9 < uint32((al-48)&255) {
		c = aR
		goto a
	}
	aS = aR*10 + base.I64_extend_i32_u(al)&15
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if 9 < uint32((am-48)&255) {
		c = aS
		goto a
	}
	aT = aS*10 + base.I64_extend_i32_u(am)&15
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if 9 < uint32((an-48)&255) {
		c = aT
		goto a
	}
	aU = aT*10 + base.I64_extend_i32_u(an)&15
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 9 < uint32((ao-48)&255) {
		c = aU
		goto a
	}
	aV = aU*10 + base.I64_extend_i32_u(ao)&15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 9 < uint32((ap-48)&255) {
		c = aV
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if uint32((bd-48)&255) < 10 {
		goto c
	}
	c = aV*10 + base.I64_extend_i32_u(ap)&15
a:
	if 2147483647 < c+aM {
		goto c
	}
	if o == 45 {
		goto A
	}
	aW = c
B:
	aq = base.I32_wrap_i64(aW)
C:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aq
c:
	be = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = base.B2i32(be != 0)
	goto i
f:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	E = k
	q = bc
	aM = w
	goto x
u:
	k = l0 + 1
	w = -1
	goto f
v:
	k = l0 + 1
	w = n
	goto f
w:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aZ|32 != 120 {
		k = l0
		w = n
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[35]))))
	if a1&8 == 0 {
		k = l0
		w = n
		goto f
	}
	e = l0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = e + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if p == 48 {
		e = P
		goto D
	}
	Q = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[35]))))
	if a2&8 == Q {
		f = Q
		g = O
		goto b
	}
	R = 1
	S = (int32(uint32(base.I32_extend8_s(p<<(uint(R)%32)))>>7)&9 + p) & 15
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[35]))))
	if a3&8 == 0 {
		f = S
		g = R
		goto b
	}
	T = 4
	U = (int32(uint32(base.I32_extend8_s(x<<1))>>7)&9+x)&15 | S<<(uint(T)%32)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+T))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[35]))))
	if a4&8 == 0 {
		goto E
	}
	V = (int32(uint32(base.I32_extend8_s(y<<1))>>7)&9+y)&15 | U<<4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[35]))))
	if a5&8 == 0 {
		f = V
		g = 3
		goto b
	}
	W = 4
	X = (int32(uint32(base.I32_extend8_s(z<<1))>>7)&9+z)&15 | V<<(uint(W)%32)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[35]))))
	if a6&8 == 0 {
		f = X
		g = W
		goto b
	}
	Y = 7
	Z = (int32(uint32(base.I32_extend8_s(A<<1))>>(uint(Y)%32))&9+A)&15 | X<<4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[35]))))
	if a7&8 == 0 {
		goto F
	}
	aa = (int32(uint32(base.I32_extend8_s(B<<1))>>7)&9+B)&15 | Z<<4
	aL = 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+aL))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[35]))))
	if a8&aL == 0 {
		f = aa
		g = 6
		goto b
	}
	ab = 7
	ac = 9
	ad = (int32(uint32(base.I32_extend8_s(C<<1))>>(uint(ab)%32))&ac+C)&15 | aa<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+ac))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[35]))))
	if a9&8 == 0 {
		f = ad
		g = ab
		goto b
	}
	ae = ad << 4
	if ae < 0 {
		goto c
	}
	f = ae | (int32(uint32(base.I32_extend8_s(D<<1))>>7)&9+D)&15
	g = 8
b:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(P+g+1))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[35]))))
	if bb&8 == 0 {
		aq = f
		goto C
	}
	goto c
E:
	f = U
	g = 2
	goto b
F:
	f = Z
	g = 5
	goto b
y:
	af = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = af + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ag == 48 {
		af = F
		goto G
	}
	d = F
	G = ag
	goto z
A:
	aW = 0 - c
	goto B
k:
	aB = 0
	goto n
H:
	N = l2
	goto i
g:
	aK = i + 1
	if aK != 8 {
		i = aK
		goto o
	}
	goto H
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[33]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[33]))))
	if aE != aF {
		aH = aE
		aI = aF
		goto r
	}
	v = 1
	aG = aC - v
	if uint32(v) < uint32(aG) {
		u = u + v
		L = L + v
		aC = aG
		goto p
	}
	goto h
s:
	aJ = l1
	goto t
}
func Fn1793(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, A, B, C, D, n, E, F, c, o, G, H, I, J, K int32
	var L, N, p, O, g, P, Q, h, i, R, q, S, r, j, T, s int32
	var U, V, W, X, Y, t, Z, aa, d, e, ab, ac, ad, ae, af, ag int32
	var ah, ai, u, aj, ak, v, al, am, an, ao, ap, aq, ar, as, w, at int32
	var au, av, k, aw, x, l, ax, ay, az, aA, aB, aC, aD, y, aE, aF int32
	var aG int32
	f = 0
	z = m.G1
	if z == 2 {
		goto c
	}
	c = l0
	o = f
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	p = f
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	h = o
	i = f
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	j = h
j:
	T = m.G1
	s = 0
	if base.B2i32(T == s)|base.B2i32(p == s) != 0 {
		goto k
	}
	x = j
l:
	l = x
b:
	ax = m.G1
	if ax == 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = E
	o = F
	goto d
n:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 8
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
	p = N
	goto f
g:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if g&2 == 0 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if P == 1 {
		Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b
		return Q
	}
o:
	h = base.B2i32(g&16 == 0)
	i = g
	goto h
i:
	if h == 0 {
		goto p
	}
	r = 0
	if i&1 != 0 {
		l = r
		goto b
	}
	j = r
	goto j
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&1024 == 0 {
		l = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return q + S
k:
	U = m.G1
	if U == 2 {
		goto q
	}
	d = c
	e = 1
r:
	ab = m.G1
	ac = m.G1
	if ac == 2 {
		goto s
	}
	u = 0
t:
	if base.B2i32(ab == 0)|base.B2i32(u == 0) != 0 {
		goto u
	}
	v = e
v:
	al = m.G1
	if al == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aw = m.G1
	if aw == 1 {
		goto n
	}
	x = k
	goto l
q:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 8
	Y = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = Z
	e = aa
	goto r
x:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 8
	k = 0
	goto a
s:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	u = ai
	goto t
u:
	m.StepsLeft = b - 1
	aj = Fn1677(m, d, e)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto x
	}
	v = aj
	goto v
w:
	if v != 0 {
		am = *(*int32)(unsafe.Add(a, uint32(d)+12))
		k = am
		goto a
	}
	k = 0
	goto a
m:
	m.StepsLeft = b
	return l
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var r, A, B, s, C, t, D, u int64
	var v, k, E, d, w, x, l, e, y, n, f, o, g, h, p, i int32
	var q, j, c, z int32
	r = l3 + base.I64_extend_i32_s(l2)
	A = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if r <= A {
		goto c
	}
	z = 522
d:
	m.StepsLeft = b
	return z
c:
	if l3 != 0 {
		goto e
	}
f:
	v = l0 + 12
	s = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	if k == 0 {
		goto h
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	t = s + C
	if t <= l3 {
		v = k
		s = t
		goto g
	}
	d = k
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = base.I64_rem_s(l3, base.I64_extend_i32_s(w))
	x = base.I32_wrap_i64(D)
	l = w - x
	if l2 < l {
		goto i
	}
	e = l
j:
	if e != 0 {
		goto k
	}
l:
	y = 0
	n = l2 - l
	if n < y {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		c = f
		goto a
	}
	if f == 0 {
		c = f
		goto a
	}
	o = l1 + e
	g = n
	h = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g < p {
		goto n
	}
	i = p
o:
	if i != 0 {
		goto p
	}
q:
	q = g - p
	if q < 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		c = j
		goto a
	}
	if j != 0 {
		o = o + i
		g = q
		h = j
		goto m
	}
	c = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		goto r
	}
	u = 0
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	z = y
	goto d
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = E
	goto b
e:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if B == l3 {
		goto t
	}
	goto f
h:
	d = 0
	goto b
i:
	e = l2
	goto j
k:
	base.MemoryCopy(m, l1, d+x+4, e)
	goto l
n:
	i = g
	goto o
p:
	base.MemoryCopy(m, o, h+4, i)
	goto q
r:
	u = r
	goto s
}
func Fn2129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, t, u, v, w, c, x, y, z, A, B, d, g, l, n int32
	var o, C, D, E, F, G, H, I, p, J, q, K, L, N, i, h int32
	var j, O, r, P, Q, k, R, S, T, U, V, W, X, Y, e, Z int32
	var aa, ab int32
	f = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	g = l1
	l = f
	n = f
	o = f
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	p = f
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	i = l
	h = n
	j = o
f:
	O = m.G1
	r = 0
	if base.B2i32(O == r)|base.B2i32(p == r) != 0 {
		goto g
	}
	k = h
h:
	R = m.G1
	if R == 0 {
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
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = x
	g = y
	l = B
	n = z
	o = A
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
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 20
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
	p = I
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)+76))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	i = K
	h = q
	j = N
	goto f
g:
	m.StepsLeft = b - 1
	P = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	k = P
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(S+g<<1))) = uint16(k)
	m.StepsLeft = b
	return k
}
func Fn2263(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, n, o, p, g, q, r, e, f, s, t, u, v, w, x int32
	var y, z, h, A, B, b, C, D, E, i, F, G, H, I, J, K int32
	var j, L, N, O int32
	var d int64
	k = m.G1
	if k == 2 {
		goto a
	}
	e = l0
	f = l1
b:
	s = m.G1
	t = m.G1
	if t == 2 {
		goto c
	}
	h = 0
d:
	if base.B2i32(s == 0)|base.B2i32(h == 0) != 0 {
		goto e
	}
	b = e
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 8
	p = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = q
	f = r
	goto b
h:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J + 4
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 8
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
	h = z
	goto d
e:
	m.StepsLeft = c - 1
	A = Fn1684(m, e, 52)
	a = m.M
	c = m.StepsLeft
	B = m.G1
	if B == 1 {
		goto h
	}
	b = A
	goto f
g:
	if b != 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return b
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	D = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(D)
	E = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f != 0 {
		goto k
	}
	i = 545261568
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	goto j
k:
	i = 276826112
	goto l
}
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, t, u, v, w, x, g, y, z, A, e, h, k, B, C, D int32
	var E, F, G, H, l, I, n, i, o, p, b, f, q, r, J, K int32
	var s, L, N, O, P, Q, R, S, T, U, V, W, X, j, Y, Z int32
	var aa int32
	_ = L
	d = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	e = l0
	h = l1
	k = d
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	l = d
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	b = e
	f = k
	q = d
	r = d
g:
	J = m.G1
	if J == 0 {
		goto h
	}
i:
	K = m.G1
	s = 0
	if base.B2i32(K == s)|base.B2i32(l == s) != 0 {
		goto j
	}
a:
	O = m.G1
	if O == 0 {
		goto k
	}
l:
	m.StepsLeft = c
	return
b:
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
	h = z
	k = A
	goto c
m:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 12
	m.StepsLeft = c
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
	n = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if n != 0 {
		goto n
	}
	i = e
o:
	o = *(*int32)(unsafe.Add(a, uint32(i)+92))
	p = int32(1) << (uint(l2) % 32)
	b = i
	f = p
	q = o
	r = o & p
	goto g
n:
	i = n
	goto o
h:
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f | q
	if l2 != 1 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	L = Fn1742(m, b)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto m
	}
	goto a
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f | P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	R = Q | h
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(R)
	goto l
}
func Fn2296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, v, w, x, y, h, z, A, B, c, e, i, C, D, E int32
	var F, G, H, I, o, J, K, p, L, d, q, r, N, s, f, O int32
	var P, j, Q, k, R, S, g, T, U, V, W, X, Y, l, Z, aa int32
	var ab int32
	var t int64
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	e = l1
	i = n
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	o = n
d:
	J = m.G1
	K = m.G1
	if K != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	L = *(*int32)(unsafe.Add(a, uint32(c)+112))
	d = p
	q = base.B2i32(p < L)
f:
	if q != 0 {
		goto g
	}
	r = 1
h:
	if r != 0 {
		goto i
	}
	k = c
j:
	R = m.G1
	if R == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = z
	e = A
	i = B
	goto b
l:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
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
	o = I
	goto d
e:
	d = i
	q = i
	goto f
g:
	r = J
	goto h
i:
	N = m.G1
	s = 0
	if base.B2i32(N == s)|base.B2i32(o == s) != 0 {
		goto m
	}
	j = c
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	k = j
	goto j
m:
	f = 0
	m.StepsLeft = b - 1
	O = Fn1858(m, c, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto l
	}
	j = O
	goto n
o:
	m.StepsLeft = b
	return j
k:
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = d + 1
	S = *(*int32)(unsafe.Add(a, uint32(k)+104))
	g = S + d*20
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+1)) = t
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(g)+9)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b
	return d
}
func Fn2307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, v, w, x, y, g, z, A, B, c, d, h, C, D, E int32
	var F, G, H, I, n, J, K, o, L, e, p, q, N, r, i, O int32
	var P, s, Q, j, R, S, f, t, T, U, V, W, X, Y, k, Z int32
	var aa, ab int32
	l = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	d = l1
	h = l
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	n = l
d:
	J = m.G1
	K = m.G1
	if K != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+108))
	L = *(*int32)(unsafe.Add(a, uint32(c)+112))
	e = o
	p = base.B2i32(o < L)
f:
	if p != 0 {
		goto g
	}
	q = 1
h:
	if q != 0 {
		goto i
	}
	j = c
j:
	R = m.G1
	if R == 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = z
	d = A
	h = B
	goto b
m:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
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
	n = I
	goto d
e:
	e = h
	p = h
	goto f
g:
	q = J
	goto h
i:
	N = m.G1
	r = 0
	if base.B2i32(N == r)|base.B2i32(n == r) != 0 {
		goto n
	}
	s = c
o:
	Q = m.G1
	if Q == 0 {
		goto p
	}
	j = s
	goto j
n:
	i = 0
	m.StepsLeft = b - 1
	O = Fn1858(m, c, 9, i, d, i)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto m
	}
	s = O
	goto o
p:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = e + 1
	S = *(*int32)(unsafe.Add(a, uint32(j)+104))
	f = S + e*20
	t = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 9
	goto l
}
func Fn2343(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, r, s, t, u, v, e, w, x, y, z, b, d, k, l, A int32
	var B, C, D, E, F, G, n, H, h, o, I, i, j, J, p, K int32
	var L, N, O, q, P, Q, R, S, T, U, f, V, W, X int32
	_ = K
	g = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	b = l0
	d = l1
	k = g
	l = g
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = g
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	i = k
	j = l
f:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(n == p) != 0 {
		goto g
	}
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
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = w
	d = x
	k = z
	l = y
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
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d != o {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
		I = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 1
		i = o
		j = h
		goto f
	}
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	K = Fn2160(m, b, d)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O - q
	m.StepsLeft = c
	return q
}
func Fn2431(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var z, r, A, d, s, h, t, B, i, b, u, e, f, j, k, C int32
	var g, v, D, w, l, n, o, p, q, E, F, x, y int32
	var G, H int64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if z == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if r <= 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			d = A + 4
			s = r + 1
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				h = *(*int32)(unsafe.Add(a, uint32(d)))
				if h != 0 {
					t = *(*int32)(unsafe.Add(a, uint32(h)+4))
					B = *(*int32)(unsafe.Add(a, uint32(h)))
					*(*int32)(unsafe.Add(a, uint32(t)+4)) = B
					i = 1
					b = *(*int32)(unsafe.Add(a, uint32(t)))
					u = 0
					G = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
					H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
					e = base.I32_wrap_i64(G | H&56)
					f = e & 7
					if f == i {
						j = 0
						l = j
						n = j
						o = i
						p = u
						q = j
					} else {
						k = 0
						C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
						if C != 0 {
							l = k
							n = k
							o = i
							p = u
							q = k
						} else {
							if e&8 != 0 {
								g = 3
							} else {
								g = 2
							}
							if e&16 != 0 {
								v = 12
							} else {
								v = g << 2
							}
							D = base.B2i32(2 < uint32(f))
							if 2 < uint32(f) {
								w = g
							} else {
								w = 0
							}
							l = g
							n = v | w
							o = 0
							p = D
							q = base.B2i32(f == 4)
						}
					}
					*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(n)
					*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(l)
					*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(q)
					*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
					*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(o)
					E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
					F = base.B2i32(e&32 == 0) | E&254
					*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(F)
				} else {
				}
				x = 1
				y = s - x
				if uint32(x) < uint32(y) {
					d = d + 16
					s = y
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = c
	return
}
func Fn2513(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, o, p, q, r, s, g, t, u, b, d, v, w, x, y, z int32
	var A, B, e, C, D, E, h, F, G, i, H, I, J, K, L, j int32
	var N, k, O, l, P, Q, R, S, T, U, n, V, W, X int32
	_ = H
	f = 0
	o = m.G1
	if o == 2 {
		goto c
	}
	b = l0
	d = l1
d:
	v = m.G1
	if v == 2 {
		goto e
	}
	e = f
f:
	C = m.G1
	if C == 0 {
		goto g
	}
	h = f
h:
	F = m.G1
	if F == 0 {
		goto i
	}
j:
	G = m.G1
	i = 0
	if base.B2i32(G == i)|base.B2i32(e == i) != 0 {
		goto k
	}
a:
	J = m.G1
	if J == 0 {
		goto l
	}
m:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	k = b
o:
	O = m.G1
	if O == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 8
	s = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = t
	d = u
	goto d
b:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	m.StepsLeft = c
	return 0
e:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = B
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+27)))
	h = base.B2i32(E&4 == 0)
	goto h
i:
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1218
	goto j
k:
	m.StepsLeft = c - 1
	H = Fn2160(m, b, d)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		l = 0
		goto b
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1185
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1219
	goto m
n:
	m.StepsLeft = c - 1
	L = Fn2160(m, b, d)
	a = m.M
	c = m.StepsLeft
	j = 1
	N = m.G1
	if N == j {
		l = j
		goto b
	}
	k = L
	goto o
p:
	m.StepsLeft = c
	return k
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, p, q, r, s, t, u, v, w, x, y, i, j, e, f, z int32
	var g, k, l, h, n, o, A, B, C, D, c int32
	d = 0
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if p <= q {
		goto e
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+22)))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if !(r <= s) {
		m.StepsLeft = b
		return 0
	}
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if uint32(u) <= uint32(t) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v != w {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if y == 0 {
		goto c
	}
b:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if uint32(j) < uint32(i) {
		c = d
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if f-i <= e-j {
		c = d
		goto a
	}
	if e != 0 {
		goto f
	}
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if C&64 == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if D&64 == 0 {
		c = d
		goto a
	}
c:
	c = 1
a:
	m.StepsLeft = b
	return c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g - 1
	l = *(*int32)(unsafe.Add(a, uint32(z+k<<2)))
	if l != 0 {
		goto i
	}
d:
	if 1 < g {
		g = k
		goto h
	}
	goto g
i:
	h = f<<2 - 4
	n = f + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n - 1
	if o <= 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	B = *(*int32)(unsafe.Add(a, uint32(A+h)))
	if B != l {
		h = h - 4
		n = o
		goto j
	}
	goto d
	goto d
}
func Fn2669(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, n, p, q, j, r, s, e, t, k, f, u, v, w, x, y int32
	var z, o, g, A, l, h, B, d, i, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n != 168 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if v != w {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if x&3 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y != z {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+300))
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 == A {
		d = g
		i = o + 300
		goto b
	}
	l = g
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != l1 {
		l = h
		goto d
	}
	if b == 0 {
		goto a
	}
	d = h
	i = l + 12
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = d
a:
	m.StepsLeft = c
	return 0
c:
	if n != 78 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if p != q {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+116))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != s {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+300))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 == t {
		d = e
		i = j + 300
		goto b
	}
	k = e
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != l1 {
		k = f
		goto e
	}
	if b == 0 {
		goto a
	}
	d = f
	i = k + 12
	goto b
}
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var x, e, h, d, c, y, z, A, l, n, o, i, j, p, q, r int32
	var s, k, f, t, B, C, u, v, D, w, g int32
	x = m.G0
	e = x - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	h = l0
	d = l1
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[36]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 48 {
		goto c
	}
	o = n - 49
	i = h
	j = o
	p = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((q-58)&255) < 246 {
		g = c
		goto a
	}
	r = 1
	s = p*10 + q - 48
	if j&255 != 0 {
		i = i + r
		j = j - r
		p = s
		goto d
	}
	k = h + o&255 + 1
	f = s
e:
	if f < base.I32_extend8_s(y-48) {
		g = c
		goto a
	}
	if A < f {
		g = c
		goto a
	}
	if l == 0 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != C {
		g = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u + v
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	w = 1
	h = k + w
	d = d + v
	c = c + w
	goto b
g:
	m.StepsLeft = b
	return g
a:
	goto g
c:
	k = h
	f = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t + 4
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	g = c + 1
	goto a
}
func Fn2758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, w, x, y, g, z, A, c, h, B, C, D, E, F int32
	var G, H, i, I, J, j, k, l, n, f, d, o, p, K, L, q int32
	var N, O, r, s, P, Q, R, S, T, U, V, t, W, X, Y int32
	var Z int64
	e = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l1
	h = e
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	i = e
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	f = l0
	d = h
	o = e
	p = e
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(i == q) != 0 {
		goto i
	}
j:
	O = m.G1
	if O != 0 {
		goto k
	}
	r = 0
l:
	s = r
m:
	P = m.G1
	if P == 0 {
		goto n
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
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = z
	h = A
	goto b
o:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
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
	i = H
	goto d
e:
	J = m.G0
	j = J - 16
	m.G0 = j
	k = 8
	l = l0 - k
	m.StepsLeft = b - 1
	n = Fn9851(m, l, c+k)
	a = m.M
	b = m.StepsLeft
	f = n
	d = j
	o = base.B2i32(n == 0)
	p = l
	goto f
g:
	if o != 0 {
		Z = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
		*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(Z)
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_s(c)
	s = f + 8
	goto m
i:
	m.StepsLeft = b - 1
	Fn1658(m, 7, 16808705, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto o
	}
	goto j
k:
	r = c
	goto l
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return s
}
func Fn2852(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, u, v, w, x, h, y, z, c, i, A, B, C, D, E int32
	var F, G, e, H, I, d, J, j, K, k, l, L, N, O, n, f int32
	var P, Q, o, R, p, S, T, q, r, U, V, W, X, Y, Z, s int32
	var aa, ab, ac int32
	g = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	i = g
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	e = g
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	d = i
g:
	J = m.G1
	if d != 0 {
		goto h
	}
	j = 1
i:
	if j != 0 {
		goto j
	}
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	f = d
m:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	p = f
o:
	S = m.G1
	if S == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = y
	i = z
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	e = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = base.B2i32(I == 0)
	goto g
h:
	j = J
	goto i
j:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(e == k) != 0 {
		goto q
	}
r:
	N = m.G1
	if N == 0 {
		goto s
	}
	goto k
q:
	l = 0
	m.StepsLeft = b - 1
	Fn2806(m, c, 16824228, l)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		q = d
		r = l
		goto a
	}
	goto r
s:
	m.StepsLeft = b
	return 1
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+164)) = c + 8
	f = n
	goto m
n:
	m.StepsLeft = b - 1
	Q = Fn2828(m, c)
	a = m.M
	b = m.StepsLeft
	o = 1
	R = m.G1
	if R == o {
		q = f
		r = o
		goto a
	}
	p = Q
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+164)) = 0
	m.StepsLeft = b
	return p
}
func Fn2860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, c, i, z, A, B, C, D int32
	var E, F, j, G, H, k, d, I, J, K, l, L, n, e, N, O int32
	var P, f, Q, o, R, S, p, q, T, U, V, W, X, Y, Z, r int32
	var aa, ab, ac int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
	i = g
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	j = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	n = l1
	e = i
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	f = c
i:
	Q = m.G1
	o = 0
	if base.B2i32(Q == o)|base.B2i32(j == o) != 0 {
		goto j
	}
	p = e
k:
	q = p
l:
	T = m.G1
	if T == 0 {
		goto m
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
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = x
	i = y
	goto c
n:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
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
	j = F
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if k != 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n = base.B2i32(L <= l1)
	e = 0
	goto g
o:
	d = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I != 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != c {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K | 32
a:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		d = l
		goto q
	}
	goto p
h:
	if n != 0 {
		q = e
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+124)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = P
	goto i
j:
	m.StepsLeft = b - 1
	R = Fn2854(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto n
	}
	p = R
	goto k
m:
	m.StepsLeft = b
	return q
}
func Fn2863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, s, t, u, v, b, w, x, y, z, A, B, C, e, g, h int32
	var i, j, n, k, D, E, F, G, H, I, J, o, K, L, N, f int32
	var l, O, p, P, Q, q, R, S, T, U, V, W, X, c, Y, Z int32
	var aa int32
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
	g = l1
	h = l2
	i = l3
	j = l4
	n = l5
	k = l7
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = 0
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	f = e
	l = n
f:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	q = f
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 28
	v = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = w
	g = C
	h = x
	i = y
	j = z
	n = A
	k = B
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
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 28
	m.StepsLeft = d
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
	L = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = N
	l = L
	goto f
g:
	m.StepsLeft = d - 1
	P = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l, g, h, i, j, k)
	a = m.M
	d = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	q = P
	goto h
i:
	m.StepsLeft = d
	return q
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, t, u, v, w, x, b, y, z, A, B, C, D, E, e, g int32
	var h, i, j, k, p, F, G, H, I, J, K, L, q, N, O, P int32
	var f, l, Q, r, n, R, S, s, T, U, V, W, X, Y, Z, c int32
	var aa, ab, ac int32
	o = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	g = l1
	h = l2
	i = l3
	j = l4
	k = l5
	p = o
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	q = o
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	f = e
	l = p
f:
	Q = m.G1
	r = 0
	if base.B2i32(Q == r)|base.B2i32(q == r) != 0 {
		goto g
	}
	s = f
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
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 28
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = y
	g = z
	h = A
	i = B
	j = C
	k = D
	p = E
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = n
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 28
	m.StepsLeft = d
	return 0
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	q = L
	goto d
e:
	O = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = P
	l = O
	goto f
g:
	n = 0
	m.StepsLeft = d - 1
	R = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l, g, h, i, j, n, n, k)
	a = m.M
	d = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	s = R
	goto h
i:
	m.StepsLeft = d
	return s
}
func Fn2956(m *base.Module, l0 int32) {
	a := m.M
	var am, b, an, ao, ap, d, A, o, B, C, D, p, E, h, F, j int32
	var G, q, H, I, r, k, J, K, L, N, O, P, aq, Q, e, c int32
	var s, R, S, T, U, f, t, V, W, X, u, Y, i, Z, l, aa int32
	var v, ab, ac, w, n, ad, ae, af, ag, ah, ai, ar, aj, g, as, x int32
	var y, ak, z, al int32
	var at, au int64
	am = m.G0
	b = am - 16
	m.G0 = b
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = an + (ao + ap)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) <= uint32(d) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	} else {
		o = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		if 0 <= o {
			*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(o) & 255
			e = 1
		} else {
			B = 255
			C = o & B
			D = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
			p = D & B
			if 0 <= D {
				*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(C<<7&16256 | p)
				e = 2
			} else {
				E = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
				h = (E&127 | C<<14) & 2080895
				if 0 <= E {
					*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(h | p<<7&16256)
					e = 3
				} else {
					F = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
					j = (p<<14 | F&127) & 2080895
					if 0 <= F {
						*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(j | h<<7)
						e = 4
					} else {
						G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
						q = G | h<<14
						H = base.I32_extend8_s(G)
						if 0 <= H {
							*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(q|j<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
							e = 5
						} else {
							I = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
							r = I&255 | j<<14
							k = j | h<<7
							if 0 <= I {
								*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
								e = 6
							} else {
								J = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
								K = J&255 | q<<14
								if 0 <= J {
									L = 7
									*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(K&-266354561|r<<(uint(L)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k)>>11))<<32
									e = L
								} else {
									N = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
									O = N&255 | r<<14
									P = K & 2080895
									if 0 <= N {
										*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(O&-266354561|P<<7) | base.I64_extend_i32_u(int32(uint32(k)>>4))<<32
										e = 8
									} else {
										aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
										Q = 15
										*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(O<<8&532709120|(aq|P<<(uint(Q)%32))) | base.I64_extend_i32_u(int32(uint32(H)>>3)&Q|k<<4)<<32
										e = 9
									}
								}
							}
						}
					}
				}
			}
		}
		at = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		au = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at + au
		c = e + d
		s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		R = base.I32_extend8_s(s)
		if R < 0 {
			S = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
			T = S & 255
			if 0 <= S {
				x = s<<7&16256 | T
				y = 2
			} else {
				U = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
				if 0 <= U {
					x = T<<7&16256 | s<<14&2080768 | U
					y = 3
				} else {
					f = b + 8
					t = int32(*(*int8)(unsafe.Add(a, uint32(c))))
					if 0 <= t {
						*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(t) & 255
						g = 1
					} else {
						V = 255
						W = t & V
						X = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
						u = X & V
						if 0 <= X {
							*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(W<<7&16256 | u)
							g = 2
						} else {
							Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
							i = (Y&127 | W<<14) & 2080895
							if 0 <= Y {
								*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(i | u<<7&16256)
								g = 3
							} else {
								Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
								l = (u<<14 | Z&127) & 2080895
								if 0 <= Z {
									*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l | i<<7)
									g = 4
								} else {
									aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
									v = aa | i<<14
									ab = base.I32_extend8_s(aa)
									if 0 <= ab {
										*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(v|l<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
										g = 5
									} else {
										ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
										w = ac&255 | l<<14
										n = l | i<<7
										if 0 <= ac {
											*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
											g = 6
										} else {
											ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
											ae = ad&255 | v<<14
											if 0 <= ad {
												af = 7
												*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ae&-266354561|w<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
												g = af
											} else {
												ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
												ah = ag&255 | w<<14
												ai = ae & 2080895
												if 0 <= ag {
													*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
													g = 8
												} else {
													ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
													aj = 15
													*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(ah<<8&532709120|(ar|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|n<<4)<<32
													g = 9
												}
											}
										}
									}
								}
							}
						}
					}
					as = *(*int32)(unsafe.Add(a, uint32(b)+8))
					x = as & 2147483647
					y = g
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
			z = int32(uint32(x) >> 1)
		} else {
			ak = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak
			z = int32(uint32(R&254) >> (uint(ak) % 32))
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
		if uint32(z+c) <= uint32(A) {
			al = c
		} else {
			al = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	}
	m.G0 = b + 16
	return
}
func Fn3042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, j, k, b, l, d, n, e, o, p, f, g, q, r, s, h int32
	var t, u, v, i int32
	if l3 < 3 {
		goto a
	}
	if l5 < 10 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	c = 725
e:
	j = 95
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(j)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>18))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(k)
	b = 63
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c&b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(l)
	d = 12
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(d)%32))&b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(n)
	e = 6
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(e)%32))&b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>2))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f&b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(s)
	h = p << 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g<<16|h)>>(uint(d)%32))&b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f|h)>>(uint(e)%32))&b)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(u)
	return l4
b:
	if l5 < 10 {
		goto f
	}
	i = 28
g:
	*(*int32)(unsafe.Add(a, _consts[37])) = i
	return 0
c:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(v)
	goto b
d:
	if l1&-16777215 != 1 {
		goto c
	}
	c = l1
	goto e
a:
	if l5 <= 0 {
		goto b
	}
	goto c
f:
	i = 68
	goto g
}
func Fn3059(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, q, r, s, t, u, v, c, w, x, y, z, A, B, C int32
	var d, D, e, E, F, i, j, k, f, G, l, H, I, n, J, K int32
	var L, N, O, g, P, Q, R, S, T, o, U, V, W, X, Y int32
	h = 0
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
	d = h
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
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i&2048 != 0 {
		goto a
	}
	j = base.B2i32(i&16415 != 16389)
j:
	if j != 0 {
		goto k
	}
	k = 1
l:
	f = 0
	G = m.G1
	if base.B2i32(G == f)|base.B2i32(d == f) != 0 {
		goto m
	}
	l = f
n:
	if l != 0 {
		goto o
	}
p:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	K = m.G1
	if K == 0 {
		goto s
	}
a:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
u:
	O = m.G1
	if O == 0 {
		goto v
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
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	o = 4
	*(*int32)(unsafe.Add(a, uint32(R))) = T + o
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + o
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
	e = h
	goto h
i:
	j = e
	goto j
k:
	k = E
	goto l
m:
	l = k
	goto n
o:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		g = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	n = 1
	J = m.G1
	if J == n {
		g = n
		goto b
	}
	goto r
s:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		g = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3178(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ax, ay, az, aA, aB, T, aC, aD, h, U, aE, aF, aG, aH, aI int32
	var aJ, aK, B, aL, aM, V, C, W, aN, aO, q, aP, aQ, D, X, aR int32
	var Y, aS, aT, r, aU, Z, s, aV, aa, t, aW, aX, aY, aZ, a0, d int32
	var a1, a2, a3, a4, a5, a6, u, E, F, G, H, ab, a7, a8, a9, ba int32
	var bb, bc, bd, ac, be, bf, I, bg, ad, bh, bi, ae, bj, bk, bl, bm int32
	var bn, bo, bp, e, bq, br, bs, af, bt, J, bu, v, ag, bv, K, bw int32
	var bx, by, bz, bA, L, bB, bC, bD, i, ah, ai, bE, bF, bG, bH, bI int32
	var bJ, bK, f, bL, bM, aj, bN, w, g, bO, N, bP, ak, j, bQ, al int32
	var O, bR, bS, P, bT, c, x, bU, Q, k, bV, am, bW, an, bX, bY int32
	var bZ, b0, ao, y, z, b1, b2, b3, ap, aq, ar, b4, l, A, b5, b6 int32
	var b7, n, o, p, b8, b9, ca, cb, cc, cd, R, ce, cf, cg, as, ch int32
	var ci, at, au, av, cj, ck, cl, cm, cn, co, aw, cp, cq, cr int32
	S = 0
	ax = m.G1
	if ax == 2 {
		goto f
	}
	h = l0
	U = S
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	B = S
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	q = U
k:
	aP = m.G1
	if aP == 0 {
		goto l
	}
	s = q
m:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(B == aa) != 0 {
		goto n
	}
	J = h
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	v = J
	ag = s
q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(B == 1) != 0 {
		goto r
	}
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h = aC
	U = aD
	goto g
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = av
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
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
	B = aK
	goto i
j:
	aM = m.G0
	V = 16
	C = aM - V
	m.G0 = C
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = W
	aN = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	aO = Fn8588(m, aN)
	a = m.M
	b = m.StepsLeft
	m.G0 = C + V
	q = base.B2i32(aO != 0)
	goto k
l:
	if q != 0 {
		v = h
		ag = q
		goto q
	}
	aQ = m.G0
	D = aQ - 16
	m.G0 = D
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = X
	aR = *(*int32)(unsafe.Add(a, uint32(X+8)))
	m.StepsLeft = b - 1
	Y = Fn8605(m, aR)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto u
	}
	r = 0
v:
	m.G0 = D + 16
	if r&1 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aU = Fn7945(m, r)
	a = m.M
	b = m.StepsLeft
	Z = aU
x:
	s = Z
	goto m
u:
	aS = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	r = aT
	goto v
w:
	Z = r<<8 | 14
	goto x
n:
	t = 0
	aW = m.G1
	if aW == 2 {
		goto y
	}
	u = h
	E = s
	F = t
	G = t
	H = 1637
	ab = t
z:
	a7 = m.G1
	if a7 == 2 {
		goto A
	}
	ac = t
B:
	be = m.G1
	if be == 0 {
		goto C
	}
	I = ab
D:
	bg = m.G1
	ad = 0
	if base.B2i32(bg == ad)|base.B2i32(ac == ad) != 0 {
		goto E
	}
	ae = u
F:
	bj = m.G1
	if bj == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bt = m.G1
	if bt == 1 {
		at = h
		au = s
		av = 0
		goto c
	}
	J = af
	goto o
y:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 24
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = a1
	E = a2
	F = a3
	G = a4
	H = a5
	ab = a6
	goto z
H:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	af = 0
	goto d
A:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ac = bd
	goto B
C:
	m.StepsLeft = b - 1
	bf = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	I = bf
	goto D
E:
	m.StepsLeft = b - 1
	bh = Fn3843(m, u, E, F, G, H, I)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto H
	}
	ae = bh
	goto F
G:
	af = ae
	goto d
p:
	m.StepsLeft = b
	return J
r:
	K = 0
	bw = m.G1
	if bw == 2 {
		goto I
	}
	i = v
	ah = K
	ai = K
J:
	bE = m.G1
	if bE == 2 {
		goto K
	}
	f = K
L:
	bL = m.G1
	if bL == 0 {
		goto M
	}
	w = ah
	g = ai
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	j = w
P:
	bQ = m.G1
	al = 0
	if base.B2i32(bQ == al)|base.B2i32(f == al) != 0 {
		goto Q
	}
	P = i
R:
	bT = m.G1
	if bT == 0 {
		aq = P
		ar = j
		goto S
	}
	c = P
	x = j
T:
	bU = m.G1
	if bU == 0 {
		goto U
	}
	k = x
V:
	bV = m.G1
	if k != 0 {
		goto W
	}
	am = 1
X:
	if am != 0 {
		goto Y
	}
Z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto aa
	}
ab:
	b0 = m.G1
	if b0 == 0 {
		goto ac
	}
	y = c
	z = k
ad:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 3) != 0 {
		goto ae
	}
	ap = y
af:
	aq = ap
	ar = z
S:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	l = aq
	A = ar
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
ai:
	b7 = m.G1
	if b7 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = 1
	ch = m.G1
	if ch == as {
		at = v
		au = ag
		av = as
		goto c
	}
	goto s
I:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	bC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = bB
	ah = bD
	ai = bC
	goto J
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = p
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = n
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = g
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	goto e
K:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto L
M:
	bM = m.G0
	aj = bM - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	bN = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	w = bN
	g = aj
	goto N
O:
	if w != 0 {
		c = i
		x = w
		goto T
	}
	m.StepsLeft = b - 1
	N = Fn4151(m)
	a = m.M
	b = m.StepsLeft
	if N&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	bP = Fn7945(m, N)
	a = m.M
	b = m.StepsLeft
	ak = bP
al:
	j = ak
	goto P
ak:
	ak = N<<8 | 14
	goto al
Q:
	O = 0
	m.StepsLeft = b - 1
	bR = Fn3844(m, i, j, O, O, 1637)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		n = i
		o = j
		p = O
		goto a
	}
	P = bR
	goto R
U:
	if c == 0 {
		l = c
		A = x
		goto b
	}
	if c&3 != 0 {
		l = c
		A = x
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&2048 != 0 {
		l = c
		A = Q
		goto b
	}
	k = base.B2i32(Q&16415 != 16389)
	goto V
W:
	am = bV
	goto X
Y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
an:
	goto Z
am:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bX = m.G1
	if bX == an {
		n = c
		o = k
		p = an
		goto a
	}
	goto an
aa:
	m.StepsLeft = b - 1
	Fn3058(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		n = c
		o = k
		p = 2
		goto a
	}
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = g + 4
	y = ao
	z = ao
	goto ad
ae:
	m.StepsLeft = b - 1
	b2 = Fn4150(m, 1746, y, 1747, z)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = y
		o = z
		p = 3
		goto a
	}
	ap = b2
	goto af
ag:
	m.G0 = g + 16
	goto e
ah:
	m.StepsLeft = b - 1
	Fn4103(m, l)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		n = l
		o = A
		p = 4
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return v
}
func Fn3180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, v, w, x, y, z, p, A, B, c, d, C, D, E, F, G int32
	var H, I, f, J, q, K, g, L, r, N, O, i, P, e, h, Q int32
	var R, s, S, j, T, U, V, t, W, k, l, n, X, Y, Z, aa int32
	var ab, ac, u, ad, ae, af int32
	o = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	f = o
e:
	J = m.G1
	if J != 0 {
		goto f
	}
	q = base.B2i32(d&1 == 0)
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	g = d
i:
	L = m.G1
	r = 0
	if base.B2i32(L == r)|base.B2i32(f == r) != 0 {
		goto j
	}
	i = c
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	e = i
	h = g
m:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	j = h
o:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(f == 2) != 0 {
		goto p
	}
	t = e
q:
	W = m.G1
	if W == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = A
	d = B
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 8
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
	q = o
	goto g
h:
	if q != 0 {
		e = c
		h = d
		goto m
	}
	g = d >> 1
	goto i
j:
	m.StepsLeft = b - 1
	N = Fn3124(m, c, g)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		k = c
		l = g
		n = 0
		goto a
	}
	i = N
	goto k
l:
	m.StepsLeft = b
	return i
n:
	m.StepsLeft = b - 1
	R = Fn5901(m, h)
	a = m.M
	b = m.StepsLeft
	s = 1
	S = m.G1
	if S == s {
		k = e
		l = h
		n = s
		goto a
	}
	j = R
	goto o
p:
	m.StepsLeft = b - 1
	U = Fn3124(m, e, j)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		k = e
		l = j
		n = 2
		goto a
	}
	t = U
	goto q
r:
	m.StepsLeft = b
	return t
}
func Fn3270(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, c, i, x, y, z, A, B int32
	var C, D, j, E, k, F, e, G, l, f, H, I, d, J, n, K int32
	var o, L, N, O, P, Q, R, p, S, T, U int32
	g = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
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
	e = i
f:
	G = m.G1
	l = 0
	if base.B2i32(G == l)|base.B2i32(j == l) != 0 {
		goto g
	}
	d = e
h:
	J = m.G1
	if J == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = v
	i = w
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
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 8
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
	if !(uint32(c) <= 1073741823) {
		F = *(*int32)(unsafe.Add(a, _consts[39]))
		e = F
		goto f
	}
	k = 1
	m.StepsLeft = b
	return c<<(uint(k)%32) | k
g:
	f = 1
	m.StepsLeft = b - 1
	H = Fn3252(m, e, f, f)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == f {
		goto j
	}
	d = H
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n&16384 != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	o = 1
l:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = o
	m.StepsLeft = b
	return d
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = n&-16744449 | 32768
	o = c
	goto l
}
func Fn3279(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var k, d, h, e, l, n, o, p, q, f, r, y, i, j, c, s int32
	var z, g, t, u, A, v, B, w, C, x int32
	k = 0
	if l1 == k {
		goto a
	}
	d = l0
	h = l1 + 3
	e = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0 - l
	o = e + 1
	if uint32(l1) <= uint32(o) {
		goto a
	}
	p = l1 - e
	if (p-1)&3 != 0 {
		goto d
	}
	j = o
e:
	if uint32(p-2) < 3 {
		goto a
	}
	c = l0 + j<<2
	s = l1 - j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	g = -1
	*(*int32)(unsafe.Add(b, uint32(c))) = z ^ g
	t = 4
	u = c + t
	A = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(u))) = A ^ g
	v = c + 8
	B = *(*int32)(unsafe.Add(b, uint32(v)))
	*(*int32)(unsafe.Add(b, uint32(v))) = B ^ g
	w = c + 12
	C = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(w))) = C ^ g
	x = s - t
	if x != 0 {
		c = c + 16
		s = x
		goto f
	}
a:
	m.StepsLeft = a
	return
c:
	n = e + 1
	if l1 != n {
		d = d + 4
		h = h + 3
		e = n
		goto b
	}
	goto a
d:
	q = 0
	f = d + 4
	r = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = y ^ -1
	i = r - 1
	if q-h&3 != i {
		f = f + 4
		r = i
		goto g
	}
	j = e - i + 1
	goto e
}
func Fn3295(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, h, v, c, w, x, y, z, A, B, C, e int32
	var D, i, E, F, G, H, f, I, j, J, K, k, l, L, N, O int32
	var P, Q, R, n, S, T, U int32
	var V, g, W, d, o, p int64
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	g = 0
c:
	w = m.G1
	if w == 2 {
		goto d
	}
	e = 0
e:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(e == i) != 0 {
		goto f
	}
	d = g
g:
	F = m.G1
	if F == 0 {
		goto h
	}
	f = c
i:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(e == 1) != 0 {
		goto j
	}
k:
	K = m.G1
	if K == 0 {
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
	V = *(*int64)(unsafe.Add(a, uint32(h)+4))
	c = v
	g = V
	goto c
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = p
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	e = C
	goto e
f:
	m.StepsLeft = b - 1
	W = Fn3296(m, c, 16858976)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		k = c
		p = g
		l = 0
		goto a
	}
	d = W
	goto g
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if G&32 != 0 {
		goto m
	}
	if 9223372036854775808 < uint64(d) {
		goto n
	}
	o = 0 - d
o:
	m.StepsLeft = b
	return o
n:
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	f = H
	goto i
m:
	o = d
	goto o
j:
	m.StepsLeft = b - 1
	Fn3993(m, f, 16858953, 0)
	a = m.M
	b = m.StepsLeft
	j = 1
	J = m.G1
	if J == j {
		k = f
		p = d
		l = j
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3297(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, h, v, d, w, x, y, z, A, B, C, e int32
	var D, i, E, F, G, H, f, I, j, J, K, k, l, L, N, O int32
	var P, Q, R, n, S, T, U int32
	var V, g, W, c, o, p int64
	q = m.G1
	if q == 2 {
		goto c
	}
	d = l0
	g = 0
d:
	w = m.G1
	if w == 2 {
		goto e
	}
	e = 0
f:
	D = m.G1
	i = 0
	if base.B2i32(D == i)|base.B2i32(e == i) != 0 {
		goto g
	}
	c = g
h:
	F = m.G1
	if F == 0 {
		goto i
	}
	f = d
j:
	I = m.G1
	if base.B2i32(I == 0)|base.B2i32(e == 1) != 0 {
		goto k
	}
l:
	K = m.G1
	if K == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 12
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int64)(unsafe.Add(a, uint32(h)+4))
	d = v
	g = V
	goto d
a:
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 4
	R = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(n))) = k
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = p
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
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
	W = Fn3296(m, d, 16858985)
	a = m.M
	b = m.StepsLeft
	E = m.G1
	if E == 1 {
		k = d
		p = g
		l = 0
		goto a
	}
	c = W
	goto h
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if G&32 != 0 {
		goto n
	}
	if 9223372036854775808 < uint64(c) {
		goto b
	}
	o = 0 - c
o:
	m.StepsLeft = b
	return o
b:
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	f = H
	goto j
n:
	if 0 <= c {
		o = c
		goto o
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn3993(m, f, 16978608, 0)
	a = m.M
	b = m.StepsLeft
	j = 1
	J = m.G1
	if J == j {
		k = f
		p = c
		l = j
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3300(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, C, Z, j, aa, ab, ac, ad, ae, af, ag, p int32
	var ah, D, ai, aj, ak, E, F, al, f, am, an, ao, ap, aq, g, ar int32
	var as, at, au, av, h, d, G, H, q, aw, ax, ay, az, aA, aB, aC int32
	var k, aD, aE, I, aF, aG, r, c, aH, l, aI, J, aJ, aK, n, aL int32
	var aM, o, aN, aO, K, aP, s, aQ, aR, aS, t, u, v, aT, L, aU int32
	var aV, aW, w, x, y, z, A, aX, aY, aZ, a0, a1, a2, i, a3, a4 int32
	var a5, N, a6, a7, a8, O, a9, ba, bb, bc, bd, be, P, bf, bg, bh int32
	var bi, B, bj, e, Q, R, S, T float64
	_ = aU
	U = m.G1
	if U == 2 {
		goto e
	}
	j = l0
	B = float64(0)
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	p = 0
h:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(p == D) != 0 {
		goto i
	}
	e = B
j:
	aj = m.G1
	ak = m.G1
	if ak != 0 {
		goto k
	}
	E = base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000)))
l:
	if E != 0 {
		goto m
	}
	F = 1
n:
	if F != 0 {
		goto o
	}
	S = e
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 12
	Y = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	bi = *(*float64)(unsafe.Add(a, uint32(C)+4))
	j = Z
	B = bi
	goto f
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = O
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	*(*float64)(unsafe.Add(a, uint32(P)+4)) = T
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	m.StepsLeft = b
	return float64(0)
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	p = ag
	goto h
i:
	m.StepsLeft = b - 1
	bj = Fn3301(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		T = B
		O = 0
		goto b
	}
	e = bj
	goto j
k:
	E = j
	goto l
m:
	F = aj
	goto n
o:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	a7 = m.G1
	if a7 != 0 {
		goto t
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto u
	}
	Q = math.Float64frombits(uint64(0x7ff0000000000000))
v:
	R = Q
w:
	S = R
	goto p
r:
	f = 0
	am = m.G1
	if am == 2 {
		goto x
	}
	h = 16883574
	d = f
	G = f
	H = f
	q = f
y:
	aw = m.G1
	if aw == 2 {
		goto z
	}
	k = f
A:
	aD = m.G1
	if aD == 0 {
		goto B
	}
	r = G
	c = H
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	l = r
E:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(k == J) != 0 {
		goto F
	}
	n = l
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	o = q
I:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 1) != 0 {
		goto J
	}
	s = d
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
	t = h
	u = s
	v = n
M:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(k == 2) != 0 {
		goto N
	}
c:
	aW = m.G1
	if aW == 0 {
		goto O
	}
d:
	N = 1
	a6 = m.G1
	if a6 == N {
		T = e
		O = N
		goto b
	}
	goto s
x:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ar
	d = av
	G = as
	H = at
	q = au
	goto y
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = A
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
z:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = aC
	goto A
B:
	aE = m.G0
	I = aE - 16
	m.G0 = I
	m.StepsLeft = b - 1
	aF = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = base.B2i32(aG&-3 == 0)
	c = I
	goto C
D:
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	l = c + 8
	goto E
F:
	m.StepsLeft = b - 1
	aJ = Fn8830(m, l)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		w = h
		x = d
		y = l
		z = q
		A = 0
		goto a
	}
	n = aJ
	goto G
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = aM
	goto I
J:
	m.StepsLeft = b - 1
	aO = Fn4000(m, 0, n, o, h, d)
	a = m.M
	b = m.StepsLeft
	K = 1
	aP = m.G1
	if aP == K {
		w = h
		x = d
		y = n
		z = o
		A = K
		goto a
	}
	s = aO
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	aS = *(*int32)(unsafe.Add(a, _consts[42]))
	t = aR
	u = aS
	v = c + 12
	goto M
N:
	L = 1
	m.StepsLeft = b - 1
	aU = Fn8712(m, t, u, L, v)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == L {
		w = t
		x = u
		y = v
		z = o
		A = 2
		goto a
	}
	goto c
O:
	m.G0 = c + 16
	goto d
t:
	R = e
	goto w
u:
	Q = math.Float64frombits(uint64(0xfff0000000000000))
	goto v
q:
	m.StepsLeft = b
	return S
}
func Fn3397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, e, o, p, c, d, q, r, s, t, u, v int32
	var w, f, x, y, g, z, A, B, C, D, E, F, h, G, H, I int32
	i = m.G1
	if i == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	q = m.G1
	if q == 2 {
		goto d
	}
	f = 0
e:
	x = m.G1
	if x == 0 {
		goto f
	}
g:
	y = m.G1
	g = 0
	if base.B2i32(y == g)|base.B2i32(f == g) != 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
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
	goto c
i:
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E + 4
	F = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 8
	m.StepsLeft = b
	return
d:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w
	goto e
f:
	switch c {
	case 0, 10:
		goto a
	default:
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn3398(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.G1
	if z == 1 {
		goto i
	}
	goto a
	goto a
}
func Fn3532(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, u, v, w, x, n, y, z, c, o, A, B, C, D, E int32
	var F, G, f, H, I, d, J, p, K, L, g, N, O, e, P, Q int32
	var q, R, h, S, T, U, r, V, i, j, k, W, X, Y, Z, aa int32
	var ab, s, ac, ad, ae int32
	l = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	o = l
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	f = l
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	d = o
g:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(f == p) != 0 {
		goto h
	}
	g = d
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	e = c
k:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	h = e
m:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(f == 2) != 0 {
		goto n
	}
	r = h
o:
	V = m.G1
	if V == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = y
	o = z
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = k
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 8
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	f = G
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = I
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn3504(m, d, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		i = c
		j = d
		k = 0
		goto a
	}
	g = K
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e = O
	goto k
l:
	m.StepsLeft = b - 1
	Q = Fn3504(m, e, e)
	a = m.M
	b = m.StepsLeft
	q = 1
	R = m.G1
	if R == q {
		i = e
		j = g
		k = q
		goto a
	}
	h = Q
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn3497(m, g, h)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		i = h
		j = g
		k = 2
		goto a
	}
	r = T
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn3563(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, t, u, v, w, j, x, y, d, k, z, A, B, C, D int32
	var E, F, l, G, H, n, c, I, J, e, o, K, f, p, g, L int32
	var q, N, O, h, P, Q, R, S, T, U, V, r, W, X, Y int32
	i = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
	k = i
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = i
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	c = k
g:
	I = m.G1
	if I == 0 {
		goto h
	}
	g = d
i:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(l == q) != 0 {
		goto j
	}
k:
	O = m.G1
	if O == 0 {
		goto l
	}
	h = g
a:
	P = m.G1
	if P == 0 {
		goto m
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
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = x
	k = y
	goto c
n:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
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
	l = F
	goto e
f:
	H = m.G0
	n = H - 16
	m.G0 = n
	c = n
	goto g
h:
	if d == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+68)))
	e = J & 16777215
	o = base.B2i32(255 < uint32(e))
	if o == 0 {
		goto p
	}
	p = o
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = p
	goto i
o:
	h = 2
	goto a
p:
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	f = Fn3087(m, K, e)
	a = m.M
	b = m.StepsLeft
	if f != 2 {
		h = f
		goto a
	}
	p = f
	goto q
j:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto n
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
}
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, d, y, z, A, B, c, e, k, f, C int32
	var D, E, F, G, H, I, g, J, q, K, L, h, N, O, r, P int32
	var l, Q, R, S, s, T, n, o, p, U, V, W, X, Y, Z, i int32
	var aa, ab, ac int32
	j = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	c = l0
	e = l1
	k = j
	f = j
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	g = j
e:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(g == q) != 0 {
		goto f
	}
	h = k
g:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(g == 1) != 0 {
		goto h
	}
	l = f
i:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(g == 2) != 0 {
		goto j
	}
	s = c
k:
	T = m.G1
	if T == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 16
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = y
	e = B
	k = z
	f = A
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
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
	g = I
	goto e
f:
	m.StepsLeft = b - 1
	K = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		n = k
		o = f
		p = 0
		goto a
	}
	h = K
	goto g
h:
	m.StepsLeft = b - 1
	O = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	r = 1
	P = m.G1
	if P == r {
		n = h
		o = f
		p = r
		goto a
	}
	l = O
	goto i
j:
	m.StepsLeft = b - 1
	R = Fn3601(m, c, e, h, l)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		n = h
		o = l
		p = 2
		goto a
	}
	s = R
	goto k
l:
	m.StepsLeft = b
	return s
}
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, u, v, w, x, c, y, z, A, B, C, h, d, e, l int32
	var n, D, E, F, G, H, I, J, o, K, L, k, f, N, p, O int32
	var P, i, Q, q, r, s, R, S, T, U, V, W, g, X, Y, Z int32
	j = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	h = l0
	d = l1
	e = l2
	l = j
	n = j
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = j
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	k = l
	f = n
f:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	i = d
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 20
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = y
	d = z
	e = A
	l = C
	n = B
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
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 20
	m.StepsLeft = b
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
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	k = L
	f = d - h
	goto f
g:
	m.StepsLeft = b - 1
	O = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, d, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	i = O
	goto h
i:
	if base.B2i32(i <= f)&base.B2i32(0 < i) != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if q < f {
		goto l
	}
	r = f
m:
	s = r
n:
	m.StepsLeft = b
	return s
k:
	s = i
	goto n
l:
	r = q
	goto m
}
func Fn3636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, U, V, F, W, X, r, e, Y, Z, aa, ab, ac, ad int32
	var ae, j, af, G, f, ag, ah, ai, aj, ak, g, al, am, an, ao, ap int32
	var h, d, H, I, s, aq, ar, as, at, au, av, aw, k, ax, ay, J int32
	var az, aA, t, c, aB, l, aC, K, aD, aE, n, aF, aG, o, aH, aI int32
	var L, aJ, u, aK, aL, aM, v, w, x, aN, N, aO, aP, aQ, y, z int32
	var A, B, C, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, p int32
	var a2, a3, q, a4, O, a5, a6, P, a7, a8, a9, D, E, ba, bb, bc int32
	var bd, be, bf, Q, bg, bh, bi int32
	_ = aO
	R = m.G1
	if R == 2 {
		goto e
	}
	r = l0
	e = l1
f:
	Y = m.G1
	if Y == 2 {
		goto g
	}
	j = 0
h:
	af = m.G1
	G = 0
	if base.B2i32(af == G)|base.B2i32(j == G) != 0 {
		goto i
	}
j:
	a1 = m.G1
	if a1 != 0 {
		goto k
	}
	p = base.B2i32(e != 2)
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	q = p
n:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	P = q
r:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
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
	F = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	X = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = W
	e = X
	goto f
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = E
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = e
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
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
	j = ae
	goto h
i:
	f = 0
	ag = m.G1
	if ag == 2 {
		goto v
	}
	h = 16851565
	d = f
	H = f
	I = f
	s = f
w:
	aq = m.G1
	if aq == 2 {
		goto x
	}
	k = f
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	t = H
	c = I
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	l = t
C:
	aC = m.G1
	K = 0
	if base.B2i32(aC == K)|base.B2i32(k == K) != 0 {
		goto D
	}
	n = l
E:
	aF = m.G1
	if aF == 0 {
		goto F
	}
	o = s
G:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	u = d
I:
	aK = m.G1
	if aK == 0 {
		goto J
	}
	v = h
	w = u
	x = n
K:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(k == 2) != 0 {
		goto L
	}
c:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
d:
	a0 = m.G1
	if a0 == 1 {
		D = r
		E = 0
		goto a
	}
	goto j
v:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = al
	d = ap
	H = am
	I = an
	s = ao
	goto w
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = C
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 20
	goto d
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	k = aw
	goto y
z:
	ay = m.G0
	J = ay - 16
	m.G0 = J
	m.StepsLeft = b - 1
	az = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	t = base.B2i32(aA&-3 == 0)
	c = J
	goto A
B:
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	l = c + 8
	goto C
D:
	m.StepsLeft = b - 1
	aD = Fn8830(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		y = h
		z = d
		A = l
		B = s
		C = 0
		goto b
	}
	n = aD
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = aG
	goto G
H:
	m.StepsLeft = b - 1
	aI = Fn4000(m, 0, n, o, h, d)
	a = m.M
	b = m.StepsLeft
	L = 1
	aJ = m.G1
	if aJ == L {
		y = h
		z = d
		A = n
		B = o
		C = L
		goto b
	}
	u = aI
	goto I
J:
	aL = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	aM = *(*int32)(unsafe.Add(a, _consts[42]))
	v = aL
	w = aM
	x = c + 12
	goto K
L:
	N = 1
	m.StepsLeft = b - 1
	aO = Fn8712(m, v, w, N, x)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == N {
		y = v
		z = w
		A = x
		B = o
		C = 2
		goto b
	}
	goto c
M:
	m.G0 = c + 16
	goto d
k:
	p = r
	goto l
m:
	if p != 0 {
		P = p
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	q = a3
	goto n
o:
	m.StepsLeft = b - 1
	Fn3993(m, q, 16850203, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	a5 = m.G1
	if a5 == O {
		D = q
		E = O
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn3620(m, 18717668, e, 16851590)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		D = P
		E = 2
		goto a
	}
	goto t
u:
	m.StepsLeft = b
	return e
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aF, aG, aH, aI, aJ, g, aK, aL, aM, aN, aO, z, A, B, C int32
	var D, aP, aQ, aR, aS, aT, aU, aV, E, aW, Z, d, aX, aY, aZ, a0 int32
	var a1, h, a2, a3, a4, a5, a6, aa, ab, ac, F, o, a7, a8, a9, ba int32
	var bb, bc, bd, p, be, bf, ad, bg, bh, i, q, r, bi, ae, bj, af int32
	var bk, bl, G, bm, s, bn, ag, t, bo, bp, ah, bq, j, br, ai, aj int32
	var H, I, bs, bt, bu, ak, bv, al, bw, J, K, L, N, bx, by, bz int32
	var bA, bB, bC, k, bD, bE, bF, am, bG, u, bH, bI, an, O, ao, bJ int32
	var bK, P, bL, ap, bM, bN, bO, bP, bQ, e, bR, bS, bT, bU, bV, bW int32
	var Q, v, w, R, S, aq, bX, bY, bZ, b0, b1, b2, b3, T, b4, b5 int32
	var c, ar, x, U, l, b6, as, V, b7, at, au, b8, b9, W, ca, av int32
	var X, Y, cb, cc, aw, cd, ce, ax, ay, az, aA, cf, cg, ch, ci, cj int32
	var ck, f, cl, cm, cn, aB, co, cp, aC, aD, aE, cq, cr, cs, ct, cu int32
	var cv, n, cw, cx, cy int32
	_ = cc
	y = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	z = l0
	A = l1
	B = l2
	C = y
	D = y
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	E = y
i:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(E == Z) != 0 {
		goto j
	}
	u = C
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	P = D
m:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(E == 1) != 0 {
		goto n
	}
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = aK
	A = aO
	B = aL
	C = aM
	D = aN
	goto g
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aE
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return 0
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	E = aV
	goto i
j:
	d = 0
	aX = m.G1
	if aX == 2 {
		goto q
	}
	aa = d
	ab = d
	ac = d
	F = d
	o = d
r:
	a7 = m.G1
	if a7 == 2 {
		goto s
	}
	p = d
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	i = aa
	q = ab
	r = ac
v:
	bi = m.G1
	if q != 0 {
		goto w
	}
	ae = 1
x:
	if ae != 0 {
		goto y
	}
	s = i
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	t = q
B:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	j = s
D:
	br = m.G1
	if br == 0 {
		goto E
	}
	H = t
	I = o
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	ak = F
H:
	bv = m.G1
	if bv == 0 {
		goto I
	}
J:
	al = j
K:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		aC = C
		aD = D
		aE = 0
		goto b
	}
	u = am
	goto k
q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = a2
	ab = a3
	ac = a4
	F = a6
	o = a5
	goto r
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	am = 0
	goto c
s:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	p = bd
	goto t
u:
	bf = m.G0
	ad = bf - 16
	m.G0 = ad
	bg = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	bh = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	i = bg
	q = base.B2i32(bh == 0)
	r = ad
	goto v
w:
	ae = bi
	goto x
y:
	bj = m.G1
	af = 0
	if base.B2i32(bj == af)|base.B2i32(p == af) != 0 {
		goto M
	}
	G = i
N:
	bm = m.G1
	if bm == 0 {
		al = G
		goto K
	}
	s = G
	goto z
M:
	m.StepsLeft = b - 1
	bk = Fn4463(m, i, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		J = i
		K = q
		L = o
		N = 0
		goto a
	}
	G = bk
	goto N
A:
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ag
	t = ag
	goto B
C:
	m.StepsLeft = b - 1
	bp = Fn4462(m, t, s, 7, 24)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		J = s
		K = t
		L = o
		N = ah
		goto a
	}
	j = bp
	goto D
E:
	ai = j + 20
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = j + 12
	*(*int64)(unsafe.Add(a, uint32(aj))) = 0
	H = ai
	I = aj
	goto F
G:
	m.StepsLeft = b - 1
	bt = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		J = j
		K = H
		L = I
		N = 2
		goto a
	}
	ak = bt
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	goto J
L:
	m.G0 = r + 16
	am = al
	goto c
l:
	bI = m.G0
	an = 16
	O = bI - an
	m.G0 = O
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	bJ = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	m.StepsLeft = b - 1
	bK = Fn8587(m, bJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + an
	P = base.B2i32(bK != 0)
	goto m
n:
	ap = 0
	bM = m.G1
	if bM == 2 {
		goto O
	}
	Q = B
	v = 3169
	w = 1973
	R = u
	S = P
	aq = ap
P:
	bX = m.G1
	if bX == 2 {
		goto Q
	}
	T = ap
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	x = Q
	U = S
	l = aq
T:
	b6 = m.G1
	if x != 0 {
		goto U
	}
	as = 1
V:
	V = 0
	b7 = m.G1
	if base.B2i32(b7 == V)|base.B2i32(T == V) != 0 {
		goto W
	}
	at = V
X:
	if at != 0 {
		goto Y
	}
	W = U
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	X = x
	Y = v
ab:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(T == 1) != 0 {
		goto ac
	}
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	co = m.G1
	if co == aB {
		aC = u
		aD = P
		aE = aB
		goto b
	}
	goto o
O:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = bR
	v = bS
	w = bT
	R = bU
	S = bV
	aq = bW
	goto P
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aA
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	goto d
Q:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	T = b3
	goto R
S:
	b5 = m.G0
	c = b5 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	ar = 0
	x = base.B2i32(w == ar)
	U = ar
	l = c
	goto T
U:
	as = b6
	goto V
W:
	at = as
	goto X
Y:
	au = 0
	m.StepsLeft = b - 1
	b8 = Fn6413(m, w, R, au, -1)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		ax = x
		ay = v
		az = U
		aA = au
		goto e
	}
	W = b8
	goto Z
aa:
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = av
	X = l + 8
	Y = av
	goto ab
ac:
	m.StepsLeft = b - 1
	cc = Fn8784(m, 4743, X, W, Y)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cd = m.G1
	if cd == aw {
		ax = X
		ay = Y
		az = W
		aA = aw
		goto e
	}
	goto ad
ae:
	m.G0 = l + 32
	goto d
p:
	m.StepsLeft = b
	return u
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aj, ak, al, am, an, f, ao, ap, aq, ar, as, p, q, r, H int32
	var I, at, au, av, aw, ax, ay, az, s, aA, aB, J, t, K, aC, L int32
	var aD, N, u, v, aE, O, P, aF, aG, aH, aI, aJ, aK, aL, Q, aM int32
	var aN, aO, aP, aQ, aR, aS, R, aT, aU, i, aV, S, aW, aX, w, aY int32
	var aZ, a0, a1, a2, a3, T, a4, a5, a6, a7, a8, U, a9, j, ba, V int32
	var bb, bc, bd, be, bf, d, bg, bh, bi, bj, bk, bl, x, k, y, l int32
	var z, W, bm, bn, bo, bp, bq, br, bs, A, bt, bu, c, B, n, C int32
	var g, bv, X, D, bw, Y, Z, bx, by, E, bz, aa, F, G, bA, bB int32
	var ab, bC, bD, ac, ad, ae, af, bE, bF, bG, bH, bI, bJ, e, bK, bL int32
	var bM, ag, bN, bO, ah, ai, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX int32
	_ = bB
	o = 0
	aj = m.G1
	if aj == 2 {
		goto e
	}
	p = l0
	q = l1
	r = l2
	H = o
	I = o
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	s = o
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	u = H
	v = I
j:
	aE = m.G1
	O = 0
	if base.B2i32(aE == O)|base.B2i32(s == O) != 0 {
		goto k
	}
	j = u
l:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
n:
	bO = m.G1
	if bO == 0 {
		goto o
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
	p = ao
	q = as
	r = ap
	H = aq
	I = ar
	goto f
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ai
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 20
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
	s = az
	goto h
i:
	aB = m.G0
	J = 16
	t = aB - J
	m.G0 = t
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b - 1
	L = Fn8588(m, aC)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + J
	aD = base.B2i32(L != 0)
	if L != 0 {
		goto p
	}
	N = 1975
q:
	u = aD
	v = N
	goto j
p:
	N = 1974
	goto q
k:
	P = 0
	aF = m.G1
	if aF == 2 {
		goto r
	}
	Q = P
s:
	aM = m.G1
	if aM == 2 {
		goto t
	}
	R = P
u:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	i = Q
w:
	aV = m.G1
	S = 0
	if base.B2i32(aV == S)|base.B2i32(R == S) != 0 {
		goto x
	}
	w = i
y:
	aY = m.G1
	if aY == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		ah = u
		ai = 0
		goto a
	}
	j = U
	goto l
r:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	Q = aL
	goto s
A:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	T = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + T
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + T
	U = 0
	goto b
t:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	R = aS
	goto u
v:
	aU = *(*int32)(unsafe.Add(a, _consts[18]))
	i = aU
	goto w
x:
	m.StepsLeft = b - 1
	aW = Fn4463(m, i, 8, 40)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto A
	}
	w = aW
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	U = w
	goto b
m:
	V = 0
	bb = m.G1
	if bb == 2 {
		goto B
	}
	x = r
	k = 3169
	y = q
	l = v
	z = j
	W = V
C:
	bm = m.G1
	if bm == 2 {
		goto D
	}
	A = V
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	n = x
	C = y
	g = W
G:
	bv = m.G1
	if n != 0 {
		goto H
	}
	X = 1
I:
	D = 0
	bw = m.G1
	if base.B2i32(bw == D)|base.B2i32(A == D) != 0 {
		goto J
	}
	Y = D
K:
	if Y != 0 {
		goto L
	}
	E = C
M:
	bz = m.G1
	if bz == 0 {
		goto N
	}
	F = n
	G = k
O:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(A == 1) != 0 {
		goto P
	}
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bN = m.G1
	if bN == ag {
		ah = j
		ai = ag
		goto a
	}
	goto n
B:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = bg
	k = bh
	y = bi
	l = bj
	z = bk
	W = bl
	goto C
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 24
	goto c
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
	bu = m.G0
	c = bu - 32
	m.G0 = c
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	n = base.B2i32(l == B)
	C = B
	g = c
	goto G
H:
	X = bv
	goto I
J:
	Y = X
	goto K
L:
	Z = 0
	m.StepsLeft = b - 1
	bx = Fn6413(m, l, z, Z, -1)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		ac = n
		ad = k
		ae = C
		af = Z
		goto d
	}
	E = bx
	goto M
N:
	aa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aa
	F = g + 8
	G = aa
	goto O
P:
	m.StepsLeft = b - 1
	bB = Fn8784(m, 4743, F, E, G)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bC = m.G1
	if bC == ab {
		ac = F
		ad = G
		ae = E
		af = ab
		goto d
	}
	goto Q
R:
	m.G0 = g + 32
	goto c
o:
	m.StepsLeft = b
	return j
}
func Fn3655(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aI, aJ, aK, aL, aM, B, aN, aO, aP, g, C, D, aQ, aR, aS int32
	var aT, aU, aV, aW, p, aX, ad, d, aY, aZ, a0, a1, a2, h, a3, a4 int32
	var a5, a6, a7, ae, af, ag, E, q, a8, a9, ba, bb, bc, bd, be, r int32
	var bf, bg, ah, bh, bi, i, s, t, bj, ai, bk, aj, bl, bm, F, bn int32
	var u, bo, ak, v, bp, bq, al, br, j, bs, am, an, G, H, bt, bu int32
	var bv, ao, bw, ap, bx, I, J, K, L, by, bz, bA, bB, bC, bD, k int32
	var bE, bF, bG, aq, bH, l, bI, bJ, ar, N, as, bK, bL, w, bM, x int32
	var bN, bO, bP, bQ, bR, e, bS, bT, bU, bV, bW, bX, O, y, n, P int32
	var Q, at, bY, bZ, b0, b1, b2, b3, b4, R, b5, b6, c, au, z, S int32
	var o, b7, av, T, b8, aw, ax, b9, ca, U, cb, ay, V, W, cc, cd int32
	var az, ce, aA, cf, aB, aC, aD, aE, cg, ch, ci, cj, ck, cl, f, cm int32
	var cn, co, aF, aG, cp, X, cq, cr, cs, aH, ct, Y, Z, aa, ab, cu int32
	var cv, cw, cx, cy, cz, ac, cA, cB, cC int32
	A = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	g = l0
	C = A
	D = A
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	p = A
i:
	aX = m.G1
	ad = 0
	if base.B2i32(aX == ad)|base.B2i32(p == ad) != 0 {
		goto j
	}
	l = C
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	w = D
m:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(p == 1) != 0 {
		goto n
	}
	X = g
o:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 2) != 0 {
		goto p
	}
	aH = X
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g = aN
	C = aP
	D = aO
	goto g
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ab
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aa
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	m.StepsLeft = b
	return 0
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	p = aW
	goto i
j:
	d = 0
	aY = m.G1
	if aY == 2 {
		goto s
	}
	ae = d
	af = d
	ag = d
	E = d
	q = d
t:
	a8 = m.G1
	if a8 == 2 {
		goto u
	}
	r = d
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	i = ae
	s = af
	t = ag
x:
	bj = m.G1
	if s != 0 {
		goto y
	}
	ai = 1
z:
	if ai != 0 {
		goto A
	}
	u = i
B:
	bo = m.G1
	if bo == 0 {
		goto C
	}
	v = s
D:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
	j = u
F:
	bs = m.G1
	if bs == 0 {
		goto G
	}
	G = v
	H = q
H:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(r == 2) != 0 {
		goto I
	}
	ao = E
J:
	bw = m.G1
	if bw == 0 {
		goto K
	}
L:
	ap = j
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		Y = g
		Z = C
		aa = D
		ab = 0
		goto a
	}
	l = aq
	goto k
s:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 20
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = a3
	af = a4
	ag = a5
	E = a7
	q = a6
	goto t
b:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = L
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	aq = 0
	goto c
u:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	r = be
	goto v
w:
	bg = m.G0
	ah = bg - 16
	m.G0 = ah
	bh = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	bi = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	i = bh
	s = base.B2i32(bi == 0)
	t = ah
	goto x
y:
	ai = bj
	goto z
A:
	bk = m.G1
	aj = 0
	if base.B2i32(bk == aj)|base.B2i32(r == aj) != 0 {
		goto O
	}
	F = i
P:
	bn = m.G1
	if bn == 0 {
		ap = F
		goto M
	}
	u = F
	goto B
O:
	m.StepsLeft = b - 1
	bl = Fn4463(m, i, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		I = i
		J = s
		K = q
		L = 0
		goto b
	}
	F = bl
	goto P
C:
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ak
	v = ak
	goto D
E:
	m.StepsLeft = b - 1
	bq = Fn4462(m, v, u, 7, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	br = m.G1
	if br == al {
		I = u
		J = v
		K = q
		L = al
		goto b
	}
	j = bq
	goto F
G:
	am = j + 20
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = j + 12
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	G = am
	H = an
	goto H
I:
	m.StepsLeft = b - 1
	bu = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		I = j
		J = G
		K = H
		L = 2
		goto b
	}
	ao = bu
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	goto L
N:
	m.G0 = t + 16
	aq = ap
	goto c
l:
	bJ = m.G0
	ar = 16
	N = bJ - ar
	m.G0 = N
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	bK = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bL = Fn8587(m, bK)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ar
	w = base.B2i32(bL != 0)
	goto m
n:
	x = 0
	bN = m.G1
	if bN == 2 {
		goto Q
	}
	O = g
	y = 3169
	n = 1973
	P = l
	Q = w
	at = x
R:
	bY = m.G1
	if bY == 2 {
		goto S
	}
	R = x
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	z = O
	S = Q
	o = at
V:
	b7 = m.G1
	if z != 0 {
		goto W
	}
	av = 1
X:
	T = 0
	b8 = m.G1
	if base.B2i32(b8 == T)|base.B2i32(R == T) != 0 {
		goto Y
	}
	aw = T
Z:
	if aw != 0 {
		goto aa
	}
	U = S
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	V = z
	W = y
ad:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(R == 1) != 0 {
		goto ae
	}
	aA = n
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = 1
	cp = m.G1
	if cp == aG {
		Y = g
		Z = l
		aa = w
		ab = aG
		goto a
	}
	X = aF
	goto o
Q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = bS
	y = bT
	n = bU
	P = bV
	Q = bW
	at = bX
	goto R
e:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aE
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	aF = 0
	goto d
S:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	R = b4
	goto T
U:
	b6 = m.G0
	c = b6 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	au = 0
	z = base.B2i32(n == au)
	S = au
	o = c
	goto V
W:
	av = b7
	goto X
Y:
	aw = av
	goto Z
aa:
	ax = 0
	m.StepsLeft = b - 1
	b9 = Fn6413(m, n, P, ax, -1)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aB = z
		aC = y
		aD = S
		aE = ax
		goto e
	}
	U = b9
	goto ab
ac:
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ay
	V = o + 8
	W = ay
	goto ad
ae:
	m.StepsLeft = b - 1
	cd = Fn8784(m, 4743, V, U, W)
	a = m.M
	b = m.StepsLeft
	az = 1
	ce = m.G1
	if ce == az {
		aB = V
		aC = W
		aD = U
		aE = az
		goto e
	}
	aA = cd
	goto af
ag:
	m.G0 = o + 32
	aF = aA
	goto d
p:
	m.StepsLeft = b - 1
	cr = Fn3117(m, l)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		Y = X
		Z = l
		aa = w
		ab = 2
		goto a
	}
	aH = cr
	goto q
r:
	m.StepsLeft = b
	return aH
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, h, aq, ar, as, at, n, o, p, q, au, av int32
	var aw, ax, ay, az, aA, r, aB, H, c, aC, aD, aE, aF, aG, e, aH int32
	var aI, aJ, aK, aL, s, t, I, J, K, aM, aN, aO, aP, aQ, aR, aS int32
	var u, aT, aU, L, v, w, aV, N, O, P, Q, d, x, y, z, R int32
	var aW, S, aX, A, T, i, B, C, f, D, aY, U, V, aZ, a0, j int32
	var a1, k, a2, W, a3, X, a4, Y, Z, a5, a6, a7, a8, a9, ba, g int32
	var bb, bc, bd, aa, be, E, bf, F, bg, bh, ab, bi, bj, bk, bl, bm int32
	var bn, bo, ac, bp, bq, br, bs, bt, bu, bv, ad, bw, bx, ae, af, G int32
	var by, ag, bz, bA, bB, bC, bD, bE, bF, ah, bG, bH, bI, bJ, bK, ai int32
	var bL, bM, bN, aj, ak, bO, bP, bQ, bR, bS, bT, l, bU, bV, bW int32
	al = m.G1
	if al == 2 {
		goto e
	}
	n = l0
	o = l1
	p = l2
	q = l3
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	r = 0
h:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(r == H) != 0 {
		goto i
	}
	E = n
j:
	bf = m.G1
	if bf != 0 {
		goto k
	}
	F = E & -3
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
n:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = aq
	o = ar
	p = as
	q = at
	goto f
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	r = aA
	goto h
i:
	c = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	s = p
	t = q
	I = c
	J = c
	K = c
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	u = c
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	Q = c
	d = I
	x = J
	y = c
	z = K
	R = c
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	D = d
A:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(u == U) != 0 {
		goto B
	}
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	j = D
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
	X = j
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		aj = n
		ak = 0
		goto b
	}
	E = aa
	goto j
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = aH
	t = aI
	I = aJ
	J = aL
	K = aK
	goto u
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	aa = 0
	goto c
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto w
x:
	aU = m.G0
	L = 16
	v = aU - L
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	aV = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	Q = base.B2i32(P == 858980353)
	d = N
	x = w
	y = P
	z = v
	R = O
	goto y
z:
	if Q != 0 {
		f = d
		goto a
	}
	if y == 1145307137 {
		f = d
		goto a
	}
	if R&2 == 0 {
		goto I
	}
	i = d
	B = y
J:
	if B == 858980353 {
		f = i
		goto a
	}
	if B == 1145307137 {
		f = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if C != 0 {
		j = C
		goto E
	}
	f = C
a:
	D = f
	goto A
I:
	S = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(S-4)))
	A = aX & -4
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if T&2 == 0 {
		S = A
		goto K
	}
	i = A
	B = T & 2147418113
	goto J
B:
	V = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, V)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = D
		Z = V
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = 0
	m.StepsLeft = b - 1
	a2 = Fn8776(m, x, j, s, t, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	W = 1
	a3 = m.G1
	if a3 == W {
		Y = j
		Z = W
		goto d
	}
	X = a2
	goto G
H:
	m.G0 = z + 16
	aa = X
	goto c
k:
	F = E
	goto l
m:
	if F != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	goto n
o:
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto L
	}
	ac = ab
M:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	ad = ab
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	G = ac
Q:
	by = m.G1
	ag = 0
	if base.B2i32(by == ag)|base.B2i32(ad == ag) != 0 {
		goto R
	}
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
U:
	ai = 1
	bL = m.G1
	if bL == ai {
		aj = F
		ak = ai
		goto b
	}
	goto p
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ac = bo
	goto M
V:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ah
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = G
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + ah
	goto U
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ad = bv
	goto O
P:
	bx = m.G0
	ae = bx - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	G = af
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8856(m, G, 2)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return 2
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, h, aq, ar, as, at, n, o, p, q, au, av int32
	var aw, ax, ay, az, aA, r, aB, H, c, aC, aD, aE, aF, aG, e, aH int32
	var aI, aJ, aK, aL, s, t, I, J, K, aM, aN, aO, aP, aQ, aR, aS int32
	var u, aT, aU, L, v, w, aV, N, O, P, Q, d, x, y, z, R int32
	var aW, S, aX, A, T, i, B, C, f, D, aY, U, V, aZ, a0, j int32
	var a1, k, a2, W, a3, X, a4, Y, Z, a5, a6, a7, a8, a9, ba, g int32
	var bb, bc, bd, aa, be, E, bf, F, bg, bh, ab, bi, bj, bk, bl, bm int32
	var bn, bo, ac, bp, bq, br, bs, bt, bu, bv, ad, bw, bx, ae, af, G int32
	var by, ag, bz, bA, bB, bC, bD, bE, bF, ah, bG, bH, bI, bJ, bK, ai int32
	var bL, bM, bN, aj, ak, bO, bP, bQ, bR, bS, bT, l, bU, bV, bW int32
	al = m.G1
	if al == 2 {
		goto e
	}
	n = l0
	o = l1
	p = l2
	q = l3
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	r = 0
h:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(r == H) != 0 {
		goto i
	}
	E = n
j:
	bf = m.G1
	if bf != 0 {
		goto k
	}
	F = base.B2i32(E&-3 == 0)
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
n:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = aq
	o = ar
	p = as
	q = at
	goto f
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	r = aA
	goto h
i:
	c = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	s = p
	t = q
	I = c
	J = c
	K = c
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	u = c
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	Q = c
	d = I
	x = J
	y = c
	z = K
	R = c
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	D = d
A:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(u == U) != 0 {
		goto B
	}
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	j = D
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
	X = j
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		aj = n
		ak = 0
		goto b
	}
	E = aa
	goto j
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = aH
	t = aI
	I = aJ
	J = aL
	K = aK
	goto u
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	aa = 0
	goto c
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto w
x:
	aU = m.G0
	L = 16
	v = aU - L
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	aV = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	Q = base.B2i32(P == 858980353)
	d = N
	x = w
	y = P
	z = v
	R = O
	goto y
z:
	if Q != 0 {
		f = d
		goto a
	}
	if y == 1145307137 {
		f = d
		goto a
	}
	if R&2 == 0 {
		goto I
	}
	i = d
	B = y
J:
	if B == 858980353 {
		f = i
		goto a
	}
	if B == 1145307137 {
		f = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if C != 0 {
		j = C
		goto E
	}
	f = C
a:
	D = f
	goto A
I:
	S = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(S-4)))
	A = aX & -4
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if T&2 == 0 {
		S = A
		goto K
	}
	i = A
	B = T & 2147418113
	goto J
B:
	V = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, V)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = D
		Z = V
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = 0
	m.StepsLeft = b - 1
	a2 = Fn8776(m, x, j, s, t, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	W = 1
	a3 = m.G1
	if a3 == W {
		Y = j
		Z = W
		goto d
	}
	X = a2
	goto G
H:
	m.G0 = z + 16
	aa = X
	goto c
k:
	F = E
	goto l
m:
	if F != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 6
	goto n
o:
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto L
	}
	ac = ab
M:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	ad = ab
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	G = ac
Q:
	by = m.G1
	ag = 0
	if base.B2i32(by == ag)|base.B2i32(ad == ag) != 0 {
		goto R
	}
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
U:
	ai = 1
	bL = m.G1
	if bL == ai {
		aj = F
		ak = ai
		goto b
	}
	goto p
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ac = bo
	goto M
V:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ah
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = G
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + ah
	goto U
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ad = bv
	goto O
P:
	bx = m.G0
	ae = bx - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	G = af
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8856(m, G, 2)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return 2
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, k, V, W, X, l, e, f, Y, Z, aa, ab int32
	var ac, ad, ae, n, af, ag, ah, w, o, ai, aj, ak, al, am, g, an int32
	var ao, ap, aq, d, h, x, p, ar, as, at, au, av, aw, ax, q, ay int32
	var az, i, aA, y, aB, aC, c, aD, r, aE, aF, z, aG, aH, A, aI int32
	var B, C, D, aJ, aK, aL, aM, aN, aO, j, aP, aQ, aR, s, aS, E int32
	var t, aT, aU, F, aV, aW, aX, aY, aZ, a0, a1, G, a2, a3, a4, a5 int32
	var a6, a7, a8, H, a9, ba, I, J, u, bb, K, bc, bd, be, bf, bg int32
	var bh, bi, L, bj, bk, bl, bm, bn, N, bo, bp, bq, O, P, br, bs int32
	var bt, bu, bv, bw, v, bx, by, bz int32
	Q = m.G1
	if Q == 2 {
		goto f
	}
	l = l1
	e = l2
	f = l3
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	n = 0
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	ah = m.G1
	w = 0
	if base.B2i32(ah == w)|base.B2i32(n == w) != 0 {
		goto l
	}
	E = e
m:
	t = E
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
p:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
c:
	bq = m.G1
	if bq == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = V
	e = X
	f = W
	goto g
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = P
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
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
	n = ae
	goto i
j:
	switch e {
	case 0:
		goto c
	case 1:
		goto u
	default:
	}
	goto k
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	t = ag
	goto n
l:
	o = 0
	ai = m.G1
	if ai == 2 {
		goto v
	}
	d = e
	h = f
	x = o
	p = o
w:
	ar = m.G1
	if ar == 2 {
		goto x
	}
	q = o
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	i = x
A:
	aA = m.G1
	y = 0
	if base.B2i32(aA == y)|base.B2i32(q == y) != 0 {
		goto B
	}
	c = i
C:
	aD = m.G1
	if aD != 0 {
		goto D
	}
	r = base.B2i32(d <= 0)
E:
	aE = m.G1
	if aE == 0 {
		goto F
	}
G:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
I:
	aH = m.G1
	if aH == 0 {
		goto J
	}
a:
	aI = m.G1
	if aI == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		O = e
		P = 0
		goto d
	}
	E = s
	goto m
v:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = an
	h = aq
	x = ao
	p = ap
	goto w
e:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = D
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	s = 0
	goto b
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax
	goto y
z:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	i = az
	goto A
B:
	m.StepsLeft = b - 1
	aB = Fn3063(m, i, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		B = i
		C = p
		D = 0
		goto e
	}
	c = aB
	goto C
D:
	r = p
	goto E
F:
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, h, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	aG = m.G1
	if aG == z {
		B = c
		C = r
		D = z
		goto e
	}
	goto I
J:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A&-4161537 | d<<15
	s = c
	goto b
K:
	s = c
	goto b
o:
	if t&-3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 6
	goto p
q:
	F = 0
	aV = m.G1
	if aV == 2 {
		goto L
	}
	G = F
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	H = F
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	u = G
Q:
	bb = m.G1
	K = 0
	if base.B2i32(bb == K)|base.B2i32(H == K) != 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
U:
	N = 1
	bo = m.G1
	if bo == N {
		O = t
		P = N
		goto d
	}
	goto r
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto M
V:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + L
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + L
	goto U
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	H = a8
	goto O
P:
	ba = m.G0
	I = ba - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	u = J
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8856(m, u, 2)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return 2
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, h, aq, ar, as, at, n, o, p, q, au, av int32
	var aw, ax, ay, az, aA, r, aB, H, c, aC, aD, aE, aF, aG, e, aH int32
	var aI, aJ, aK, aL, s, t, I, J, K, aM, aN, aO, aP, aQ, aR, aS int32
	var u, aT, aU, L, v, w, aV, N, O, P, Q, d, x, y, z, R int32
	var aW, S, aX, A, T, i, B, C, f, D, aY, U, V, aZ, a0, j int32
	var a1, k, a2, W, a3, X, a4, Y, Z, a5, a6, a7, a8, a9, ba, g int32
	var bb, bc, bd, aa, be, E, bf, F, bg, bh, ab, bi, bj, bk, bl, bm int32
	var bn, bo, ac, bp, bq, br, bs, bt, bu, bv, ad, bw, bx, ae, af, G int32
	var by, ag, bz, bA, bB, bC, bD, bE, bF, ah, bG, bH, bI, bJ, bK, ai int32
	var bL, bM, bN, aj, ak, bO, bP, bQ, bR, bS, bT, l, bU, bV, bW int32
	al = m.G1
	if al == 2 {
		goto e
	}
	n = l0
	o = l1
	p = l2
	q = l3
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	r = 0
h:
	aB = m.G1
	H = 0
	if base.B2i32(aB == H)|base.B2i32(r == H) != 0 {
		goto i
	}
	E = n
j:
	bf = m.G1
	if bf != 0 {
		goto k
	}
	F = base.B2i32(E&-3 == 0)
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
n:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 16
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = aq
	o = ar
	p = as
	q = at
	goto f
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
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
	r = aA
	goto h
i:
	c = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	s = p
	t = q
	I = c
	J = c
	K = c
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	u = c
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	Q = c
	d = I
	x = J
	y = c
	z = K
	R = c
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	D = d
A:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(u == U) != 0 {
		goto B
	}
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	j = D
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto F
	}
	X = j
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		aj = n
		ak = 0
		goto b
	}
	E = aa
	goto j
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = aH
	t = aI
	I = aJ
	J = aL
	K = aK
	goto u
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	aa = 0
	goto c
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aS
	goto w
x:
	aU = m.G0
	L = 16
	v = aU - L
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	aV = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = O & 2147418113
	Q = base.B2i32(P == 858980353)
	d = N
	x = w
	y = P
	z = v
	R = O
	goto y
z:
	if Q != 0 {
		f = d
		goto a
	}
	if y == 1145307137 {
		f = d
		goto a
	}
	if R&2 == 0 {
		goto I
	}
	i = d
	B = y
J:
	if B == 858980353 {
		f = i
		goto a
	}
	if B == 1145307137 {
		f = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if C != 0 {
		j = C
		goto E
	}
	f = C
a:
	D = f
	goto A
I:
	S = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(S-4)))
	A = aX & -4
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if T&2 == 0 {
		S = A
		goto K
	}
	i = A
	B = T & 2147418113
	goto J
B:
	V = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, V)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Y = D
		Z = V
		goto d
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	k = 0
	m.StepsLeft = b - 1
	a2 = Fn8776(m, x, j, s, t, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	W = 1
	a3 = m.G1
	if a3 == W {
		Y = j
		Z = W
		goto d
	}
	X = a2
	goto G
H:
	m.G0 = z + 16
	aa = X
	goto c
k:
	F = E
	goto l
m:
	if F != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	goto n
o:
	ab = 0
	bi = m.G1
	if bi == 2 {
		goto L
	}
	ac = ab
M:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	ad = ab
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	G = ac
Q:
	by = m.G1
	ag = 0
	if base.B2i32(by == ag)|base.B2i32(ad == ag) != 0 {
		goto R
	}
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
U:
	ai = 1
	bL = m.G1
	if bL == ai {
		aj = F
		ak = ai
		goto b
	}
	goto p
L:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ac = bo
	goto M
V:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ah
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = G
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + ah
	goto U
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ad = bv
	goto O
P:
	bx = m.G0
	ae = bx - 16
	m.G0 = ae
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	G = af
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8856(m, G, 2)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b
	return 2
}
func Fn3741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, k, V, W, X, l, e, f, Y, Z, aa, ab int32
	var ac, ad, ae, n, af, ag, ah, w, o, ai, aj, ak, al, am, g, an int32
	var ao, ap, aq, d, h, x, p, ar, as, at, au, av, aw, ax, q, ay int32
	var az, i, aA, y, aB, aC, c, aD, r, aE, aF, z, aG, aH, A, aI int32
	var B, C, D, aJ, aK, aL, aM, aN, aO, j, aP, aQ, aR, s, aS, E int32
	var t, aT, aU, F, aV, aW, aX, aY, aZ, a0, a1, G, a2, a3, a4, a5 int32
	var a6, a7, a8, H, a9, ba, I, J, u, bb, K, bc, bd, be, bf, bg int32
	var bh, bi, L, bj, bk, bl, bm, bn, N, bo, bp, bq, O, P, br, bs int32
	var bt, bu, bv, bw, v, bx, by, bz int32
	Q = m.G1
	if Q == 2 {
		goto f
	}
	l = l1
	e = l2
	f = l3
g:
	Y = m.G1
	if Y == 2 {
		goto h
	}
	n = 0
i:
	af = m.G1
	if af == 0 {
		goto j
	}
k:
	ah = m.G1
	w = 0
	if base.B2i32(ah == w)|base.B2i32(n == w) != 0 {
		goto l
	}
	E = e
m:
	t = E
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
p:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
c:
	bq = m.G1
	if bq == 0 {
		goto t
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
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = V
	e = X
	f = W
	goto g
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = P
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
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
	n = ae
	goto i
j:
	switch e {
	case 0:
		goto c
	case 1:
		goto u
	default:
	}
	goto k
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	t = ag
	goto n
l:
	o = 0
	ai = m.G1
	if ai == 2 {
		goto v
	}
	d = e
	h = f
	x = o
	p = o
w:
	ar = m.G1
	if ar == 2 {
		goto x
	}
	q = o
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	i = x
A:
	aA = m.G1
	y = 0
	if base.B2i32(aA == y)|base.B2i32(q == y) != 0 {
		goto B
	}
	c = i
C:
	aD = m.G1
	if aD != 0 {
		goto D
	}
	r = base.B2i32(d <= 0)
E:
	aE = m.G1
	if aE == 0 {
		goto F
	}
G:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
I:
	aH = m.G1
	if aH == 0 {
		goto J
	}
a:
	aI = m.G1
	if aI == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = m.G1
	if aS == 1 {
		O = e
		P = 0
		goto d
	}
	E = s
	goto m
v:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = an
	h = aq
	x = ao
	p = ap
	goto w
e:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = D
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	s = 0
	goto b
x:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	q = ax
	goto y
z:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	i = az
	goto A
B:
	m.StepsLeft = b - 1
	aB = Fn3063(m, i, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		B = i
		C = p
		D = 0
		goto e
	}
	c = aB
	goto C
D:
	r = p
	goto E
F:
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, h, c)
	a = m.M
	b = m.StepsLeft
	z = 1
	aG = m.G1
	if aG == z {
		B = c
		C = r
		D = z
		goto e
	}
	goto I
J:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A&-4161537 | d<<15
	s = c
	goto b
K:
	s = c
	goto b
o:
	if t&-3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 0
	goto p
q:
	F = 0
	aV = m.G1
	if aV == 2 {
		goto L
	}
	G = F
M:
	a2 = m.G1
	if a2 == 2 {
		goto N
	}
	H = F
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	u = G
Q:
	bb = m.G1
	K = 0
	if base.B2i32(bb == K)|base.B2i32(H == K) != 0 {
		goto R
	}
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
U:
	N = 1
	bo = m.G1
	if bo == N {
		O = t
		P = N
		goto d
	}
	goto r
L:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	G = a1
	goto M
V:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + L
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = u
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + L
	goto U
N:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	H = a8
	goto O
P:
	ba = m.G0
	I = ba - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	u = J
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8856(m, u, 2)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return 2
}
func Fn3777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, K, L, l, N, O, P, n, e, f, Q, R, S, T int32
	var U, V, W, o, X, Y, Z, v, p, aa, ab, ac, ad, ae, g, af int32
	var ag, ah, ai, d, h, w, q, aj, ak, al, am, an, ao, ap, r, aq int32
	var ar, i, as, x, at, au, c, av, s, aw, ax, y, ay, az, z, aA int32
	var A, B, C, aB, aC, aD, aE, aF, aG, j, aH, aI, aJ, t, aK, D int32
	var k, aL, aM, aN, E, aO, aP, F, G, aQ, aR, aS, aT, aU, aV, u int32
	var aW, aX, aY int32
	_ = aN
	H = m.G1
	if H == 2 {
		goto f
	}
	n = l1
	e = l2
	f = l3
g:
	Q = m.G1
	if Q == 2 {
		goto h
	}
	o = 0
i:
	X = m.G1
	if X == 0 {
		goto j
	}
k:
	Z = m.G1
	v = 0
	if base.B2i32(Z == v)|base.B2i32(o == v) != 0 {
		goto l
	}
	D = e
m:
	k = D
n:
	aL = m.G1
	if base.B2i32(aL == 0)&base.B2i32(k == 2) != 0 {
		goto a
	}
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
a:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = N
	e = P
	f = O
	goto g
d:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = G
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	m.StepsLeft = b
	return 0
h:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W
	goto i
j:
	switch e {
	case 0:
		goto a
	case 1:
		goto q
	default:
	}
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	k = Y
	goto n
l:
	p = 0
	aa = m.G1
	if aa == 2 {
		goto r
	}
	d = e
	h = f
	w = p
	q = p
s:
	aj = m.G1
	if aj == 2 {
		goto t
	}
	r = p
u:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	i = w
w:
	as = m.G1
	x = 0
	if base.B2i32(as == x)|base.B2i32(r == x) != 0 {
		goto x
	}
	c = i
y:
	av = m.G1
	if av != 0 {
		goto z
	}
	s = base.B2i32(d <= 0)
A:
	aw = m.G1
	if aw == 0 {
		goto B
	}
C:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(r == 1) != 0 {
		goto D
	}
E:
	az = m.G1
	if az == 0 {
		goto F
	}
b:
	aA = m.G1
	if aA == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G1
	if aK == 1 {
		F = e
		G = 0
		goto d
	}
	D = t
	goto m
r:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = af
	h = ai
	w = ag
	q = ah
	goto s
e:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = C
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 16
	t = 0
	goto c
t:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[44]))
	i = ar
	goto w
x:
	m.StepsLeft = b - 1
	at = Fn3063(m, i, d)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		A = i
		B = q
		C = 0
		goto e
	}
	c = at
	goto y
z:
	s = q
	goto A
B:
	if s != 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, d, h, c)
	a = m.M
	b = m.StepsLeft
	y = 1
	ay = m.G1
	if ay == y {
		A = c
		B = s
		C = y
		goto e
	}
	goto E
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z&-4161537 | d<<15
	t = c
	goto c
G:
	t = c
	goto c
o:
	m.StepsLeft = b - 1
	aN = Fn3077(m, n, k)
	a = m.M
	b = m.StepsLeft
	E = 1
	aO = m.G1
	if aO == E {
		F = k
		G = E
		goto d
	}
	goto a
p:
	m.StepsLeft = b
	return 2
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, e, ak, al, am, an, q, f, r, s, ao int32
	var ap, aq, ar, as, at, au, t, av, J, u, aw, ax, ay, az, aA, v int32
	var aB, aC, aD, b, K, L, aE, aF, aG, aH, aI, aJ, aK, g, aL, aM int32
	var N, h, d, aN, i, aO, w, aP, O, aQ, x, y, aR, P, aS, aT int32
	var j, aU, k, aV, aW, Q, aX, R, l, z, aY, A, S, aZ, a0, B int32
	var a1, a2, a3, C, D, E, a4, a5, a6, a7, a8, a9, F, ba, bb, bc int32
	var T, bd, G, be, bf, bg, U, V, H, n, I, bh, W, bi, bj, X int32
	var bk, Y, Z, bl, aa, ab, ac, ad, ae, bm, bn, bo, bp, bq, br, o int32
	var bs, bt, bu int32
	p = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	q = l0
	f = l1
	r = p
	s = p
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	t = p
i:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(t == J) != 0 {
		goto j
	}
	G = r
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	H = q
	n = f
	I = s
m:
	bh = m.G1
	W = 0
	if I&base.B2i32(bh == W) == W {
		goto n
	}
	Z = n
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = ak
	f = an
	r = al
	s = am
	goto g
c:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ae
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	m.StepsLeft = c
	return 0
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	t = au
	goto i
j:
	u = 0
	aw = m.G1
	if aw == 2 {
		goto q
	}
	b = f
	K = u
	L = u
r:
	aE = m.G1
	if aE == 2 {
		goto s
	}
	g = u
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	h = K
	d = L
v:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	i = h
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	y = i
z:
	aR = m.G1
	P = 0
	if base.B2i32(aR == P)|base.B2i32(g == P) != 0 {
		goto A
	}
	j = y
B:
	aU = m.G1
	if base.B2i32(aU == 0)&base.B2i32(j == 2) != 0 {
		A = b
		S = j
		goto C
	}
	k = j
D:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	R = b
F:
	l = R
	z = k
d:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	A = l
	S = z
C:
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	B = A
I:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
K:
	a3 = m.G1
	if a3 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G1
	if bd == 1 {
		aa = q
		ab = f
		ac = r
		ad = s
		ae = 0
		goto c
	}
	G = T
	goto k
q:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = aB
	K = aD
	L = aC
	goto r
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = C
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	T = 0
	goto e
s:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	g = aK
	goto t
u:
	aM = m.G0
	N = aM - 16
	m.G0 = N
	h = base.B2i32(b&255 == 14)
	d = N
	goto v
w:
	if h != 0 {
		l = b
		z = h
		goto d
	}
	i = base.B2i32(b == 0)
	goto x
y:
	if i != 0 {
		x = i
		goto b
	}
	w = b & 3
	if w != 0 {
		x = w
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP&31 == 20 {
		l = b
		z = w
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = base.B2i32(O&31 != 5)
	if O&31 != 5 {
		x = aQ
		goto b
	}
	k = b
	goto D
b:
	y = x
	goto z
A:
	m.StepsLeft = c - 1
	aS = Fn6096(m, b, 5, 16860765, 3377)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		C = b
		D = y
		E = 0
		goto a
	}
	j = aS
	goto B
E:
	m.StepsLeft = c - 1
	aW = Fn7944(m, k)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aX = m.G1
	if aX == Q {
		C = b
		D = k
		E = Q
		goto a
	}
	R = aW
	goto F
G:
	m.G0 = d + 16
	T = l
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	B = a0
	goto I
J:
	m.StepsLeft = c - 1
	Fn3993(m, B, 16860708, d)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		C = B
		D = S
		E = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+24)))
	U = *(*int32)(unsafe.Add(a, uint32(bg+108)))
	V = 2
	H = U
	n = V
	I = base.B2i32(U == V)
	goto m
n:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(t == 1) != 0 {
		goto M
	}
	Y = n
N:
	Z = Y
	goto o
M:
	m.StepsLeft = c - 1
	bj = Fn4760(m, H, G)
	a = m.M
	c = m.StepsLeft
	X = 1
	bk = m.G1
	if bk == X {
		aa = H
		ab = n
		ac = G
		ad = I
		ae = X
		goto c
	}
	Y = bj
	goto N
p:
	m.StepsLeft = c
	return Z
}
func Fn3832(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, K, L, N, O, P, r, Q, R, s, t, S, T, U, V, W int32
	var X, Y, u, Z, aa, h, v, ab, ac, b, i, ad, w, x, ae, y int32
	var j, af, ag, ah, ai, aj, k, ak, al, am, e, z, A, an, ao, ap int32
	var aq, ar, as, at, B, au, C, av, f, g, aw, D, l, ax, ay, c int32
	var az, n, E, aA, F, G, aB, aC, aD, aE, aF, aG, o, aH, aI, aJ int32
	var H, aK, I, p, aL, aM, aN, aO, aP, aQ, aR, J, aS, aT, aU int32
	q = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	s = l0
	t = q
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	u = q
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	b = s
	i = t
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
j:
	ae = m.G1
	y = 0
	if base.B2i32(ae == y)|base.B2i32(u == y) != 0 {
		goto k
	}
	I = b
l:
	p = I
a:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 8
	P = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = Q
	t = R
	goto d
n:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	m.StepsLeft = d
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	u = Y
	goto f
g:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	ab = *(*int32)(unsafe.Add(a, uint32(v+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+248)))
	b = ac
	i = h
	goto h
i:
	w = 0
	if b == w {
		p = w
		goto a
	}
	x = 1
	if 0 <= b+1073741824 {
		p = b<<(uint(x)%32) | x
		goto a
	}
	goto j
k:
	j = 0
	af = m.G1
	if af == 2 {
		goto o
	}
	e = b
	z = j
	A = j
p:
	an = m.G1
	if an == 2 {
		goto q
	}
	B = j
r:
	au = m.G1
	if au == 0 {
		goto s
	}
	f = z
	g = A
t:
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(B == D) != 0 {
		goto u
	}
	c = f
v:
	az = m.G1
	if az == 0 {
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
	I = H
	goto l
o:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = ak
	z = al
	A = am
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
	o = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
	H = 0
	goto b
q:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	B = at
	goto r
s:
	C = e >> 31
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	f = av
	g = C ^ e - C
	goto t
u:
	l = 1
	m.StepsLeft = d - 1
	ax = Fn3252(m, f, l, l)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == l {
		goto x
	}
	c = ax
	goto v
w:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&16384 != 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	F = n
	G = 1
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = G
	if e < 0 {
		goto A
	}
B:
	H = c
	goto b
y:
	E = n&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = E
	G = g
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = F & -8193
	goto B
m:
	m.G0 = i + 16
	m.StepsLeft = d
	return p
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, f, w, x, y, e, c, g, z, A, B, C int32
	var D, E, F, h, G, j, H, I, d, J, K, k, l, L, n, N int32
	var O, o, P, p, q, Q, R, S, T, U, V, i, W, X, Y int32
	r = m.G1
	if r == 2 {
		goto b
	}
	e = l0
	c = l1
	g = l2
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	h = 0
e:
	G = m.G1
	j = 0
	if base.B2i32(G == j)|base.B2i32(h == j) != 0 {
		goto f
	}
	d = e
g:
	J = m.G1
	K = m.G1
	if K != 0 {
		goto h
	}
	if d&-3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	k = d & 3
j:
	if k != 0 {
		goto k
	}
	l = 1
l:
	if l != 0 {
		goto m
	}
n:
	O = m.G1
	if O == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 12
	v = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = w
	c = x
	g = y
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
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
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
	m.StepsLeft = b - 1
	H = Fn3962(m, e, c)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		p = e
		q = 0
		goto a
	}
	d = H
	goto g
h:
	k = g
	goto j
i:
	m.StepsLeft = b
	return 0
k:
	l = J
	goto l
m:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	goto n
p:
	m.StepsLeft = b - 1
	Fn4467(m, c, d)
	a = m.M
	b = m.StepsLeft
	n = 1
	N = m.G1
	if N == n {
		p = d
		q = n
		goto a
	}
	goto q
o:
	o = c + 12
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P & -3
	m.StepsLeft = b
	return c
}
func Fn3993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, ah, ai, aj, p, ak, al, am, d, f, g, an, ao, ap, aq int32
	var ar, as, at, h, au, av, J, aw, K, q, ax, ay, az, aA, aB, i int32
	var aC, aD, aE, aF, r, s, t, u, aG, aH, aI, aJ, aK, aL, aM, v int32
	var aN, L, aO, aP, c, aQ, N, aR, aS, O, w, aT, P, aU, aV, Q int32
	var R, S, aW, aX, aY, aZ, a0, a1, j, a2, a3, a4, T, a5, k, a6 int32
	var U, a7, a8, a9, ba, bb, x, bc, bd, be, y, z, V, bf, bg, bh int32
	var bi, bj, bk, bl, A, bm, bn, e, bo, l, n, bp, W, bq, br, X int32
	var bs, o, bt, B, bu, bv, Y, bw, Z, aa, bx, by, bz, bA, bB, bC int32
	var C, bD, bE, bF, ab, ac, bG, D, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var E, bP, bQ, bR, bS, bT, bU, bV, bW, ad, bX, bY, bZ, b0, b1, b2 int32
	var b3, ae, b4, b5, b6, b7, b8, b9, ca, F, G, H, cb, cc, cd, ce int32
	var cf, cg, I, ch, ci, cj int32
	af = m.G1
	if af == 2 {
		goto f
	}
	d = l0
	f = l1
	g = l2
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	h = 0
i:
	au = m.G1
	if au == 0 {
		goto j
	}
k:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(h == K) != 0 {
		goto l
	}
	k = f
m:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	D = d
o:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	m.StepsLeft = b
	return
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d = ak
	f = al
	g = am
	goto g
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = H
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = g
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	m.StepsLeft = b
	return
h:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	h = at
	goto i
j:
	av = m.G0
	J = av - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g
	goto k
l:
	q = 0
	ax = m.G1
	if ax == 2 {
		goto s
	}
	r = f
	s = g
	t = q
	u = q
t:
	aG = m.G1
	if aG == 2 {
		goto u
	}
	v = q
v:
	aN = m.G1
	L = 0
	if base.B2i32(aN == L)|base.B2i32(v == L) != 0 {
		goto w
	}
	c = u
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	w = t
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(v == 1) != 0 {
		goto A
	}
B:
	aV = m.G1
	if aV == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a5 = m.G1
	if a5 == 1 {
		F = d
		G = f
		H = 0
		goto a
	}
	k = T
	goto m
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = aC
	s = aF
	t = aD
	u = aE
	goto t
c:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = S
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 16
	T = 0
	goto b
u:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	v = aM
	goto v
w:
	m.StepsLeft = b - 1
	aO = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		Q = t
		R = u
		S = 0
		goto c
	}
	c = aO
	goto x
y:
	N = c + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aR&32 != 0 {
		goto D
	}
	O = N
E:
	w = O
	goto z
D:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aS
	goto E
A:
	m.StepsLeft = b - 1
	Fn7445(m, c, w, r, s)
	a = m.M
	b = m.StepsLeft
	P = 1
	aU = m.G1
	if aU == P {
		Q = w
		R = c
		S = P
		goto c
	}
	goto B
C:
	T = c
	goto b
n:
	U = 0
	a7 = m.G1
	if a7 == 2 {
		goto F
	}
	y = d
	z = k
	V = U
G:
	bf = m.G1
	if bf == 2 {
		goto H
	}
	A = U
I:
	bm = m.G1
	if bm == 0 {
		goto J
	}
	l = z
	n = V
K:
	bp = m.G1
	W = 0
	if base.B2i32(bp == W)|base.B2i32(A == W) != 0 {
		goto L
	}
	X = l
M:
	bs = m.G1
	if bs != 0 {
		goto N
	}
	o = n + 8
O:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(A == 1) != 0 {
		goto P
	}
	Y = o
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	bG = m.G1
	if bG == ac {
		F = d
		G = k
		H = ac
		goto a
	}
	D = ab
	goto o
F:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bc
	z = be
	V = bd
	goto G
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aa
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	ab = 0
	goto d
H:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	A = bl
	goto I
J:
	bn = m.G0
	e = bn - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bo = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	l = e + 8
	n = e
	goto K
L:
	m.StepsLeft = b - 1
	bq = Fn7606(m, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Z = l
		aa = 0
		goto e
	}
	X = bq
	goto M
N:
	o = X
	goto O
P:
	B = 1
	m.StepsLeft = b - 1
	bu = Fn6087(m, B, o, y)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == B {
		Z = o
		aa = B
		goto e
	}
	Y = bu
	goto Q
R:
	m.G0 = n + 16
	ab = Y
	goto d
p:
	bI = m.G1
	if bI == 2 {
		goto S
	}
	E = D
T:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto U
	}
	ad = 0
V:
	if base.B2i32(bP == 0)|base.B2i32(ad == 0) != 0 {
		goto W
	}
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
Z:
	b9 = m.G1
	if b9 == 1 {
		F = D
		G = k
		H = 2
		goto a
	}
	goto q
S:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	E = bO
	goto T
aa:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + ae
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = E
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + ae
	goto Z
U:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ad = bW
	goto V
W:
	m.StepsLeft = b - 1
	Fn4134(m, E, 6, 10)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, R, S, T, U, V, d, W, X, Y, Z, l, e, f, z, aa int32
	var ab, ac, ad, ae, af, ag, n, ah, ai, A, c, aj, B, o, ak, al int32
	var am, an, ao, g, ap, aq, ar, as, h, p, C, D, at, au, av, aw int32
	var ax, ay, az, E, aA, aB, aC, q, r, aD, F, aE, aF, G, aG, aH int32
	var aI, aJ, aK, aL, aM, i, aN, aO, aP, H, aQ, s, aR, t, aS, aT int32
	var aU, aV, aW, aX, u, aY, aZ, a0, j, v, w, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, I, J, a9, ba, K, bb, bc, bd, be, bf, bg, bh, x int32
	var bi, bj, bk, L, N, bl, O, bm, P, Q, bn, bo, bp, bq, br, bs int32
	var k, bt, bu, bv int32
	y = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	l = l0
	e = l1
	f = l2
	z = y
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	n = y
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	c = z
i:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(n == B) != 0 {
		goto j
	}
	s = e
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	t = s
m:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
	O = f
o:
	bm = m.G1
	if bm == 0 {
		goto p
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
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = W
	e = Z
	f = X
	z = Y
	goto e
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = Q
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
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
	n = ag
	goto g
h:
	ai = m.G0
	A = ai - 16
	m.G0 = A
	c = A
	goto i
j:
	o = 0
	ak = m.G1
	if ak == 2 {
		goto q
	}
	h = e
	p = f
	C = o
	D = o
r:
	at = m.G1
	if at == 2 {
		goto s
	}
	E = o
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	q = C
	r = D
v:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(E == F) != 0 {
		goto w
	}
	G = h
x:
	aG = m.G1
	if aG == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = m.G1
	if aQ == 1 {
		P = e
		Q = 0
		goto a
	}
	s = H
	goto k
q:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = ap
	p = aq
	C = as
	D = ar
	goto r
z:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 16
	H = 0
	goto b
s:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = az
	goto t
u:
	aB = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	q = aC
	r = aB
	goto v
w:
	m.StepsLeft = b - 1
	aE = Fn7527(m, q, h, p, r)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto z
	}
	G = aE
	goto x
y:
	H = G
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = c + 12
	goto m
n:
	aT = m.G1
	if aT == 2 {
		goto A
	}
	j = 1
	v = t
	w = l
B:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto C
	}
	I = 0
D:
	if base.B2i32(a1 == 0)|base.B2i32(I == 0) != 0 {
		goto E
	}
	K = j
F:
	bb = m.G1
	if bb == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 1
	bl = m.G1
	if bl == N {
		P = t
		Q = N
		goto a
	}
	O = L
	goto o
A:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	j = aY
	v = aZ
	w = a0
	goto B
H:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	L = 0
	goto c
C:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	I = a8
	goto D
E:
	J = 0
	m.StepsLeft = b - 1
	a9 = Fn6086(m, j, v, w, J)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto H
	}
	K = a9
	goto F
G:
	L = K
	goto c
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return O
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, k, aw, ax, ay, az, l, B, C, n, aA, aB int32
	var aC, aD, aE, aF, aG, o, aH, aI, T, aJ, U, p, aK, aL, aM, aN int32
	var aO, e, aP, aQ, aR, aS, aT, aU, c, D, E, V, W, F, aV, aW int32
	var aX, aY, aZ, a0, a1, g, a2, X, Y, G, h, a3, Z, a4, a5, d int32
	var a6, i, a7, a8, a9, ba, bb, aa, bc, ab, ac, bd, ad, be, bf, ae int32
	var q, bg, bh, bi, r, bj, bk, bl, H, bm, bn, bo, s, t, u, v int32
	var bp, bq, br, bs, bt, bu, f, bv, bw, bx, af, by, w, bz, ag, bA int32
	var bB, bC, bD, bE, I, bF, bG, bH, J, K, ah, bI, bJ, bK, bL, bM int32
	var bN, bO, L, bP, bQ, j, bR, x, y, bS, ai, bT, bU, aj, bV, z int32
	var bW, N, bX, bY, ak, bZ, al, am, b0, b1, b2, b3, b4, b5, O, b6 int32
	var b7, b8, an, ao, b9, P, ca, cb, cc, cd, ce, cf, cg, ch, Q, ci int32
	var cj, ck, cl, cm, cn, co, cp, ap, cq, cr, cs, ct, cu, cv, cw, aq int32
	var cx, cy, cz, cA, cB, cC, cD, R, S, cE, cF, cG, cH, cI, cJ, A int32
	var cK, cL, cM int32
	ar = m.G1
	if ar == 2 {
		goto g
	}
	l = l0
	B = l1
	C = l2
	n = l3
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	o = 0
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
l:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(o == U) != 0 {
		goto m
	}
	w = l
n:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 1) != 0 {
		goto o
	}
	P = w
p:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(o == 2) != 0 {
		goto q
	}
r:
	cD = m.G1
	if cD == 0 {
		goto s
	}
	m.StepsLeft = b
	return
g:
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
	l = aw
	B = ax
	C = ay
	n = az
	goto h
b:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = S
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	m.StepsLeft = b
	return
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	o = aG
	goto j
k:
	aI = m.G0
	T = aI - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = n
	goto l
m:
	p = 0
	aK = m.G1
	if aK == 2 {
		goto t
	}
	c = l
	D = C
	E = n
	V = p
	W = p
	F = p
u:
	aV = m.G1
	if aV == 2 {
		goto v
	}
	g = p
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	G = V
	h = W
y:
	a3 = m.G1
	Z = 0
	if base.B2i32(a3 == Z)|base.B2i32(g == Z) != 0 {
		goto z
	}
	d = G
A:
	a6 = m.G1
	if a6 != 0 {
		goto B
	}
	i = base.B2i32(c == 0)
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
E:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	ab = c
G:
	ac = ab
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	q = ac
J:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
L:
	bi = m.G1
	if bi == 0 {
		goto M
	}
	r = q
c:
	bj = m.G1
	if bj == 0 {
		goto N
	}
	H = r
O:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	by = m.G1
	if by == 1 {
		R = l
		S = 0
		goto b
	}
	w = af
	goto n
t:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aP
	D = aU
	E = aQ
	V = aR
	W = aS
	F = aT
	goto u
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = v
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	af = 0
	goto d
v:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = a1
	goto w
x:
	X = m.G0
	Y = X - 16
	m.G0 = Y
	G = X
	h = Y
	goto y
z:
	m.StepsLeft = b - 1
	a4 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		s = c
		t = G
		u = F
		v = 0
		goto a
	}
	d = a4
	goto A
B:
	i = F
	goto C
D:
	if i != 0 {
		ac = c
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a8 != 1 {
		r = c
		goto c
	}
	m.StepsLeft = b - 1
	a9 = Fn3565(m, c)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		r = c
		goto c
	}
	goto E
F:
	m.StepsLeft = b - 1
	bb = Fn3598(m, d, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bc = m.G1
	if bc == aa {
		s = c
		t = d
		u = i
		v = aa
		goto a
	}
	ab = bb
	goto G
I:
	ad = d + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if be&32 != 0 {
		goto S
	}
	ae = ad
T:
	q = ae
	goto J
S:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bf
	goto T
K:
	m.StepsLeft = b - 1
	Fn7445(m, d, q, D, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		s = q
		t = d
		u = i
		v = 2
		goto a
	}
	goto L
M:
	m.G0 = h + 16
	af = d
	goto d
N:
	bk = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[46]))
	H = bl
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16816984, h)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = H
		t = d
		u = i
		v = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ag = 0
	bA = m.G1
	if bA == 2 {
		goto U
	}
	J = B
	K = w
	ah = ag
V:
	bI = m.G1
	if bI == 2 {
		goto W
	}
	L = ag
X:
	bP = m.G1
	if bP == 0 {
		goto Y
	}
	x = K
	y = ah
Z:
	bS = m.G1
	ai = 0
	if base.B2i32(bS == ai)|base.B2i32(L == ai) != 0 {
		goto aa
	}
	aj = x
ab:
	bV = m.G1
	if bV != 0 {
		goto ac
	}
	z = y + 8
ad:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(L == 1) != 0 {
		goto ae
	}
	ak = z
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = 1
	b9 = m.G1
	if b9 == ao {
		R = w
		S = ao
		goto b
	}
	P = an
	goto p
U:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	bG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = bF
	K = bH
	ah = bG
	goto V
f:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = am
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = J
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = y
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	an = 0
	goto e
W:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	L = bO
	goto X
Y:
	bQ = m.G0
	j = bQ - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = K
	bR = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bR
	x = j + 8
	y = j
	goto Z
aa:
	m.StepsLeft = b - 1
	bT = Fn7606(m, x)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		al = x
		am = 0
		goto f
	}
	aj = bT
	goto ab
ac:
	z = aj
	goto ad
ae:
	N = 1
	m.StepsLeft = b - 1
	bX = Fn6087(m, N, z, J)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == N {
		al = z
		am = N
		goto f
	}
	ak = bX
	goto af
ag:
	m.G0 = y + 16
	an = ak
	goto e
q:
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	Q = P
ai:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto aj
	}
	ap = 0
ak:
	if base.B2i32(ci == 0)|base.B2i32(ap == 0) != 0 {
		goto al
	}
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
ao:
	cC = m.G1
	if cC == 1 {
		R = P
		S = 2
		goto b
	}
	goto r
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	Q = ch
	goto ai
ap:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aq
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = Q
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aq
	goto ao
aj:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ap = cp
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4134(m, Q, 6, 10)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4041(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, R, S, T, U, k, V, W, X, e, z, l, Y, Z, aa int32
	var ab, ac, ad, ae, n, af, ag, A, c, ah, B, f, ai, aj, ak, al int32
	var am, g, an, ao, ap, aq, h, o, p, q, ar, as, at, au, av, aw int32
	var ax, r, ay, az, i, aA, C, D, aB, aC, d, aD, aE, aF, aG, s int32
	var t, u, aH, aI, E, aJ, F, aK, G, H, I, J, K, aL, aM, aN int32
	var aO, aP, aQ, j, aR, aS, aT, L, aU, v, aV, aW, w, aX, N, aY int32
	var aZ, O, P, a0, a1, a2, a3, a4, a5, x, a6, a7, a8 int32
	y = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	e = l0
	z = y
	l = 16974436
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	n = y
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	c = z
i:
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(n == B) != 0 {
		goto j
	}
	v = e
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	w = v
m:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 1) != 0 {
		goto n
	}
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 12
	U = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = V
	z = X
	l = W
	goto e
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = P
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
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
	n = ae
	goto g
h:
	ag = m.G0
	A = ag - 16
	m.G0 = A
	c = A
	goto i
j:
	f = 0
	ai = m.G1
	if ai == 2 {
		goto q
	}
	h = e
	o = f
	p = f
	q = f
r:
	ar = m.G1
	if ar == 2 {
		goto s
	}
	r = f
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	i = h
v:
	aA = m.G1
	C = 0
	if base.B2i32(aA == C)|base.B2i32(r == C) != 0 {
		goto w
	}
x:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	d = i
z:
	aD = m.G1
	if aD == 0 {
		goto A
	}
	s = o
	t = p
	u = q
B:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(r == 1) != 0 {
		goto C
	}
	F = d
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = m.G1
	if aU == 1 {
		O = e
		P = 0
		goto a
	}
	v = L
	goto k
q:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = an
	o = aq
	p = ao
	q = ap
	goto r
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	L = 0
	goto b
s:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto t
u:
	if h != 0 {
		d = h
		goto z
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	i = az
	goto v
w:
	D = 0
	m.StepsLeft = b - 1
	Fn3993(m, i, 16845420, D)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		G = i
		H = o
		I = p
		J = q
		K = D
		goto c
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	aF = Fn9840(m, d)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
	s = aF
	t = aG
	u = aE
	goto B
C:
	m.StepsLeft = b - 1
	aI = Fn7527(m, u, d, s, t)
	a = m.M
	b = m.StepsLeft
	E = 1
	aJ = m.G1
	if aJ == E {
		G = d
		H = s
		I = t
		J = u
		K = E
		goto c
	}
	F = aI
	goto D
E:
	L = F
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	w = aW
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, w, 16994500, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aY = m.G1
	if aY == N {
		O = w
		P = N
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ad, ae, af, ag, ah, p, ai, aj, ak, e, g, E, al, am, an, ao int32
	var ap, aq, ar, q, as, at, F, f, au, G, av, H, I, aw, ax, ay int32
	var az, aA, r, aB, aC, aD, h, d, J, aE, aF, aG, aH, aI, aJ, aK int32
	var i, aL, aM, s, b, aN, K, t, aO, L, aP, aQ, j, aR, aS, aT int32
	var k, aU, aV, N, aW, u, aX, l, v, aY, aZ, a0, O, a1, w, x int32
	var y, a2, a3, a4, a5, a6, a7, z, a8, a9, ba, P, bb, A, bc, Q int32
	var R, n, B, bd, be, bf, bg, bh, bi, S, bj, bk, o, C, bl, bm int32
	var bn, bo, bp, bq, br, bs, T, U, bt, bu, V, bv, bw, bx, by, bz int32
	var bA, bB, W, bC, bD, bE, X, Y, bF, Z, bG, aa, ab, ac, bH, bI int32
	var bJ, bK, bL, bM, D, bN, bO, bP int32
	ad = m.G1
	if ad == 2 {
		goto f
	}
	e = l0
	g = l1
	E = l2
g:
	al = m.G1
	if al == 2 {
		goto h
	}
	q = 0
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	f = E
k:
	au = m.G1
	if e != 0 {
		goto l
	}
	G = 1
m:
	if G != 0 {
		goto n
	}
	n = e
	B = g
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	Z = n
q:
	bG = m.G1
	if bG == 0 {
		goto r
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
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e = ai
	g = aj
	E = ak
	goto g
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	m.StepsLeft = c
	return 0
h:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto i
j:
	at = m.G0
	F = at - 16
	m.G0 = F
	f = F
	goto k
l:
	G = au
	goto m
n:
	av = m.G1
	H = 0
	if base.B2i32(av == H)|base.B2i32(q == H) != 0 {
		goto s
	}
	A = e
t:
	bc = m.G1
	if bc != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	Q = f + 12
	R = 1
v:
	n = R
	B = Q
	goto o
s:
	I = 0
	aw = m.G1
	if aw == 2 {
		goto w
	}
	h = 16824419
	d = 13
	J = I
x:
	aE = m.G1
	if aE == 2 {
		goto y
	}
	i = I
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	b = J
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	t = h
D:
	aO = m.G1
	L = 0
	if base.B2i32(aO == L)|base.B2i32(i == L) != 0 {
		goto E
	}
F:
	aQ = m.G1
	if aQ == 0 {
		goto G
	}
	j = t
c:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	k = j
I:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	u = k
K:
	aX = m.G1
	if aX == 0 {
		goto L
	}
	l = u
	v = d
M:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
	O = l
O:
	a1 = m.G1
	if a1 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bb = m.G1
	if bb == 1 {
		aa = e
		ab = g
		ac = 0
		goto b
	}
	A = P
	goto t
w:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = aB
	d = aD
	J = aC
	goto x
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = y
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = w
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	P = 0
	goto d
y:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = aK
	goto z
A:
	aM = m.G0
	s = aM - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1610612736
	b = s
	goto B
C:
	if h != 0 {
		j = h
		goto c
	}
	K = 17013876
	if d == 0 {
		j = K
		goto c
	}
	t = K
	goto D
E:
	m.StepsLeft = c - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		w = t
		x = d
		y = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(aT)
	k = b + 4
	goto I
J:
	m.StepsLeft = c - 1
	aV = Fn7529(m, k)
	a = m.M
	c = m.StepsLeft
	N = 1
	aW = m.G1
	if aW == N {
		w = k
		x = d
		y = N
		goto a
	}
	u = aV
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	l = b + 4
	v = b + 30
	goto M
N:
	m.StepsLeft = c - 1
	aZ = Fn7513(m, 18726576, l, v)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		w = l
		x = v
		y = 2
		goto a
	}
	O = aZ
	goto O
P:
	m.G0 = b + 32
	P = O
	goto d
u:
	Q = g
	R = A
	goto v
p:
	be = m.G1
	if be == 2 {
		goto Q
	}
	o = n
	C = B
R:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto S
	}
	T = 0
T:
	if base.B2i32(bl == 0)|base.B2i32(T == 0) != 0 {
		goto U
	}
	V = o
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = 1
	bF = m.G1
	if bF == Y {
		aa = n
		ab = B
		ac = Y
		goto b
	}
	Z = X
	goto q
Q:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = bj
	C = bk
	goto R
X:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = U
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(W))) = o
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = C
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	X = 0
	goto e
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	T = bs
	goto T
U:
	U = 0
	m.StepsLeft = c - 1
	bt = Fn8697(m, o, C, U)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto X
	}
	V = bt
	goto V
W:
	X = V
	goto e
r:
	m.G0 = f + 16
	m.StepsLeft = c
	return Z
}
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, K, L, N, O, P, d, Q, R, S, T, e, y, f, z, U int32
	var V, W, X, Y, Z, aa, A, ab, j, ac, B, k, g, C, ad, ae int32
	var l, af, D, n, ag, ah, ai, aj, ak, o, al, am, an, p, c, E int32
	var ao, ap, aq, ar, as, at, au, q, av, aw, r, F, h, ax, ay, az int32
	var G, aA, aB, s, aC, t, aD, aE, H, aF, aG, I, J, aH, aI, aJ int32
	var aK, aL, aM, u, aN, aO, aP, aQ, aR, v, w, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, i, a0, a1, a2 int32
	_ = aE
	x = 0
	K = m.G1
	if K == 2 {
		goto e
	}
	e = l0
	y = l1
	f = l2
	z = x
f:
	U = m.G1
	if U == 2 {
		goto g
	}
	A = x
h:
	ab = m.G1
	if ab != 0 {
		goto i
	}
	j = base.B2i32(e <= 0)
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	B = e
l:
	k = B
	g = y
	C = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = m.G1
	if ad == 0 {
		goto n
	}
	l = C
o:
	af = m.G1
	D = 0
	if base.B2i32(af == D)|base.B2i32(A == D) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
a:
	aT = m.G1
	if aT == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Q
	y = R
	f = S
	z = T
	goto f
t:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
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
	A = aa
	goto h
i:
	j = z
	goto j
k:
	if j != 0 {
		goto a
	}
	B = e + 1
	goto l
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	l = ae
	goto o
p:
	n = 0
	ag = m.G1
	if ag == 2 {
		goto u
	}
	p = f
	c = l
	E = n
v:
	ao = m.G1
	if ao == 2 {
		goto w
	}
	q = n
x:
	av = m.G1
	if av == 0 {
		goto y
	}
	F = n
	h = E
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
B:
	az = m.G1
	G = 0
	if base.B2i32(az == G)|base.B2i32(q == G) != 0 {
		goto C
	}
	s = c
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
F:
	t = s
G:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
I:
	aG = m.G1
	if aG == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aQ = m.G1
	if aQ == 1 {
		goto t
	}
	goto q
u:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = al
	c = am
	E = an
	goto v
c:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = J
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 12
	goto b
w:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	q = au
	goto x
y:
	aw = m.G0
	r = aw - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	F = base.B2i32(c == 0)
	h = r
	goto z
A:
	if F != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 == 5 {
		t = c
		goto G
	}
d:
	goto B
C:
	m.StepsLeft = b - 1
	aA = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		I = c
		J = 0
		goto c
	}
	s = aA
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	goto F
H:
	m.StepsLeft = b - 1
	aE = Fn7633(m, p, t)
	a = m.M
	b = m.StepsLeft
	H = 1
	aF = m.G1
	if aF == H {
		I = t
		J = H
		goto c
	}
	goto I
J:
	m.G0 = h + 16
	goto b
r:
	v = 1
	w = k - v
	aS = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		k = w
		g = g + 4
		C = aS
		goto m
	}
	goto a
s:
	m.StepsLeft = b
	return f
}
func Fn4088(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aB, aC, aD, aE, aF, C, aG, aH, aI, g, l, ac, aJ, aK, aL int32
	var aM, aN, aO, aP, n, aQ, aR, D, o, aS, ad, E, aT, aU, aV, aW int32
	var aX, ae, aY, aZ, F, af, a0, G, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var ag, a9, ba, H, bb, ah, bc, bd, I, be, bf, bg, bh, bi, bj, ai int32
	var bk, bl, bm, aj, bn, p, bo, bp, q, bq, r, br, bs, bt, bu, bv int32
	var e, bw, bx, by, bz, bA, bB, c, J, K, ak, al, L, bC, bD, bE int32
	var bF, bG, bH, bI, h, bJ, am, an, N, i, bK, ao, bL, bM, d, bN int32
	var j, bO, bP, bQ, bR, bS, ap, bT, aq, ar, bU, as, bV, bW, at, s int32
	var bX, bY, bZ, t, b0, b1, b2, O, b3, b4, b5, u, v, w, x, b6 int32
	var b7, b8, b9, ca, cb, f, cc, cd, ce, au, av, cf, P, cg, aw, ax int32
	var ch, ci, cj, ck, cl, Q, cm, cn, co, R, y, ay, cp, cq, cr, cs int32
	var ct, cu, cv, z, cw, cx, A, cy, az, cz, cA, k, cB, cC, B, cD int32
	var cE, aA, cF, cG, cH, cI, S, T, U, cJ, cK, cL, cM, cN, cO, V int32
	var cP, cQ, cR, cS, cT, W, X, Y, Z, cU, cV, cW, cX, cY, cZ, aa int32
	var c0, c1, c2 int32
	_ = cE
	ab = 0
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = l0
	l = l1
	ac = ab
i:
	aJ = m.G1
	if aJ == 2 {
		goto j
	}
	n = ab
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	o = ac
m:
	aS = m.G1
	ad = 0
	if base.B2i32(aS == ad)|base.B2i32(n == ad) != 0 {
		goto n
	}
	p = l
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	q = o
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
	P = g
s:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	m.StepsLeft = b
	return
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g = aG
	l = aI
	ac = aH
	goto i
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = Z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	m.StepsLeft = b
	return
j:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	n = aP
	goto k
l:
	aR = m.G0
	D = aR - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	o = D
	goto m
n:
	E = 0
	aT = m.G1
	if aT == 2 {
		goto w
	}
	F = E
	af = E
x:
	a0 = m.G1
	if a0 != 0 {
		goto y
	}
	G = 0
z:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto A
	}
	ag = E
B:
	if base.B2i32(a1 == 0)|base.B2i32(ag == 0) != 0 {
		goto C
	}
	H = F
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = m.G1
	if bn == 1 {
		W = g
		X = l
		Y = o
		Z = 0
		goto b
	}
	p = aj
	goto o
w:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 8
	aX = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	F = aZ
	af = aY
	goto x
F:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = F
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 8
	aj = 0
	goto d
y:
	G = af
	goto z
A:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ag = a8
	goto B
C:
	m.StepsLeft = b - 1
	a9 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto F
	}
	H = a9
	goto D
E:
	if H < 0 {
		I = G
		goto e
	}
	ah = H & 16777215
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	if bc <= ah {
		I = 0
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah<<4)+uint32(_consts[10])))
	I = bd
e:
	aj = I
	goto d
p:
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = bp
	goto q
r:
	r = 0
	br = m.G1
	if br == 2 {
		goto G
	}
	c = p
	J = g
	K = q
	ak = r
	al = r
	L = r
H:
	bC = m.G1
	if bC == 2 {
		goto I
	}
	h = r
J:
	bJ = m.G1
	if bJ == 0 {
		goto K
	}
	N = ak
	i = al
L:
	bK = m.G1
	ao = 0
	if base.B2i32(bK == ao)|base.B2i32(h == ao) != 0 {
		goto M
	}
	d = N
N:
	bN = m.G1
	if bN != 0 {
		goto O
	}
	j = base.B2i32(c == 0)
P:
	bO = m.G1
	if bO == 0 {
		goto Q
	}
R:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	aq = c
T:
	ar = aq
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
	s = ar
W:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
Y:
	bZ = m.G1
	if bZ == 0 {
		goto Z
	}
	t = s
f:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	O = t
ab:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	av = 1
	cf = m.G1
	if cf == av {
		W = g
		X = p
		Y = q
		Z = av
		goto b
	}
	P = au
	goto s
G:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bw
	J = bB
	K = bx
	ak = by
	al = bz
	L = bA
	goto H
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = x
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	au = 0
	goto g
I:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto J
K:
	am = m.G0
	an = am - 16
	m.G0 = an
	N = am
	i = an
	goto L
M:
	m.StepsLeft = b - 1
	bL = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		u = c
		v = N
		w = L
		x = 0
		goto a
	}
	d = bL
	goto N
O:
	j = L
	goto P
Q:
	if j != 0 {
		ar = c
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bP != 1 {
		t = c
		goto f
	}
	m.StepsLeft = b - 1
	bQ = Fn3565(m, c)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		t = c
		goto f
	}
	goto R
S:
	m.StepsLeft = b - 1
	bS = Fn3598(m, d, c)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bT = m.G1
	if bT == ap {
		u = c
		v = d
		w = j
		x = ap
		goto a
	}
	aq = bS
	goto T
V:
	as = d + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bV&32 != 0 {
		goto af
	}
	at = as
ag:
	s = at
	goto W
af:
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bW
	goto ag
X:
	m.StepsLeft = b - 1
	Fn7445(m, d, s, J, K)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		u = s
		v = d
		w = j
		x = 2
		goto a
	}
	goto Y
Z:
	m.G0 = i + 16
	au = d
	goto g
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b1
	b2 = *(*int32)(unsafe.Add(a, _consts[46]))
	O = b2
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, O, 16816984, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		u = O
		v = d
		w = j
		x = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = 2
	ax = 0
	ch = m.G1
	if ch == aw {
		goto ah
	}
	R = aw
	y = P
	ay = ax
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	z = ax
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	A = ay
am:
	cy = m.G1
	az = 0
	if base.B2i32(cy == az)|base.B2i32(z == az) != 0 {
		goto an
	}
	k = y
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	B = A
aq:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(z == 1) != 0 {
		goto ar
	}
as:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(z == 2) != 0 {
		goto at
	}
au:
	cI = m.G1
	if cI == 0 {
		goto av
	}
aw:
	cS = m.G1
	if cS == 1 {
		W = P
		X = p
		Y = q
		Z = 2
		goto b
	}
	goto u
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	cn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = cm
	y = co
	ay = cn
	goto ai
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(V))) = R
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = T
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	goto aw
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	z = cv
	goto ak
al:
	cx = *(*int32)(unsafe.Add(a, _consts[47]))
	A = cx
	goto am
an:
	m.StepsLeft = b - 1
	cz = Fn3997(m, A, y)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		S = y
		T = A
		U = 0
		goto c
	}
	k = cz
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, _consts[48]))
	B = cC
	goto aq
ar:
	m.StepsLeft = b - 1
	cE = Fn8500(m, k, B, R)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cF = m.G1
	if cF == aA {
		S = k
		T = B
		U = aA
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4122(m, k)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		S = k
		T = B
		U = 2
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4089(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, X, Y, Z, aa, ab, n, ac, ad, ae, o, e, G, af, ag, ah int32
	var ai, aj, ak, al, f, am, an, g, ao, H, I, ap, aq, ar, as, at int32
	var p, au, av, aw, q, r, J, ax, ay, az, aA, aB, aC, aD, s, aE int32
	var aF, c, aG, h, i, aH, K, aI, aJ, L, aK, j, aL, t, aM, aN int32
	var N, aO, O, P, aP, aQ, aR, aS, aT, aU, u, aV, aW, aX, Q, aY int32
	var d, aZ, a0, k, a1, a2, a3, a4, a5, a6, v, a7, a8, a9, l, w int32
	var x, ba, bb, bc, bd, be, bf, bg, y, bh, R, bi, bj, bk, S, bl int32
	var bm, T, bn, bo, bp, bq, br, bs, z, bt, bu, bv, U, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, A, bF, bG, bH, bI, bJ, bK, bL, bM, V int32
	var bN, bO, bP, bQ, bR, bS, bT, W, bU, bV, bW, bX, bY, bZ, b0, B int32
	var C, D, b1, b2, b3, b4, b5, b6, E, b7, b8, b9 int32
	_ = bk
	F = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	o = l0
	e = l1
	G = F
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	f = F
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	g = G
k:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(f == H) != 0 {
		goto l
	}
	d = e
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	k = g
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	m.StepsLeft = b
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ac
	e = ae
	G = ad
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = D
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	m.StepsLeft = b
	return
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
	an = *(*int32)(unsafe.Add(a, _consts[47]))
	g = an
	goto k
l:
	I = 0
	ap = m.G1
	if ap == 2 {
		goto u
	}
	q = g
	r = e
	J = I
v:
	ax = m.G1
	if ax == 2 {
		goto w
	}
	s = I
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	h = r
	i = J
z:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(s == K) != 0 {
		goto A
	}
	L = h
B:
	aK = m.G1
	if aK != 0 {
		goto C
	}
	j = i + 8
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
	N = j
F:
	aO = m.G1
	if aO == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		B = e
		C = g
		D = 0
		goto a
	}
	d = Q
	goto m
u:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = au
	r = aw
	J = av
	goto v
c:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	Q = 0
	goto b
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	s = aD
	goto x
y:
	aF = m.G0
	c = aF - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	h = c + 8
	i = c
	goto z
A:
	m.StepsLeft = b - 1
	aI = Fn7606(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		O = h
		P = 0
		goto c
	}
	L = aI
	goto B
C:
	j = L
	goto D
E:
	t = 1
	m.StepsLeft = b - 1
	aM = Fn6087(m, t, j, q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == t {
		O = j
		P = t
		goto c
	}
	N = aM
	goto F
G:
	m.G0 = i + 16
	Q = N
	goto b
n:
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	k = a0
	goto o
p:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	l = d
	w = k
	x = o
I:
	ba = m.G1
	if ba == 2 {
		goto J
	}
	y = 0
K:
	bh = m.G1
	R = 0
	if base.B2i32(bh == R)|base.B2i32(y == R) != 0 {
		goto L
	}
M:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(y == 1) != 0 {
		goto N
	}
O:
	bm = m.G1
	if bm == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = 1
	bw = m.G1
	if bw == U {
		B = d
		C = k
		D = U
		goto a
	}
	goto q
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = a7
	w = a8
	x = a9
	goto I
e:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = T
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	goto d
J:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	y = bg
	goto K
L:
	m.StepsLeft = b - 1
	Fn8498(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		T = 0
		goto e
	}
	goto M
N:
	m.StepsLeft = b - 1
	bk = Fn8501(m, l, w, x)
	a = m.M
	b = m.StepsLeft
	S = 1
	bl = m.G1
	if bl == S {
		T = S
		goto e
	}
	goto O
r:
	by = m.G1
	if by == 2 {
		goto P
	}
	A = d
Q:
	bF = m.G1
	bG = m.G1
	if bG == 2 {
		goto R
	}
	V = 0
S:
	if base.B2i32(bF == 0)|base.B2i32(V == 0) != 0 {
		goto T
	}
U:
	bO = m.G1
	if bO == 0 {
		goto V
	}
W:
	bZ = m.G1
	if bZ == 1 {
		B = d
		C = k
		D = 2
		goto a
	}
	goto s
P:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	A = bE
	goto Q
X:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + W
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = A
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + W
	goto W
R:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	V = bM
	goto S
T:
	m.StepsLeft = b - 1
	Fn4134(m, A, 6, 10)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, at, au, av, aw, U, ax, ay, q, j, az, aA, aB, aC, aD, aE int32
	var aF, r, aG, aH, V, W, aI, X, aJ, aK, Y, aL, s, aM, A, aN int32
	var aO, aP, aQ, aR, B, aS, aT, aU, t, u, l, aV, aW, aX, aY, aZ int32
	var a0, a1, e, a2, Z, C, a3, a4, v, a5, a6, aa, a7, c, a8, a9 int32
	var n, ba, ab, bb, bc, bd, ac, k, be, bf, D, bg, ad, ae, w, bh int32
	var bi, bj, x, bk, o, E, bl, bm, bn, p, bo, bp, F, bq, br, bs int32
	var G, bt, af, ag, ah, bu, bv, bw, ai, y, bx, f, g, h, i, by int32
	var bz, bA, bB, bC, bD, H, bE, bF, bG, aj, ak, bH, I, bI, J, bJ int32
	var bK, bL, bM, bN, K, bO, bP, bQ, L, d, al, bR, bS, bT, bU, bV int32
	var bW, bX, N, bY, bZ, O, am, z, b0, b1, b2, an, b3, b4, P, b5 int32
	var Q, b6, b7, ao, b8, b9, ap, aq, ca, cb, cc, cd, ce, cf, R, cg int32
	var ch, ci, cj, ck, S, T, cl, cm, cn, co, cp, cq, ar, cr, cs, ct int32
	_ = b7
	as = m.G1
	if as == 2 {
		goto h
	}
	q = l0
	j = l1
i:
	az = m.G1
	if az == 2 {
		goto j
	}
	r = 0
k:
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto l
	}
	V = base.B2i32(l2 == 0)
m:
	if V != 0 {
		goto n
	}
	W = 1
o:
	if W != 0 {
		goto p
	}
	s = q
q:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	I = s
s:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(r == 2) != 0 {
		goto t
	}
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = ax
	j = ay
	goto i
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = j
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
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
	r = aF
	goto k
l:
	V = l2
	goto m
n:
	W = aG
	goto o
p:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(r == X) != 0 {
		goto w
	}
	Y = q
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	s = Y
	goto q
w:
	m.StepsLeft = b - 1
	aJ = Fn7565(m, j, 16957737, 4)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		S = q
		T = 0
		goto b
	}
	Y = aJ
	goto x
y:
	m.StepsLeft = b
	return j
r:
	A = 0
	aN = m.G1
	if aN == 2 {
		goto z
	}
	t = s
	u = A
	l = A
A:
	aV = m.G1
	if aV == 2 {
		goto B
	}
	e = A
C:
	a2 = m.G1
	Z = 0
	if base.B2i32(a2 == Z)|base.B2i32(e == Z) != 0 {
		goto D
	}
	v = t
E:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	c = v
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	n = u
I:
	ba = m.G1
	if n != 0 {
		goto J
	}
	ab = 1
K:
	if ab != 0 {
		goto L
	}
	k = n
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	D = l
O:
	bg = m.G1
	if bg|D == 0 {
		goto P
	}
	w = D
Q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	x = k
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	o = x
	E = w
U:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	p = E
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	F = o
Y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	G = F
aa:
	bt = m.G1
	if G != 0 {
		goto ab
	}
	af = 1
ac:
	if af == 0 {
		y = c
		goto c
	}
	ag = G
	ah = p
ad:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	ai = c
af:
	y = ai
c:
	bx = m.G1
	if bx == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bH = m.G1
	if bH == ak {
		S = s
		T = ak
		goto b
	}
	I = aj
	goto s
z:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = aS
	u = aU
	l = aT
	goto A
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = i
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	aj = 0
	goto d
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e = a1
	goto C
D:
	C = 0
	m.StepsLeft = b - 1
	a3 = Fn8712(m, t, 2865, C, C)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		f = t
		g = u
		h = l
		i = C
		goto a
	}
	v = a3
	goto E
F:
	m.StepsLeft = b - 1
	a6 = Fn7586(m, v)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a7 = m.G1
	if a7 == aa {
		f = v
		g = u
		h = l
		i = aa
		goto a
	}
	c = a6
	goto G
H:
	m.StepsLeft = b - 1
	a9 = Fn3621(m)
	a = m.M
	b = m.StepsLeft
	n = a9
	goto I
J:
	ab = ba
	goto K
L:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto ah
	}
	ac = n
ai:
	k = ac
	goto M
ah:
	m.StepsLeft = b - 1
	bc = Fn3617(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		f = c
		g = n
		h = l
		i = 2
		goto a
	}
	ac = bc
	goto ai
N:
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	D = base.B2i32(bf != 1)
	goto O
P:
	m.StepsLeft = b - 1
	ad = Fn3565(m, k)
	a = m.M
	b = m.StepsLeft
	ae = base.B2i32(ad == 0)
	if ad == 0 {
		o = k
		E = ae
		goto U
	}
	w = ae
	goto Q
R:
	m.StepsLeft = b - 1
	bi = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = c
		g = k
		h = w
		i = 3
		goto a
	}
	x = bi
	goto S
T:
	if x == 0 {
		ag = x
		ah = w
		goto ad
	}
	y = c
	goto c
V:
	m.StepsLeft = b - 1
	bm = Fn3570(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = c
		g = o
		h = E
		i = 4
		goto a
	}
	p = bm
	goto W
X:
	bp = base.B2i32(o == p)
	if o == p {
		y = c
		goto c
	}
	F = bp
	goto Y
Z:
	m.StepsLeft = b - 1
	br = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = c
		g = F
		h = p
		i = 5
		goto a
	}
	G = br
	goto aa
ab:
	af = bt
	goto ac
ae:
	m.StepsLeft = b - 1
	bv = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		f = c
		g = ag
		h = ah
		i = 6
		goto a
	}
	ai = bv
	goto af
ag:
	aj = y
	goto d
t:
	J = 0
	bJ = m.G1
	if bJ == 2 {
		goto aj
	}
	L = j
	d = I
	al = J
ak:
	bR = m.G1
	if bR == 2 {
		goto al
	}
	N = J
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	am = J
	z = al
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
aq:
	b2 = m.G1
	an = 0
	if base.B2i32(b2 == an)|base.B2i32(N == an) != 0 {
		goto ar
	}
	P = d
as:
	b5 = m.G1
	if b5 == 0 {
		goto at
	}
au:
	Q = P
av:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(N == 1) != 0 {
		goto aw
	}
ax:
	b9 = m.G1
	if b9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		S = I
		T = 2
		goto b
	}
	goto u
aj:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = bO
	d = bP
	al = bQ
	goto ak
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aq
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(R))) = L
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = z
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	goto e
al:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	N = bX
	goto am
an:
	bZ = m.G0
	O = bZ - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	am = base.B2i32(d == 0)
	z = O
	goto ao
ap:
	if am != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1&31 == 5 {
		Q = d
		goto av
	}
g:
	goto aq
ar:
	m.StepsLeft = b - 1
	b3 = Fn6094(m, d, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ap = d
		aq = 0
		goto f
	}
	P = b3
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
	goto au
aw:
	m.StepsLeft = b - 1
	b7 = Fn7633(m, L, Q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	b8 = m.G1
	if b8 == ao {
		ap = Q
		aq = ao
		goto f
	}
	goto ax
ay:
	m.G0 = z + 16
	goto e
v:
	m.StepsLeft = b
	return j
}
func Fn4147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, r, s, t, u, c, v, w, x, y, z, h, i, j, e int32
	var l, A, B, C, D, E, F, G, n, H, I, f, J, g, K, o int32
	var L, N, p, O, P, Q, R, S, T, U, d, V, W, X int32
	k = 0
	q = m.G1
	if q == 2 {
		goto a
	}
	h = l0
	i = l1
	j = l2
	e = l3
	l = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = k
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	g = l
f:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	p = e
h:
	O = m.G1
	if O == 0 {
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
	h = v
	i = w
	j = x
	e = y
	l = z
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
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 20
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
	n = G
	goto d
e:
	I = m.G0
	f = I - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	g = f
	goto f
g:
	m.StepsLeft = b - 1
	L = Fn4146(m, h, i, j, e, g)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	p = L
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
}
func Fn4150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, u, v, w, x, c, y, z, A, B, C, D, g, h, i int32
	var e, n, o, E, F, G, H, I, J, K, p, L, N, j, q, k int32
	var l, O, r, P, Q, s, R, S, T, U, V, W, X, d, Y, Z int32
	var aa int32
	f = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	h = l1
	i = l2
	e = l3
	n = f
	o = f
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	p = f
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	k = n
	l = o
f:
	O = m.G1
	r = 0
	if base.B2i32(O == r)|base.B2i32(p == r) != 0 {
		goto g
	}
	s = e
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
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = y
	h = z
	i = A
	e = B
	n = D
	o = C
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
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 24
	m.StepsLeft = b
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = K
	goto d
e:
	N = m.G0
	j = N - 16
	m.G0 = j
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	k = q
	l = j
	goto f
g:
	m.StepsLeft = b - 1
	P = Fn4149(m, k, g, h, i, e)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto j
	}
	s = P
	goto h
i:
	m.G0 = l + 16
	m.StepsLeft = b
	return s
}
func Fn4213(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, R, S, T, U, V, w, W, X, e, x, Y, Z, aa, ab, ac int32
	var ad, ae, l, af, ag, y, n, z, ah, ai, g, aj, ak, o, A, al int32
	var B, am, an, h, ao, C, i, ap, D, f, aq, ar, as, at, au, c int32
	var av, aw, ax, ay, az, aA, j, p, q, r, s, E, aB, aC, aD, aE int32
	var aF, aG, aH, F, aI, aJ, t, aK, G, aL, aM, H, aN, aO, aP, aQ int32
	var aR, aS, aT, d, aU, aV, aW, I, aX, u, aY, k, J, aZ, a0, K int32
	var a1, L, a2, N, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	v = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	x = v
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	l = v
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	g = x
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	i = g
j:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	k = u
	J = i
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	L = k
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = W
	x = X
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	l = ae
	goto f
g:
	ag = m.G0
	y = 16
	n = ag - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ai = Fn8588(m, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	g = base.B2i32(ai != 0)
	goto h
i:
	if g != 0 {
		k = e
		J = g
		goto n
	}
	ak = m.G0
	o = ak - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, al)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	h = 0
s:
	m.G0 = o + 16
	if h&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ao = Fn7945(m, h)
	a = m.M
	b = m.StepsLeft
	C = ao
u:
	i = C
	goto j
r:
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+32)))
	h = an
	goto s
t:
	C = h<<8 | 14
	goto u
k:
	f = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	j = e
	p = i
	q = f
	r = f
	s = f
	E = f
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	F = f
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	t = E
A:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		N = e
		O = i
		P = 0
		goto a
	}
	u = I
	goto l
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = av
	p = aw
	q = ax
	r = ay
	s = az
	E = aA
	goto w
E:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
	I = 0
	goto b
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aJ
	goto A
B:
	m.StepsLeft = b - 1
	aL = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto E
	}
	H = aL
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	a0 = Fn4235(m, k, 2362, 2, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	a1 = m.G1
	if a1 == K {
		N = k
		O = J
		P = K
		goto a
	}
	L = a0
	goto p
q:
	m.StepsLeft = b
	return L
}
func Fn4214(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, R, S, T, U, V, x, W, X, e, y, Y, Z, aa, ab, ac int32
	var ad, ae, l, af, ag, z, n, A, ah, ai, g, aj, ak, o, B, al int32
	var C, am, an, h, ao, D, i, ap, E, f, aq, ar, as, at, au, c int32
	var av, aw, ax, ay, az, aA, j, p, q, r, s, F, aB, aC, aD, aE int32
	var aF, aG, aH, G, aI, aJ, t, aK, H, aL, aM, I, aN, aO, aP, aQ int32
	var aR, aS, aT, d, aU, aV, aW, J, aX, u, aY, k, K, aZ, v, a0 int32
	var a1, L, a2, N, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	w = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	y = w
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	l = w
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	g = y
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	i = g
j:
	ap = m.G1
	E = 0
	if base.B2i32(ap == E)|base.B2i32(l == E) != 0 {
		goto k
	}
	u = e
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	k = u
	K = i
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	L = k
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = W
	y = X
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	l = ae
	goto f
g:
	ag = m.G0
	z = 16
	n = ag - z
	m.G0 = n
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	ai = Fn8588(m, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + z
	g = base.B2i32(ai != 0)
	goto h
i:
	if g != 0 {
		k = e
		K = g
		goto n
	}
	ak = m.G0
	o = ak - 16
	m.G0 = o
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	m.StepsLeft = b - 1
	C = Fn8605(m, al)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto r
	}
	h = 0
s:
	m.G0 = o + 16
	if h&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ao = Fn7945(m, h)
	a = m.M
	b = m.StepsLeft
	D = ao
u:
	i = D
	goto j
r:
	am = *(*int32)(unsafe.Add(a, uint32(C+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+32)))
	h = an
	goto s
t:
	D = h<<8 | 14
	goto u
k:
	f = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	j = e
	p = i
	q = f
	r = f
	s = f
	F = f
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	G = f
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	t = F
A:
	aK = m.G1
	H = 0
	if base.B2i32(aK == H)|base.B2i32(G == H) != 0 {
		goto B
	}
	I = j
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		N = e
		O = i
		P = 0
		goto a
	}
	u = J
	goto l
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = av
	p = aw
	q = ax
	r = ay
	s = az
	F = aA
	goto w
E:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
	J = 0
	goto b
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	G = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aJ
	goto A
B:
	m.StepsLeft = b - 1
	aL = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto E
	}
	I = aL
	goto C
D:
	J = I
	goto b
m:
	m.StepsLeft = b
	return u
o:
	v = 1
	m.StepsLeft = b - 1
	a0 = Fn4235(m, k, 2362, 2, v)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == v {
		N = k
		O = K
		P = v
		goto a
	}
	L = a0
	goto p
q:
	m.StepsLeft = b
	return L
}
func Fn4224(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ah, ai, aj, ak, al, I, am, an, J, x, ao, ap, aq, ar, as int32
	var at, au, k, av, K, L, N, aw, ax, l, ay, O, e, az, P, aA int32
	var aB, n, aC, f, aD, aE, aF, aG, aH, g, aI, aJ, aK, aL, aM, aN int32
	var d, Q, R, S, o, y, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW int32
	var z, aX, T, p, q, A, aY, U, aZ, a0, c, a1, V, B, a2, a3 int32
	var W, a4, j, a5, a6, a7, X, Y, r, Z, aa, a8, a9, ba, ab, C int32
	var bb, bc, bd, be, bf, s, t, u, v, bg, bh, bi, bj, bk, bl, h int32
	var bm, bn, bo, ac, ad, bp, D, ae, bq, w, br, bs, bt, af, bu, E int32
	var F, G, bv, bw, bx, by, bz, bA, ag, bB, bC, bD int32
	H = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	J = l0
	x = H
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	k = H
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	e = J
j:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(k == P) != 0 {
		goto k
	}
	n = x
l:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto m
	}
	D = n
n:
	if e != 2 {
		goto o
	}
	ae = 0
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	w = ae
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto s
	}
	af = w
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = am
	x = an
	goto f
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = G
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = F
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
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
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	if L < K {
		l = K
		goto c
	}
	N = L & 16777215
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	if aw <= N {
		l = 0
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[10])))
	l = ax
c:
	if l == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l+68)))
	O = ay & 16777215
w:
	e = O
	goto j
v:
	O = 0
	goto w
k:
	m.StepsLeft = b - 1
	aA = Fn4194(m)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		E = e
		F = x
		G = 0
		goto b
	}
	n = aA
	goto l
m:
	f = 0
	aD = m.G1
	if aD == 2 {
		goto x
	}
	d = n
	Q = f
	R = f
	S = f
	o = f
	y = f
y:
	aO = m.G1
	if aO == 2 {
		goto z
	}
	i = f
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	p = Q
	q = R
	A = S
C:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(i == U) != 0 {
		goto D
	}
	c = p
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	B = q
G:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
	j = o
I:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	X = 127
	Y = int32(uint32(a7)>>22) & X
	r = Y
	Z = base.B2i32(Y != X)
K:
	if Z != 0 {
		goto L
	}
	aa = 1
M:
	if aa != 0 {
		goto N
	}
	C = r
O:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 3) != 0 {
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
d:
	ad = 1
	bp = m.G1
	if bp == ad {
		E = e
		F = n
		G = ad
		goto b
	}
	D = ac
	goto n
x:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aI
	Q = aN
	R = aJ
	S = aK
	o = aL
	y = aM
	goto y
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = v
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	ac = 0
	goto d
z:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto A
B:
	aW = m.G0
	z = aW - 16
	m.G0 = z
	m.StepsLeft = b - 1
	aX = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = T
	p = aX
	q = T
	A = z
	goto C
D:
	m.StepsLeft = b - 1
	aZ = Fn4462(m, q, p, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		s = p
		t = q
		u = o
		v = 0
		goto a
	}
	c = aZ
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	V = c + 12
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	B = V
	goto G
H:
	m.StepsLeft = b - 1
	a3 = Fn7530(m, c, d)
	a = m.M
	b = m.StepsLeft
	W = 1
	a4 = m.G1
	if a4 == W {
		s = c
		t = B
		u = o
		v = W
		goto a
	}
	j = a3
	goto I
J:
	r = B
	Z = y
	goto K
L:
	aa = a5
	goto M
N:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
	ab = r
T:
	C = ab
	goto O
S:
	m.StepsLeft = b - 1
	a9 = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		s = c
		t = r
		u = j
		v = 2
		goto a
	}
	ab = a9
	goto T
P:
	m.StepsLeft = b - 1
	Fn3595(m, j, C)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		s = c
		t = C
		u = j
		v = 3
		goto a
	}
	goto Q
R:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = be&3145728 | bf&-3145729
	m.G0 = A + 16
	ac = j
	goto d
o:
	ae = e
	goto p
q:
	w = e
	goto r
s:
	m.StepsLeft = b - 1
	bs = Fn3597(m, D, w)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		E = w
		F = D
		G = 2
		goto b
	}
	af = bs
	goto t
u:
	m.StepsLeft = b
	return af
}
func Fn4271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, e, w, x, y, f, k, g, z, A, B, C int32
	var D, E, F, l, G, H, c, n, o, p, h, d, i, I, q, J int32
	var K, L, N, O, P, Q, R, S, T, j, U, V, W int32
	_ = J
	r = m.G1
	if r == 2 {
		goto a
	}
	f = l0
	k = l1
	g = l2
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	l = 0
d:
	G = m.G1
	if G == 0 {
		goto e
	}
	h = f
	d = k
	i = g
f:
	I = m.G1
	q = 0
	if base.B2i32(I == q)|base.B2i32(l == q) != 0 {
		goto g
	}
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
	f = w
	k = x
	g = y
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
	l = F
	goto d
e:
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	n = 2380
	if l3 == 76 {
		goto k
	}
	o = 2381
l:
	if l3 == 2 {
		goto m
	}
	p = o
n:
	h = p
	d = c
	i = c + 12
	goto f
k:
	o = n
	goto l
m:
	p = n
	goto n
g:
	m.StepsLeft = b - 1
	J = Fn4148(m, h, d, i)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto j
	}
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	m.StepsLeft = b
	return N
}
func Fn4464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aG, aH, aI, aJ, aK, U, aL, aM, k, e, aN, aO, aP, aQ, aR int32
	var aS, aT, z, aU, aV, aW, V, W, aX, X, Y, aY, aZ, a0, a1, a2 int32
	var A, a3, a4, a5, q, l, B, a6, a7, a8, a9, ba, bb, bc, r, bd int32
	var Z, be, bf, f, bg, aa, s, bh, bi, ab, bj, g, bk, C, bl, bm int32
	var bn, bo, D, E, F, G, bp, bq, br, bs, bt, bu, H, bv, bw, bx int32
	var ac, by, I, bz, t, bA, ad, ae, af, ag, J, bB, n, bC, bD, bE int32
	var bF, bG, h, bH, bI, bJ, bK, bL, bM, o, u, v, ah, ai, aj, bN int32
	var bO, bP, bQ, bR, bS, bT, K, bU, bV, w, ak, al, bW, bX, bY, p int32
	var x, i, bZ, am, L, b0, b1, c, b2, b3, N, d, O, y, P, b4 int32
	var an, Q, R, S, b5, ao, ap, aq, ar, as, b6, at, b7, b8, au, av int32
	var aw, ax, ay, b9, ca, cb, cc, cd, ce, j, cf, cg, ch, az, aA, ci int32
	var aB, cj, aC, aD, aE, ck, cl, cm, cn, co, cp, aF, cq, cr, cs int32
	T = 0
	aG = m.G1
	if aG == 2 {
		goto i
	}
	k = l0
	e = l1
j:
	aN = m.G1
	if aN == 2 {
		goto k
	}
	z = T
l:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	V = base.B2i32(uint32(e) <= uint32(aW))
n:
	if V != 0 {
		goto o
	}
	W = 1
p:
	if W != 0 {
		goto q
	}
	t = k
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	J = e
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	aB = t
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	k = aL
	e = aM
	goto j
d:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aE
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aC
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	m.StepsLeft = b
	return 0
k:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	z = aT
	goto l
m:
	V = T
	goto n
o:
	W = aU
	goto p
q:
	aX = m.G1
	X = 0
	if base.B2i32(aX == X)|base.B2i32(z == X) != 0 {
		goto x
	}
	I = k
y:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	t = I
	goto r
x:
	Y = 0
	aY = m.G1
	if aY == 2 {
		goto A
	}
	q = k
	l = e
	B = Y
B:
	a6 = m.G1
	if a6 == 2 {
		goto C
	}
	r = Y
D:
	bd = m.G1
	Z = 0
	if base.B2i32(bd == Z)|base.B2i32(r == Z) != 0 {
		goto E
	}
	f = q
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
	s = B
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 1) != 0 {
		goto I
	}
	g = l
J:
	bk = m.G1
	if bk == 0 {
		goto K
	}
	C = s
L:
	bl = m.G1
	if bl == 0 {
		goto M
	}
N:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
a:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		aC = k
		aD = e
		aE = 0
		goto d
	}
	I = ac
	goto y
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q = a3
	l = a5
	B = a4
	goto B
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = G
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	ac = 0
	goto e
C:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	r = bc
	goto D
E:
	m.StepsLeft = b - 1
	be = Fn4466(m, q, 1140850688, 16)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		D = q
		E = l
		F = B
		G = 0
		goto b
	}
	f = be
	goto F
G:
	aa = f + 12
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	s = aa
	goto H
I:
	m.StepsLeft = b - 1
	bi = Fn4957(m, f, 67108864, l, 0)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bj = m.G1
	if bj == ab {
		D = f
		E = l
		F = s
		G = ab
		goto b
	}
	g = bi
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	C = base.B2i32(g == 0)
	goto L
M:
	if C != 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4467(m, f, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		D = f
		E = g
		F = C
		G = 2
		goto b
	}
	goto a
P:
	ac = f
	goto e
z:
	m.StepsLeft = b
	return I
s:
	ad = 4
	ae = e << 2
	if uint32(ae) <= uint32(ad) {
		goto Q
	}
	af = ae
R:
	if 126 <= uint32(e) {
		goto S
	}
	ag = af + 12
T:
	J = ag
	goto t
Q:
	af = ad
	goto R
S:
	ag = 16
	goto T
u:
	n = 0
	bC = m.G1
	if bC == 2 {
		goto U
	}
	o = t
	u = n
	v = J
	ah = n
	ai = n
	aj = n
V:
	bN = m.G1
	if bN == 2 {
		goto W
	}
	K = n
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	p = ah
	x = ai
	i = aj
Z:
	bZ = m.G1
	am = 0
	if base.B2i32(bZ == am)|base.B2i32(K == am) != 0 {
		goto aa
	}
	c = v
ab:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if c&3 != 0 {
		O = p
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&31 != 26 {
		O = d
		goto c
	}
	if d&127002 == 53274 {
		O = d
		goto c
	}
	if u&268435456 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d & -131078
	Q = N
	R = d
	S = i
f:
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	ao = Q
	ap = R
	aq = S
	ar = base.B2i32(b5&64 == 0)
ae:
	if ar != 0 {
		goto af
	}
	as = 1
ag:
	if as != 0 {
		goto ah
	}
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = 1
	ci = m.G1
	if ci == aA {
		aC = t
		aD = J
		aE = aA
		goto d
	}
	aB = az
	goto v
U:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = bH
	u = bM
	v = bI
	ah = bJ
	ai = bK
	aj = bL
	goto V
h:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ay
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ax
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 24
	az = 0
	goto g
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	K = bT
	goto X
Y:
	bV = m.G0
	w = bV - 16
	m.G0 = w
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	al = 12
	bW = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+al)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	p = bY
	x = w
	i = w + al
	goto Z
aa:
	L = 1
	m.StepsLeft = b - 1
	b0 = Fn4460(m, p, o, L, L, v, i)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == L {
		au = o
		av = v
		aw = p
		ax = i
		ay = 0
		goto h
	}
	c = b0
	goto ab
ac:
	ao = o
	ap = p
	aq = i
	ar = o
	goto ae
c:
	y = int32(uint32(N-12) >> 2)
	P = 127
	b4 = base.B2i32(uint32(y) < uint32(P))
	if uint32(y) < uint32(P) {
		goto ak
	}
	an = P
al:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u&-66584577 | an<<19
	Q = y
	R = O
	S = b4
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = d | 131072
	Q = N
	R = d
	S = i
	goto f
ak:
	an = y
	goto al
af:
	as = b2
	goto ag
ah:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(K == 1) != 0 {
		goto am
	}
an:
	goto ai
am:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	b7 = m.G1
	if b7 == at {
		au = ao
		av = c
		aw = ap
		ax = aq
		ay = at
		goto h
	}
	goto an
aj:
	m.G0 = x + 16
	az = c
	goto g
w:
	m.StepsLeft = b
	return aB
}
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ai, aj, ak, al, am, i, an, ao, ap, aq, ar, B, C, r, N int32
	var O, as, at, au, av, aw, ax, ay, P, az, aA, D, Q, aB, aC, aD int32
	var E, F, aE, R, G, aF, aG, aH, aI, aJ, j, aK, aL, aM, aN, aO int32
	var e, d, f, c, S, aP, aQ, aR, aS, aT, aU, aV, k, aW, T, H int32
	var l, aX, s, aY, n, aZ, U, V, W, a0, a1, o, a2, a3, g, h int32
	var a4, X, a5, Y, a6, t, a7, u, a8, Z, a9, ba, I, bb, aa, ab int32
	var J, ac, bc, ad, ae, af, ag, bd, be, K, bf, bg, bh, v, w, x int32
	var y, z, bi, bj, bk, bl, bm, bn, p, bo, bp, bq, L, br, ah, bs int32
	var bt, bu, bv, bw, bx, by, q, bz, bA, bB int32
	A = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	B = l0
	C = l1
	r = l2
	N = A
	O = A
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	P = A
g:
	az = m.G1
	if az == 0 {
		goto h
	}
	E = N
	F = O
i:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(P == R) != 0 {
		goto j
	}
	ah = r
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = an
	C = ao
	r = ap
	N = ar
	O = aq
	goto e
m:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = E
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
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
	P = ay
	goto g
h:
	aA = m.G0
	D = aA - 16
	m.G0 = D
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	aB = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	E = aD
	F = D
	goto i
j:
	G = 0
	aF = m.G1
	if aF == 2 {
		goto n
	}
	e = E
	d = B
	f = C
	c = r
	S = G
o:
	aP = m.G1
	if aP == 2 {
		goto p
	}
	k = G
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	H = G
	l = S
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	n = l
u:
	aZ = m.G1
	U = 0
	if base.B2i32(aZ == U)|base.B2i32(k == U) != 0 {
		goto v
	}
	o = c
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	g = o
	h = n
b:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	t = g
z:
	a7 = m.G1
	if a7 != 0 {
		goto A
	}
	u = t + 20
B:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	I = d
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
F:
	aa = u
	ab = I
	J = t
	ac = h
G:
	bc = m.G1
	if bc == 0 {
		goto H
	}
	ad = aa
	ae = ab
	af = J
	ag = ac
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	K = ad
K:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	br = m.G1
	if br == 1 {
		goto m
	}
	ah = L
	goto k
n:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = aK
	d = aL
	f = aM
	c = aN
	S = aO
	goto o
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = z
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = y
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	L = 0
	goto c
p:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	k = aV
	goto q
r:
	T = *(*int32)(unsafe.Add(a, uint32(c+60)))
	H = T
	l = base.B2i32(T&2 == 0)
	goto s
t:
	if l != 0 {
		g = c
		h = l
		goto b
	}
	if H&5 == 0 {
		ad = e
		ae = d
		af = c
		ag = l
		goto I
	}
	s = f + 20
	if 512 < uint32(s) {
		g = c
		h = s
		goto b
	}
	if H&4 == 0 {
		goto O
	}
P:
	n = s
	goto u
O:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(aY-1) < 4294967294 {
		g = c
		h = s
		goto b
	}
	goto P
v:
	V = 1
	W = 0
	m.StepsLeft = b - 1
	a0 = Fn4471(m, e, d, V, W, c, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == V {
		v = e
		w = d
		x = c
		y = n
		z = W
		goto a
	}
	o = a0
	goto w
x:
	a3 = base.B2i32(f == 0)
	if f == 0 {
		aa = a3
		ab = d
		J = o
		ac = n
		goto G
	}
	base.MemoryFill(m, o+20, int32(0), f)
	L = o
	goto c
y:
	X = 0
	m.StepsLeft = b - 1
	a5 = Fn4471(m, e, d, X, X, g, 24)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a6 = m.G1
	if a6 == Y {
		v = e
		w = d
		x = g
		y = h
		z = Y
		goto a
	}
	t = a5
	goto z
A:
	u = e
	goto B
C:
	Z = 1
	m.StepsLeft = b - 1
	a9 = Fn4475(m, Z, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == Z {
		v = u
		w = d
		x = t
		y = h
		z = 2
		goto a
	}
	I = a9
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	goto F
H:
	L = J
	goto c
J:
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	K = be
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, K, 16780235, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		v = K
		w = ae
		x = af
		y = ag
		z = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = F + 16
	m.StepsLeft = b
	return ah
}
func Fn4478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, n, o, p, f, q, g, r, s, t, h, d, i, u, v int32
	var w, j, x, k, l, y, b int32
	var z, A int64
	e = 1
	if l1 == 0 {
		b = e
		goto a
	}
	if l1&3 != 0 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if o == l0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if p&128 == 0 {
		b = e
		goto a
	}
b:
	f = 0
	z = *(*int64)(unsafe.Add(a, uint32(c+8)))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	g = base.I32_wrap_i64(int64(uint64(z*base.I64_extend_i32_u(l1-q)) >> 48))
	r = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(g)>>3)&8188+316)))
	if int32(uint32(r)>>(uint(g)%32))&1 == f {
		b = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+776))))
	if s != 1 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t&32 != 0 {
		b = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+780)))
	d = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	i = d + 28
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = u | 2
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+776))) = uint8(w)
	j = 1
	A = *(*int64)(unsafe.Add(a, uint32(d+8)))
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = base.I32_wrap_i64(int64(uint64(A*base.I64_extend_i32_u(h-x)) >> 48))
	l = d + int32(uint32(k)>>3)&8188 + 1084
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(y) | int64(j<<(uint(k)%32)))
	b = j
a:
	return b
c:
	return 1
}
func Fn4490(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, r, i, k, j, l, s, d, t, e, u, v, n, w, x, y int32
	var z, o, A, p, B, f, g, C, D, E, F, G, h, H, I, q int32
	var J, b int32
	var K int64
	c = 0
	r = m.G0
	i = r - 16
	m.G0 = i
	if l0 == c {
		b = c
		goto a
	}
	if l0&3 != 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	if k == 0 {
		goto d
	}
	d = k
e:
	if d != 0 {
		goto f
	}
g:
	e = d
b:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if u == 1 {
		goto h
	}
i:
	if e == 0 {
		goto j
	}
	o = e + 328
k:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	p = A
l:
	f = p
m:
	g = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if C == g {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == f {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if F&128 == 0 {
		b = g
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(f+1340)))
	if G == 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+28))))
	if H&1 == 0 {
		b = g
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(h+8)))
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	q = base.I32_wrap_i64(int64(uint64(K*base.I64_extend_i32_u(l0-I)) >> 48))
	J = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(q)>>3)&8188+316)))
	b = int32(uint32(J^-1)>>(uint(q)%32)) & 1
a:
	m.G0 = i + 16
	return b
n:
	B = *(*int32)(unsafe.Add(a, uint32(d+328)))
	f = B
	goto m
d:
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		e = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if l == 0 {
		e = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = s
	goto e
f:
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	if t == 0 {
		goto n
	}
	goto g
h:
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	n = v + 616
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != 0 {
		o = n
		goto k
	}
	goto i
j:
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	y = *(*int32)(unsafe.Add(a, uint32(x+32)))
	z = *(*int32)(unsafe.Add(a, uint32(y+328)))
	p = z
	goto l
}
func Fn4549(m *base.Module, l0 int32) {
	a := m.M
	var e, u, f, h, g, i, v, c, w, d, x, y, j, z, A, B int32
	var C, k, D, l, E, n, b, F, G, H, o, p, q, r, I, s int32
	var t int32
	var J int64
	e = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	if h == e {
		goto d
	}
	c = h
e:
	if c != 0 {
		goto f
	}
g:
	d = c
b:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if x == 1 {
		goto h
	}
i:
	if d == 0 {
		goto j
	}
	k = d + 328
k:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D
l:
	n = l
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if F != 0 {
		goto n
	}
c:
	J = *(*int64)(unsafe.Add(a, uint32(b+8)))
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = base.I32_wrap_i64(int64(uint64(J*base.I64_extend_i32_u(l0-H)) >> 48))
	p = int32(1) << (uint(o) % 32)
	q = b + int32(uint32(o)>>3)&8188 + 1596
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if p&r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r & int32(int64(p)^int64(int32(-1)))
	I = *(*int32)(unsafe.Add(a, uint32(b+36)))
	s = I + 512
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = t - 1
a:
	m.G0 = f + 16
	return
o:
	E = *(*int32)(unsafe.Add(a, uint32(c+328)))
	n = E
	goto m
d:
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if i == 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+12)))
	c = v
	goto e
f:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	if w == 0 {
		goto o
	}
	goto g
h:
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	j = y + 616
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z != 0 {
		k = j
		goto k
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	B = *(*int32)(unsafe.Add(a, uint32(A+32)))
	C = *(*int32)(unsafe.Add(a, uint32(B+328)))
	l = C
	goto l
n:
	G = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if G != n {
		goto a
	}
	goto c
	goto c
}
func Fn4732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, v, w, x, y, c, z, A, B, C, D, h, i, e, j int32
	var o, E, F, G, H, I, J, K, p, L, f, N, O, P, k, l int32
	var Q, q, R, S, g, r, T, s, t, U, V, W, X, Y, Z, aa int32
	var d, ab, ac, ad int32
	n = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	h = l0
	i = l1
	e = l2
	j = l3
	o = n
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	p = n
d:
	L = m.G1
	if L != 0 {
		goto e
	}
	f = 1
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	k = e
	l = j
h:
	Q = m.G1
	q = 0
	if base.B2i32(Q == q)|base.B2i32(p == q) != 0 {
		goto i
	}
	g = f
j:
	if g != 0 {
		goto k
	}
	r = 3
l:
	T = m.G1
	if T != 0 {
		goto m
	}
	s = r
n:
	t = s
o:
	U = m.G1
	if U == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 20
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = z
	i = A
	e = B
	j = C
	o = D
	goto b
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 20
	m.StepsLeft = b
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = K
	goto d
e:
	f = o
	goto f
g:
	if j != 0 {
		t = f
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	k = P
	l = O
	goto h
i:
	m.StepsLeft = b - 1
	R = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, h, i, l)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	g = R
	goto j
k:
	r = g
	goto l
m:
	s = g
	goto n
p:
	m.StepsLeft = b
	return t
}
func Fn4740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, ah, y, ai, aj, s, i, ak, al, am, an, ao, ap int32
	var aq, z, ar, A, as, j, B, k, at, C, l, au, av, aw, ax, ay int32
	var d, az, aA, aB, aC, aD, aE, e, n, o, D, E, F, aF, aG, aH int32
	var aI, aJ, aK, aL, t, aM, aN, p, G, H, aO, aP, aQ, q, h, u int32
	var aR, I, J, aS, aT, c, aU, aV, K, f, v, r, w, aW, L, N int32
	var O, P, aX, Q, R, S, T, U, aY, V, aZ, a0, W, X, Y, Z int32
	var aa, a1, a2, a3, a4, a5, a6, g, a7, a8, a9, ab, ba, x, bb, bc int32
	var bd, be, bf, bg, bh, ac, bi, bj, bk int32
	ad = m.G1
	if ad == 2 {
		goto e
	}
	s = l0
	i = l1
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	z = 0
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	k = i
j:
	at = m.G1
	C = 0
	if base.B2i32(at == C)|base.B2i32(z == C) != 0 {
		goto k
	}
	x = k
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = ai
	i = aj
	goto f
n:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = s
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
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
	z = aq
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A&32768 == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(i+28)))
	j = as
p:
	if 4 < uint32(j) {
		goto b
	}
	if uint32(j) <= 2 {
		goto b
	}
	B = j<<3 + 20
q:
	k = B
	goto j
b:
	B = 40
	goto q
o:
	j = int32(uint32(A)>>16) & 15
	goto p
k:
	l = 0
	au = m.G1
	if au == 2 {
		goto r
	}
	e = s
	n = 8
	o = k
	D = l
	E = l
	F = l
s:
	aF = m.G1
	if aF == 2 {
		goto t
	}
	t = l
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	q = D
	h = E
	u = F
w:
	aR = m.G1
	I = 0
	if base.B2i32(aR == I)|base.B2i32(t == I) != 0 {
		goto x
	}
	c = o
y:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if c&3 != 0 {
		v = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		v = f
		goto a
	}
	if f&127002 == 53274 {
		v = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	N = f
	O = K
	P = h
A:
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	Q = N
	R = O
	S = P
	T = base.B2i32(aX&64 == 0)
B:
	if T != 0 {
		goto C
	}
	U = 1
D:
	if U != 0 {
		goto E
	}
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		goto n
	}
	x = ab
	goto l
r:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = az
	n = aE
	o = aA
	D = aB
	E = aC
	F = aD
	goto s
d:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aa
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 24
	ab = 0
	goto c
t:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	t = aL
	goto u
v:
	aN = m.G0
	p = aN - 16
	m.G0 = p
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = G
	H = 12
	aO = *(*int32)(unsafe.Add(a, uint32(G+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+H)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+328)))
	q = p
	h = aQ
	u = p + H
	goto w
x:
	J = 1
	m.StepsLeft = b - 1
	aS = Fn4460(m, h, e, n, J, o, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == J {
		W = e
		X = n
		Y = o
		Z = h
		aa = 0
		goto d
	}
	c = aS
	goto y
z:
	Q = e
	R = n
	S = h
	T = e
	goto B
a:
	r = int32(uint32(K-12) >> 2)
	w = 127
	aW = base.B2i32(uint32(r) < uint32(w))
	if uint32(r) < uint32(w) {
		goto H
	}
	L = w
I:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = L<<19 | 1610612736
	N = v
	O = r
	P = aW
	goto A
H:
	L = r
	goto I
C:
	U = aU
	goto D
E:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(t == 1) != 0 {
		goto J
	}
K:
	goto F
J:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aZ = m.G1
	if aZ == V {
		W = Q
		X = R
		Y = c
		Z = S
		aa = V
		goto d
	}
	goto K
G:
	m.G0 = q + 16
	ab = c
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(x+12))) = 2
	m.StepsLeft = b
	return x
}
func Fn4744(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, ay, az, aA, aB, aC, W, aD, aE, i, X, aF, aG, aH, aI, aJ int32
	var aK, aL, P, aM, Y, v, Z, aN, w, aO, aa, x, aP, aQ, aR, aS int32
	var aT, j, aU, aV, aW, aX, aY, g, k, ab, ac, ad, aZ, a0, a1, a2 int32
	var a3, a4, a5, l, a6, a7, a8, a9, ae, y, c, z, Q, ba, af, bb int32
	var bc, d, bd, n, be, bf, ag, bg, bh, ah, R, bi, bj, bk, A, bl int32
	var bm, bn, B, C, D, E, bo, bp, bq, br, bs, bt, o, bu, bv, bw int32
	var ai, bx, S, by, p, aj, bz, bA, T, bB, F, bC, bD, bE, bF, bG int32
	var q, bH, bI, bJ, bK, bL, h, r, ak, al, am, bM, bN, bO, bP, bQ int32
	var bR, bS, s, bT, bU, bV, bW, an, G, e, H, U, bX, ao, bY, bZ int32
	var f, b0, t, b1, b2, ap, b3, b4, aq, V, b5, b6, b7, I, b8, b9 int32
	var ca, J, K, L, N, cb, cc, cd, ce, cf, cg, u, ch, ci, cj, ar int32
	var as, ck, at, cl, au, av, aw, cm, cn, co, cp, cq, cr, ax, cs, ct int32
	var cu int32
	O = 0
	ay = m.G1
	if ay == 2 {
		goto j
	}
	i = l0
	X = O
k:
	aF = m.G1
	if aF == 2 {
		goto l
	}
	P = O
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	v = X
	Z = O
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	w = v
q:
	aO = m.G1
	aa = 0
	if base.B2i32(aO == aa)|base.B2i32(P == aa) != 0 {
		goto r
	}
	S = i
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	p = S
	aj = w
u:
	bz = m.G1
	if bz == 0 {
		goto v
	}
	T = aj
w:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(P == 1) != 0 {
		goto x
	}
	at = p
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 8
	aC = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i = aD
	X = aE
	goto k
e:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aw
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = au
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	m.StepsLeft = b
	return 0
l:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	v = Y
	Z = Y & 32768
	goto o
p:
	if Z != 0 {
		p = i
		aj = v
		goto u
	}
	w = int32(uint32(v)>>16) & 15
	goto q
r:
	x = 0
	aP = m.G1
	if aP == 2 {
		goto A
	}
	g = i
	k = w
	ab = x
	ac = x
	ad = x
B:
	aZ = m.G1
	if aZ == 2 {
		goto C
	}
	l = x
D:
	a6 = m.G1
	if a6 == 0 {
		goto E
	}
	y = k
	c = ab
	z = ac
	Q = ad
F:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(l == af) != 0 {
		goto G
	}
	d = y
H:
	bd = m.G1
	if bd == 0 {
		goto I
	}
	n = z
J:
	be = m.G1
	if be == 0 {
		goto K
	}
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto M
	}
c:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	R = c
O:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(l == 2) != 0 {
		goto P
	}
	A = R
Q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G1
	if bx == 1 {
		au = i
		av = w
		aw = 0
		goto e
	}
	S = ai
	goto s
A:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = aU
	k = aY
	ab = aV
	ac = aW
	ad = aX
	goto B
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = E
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = Q
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
	ai = 0
	goto f
C:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto D
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	a8 = Fn6057(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if 4 < uint32(k) {
		goto g
	}
	if uint32(k) <= 2 {
		goto g
	}
	ae = k<<3 + 20
U:
	y = ae
	c = a9
	z = a7&16384 | 8
	Q = a8
	goto F
g:
	ae = 40
	goto U
G:
	m.StepsLeft = b - 1
	bb = Fn4463(m, Q, z, y)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = y
		C = c
		D = z
		E = 0
		goto a
	}
	d = bb
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	n = base.B2i32(c == 0)
	goto J
K:
	if n != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		B = d
		C = c
		D = n
		E = ag
		goto a
	}
	goto c
N:
	ah = d + 16
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	R = ah
	goto O
P:
	m.StepsLeft = b - 1
	bj = Fn4746(m, d, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		B = d
		C = R
		D = n
		E = 2
		goto a
	}
	A = bj
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8509(m, A, g)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		B = d
		C = A
		D = n
		E = 3
		goto a
	}
	goto S
T:
	ai = A
	goto f
t:
	m.StepsLeft = b
	return S
v:
	bA = *(*int32)(unsafe.Add(a, uint32(p+28)))
	T = bA
	goto w
x:
	F = 0
	bC = m.G1
	if bC == 2 {
		goto V
	}
	h = p
	r = T
	ak = F
	al = F
	am = F
W:
	bM = m.G1
	if bM == 2 {
		goto X
	}
	s = F
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	G = r
	e = ak
	H = al
	U = am
aa:
	bX = m.G1
	ao = 0
	if base.B2i32(bX == ao)|base.B2i32(s == ao) != 0 {
		goto ab
	}
	f = G
ac:
	b0 = m.G1
	if b0 == 0 {
		goto ad
	}
	t = H
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(s == 1) != 0 {
		goto ah
	}
d:
	b4 = m.G1
	if b4 == 0 {
		goto ai
	}
	V = e
aj:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 2) != 0 {
		goto ak
	}
	I = V
al:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(s == 3) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = 1
	ck = m.G1
	if ck == as {
		au = p
		av = T
		aw = as
		goto e
	}
	at = ar
	goto y
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = bH
	r = bL
	ak = bI
	al = bJ
	am = bK
	goto W
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = N
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = U
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	ar = 0
	goto h
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	s = bS
	goto Y
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bV = Fn6057(m, h)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if 4 < uint32(r) {
		goto i
	}
	if uint32(r) <= 2 {
		goto i
	}
	an = r<<3 + 20
ap:
	G = an
	e = bW
	H = bU&16384 | 8
	U = bV
	goto aa
i:
	an = 40
	goto ap
ab:
	m.StepsLeft = b - 1
	bY = Fn4463(m, U, H, G)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		J = G
		K = e
		L = H
		N = 0
		goto b
	}
	f = bY
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e
	t = base.B2i32(e == 0)
	goto ae
af:
	if t != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4467(m, f, e)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b3 = m.G1
	if b3 == ap {
		J = f
		K = e
		L = t
		N = ap
		goto b
	}
	goto d
ai:
	aq = f + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	V = aq
	goto aj
ak:
	m.StepsLeft = b - 1
	b6 = Fn4746(m, f, h)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		J = f
		K = V
		L = t
		N = 2
		goto b
	}
	I = b6
	goto al
am:
	m.StepsLeft = b - 1
	Fn8509(m, I, h)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		J = f
		K = I
		L = t
		N = 3
		goto b
	}
	goto an
ao:
	ar = I
	goto h
z:
	m.StepsLeft = b
	return at
}
func Fn4769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, v, w, x, d, y, z, A, B, i, j, n, o, C int32
	var D, E, F, G, H, I, p, J, K, c, e, f, k, L, q, N int32
	var O, r, P, Q, l, s, R, S, T, U, V, W, g, X, Y, Z int32
	h = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	i = l0
	j = l1
	n = h
	o = h
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	p = h
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	e = j
	f = n
	k = o
f:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	r = e
h:
	P = m.G1
	if P == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = y
	j = z
	n = A
	o = B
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
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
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
	p = I
	goto d
e:
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = c + 12
	f = c
	k = c + 8
	goto f
g:
	m.StepsLeft = b - 1
	N = Fn4767(m, i, e, k)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	r = N
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + 16
	if r != 0 {
		goto k
	}
	l = 10
l:
	if l == 10 {
		goto m
	}
	s = l
n:
	m.StepsLeft = b
	return s
k:
	l = Q
	goto l
m:
	s = 2
	goto n
}
func Fn4795(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ah, ai, aj, ak, al, A, am, an, B, s, ao, ap, aq, ar, as int32
	var at, au, t, av, aw, j, ax, C, k, ay, az, aA, aB, aC, e, aD int32
	var aE, aF, aG, aH, aI, f, l, n, D, E, F, aJ, aK, aL, aM, aN int32
	var aO, aP, u, aQ, aR, o, G, H, aS, aT, aU, p, i, v, aV, I int32
	var J, aW, aX, d, aY, aZ, K, g, w, q, x, a0, L, N, O, P int32
	var a1, Q, R, S, T, U, a2, V, a3, a4, W, X, Y, Z, aa, a5 int32
	var a6, a7, a8, a9, ba, h, bb, bc, bd, ab, be, c, bf, bg, y, bh int32
	var bi, ac, bj, bk, bl, bm, z, bn, bo, ad, ae, af, bp, bq, br, bs int32
	var bt, bu, ag, bv, bw, bx int32
	_ = bi
	r = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	B = r
	s = r
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	t = r
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	j = B
j:
	ax = m.G1
	C = 0
	if base.B2i32(ax == C)|base.B2i32(t == C) != 0 {
		goto k
	}
	c = j
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	y = s
n:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(t == 1) != 0 {
		goto o
	}
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = am
	s = an
	goto f
b:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = af
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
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
	t = au
	goto h
i:
	aw = *(*int32)(unsafe.Add(a, _consts[18]))
	j = aw
	goto j
k:
	k = 0
	ay = m.G1
	if ay == 2 {
		goto r
	}
	f = j
	l = 8
	n = 40
	D = k
	E = k
	F = k
s:
	aJ = m.G1
	if aJ == 2 {
		goto t
	}
	u = k
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	p = D
	i = E
	v = F
w:
	aV = m.G1
	I = 0
	if base.B2i32(aV == I)|base.B2i32(u == I) != 0 {
		goto x
	}
	d = n
y:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d&3 != 0 {
		w = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&31 != 26 {
		w = g
		goto a
	}
	if g&127002 == 53274 {
		w = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -131078
	N = g
	O = K
	P = i
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	Q = N
	R = O
	S = P
	T = base.B2i32(a1&64 == 0)
B:
	if T != 0 {
		goto C
	}
	U = 1
D:
	if U != 0 {
		goto E
	}
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		ad = j
		ae = s
		af = 0
		goto b
	}
	c = ab
	goto l
r:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aD
	l = aI
	n = aE
	D = aF
	E = aG
	F = aH
	goto s
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	ab = 0
	goto c
t:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	u = aP
	goto u
v:
	aR = m.G0
	o = aR - 16
	m.G0 = o
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	H = 12
	aS = *(*int32)(unsafe.Add(a, uint32(G+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+H)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	p = o
	i = aU
	v = o + H
	goto w
x:
	J = 1
	m.StepsLeft = b - 1
	aW = Fn4460(m, i, f, l, J, n, v)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == J {
		W = f
		X = l
		Y = n
		Z = i
		aa = 0
		goto d
	}
	d = aW
	goto y
z:
	Q = f
	R = l
	S = i
	T = f
	goto B
a:
	q = int32(uint32(K-12) >> 2)
	x = 127
	a0 = base.B2i32(uint32(q) < uint32(x))
	if uint32(q) < uint32(x) {
		goto H
	}
	L = x
I:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = L<<19 | 1610612736
	N = w
	O = q
	P = a0
	goto A
H:
	L = q
	goto I
C:
	U = aY
	goto D
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(u == 1) != 0 {
		goto J
	}
K:
	goto F
J:
	m.StepsLeft = b - 1
	Fn4461(m, d)
	a = m.M
	b = m.StepsLeft
	V = 1
	a3 = m.G1
	if a3 == V {
		W = Q
		X = R
		Y = d
		Z = S
		aa = V
		goto d
	}
	goto K
G:
	m.G0 = p + 16
	ab = d
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg | 16777216
	y = c + 16
	goto n
o:
	m.StepsLeft = b - 1
	bi = Fn7450(m, y, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bj = m.G1
	if bj == ac {
		ad = c
		ae = y
		af = ac
		goto b
	}
	goto p
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl | 32768
	bm = m.G0
	z = bm - 16
	m.G0 = z
	bn = *(*int32)(unsafe.Add(a, _consts[14]))
	if bn == 0 {
		goto L
	}
M:
	m.G0 = z + 16
	m.StepsLeft = b
	return c
L:
	bo = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bo
	goto M
}
func Fn4822(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, R, S, T, U, w, V, W, e, x, X, Y, Z, aa, ab int32
	var ac, ad, l, ae, af, y, n, z, ag, ah, f, ai, aj, o, A, ak int32
	var B, al, am, g, an, C, h, ao, D, i, ap, aq, ar, as, at, c int32
	var au, av, aw, ax, ay, az, j, p, q, r, s, E, aA, aB, aC, aD int32
	var aE, aF, aG, F, aH, aI, t, aJ, G, aK, aL, H, aM, aN, aO, aP int32
	var aQ, aR, aS, d, aT, aU, aV, I, aW, u, aX, k, J, aY, K, aZ int32
	var a0, L, N, O, a1, a2, a3, a4, a5, a6, P, a7, a8, a9 int32
	v = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	x = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	f = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	h = f
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	k = u
	J = h
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = V
	x = W
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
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
	y = 16
	n = af - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ah = Fn8588(m, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	f = base.B2i32(ah != 0)
	goto h
i:
	if f != 0 {
		k = e
		J = f
		goto n
	}
	aj = m.G0
	o = aj - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, ak)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = o + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	an = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = an
u:
	h = C
	goto j
r:
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+32)))
	g = am
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	ap = m.G1
	if ap == 2 {
		goto v
	}
	j = e
	p = h
	q = i
	r = i
	s = 2622
	E = i
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	F = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	t = E
A:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		L = e
		N = h
		O = 0
		goto a
	}
	u = I
	goto l
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = au
	p = av
	q = aw
	r = ax
	s = ay
	E = az
	goto w
E:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	I = 0
	goto b
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto y
z:
	m.StepsLeft = b - 1
	aI = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto E
	}
	H = aK
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	Fn4734(m, k, 2748, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aZ = m.G1
	if aZ == K {
		L = k
		N = J
		O = K
		goto a
	}
	goto p
q:
	m.StepsLeft = b
	return k
}
func Fn4823(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, R, S, T, U, w, V, W, e, x, X, Y, Z, aa, ab int32
	var ac, ad, l, ae, af, y, n, z, ag, ah, f, ai, aj, o, A, ak int32
	var B, al, am, g, an, C, h, ao, D, i, ap, aq, ar, as, at, c int32
	var au, av, aw, ax, ay, az, j, p, q, r, s, E, aA, aB, aC, aD int32
	var aE, aF, aG, F, aH, aI, t, aJ, G, aK, aL, H, aM, aN, aO, aP int32
	var aQ, aR, aS, d, aT, aU, aV, I, aW, u, aX, k, J, aY, K, aZ int32
	var a0, L, N, O, a1, a2, a3, a4, a5, a6, P, a7, a8, a9 int32
	v = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	x = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	f = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	h = f
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	k = u
	J = h
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = V
	x = W
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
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
	y = 16
	n = af - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ah = Fn8588(m, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	f = base.B2i32(ah != 0)
	goto h
i:
	if f != 0 {
		k = e
		J = f
		goto n
	}
	aj = m.G0
	o = aj - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, ak)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = o + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	an = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = an
u:
	h = C
	goto j
r:
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+32)))
	g = am
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	ap = m.G1
	if ap == 2 {
		goto v
	}
	j = e
	p = h
	q = i
	r = i
	s = 2622
	E = i
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	F = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	t = E
A:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		L = e
		N = h
		O = 0
		goto a
	}
	u = I
	goto l
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = au
	p = av
	q = aw
	r = ax
	s = ay
	E = az
	goto w
E:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	I = 0
	goto b
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto y
z:
	m.StepsLeft = b - 1
	aI = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto E
	}
	H = aK
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	Fn4734(m, k, 2749, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aZ = m.G1
	if aZ == K {
		L = k
		N = J
		O = K
		goto a
	}
	goto p
q:
	m.StepsLeft = b
	return k
}
func Fn4866(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, R, S, T, U, w, V, W, e, x, X, Y, Z, aa, ab int32
	var ac, ad, k, ae, af, y, l, z, ag, ah, f, ai, aj, n, A, ak int32
	var B, al, am, g, an, C, h, ao, D, i, ap, aq, ar, as, at, c int32
	var au, av, aw, ax, ay, az, j, o, p, q, r, E, aA, aB, aC, aD int32
	var aE, aF, aG, F, aH, aI, s, aJ, G, aK, aL, H, aM, aN, aO, aP int32
	var aQ, aR, aS, d, aT, aU, aV, I, aW, t, aX, u, J, aY, aZ, K int32
	var a0, a1, a2, L, N, O, a3, a4, a5, a6, a7, a8, P, a9, ba, bb int32
	_ = aZ
	v = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	x = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	k = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	f = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	h = f
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(k == D) != 0 {
		goto k
	}
	t = e
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	u = t
	J = h
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(k == 1) != 0 {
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
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = V
	x = W
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	k = ad
	goto f
g:
	af = m.G0
	y = 16
	l = af - y
	m.G0 = l
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ah = Fn8588(m, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + y
	f = base.B2i32(ah != 0)
	goto h
i:
	if f != 0 {
		u = e
		J = f
		goto n
	}
	aj = m.G0
	n = aj - 16
	m.G0 = n
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, ak)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = n + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	an = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = an
u:
	h = C
	goto j
r:
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+32)))
	g = am
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	ap = m.G1
	if ap == 2 {
		goto v
	}
	j = e
	o = h
	p = i
	q = i
	r = 2770
	E = i
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	F = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	s = E
A:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		L = e
		N = h
		O = 0
		goto a
	}
	t = I
	goto l
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = au
	o = av
	p = aw
	q = ax
	r = ay
	E = az
	goto w
E:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	I = 0
	goto b
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto y
z:
	m.StepsLeft = b - 1
	aI = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	s = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = Fn3843(m, j, o, p, q, r, s)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto E
	}
	H = aK
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return t
o:
	m.StepsLeft = b - 1
	aZ = Fn4872(m, u)
	a = m.M
	b = m.StepsLeft
	K = 1
	a0 = m.G1
	if a0 == K {
		L = u
		N = J
		O = K
		goto a
	}
	goto p
q:
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b
	return a2
}
func Fn4867(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, R, S, T, U, w, V, W, e, x, X, Y, Z, aa, ab int32
	var ac, ad, k, ae, af, y, l, z, ag, ah, f, ai, aj, n, A, ak int32
	var B, al, am, g, an, C, h, ao, D, i, ap, aq, ar, as, at, c int32
	var au, av, aw, ax, ay, az, j, o, p, q, r, E, aA, aB, aC, aD int32
	var aE, aF, aG, F, aH, aI, s, aJ, G, aK, aL, H, aM, aN, aO, aP int32
	var aQ, aR, aS, d, aT, aU, aV, I, aW, t, aX, u, J, aY, aZ, K int32
	var a0, a1, a2, L, N, O, a3, a4, a5, a6, a7, a8, P, a9, ba, bb int32
	_ = aZ
	v = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	x = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	k = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	f = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	h = f
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(k == D) != 0 {
		goto k
	}
	t = e
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	u = t
	J = h
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(k == 1) != 0 {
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
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = V
	x = W
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = O
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	k = ad
	goto f
g:
	af = m.G0
	y = 16
	l = af - y
	m.G0 = l
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ah = Fn8588(m, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + y
	f = base.B2i32(ah != 0)
	goto h
i:
	if f != 0 {
		u = e
		J = f
		goto n
	}
	aj = m.G0
	n = aj - 16
	m.G0 = n
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, ak)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = n + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	an = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = an
u:
	h = C
	goto j
r:
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+32)))
	g = am
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	ap = m.G1
	if ap == 2 {
		goto v
	}
	j = e
	o = h
	p = i
	q = i
	r = 2770
	E = i
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	F = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	s = E
A:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		L = e
		N = h
		O = 0
		goto a
	}
	t = I
	goto l
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = au
	o = av
	p = aw
	q = ax
	r = ay
	E = az
	goto w
E:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	I = 0
	goto b
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto y
z:
	m.StepsLeft = b - 1
	aI = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	s = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = Fn3843(m, j, o, p, q, r, s)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto E
	}
	H = aK
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return t
o:
	m.StepsLeft = b - 1
	aZ = Fn4874(m, u)
	a = m.M
	b = m.StepsLeft
	K = 1
	a0 = m.G1
	if a0 == K {
		L = u
		N = J
		O = K
		goto a
	}
	goto p
q:
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b
	return a2
}
func Fn4884(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, X, Y, Z, aa, ab, u, ac, ad, v, w, ae, af, ag, ah, ai int32
	var aj, ak, x, al, am, y, an, c, l, ao, n, ap, z, d, aq, ar int32
	var as, at, au, e, av, aw, ax, ay, f, A, B, C, az, aA, aB, aC int32
	var aD, aE, aF, D, aG, aH, o, E, F, G, H, I, aI, g, aJ, J int32
	var h, K, i, aK, L, aL, N, O, P, Q, R, aM, p, q, aN, S int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, j, aW, aX, aY, aZ, a0, a1, r int32
	var T, U, a2, a3, k, a4, a5, s, a6, V, a7, a8, a9, ba, bb, bc int32
	var bd, W, be, bf, bg int32
	t = 0
	X = m.G1
	if X == 2 {
		goto f
	}
	v = l0
	w = t
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	x = t
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	c = v
	l = w
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	n = l
m:
	ap = m.G1
	z = 0
	if base.B2i32(ap == z)|base.B2i32(x == z) != 0 {
		goto n
	}
a:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = ac
	w = ad
	goto g
p:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = n
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 8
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
	x = ak
	goto i
j:
	am = m.G0
	y = am - 16
	m.G0 = y
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	c = y
	l = an
	goto k
l:
	if l != 0 {
		goto a
	}
	n = c + 12
	goto m
n:
	d = 0
	aq = m.G1
	if aq == 2 {
		goto q
	}
	f = n
	A = d
	B = d
	C = d
r:
	az = m.G1
	if az == 2 {
		goto s
	}
	D = d
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	J = d
	h = A
	K = B
	i = C
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	q = K
x:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(D == S) != 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
c:
	aZ = m.G1
	if aZ == 1 {
		goto p
	}
	goto a
q:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = av
	A = ay
	B = aw
	C = ax
	goto r
A:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	goto c
s:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	D = aF
	goto t
u:
	aH = m.G0
	o = aH - 16
	m.G0 = o
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	if F != 0 {
		g = F
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if I == H {
		g = H
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I+12)))
	g = aI
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(E+44)))
	J = base.B2i32(g != aJ)
	h = o
	K = g
	i = E
	goto v
w:
	if J == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	if O != 0 {
		p = O
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if R == Q {
		p = Q
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R+12)))
	p = aM
e:
	q = p
	goto x
B:
	L = i + 48
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aL + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	goto b
y:
	m.StepsLeft = b - 1
	Fn9086(m, q, i, f)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		goto A
	}
	goto b
z:
	m.G0 = h + 16
	goto c
o:
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	r = a1
	T = -1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = T + 2
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a2 != 0 {
		r = r + 4
		T = U
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a3 == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
D:
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	a4 = *(*int32)(unsafe.Add(a, uint32(k+184)))
	a5 = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if a4 == a5 {
	}
	s = k + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	V = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(c+12))) = V
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a7 == 0 {
		goto F
	}
G:
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = 0
	goto G
}
func Fn4885(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Y, Z, aa, ab, ac, u, ad, ae, v, w, af, ag, ah, ai, aj int32
	var ak, al, x, am, an, y, ao, c, n, ap, aq, ar, e, as, z, d int32
	var at, au, av, aw, ax, f, ay, az, aA, aB, g, A, B, C, aC, aD int32
	var aE, aF, aG, aH, aI, D, aJ, aK, o, E, F, G, H, I, aL, h int32
	var aM, J, i, K, j, aN, L, aO, N, O, P, Q, R, aP, p, q int32
	var aQ, S, aR, aS, aT, aU, aV, aW, aX, aY, k, aZ, a0, a1, a2, a3 int32
	var a4, T, a5, l, a6, a7, r, a8, U, a9, V, s, ba, W, bb, bc int32
	var bd, be, bf, bg, X, bh, bi, bj int32
	t = 0
	Y = m.G1
	if Y == 2 {
		goto f
	}
	v = l0
	w = t
g:
	af = m.G1
	if af == 2 {
		goto h
	}
	x = t
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	c = v
	n = w
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	e = n
m:
	as = m.G1
	z = 0
	if base.B2i32(as == z)|base.B2i32(x == z) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	V = e
q:
	s = V
a:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 8
	ac = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = ad
	w = ae
	goto g
s:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(X))) = c
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = e
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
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
	x = al
	goto i
j:
	an = m.G0
	y = an - 16
	m.G0 = y
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	c = y
	n = base.B2i32(ao == 0)
	goto k
l:
	if n != 0 {
		e = c + 12
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	s = ar
	goto a
n:
	d = 0
	at = m.G1
	if at == 2 {
		goto t
	}
	g = e
	A = d
	B = d
	C = d
u:
	aC = m.G1
	if aC == 2 {
		goto v
	}
	D = d
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	J = d
	i = A
	K = B
	j = C
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	q = K
A:
	aQ = m.G1
	S = 0
	if base.B2i32(aQ == S)|base.B2i32(D == S) != 0 {
		goto B
	}
b:
	aS = m.G1
	if aS == 0 {
		goto C
	}
c:
	a2 = m.G1
	if a2 == 1 {
		goto s
	}
	goto o
t:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ay
	A = aB
	B = az
	C = aA
	goto u
D:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	goto c
v:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	D = aI
	goto w
x:
	aK = m.G0
	o = aK - 16
	m.G0 = o
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	if F != 0 {
		h = F
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if I == H {
		h = H
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I+12)))
	h = aL
d:
	aM = *(*int32)(unsafe.Add(a, uint32(E+44)))
	J = base.B2i32(h != aM)
	i = o
	K = h
	j = E
	goto y
z:
	if J == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	if O != 0 {
		p = O
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if R == Q {
		p = Q
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(R+12)))
	p = aP
e:
	q = p
	goto A
E:
	L = j + 48
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aO + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	goto b
B:
	m.StepsLeft = b - 1
	Fn9086(m, q, j, g)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		goto D
	}
	goto b
C:
	m.G0 = i + 16
	goto c
p:
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a5 != 0 {
		s = T
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	a6 = *(*int32)(unsafe.Add(a, uint32(l+184)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if a6 == a7 {
	}
	r = l + 48
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	U = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	*(*int32)(unsafe.Add(a, uint32(c+12))) = U
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 == 0 {
		goto F
	}
G:
	V = T
	goto q
F:
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
	goto G
r:
	m.G0 = c + 16
	if s != 0 {
		goto H
	}
	W = 6
I:
	m.StepsLeft = b
	return W
H:
	W = 0
	goto I
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, c, z, A, B, C, l, h, d, i, D, E int32
	var F, G, H, I, J, j, K, n, L, e, o, N, p, k, O, P int32
	var Q, R, f, S, T, q, U, r, V, s, t, W, X, Y, Z, aa int32
	var ab, g, ac, ad, ae int32
	u = m.G1
	if u == 2 {
		goto b
	}
	l = l0
	h = l1
	d = l2
	i = l3
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = 0
e:
	K = m.G1
	n = 1
	L = m.G1
	if L != 0 {
		goto f
	}
	e = base.B2i32(d == n)
g:
	if e != 0 {
		goto h
	}
	o = n
i:
	if o != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	f = e
m:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
	r = f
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
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = z
	h = A
	d = B
	i = C
	goto c
a:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 16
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
	j = J
	goto e
f:
	e = l
	goto g
h:
	o = K
	goto i
j:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(j == p) != 0 {
		goto q
	}
r:
	P = m.G1
	if P == 0 {
		goto s
	}
	goto k
q:
	k = 1
	m.StepsLeft = b - 1
	Fn8601(m, d, k, k)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == k {
		s = e
		t = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	f = R
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn4760(m, h, f)
	a = m.M
	b = m.StepsLeft
	q = 1
	U = m.G1
	if U == q {
		s = f
		t = q
		goto a
	}
	r = T
	goto o
p:
	m.StepsLeft = b
	return r
}
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, F, G, H, I, J, e, K, L, N, O, c, k, d, q, P int32
	var Q, R, S, T, U, V, l, W, X, f, Y, r, Z, aa, n, ab int32
	var o, ac, s, ad, ae, af, ag, ah, t, ai, aj, g, u, ak, al, am int32
	var an, ao, ap, aq, v, ar, as, h, i, at, w, au, av, x, aw, ax int32
	var ay, az, aA, aB, aC, y, aD, aE, aF, z, A, aG, B, aH, C, D int32
	var E, aI, aJ, aK, aL, aM, aN, j, aO, aP, aQ int32
	p = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	k = l1
	d = l2
	q = p
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	l = p
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	f = q
h:
	Y = m.G1
	r = 0
	if base.B2i32(Y == r)|base.B2i32(l == r) != 0 {
		goto i
	}
	n = f
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	o = d
l:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	B = c
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 16
	J = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = K
	k = O
	d = L
	q = N
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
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
	l = V
	goto f
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	f = X
	goto h
i:
	m.StepsLeft = b - 1
	Z = Fn3123(m, f, c)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		C = d
		D = f
		E = 0
		goto a
	}
	n = Z
	goto j
k:
	if n&-3 != 0 {
		o = d + 4
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	s = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	g = k
	u = s
q:
	ak = m.G1
	if ak == 2 {
		goto r
	}
	v = s
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	i = u
u:
	at = m.G1
	w = 0
	if base.B2i32(at == w)|base.B2i32(v == w) != 0 {
		goto v
	}
	x = g
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aG = m.G1
	if aG == A {
		C = o
		D = n
		E = A
		goto a
	}
	B = z
	goto n
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = ai
	u = aj
	goto q
y:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	z = 0
	goto b
r:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto s
t:
	as = m.G0
	h = as - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	i = h
	goto u
v:
	m.StepsLeft = b - 1
	au = Fn3065(m, 2, i)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto y
	}
	x = au
	goto w
x:
	m.G0 = i + 16
	z = x
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	m.StepsLeft = b
	return 1
}
func Fn4920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, F, G, H, I, J, d, K, L, N, O, e, f, c, q, P int32
	var Q, R, S, T, U, V, l, W, X, g, Y, r, Z, aa, n, ab int32
	var o, ac, s, ad, ae, af, ag, ah, t, ai, aj, h, u, ak, al, am int32
	var an, ao, ap, aq, v, ar, as, i, j, at, w, au, av, x, aw, ax int32
	var ay, az, aA, aB, aC, y, aD, aE, aF, z, A, aG, B, aH, C, D int32
	var E, aI, aJ, aK, aL, aM, aN, k, aO, aP, aQ int32
	p = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	e = l0
	f = l1
	c = l2
	q = p
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	l = p
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	g = q
h:
	Y = m.G1
	r = 0
	if base.B2i32(Y == r)|base.B2i32(l == r) != 0 {
		goto i
	}
	n = g
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	o = c
l:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	B = e
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 16
	J = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = K
	f = O
	c = L
	q = N
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 16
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
	l = V
	goto f
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	g = X
	goto h
i:
	m.StepsLeft = b - 1
	Z = Fn3123(m, g, f)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		C = c
		D = g
		E = 0
		goto a
	}
	n = Z
	goto j
k:
	if n&-3 != 0 {
		o = c + 4
		goto l
	}
	m.StepsLeft = b
	return 0
m:
	s = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	h = f
	u = s
q:
	ak = m.G1
	if ak == 2 {
		goto r
	}
	v = s
s:
	ar = m.G1
	if ar == 0 {
		goto t
	}
	j = u
u:
	at = m.G1
	w = 0
	if base.B2i32(at == w)|base.B2i32(v == w) != 0 {
		goto v
	}
	x = h
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aG = m.G1
	if aG == A {
		C = o
		D = n
		E = A
		goto a
	}
	B = z
	goto n
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = ai
	u = aj
	goto q
y:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	z = 0
	goto b
r:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	v = aq
	goto s
t:
	as = m.G0
	i = as - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = i
	goto u
v:
	m.StepsLeft = b - 1
	au = Fn3065(m, 2, j)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		goto y
	}
	x = au
	goto w
x:
	m.G0 = j + 16
	z = x
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	m.StepsLeft = b
	return 1
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, c, z, A, B, C, g, h, d, e, D, E int32
	var F, G, H, I, J, i, K, L, N, O, k, l, P, Q, R, S int32
	var T, U, V, n, W, X, Y, Z, aa, ab, ac, o, ad, ae, j, af int32
	var p, q, ag, ah, ai, aj, ak, al, am, r, an, ao, ap, aq, ar, as int32
	var at, au, s, av, aw, t, ax, ay, az, aA, aB, aC, f, aD, aE, aF int32
	u = m.G1
	if u == 2 {
		goto c
	}
	g = l0
	h = l1
	d = l2
	e = l3
d:
	D = m.G1
	if D == 2 {
		goto e
	}
	i = 0
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	O = m.G1
	k = 0
	if base.B2i32(O == k)|base.B2i32(i == k) != 0 {
		goto i
	}
j:
	at = m.G1
	if at == 0 {
		goto k
	}
a:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = z
	h = A
	d = B
	e = C
	goto d
b:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = t
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 16
	m.StepsLeft = b
	return 0
e:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = J
	goto f
g:
	if e != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < 33554432 {
		goto a
	}
	goto h
i:
	l = 0
	P = m.G1
	if P == 2 {
		goto o
	}
	n = l
p:
	W = m.G1
	if W == 2 {
		goto q
	}
	o = l
r:
	ad = m.G1
	if ad == 0 {
		goto s
	}
	j = n
t:
	af = m.G1
	p = 0
	if base.B2i32(af == p)|base.B2i32(o == p) != 0 {
		goto u
	}
v:
	ah = m.G1
	if ah == 0 {
		goto w
	}
x:
	as = m.G1
	if as == 1 {
		t = 0
		goto b
	}
	goto j
o:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	n = V
	goto p
y:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = q
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + r
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = j
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + r
	goto x
q:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac
	goto r
s:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	j = ae
	goto t
u:
	q = 0
	m.StepsLeft = b - 1
	Fn3993(m, j, 16841683, q)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn4947(m, g, h, d, e)
	a = m.M
	b = m.StepsLeft
	s = 1
	av = m.G1
	if av == s {
		t = s
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return 0
}
func Fn4954(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ah, ai, aj, ak, al, k, am, an, ao, ap, t, u, v, w, aq int32
	var ar, as, at, au, av, aw, x, ax, D, h, ay, az, aA, aB, aC, d int32
	var aD, aE, aF, aG, aH, aI, e, l, n, E, F, G, aJ, aK, aL, aM int32
	var aN, aO, aP, y, aQ, aR, o, H, I, aS, aT, aU, p, i, z, aV int32
	var J, K, aW, aX, c, aY, aZ, L, f, A, q, B, a0, N, O, P int32
	var Q, a1, R, S, T, U, V, a2, W, a3, a4, X, Y, Z, aa, ab int32
	var a5, a6, a7, a8, a9, ba, g, bb, bc, bd, ac, be, j, bf, C, bg int32
	var bh, ad, bi, bj, ae, af, ag, bk, bl, bm, bn, bo, bp, r, bq, br int32
	var bs int32
	_ = bh
	s = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	t = l0
	u = s
	v = s
	w = 17969988
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	x = s
h:
	ax = m.G1
	D = 0
	if base.B2i32(ax == D)|base.B2i32(x == D) != 0 {
		goto i
	}
	j = u
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	C = v
l:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(x == 1) != 0 {
		goto m
	}
n:
	bj = m.G1
	if bj == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = am
	u = ap
	v = an
	w = ao
	goto f
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ag
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	m.StepsLeft = b
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	x = aw
	goto h
i:
	h = 0
	ay = m.G1
	if ay == 2 {
		goto p
	}
	e = h
	l = 61466
	n = 28
	E = h
	F = h
	G = h
q:
	aJ = m.G1
	if aJ == 2 {
		goto r
	}
	y = h
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	p = E
	i = F
	z = G
u:
	aV = m.G1
	J = 0
	if base.B2i32(aV == J)|base.B2i32(y == J) != 0 {
		goto v
	}
	c = n
w:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c&3 != 0 {
		A = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f&31 != 26 {
		A = f
		goto a
	}
	if f&127002 == 53274 {
		A = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f & -131078
	O = f
	P = L
	Q = i
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	R = O
	S = P
	T = Q
	U = base.B2i32(a1&64 == 0)
z:
	if U != 0 {
		goto A
	}
	V = 1
B:
	if V != 0 {
		goto C
	}
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		ae = u
		af = v
		ag = 0
		goto b
	}
	j = ac
	goto j
p:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 24
	aC = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aD
	l = aI
	n = aE
	E = aF
	F = aG
	G = aH
	goto q
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ab
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	ac = 0
	goto c
r:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	y = aP
	goto s
t:
	aR = m.G0
	o = aR - 16
	m.G0 = o
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	I = 12
	aS = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+I)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+328)))
	p = o
	i = aU
	z = o + I
	goto u
v:
	K = 1
	m.StepsLeft = b - 1
	aW = Fn4460(m, i, e, l, K, n, z)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == K {
		X = e
		Y = l
		Z = n
		aa = i
		ab = 0
		goto d
	}
	c = aW
	goto w
x:
	R = e
	S = l
	T = i
	U = e
	goto z
a:
	q = int32(uint32(L-12) >> 2)
	B = 127
	a0 = base.B2i32(uint32(q) < uint32(B))
	if uint32(q) < uint32(B) {
		goto F
	}
	N = B
G:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = N<<19 | 1610612736
	O = A
	P = q
	Q = a0
	goto y
F:
	N = q
	goto G
A:
	V = aY
	goto B
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto H
	}
I:
	goto D
H:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	a3 = m.G1
	if a3 == W {
		X = R
		Y = S
		Z = c
		aa = T
		ab = W
		goto d
	}
	goto I
E:
	m.G0 = p + 16
	ac = c
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 0
	C = j + 4
	goto l
m:
	m.StepsLeft = b - 1
	bh = Fn7450(m, C, w, t)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bi = m.G1
	if bi == ad {
		ae = j
		af = C
		ag = ad
		goto b
	}
	goto n
o:
	m.StepsLeft = b
	return j
}
func Fn5010(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, C, D, E, F, G, H, I, c, J, K, L, N, O, P, Q int32
	var d, R, p, S, q, T, U, e, V, r, s, W, X, f, Y, g int32
	var Z, aa, ab, ac, ad, t, ae, af, u, v, ag, ah, ai, aj, ak, al int32
	var am, w, an, ao, h, x, i, j, ap, y, aq, ar, as, at, au, av int32
	var aw, ax, z, ay, az, aA, A, aB, aC, aD, k, aE, aF, aG, l, n int32
	var aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, aQ int32
	o = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	c = l0
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	d = o
f:
	R = m.G1
	if R != 0 {
		goto g
	}
	p = base.B2i32(c == 0)
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	e = c
j:
	V = m.G1
	r = 0
	if base.B2i32(V == r)|base.B2i32(d == r) != 0 {
		goto k
	}
l:
	X = m.G1
	if X == 0 {
		goto m
	}
	f = e
n:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	k = f
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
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
	c = I
	goto d
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + B
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + B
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
	p = o
	goto h
i:
	if p != 0 {
		U = *(*int32)(unsafe.Add(a, _consts[27]))
		e = U
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	T = base.B2i32(q < 0)
	if q < 0 {
		f = T
		goto n
	}
	m.StepsLeft = b
	return
k:
	s = 0
	m.StepsLeft = b - 1
	Fn3993(m, e, 16848498, s)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		l = e
		n = s
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g = 0
	Z = m.G1
	if Z == 2 {
		goto v
	}
	u = g
	v = g
w:
	ag = m.G1
	if ag == 2 {
		goto x
	}
	w = g
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	i = u
	j = v
A:
	ap = m.G1
	y = 0
	if base.B2i32(ap == y)|base.B2i32(w == y) != 0 {
		goto B
	}
C:
	ar = m.G1
	if ar == 0 {
		goto D
	}
b:
	A = 1
	aB = m.G1
	if aB == A {
		l = f
		n = A
		goto a
	}
	goto p
v:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = af
	v = ae
	goto w
E:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 8
	goto b
x:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = am
	goto y
z:
	ao = m.G0
	h = ao - 16
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	i = x
	j = h
	goto A
B:
	m.StepsLeft = b - 1
	Fn8087(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto E
	}
	goto C
D:
	m.G0 = j + 16
	goto b
q:
	aD = *(*int32)(unsafe.Add(a, _consts[27]))
	k = aD
	goto r
s:
	m.StepsLeft = b - 1
	Fn3993(m, k, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		l = k
		n = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, U, V, W, X, Y, f, Z, aa, ab, ac, g, k, h, z, ad int32
	var ae, af, ag, ah, ai, aj, l, ak, al, A, n, B, am, an, o, ao int32
	var C, ap, aq, c, ar, as, D, p, E, at, au, q, av, F, aw, r int32
	var ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, s, t, u, i int32
	var G, H, aI, aJ, aK, aL, aM, aN, aO, I, aP, aQ, v, J, w, x int32
	var aR, K, aS, aT, L, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2, a3 int32
	var N, O, a4, P, Q, a5, R, S, T, a6, a7, a8, a9, ba, bb, j int32
	var bc, bd, be int32
	y = 0
	U = m.G1
	if U == 2 {
		goto c
	}
	g = l0
	k = l1
	h = l2
	z = y
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	l = y
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	o = z
h:
	ao = m.G1
	C = 0
	if base.B2i32(ao == C)|base.B2i32(l == C) != 0 {
		goto i
	}
	c = h
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	q = g
l:
	av = m.G1
	if q != 0 {
		goto m
	}
	F = 1
n:
	if F != 0 {
		goto o
	}
	Q = c
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = Z
	k = ac
	h = aa
	z = ab
	goto d
a:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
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
	al = m.G0
	A = 16
	n = al - A
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	m.StepsLeft = b - 1
	an = Fn8587(m, am)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + A
	o = base.B2i32(an != 0)
	goto h
i:
	m.StepsLeft = b - 1
	ap = Fn6086(m, g, k, h, o)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		R = g
		S = h
		T = 0
		goto a
	}
	c = ap
	goto j
k:
	as = m.G0
	D = 16
	p = as - D
	m.G0 = p
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	at = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	au = Fn8588(m, at)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + D
	q = base.B2i32(base.B2i32(au != 0) == 0)
	goto l
m:
	F = av
	goto n
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	P = c
s:
	Q = P
	goto p
r:
	r = 0
	ax = m.G1
	if ax == 2 {
		goto t
	}
	s = 380
	t = c
	u = 2986
	i = c
	G = r
	H = r
u:
	aI = m.G1
	if aI == 2 {
		goto v
	}
	I = r
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	w = G
	x = H
y:
	aR = m.G1
	K = 0
	if base.B2i32(aR == K)|base.B2i32(I == K) != 0 {
		goto z
	}
	L = i
A:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 1
	a4 = m.G1
	if a4 == O {
		R = q
		S = c
		T = O
		goto a
	}
	P = N
	goto s
t:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aC
	t = aD
	u = aE
	i = aF
	G = aH
	H = aG
	goto u
C:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	N = 0
	goto b
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = aO
	goto w
x:
	aQ = m.G0
	v = aQ - 16
	m.G0 = v
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	w = J
	x = v
	goto y
z:
	m.StepsLeft = b - 1
	aS = Fn4149(m, w, s, t, u, i)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		goto C
	}
	L = aS
	goto A
B:
	m.G0 = x + 16
	N = L
	goto b
q:
	m.StepsLeft = b
	return Q
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, w, x, y, z, g, A, B, C, c, d, e, D, E, F int32
	var G, H, I, J, h, K, l, L, n, o, N, p, O, P, i, Q int32
	var q, R, S, f, T, U, r, V, s, W, t, u, X, Y, Z, aa int32
	var ab, ac, j, ad, ae, af int32
	k = 0
	v = m.G1
	if v == 2 {
		goto b
	}
	c = l0
	d = l1
	e = l2
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	h = k
e:
	K = m.G1
	l = 1
	L = m.G1
	if L != 0 {
		goto f
	}
	n = base.B2i32(c == l)
g:
	if n != 0 {
		goto h
	}
	o = l
i:
	if o != 0 {
		goto j
	}
	q = c
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	f = q
m:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	s = f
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
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 12
	z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = A
	d = B
	e = C
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 12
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
	h = J
	goto e
f:
	n = k
	goto g
h:
	o = K
	goto i
j:
	N = m.G1
	p = 0
	if base.B2i32(N == p)|base.B2i32(h == p) != 0 {
		goto q
	}
	i = c
r:
	Q = m.G1
	if Q == 0 {
		goto s
	}
	q = i
	goto k
q:
	m.StepsLeft = b - 1
	O = Fn5081(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		t = c
		u = 0
		goto a
	}
	i = O
	goto r
s:
	m.StepsLeft = b
	return i
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	f = S
	goto m
n:
	m.StepsLeft = b - 1
	U = Fn5266(m, e, f, 0)
	a = m.M
	b = m.StepsLeft
	r = 1
	V = m.G1
	if V == r {
		t = f
		u = r
		goto a
	}
	s = U
	goto o
p:
	m.StepsLeft = b
	return s
}
func Fn5225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, R, S, T, U, V, s, W, X, h, t, Y, Z, aa, ab, ac int32
	var ad, ae, i, af, u, ag, ah, c, e, ai, aj, v, f, ak, al, am int32
	var an, ao, j, ap, aq, ar, g, k, w, as, at, au, av, aw, ax, ay int32
	var x, az, aA, l, aB, y, z, aC, aD, A, aE, aF, aG, aH, aI, aJ int32
	var aK, n, aL, aM, aN, B, aO, o, aP, p, aQ, C, aR, aS, aT, aU int32
	var aV, D, aW, aX, d, E, aY, aZ, a0, a1, a2, a3, a4, F, a5, a6 int32
	var q, a7, G, a8, a9, H, ba, bb, bc, bd, be, bf, bg, I, bh, bi int32
	var bj, J, K, bk, L, N, bl, O, P, bm, bn, bo, bp, bq, br, Q int32
	var bs, bt, bu int32
	r = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	h = l0
	t = r
e:
	Y = m.G1
	if Y == 2 {
		goto f
	}
	i = r
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	c = h
	e = t
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
k:
	aj = m.G1
	v = 0
	if base.B2i32(aj == v)|base.B2i32(i == v) != 0 {
		goto l
	}
	o = c
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	p = o
o:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	L = e
q:
	N = L
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	X = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = W
	t = X
	goto e
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = P
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = e
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	m.StepsLeft = b
	return 0
f:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	goto g
h:
	u = 20
	ag = *(*int32)(unsafe.Add(a, uint32(h+u)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+u)))
	c = ah
	e = 2
	goto i
j:
	switch c {
	case 0:
		N = e
		goto r
	default:
		p = c
		goto o
	case 2:
	}
	goto k
l:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto t
	}
	g = f
	k = f
	w = f
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	x = f
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	l = w
y:
	aB = m.G1
	y = 0
	if base.B2i32(aB == y)|base.B2i32(x == y) != 0 {
		goto z
	}
	A = g
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		O = c
		P = 0
		goto a
	}
	o = B
	goto m
t:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = ap
	k = aq
	w = ar
	goto u
C:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = z
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	B = 0
	goto b
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	x = ay
	goto w
x:
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	l = aA
	goto y
z:
	z = 0
	m.StepsLeft = b - 1
	aC = Fn7552(m, l, g, k, z)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto C
	}
	A = aC
	goto A
B:
	B = A
	goto b
n:
	m.StepsLeft = b
	return o
p:
	C = 0
	aR = m.G1
	if aR == 2 {
		goto D
	}
	d = p
	E = C
E:
	aY = m.G1
	if aY == 2 {
		goto F
	}
	F = C
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	q = E
I:
	a7 = m.G1
	G = 0
	if base.B2i32(a7 == G)|base.B2i32(F == G) != 0 {
		goto J
	}
	H = d
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = 1
	bk = m.G1
	if bk == K {
		O = p
		P = K
		goto a
	}
	L = J
	goto q
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 8
	aV = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = aW
	E = aX
	goto E
M:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	J = 0
	goto c
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	F = a4
	goto G
H:
	m.StepsLeft = b - 1
	a6 = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	q = a6
	goto I
J:
	m.StepsLeft = b - 1
	a8 = Fn7557(m, q, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto M
	}
	H = a8
	goto K
L:
	J = H
	goto c
s:
	m.StepsLeft = b
	return N
}
func Fn5233(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, r, V, W, s, h, X, Y, Z, aa, ab, ac int32
	var ad, i, ae, af, t, ag, ah, c, e, ai, aj, u, f, ak, al, am int32
	var an, ao, j, ap, aq, ar, g, k, v, as, at, au, av, aw, ax, ay int32
	var w, az, aA, l, aB, x, y, aC, aD, z, aE, aF, aG, aH, aI, aJ int32
	var aK, n, aL, aM, aN, A, aO, o, aP, p, aQ, B, aR, aS, aT, aU int32
	var aV, C, aW, aX, d, D, aY, aZ, a0, a1, a2, a3, a4, E, a5, a6 int32
	var q, a7, F, a8, a9, G, ba, bb, bc, bd, be, bf, bg, H, bh, bi int32
	var bj, I, J, bk, K, L, bl, N, O, bm, bn, bo, bp, bq, br, P int32
	var bs, bt, bu int32
	Q = m.G1
	if Q == 2 {
		goto d
	}
	s = l0
	h = l1
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	i = 0
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	c = s
	e = h
i:
	ai = m.G1
	if ai == 0 {
		goto j
	}
k:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(i == u) != 0 {
		goto l
	}
	o = c
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	p = o
o:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	K = p
q:
	L = K
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = V
	h = W
	goto e
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = O
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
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
	i = ad
	goto g
h:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	t = 20
	ag = *(*int32)(unsafe.Add(a, uint32(af+t)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+t)))
	c = 2
	e = ah
	goto i
j:
	switch e {
	case 0:
		L = c
		goto r
	default:
		p = c
		goto o
	case 2:
	}
	goto k
l:
	f = 0
	ak = m.G1
	if ak == 2 {
		goto t
	}
	g = f
	k = f
	v = f
u:
	as = m.G1
	if as == 2 {
		goto v
	}
	w = f
w:
	az = m.G1
	if az == 0 {
		goto x
	}
	l = v
y:
	aB = m.G1
	x = 0
	if base.B2i32(aB == x)|base.B2i32(w == x) != 0 {
		goto z
	}
	z = g
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aO = m.G1
	if aO == 1 {
		N = c
		O = 0
		goto a
	}
	o = A
	goto m
t:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 12
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g = ap
	k = aq
	v = ar
	goto u
C:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = y
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 12
	A = 0
	goto b
v:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = ay
	goto w
x:
	aA = *(*int32)(unsafe.Add(a, _consts[24]))
	l = aA
	goto y
z:
	y = 0
	m.StepsLeft = b - 1
	aC = Fn7552(m, l, g, k, y)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		goto C
	}
	z = aC
	goto A
B:
	A = z
	goto b
n:
	m.StepsLeft = b
	return o
p:
	B = 0
	aR = m.G1
	if aR == 2 {
		goto D
	}
	d = e
	D = B
E:
	aY = m.G1
	if aY == 2 {
		goto F
	}
	E = B
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
	q = D
I:
	a7 = m.G1
	F = 0
	if base.B2i32(a7 == F)|base.B2i32(E == F) != 0 {
		goto J
	}
	G = d
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = 1
	bk = m.G1
	if bk == J {
		N = p
		O = J
		goto a
	}
	K = I
	goto q
D:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 8
	aV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d = aW
	D = aX
	goto E
M:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	I = 0
	goto c
F:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	E = a4
	goto G
H:
	m.StepsLeft = b - 1
	a6 = Fn6057(m, d)
	a = m.M
	b = m.StepsLeft
	q = a6
	goto I
J:
	m.StepsLeft = b - 1
	a8 = Fn7557(m, q, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto M
	}
	G = a8
	goto K
L:
	I = G
	goto c
s:
	m.StepsLeft = b
	return L
}
func Fn5260(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, d, z, A, B, C, c, l, n, o, D int32
	var E, F, G, H, I, J, p, K, L, N, O, q, g, h, i, j int32
	var P, r, Q, R, s, S, T, U, V, W, X, Y, e, Z, aa, ab int32
	var ac, t, ad, k int64
	f = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	l = f
	n = f
	o = f
	t = 0
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	p = f
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	g = c
	h = l
	i = n
	j = o
	k = t
f:
	P = m.G1
	r = 0
	if base.B2i32(P == r)|base.B2i32(p == r) != 0 {
		goto g
	}
	s = g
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
	ac = *(*int64)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = z
	l = C
	n = A
	o = B
	t = ac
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
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = b
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	q = c + 16
	ad = *(*int64)(unsafe.Add(a, uint32(q)))
	g = q
	h = O
	i = L
	j = N
	k = ad
	goto f
g:
	m.StepsLeft = b - 1
	Q = Fn9703(m, i, j, h, k)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	s = Q
	goto h
i:
	m.StepsLeft = b
	return s
}
func Fn5302(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, w, x, y, d, z, A, B, C, c, l, n, o, D int32
	var E, F, G, H, I, J, p, K, L, N, O, q, g, h, i, j int32
	var P, r, Q, R, s, S, T, U, V, W, X, Y, e, Z, aa, ab int32
	var ac, t, ad, k int64
	f = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	c = l0
	l = f
	n = f
	o = f
	t = 0
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	p = f
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	g = c
	h = l
	i = n
	j = o
	k = t
f:
	P = m.G1
	r = 0
	if base.B2i32(P == r)|base.B2i32(p == r) != 0 {
		goto g
	}
	s = g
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
	ac = *(*int64)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = z
	l = C
	n = A
	o = B
	t = ac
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
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = b
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	q = c + 16
	ad = *(*int64)(unsafe.Add(a, uint32(q)))
	g = q
	h = O
	i = L
	j = N
	k = ad
	goto f
g:
	m.StepsLeft = b - 1
	Q = Fn9702(m, i, j, h, k)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	s = Q
	goto h
i:
	m.StepsLeft = b
	return s
}
func Fn5305(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, S, T, U, V, W, g, X, Y, Z, aa, ab, e, B, C, D int32
	var E, ac, ad, ae, af, ag, ah, ai, F, aj, G, ak, al, am, an, j int32
	var H, ao, I, ap, aq, J, ar, as, at, k, l, n, o, p, au, K int32
	var i, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, q int32
	var r, s, t, u, L, N, O, aI, aJ, aK, aL, aM, aN, aO, P, aP int32
	var aQ, v, w, aR, aS, Q, x, y, z, A, aT, R, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, d, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, h, be, bf, bg int32
	_ = aU
	f = 0
	S = m.G1
	if S == 2 {
		goto b
	}
	e = l0
	B = f
	C = f
	D = f
	E = f
c:
	ac = m.G1
	if ac == 2 {
		goto d
	}
	F = f
e:
	aj = m.G1
	if aj == 0 {
		goto f
	}
	k = e
	l = B
	n = C
	o = D
	p = E
g:
	au = m.G1
	K = 0
	if base.B2i32(au == K)|base.B2i32(F == K) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = X
	B = ab
	C = Y
	D = Z
	E = aa
	goto c
k:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	m.StepsLeft = b
	return 0
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = ai
	goto e
f:
	G = 8
	ak = *(*int32)(unsafe.Add(a, uint32(e+G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	an = m.G0
	j = an - 16
	m.G0 = j
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	ao = *(*int32)(unsafe.Add(a, uint32(H+G)))
	m.StepsLeft = b - 1
	I = Fn8605(m, ao)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		goto l
	}
	J = 0
m:
	m.G0 = j + 16
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	k = at
	l = as
	n = am
	o = J
	p = ar
	goto g
l:
	ap = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	J = aq
	goto m
h:
	i = 0
	av = m.G1
	if av == 2 {
		goto n
	}
	q = n
	r = o
	s = p
	t = l
	u = k
	L = i
	N = i
	O = i
o:
	aI = m.G1
	if aI == 2 {
		goto p
	}
	P = i
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	x = u
	y = L
	z = N
	A = O
s:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(P == R) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a6 = m.G1
	if a6 == 1 {
		goto k
	}
	goto i
n:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 32
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = aA
	r = aB
	s = aC
	t = aD
	u = aE
	L = aH
	N = aF
	O = aG
	goto o
w:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
	goto a
p:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	P = aO
	goto q
r:
	aQ = m.G0
	v = aQ - 16
	m.G0 = v
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	aR = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	if u != 0 {
		goto x
	}
	Q = 0
y:
	x = Q
	y = aS
	z = v
	A = w
	goto s
x:
	Q = 3
	goto y
t:
	m.StepsLeft = b - 1
	aU = Fn8768(m, A, q, r, s, t, x, y)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto w
	}
	goto u
v:
	m.G0 = z + 16
	goto a
j:
	m.StepsLeft = b
	return 2
}
func Fn5370(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, x, y, b, z, A, B, C, D, E, F int32
	var e, G, f, H, I, l, n, o, g, J, p, K, L, N, q, O int32
	var h, P, d, Q, R, S, i, j, T, U, V, W, X, r, Y, Z int32
	var aa, ab, ac int32
	k = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	b = l0
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	e = k
f:
	G = m.G1
	if G != 0 {
		goto g
	}
	f = base.B2i32(b == 0)
h:
	H = m.G1
	I = m.G1
	if I != 0 {
		goto i
	}
	if f != 0 {
		d = b
		goto a
	}
	if b&3 != 0 {
		d = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&2048 != 0 {
		d = b
		goto a
	}
	n = base.B2i32(l&16415 != 16389)
j:
	if n != 0 {
		goto k
	}
	o = 1
l:
	g = 0
	J = m.G1
	if base.B2i32(J == g)|base.B2i32(e == g) != 0 {
		goto m
	}
	p = g
n:
	if p != 0 {
		goto o
	}
p:
	L = m.G1
	if base.B2i32(L == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	h = b
r:
	P = m.G1
	if P == 0 {
		goto s
	}
	d = h
a:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
u:
	S = m.G1
	if S == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	b = y
	goto d
b:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(V))) = X + r
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = i
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + r
	m.StepsLeft = c
	return 0
e:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	e = F
	goto f
g:
	f = k
	goto h
i:
	n = f
	goto j
k:
	o = H
	goto l
m:
	p = o
	goto n
o:
	m.StepsLeft = c - 1
	Fn7564(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		i = b
		j = 0
		goto b
	}
	goto p
q:
	m.StepsLeft = c - 1
	N = Fn5336(m, b)
	a = m.M
	c = m.StepsLeft
	q = 1
	O = m.G1
	if O == q {
		i = b
		j = q
		goto b
	}
	h = N
	goto r
s:
	m.StepsLeft = c
	return h
t:
	m.StepsLeft = c - 1
	Fn4103(m, d)
	a = m.M
	c = m.StepsLeft
	R = m.G1
	if R == 1 {
		i = d
		j = 2
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5489(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, U, V, W, X, Y, y, Z, aa, c, k, ab, ac, ad, ae, af int32
	var ag, ah, l, ai, aj, z, d, A, B, ak, C, al, am, D, an, n int32
	var ao, ap, E, o, F, G, aq, e, ar, as, at, au, av, f, aw, ax int32
	var ay, az, g, p, H, q, aA, aB, aC, aD, aE, aF, aG, r, aH, aI int32
	var I, h, aJ, J, aK, aL, i, aM, s, aN, t, aO, aP, u, v, w int32
	var aQ, aR, K, aS, aT, aU, L, N, O, P, aV, aW, aX, aY, aZ, a0 int32
	var j, a1, a2, a3, Q, a4, a5, R, S, a6, a7, a8, a9, ba, bb, T int32
	var bc, bd, be int32
	_ = aR
	x = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	c = l0
	k = x
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	l = x
h:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = z
	A = base.B2i32(z == -1)
j:
	if A != 0 {
		goto k
	}
	B = 1
l:
	if B != 0 {
		goto m
	}
	n = c
n:
	ao = m.G1
	ap = m.G1
	if ap != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = E
	F = base.B2i32(E == 2)
p:
	if F != 0 {
		goto q
	}
	G = 1
r:
	if G != 0 {
		goto s
	}
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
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
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = Z
	k = aa
	goto f
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = S
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = R
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = d
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 8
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
	l = ah
	goto h
i:
	d = k
	A = k
	goto j
k:
	B = ai
	goto l
m:
	ak = m.G1
	C = 0
	if base.B2i32(ak == C)|base.B2i32(l == C) != 0 {
		goto v
	}
	D = c
w:
	an = m.G1
	if an == 0 {
		goto x
	}
	n = D
	goto n
v:
	m.StepsLeft = b - 1
	al = Fn9709(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		R = c
		S = 0
		goto b
	}
	D = al
	goto w
x:
	m.StepsLeft = b
	return 2
o:
	o = n
	F = d
	goto p
q:
	G = ao
	goto r
s:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	goto t
y:
	e = 0
	ar = m.G1
	if ar == 2 {
		goto A
	}
	g = o
	p = e
	H = e
	q = e
B:
	aA = m.G1
	if aA == 2 {
		goto C
	}
	r = e
D:
	aH = m.G1
	if aH == 0 {
		goto E
	}
	h = H
F:
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(r == J) != 0 {
		goto G
	}
	i = g
H:
	aM = m.G1
	if aM != 0 {
		goto I
	}
	s = base.B2i32(i == 0)
J:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	u = i
	v = s
	w = q
L:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(r == 1) != 0 {
		goto M
	}
N:
	aT = m.G1
	if aT == 0 {
		goto O
	}
a:
	aU = m.G1
	if aU == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = 1
	a4 = m.G1
	if a4 == Q {
		R = o
		S = Q
		goto b
	}
	goto z
A:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aw
	p = az
	H = ax
	q = ay
	goto B
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = P
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	goto c
C:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	r = aG
	goto D
E:
	aI = m.G0
	I = aI - 16
	m.G0 = I
	h = I
	goto F
G:
	m.StepsLeft = b - 1
	aK = Fn5057(m, g)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		L = g
		N = p
		O = q
		P = 0
		goto d
	}
	i = aK
	goto H
I:
	s = p
	goto J
K:
	if s != 0 {
		goto a
	}
	t = i + 16
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if aO == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6533(m)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	u = t
	v = aP
	w = h + 12
	goto L
M:
	m.StepsLeft = b - 1
	aR = Fn6536(m, v, w)
	a = m.M
	b = m.StepsLeft
	K = 1
	aS = m.G1
	if aS == K {
		L = u
		N = v
		O = w
		P = K
		goto d
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto a
P:
	m.G0 = h + 16
	goto c
u:
	m.StepsLeft = b
	return 2
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, w, x, y, z, A, c, B, C, D, E, F, f, g, i, j int32
	var k, G, H, I, J, K, L, N, l, O, n, o, P, Q, d, R int32
	var S, p, q, T, U, r, V, s, t, W, u, v, X, Y, Z, aa int32
	var ab, ac, e, ad, ae, af int32
	h = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	f = l0
	g = l1
	i = l2
	j = h
	k = h
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	l = h
e:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(l == n) != 0 {
		goto f
	}
	d = j
g:
	R = m.G1
	S = m.G1
	if S != 0 {
		goto h
	}
	p = base.B2i32(d != 2)
i:
	if p != 0 {
		goto j
	}
	q = 1
k:
	if q != 0 {
		goto l
	}
	t = d
m:
	W = m.G1
	if W == 0 {
		goto n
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
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = B
	g = F
	i = C
	j = D
	k = E
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 20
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
	l = N
	goto e
f:
	o = 0
	m.StepsLeft = b - 1
	P = Fn5487(m, f, g, o)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		u = j
		v = o
		goto a
	}
	d = P
	goto g
h:
	p = k
	goto i
j:
	q = R
	goto k
l:
	T = m.G1
	if base.B2i32(T == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	s = d
p:
	t = s
	goto m
o:
	m.StepsLeft = b - 1
	U = Fn5490(m, f, g, i)
	a = m.M
	b = m.StepsLeft
	r = 1
	V = m.G1
	if V == r {
		u = d
		v = r
		goto a
	}
	s = U
	goto p
n:
	m.StepsLeft = b
	return t
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, f, v, w, x, c, g, h, y, z, A, B int32
	var C, D, E, F, k, d, G, H, e, I, l, n, o, p, i, J int32
	var K, L, N, O, P, j, Q, R, S int32
	q = m.G1
	if q == 2 {
		goto a
	}
	c = l0
	g = l1
	h = l2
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
	e = h
f:
	I = m.G1
	if I == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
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
	g = w
	h = x
	goto b
i:
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O + 4
	P = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + 12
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
	k = F
	goto d
e:
	d = 0
	m.StepsLeft = b - 1
	G = Fn5414(m, c, d, -1, 14, d, d)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto i
	}
	e = G
	goto f
g:
	l = 8
	n = g + 12
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e+l))) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	p = 4
	*(*int32)(unsafe.Add(a, uint32(o+p))) = e
	i = *(*int32)(unsafe.Add(a, uint32(c+p)))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 17969628
	*(*int32)(unsafe.Add(a, uint32(i+l))) = 1
	*(*int32)(unsafe.Add(a, uint32(i - -64))) = 0
	goto h
}
func Fn5565(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, u, v, w, x, e, y, z, A, l, d, n, B, C, D int32
	var E, F, G, H, f, I, J, g, c, h, K, o, L, N, p, O int32
	var P, i, Q, q, R, S, r, s, T, U, V, W, X, Y, j, Z int32
	var aa, ab int32
	k = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	l = l0
	d = l1
	n = k
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	f = k
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	c = l
	h = n
g:
	K = m.G1
	o = 0
	if base.B2i32(K == o)|base.B2i32(f == o) != 0 {
		goto h
	}
	p = d
i:
	O = m.G1
	if O == 0 {
		goto j
	}
	i = p
k:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	m.StepsLeft = b
	return
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = y
	d = A
	n = z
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
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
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
	f = H
	goto e
f:
	J = m.G0
	g = J - 272
	m.G0 = g
	c = g
	h = g + 16
	goto g
h:
	m.StepsLeft = b - 1
	L = Fn4603(m, h, 256, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		r = d
		s = 0
		goto a
	}
	p = L
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	P = *(*int32)(unsafe.Add(a, _consts[55]))
	i = P
	goto k
l:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16818516, c)
	a = m.M
	b = m.StepsLeft
	q = 1
	R = m.G1
	if R == q {
		r = i
		s = q
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, d, F, G, H, I, g, h, i, j, J, K int32
	var L, N, O, P, Q, k, R, S, l, T, c, q, U, r, V, s int32
	var W, e, n, X, t, u, Y, Z, o, aa, ab, ac, ad, ae, af, ag int32
	var ah, p, ai, aj, ak, al, am, an, ao, ap, v, aq, ar, as, at, au int32
	var av, aw, w, ax, ay, az, aA, aB, x, aC, aD, y, z, aE, aF, aG int32
	var aH, aI, aJ, f, aK, aL, aM int32
	A = m.G1
	if A == 2 {
		goto c
	}
	g = l0
	h = l1
	i = l2
	j = l3
d:
	J = m.G1
	if J == 2 {
		goto e
	}
	k = 0
f:
	R = m.G1
	if R == 0 {
		goto g
	}
	e = g
	n = j
h:
	X = m.G1
	t = 0
	if base.B2i32(X == t)|base.B2i32(k == t) != 0 {
		goto i
	}
	o = e
j:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 16
	E = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = F
	h = G
	i = H
	j = I
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = z
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 16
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
	k = Q
	goto f
g:
	S = m.G0
	l = S - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	T = *(*int32)(unsafe.Add(a, uint32(g+4)))
	c = *(*int32)(unsafe.Add(a, uint32(T+28)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if q&31 == 5 {
		s = c
		goto n
	}
b:
	if q&8192 != 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	s = V
n:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = s
	n = W
	goto h
o:
	r = c + 12
	goto p
i:
	u = 0
	m.StepsLeft = b - 1
	Y = Fn3992(m, 2, e, h, -1, u, i, n)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		y = e
		z = u
		goto a
	}
	o = Y
	goto j
k:
	ab = m.G1
	if ab == 2 {
		goto q
	}
	p = o
r:
	ai = m.G1
	aj = m.G1
	if aj == 2 {
		goto s
	}
	v = 0
t:
	if base.B2i32(ai == 0)|base.B2i32(v == 0) != 0 {
		goto u
	}
v:
	ar = m.G1
	if ar == 0 {
		goto w
	}
x:
	x = 1
	aC = m.G1
	if aC == x {
		y = o
		z = x
		goto a
	}
	goto l
q:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	p = ah
	goto r
y:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = 4
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + w
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = p
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + w
	goto x
s:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	v = ap
	goto t
u:
	m.StepsLeft = b - 1
	Fn4134(m, p, 6, 10)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto y
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, C, D, E, F, h, G, H, I, d, c, p, J, e, K int32
	var L, N, O, P, Q, R, i, S, q, T, U, f, V, r, W, s int32
	var X, Y, Z, aa, ab, t, ac, ad, j, u, ae, af, ag, ah, ai, aj int32
	var ak, v, al, am, g, an, k, l, ao, w, ap, aq, ar, as, at, au int32
	var av, aw, x, ax, ay, az, y, aA, aB, z, A, aC, aD, aE, aF, aG int32
	var aH, n, aI, aJ, aK int32
	o = 0
	B = m.G1
	if B == 2 {
		goto b
	}
	d = l0
	c = l1
	p = o
c:
	J = m.G1
	if J != 0 {
		goto d
	}
	e = d + c
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	i = o
g:
	S = m.G1
	q = 0
	if base.B2i32(S == q)|base.B2i32(i == q) != 0 {
		goto h
	}
	f = e
i:
	V = m.G1
	if base.B2i32(V == 0)&base.B2i32(uint32(c) < 1073741824) != 0 {
		goto j
	}
	W = m.G1
	if base.B2i32(W == 0)|base.B2i32(i == 1) != 0 {
		goto k
	}
l:
	aB = m.G1
	if aB == 0 {
		goto m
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
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = G
	c = I
	p = H
	goto c
a:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	m.StepsLeft = b
	return 0
d:
	e = p
	goto e
f:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = R
	goto g
h:
	m.StepsLeft = b - 1
	T = Fn4537(m, e, 4)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		z = e
		A = 0
		goto a
	}
	f = T
	goto i
j:
	r = c << 2
	if r != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return f
n:
	base.MemoryFill(m, f+d<<2, int32(0), r)
	goto o
k:
	s = 0
	X = m.G1
	if X == 2 {
		goto p
	}
	j = 4
	u = s
q:
	ae = m.G1
	if ae == 2 {
		goto r
	}
	v = s
s:
	al = m.G1
	if al == 0 {
		goto t
	}
	k = j
	l = u
u:
	ao = m.G1
	w = 0
	if base.B2i32(ao == w)|base.B2i32(v == w) != 0 {
		goto v
	}
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
y:
	y = 1
	aA = m.G1
	if aA == y {
		z = f
		A = y
		goto a
	}
	goto l
p:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 8
	ab = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = ac
	u = ad
	goto q
z:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	goto y
r:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	v = ak
	goto s
t:
	am = m.G0
	g = am - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	k = an
	l = g
	goto u
v:
	m.StepsLeft = b - 1
	Fn3993(m, k, 16959708, l)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto z
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5670(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, s, t, u, h, v, w, c, i, x, y, z, A, B int32
	var C, D, j, E, F, f, G, d, H, I, g, k, l, J, n, K int32
	var L, o, N, O, P, Q, R, S, T, U, V, W, p, X, Y, Z int32
	e = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
	i = e
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	j = e
e:
	E = m.G1
	F = m.G1
	if F != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+86))))
	if G&32 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+108)))
	if d == 0 {
		goto a
	}
	if c != d {
		goto g
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(f+32)))
	m.StepsLeft = b
	return H
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 8
	u = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = v
	i = w
	goto c
h:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 8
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
	j = D
	goto e
f:
	g = i
	k = e
i:
	if k != 0 {
		goto j
	}
	l = 1
k:
	if l != 0 {
		goto l
	}
m:
	O = m.G1
	if O == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	g = d
	k = base.B2i32(I != d)
	goto i
j:
	l = E
	goto k
l:
	J = m.G1
	n = 0
	if base.B2i32(J == n)|base.B2i32(j == n) != 0 {
		goto o
	}
	o = c
p:
	N = m.G1
	if N == 0 {
		goto q
	}
	goto m
o:
	m.StepsLeft = b - 1
	K = Fn5669(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto h
	}
	o = K
	goto p
q:
	m.StepsLeft = b
	return o
n:
	P = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+32)))
	m.StepsLeft = b
	return Q
}
func Fn5698(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, h, v, w, d, i, x, e, y, z, A int32
	var B, C, D, E, F, j, G, H, k, I, l, J, c, n, K, o int32
	var L, f, N, O, P, Q, R, S, p, T, U, V int32
	g = 0
	q = m.G1
	if q == 2 {
		goto c
	}
	d = l0
	i = g
d:
	x = m.G1
	if x != 0 {
		goto e
	}
	e = 2
f:
	y = m.G1
	z = m.G1
	if z == 2 {
		goto g
	}
	j = g
h:
	if base.B2i32(y == 0)|base.B2i32(j == 0) != 0 {
		goto i
	}
	k = d
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + 4
	S = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 8
	m.StepsLeft = b
	return 0
c:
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
	goto d
e:
	e = i
	goto f
g:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 4
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	j = F
	goto h
i:
	m.StepsLeft = b - 1
	G = Fn5663(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.G1
	if H == 1 {
		goto l
	}
	k = G
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l+84))))
	if J&64 != 0 {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+28)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	if n&31 == 5 {
		f = c
		goto a
	}
b:
	if n&8192 != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = K
n:
	L = *(*int32)(unsafe.Add(a, uint32(o+4)))
	f = L
a:
	m.StepsLeft = b
	return f
m:
	o = c + 12
	goto n
}
func Fn5920(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, I, n, J, f, K, L, N, O, P, Q, R, o int32
	var S, T, U, p, q, g, V, r, s, W, X, Y, Z, aa, t, ab int32
	var h, ac, ad, ae, af, ag, ah, ai, i, aj, u, ak, al, d, am, an int32
	var v, ao, w, ap, x, y, aq, ar, as, at, au, av, z, aw, ax, ay int32
	var A, az, B, aA, aB, aC, aD, aE, aF, aG, C, aH, aI, aJ int32
	var aK, D, j, e, c, k, aL, l float64
	E = m.G1
	if E == 2 {
		goto d
	}
	f = l0
	D = float64(0)
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	o = 0
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	g = f
	k = D
i:
	V = m.G1
	r = 0
	if base.B2i32(V == r)|base.B2i32(o == r) != 0 {
		goto j
	}
	B = g
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = *(*float64)(unsafe.Add(a, uint32(n)+4))
	f = J
	D = aK
	goto e
m:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*float64)(unsafe.Add(a, uint32(C)+4)) = k
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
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
	o = R
	goto g
h:
	j = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_gt(j, float64(0)) != 0 {
		goto n
	}
	e = j
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto p
	}
	c = e
q:
	T = base.B2i32(base.F64_lt(c, float64(1.073741824e+09)) == 0)
	if base.F64_lt(c, float64(1.073741824e+09)) == 0 {
		q = T
		goto a
	}
	U = base.B2i32(base.F64_ge(c, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(c, float64(-1.073741824e+09)) == 0 {
		q = U
		goto a
	}
	p = 1
	m.StepsLeft = b
	return base.I32_trunc_sat_f64_s(c)<<(uint(p)%32) | p
a:
	g = q
	k = c
	goto i
n:
	e = base.F64_floor(j)
	goto o
p:
	c = base.F64_ceil(e)
	goto q
j:
	s = 0
	W = m.G1
	if W == 2 {
		goto r
	}
	l = k
	h = s
s:
	ac = m.G1
	if ac == 2 {
		goto t
	}
	i = s
u:
	aj = m.G1
	u = 0
	if base.B2i32(aj == u)|base.B2i32(i == u) != 0 {
		goto v
	}
	d = h
w:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	w = d
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	az = m.G1
	if az == 1 {
		goto m
	}
	B = A
	goto k
r:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	aL = *(*float64)(unsafe.Add(a, uint32(t)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	l = aL
	h = ab
	goto s
c:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = y
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*float64)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = x
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	A = 0
	goto b
t:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = ai
	goto u
v:
	m.StepsLeft = b - 1
	ak = Fn3299(m, l)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		x = h
		y = 0
		goto c
	}
	d = ak
	goto w
x:
	m.StepsLeft = b - 1
	an = Fn3267(m, d)
	a = m.M
	b = m.StepsLeft
	v = 1
	ao = m.G1
	if ao == v {
		x = d
		y = v
		goto c
	}
	w = an
	goto y
z:
	A = w
	goto b
l:
	m.StepsLeft = b
	return B
}
func Fn5937(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ad, ae, af, ag, ah, x, ai, aj, e, y, ak, al, am, an, ao int32
	var ap, aq, n, ar, g, as, z, A, B, C, D, o, h, at, E, p int32
	var au, av, aw, ax, ay, q, az, aA, aB, f, F, G, aC, aD, aE, aF int32
	var aG, aH, aI, H, aJ, I, aK, i, j, aL, J, r, aM, aN, c, aO int32
	var s, K, aP, L, N, aQ, aR, aS, aT, aU, aV, t, aW, aX, aY, O int32
	var aZ, u, a0, k, P, a1, a2, a3, a4, a5, a6, a7, a8, l, a9, ba int32
	var bb, bc, bd, be, bf, v, bg, Q, bh, bi, d, bj, bk, bl, bm, R int32
	var bn, S, bo, T, U, bp, bq, br, bs, bt, V, bu, bv, bw, bx, by int32
	var W, X, bz, Y, bA, Z, aa, ab, bB, bC, bD, bE, bF, bG, ac, bH int32
	var bI, bJ int32
	w = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	e = l0
	y = w
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	n = w
h:
	ar = m.G1
	if ar != 0 {
		goto i
	}
	g = base.B2i32(e&1 == 0)
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	o = e
	h = g
l:
	at = m.G1
	E = 0
	if base.B2i32(at == E)|base.B2i32(n == E) != 0 {
		goto m
	}
	u = o
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	k = u
	P = h
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
	Y = k
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 8
	ah = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = ai
	y = aj
	goto f
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ab
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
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
	n = aq
	goto h
i:
	g = y
	goto j
k:
	if g != 0 {
		k = e
		P = g
		goto p
	}
	z = 0
	A = e >> 1
	B = z - A
	C = base.B2i32(A == -1073741824)
	if C != z {
		o = C
		h = B
		goto l
	}
	D = 1
	m.StepsLeft = b
	return B<<(uint(D)%32) | D
m:
	p = 0
	au = m.G1
	if au == 2 {
		goto t
	}
	f = h
	F = p
	G = p
u:
	aC = m.G1
	if aC == 2 {
		goto v
	}
	H = p
w:
	aJ = m.G1
	if aJ == 0 {
		goto x
	}
	i = F
	j = G
y:
	aL = m.G1
	J = 0
	if base.B2i32(aL == J)|base.B2i32(H == J) != 0 {
		goto z
	}
	c = i
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		Z = o
		aa = h
		ab = 0
		goto a
	}
	u = O
	goto n
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f = az
	F = aA
	G = aB
	goto u
C:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	O = 0
	goto b
v:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	H = aI
	goto w
x:
	I = f >> 31
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	i = aK
	j = I ^ f - I
	goto y
z:
	r = 1
	m.StepsLeft = b - 1
	aM = Fn3252(m, i, r, r)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == r {
		goto C
	}
	c = aM
	goto A
B:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&16384 != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = j
	L = s
	N = 1
E:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = N
	if f < 0 {
		goto F
	}
G:
	O = c
	goto b
D:
	K = s&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	L = K
	N = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = L & -8193
	goto G
o:
	m.StepsLeft = b
	return u
q:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	l = k
I:
	a9 = m.G1
	if a9 == 2 {
		goto J
	}
	v = 0
K:
	bg = m.G1
	Q = 0
	if base.B2i32(bg == Q)|base.B2i32(v == Q) != 0 {
		goto L
	}
	d = l
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
O:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(v == 1) != 0 {
		goto P
	}
	S = d
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	bz = m.G1
	if bz == X {
		Z = k
		aa = P
		ab = X
		goto a
	}
	Y = W
	goto r
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	l = a8
	goto I
d:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = U
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + V
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = T
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + V
	W = 0
	goto c
J:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	v = bf
	goto K
L:
	m.StepsLeft = b - 1
	bh = Fn3264(m, l)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		T = l
		U = 0
		goto d
	}
	d = bh
	goto M
N:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bk ^ 8192
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn3267(m, d)
	a = m.M
	b = m.StepsLeft
	R = 1
	bn = m.G1
	if bn == R {
		T = d
		U = R
		goto d
	}
	S = bm
	goto Q
R:
	W = S
	goto c
s:
	m.StepsLeft = b
	return Y
}
func Fn5977(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, B, ae, af, c, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, t, E, ao, ap, F, e, G, aq, ar, u, v, as int32
	var H, l, at, au, av, aw, ax, g, ay, az, aA, aB, aC, f, n, I int32
	var J, K, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, d, L, h, o int32
	var p, aM, N, aN, aO, i, aP, x, aQ, y, q, aR, aS, O, r, P int32
	var aT, z, aU, aV, A, aW, Q, R, S, aX, T, U, V, aY, aZ, a0 int32
	var a1, a2, a3, j, a4, a5, a6, W, a7, X, k, a8, a9, ba, bb, bc int32
	var bd, be, Y, bf, bg, bh int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto f
	}
	c = l0
	C = s
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	D = s
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	t = C
	E = s
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	v = t
m:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(D == H) != 0 {
		goto n
	}
	X = v
o:
	k = X
a:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c = ae
	C = af
	goto g
q:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = v
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	m.StepsLeft = b
	return 0
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	D = am
	goto i
j:
	t = 6
	E = base.B2i32(c == 1)
	goto k
l:
	if E != 0 {
		k = t
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	F = ap & 32
	if F != 0 {
		u = F
		goto c
	}
	e = 0
	if c == e {
		k = e
		goto a
	}
	if c&3 != 0 {
		k = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	if G == aq {
		u = e
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, _consts[58]))
	if ar == G {
		k = e
		goto a
	}
	u = e
c:
	v = u
	goto m
n:
	l = 0
	at = m.G1
	if at == 2 {
		goto r
	}
	f = c
	n = 1
	I = l
	J = l
	K = l
s:
	aD = m.G1
	if aD == 2 {
		goto t
	}
	w = l
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	h = I
	o = J
	p = K
w:
	aM = m.G1
	N = 0
	if base.B2i32(aM == N)|base.B2i32(w == N) != 0 {
		goto x
	}
	i = o
y:
	aP = m.G1
	if aP != 0 {
		goto z
	}
	x = base.B2i32(i == 0)
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
	P = i
C:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(w == 1) != 0 {
		goto D
	}
	A = f
E:
	aW = m.G1
	if aW != 0 {
		goto F
	}
	if A&-3 != 0 {
		goto G
	}
	Q = 0
H:
	R = Q
I:
	S = R
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = m.G1
	if a7 == 1 {
		goto q
	}
	X = W
	goto o
r:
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
	f = ay
	n = aC
	I = az
	J = aA
	K = aB
	goto s
e:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
	W = 0
	goto d
t:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto u
v:
	aL = m.G0
	d = aL - 32
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 303130
	h = d
	o = L
	p = d + 8
	goto w
x:
	m.StepsLeft = b - 1
	aN = Fn8624(m, o, f, 140, p)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		T = o
		U = p
		V = 0
		goto e
	}
	i = aN
	goto y
z:
	x = p
	goto A
B:
	if x != 0 {
		r = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y == 0 {
		r = y
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(y+8)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aR&15 != 1 {
		r = q
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aS != 3406 {
		r = q
		goto b
	}
	if f == n {
		goto L
	}
	O = 0
M:
	S = O
	goto J
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	P = r
	goto C
L:
	O = 6
	goto M
D:
	z = 1
	m.StepsLeft = b - 1
	aU = Fn8625(m, f, 140, z, h)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == z {
		T = P
		U = x
		V = z
		goto e
	}
	A = aU
	goto E
F:
	R = A
	goto I
G:
	Q = 6
	goto H
K:
	m.G0 = h + 32
	W = S
	goto d
p:
	m.StepsLeft = b
	return k
}
func Fn5978(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, H, I, J, K, q, L, N, d, r, O, P, Q, R, S int32
	var T, U, i, V, W, c, X, s, Y, t, Z, aa, j, ab, e, ac int32
	var u, ad, ae, af, ag, ah, f, ai, aj, ak, al, g, k, l, v, am int32
	var an, ao, ap, aq, ar, as, w, at, au, n, av, x, o, aw, ax, y int32
	var ay, az, aA, aB, aC, aD, aE, h, aF, aG, aH, z, A, aI, B, aJ int32
	var C, D, E, aK, aL, aM, aN, aO, aP, F, aQ, aR, aS int32
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	d = l0
	r = p
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	i = p
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	c = r
h:
	X = m.G1
	if c != 0 {
		goto i
	}
	s = 1
j:
	if s != 0 {
		goto k
	}
	e = c
l:
	ac = m.G1
	if base.B2i32(ac == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	B = e
n:
	aJ = m.G1
	if aJ == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = L
	r = N
	goto d
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 8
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
	i = U
	goto f
g:
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	c = W
	goto h
i:
	s = X
	goto j
k:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(i == t) != 0 {
		goto p
	}
	j = c
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
s:
	e = j
	goto l
p:
	m.StepsLeft = b - 1
	Z = Fn7939(m, 16939018, 5)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		D = c
		E = 0
		goto a
	}
	j = Z
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[59])) = j
	goto s
m:
	u = 0
	ad = m.G1
	if ad == 2 {
		goto t
	}
	g = 3377
	k = d
	l = e
	v = u
u:
	am = m.G1
	if am == 2 {
		goto v
	}
	w = u
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	n = v
y:
	av = m.G1
	x = 0
	if base.B2i32(av == x)|base.B2i32(w == x) != 0 {
		goto z
	}
	y = g
A:
	ay = m.G1
	if ay == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = 1
	aI = m.G1
	if aI == A {
		D = e
		E = A
		goto a
	}
	B = z
	goto n
t:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 16
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = ai
	k = aj
	l = ak
	v = al
	goto u
C:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = o
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 16
	z = 0
	goto b
v:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	w = as
	goto w
x:
	m.StepsLeft = b - 1
	au = Fn4153(m)
	a = m.M
	b = m.StepsLeft
	n = au
	goto y
z:
	o = 0
	m.StepsLeft = b - 1
	aw = Fn8127(m, g, k, o, l, o, n)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		goto C
	}
	y = aw
	goto A
B:
	z = y
	goto b
o:
	if B&-3 != 0 {
		goto D
	}
	C = d
E:
	m.StepsLeft = b
	return C
D:
	C = 2
	goto E
}
func Fn6030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, x, ah, ai, y, e, aj, ak, al, am, an, ao int32
	var ap, l, aq, g, ar, z, A, B, C, D, h, n, as, E, o, at int32
	var au, av, aw, ax, p, ay, az, aA, f, F, G, aB, aC, aD, aE, aF int32
	var aG, aH, H, aI, I, aJ, i, j, aK, J, q, aL, aM, c, aN, r int32
	var K, aO, L, N, aP, aQ, aR, aS, aT, aU, s, aV, aW, aX, O, aY int32
	var t, aZ, u, v, a0, a1, a2, a3, a4, a5, a6, a7, k, a8, a9, ba int32
	var bb, bc, bd, be, w, bf, P, bg, bh, d, bi, bj, bk, bl, Q, bm int32
	var R, bn, S, T, bo, bp, bq, br, bs, U, bt, bu, bv, bw, bx, V int32
	var W, by, X, bz, Y, Z, aa, bA, bB, bC, bD, bE, bF, ab, bG, bH int32
	var bI int32
	ac = m.G1
	if ac == 2 {
		goto e
	}
	y = l0
	e = l1
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	l = 0
h:
	aq = m.G1
	if aq != 0 {
		goto i
	}
	g = base.B2i32(e&1 == 0)
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	h = g
	n = e
l:
	as = m.G1
	E = 0
	if base.B2i32(as == E)|base.B2i32(l == E) != 0 {
		goto m
	}
	t = h
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	u = t
	v = n
p:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	X = u
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = ah
	e = ai
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aa
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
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
	l = ap
	goto h
i:
	g = y
	goto j
k:
	if g != 0 {
		u = g
		v = e
		goto p
	}
	z = 0
	A = e >> 1
	B = z - A
	C = base.B2i32(A == -1073741824)
	if C != z {
		h = B
		n = C
		goto l
	}
	D = 1
	m.StepsLeft = b
	return B<<(uint(D)%32) | D
m:
	o = 0
	at = m.G1
	if at == 2 {
		goto t
	}
	f = h
	F = o
	G = o
u:
	aB = m.G1
	if aB == 2 {
		goto v
	}
	H = o
w:
	aI = m.G1
	if aI == 0 {
		goto x
	}
	i = F
	j = G
y:
	aK = m.G1
	J = 0
	if base.B2i32(aK == J)|base.B2i32(H == J) != 0 {
		goto z
	}
	c = i
A:
	aN = m.G1
	if aN == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aY = m.G1
	if aY == 1 {
		Y = h
		Z = n
		aa = 0
		goto a
	}
	t = O
	goto n
t:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = ay
	F = az
	G = aA
	goto u
C:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	O = 0
	goto b
v:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = aH
	goto w
x:
	I = f >> 31
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	i = aJ
	j = I ^ f - I
	goto y
z:
	q = 1
	m.StepsLeft = b - 1
	aL = Fn3252(m, i, q, q)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == q {
		goto C
	}
	c = aL
	goto A
B:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&16384 != 0 {
		goto D
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = j
	L = r
	N = 1
E:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = N
	if f < 0 {
		goto F
	}
G:
	O = c
	goto b
D:
	K = r&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	L = K
	N = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = L & -8193
	goto G
o:
	m.StepsLeft = b
	return t
q:
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	k = v
I:
	a8 = m.G1
	if a8 == 2 {
		goto J
	}
	w = 0
K:
	bf = m.G1
	P = 0
	if base.B2i32(bf == P)|base.B2i32(w == P) != 0 {
		goto L
	}
	d = k
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
O:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(w == 1) != 0 {
		goto P
	}
	R = d
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = 1
	by = m.G1
	if by == W {
		Y = u
		Z = v
		aa = W
		goto a
	}
	X = V
	goto r
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto I
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = T
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	U = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + U
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + U
	V = 0
	goto c
J:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	w = be
	goto K
L:
	m.StepsLeft = b - 1
	bg = Fn3264(m, k)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		S = k
		T = 0
		goto d
	}
	d = bg
	goto M
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bj ^ 8192
	goto O
P:
	m.StepsLeft = b - 1
	bl = Fn3267(m, d)
	a = m.M
	b = m.StepsLeft
	Q = 1
	bm = m.G1
	if bm == Q {
		S = d
		T = Q
		goto d
	}
	R = bl
	goto Q
R:
	V = R
	goto c
s:
	m.StepsLeft = b
	return X
}
func Fn6141(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, t, u, v, w, x, i, y, z, A, e, b, n, B, C, D int32
	var E, F, G, H, o, I, j, p, J, f, K, g, L, q, N, O int32
	var k, P, r, s, d, Q, R, S, T, U, V, W, l, X, Y, Z int32
	h = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	e = l0
	b = l1
	n = h
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	o = h
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	j = n
	p = h
g:
	J = m.G1
	if J == 0 {
		goto h
	}
	g = j
i:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(o == q) != 0 {
		goto j
	}
	k = b
k:
	P = m.G1
	if P == 0 {
		goto l
	}
	s = g
m:
	d = s
a:
	Q = m.G1
	if Q == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = y
	b = z
	n = A
	goto c
o:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = g
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
	m.StepsLeft = c
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = H
	goto e
f:
	j = 1
	p = base.B2i32(e == b)
	goto g
h:
	if p != 0 {
		d = j
		goto a
	}
	f = 2
	if b == 0 {
		d = f
		goto a
	}
	if b&3 != 0 {
		d = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K&30 != 2 {
		d = f
		goto a
	}
	g = f
	goto i
j:
	m.StepsLeft = c - 1
	N = Fn6083(m, e, b)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto o
	}
	k = N
	goto k
l:
	if k == 2 {
		d = g
		goto a
	}
	if k != 0 {
		goto p
	}
	r = 3
q:
	s = r
	goto m
p:
	r = -1
	goto q
n:
	m.StepsLeft = c
	return d
}
func Fn6144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, t, u, v, w, i, x, y, f, c, z, A, B, C, D int32
	var E, F, g, G, j, H, I, J, d, K, k, l, L, N, e, O int32
	var P, n, Q, o, R, p, q, S, T, U, V, W, X, r, Y, Z int32
	var aa int32
	h = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	f = l0
	c = l1
d:
	z = m.G1
	if z == 2 {
		goto e
	}
	g = h
f:
	G = m.G1
	if G != 0 {
		goto g
	}
	j = base.B2i32(c == 0)
h:
	H = m.G1
	if H == 0 {
		goto i
	}
	d = f
j:
	K = m.G1
	k = 0
	if base.B2i32(K == k)|base.B2i32(g == k) != 0 {
		goto k
	}
l:
	N = m.G1
	if N == 0 {
		goto m
	}
	e = d
n:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
	o = e
p:
	R = m.G1
	if R == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 8
	w = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = x
	c = y
	goto d
a:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = q
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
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
	g = F
	goto f
g:
	j = h
	goto h
i:
	if j != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&30 == 2 {
		e = f
		goto n
	}
b:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	d = J
	goto j
k:
	l = 0
	m.StepsLeft = b - 1
	Fn3993(m, d, 16878975, l)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		p = d
		q = l
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	P = Fn6083(m, c, e)
	a = m.M
	b = m.StepsLeft
	n = 1
	Q = m.G1
	if Q == n {
		p = e
		q = n
		goto a
	}
	o = P
	goto p
q:
	m.StepsLeft = b
	return o
}
func Fn6186(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, y, z, A, B, d, C, D, E, F, G, e, l, n, o int32
	var p, H, I, J, K, L, N, O, q, P, Q, r, h, s, t, g int32
	var u, i, R, S, T, j, U, v, V, W, k, w, X, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	c = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	e = l0
	l = c
	n = c
	o = c
	p = c
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	q = c
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	h = l
	s = n
	t = p
g:
	g = s
	u = o
	i = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = m.G1
	if R == 0 {
		goto i
	}
	j = u
j:
	U = m.G1
	v = 0
	if base.B2i32(U == v)|base.B2i32(q == v) != 0 {
		goto k
	}
l:
	W = m.G1
	if W == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 20
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = C
	l = G
	n = D
	o = E
	p = F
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
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 20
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
	q = O
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == 0 {
		goto a
	}
	r = 0
	h = e + 8
	s = r
	t = r
	goto g
i:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(g+S)))
	j = T
	goto j
k:
	m.StepsLeft = b - 1
	Fn4514(m, j)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto n
	}
	goto l
m:
	k = i + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	X = base.B2i32(uint32(k) < uint32(w))
	if uint32(k) < uint32(w) {
		g = g + 4
		u = X
		i = k
		goto h
	}
	goto a
	goto a
}
func Fn6196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, aV, O int32
	var aW, X, aX, aY, aZ, Y, C, a0, a1, a2, a3, a4, D, a5, a6, a7 int32
	var a8, f, Z, aa, E, a9, ba, bb, bc, bd, be, bf, j, bg, bh, ab int32
	var bi, p, k, bj, ac, bk, ad, bl, bm, l, bn, ae, bo, P, af, Q int32
	var F, bp, bq, ag, br, G, bs, H, R, bt, bu, bv, q, r, bw, bx int32
	var by, I, bz, bA, bB, bC, ah, ai, aj, bD, bE, S, bF, bG, bH, s int32
	var t, u, v, bI, bJ, bK, bL, bM, bN, J, bO, bP, bQ, bR, bS, ak int32
	var bT, bU, g, h, al, bV, am, w, an, ao, x, bW, ap, y, aq, ar int32
	var z, bX, T, A, as, at, B, bY, au, av, c, d, i, bZ, K, U int32
	var b0, aw, ax, ay, az, V, W, L, n, o, N, aA, b1, aB, aC, aD int32
	var aE, b2, aF, b3, b4, aG, b5, b6, b7, b8, b9, aH, ca, cb, cc, cd int32
	var ce int32
	aI = m.G1
	if aI == 2 {
		goto k
	}
	e = l1
l:
	aP = m.G1
	if aP == 2 {
		goto m
	}
	O = 0
n:
	aW = m.G1
	if aW != 0 {
		goto o
	}
	X = base.B2i32(e == 0)
p:
	aX = m.G1
	if aX == 0 {
		goto q
	}
r:
	aZ = m.G1
	Y = 0
	if base.B2i32(aZ == Y)|base.B2i32(O == Y) != 0 {
		goto s
	}
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
d:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(O == 1) != 0 {
		goto v
	}
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	e = aO
	goto l
e:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aG
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + aH
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = e
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aH
	m.StepsLeft = b
	return 0
m:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	O = aV
	goto n
o:
	X = l0
	goto p
q:
	if X != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if aY&31 != 5 {
		goto d
	}
	goto r
s:
	C = 0
	a0 = m.G1
	if a0 == 2 {
		goto y
	}
	f = e
	Z = C
	aa = C
	E = C
z:
	a9 = m.G1
	if a9 == 2 {
		goto A
	}
	j = C
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	p = Z
	k = aa
D:
	bj = m.G1
	if p != 0 {
		goto E
	}
	ac = 1
F:
	if ac != 0 {
		goto G
	}
	Q = p
	F = E
H:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	G = Q
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	H = G
	R = F
f:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	q = H
	r = R
M:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(j == 2) != 0 {
		goto N
	}
	I = f
O:
	bz = m.G1
	if bz == 0 {
		goto P
	}
Q:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 3) != 0 {
		goto R
	}
S:
	bC = m.G1
	if bC == 0 {
		goto T
	}
	ah = I
	ai = q
	aj = r
U:
	bD = m.G1
	if bD == 0 {
		goto V
	}
	S = ah
W:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G1
	if bR == 1 {
		aG = 0
		goto e
	}
	goto t
y:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = a5
	Z = a8
	aa = a6
	E = a7
	goto z
b:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = v
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(J))) = s
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = u
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	goto g
A:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	j = bf
	goto B
C:
	bh = m.G0
	ab = bh - 16
	m.G0 = ab
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	p = base.B2i32(uint32(bi&532676608) < 12582912)
	k = ab
	goto D
E:
	ac = bj
	goto F
G:
	bk = m.G1
	ad = 0
	if base.B2i32(bk == ad)|base.B2i32(j == ad) != 0 {
		goto aa
	}
	l = p
ab:
	bn = m.G1
	if bn == 0 {
		goto ac
	}
	af = E
ad:
	Q = l
	F = af
	goto H
aa:
	m.StepsLeft = b - 1
	bl = Fn4285(m, f)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		s = f
		t = p
		u = E
		v = 0
		goto b
	}
	l = bl
	goto ab
ac:
	ae = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bo = base.B2i32(ae != 1)
	if ae != 1 {
		H = l
		R = bo
		goto f
	}
	m.StepsLeft = b - 1
	P = Fn3565(m, l)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		H = l
		R = P
		goto f
	}
	af = P
	goto ad
I:
	m.StepsLeft = b - 1
	bq = Fn7615(m, f)
	a = m.M
	b = m.StepsLeft
	ag = 1
	br = m.G1
	if br == ag {
		s = f
		t = Q
		u = F
		v = ag
		goto b
	}
	G = bq
	goto J
K:
	if G == 0 {
		ah = f
		ai = G
		aj = F
		goto U
	}
	m.G0 = k + 16
	goto g
L:
	bu = *(*int32)(unsafe.Add(a, _consts[46]))
	bv = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = bv
	r = bu
	goto M
N:
	m.StepsLeft = b - 1
	bx = Fn7660(m, f)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		s = f
		t = q
		u = r
		v = 2
		goto b
	}
	I = bx
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16997357, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		s = I
		t = q
		u = r
		v = 3
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	S = bE
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, S, 16868077, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		s = S
		t = ai
		u = aj
		v = 4
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ak = e + 16
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bT&32 != 0 {
		goto ae
	}
	g = ak
af:
	h = *(*int32)(unsafe.Add(a, uint32(e+12)))
	al = 0
	if g&3 == al {
		goto h
	}
	if h == 0 {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bV == 47 {
		goto ag
	}
	am = 1
	w = h - am
	an = 0
	ao = base.B2i32(w != an)
	x = g + am
	if x&3 == an {
		c = x
		d = w
		i = ao
		goto a
	}
	if w == 0 {
		c = x
		d = w
		i = ao
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bW == 47 {
		n = x
		o = w
		goto c
	}
	ap = 2
	y = h - ap
	aq = 0
	ar = base.B2i32(y != aq)
	z = g + ap
	if z&3 == aq {
		c = z
		d = y
		i = ar
		goto a
	}
	if y == 0 {
		c = z
		d = y
		i = ar
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bX == 47 {
		n = z
		o = y
		goto c
	}
	T = 3
	A = h - T
	as = 0
	at = base.B2i32(A != as)
	B = g + T
	if B&T == as {
		c = B
		d = A
		i = at
		goto a
	}
	if A == 0 {
		c = B
		d = A
		i = at
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bY == 47 {
		n = B
		o = A
		goto c
	}
	au = 4
	av = h - au
	c = g + au
	d = av
	i = base.B2i32(av != 0)
a:
	if i == 0 {
		goto i
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bZ == 47 {
		W = c
		L = d
		goto j
	}
	if uint32(d) < 4 {
		W = c
		L = d
		goto j
	}
	K = c
	U = d
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = b0 ^ 791621423
	ax = -2139062144
	if (16843008-aw|aw)&ax != ax {
		n = K
		o = U
		goto c
	}
	ay = 4
	az = K + ay
	V = U - ay
	if 3 < uint32(V) {
		K = az
		U = V
		goto ah
	}
	W = az
	L = V
j:
	if L == 0 {
		goto i
	}
	n = W
	o = L
c:
	N = n
	aA = o
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if 47 == b1 {
		goto aj
	}
	aB = 1
	aC = aA - aB
	if aC != 0 {
		N = N + aB
		aA = aC
		goto ai
	}
i:
	aD = 0
ak:
	if aD != 0 {
		goto al
	}
	aE = 0
am:
	m.StepsLeft = b
	return aE
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	g = bU
	goto af
h:
	c = g
	d = h
	i = base.B2i32(h != al)
	goto a
ag:
	n = g
	o = h
	goto c
aj:
	aD = N
	goto ak
al:
	aE = 6
	goto am
v:
	m.StepsLeft = b - 1
	Fn3996(m, e, 5)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		aG = aF
		goto e
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6211(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, s, t, u, v, w, g, x, y, z, d, k, l, A, B, C int32
	var D, E, F, G, n, H, o, I, J, e, h, i, K, p, L, N int32
	var b, O, q, P, Q, R, S, T, U, j, V, W, X int32
	var r int64
	f = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	d = l0
	k = f
	l = f
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = f
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	e = d
	h = k
	i = l
f:
	K = m.G1
	p = 0
	if base.B2i32(K == p)|base.B2i32(n == p) != 0 {
		goto g
	}
	b = e
h:
	O = m.G1
	if O == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = x
	k = z
	l = y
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
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 12
	m.StepsLeft = c
	return 0
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = G
	goto d
e:
	o = d + 168
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(d+204)))
	e = J
	h = I
	i = o
	goto f
g:
	m.StepsLeft = c - 1
	L = Fn5868(m, e, 114, 56)
	a = m.M
	c = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	b = L
	goto h
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = r
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 29184
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	m.StepsLeft = c
	return h
}
func Fn6248(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var j, ad, ae, af, ag, ah, p, ai, aj, ak, q, g, C, al, am, an int32
	var ao, ap, aq, ar, D, as, at, E, F, G, H, r, h, I, J, au int32
	var av, K, f, aw, ax, ay, az, aA, c, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, b, i, s, k, t, L, N, O, u, aK, aL, aM, aN, aO int32
	var aP, aQ, v, aR, aS, P, aT, aU, aV, Q, R, aW, aX, l, n, w int32
	var x, aY, S, aZ, a0, T, a1, U, a2, a3, V, a4, a5, a6, o, y int32
	var z, A, a7, a8, W, a9, X, ba, Y, Z, aa, ab, ac, bb, bc, bd int32
	var be, bf, bg, d, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, B int32
	var bs, bt, bu int32
	j = 0
	ad = m.G1
	if ad == 2 {
		goto d
	}
	q = l0
	g = l1
	C = j
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	D = j
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	r = g
	h = C
	I = j
	J = j
i:
	au = m.G1
	if au == 0 {
		goto j
	}
k:
	av = m.G1
	K = 0
	if base.B2i32(av == K)|base.B2i32(D == K) != 0 {
		goto l
	}
a:
	bl = m.G1
	if bl == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 12
	ah = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = ai
	g = aj
	C = ak
	goto e
n:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	m.StepsLeft = e
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	D = ar
	goto g
h:
	at = m.G0
	E = at - 16
	m.G0 = E
	F = 0
	G = int32(uint32(g)>>4) - 243
	H = base.B2i32(g&14 == F) & base.B2i32(3903 < uint32(g)) & base.B2i32(uint32(G) < 10)
	r = H
	h = E
	I = base.B2i32(H == F)
	J = G
	goto i
j:
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	goto k
l:
	f = 0
	aw = m.G1
	if aw == 2 {
		goto o
	}
	b = q
	i = f
	s = 16827576
	k = h
	t = f
	L = f
	N = f
	O = f
	u = f
p:
	aK = m.G1
	if aK == 2 {
		goto q
	}
	v = f
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	l = i
	n = L
	w = N
	x = O
t:
	aY = m.G1
	S = 0
	if base.B2i32(aY == S)|base.B2i32(v == S) != 0 {
		goto u
	}
	T = l
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	o = b
	y = T
	z = t
	A = u
x:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(v == 1) != 0 {
		goto y
	}
	X = o
z:
	ba = m.G1
	if ba == 0 {
		goto A
	}
b:
	bk = m.G1
	if bk == 1 {
		goto n
	}
	goto a
o:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = aB
	i = aJ
	s = aC
	k = aD
	t = aE
	L = aF
	N = aG
	O = aH
	u = aI
	goto p
c:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ac
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ab
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 36
	goto b
q:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	v = aQ
	goto r
s:
	aS = m.G0
	P = aS - 16
	m.G0 = P
	if i != 0 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Q = aU - aV
	R = b + 144
C:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+180)))
	l = aX
	n = P
	w = Q
	x = aW
	goto t
B:
	aT = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Q = aT
	R = i + 8
	goto C
u:
	m.StepsLeft = e - 1
	aZ = Fn5032(m, l)
	a = m.M
	e = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		Y = b
		Z = l
		aa = t
		ab = u
		ac = 0
		goto c
	}
	T = aZ
	goto v
w:
	U = b + 240
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	a3 = a2 | 4096
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	V = b + 260
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	o = a6
	y = V
	z = a4
	A = a5
	goto x
y:
	m.StepsLeft = e - 1
	a8 = Fn3992(m, z, A, x, w, o, s, k)
	a = m.M
	e = m.StepsLeft
	W = 1
	a9 = m.G1
	if a9 == W {
		Y = o
		Z = y
		aa = z
		ab = A
		ac = W
		goto c
	}
	X = a8
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	m.G0 = n + 16
	goto b
m:
	m.G0 = h + 16
	m.StepsLeft = e
	return r
}
func Fn6256(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, ac, ad, ae, af, ag, o, ah, ai, aj, p, d, q, ak, al, am int32
	var an, ao, ap, aq, D, ar, as, E, i, F, G, at, H, g, au, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, aE, aF, aG, aH, b, h, r int32
	var j, s, I, J, K, t, aI, aJ, aK, aL, aM, aN, aO, u, aP, aQ int32
	var L, aR, aS, aT, N, O, aU, aV, k, l, v, w, aW, P, aX, aY int32
	var Q, aZ, R, a0, a1, S, a2, a3, a4, n, x, y, z, a5, a6, T int32
	var a7, U, a8, V, W, X, Y, Z, a9, ba, bb, bc, bd, be, f, bf int32
	var bg, bh, bi, bj, bk, aa, ab, bl, bm, bn, A, bo, bp, bq, br, bs int32
	var bt, B, bu, bv, bw int32
	C = 0
	ac = m.G1
	if ac == 2 {
		goto d
	}
	p = l0
	d = l1
	q = C
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	D = C
g:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	i = E
	F = base.B2i32(E&32512 != 20224)
j:
	if F != 0 {
		goto k
	}
	G = 1
l:
	if G != 0 {
		goto m
	}
	ab = i
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = ah
	d = ai
	q = aj
	goto e
p:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	m.StepsLeft = c
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = aq
	goto g
h:
	i = q
	F = q
	goto j
i:
	m.StepsLeft = c
	return 0
k:
	G = ar
	goto l
m:
	at = m.G1
	H = 0
	if base.B2i32(at == H)|base.B2i32(D == H) != 0 {
		goto q
	}
r:
	bj = m.G1
	if bj != 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = bk
t:
	ab = aa
	goto n
q:
	g = 0
	au = m.G1
	if au == 2 {
		goto u
	}
	b = p
	h = g
	r = 16845688
	j = g
	s = g
	I = g
	J = g
	K = g
	t = g
v:
	aI = m.G1
	if aI == 2 {
		goto w
	}
	u = g
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	k = h
	l = I
	v = J
	w = K
z:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(u == P) != 0 {
		goto A
	}
	Q = k
B:
	aZ = m.G1
	if aZ == 0 {
		goto C
	}
	n = b
	x = Q
	y = s
	z = t
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
	U = n
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
a:
	bi = m.G1
	if bi == 1 {
		goto p
	}
	goto r
u:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 36
	ay = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = az
	h = aH
	r = aA
	j = aB
	s = aC
	I = aD
	J = aE
	K = aF
	t = aG
	goto v
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 36
	goto a
w:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	u = aO
	goto x
y:
	aQ = m.G0
	L = aQ - 16
	m.G0 = L
	if h != 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+36)))
	N = aS - aT
	O = b + 144
I:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+180)))
	k = aV
	l = L
	v = N
	w = aU
	goto z
H:
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	N = aR
	O = h + 8
	goto I
A:
	m.StepsLeft = c - 1
	aX = Fn5032(m, k)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		V = b
		W = k
		X = s
		Y = t
		Z = 0
		goto b
	}
	Q = aX
	goto B
C:
	R = b + 240
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	a1 = a0 | 4096
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	S = b + 260
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+152)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	n = a4
	x = S
	y = a2
	z = a3
	goto D
E:
	m.StepsLeft = c - 1
	a6 = Fn3992(m, y, z, w, v, n, r, j)
	a = m.M
	c = m.StepsLeft
	T = 1
	a7 = m.G1
	if a7 == T {
		V = n
		W = x
		X = y
		Y = z
		Z = T
		goto b
	}
	U = a6
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	m.G0 = l + 16
	goto a
s:
	aa = i
	goto t
o:
	if ab&32512 != 11008 {
		A = d
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if bm != 0 {
		A = d
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+24)))
	A = bn
c:
	m.StepsLeft = c
	return A
}
func Fn6294(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, v, w, x, y, f, z, A, B, c, e, l, C, D, E int32
	var F, G, H, I, g, J, n, K, h, L, o, N, O, d, P, i int32
	var Q, p, R, q, S, r, s, t, T, U, V, W, X, Y, j, Z int32
	var aa, ab int32
	k = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	e = l1
	l = k
d:
	C = m.G1
	if C == 2 {
		goto e
	}
	g = k
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	h = l
h:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(g == o) != 0 {
		goto i
	}
	d = h
j:
	P = m.G1
	if P == 0 {
		goto k
	}
	p = e
l:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = z
	e = B
	l = A
	goto d
b:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 12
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
	g = I
	goto f
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+256))))
	K = base.B2i32(n&16 == 0)
	if n&16 == 0 {
		goto a
	}
	h = K
	goto h
i:
	m.StepsLeft = b - 1
	N = Fn4592(m, 8)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		r = e
		s = h
		t = 0
		goto b
	}
	d = N
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	i = c + 268
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	p = i
	goto l
m:
	m.StepsLeft = b - 1
	Fn6344(m, c, 16806283)
	a = m.M
	b = m.StepsLeft
	q = 1
	S = m.G1
	if S == q {
		r = p
		s = d
		t = q
		goto b
	}
	goto a
	goto a
}
func Fn6355(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, p, q, r, s, t, f, u, v, w, b, g, j, x, y, z int32
	var A, B, C, D, k, E, F, d, l, G, n, H, e, I, o, J int32
	var K, L, N, O, P, Q, R, h, S, T, U int32
	i = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	b = l0
	g = l1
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
	e = j
f:
	I = m.G1
	o = 0
	if base.B2i32(I == o)|base.B2i32(k == o) != 0 {
		goto g
	}
h:
	K = m.G1
	if K == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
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
	b = u
	g = v
	j = w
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
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 12
	m.StepsLeft = c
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
	F = m.G0
	d = F - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	G = *(*int32)(unsafe.Add(a, uint32(b+40)))
	n = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G - n
	H = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H - n
	e = d
	goto f
g:
	m.StepsLeft = c - 1
	Fn6219(m, b, e, g)
	a = m.M
	c = m.StepsLeft
	J = m.G1
	if J == 1 {
		goto k
	}
	goto h
i:
	m.G0 = e + 16
	goto j
}
func Fn6644(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, x, y, e, z, A, B, f, k, l, C, D, E int32
	var F, G, H, I, n, J, K, g, o, p, q, r, L, h, c, i int32
	var N, s, O, P, t, Q, R, S, T, U, V, W, j, X, Y, Z int32
	d = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	f = l0
	k = d
	l = d
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	n = d
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	c = k
	i = l
g:
	N = m.G1
	s = 0
	if base.B2i32(N == s)|base.B2i32(n == s) != 0 {
		goto h
	}
	t = c
i:
	Q = m.G1
	if Q == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = z
	k = B
	l = A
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
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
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
	n = I
	goto e
f:
	K = m.G0
	g = K - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	if o != 0 {
		h = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(p+28)))
	if r == q {
		h = q
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+12)))
	h = L
a:
	c = h
	i = g
	goto g
h:
	m.StepsLeft = b - 1
	O = Fn6629(m, f, c)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto k
	}
	t = O
	goto i
j:
	m.G0 = i + 16
	m.StepsLeft = b
	return t
}
func Fn6673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, at, au, av, f, aw, ax, ay, az, d, v, g, h, aA, aB int32
	var aC, aD, aE, aF, aG, i, aH, aI, R, aJ, S, w, aK, aL, aM, aN int32
	var aO, j, aP, aQ, aR, aS, x, y, z, A, aT, aU, aV, aW, aX, aY int32
	var aZ, B, a0, T, a1, a2, c, a3, U, a4, a5, V, C, a6, W, a7 int32
	var a8, X, Y, Z, a9, ba, bb, bc, bd, be, k, bf, bg, bh, aa, bi int32
	var l, bj, ab, bk, bl, bm, bn, bo, D, bp, bq, br, E, F, ac, bs int32
	var bt, bu, bv, bw, bx, by, G, bz, bA, e, bB, n, o, bC, ad, bD int32
	var bE, ae, bF, p, bG, H, bH, bI, af, bJ, ag, ah, bK, bL, bM, bN int32
	var bO, bP, I, bQ, bR, bS, ai, aj, bT, J, bU, ak, bV, bW, bX, bY int32
	var bZ, K, b0, b1, b2, q, r, al, b3, b4, b5, b6, b7, b8, b9, L int32
	var ca, s, cb, cc, t, cd, am, ce, cf, an, cg, ao, ch, ci, ap, aq int32
	var cj, ck, cl, cm, cn, co, N, cp, cq, cr, cs, ct, O, P, Q, cu int32
	var cv, cw, cx, cy, cz, u, cA, cB, cC int32
	_ = ce
	ar = m.G1
	if ar == 2 {
		goto g
	}
	d = l0
	v = l1
	g = l2
	h = l3
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	i = 0
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
l:
	aJ = m.G1
	S = 0
	if base.B2i32(aJ == S)|base.B2i32(i == S) != 0 {
		goto m
	}
	l = g
n:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	J = d
p:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
r:
	ct = m.G1
	if ct == 0 {
		goto s
	}
	m.StepsLeft = b
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = aw
	v = ax
	g = ay
	h = az
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = Q
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	m.StepsLeft = b
	return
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
	R = aI - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = h
	goto l
m:
	w = 0
	aK = m.G1
	if aK == 2 {
		goto t
	}
	x = g
	y = h
	z = w
	A = w
u:
	aT = m.G1
	if aT == 2 {
		goto v
	}
	B = w
w:
	a0 = m.G1
	T = 0
	if base.B2i32(a0 == T)|base.B2i32(B == T) != 0 {
		goto x
	}
	c = A
y:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	C = z
A:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(B == 1) != 0 {
		goto B
	}
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bi = m.G1
	if bi == 1 {
		O = d
		P = g
		Q = 0
		goto a
	}
	l = aa
	goto n
t:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = aP
	y = aS
	z = aQ
	A = aR
	goto u
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
	aa = 0
	goto b
v:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	B = aZ
	goto w
x:
	m.StepsLeft = b - 1
	a1 = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		X = z
		Y = A
		Z = 0
		goto c
	}
	c = a1
	goto y
z:
	U = c + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a4&32 != 0 {
		goto E
	}
	V = U
F:
	C = V
	goto A
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a5
	goto F
B:
	m.StepsLeft = b - 1
	Fn7445(m, c, C, x, y)
	a = m.M
	b = m.StepsLeft
	W = 1
	a7 = m.G1
	if a7 == W {
		X = C
		Y = c
		Z = W
		goto c
	}
	goto C
D:
	aa = c
	goto b
o:
	ab = 0
	bk = m.G1
	if bk == 2 {
		goto G
	}
	E = d
	F = l
	ac = ab
H:
	bs = m.G1
	if bs == 2 {
		goto I
	}
	G = ab
J:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	n = F
	o = ac
L:
	bC = m.G1
	ad = 0
	if base.B2i32(bC == ad)|base.B2i32(G == ad) != 0 {
		goto M
	}
	ae = n
N:
	bF = m.G1
	if bF != 0 {
		goto O
	}
	p = o + 8
P:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(G == 1) != 0 {
		goto Q
	}
	af = p
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 1
	bT = m.G1
	if bT == aj {
		O = d
		P = l
		Q = aj
		goto a
	}
	J = ai
	goto p
G:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = bp
	F = br
	ac = bq
	goto H
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ah
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	ai = 0
	goto d
I:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	G = by
	goto J
K:
	bA = m.G0
	e = bA - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bB
	n = e + 8
	o = e
	goto L
M:
	m.StepsLeft = b - 1
	bD = Fn7606(m, n)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ag = n
		ah = 0
		goto e
	}
	ae = bD
	goto N
O:
	p = ae
	goto P
Q:
	H = 1
	m.StepsLeft = b - 1
	bH = Fn6087(m, H, p, E)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == H {
		ag = p
		ah = H
		goto e
	}
	af = bH
	goto R
S:
	m.G0 = o + 16
	ai = af
	goto d
q:
	ak = 0
	bV = m.G1
	if bV == 2 {
		goto T
	}
	q = J
	r = v
	al = ak
U:
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	L = ak
W:
	ca = m.G1
	if ca != 0 {
		goto X
	}
	s = base.B2i32(r == 2)
Y:
	cb = m.G1
	if cb == 0 {
		goto Z
	}
	t = s
aa:
	cd = m.G1
	am = 0
	if base.B2i32(cd == am)|base.B2i32(L == am) != 0 {
		goto ab
	}
ac:
	an = t
ad:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(L == 1) != 0 {
		goto ae
	}
af:
	ci = m.G1
	if ci == 0 {
		goto ag
	}
ah:
	cs = m.G1
	if cs == 1 {
		O = J
		P = l
		Q = 2
		goto a
	}
	goto r
T:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	q = b0
	r = b1
	al = b2
	goto U
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aq
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ap
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto ah
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	L = b9
	goto W
X:
	s = al
	goto Y
Z:
	if s != 0 {
		an = s
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, _consts[60]))
	t = cc
	goto aa
ab:
	m.StepsLeft = b - 1
	ce = Fn8500(m, q, t, r)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		ap = t
		aq = 0
		goto f
	}
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn4122(m, q)
	a = m.M
	b = m.StepsLeft
	ao = 1
	ch = m.G1
	if ch == ao {
		ap = an
		aq = ao
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, h, A, B, C, d, e, c, D, E, F, G int32
	var H, I, J, i, K, l, L, N, j, O, f, P, g, Q, R, n int32
	var S, o, T, p, q, U, V, r, s, W, t, u, X, Y, Z, aa int32
	var ab, ac, k, ad, ae, af int32
	v = m.G1
	if v == 2 {
		goto b
	}
	d = l0
	e = l1
	c = l2
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	i = 0
e:
	K = m.G1
	l = 0
	if base.B2i32(K == l)|base.B2i32(i == l) != 0 {
		goto f
	}
	j = d
g:
	O = m.G1
	if O != 0 {
		goto h
	}
	f = base.B2i32(j == 0)
i:
	P = m.G1
	if P == 0 {
		goto j
	}
	g = f
k:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	o = e
m:
	T = m.G1
	if o != 0 {
		goto n
	}
	p = 1
o:
	if p == 0 {
		s = g
		goto p
	}
	q = g
q:
	U = m.G1
	if U == 0 {
		goto r
	}
	r = q
s:
	s = r
p:
	W = m.G1
	if W == 0 {
		goto t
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
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = A
	e = B
	c = C
	goto c
a:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 12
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
	i = J
	goto e
f:
	m.StepsLeft = b - 1
	L = Fn6676(m, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		t = d
		u = 0
		goto a
	}
	j = L
	goto g
h:
	f = j
	goto i
j:
	if f != 0 {
		q = f
		goto q
	}
	g = 0
	goto k
l:
	m.StepsLeft = b - 1
	R = Fn6676(m, e, c)
	a = m.M
	b = m.StepsLeft
	n = 1
	S = m.G1
	if S == n {
		t = g
		u = n
		goto a
	}
	o = R
	goto m
n:
	p = T
	goto o
r:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(V)
	r = 1
	goto s
t:
	m.StepsLeft = b
	return s
}
func Fn6693(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ad, ae, af, ag, ah, i, ai, aj, ak, al, j, F, G, H, am int32
	var an, ao, ap, aq, ar, as, I, at, au, w, J, av, k, x, y, z int32
	var aw, K, l, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, n, o int32
	var L, N, O, aH, aI, aJ, aK, aL, aM, aN, e, aO, P, aP, Q, R int32
	var aQ, aR, A, S, aS, p, c, B, C, aT, T, aU, aV, D, aW, aX int32
	var q, U, E, aY, aZ, V, a0, f, a1, a2, a3, a4, W, a5, a6, r int32
	var a7, a8, a9, s, ba, X, Y, bb, Z, aa, bc, t, u, bd, be, bf int32
	var bg, bh, bi, g, bj, bk, bl, ab, bm, ac, bn, bo, bp, bq, br, bs int32
	var bt, v, bu, bv, bw int32
	h = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	j = l0
	F = h
	G = h
	H = h
d:
	am = m.G1
	if am == 2 {
		goto e
	}
	I = h
f:
	at = m.G1
	if at == 0 {
		goto g
	}
	k = j
	x = F
	y = G
	z = H
h:
	aw = m.G1
	K = 0
	if base.B2i32(aw == K)|base.B2i32(I == K) != 0 {
		goto i
	}
	ac = k
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	j = ai
	F = al
	G = aj
	H = ak
	goto d
l:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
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
	I = as
	goto f
g:
	au = m.G0
	w = au - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	k = av
	x = J
	y = w
	z = j + 4
	goto h
i:
	l = 0
	ax = m.G1
	if ax == 2 {
		goto m
	}
	n = x
	o = k
	L = l
	N = l
	O = l
n:
	aH = m.G1
	if aH == 2 {
		goto o
	}
	e = l
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	p = o
	c = L
	B = N
	C = O
r:
	aT = m.G1
	T = 0
	if base.B2i32(aT == T)|base.B2i32(e == T) != 0 {
		goto s
	}
	D = p
t:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto u
	}
	q = base.B2i32(D == 0)
v:
	if q != 0 {
		goto w
	}
	U = 1
x:
	if U != 0 {
		goto y
	}
	Y = q
z:
	bb = m.G1
	if bb != 0 {
		goto A
	}
	Z = 10
B:
	aa = Z
C:
	bc = m.G1
	if bc == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = m.G1
	if bm == 1 {
		goto l
	}
	ac = ab
	goto j
m:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aC
	o = aG
	L = aD
	N = aE
	O = aF
	goto n
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = u
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ab = 0
	goto b
o:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if P != 0 {
		goto E
	}
	Q = 0
F:
	R = o + 20
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if aQ&1 == 0 {
		goto G
	}
	A = R
H:
	S = A + 4
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	p = aS
	c = Q
	B = A
	C = S
	goto r
E:
	aP = *(*int32)(unsafe.Add(a, uint32(P+12)))
	Q = aP
	goto F
G:
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	A = aR
	goto H
s:
	m.StepsLeft = b - 1
	aU = Fn6761(m, c, p)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = p
		u = 0
		goto a
	}
	D = aU
	goto t
u:
	q = D
	goto v
w:
	U = aW
	goto x
y:
	E = q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	f = E
K:
	a1 = m.G1
	if base.B2i32(a1 == 0)&base.B2i32(f != 10) != 0 {
		aa = f
		goto C
	}
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
	W = f
M:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	r = W
O:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	s = r
Q:
	ba = m.G1
	if s != 0 {
		goto R
	}
	X = 1
S:
	if X == 0 {
		E = s
		goto I
	}
	Y = s
	goto z
J:
	m.StepsLeft = b - 1
	aZ = Fn6635(m, c, B)
	a = m.M
	b = m.StepsLeft
	V = 1
	a0 = m.G1
	if a0 == V {
		t = E
		u = V
		goto a
	}
	f = aZ
	goto K
L:
	m.StepsLeft = b - 1
	a3 = Fn6636(m, n, c, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		t = f
		u = 2
		goto a
	}
	W = a3
	goto M
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	r = a6
	goto O
P:
	m.StepsLeft = b - 1
	a8 = Fn6761(m, c, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = r
		u = 3
		goto a
	}
	s = a8
	goto Q
R:
	X = ba
	goto S
A:
	Z = Y
	goto B
D:
	ab = aa
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	m.G0 = y + 16
	m.StepsLeft = b
	return 2
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, z, i, A, B, g, j, C, D, E, F, G, H int32
	var I, k, J, K, L, l, c, d, N, n, O, o, e, P, p, h int32
	var Q, R, q, S, r, f, T, s, t, U, V, W, X, Y, Z, aa int32
	var u, ab, ac, ad int32
	v = m.G1
	if v == 2 {
		goto b
	}
	g = l0
	j = l1
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	k = 0
e:
	J = m.G1
	if J == 0 {
		goto f
	}
	c = g
	d = j
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	e = d
i:
	P = m.G1
	p = 0
	if base.B2i32(P == p)|base.B2i32(k == p) != 0 {
		goto j
	}
	q = c
k:
	S = m.G1
	if q != 0 {
		goto l
	}
	r = 1
m:
	if r == 0 {
		t = e
		goto n
	}
	f = e
a:
	T = m.G1
	if T != 0 {
		goto o
	}
	s = 6
p:
	t = s
n:
	U = m.G1
	if U == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = A
	j = B
	goto c
r:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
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
	k = I
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	l = *(*int32)(unsafe.Add(a, uint32(L-12)))
	c = l
	d = base.B2i32(l == 0)
	goto g
h:
	if d != 0 {
		f = d
		goto a
	}
	n = c & 3
	if n != 0 {
		f = n
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	o = O & 1
	if o != 0 {
		f = o
		goto a
	}
	e = 0
	goto i
j:
	h = 0
	m.StepsLeft = b - 1
	Q = Fn6660(m, c, 3716, h, h)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto r
	}
	q = Q
	goto k
l:
	r = S
	goto m
o:
	s = f
	goto p
q:
	m.StepsLeft = b
	return t
}
func Fn6748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Q, R, S, T, U, u, V, W, v, w, X, Y, Z, aa, ab int32
	var ac, ad, x, ae, af, y, f, z, ag, ah, j, ai, A, k, g, aj int32
	var B, h, ak, al, am, an, ao, d, ap, aq, ar, as, at, l, i, C int32
	var n, D, au, av, aw, ax, ay, az, aA, o, aB, E, p, q, r, aC int32
	var F, aD, aE, c, aF, G, aG, aH, H, s, aI, I, aJ, aK, J, K int32
	var L, aL, aM, aN, aO, aP, aQ, e, aR, aS, aT, N, aU, O, aV, aW int32
	var aX, aY, aZ, a0, a1, P, a2, a3, a4 int32
	var a5 int64
	t = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	v = l0
	w = t
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	x = t
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	k = v
	g = w
h:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(x == B) != 0 {
		goto i
	}
	O = k
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = V
	w = W
	goto d
l:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(P))) = k
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = g
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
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
	x = ad
	goto f
g:
	af = m.G0
	y = 16
	f = af - y
	m.G0 = f
	z = l1 + 20
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	if ag&1 == 0 {
		goto m
	}
	j = z
n:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int64)(unsafe.Add(a, uint32(ai+8)))
	A = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = a5
	k = A
	g = f
	goto h
m:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	j = ah
	goto n
i:
	h = 0
	ak = m.G1
	if ak == 2 {
		goto o
	}
	l = 16941229
	i = g
	C = h
	n = h
	D = h
p:
	au = m.G1
	if au == 2 {
		goto q
	}
	o = h
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
	q = C
	r = D
t:
	aC = m.G1
	F = 0
	if base.B2i32(aC == F)|base.B2i32(o == F) != 0 {
		goto u
	}
	c = q
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	s = n
x:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(o == 1) != 0 {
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
a:
	aU = m.G1
	if aU == 1 {
		goto l
	}
	O = N
	goto j
o:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 20
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = ap
	i = at
	C = aq
	n = ar
	D = as
	goto p
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	N = 0
	goto a
q:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	o = aA
	goto r
s:
	E = m.G0
	p = E - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	q = E
	r = p
	goto t
u:
	m.StepsLeft = b - 1
	aD = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		J = q
		K = n
		L = 0
		goto b
	}
	c = aD
	goto v
w:
	G = c + 16
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aG&32 != 0 {
		goto B
	}
	H = G
C:
	s = H
	goto x
B:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aH
	goto C
y:
	m.StepsLeft = b - 1
	Fn7445(m, c, s, l, i)
	a = m.M
	b = m.StepsLeft
	I = 1
	aJ = m.G1
	if aJ == I {
		J = c
		K = s
		L = I
		goto b
	}
	goto z
A:
	m.G0 = r + 16
	N = c
	goto a
k:
	m.G0 = g + 16
	m.StepsLeft = b
	return O
}
func Fn6799(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, t, u, v, w, x, h, y, z, i, e, A, B, C, D, E int32
	var F, G, f, H, I, j, b, J, k, K, L, l, N, O, n, d int32
	var P, Q, o, R, p, S, q, r, T, U, V, W, X, Y, s, Z int32
	var aa, ab int32
	g = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	i = l0
	e = g
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	f = g
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	b = i
g:
	J = m.G1
	k = 0
	if base.B2i32(J == k)|base.B2i32(f == k) != 0 {
		goto h
	}
	l = e
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	d = l
k:
	P = m.G1
	if base.B2i32(P == 0)|base.B2i32(f == 1) != 0 {
		goto l
	}
	p = d
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 8
	x = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = y
	e = z
	goto c
a:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = c
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	f = G
	goto e
f:
	I = m.G0
	j = I - 32
	m.G0 = j
	b = j
	goto g
h:
	m.StepsLeft = c - 1
	K = Fn6775(m, b, 16, b)
	a = m.M
	c = m.StepsLeft
	L = m.G1
	if L == 1 {
		q = e
		r = 0
		goto a
	}
	l = K
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(O) <= 1 {
		goto o
	}
	n = 4
p:
	d = n
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	n = 5
	goto p
l:
	m.StepsLeft = c - 1
	Q = Fn3274(m, b, d, 4, 0, 66)
	a = m.M
	c = m.StepsLeft
	o = 1
	R = m.G1
	if R == o {
		q = d
		r = o
		goto a
	}
	p = Q
	goto m
n:
	base.MemoryFill(m, b, int32(0), int32(16))
	m.G0 = b + 32
	m.StepsLeft = c
	return p
}
func Fn6815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, v, w, x, y, c, z, A, B, C, h, i, d, n, D int32
	var E, F, G, H, I, J, j, K, L, e, N, o, O, P, f, p int32
	var Q, k, R, q, S, T, r, s, t, U, V, W, X, Y, Z, g int32
	var aa, ab, ac int32
	l = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	h = l0
	i = l1
	d = l2
	n = l
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = l
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	e = n
g:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(j == o) != 0 {
		goto h
	}
	f = e
i:
	if d != 0 {
		goto j
	}
	p = 0
k:
	Q = m.G1
	if Q != 0 {
		goto l
	}
	k = p
m:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	T = m.G1
	if T == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = z
	i = C
	d = A
	n = B
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 16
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
	j = J
	goto e
f:
	L = *(*int32)(unsafe.Add(a, _consts[61]))
	e = L
	goto g
h:
	m.StepsLeft = b - 1
	O = Fn6068(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = d
		s = e
		t = 0
		goto a
	}
	f = O
	goto i
j:
	p = 6
	goto k
l:
	k = d
	goto m
n:
	m.StepsLeft = b - 1
	Fn6816(m, f, h, i, k)
	a = m.M
	b = m.StepsLeft
	q = 1
	S = m.G1
	if S == q {
		r = k
		s = f
		t = q
		goto a
	}
	goto o
p:
	m.StepsLeft = b
	return f
}
func Fn6892(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aM, aN, aO, aP, aQ, T, aR, aS, f, U, aT, aU, aV, aW, aX int32
	var aY, aZ, j, a0, a1, k, a2, V, W, a3, a4, a5, a6, a7, X, a8 int32
	var a9, g, Y, ba, bb, bc, bd, be, bf, bg, B, bh, l, bi, Z, aa int32
	var ab, ac, ad, C, n, bj, ae, bk, bl, D, bm, o, af, bn, bo, ag int32
	var bp, ah, bq, ai, aj, ak, br, bs, bt, bu, bv, bw, al, bx, by, bz int32
	var p, bA, q, bB, bC, r, bD, am, bE, bF, bG, bH, bI, E, bJ, bK int32
	var bL, d, h, an, bM, bN, bO, bP, bQ, bR, bS, s, bT, ao, bU, t int32
	var ap, bV, aq, bW, bX, F, bY, c, bZ, u, b0, b1, b2, b3, ar, b4 int32
	var G, b5, e, b6, b7, b8, as, b9, H, I, J, ca, cb, cc, cd, ce int32
	var cf, K, cg, ch, ci, v, at, cj, w, ck, au, cl, cm, cn, co, cp int32
	var av, cq, cr, i, aw, cs, ct, cu, cv, cw, cx, cy, L, cz, x, cA int32
	var ax, ay, az, aA, aB, N, y, cB, aC, cC, cD, O, cE, z, aD, cF int32
	var cG, aE, cH, aF, cI, aG, aH, aI, cJ, cK, cL, cM, cN, cO, aJ, cP int32
	var cQ, cR, A, cS, aK, cT, P, Q, R, cU, cV, cW, cX, cY, cZ, aL int32
	var c0, c1, c2 int32
	S = 0
	aM = m.G1
	if aM == 2 {
		goto i
	}
	f = l0
	U = S
j:
	aT = m.G1
	if aT == 2 {
		goto k
	}
	j = S
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	k = U
n:
	a2 = m.G1
	V = 0
	if base.B2i32(a2 == V)|base.B2i32(j == V) != 0 {
		goto o
	}
	q = k
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	r = f
r:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	w = r
t:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	aK = w
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 8
	aQ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f = aR
	U = aS
	goto j
d:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = R
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Q
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	m.StepsLeft = b
	return 0
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	j = aZ
	goto l
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	k = a1
	goto n
o:
	W = 0
	a3 = m.G1
	if a3 == 2 {
		goto x
	}
	g = k
	Y = W
y:
	ba = m.G1
	if ba == 2 {
		goto z
	}
	B = W
A:
	bh = m.G1
	if bh != 0 {
		goto B
	}
	l = base.B2i32(g&1 == 0)
C:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	C = g
	n = l
E:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(B == ae) != 0 {
		goto F
	}
	D = C
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	o = D
	af = n
I:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(B == 1) != 0 {
		goto J
	}
	ah = o
K:
	bq = m.G1
	if bq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bA = m.G1
	if bA == 1 {
		P = f
		Q = k
		R = 0
		goto d
	}
	q = p
	goto p
x:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g = a8
	Y = a9
	goto y
g:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ak
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 8
	p = 0
	goto a
z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	B = bg
	goto A
B:
	l = Y
	goto C
D:
	if l != 0 {
		o = g
		af = l
		goto I
	}
	Z = 0
	aa = g >> 1
	ab = Z - aa
	ac = base.B2i32(aa == -1073741824)
	if ac != Z {
		C = ac
		n = ab
		goto E
	}
	ad = 1
	p = ab<<(uint(ad)%32) | ad
	goto a
F:
	m.StepsLeft = b - 1
	bk = Fn3269(m, n)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ai = C
		aj = n
		ak = 0
		goto g
	}
	D = bk
	goto G
H:
	p = D
	goto a
J:
	m.StepsLeft = b - 1
	bo = Fn3308(m, o)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bp = m.G1
	if bp == ag {
		ai = o
		aj = af
		ak = ag
		goto g
	}
	ah = bo
	goto K
L:
	p = ah
	goto a
q:
	bC = *(*int32)(unsafe.Add(a, uint32(f+16)))
	r = bC
	goto r
s:
	am = 0
	bE = m.G1
	if bE == 2 {
		goto M
	}
	d = q
	h = r
	an = am
N:
	bM = m.G1
	if bM == 2 {
		goto O
	}
	s = am
P:
	bT = m.G1
	ao = 1
	bU = m.G1
	if bU != 0 {
		goto Q
	}
	t = base.B2i32(d&ao == 0)
R:
	if t != 0 {
		goto S
	}
	ap = ao
T:
	if ap != 0 {
		goto U
	}
	c = d
V:
	bZ = m.G1
	if bZ != 0 {
		goto W
	}
	u = base.B2i32(c == 0)
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
Z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(s == 1) != 0 {
		goto aa
	}
	G = c
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	e = G
e:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(s == 2) != 0 {
		goto ad
	}
	as = e
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	cj = m.G1
	if cj == at {
		P = r
		Q = q
		R = at
		goto d
	}
	w = v
	goto t
M:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = bJ
	h = bL
	an = bK
	goto N
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = J
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(K))) = H
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	v = 0
	goto b
O:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	s = bS
	goto P
Q:
	t = an
	goto R
S:
	ap = bT
	goto T
U:
	bV = m.G1
	aq = 0
	if base.B2i32(bV == aq)|base.B2i32(s == aq) != 0 {
		goto ag
	}
	F = d
ah:
	bY = m.G1
	if bY == 0 {
		goto ai
	}
	c = F
	goto V
ag:
	m.StepsLeft = b - 1
	bW = Fn5912(m, d, h, 3697)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		H = d
		I = t
		J = 0
		goto f
	}
	F = bW
	goto ah
ai:
	v = F
	goto b
W:
	u = t
	goto X
Y:
	if u != 0 {
		e = c
		goto e
	}
	if c&2 != 0 {
		e = c
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 10 {
		e = c
		goto e
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn3321(m, c, h)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b4 = m.G1
	if b4 == ar {
		H = c
		I = u
		J = ar
		goto f
	}
	G = b3
	goto ab
ac:
	v = G
	goto b
ad:
	m.StepsLeft = b - 1
	b7 = Fn5943(m, e, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		H = e
		I = u
		J = 2
		goto f
	}
	as = b7
	goto ae
af:
	v = as
	goto b
u:
	au = 0
	cl = m.G1
	if cl == 2 {
		goto aj
	}
	i = w
	aw = au
ak:
	cs = m.G1
	if cs == 2 {
		goto al
	}
	L = au
am:
	cz = m.G1
	if cz != 0 {
		goto an
	}
	x = base.B2i32(i&1 == 0)
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	N = i
	y = x
aq:
	cB = m.G1
	aC = 0
	if base.B2i32(cB == aC)|base.B2i32(L == aC) != 0 {
		goto ar
	}
	O = N
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	z = O
	aD = y
au:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(L == 1) != 0 {
		goto av
	}
	aF = z
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = m.G1
	if cS == 1 {
		P = w
		Q = q
		R = 2
		goto d
	}
	aK = A
	goto v
aj:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(av)))
	cr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	i = cq
	aw = cr
	goto ak
h:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aH
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	A = 0
	goto c
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	L = cy
	goto am
an:
	x = aw
	goto ao
ap:
	if x != 0 {
		z = i
		aD = x
		goto au
	}
	ax = 0
	ay = i >> 1
	az = ax - ay
	aA = base.B2i32(ay == -1073741824)
	if aA != ax {
		N = aA
		y = az
		goto aq
	}
	aB = 1
	A = az<<(uint(aB)%32) | aB
	goto c
ar:
	m.StepsLeft = b - 1
	cC = Fn3269(m, y)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aG = N
		aH = y
		aI = 0
		goto h
	}
	O = cC
	goto as
at:
	A = O
	goto c
av:
	m.StepsLeft = b - 1
	cG = Fn3308(m, z)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cH = m.G1
	if cH == aE {
		aG = z
		aH = aD
		aI = aE
		goto h
	}
	aF = cG
	goto aw
ax:
	A = aF
	goto c
w:
	m.StepsLeft = b
	return aK
}
func Fn6938(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, w, x, y, i, z, A, j, k, B, C, D, E, F int32
	var G, H, l, I, J, n, f, g, K, L, h, c, N, o, d, O int32
	var p, P, Q, q, R, S, r, s, T, U, V, W, X, Y, Z, t int32
	var aa, ab, ac int32
	e = 0
	u = m.G1
	if u == 2 {
		goto a
	}
	j = e
	k = e
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = e
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = j
	c = k
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	d = h
h:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(l == p) != 0 {
		goto i
	}
	q = d
j:
	R = m.G1
	if R != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = S
l:
	s = r
m:
	T = m.G1
	if T == 0 {
		goto n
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
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = z
	k = A
	goto b
o:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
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
	f = J - n
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g+n)))
	L = *(*int32)(unsafe.Add(a, uint32(g+20)))
	h = K & (L ^ -1)
	c = f
	goto f
g:
	o = 0
	if h == o {
		s = o
		goto m
	}
	d = c + 8
	goto h
i:
	m.StepsLeft = b - 1
	P = Fn4148(m, 3920, 2, d)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto o
	}
	q = P
	goto j
k:
	r = q
	goto l
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
}
func Fn6960(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, u, v, w, c, x, y, z, A, B, C, D, g int32
	var E, d, F, h, i, j, G, H, k, I, l, e, J, f, K, n int32
	var o, L, N, O, P, Q, R, S, p, T, U, V, W, X int32
	q = m.G1
	if q == 2 {
		goto b
	}
	c = l0
c:
	x = m.G1
	if x == 2 {
		goto d
	}
	g = 0
e:
	E = m.G1
	if E == 0 {
		goto f
	}
	f = c
g:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(g == n) != 0 {
		goto h
	}
i:
	N = m.G1
	if N == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	goto c
k:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	p = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + p
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + p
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
	g = D
	goto e
f:
	d = 2
	if l1 == d {
		e = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if F == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if h <= c {
		e = d
		goto a
	}
	if c < 0 {
		goto m
	}
	j = c
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if G&32 != 0 {
		goto o
	}
	k = l1 + 36
p:
	I = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if I != -1 {
		goto q
	}
	l = 0
r:
	e = l
a:
	m.StepsLeft = b
	return e
l:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	f = J
	goto g
m:
	i = c + h
	if i <= 0 {
		e = d
		goto a
	}
	j = i
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	k = H
	goto p
q:
	l = 6
	goto r
h:
	o = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16910062, o)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto k
	}
	goto i
j:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7008(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, L, N, O, P, Q, R, S, d, T, U, V, W, X, Y, Z int32
	var i, aa, ab, s, ac, j, t, ad, ae, u, af, v, k, ag, ah, ai int32
	var aj, ak, l, al, am, an, c, w, x, ao, ap, aq, ar, as, at, au int32
	var n, av, aw, y, z, f, ax, g, e, ay, A, az, aA, o, aB, aC int32
	var aD, B, aE, C, aF, D, E, aG, aH, aI, aJ, aK, aL, p, aM, aN int32
	var aO, F, aP, q, aQ, h, aR, aS, G, aT, H, aU, I, J, aV, aW int32
	var aX, aY, aZ, K, a0, a1, a2, a3, a4 int32
	r = 0
	L = m.G1
	if L == 2 {
		goto g
	}
	d = l0
h:
	T = m.G1
	if T == 2 {
		goto i
	}
	i = r
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	s = r
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
n:
	af = m.G1
	v = 0
	if base.B2i32(af == v)|base.B2i32(i == v) != 0 {
		goto o
	}
	q = d
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	h = q
r:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	H = h
t:
	aU = m.G1
	if aU == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	d = S
	goto h
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	K = 4
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + K
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = I
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + K
	m.StepsLeft = b
	return 0
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	i = Z
	goto j
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	s = base.B2i32(ab&2 == 0)
	goto l
m:
	if s != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if j == 0 {
		goto c
	}
	t = j + 16
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ad&32 != 0 {
		goto v
	}
	u = t
w:
	if u != 0 {
		h = d
		goto r
	}
c:
	goto n
v:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ae
	goto w
o:
	k = 0
	ag = m.G1
	if ag == 2 {
		goto x
	}
	c = d
	w = k
	x = k
y:
	ao = m.G1
	if ao == 2 {
		goto z
	}
	n = k
A:
	av = m.G1
	if av == 0 {
		goto B
	}
	g = w
	e = x
C:
	ay = m.G1
	A = 0
	if base.B2i32(ay == A)|base.B2i32(n == A) != 0 {
		goto D
	}
	o = g
E:
	aB = m.G1
	if aB == 0 {
		goto F
	}
G:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	C = c
I:
	aF = m.G1
	if aF == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aP = m.G1
	if aP == 1 {
		I = d
		J = 0
		goto b
	}
	q = F
	goto p
x:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 12
	ak = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = al
	w = an
	x = am
	goto y
e:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	F = 0
	goto d
z:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	n = au
	goto A
B:
	aw = m.G0
	y = aw - 16
	m.G0 = y
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	f = c + 4
a:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ax
	e = y
	goto C
f:
	switch c {
	case 0:
		f = 18725124
		goto a
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	z = 18726620
N:
	f = z
	goto a
L:
	f = 18725120
	goto a
K:
	f = 18725116
	goto a
M:
	z = 18725052
	goto N
D:
	m.StepsLeft = b - 1
	az = Fn8438(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = g
		E = 0
		goto e
	}
	o = az
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	goto G
H:
	m.StepsLeft = b - 1
	aD = Fn7449(m, 16941092, e)
	a = m.M
	b = m.StepsLeft
	B = 1
	aE = m.G1
	if aE == B {
		D = o
		E = B
		goto e
	}
	C = aD
	goto I
J:
	m.G0 = e + 16
	F = C
	goto d
q:
	m.StepsLeft = b
	return q
s:
	m.StepsLeft = b - 1
	aS = Fn6955(m, h)
	a = m.M
	b = m.StepsLeft
	G = 1
	aT = m.G1
	if aT == G {
		I = h
		J = G
		goto b
	}
	H = aS
	goto t
u:
	m.StepsLeft = b
	return H
}
func Fn7009(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, D, E, F, G, H, I, J, d, K, L, N, O, P, Q, R int32
	var h, S, T, k, U, e, l, V, W, n, X, f, Y, o, p, Z int32
	var aa, g, ab, q, ac, ad, ae, af, ag, r, ah, ai, c, s, aj, ak int32
	var al, am, an, ao, ap, t, aq, ar, i, as, u, at, au, v, av, aw int32
	var ax, ay, az, aA, aB, w, aC, aD, aE, x, y, aF, z, aG, A, B int32
	var aH, aI, aJ, aK, aL, C, aM, aN, aO, aP, aQ int32
	j = 0
	D = m.G1
	if D == 2 {
		goto d
	}
	d = l0
e:
	K = m.G1
	if K == 2 {
		goto f
	}
	h = j
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	k = j
i:
	U = m.G1
	if U == 0 {
		goto j
	}
	f = d
k:
	Y = m.G1
	o = 0
	if base.B2i32(Y == o)|base.B2i32(h == o) != 0 {
		goto l
	}
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	g = f
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	z = g
q:
	aG = m.G1
	if aG == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	d = J
	goto e
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = B
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + C
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = A
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + C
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
	h = R
	goto g
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = base.B2i32(T&2 == 0)
	goto i
j:
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if e == 0 {
		goto b
	}
	l = e + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if V&32 != 0 {
		goto s
	}
	n = l
t:
	if n != 0 {
		g = e
		goto o
	}
b:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	f = X
	goto k
s:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	n = W
	goto t
l:
	p = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16832559, p)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		A = f
		B = p
		goto a
	}
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	q = 0
	ac = m.G1
	if ac == 2 {
		goto u
	}
	c = g
	s = q
v:
	aj = m.G1
	if aj == 2 {
		goto w
	}
	t = q
x:
	aq = m.G1
	if aq == 0 {
		goto y
	}
	i = s
z:
	as = m.G1
	u = 0
	if base.B2i32(as == u)|base.B2i32(t == u) != 0 {
		goto A
	}
	v = c
B:
	av = m.G1
	if av == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = 1
	aF = m.G1
	if aF == y {
		A = g
		B = y
		goto a
	}
	z = x
	goto q
u:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 8
	ag = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ah
	s = ai
	goto v
D:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 8
	x = 0
	goto c
w:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	t = ap
	goto x
y:
	m.StepsLeft = b - 1
	ar = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	i = ar
	goto z
A:
	m.StepsLeft = b - 1
	at = Fn7557(m, i, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto D
	}
	v = at
	goto B
C:
	x = v
	goto c
r:
	m.StepsLeft = b
	return z
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, x, c, y, z, A, B, C, e, f, g, j int32
	var n, D, E, F, G, H, I, J, o, K, k, p, L, N, l, h int32
	var O, q, P, Q, r, s, R, S, T, U, V, W, X, d, Y, Z int32
	var aa int32
	i = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	e = l0
	f = l1
	g = l2
	j = l3
	n = i
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	o = i
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	k = n
	p = i
f:
	L = m.G1
	if L == 0 {
		goto g
	}
	l = g
	h = k
h:
	O = m.G1
	q = 0
	if base.B2i32(O == q)|base.B2i32(o == q) != 0 {
		goto i
	}
	r = h
j:
	s = r
k:
	R = m.G1
	if R == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 20
	x = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = y
	f = z
	g = A
	j = B
	n = C
	goto b
m:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 20
	m.StepsLeft = b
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
	k = 0
	p = base.B2i32(uint32(g) <= uint32(f))
	goto f
g:
	if p != 0 {
		s = k
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+56)))
	l = g - 1
	h = N
	goto h
i:
	m.StepsLeft = b - 1
	P = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l, j, e)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto m
	}
	r = P
	goto j
l:
	m.StepsLeft = b
	return s
}
func Fn7181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, d, n, o, p, h, i, j, e, q, f int32
	var r, s, t, u int64
	k = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	c = k + 1
	if 32767 < c {
		goto c
	}
	if c < 8 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if c < g {
		f = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn9851(m, l, g<<3)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	p = 1
	h = n
	i = o + p
	j = o
	e = g << (uint(p) % 32)
f:
	if e <= i {
		goto b
	}
	q = (e + (j ^ -1)) << 2
	if q == 0 {
		goto b
	}
	base.MemoryFill(m, h+j<<2+4, int32(0), q)
b:
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = h
	f = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = f
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b
	return -210
d:
	m.StepsLeft = b - 1
	d = Fn9848(m, 64)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		r = *(*int64)(unsafe.Add(a, uint32(l0+96)))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
		s = *(*int64)(unsafe.Add(a, uint32(l0+88)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l0+80)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
		u = *(*int64)(unsafe.Add(a, uint32(l0+72)))
		*(*int64)(unsafe.Add(a, uint32(d))) = u
		h = d
		i = c
		j = k
		e = 16
		goto f
	}
	m.StepsLeft = b
	return -5
e:
	m.StepsLeft = b
	return -5
}
func Fn7247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, af, ag, ah, ai, aj, p, ak, al, am, d, E, F, an, ao, ap int32
	var aq, ar, as, at, q, au, av, aw, ax, f, g, r, ay, G, az, aA int32
	var aB, aC, aD, s, aE, aF, aG, h, t, u, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, H, I, aP, aQ, J, aR, aS, aT, aU, aV, aW, aX, v, aY int32
	var aZ, a0, K, a1, e, a2, a3, a4, L, N, a5, i, a6, a7, a8, a9 int32
	var ba, j, bb, bc, bd, be, c, O, P, w, bf, bg, bh, bi, bj, bk int32
	var bl, x, bm, bn, Q, R, k, y, bo, S, z, bp, T, bq, br, A int32
	var bs, U, bt, bu, bv, bw, V, l, B, C, bx, by, W, bz, X, bA int32
	var bB, Y, Z, aa, ab, bC, bD, bE, bF, bG, bH, n, bI, bJ, bK, ac int32
	var bL, bM, ad, ae, bN, bO, bP, bQ, bR, bS, D, bT, bU, bV int32
	o = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	d = l0
	E = o
	F = o
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	q = o
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	f = d
	g = E
	r = F
j:
	ay = m.G1
	G = 0
	if base.B2i32(ay == G)|base.B2i32(q == G) != 0 {
		goto k
	}
	e = f
l:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	L = a4 & 48
n:
	if L != 0 {
		goto o
	}
	N = 1
p:
	if N != 0 {
		goto q
	}
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+8))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = ak
	E = am
	F = al
	goto f
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ae
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = r
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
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
	q = at
	goto h
i:
	av = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	f = ax
	g = av
	r = aw
	goto j
k:
	az = m.G1
	if az == 2 {
		goto t
	}
	h = g
	t = r
	u = f
u:
	aH = m.G1
	aI = m.G1
	if aI == 2 {
		goto v
	}
	H = 0
w:
	if base.B2i32(aH == 0)|base.B2i32(H == 0) != 0 {
		goto x
	}
	J = h
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		ad = f
		ae = 0
		goto a
	}
	e = K
	goto l
t:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = aE
	t = aF
	u = aG
	goto u
A:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = I
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	K = 0
	goto b
v:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	H = aO
	goto w
x:
	I = 0
	m.StepsLeft = b - 1
	aP = Fn7683(m, h, t, u, I)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto A
	}
	J = aP
	goto y
z:
	K = J
	goto b
m:
	L = g
	goto n
o:
	N = a2
	goto p
q:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto B
	}
C:
	goto r
B:
	i = 0
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	c = e
	O = i
	P = i
	w = i
E:
	bf = m.G1
	if bf == 2 {
		goto F
	}
	x = i
G:
	bm = m.G1
	if bm == 0 {
		goto H
	}
	k = O
	y = P
I:
	bo = m.G1
	if k != 0 {
		goto J
	}
	S = 1
K:
	z = 0
	bp = m.G1
	if base.B2i32(bp == z)|base.B2i32(x == z) != 0 {
		goto L
	}
	T = z
M:
	if T != 0 {
		goto N
	}
	A = y
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	l = k
	B = A
	C = w
Q:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(x == 1) != 0 {
		goto R
	}
	X = l
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bL = m.G1
	if bL == ac {
		ad = e
		ae = ac
		goto a
	}
	goto C
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = bb
	O = be
	P = bc
	w = bd
	goto E
d:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ab
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	goto c
F:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	x = bl
	goto G
H:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = 127
	R = int32(uint32(bn)>>22) & Q
	k = base.B2i32(R != Q)
	y = R
	goto I
J:
	S = bo
	goto K
L:
	T = S
	goto M
N:
	m.StepsLeft = b - 1
	bq = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		Y = k
		Z = y
		aa = w
		ab = 0
		goto d
	}
	A = bq
	goto O
P:
	U = c + 16
	m.StepsLeft = b - 1
	bt = Fn3575(m, A)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bv&32 != 0 {
		goto U
	}
	V = U
V:
	l = V
	B = bt
	C = bu
	goto Q
U:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bw
	goto V
R:
	m.StepsLeft = b - 1
	by = Fn7540(m, l, C, B)
	a = m.M
	b = m.StepsLeft
	W = 1
	bz = m.G1
	if bz == W {
		Y = l
		Z = B
		aa = C
		ab = W
		goto d
	}
	X = by
	goto S
T:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB&-3145729 | X
	goto c
s:
	m.StepsLeft = b
	return e
}
func Fn7249(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, T, U, V, W, X, o, Y, Z, aa, c, x, y, ab, ac, ad int32
	var ae, af, ag, ah, p, ai, aj, ak, i, q, al, z, j, am, an, ao int32
	var ap, aq, d, ar, as, at, au, av, k, l, e, A, B, aw, ax, ay int32
	var az, aA, aB, aC, r, aD, aE, s, C, t, u, aF, D, E, aG, aH int32
	var f, aI, v, aJ, aK, F, aL, aM, aN, G, H, I, J, aO, aP, aQ int32
	var aR, aS, aT, g, aU, aV, aW, K, aX, h, aY, aZ, a0, L, N, a1 int32
	var a2, O, a3, P, Q, a4, R, S, a5, a6, a7, a8, a9, ba, w, bb int32
	var bc, bd int32
	n = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	c = l0
	x = n
	y = n
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	p = n
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	i = x
	q = y
j:
	al = m.G1
	z = 0
	if base.B2i32(al == z)|base.B2i32(p == z) != 0 {
		goto k
	}
	h = i
l:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	L = base.B2i32(a0 == 0)
n:
	if L != 0 {
		goto o
	}
	N = 1
p:
	if N != 0 {
		goto q
	}
	Q = h
r:
	a4 = m.G1
	if a4 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = Y
	x = aa
	y = Z
	goto f
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = S
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 12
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
	p = ah
	goto h
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ak = *(*int32)(unsafe.Add(a, uint32(c+24)))
	i = ak
	q = aj
	goto j
k:
	j = 0
	am = m.G1
	if am == 2 {
		goto t
	}
	k = i
	l = q
	e = j
	A = j
	B = j
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	r = j
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	t = A
	u = B
y:
	aF = m.G1
	D = 0
	if base.B2i32(aF == D)|base.B2i32(r == D) != 0 {
		goto z
	}
	f = l
A:
	aI = m.G1
	if aI != 0 {
		goto B
	}
	v = base.B2i32(e == 0)
C:
	aJ = m.G1
	if aJ == 0 {
		goto D
	}
E:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(r == 1) != 0 {
		goto F
	}
G:
	aM = m.G1
	if aM == 0 {
		goto H
	}
b:
	aN = m.G1
	if aN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		R = i
		S = 0
		goto a
	}
	h = K
	goto l
t:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = ar
	l = av
	e = as
	A = at
	B = au
	goto u
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = J
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	K = 0
	goto c
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = aC
	goto w
x:
	aE = m.G0
	s = aE - 16
	m.G0 = s
	if e != 0 {
		goto J
	}
	C = s + 12
K:
	t = s
	u = C
	goto y
J:
	C = 0
	goto K
z:
	E = 0
	m.StepsLeft = b - 1
	aG = Fn3281(m, k, -1, u, E, l, 7)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = l
		I = e
		J = E
		goto d
	}
	f = aG
	goto A
B:
	v = e
	goto C
D:
	if v != 0 {
		goto b
	}
	if f != 2 {
		goto b
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn4041(m, k)
	a = m.M
	b = m.StepsLeft
	F = 1
	aL = m.G1
	if aL == F {
		H = f
		I = v
		J = F
		goto d
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = t + 16
	if f == 2 {
		goto L
	}
	G = f
M:
	K = G
	goto c
L:
	G = 1
	goto M
m:
	L = c
	goto n
o:
	N = aY
	goto p
q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(p == 1) != 0 {
		goto N
	}
	P = h
O:
	Q = P
	goto r
N:
	m.StepsLeft = b - 1
	a2 = Fn7250(m, h)
	a = m.M
	b = m.StepsLeft
	O = 1
	a3 = m.G1
	if a3 == O {
		R = h
		S = O
		goto a
	}
	P = a2
	goto O
s:
	m.StepsLeft = b
	return Q
}
func Fn7285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, u, v, w, x, e, y, z, A, B, i, f, d, n, C int32
	var D, E, F, G, H, I, o, J, K, c, p, q, j, k, g, L int32
	var r, N, O, s, P, Q, R, S, T, U, V, h, W, X, Y int32
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	i = l0
	f = l1
	d = l2
	n = l
b:
	C = m.G1
	if C == 2 {
		goto c
	}
	o = l
d:
	J = m.G1
	if J == 0 {
		goto e
	}
	j = i
	k = d
	g = n
f:
	L = m.G1
	r = 0
	if base.B2i32(L == r)|base.B2i32(o == r) != 0 {
		goto g
	}
	s = k
h:
	P = m.G1
	if P == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = y
	f = z
	d = A
	n = B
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
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	o = I
	goto d
e:
	K = m.G0
	c = K - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	p = 1
	q = d >> (uint(p) % 32)
	j = (0 - d&p) & q
	k = q
	g = c
	goto f
g:
	m.StepsLeft = b - 1
	N = Fn8097(m, f, 4038, g, j)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	s = N
	goto h
i:
	m.G0 = g + 16
	m.StepsLeft = b
	return s
}
func Fn7300(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, s, P, Q, t, i, R, S, T, U, V int32
	var W, X, j, Y, Z, f, aa, u, k, ab, ac, ad, ae, af, c, ag int32
	var ah, ai, aj, ak, l, n, g, v, w, al, am, an, ao, ap, aq, ar int32
	var x, as, at, o, y, au, av, aw, p, q, ax, z, ay, az, A, aA int32
	var aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, B, aK, e, aL, C, aM int32
	var aN, D, r, aO, aP, E, aQ, aR, F, G, H, aS, aT, aU, aV, aW int32
	var aX, I, aY, aZ, a0 int32
	_ = aP
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	t = h
	i = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	j = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	f = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	e = f
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	r = i
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = P
	i = Q
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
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
	j = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, _consts[62]))
	f = Z
	goto h
i:
	k = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	l = f
	n = 24
	g = 18081180
	v = k
	w = k
q:
	al = m.G1
	if al == 2 {
		goto r
	}
	x = k
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	p = v
	q = w
u:
	ax = m.G1
	z = 0
	if base.B2i32(ax == z)|base.B2i32(x == z) != 0 {
		goto v
	}
	A = g
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		F = f
		G = i
		H = 0
		goto a
	}
	e = B
	goto j
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = ag
	n = ah
	g = ai
	v = ak
	w = aj
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	B = 0
	goto b
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto s
t:
	at = m.G0
	o = at - 16
	m.G0 = o
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	au = *(*int32)(unsafe.Add(a, uint32(y+28)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+328)))
	p = aw
	q = o
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn4474(m, p, l, n, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	A = ay
	goto w
x:
	m.G0 = q + 16
	B = A
	goto b
k:
	C = e + 20
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aM&1 != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aN
A:
	r = D
	goto l
z:
	D = C
	goto A
m:
	m.StepsLeft = b - 1
	aP = Fn7492(m, r, 18081244, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	aQ = m.G1
	if aQ == E {
		F = e
		G = r
		H = E
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return e
}
func Fn7307(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, s, P, Q, t, i, R, S, T, U, V int32
	var W, X, j, Y, Z, f, aa, u, k, ab, ac, ad, ae, af, c, ag int32
	var ah, ai, aj, ak, l, n, g, v, w, al, am, an, ao, ap, aq, ar int32
	var x, as, at, o, y, au, av, aw, p, q, ax, z, ay, az, A, aA int32
	var aB, aC, aD, aE, aF, aG, d, aH, aI, aJ, B, aK, e, aL, C, aM int32
	var aN, D, r, aO, aP, E, aQ, aR, F, G, H, aS, aT, aU, aV, aW int32
	var aX, I, aY, aZ, a0 int32
	_ = aP
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	t = h
	i = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	j = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	f = t
h:
	aa = m.G1
	u = 0
	if base.B2i32(aa == u)|base.B2i32(j == u) != 0 {
		goto i
	}
	e = f
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	r = i
l:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = P
	i = Q
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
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
	j = X
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, _consts[62]))
	f = Z
	goto h
i:
	k = 0
	ab = m.G1
	if ab == 2 {
		goto p
	}
	l = f
	n = 24
	g = 18081180
	v = k
	w = k
q:
	al = m.G1
	if al == 2 {
		goto r
	}
	x = k
s:
	as = m.G1
	if as == 0 {
		goto t
	}
	p = v
	q = w
u:
	ax = m.G1
	z = 0
	if base.B2i32(ax == z)|base.B2i32(x == z) != 0 {
		goto v
	}
	A = g
w:
	aA = m.G1
	if aA == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G1
	if aK == 1 {
		F = f
		G = i
		H = 0
		goto a
	}
	e = B
	goto j
p:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = ag
	n = ah
	g = ai
	v = ak
	w = aj
	goto q
y:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 20
	B = 0
	goto b
r:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	x = ar
	goto s
t:
	at = m.G0
	o = at - 16
	m.G0 = o
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	au = *(*int32)(unsafe.Add(a, uint32(y+28)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+328)))
	p = aw
	q = o
	goto u
v:
	m.StepsLeft = b - 1
	ay = Fn4474(m, p, l, n, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto y
	}
	A = ay
	goto w
x:
	m.G0 = q + 16
	B = A
	goto b
k:
	C = e + 20
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aM&1 != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aN
A:
	r = D
	goto l
z:
	D = C
	goto A
m:
	m.StepsLeft = b - 1
	aP = Fn7492(m, r, 18081252, 0)
	a = m.M
	b = m.StepsLeft
	E = 1
	aQ = m.G1
	if aQ == E {
		F = e
		G = r
		H = E
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return e
}
func Fn7308(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, K, L, N, O, P, i, Q, R, S, j, v, k, T, U, V int32
	var W, X, Y, Z, l, aa, ab, f, ac, w, n, ad, ae, af, ag, ah int32
	var c, ai, aj, ak, al, am, o, p, g, x, y, an, ao, ap, aq, ar int32
	var as, at, z, au, av, q, A, aw, ax, ay, r, s, az, B, aA, aB int32
	var C, aC, aD, aE, aF, aG, aH, aI, d, aJ, aK, aL, D, aM, e, aN int32
	var E, aO, aP, F, t, aQ, aR, G, aS, aT, H, I, J, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	_ = aR
	h = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	j = l0
	v = h
	k = h
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	l = h
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	f = v
h:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(l == w) != 0 {
		goto i
	}
	e = f
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = k
l:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
n:
	aT = m.G1
	if aT == 0 {
		goto o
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = Q
	v = S
	k = R
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = J
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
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
	l = Z
	goto f
g:
	ab = *(*int32)(unsafe.Add(a, _consts[62]))
	f = ab
	goto h
i:
	n = 0
	ad = m.G1
	if ad == 2 {
		goto p
	}
	o = f
	p = 24
	g = 18081180
	x = n
	y = n
q:
	an = m.G1
	if an == 2 {
		goto r
	}
	z = n
s:
	au = m.G1
	if au == 0 {
		goto t
	}
	r = x
	s = y
u:
	az = m.G1
	B = 0
	if base.B2i32(az == B)|base.B2i32(z == B) != 0 {
		goto v
	}
	C = g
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
		H = f
		I = k
		J = 0
		goto a
	}
	e = D
	goto j
p:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ai
	p = aj
	g = ak
	x = am
	y = al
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
	d = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	D = 0
	goto b
r:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	z = at
	goto s
t:
	av = m.G0
	q = av - 16
	m.G0 = q
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	aw = *(*int32)(unsafe.Add(a, uint32(A+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+328)))
	r = ay
	s = q
	goto u
v:
	m.StepsLeft = b - 1
	aA = Fn4474(m, r, o, p, g)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto y
	}
	C = aA
	goto w
x:
	m.G0 = s + 16
	D = C
	goto b
k:
	E = e + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aO&1 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aP
A:
	t = F
	goto l
z:
	F = E
	goto A
m:
	m.StepsLeft = b - 1
	aR = Fn7492(m, t, 18081252, j)
	a = m.M
	b = m.StepsLeft
	G = 1
	aS = m.G1
	if aS == G {
		H = e
		I = t
		J = G
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return e
}
func Fn7336(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, R, S, T, U, w, V, W, e, x, X, Y, Z, aa, ab int32
	var ac, ad, l, ae, af, y, n, z, ag, ah, f, ai, aj, o, A, ak int32
	var B, al, am, g, an, C, h, ao, D, i, ap, aq, ar, as, at, c int32
	var au, av, aw, ax, ay, az, j, p, q, r, s, E, aA, aB, aC, aD int32
	var aE, aF, aG, F, aH, aI, t, aJ, G, aK, aL, H, aM, aN, aO, aP int32
	var aQ, aR, aS, d, aT, aU, aV, I, aW, u, aX, k, J, aY, K, aZ int32
	var a0, L, N, O, a1, a2, a3, a4, a5, a6, P, a7, a8, a9 int32
	v = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	e = l0
	x = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	l = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	f = x
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	h = f
j:
	ao = m.G1
	D = 0
	if base.B2i32(ao == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	k = u
	J = h
n:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 8
	U = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = V
	x = W
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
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
	y = 16
	n = af - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ah = Fn8588(m, ag)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	f = base.B2i32(ah != 0)
	goto h
i:
	if f != 0 {
		k = e
		J = f
		goto n
	}
	aj = m.G0
	o = aj - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	ak = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, ak)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = o + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	an = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = an
u:
	h = C
	goto j
r:
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	am = *(*int32)(unsafe.Add(a, uint32(al+32)))
	g = am
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	ap = m.G1
	if ap == 2 {
		goto v
	}
	j = e
	p = h
	q = i
	r = i
	s = 4111
	E = i
w:
	aA = m.G1
	if aA == 2 {
		goto x
	}
	F = i
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	t = E
A:
	aJ = m.G1
	G = 0
	if base.B2i32(aJ == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		L = e
		N = h
		O = 0
		goto a
	}
	u = I
	goto l
v:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = au
	p = av
	q = aw
	r = ax
	s = ay
	E = az
	goto w
E:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	I = 0
	goto b
x:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto y
z:
	m.StepsLeft = b - 1
	aI = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aI
	goto A
B:
	m.StepsLeft = b - 1
	aK = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto E
	}
	H = aK
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	Fn7304(m, k, 4115, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	aZ = m.G1
	if aZ == K {
		L = k
		N = J
		O = K
		goto a
	}
	goto p
q:
	m.StepsLeft = b
	return k
}
func Fn7403(m *base.Module, l0 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn4013(m, 16885079, q)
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
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, f, g, h, j, y, k, l, e, n, o, p, z, q, r, s int32
	var i, t, A, u, v, w, x, B, c int32
	d = 0
	if 174 < uint32(l1) {
		goto d
	}
	f = l1
e:
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	h = g + l0&524287*20
	j = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if j == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if uint32(y) < 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	l = k + j<<4 - 16
	if l == 0 {
		c = d
		goto a
	}
	e = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != n {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = g + z&524287*20
h:
	B = base.I32_div_s(x-g, int32(20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B | l0&2146959360
	c = 1
a:
	m.StepsLeft = b
	return c
d:
	f = int32(uint32(l1) >> 4)
	goto e
b:
	s = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if s == 524287 {
		c = d
		goto a
	}
	i = h
	t = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if A == f {
		x = i
		goto h
	}
	u = 524287
	v = g + t&u*20
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if w != u {
		i = v
		t = w
		goto i
	}
	c = d
	goto a
j:
	c = d
	goto a
c:
	r = k + q<<4 - 16
	if r != 0 {
		e = r
		goto f
	}
	goto j
g:
	if uint32(f) < uint32(n) {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if p != 0 {
		q = p
		goto c
	}
	c = d
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o == 0 {
		c = d
		goto a
	}
	q = o
	goto c
}
func Fn7415(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, y, z, A, B, h, C, D, E, l, n, o, F, G, H int32
	var I, J, K, L, p, N, e, O, i, P, q, r, f, c, s, t int32
	var Q, u, g, v, R, S, w, T, U, j, V, W, X, Y, Z, aa int32
	var ab, k, ac, ad, ae int32
	d = 0
	x = m.G1
	if x == 2 {
		goto c
	}
	l = l0
	n = d
	o = d
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	p = d
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	q = l
	r = d
	f = o
h:
	c = q
	s = n
	t = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = m.G1
	if Q == 0 {
		goto j
	}
	g = s
	v = t
k:
	R = m.G1
	if R == 0 {
		goto l
	}
m:
	S = m.G1
	w = 0
	if base.B2i32(S == w)|base.B2i32(p == w) != 0 {
		goto n
	}
a:
	U = m.G1
	if U == 0 {
		goto o
	}
b:
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = C
	n = E
	o = D
	goto d
p:
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 4
	ab = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 12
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
	p = L
	goto f
g:
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	O = *(*int32)(unsafe.Add(a, _consts[65]))
	i = e + (O-1)&524287*20
	P = base.B2i32(uint32(i) < uint32(e))
	if uint32(i) < uint32(e) {
		goto b
	}
	q = e
	r = P
	f = i
	goto h
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = base.B2i32(u == 0)
	v = u
	goto k
l:
	if g != 0 {
		goto a
	}
	if v&1 != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4520(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto p
	}
	goto a
o:
	j = c + 20
	V = base.B2i32(uint32(j) <= uint32(f))
	if uint32(j) <= uint32(f) {
		c = j
		s = g
		t = V
		goto i
	}
	goto b
	goto b
}
func Fn7442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, x, g, y, z, h, r, i, j, k, l, s, A, c, n, t int32
	var o, f, B, d, C, D, E, F, u, v, e, p, w int32
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q == 0 {
	} else {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
		if x&3 != 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l1)))
			y = *(*int32)(unsafe.Add(a, uint32(g+4)))
			z = *(*int32)(unsafe.Add(a, uint32(g)))
			h = y
			r = z
			i = q
			j = g + 8
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					k = j
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						l = k + 8
						s = *(*int32)(unsafe.Add(a, uint32(k+4)))
						if s == 0 {
							k = l
							continue
						}
						break
						break
					}
					A = *(*int32)(unsafe.Add(a, uint32(l-8)))
					c = s
					n = A
					t = l
				} else {
					c = h
					n = r
					t = j
				}
				o = l0 + 4
				f = *(*int32)(unsafe.Add(a, uint32(o)))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
				if B&2 == 0 {
					e = f
					p = i
				} else {
					if uint32(c) < uint32(f) {
						d = c
					} else {
						d = f
					}
					if f == 0 {
						u = 0
						v = i
					} else {
						if d != 0 {
							C = *(*int32)(unsafe.Add(a, uint32(l0)))
							base.MemoryCopy(m, C, n, d)
						} else {
						}
						D = *(*int32)(unsafe.Add(a, uint32(l0)))
						*(*int32)(unsafe.Add(a, uint32(l0))) = D + d
						E = *(*int32)(unsafe.Add(a, uint32(o)))
						F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
						u = E
						v = F
					}
					*(*int32)(unsafe.Add(a, uint32(o))) = u - d
					e = c
					p = v
				}
				w = p - e
				*(*int32)(unsafe.Add(a, uint32(l1+8))) = w
				if e != p {
					h = c - e
					r = e + n
					i = w
					j = t
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn7448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ag, ah, ai, aj, ak, n, al, am, an, ao, v, w, x, y, ap int32
	var aq, ar, as, at, au, av, z, aw, I, f, ax, ay, az, aA, aB, g int32
	var aC, aD, aE, aF, aG, o, J, K, L, N, aH, aI, aJ, aK, aL, aM int32
	var aN, p, aO, aP, O, P, Q, A, aQ, aR, h, i, j, q, aS, R int32
	var r, aT, S, aU, aV, k, aW, T, c, U, aX, V, s, aY, aZ, W int32
	var a0, d, a1, B, a2, X, a3, a4, C, a5, a6, Y, a7, D, E, F int32
	var G, a8, a9, ba, bb, bc, bd, l, be, bf, bg, Z, bh, e, bi, aa int32
	var bj, bk, ab, H, bl, ac, bm, bn, ad, ae, af, bo, bp, bq, br, bs int32
	var bt, t, bu, bv, bw int32
	u = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	v = l0
	w = l1
	x = u
	y = u
e:
	ap = m.G1
	if ap == 2 {
		goto f
	}
	z = u
g:
	aw = m.G1
	I = 0
	if base.B2i32(aw == I)|base.B2i32(z == I) != 0 {
		goto h
	}
	e = y
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	H = x
k:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(z == 1) != 0 {
		goto l
	}
m:
	bn = m.G1
	if bn == 0 {
		goto n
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
	v = al
	w = ao
	x = am
	y = an
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = af
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ae
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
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
	z = av
	goto g
h:
	f = 0
	ax = m.G1
	if ax == 2 {
		goto o
	}
	o = 120
	J = f
	K = f
	L = f
	N = f
p:
	aH = m.G1
	if aH == 2 {
		goto q
	}
	p = f
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	h = J
	i = K
	j = L
	q = N
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	r = o
v:
	aT = m.G1
	S = 0
	if base.B2i32(aT == S)|base.B2i32(p == S) != 0 {
		goto w
	}
	k = h
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	c = r
	U = k
z:
	aX = m.G1
	if aX == 0 {
		goto A
	}
	s = U
B:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	d = s
D:
	a1 = m.G1
	if a1 == 0 {
		goto E
	}
	B = i
F:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	C = c
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
J:
	Y = d
K:
	a7 = m.G1
	if a7 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bh = m.G1
	if bh == 1 {
		ad = x
		ae = y
		af = 0
		goto b
	}
	e = Z
	goto i
o:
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
	o = aC
	J = aG
	K = aD
	L = aE
	N = aF
	goto p
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = G
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = q
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	Z = 0
	goto c
q:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	p = aN
	goto r
s:
	aP = m.G0
	O = aP - 16
	m.G0 = O
	P = o + 17
	Q = 24
	if uint32(Q) < uint32(P) {
		goto M
	}
	A = Q
N:
	m.StepsLeft = b - 1
	aQ = Fn4579(m, A)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, _consts[24]))
	h = base.B2i32(aQ == 0)
	i = A
	j = O
	q = aR
	goto t
M:
	A = P
	goto N
u:
	if h != 0 {
		c = o
		U = h
		goto z
	}
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	r = R
	goto v
w:
	m.StepsLeft = b - 1
	aU = Fn4462(m, r, q, 5, i)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		D = r
		E = h
		F = i
		G = 0
		goto a
	}
	k = aU
	goto x
y:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(k+16))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(k+12))) = T
	Y = k
	goto K
A:
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	s = V
	goto B
C:
	m.StepsLeft = b - 1
	aZ = Fn4462(m, s, q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	W = 1
	a0 = m.G1
	if a0 == W {
		D = c
		E = s
		F = i
		G = W
		goto a
	}
	d = aZ
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 0
	B = d + 16
	goto F
G:
	X = 1
	m.StepsLeft = b - 1
	a3 = Fn4617(m, c, X)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == X {
		D = c
		E = d
		F = B
		G = 2
		goto a
	}
	C = a3
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a6)
	goto J
L:
	m.G0 = j + 16
	Z = Y
	goto c
j:
	aa = e + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bj&32 != 0 {
		goto O
	}
	ab = aa
P:
	H = ab
	goto k
O:
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bk
	goto P
l:
	m.StepsLeft = b - 1
	Fn7445(m, e, H, v, w)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bm = m.G1
	if bm == ac {
		ad = H
		ae = e
		af = ac
		goto b
	}
	goto m
n:
	m.StepsLeft = b
	return e
}
func Fn7531(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, G, H, I, J, K, L, c, N, O, P, Q, R, S, T int32
	var f, U, o, h, p, V, W, q, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, e, ag, ah, ai, aj, ak, al, am, r, an, ao, ap, i, aq, s int32
	var t, ar, as, at, au, av, aw, ax, u, ay, az, aA, aB, aC, v, aD int32
	var aE, w, aF, aG, aH, aI, aJ, aK, aL, d, aM, aN, aO, aP, aQ, aR int32
	var aS, j, aT, k, aU, aV, x, y, z, l, aW, A, aX, aY, aZ, B int32
	var a0, a1, C, a2, a3, a4, a5, a6, D, a7, a8, a9, ba, bb, bc, n int32
	var bd, be, bf, bg, bh, E, bi, bj, bk, bl, bm int32
	g = 0
	F = m.G1
	if F == 2 {
		goto h
	}
	c = l0
i:
	N = m.G1
	if N == 2 {
		goto j
	}
	f = g
k:
	U = m.G1
	if U == 0 {
		goto l
	}
	h = g
	p = g
m:
	V = m.G1
	if V == 0 {
		goto n
	}
o:
	W = m.G1
	q = 0
	if base.B2i32(W == q)|base.B2i32(f == q) != 0 {
		goto p
	}
a:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
e:
	m.StepsLeft = b
	return
h:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	c = L
	goto i
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = n
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	E = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + E
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + E
	m.StepsLeft = b
	return
j:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	f = T
	goto k
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o&542720 == 0 {
		goto e
	}
	h = o
	p = base.B2i32(c == 0)
	goto m
n:
	if p != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	if h&16415 != 16389 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -16411
	goto o
p:
	m.StepsLeft = b - 1
	Fn4105(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		n = 0
		goto c
	}
	goto a
q:
	Z = m.G1
	if Z == 2 {
		goto t
	}
	e = c
u:
	ag = m.G1
	if ag == 2 {
		goto v
	}
	r = 0
w:
	an = m.G1
	if an == 0 {
		goto x
	}
	i = e
y:
	aq = m.G1
	s = 0
	if base.B2i32(aq == s)|base.B2i32(r == s) != 0 {
		goto z
	}
A:
	as = m.G1
	if as == 0 {
		goto B
	}
b:
	v = 1
	aD = m.G1
	if aD == v {
		n = v
		goto c
	}
	goto r
t:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	e = af
	goto u
C:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = t
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = 4
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + u
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + u
	goto b
v:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	r = am
	goto w
x:
	if e == 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if ao&8 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	i = ap
	goto y
z:
	t = 0
	m.StepsLeft = b - 1
	Fn3993(m, i, 16901375, t)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto C
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	w = 0
	aF = m.G1
	if aF == 2 {
		goto D
	}
	d = c
E:
	aM = m.G1
	if aM == 2 {
		goto F
	}
	j = w
G:
	aT = m.G1
	if aT != 0 {
		goto H
	}
	k = base.B2i32(d == 0)
I:
	aU = m.G1
	aV = m.G1
	if aV != 0 {
		goto J
	}
	if k != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x&2048 != 0 {
		goto d
	}
	y = base.B2i32(x&16415 != 16389)
K:
	if y != 0 {
		goto L
	}
	z = 1
M:
	l = 0
	aW = m.G1
	if base.B2i32(aW == l)|base.B2i32(j == l) != 0 {
		goto N
	}
	A = l
O:
	if A != 0 {
		goto P
	}
Q:
	aY = m.G1
	if aY == 0 {
		goto f
	}
d:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(j == 1) != 0 {
		goto R
	}
S:
	a1 = m.G1
	if a1 == 0 {
		goto T
	}
f:
	bc = m.G1
	if bc == 1 {
		n = 2
		goto c
	}
	goto e
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	d = aL
	goto E
g:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = C
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + D
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = d
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + D
	goto f
F:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	j = aS
	goto G
H:
	k = w
	goto I
J:
	y = k
	goto K
L:
	z = aU
	goto M
N:
	A = z
	goto O
P:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		C = 0
		goto g
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	a0 = m.G1
	if a0 == B {
		C = B
		goto g
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, v, w, x, y, e, z, A, B, c, f, d, C, D, E int32
	var F, G, H, I, g, J, l, K, L, n, o, N, O, p, h, P int32
	var q, Q, R, i, S, r, T, U, s, t, V, W, X, Y, Z, aa int32
	var j, ab, ac, ad int32
	k = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	f = l1
	d = l2
c:
	C = m.G1
	if C == 2 {
		goto d
	}
	g = k
e:
	J = m.G1
	if J != 0 {
		goto f
	}
	l = base.B2i32(d == 0)
g:
	K = m.G1
	if K == 0 {
		goto h
	}
i:
	L = m.G1
	n = 0
	if base.B2i32(L == n)|base.B2i32(g == n) != 0 {
		goto j
	}
	p = c
k:
	h = p
l:
	P = m.G1
	if P == 0 {
		goto m
	}
	q = h
n:
	Q = m.G1
	if Q == 0 {
		goto o
	}
	i = q
p:
	S = m.G1
	if base.B2i32(S == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	U = m.G1
	if U == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 12
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = z
	f = A
	d = B
	goto c
a:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 12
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
	g = I
	goto e
f:
	l = k
	goto g
h:
	if l != 0 {
		h = c
		goto l
	}
	if d < 0 {
		q = c
		goto n
	}
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	N = Fn7563(m, c, f, d, o)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		s = c
		t = o
		goto a
	}
	p = N
	goto k
m:
	m.StepsLeft = b
	return h
o:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	i = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16966596, 0)
	a = m.M
	b = m.StepsLeft
	r = 1
	T = m.G1
	if T == r {
		s = i
		t = r
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7570(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, A, B, C, D, E, e, F, G, H, c, f, g, I, J, K int32
	var L, N, O, P, h, Q, R, S, p, q, i, r, s, j, T, t int32
	var U, V, d, W, u, v, X, Y, k, l, Z, aa, w, ab, x, ac int32
	var y, z, ad, ae, af, ag, ah, ai, n, aj, ak, al int32
	o = 0
	A = m.G1
	if A == 2 {
		goto c
	}
	c = l0
	f = l1
	g = o
d:
	I = m.G1
	if I == 2 {
		goto e
	}
	h = o
f:
	Q = m.G1
	R = m.G1
	if R != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 127
	q = int32(uint32(S)>>22) & p
	i = q
	r = base.B2i32(q != p)
h:
	if r != 0 {
		goto i
	}
	s = 1
j:
	j = 0
	T = m.G1
	if base.B2i32(T == j)|base.B2i32(h == j) != 0 {
		goto k
	}
	t = j
l:
	if t != 0 {
		goto m
	}
	d = i
n:
	W = m.G1
	if W == 0 {
		goto o
	}
	l = d
p:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(h == 1) != 0 {
		goto q
	}
	x = c
r:
	ac = m.G1
	if ac == 0 {
		goto s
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
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = F
	f = H
	g = G
	goto d
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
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
	h = P
	goto f
g:
	i = g
	r = g
	goto h
i:
	s = Q
	goto j
k:
	t = s
	goto l
m:
	m.StepsLeft = b - 1
	U = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		y = i
		z = 0
		goto a
	}
	d = U
	goto n
o:
	u = 0
	if d < u {
		k = u
		goto b
	}
	v = d & 16777215
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if X <= v {
		k = 0
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v<<4)+uint32(_consts[10])))
	k = Y
b:
	l = k
	goto p
q:
	m.StepsLeft = b - 1
	aa = Fn7556(m, c, l, f, 0, 2)
	a = m.M
	b = m.StepsLeft
	w = 1
	ab = m.G1
	if ab == w {
		y = l
		z = w
		goto a
	}
	x = aa
	goto r
s:
	m.StepsLeft = b
	return x
}
func Fn7629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, P, Q, R, S, k, T, U, V, l, c, n, W, X, Y int32
	var Z, aa, ab, ac, o, ad, ae, f, af, v, w, ag, ah, g, ai, aj int32
	var h, ak, i, al, x, j, am, p, d, y, z, A, B, q, C, D int32
	var E, r, F, G, an, e, H, s, ao, ap, I, aq, J, ar, K, L int32
	var N, as, at, au, av, aw, ax, t, ay, az, aA int32
	u = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	l = l0
	c = l1
	n = u
e:
	W = m.G1
	if W == 2 {
		goto f
	}
	o = u
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
	f = l
i:
	af = m.G1
	v = 0
	if base.B2i32(af == v)|base.B2i32(o == v) != 0 {
		goto j
	}
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	g = f
m:
	ai = m.G1
	if ai == 0 {
		goto n
	}
	s = n
o:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	J = g
q:
	ar = m.G1
	if ar == 0 {
		goto r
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
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = T
	c = U
	n = V
	goto e
c:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = N
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = L
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 12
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
	o = ac
	goto g
h:
	if c != 0 {
		g = l
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	f = ae
	goto i
j:
	w = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16845420, w)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		K = f
		L = n
		N = w
		goto c
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if c&3 == 0 {
		d = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 0 {
		goto s
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 0 {
		e = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al == 0 {
		e = i
		goto b
	}
	x = 3
	j = c + x
	if j&x == 0 {
		d = j
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if am == 0 {
		e = j
		goto b
	}
	p = c + 4
	if p&3 != 0 {
		e = p
		goto b
	}
	d = p
a:
	y = d - 5
	z = d - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	q = z + A
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = q
		goto t
	}
	E = B
	r = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an != 0 {
		E = G
		r = r + F
		goto u
	}
	e = G
b:
	H = e - c
v:
	s = H
	goto o
s:
	H = 0
	goto v
p:
	m.StepsLeft = b - 1
	ap = Fn7565(m, g, c, s)
	a = m.M
	b = m.StepsLeft
	I = 1
	aq = m.G1
	if aq == I {
		K = g
		L = s
		N = I
		goto c
	}
	J = ap
	goto q
r:
	m.StepsLeft = b
	return J
}
func Fn7654(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, h, x, y, c, d, z, A, B, C, D int32
	var E, F, i, G, H, j, I, k, J, K, l, e, L, N, n, f int32
	var O, o, P, Q, p, R, q, S, T, U, V, W, X, r, Y, Z int32
	var aa int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
	d = l1
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	i = g
e:
	G = m.G1
	H = m.G1
	if H != 0 {
		goto f
	}
	j = base.B2i32(d&1 == 0)
g:
	if G|j != 0 {
		goto h
	}
	e = d >> 1
i:
	L = m.G1
	if L == 0 {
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
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = x
	d = y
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
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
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
	i = F
	goto e
f:
	j = g
	goto g
h:
	I = m.G1
	k = 0
	if base.B2i32(I == k)|base.B2i32(i == k) != 0 {
		goto l
	}
	l = d
m:
	e = l
	goto i
l:
	m.StepsLeft = b - 1
	J = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto k
	}
	l = J
	goto m
j:
	if 0 <= e {
		f = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = N + e
	if 0 <= n {
		f = n
		goto a
	}
	m.StepsLeft = b
	return 2
a:
	O = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if O <= f {
		goto n
	}
	o = c + 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if P&32 != 0 {
		goto o
	}
	p = o
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
	q = 1
	m.StepsLeft = b
	return R<<(uint(q)%32) | q
n:
	m.StepsLeft = b
	return 2
o:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Q
	goto p
}
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, c, P, Q, R, S, d, h, i, r, T int32
	var U, V, W, X, Y, Z, j, aa, s, ab, t, k, u, ac, ad, v int32
	var l, ae, w, n, af, x, o, ag, ah, ai, aj, ak, y, al, am, e int32
	var z, an, ao, ap, aq, ar, as, at, A, au, av, p, aw, B, ax, ay int32
	var C, az, aA, aB, aC, aD, aE, aF, D, aG, aH, aI, E, aJ, q, aK int32
	var aL, F, aM, G, aN, H, I, aO, aP, aQ, aR, aS, aT, f, aU, aV int32
	var aW int32
	g = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	d = l0
	h = l1
	i = l2
	r = g
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	j = g
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	v = g
	l = r
h:
	ae = m.G1
	if v != 0 {
		goto i
	}
	w = 1
j:
	n = 0
	af = m.G1
	if base.B2i32(af == n)|base.B2i32(j == n) != 0 {
		goto k
	}
	x = n
l:
	if x != 0 {
		goto m
	}
	q = l
n:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	G = d
p:
	aN = m.G1
	if aN == 0 {
		goto q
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
	c = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = P
	h = Q
	i = R
	r = S
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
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
	j = Z
	goto f
g:
	s = 0
	ab = m.G0
	t = 16
	k = ab - t
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(u+8)))
	m.StepsLeft = b - 1
	ad = Fn8588(m, ac)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + t
	v = base.B2i32(ad != s)
	l = s
	goto h
i:
	w = ae
	goto j
k:
	x = w
	goto l
m:
	o = 0
	ag = m.G1
	if ag == 2 {
		goto r
	}
	e = o
	z = o
s:
	an = m.G1
	if an == 2 {
		goto t
	}
	A = o
u:
	au = m.G1
	if au == 0 {
		goto v
	}
	p = z
w:
	aw = m.G1
	B = 0
	if base.B2i32(aw == B)|base.B2i32(A == B) != 0 {
		goto x
	}
	C = e
y:
	az = m.G1
	if az == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G1
	if aJ == 1 {
		H = l
		I = 0
		goto a
	}
	q = E
	goto n
r:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 8
	ak = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = al
	z = am
	goto s
A:
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 4
	aF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 8
	E = 0
	goto b
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	A = at
	goto u
v:
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	p = av
	goto w
x:
	m.StepsLeft = b - 1
	ax = Fn3063(m, p, e)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		goto A
	}
	C = ax
	goto y
z:
	E = C
	goto b
o:
	m.StepsLeft = b - 1
	aL = Fn7833(m, d, h, i, q)
	a = m.M
	b = m.StepsLeft
	F = 1
	aM = m.G1
	if aM == F {
		H = q
		I = F
		goto a
	}
	G = aL
	goto p
q:
	m.StepsLeft = b
	return G
}
func Fn7745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, o, P, Q, c, p, R, S, T, U, V int32
	var W, X, d, Y, q, Z, r, i, s, aa, ab, e, t, ac, u, ad int32
	var v, w, ae, af, f, ag, x, ah, ai, aj, ak, al, y, am, an, g int32
	var z, ao, ap, aq, ar, as, at, au, A, av, aw, j, ax, B, ay, az int32
	var C, aA, aB, aC, aD, aE, aF, aG, D, aH, aI, aJ, E, F, aK, G int32
	var k, aL, aM, aN, H, aO, l, n, aP, aQ, aR, aS, aT, aU, I, aV int32
	var aW, aX int32
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	p = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	d = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	e = p
	t = h
h:
	ac = m.G1
	if t != 0 {
		goto i
	}
	u = 1
j:
	if u != 0 {
		goto k
	}
	k = e
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 2) != 0 {
		goto m
	}
	H = c
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = P
	p = Q
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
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
	d = X
	goto f
g:
	q = 0
	Z = m.G0
	r = 16
	i = Z - r
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s+8)))
	m.StepsLeft = b - 1
	ab = Fn8588(m, aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + r
	e = q
	t = base.B2i32(ab != q)
	goto h
i:
	u = ac
	goto j
k:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(d == v) != 0 {
		goto p
	}
	f = e
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	G = f
s:
	k = G
	goto l
p:
	w = 0
	m.StepsLeft = b - 1
	ae = Fn7601(m, c, w)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		l = e
		n = w
		goto a
	}
	f = ae
	goto q
r:
	x = 0
	ah = m.G1
	if ah == 2 {
		goto t
	}
	g = f
	z = x
u:
	ao = m.G1
	if ao == 2 {
		goto v
	}
	A = x
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	j = z
y:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(A == B) != 0 {
		goto z
	}
	C = g
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aK = m.G1
	if aK == F {
		l = f
		n = F
		goto a
	}
	G = E
	goto s
t:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = am
	z = an
	goto u
C:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	E = 0
	goto b
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	j = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn3063(m, j, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto C
	}
	C = ay
	goto A
B:
	E = C
	goto b
m:
	m.StepsLeft = b - 1
	aM = Fn7834(m, c, k)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = k
		n = 2
		goto a
	}
	H = aM
	goto n
o:
	m.StepsLeft = b
	return H
}
func Fn7746(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, o, P, Q, c, p, R, S, T, U, V int32
	var W, X, d, Y, q, Z, r, i, s, aa, ab, e, t, ac, u, ad int32
	var v, w, ae, af, f, ag, x, ah, ai, aj, ak, al, y, am, an, g int32
	var z, ao, ap, aq, ar, as, at, au, A, av, aw, j, ax, B, ay, az int32
	var C, aA, aB, aC, aD, aE, aF, aG, D, aH, aI, aJ, E, F, aK, G int32
	var k, aL, aM, aN, H, aO, l, n, aP, aQ, aR, aS, aT, aU, I, aV int32
	var aW, aX int32
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	p = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	d = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	e = p
	t = h
h:
	ac = m.G1
	if t != 0 {
		goto i
	}
	u = 1
j:
	if u != 0 {
		goto k
	}
	k = e
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 2) != 0 {
		goto m
	}
	H = c
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = P
	p = Q
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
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
	d = X
	goto f
g:
	q = 0
	Z = m.G0
	r = 16
	i = Z - r
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s+8)))
	m.StepsLeft = b - 1
	ab = Fn8588(m, aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + r
	e = q
	t = base.B2i32(ab != q)
	goto h
i:
	u = ac
	goto j
k:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(d == v) != 0 {
		goto p
	}
	f = e
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	G = f
s:
	k = G
	goto l
p:
	w = 0
	m.StepsLeft = b - 1
	ae = Fn7601(m, c, w)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		l = e
		n = w
		goto a
	}
	f = ae
	goto q
r:
	x = 0
	ah = m.G1
	if ah == 2 {
		goto t
	}
	g = f
	z = x
u:
	ao = m.G1
	if ao == 2 {
		goto v
	}
	A = x
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	j = z
y:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(A == B) != 0 {
		goto z
	}
	C = g
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aK = m.G1
	if aK == F {
		l = f
		n = F
		goto a
	}
	G = E
	goto s
t:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = am
	z = an
	goto u
C:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	E = 0
	goto b
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	j = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn3063(m, j, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto C
	}
	C = ay
	goto A
B:
	E = C
	goto b
m:
	m.StepsLeft = b - 1
	aM = Fn7835(m, c, k)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = k
		n = 2
		goto a
	}
	H = aM
	goto n
o:
	m.StepsLeft = b
	return H
}
func Fn7747(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, K, L, N, O, o, P, Q, c, p, R, S, T, U, V int32
	var W, X, d, Y, q, Z, r, i, s, aa, ab, e, t, ac, u, ad int32
	var v, w, ae, af, f, ag, x, ah, ai, aj, ak, al, y, am, an, g int32
	var z, ao, ap, aq, ar, as, at, au, A, av, aw, j, ax, B, ay, az int32
	var C, aA, aB, aC, aD, aE, aF, aG, D, aH, aI, aJ, E, F, aK, G int32
	var k, aL, aM, aN, H, aO, l, n, aP, aQ, aR, aS, aT, aU, I, aV int32
	var aW, aX int32
	h = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	c = l0
	p = h
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	d = h
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	e = p
	t = h
h:
	ac = m.G1
	if t != 0 {
		goto i
	}
	u = 1
j:
	if u != 0 {
		goto k
	}
	k = e
l:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 2) != 0 {
		goto m
	}
	H = c
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 8
	O = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = P
	p = Q
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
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
	d = X
	goto f
g:
	q = 0
	Z = m.G0
	r = 16
	i = Z - r
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s+8)))
	m.StepsLeft = b - 1
	ab = Fn8588(m, aa)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + r
	e = q
	t = base.B2i32(ab != q)
	goto h
i:
	u = ac
	goto j
k:
	ad = m.G1
	v = 0
	if base.B2i32(ad == v)|base.B2i32(d == v) != 0 {
		goto p
	}
	f = e
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	G = f
s:
	k = G
	goto l
p:
	w = 0
	m.StepsLeft = b - 1
	ae = Fn7601(m, c, w)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		l = e
		n = w
		goto a
	}
	f = ae
	goto q
r:
	x = 0
	ah = m.G1
	if ah == 2 {
		goto t
	}
	g = f
	z = x
u:
	ao = m.G1
	if ao == 2 {
		goto v
	}
	A = x
w:
	av = m.G1
	if av == 0 {
		goto x
	}
	j = z
y:
	ax = m.G1
	B = 0
	if base.B2i32(ax == B)|base.B2i32(A == B) != 0 {
		goto z
	}
	C = g
A:
	aA = m.G1
	if aA == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 1
	aK = m.G1
	if aK == F {
		l = f
		n = F
		goto a
	}
	G = E
	goto s
t:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 8
	al = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = am
	z = an
	goto u
C:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 8
	E = 0
	goto b
v:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	A = au
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	j = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn3063(m, j, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		goto C
	}
	C = ay
	goto A
B:
	E = C
	goto b
m:
	m.StepsLeft = b - 1
	aM = Fn7836(m, c, k)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		l = k
		n = 2
		goto a
	}
	H = aM
	goto n
o:
	m.StepsLeft = b
	return H
}
func Fn7789(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, R, S, T, U, V, w, W, X, e, x, Y, Z, aa, ab, ac int32
	var ad, ae, l, af, ag, y, n, z, ah, ai, f, aj, ak, o, A, al int32
	var B, am, an, g, ao, C, h, ap, D, i, aq, ar, as, at, au, c int32
	var av, aw, ax, ay, az, aA, j, p, q, r, s, E, aB, aC, aD, aE int32
	var aF, aG, aH, F, aI, aJ, t, aK, G, aL, aM, H, aN, aO, aP, aQ int32
	var aR, aS, aT, d, aU, aV, aW, I, aX, u, aY, k, J, aZ, a0, K int32
	var a1, L, a2, N, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	v = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	x = v
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	l = v
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	f = x
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	h = f
j:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	k = u
	J = h
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	L = k
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = W
	x = X
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	l = ae
	goto f
g:
	ag = m.G0
	y = 16
	n = ag - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ai = Fn8588(m, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	f = base.B2i32(ai != 0)
	goto h
i:
	if f != 0 {
		k = e
		J = f
		goto n
	}
	ak = m.G0
	o = ak - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, al)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = o + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ao = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = ao
u:
	h = C
	goto j
r:
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+32)))
	g = an
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	j = e
	p = h
	q = i
	r = i
	s = 4329
	E = i
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	F = i
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	t = E
A:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		N = e
		O = h
		P = 0
		goto a
	}
	u = I
	goto l
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = av
	p = aw
	q = ax
	r = ay
	s = az
	E = aA
	goto w
E:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
	I = 0
	goto b
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aJ
	goto A
B:
	m.StepsLeft = b - 1
	aL = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto E
	}
	H = aL
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	a0 = Fn7834(m, k, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	a1 = m.G1
	if a1 == K {
		N = k
		O = J
		P = K
		goto a
	}
	L = a0
	goto p
q:
	m.StepsLeft = b
	return L
}
func Fn7790(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, R, S, T, U, V, w, W, X, e, x, Y, Z, aa, ab, ac int32
	var ad, ae, l, af, ag, y, n, z, ah, ai, f, aj, ak, o, A, al int32
	var B, am, an, g, ao, C, h, ap, D, i, aq, ar, as, at, au, c int32
	var av, aw, ax, ay, az, aA, j, p, q, r, s, E, aB, aC, aD, aE int32
	var aF, aG, aH, F, aI, aJ, t, aK, G, aL, aM, H, aN, aO, aP, aQ int32
	var aR, aS, aT, d, aU, aV, aW, I, aX, u, aY, k, J, aZ, a0, K int32
	var a1, L, a2, N, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	v = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	x = v
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	l = v
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	f = x
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	h = f
j:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	k = u
	J = h
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	L = k
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = W
	x = X
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	l = ae
	goto f
g:
	ag = m.G0
	y = 16
	n = ag - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ai = Fn8588(m, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	f = base.B2i32(ai != 0)
	goto h
i:
	if f != 0 {
		k = e
		J = f
		goto n
	}
	ak = m.G0
	o = ak - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, al)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = o + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ao = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = ao
u:
	h = C
	goto j
r:
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+32)))
	g = an
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	j = e
	p = h
	q = i
	r = i
	s = 4329
	E = i
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	F = i
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	t = E
A:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		N = e
		O = h
		P = 0
		goto a
	}
	u = I
	goto l
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = av
	p = aw
	q = ax
	r = ay
	s = az
	E = aA
	goto w
E:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
	I = 0
	goto b
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aJ
	goto A
B:
	m.StepsLeft = b - 1
	aL = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto E
	}
	H = aL
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	a0 = Fn7835(m, k, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	a1 = m.G1
	if a1 == K {
		N = k
		O = J
		P = K
		goto a
	}
	L = a0
	goto p
q:
	m.StepsLeft = b
	return L
}
func Fn7791(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, R, S, T, U, V, w, W, X, e, x, Y, Z, aa, ab, ac int32
	var ad, ae, l, af, ag, y, n, z, ah, ai, f, aj, ak, o, A, al int32
	var B, am, an, g, ao, C, h, ap, D, i, aq, ar, as, at, au, c int32
	var av, aw, ax, ay, az, aA, j, p, q, r, s, E, aB, aC, aD, aE int32
	var aF, aG, aH, F, aI, aJ, t, aK, G, aL, aM, H, aN, aO, aP, aQ int32
	var aR, aS, aT, d, aU, aV, aW, I, aX, u, aY, k, J, aZ, a0, K int32
	var a1, L, a2, N, O, P, a3, a4, a5, a6, a7, a8, Q, a9, ba, bb int32
	v = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	e = l0
	x = v
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	l = v
f:
	af = m.G1
	if af == 0 {
		goto g
	}
	f = x
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	h = f
j:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(l == D) != 0 {
		goto k
	}
	u = e
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	k = u
	J = h
n:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto o
	}
	L = k
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 8
	V = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = W
	x = X
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = P
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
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
	l = ae
	goto f
g:
	ag = m.G0
	y = 16
	n = ag - y
	m.G0 = n
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	ai = Fn8588(m, ah)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + y
	f = base.B2i32(ai != 0)
	goto h
i:
	if f != 0 {
		k = e
		J = f
		goto n
	}
	ak = m.G0
	o = ak - 16
	m.G0 = o
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, al)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto r
	}
	g = 0
s:
	m.G0 = o + 16
	if g&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ao = Fn7945(m, g)
	a = m.M
	b = m.StepsLeft
	C = ao
u:
	h = C
	goto j
r:
	am = *(*int32)(unsafe.Add(a, uint32(B+8)))
	an = *(*int32)(unsafe.Add(a, uint32(am+32)))
	g = an
	goto s
t:
	C = g<<8 | 14
	goto u
k:
	i = 0
	aq = m.G1
	if aq == 2 {
		goto v
	}
	j = e
	p = h
	q = i
	r = i
	s = 4330
	E = i
w:
	aB = m.G1
	if aB == 2 {
		goto x
	}
	F = i
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	t = E
A:
	aK = m.G1
	G = 0
	if base.B2i32(aK == G)|base.B2i32(F == G) != 0 {
		goto B
	}
	H = j
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aX = m.G1
	if aX == 1 {
		N = e
		O = h
		P = 0
		goto a
	}
	u = I
	goto l
v:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = av
	p = aw
	q = ax
	r = ay
	s = az
	E = aA
	goto w
E:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 24
	I = 0
	goto b
x:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aH
	goto y
z:
	m.StepsLeft = b - 1
	aJ = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	t = aJ
	goto A
B:
	m.StepsLeft = b - 1
	aL = Fn3843(m, j, p, q, r, s, t)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto E
	}
	H = aL
	goto C
D:
	I = H
	goto b
m:
	m.StepsLeft = b
	return u
o:
	m.StepsLeft = b - 1
	a0 = Fn7836(m, k, 0)
	a = m.M
	b = m.StepsLeft
	K = 1
	a1 = m.G1
	if a1 == K {
		N = k
		O = J
		P = K
		goto a
	}
	L = a0
	goto p
q:
	m.StepsLeft = b
	return L
}
func Fn7895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, v, w, f, x, y, z, c, g, l, A, B, C int32
	var D, E, F, G, n, H, I, d, e, h, J, o, p, K, L, i int32
	var N, O, P, q, Q, r, R, S, T, U, V, W, j, X, Y, Z int32
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	c = l0
	g = l1
	l = k
b:
	A = m.G1
	if A == 2 {
		goto c
	}
	n = k
d:
	H = m.G1
	if H == 0 {
		goto e
	}
	e = g
	h = l
f:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	i = e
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
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = x
	g = y
	l = z
	goto b
j:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = p
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 12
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
	n = G
	goto d
e:
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	e = d + 12
	h = d
	goto f
g:
	p = 0
	m.StepsLeft = b - 1
	K = Fn7892(m, c, e, p)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto j
	}
	i = K
	goto h
i:
	if i < 0 {
		goto k
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if O&4064 != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = P
m:
	Q = *(*int32)(unsafe.Add(a, uint32(q+i<<2)))
	r = Q
n:
	m.G0 = h + 16
	m.StepsLeft = b
	return r
k:
	r = 2
	goto n
l:
	q = c + 16
	goto m
}
func Fn7948(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, J, K, L, N, O, P, p, Q, R, S, T, U, V, W int32
	var e, X, Y, f, c, q, Z, aa, r, g, ab, ac, ad, ae, af, s int32
	var ag, ah, t, u, ai, aj, ak, al, am, an, ao, v, ap, aq, h, ar int32
	var i, j, as, w, at, au, av, aw, ax, ay, az, aA, x, aB, aC, aD int32
	var aE, aF, aG, y, aH, k, aI, aJ, aK, aL, aM, z, aN, aO, A, B int32
	var aP, aQ, aR, aS, aT, aU, aV, C, aW, aX, l, aY, n, o, aZ, D int32
	var a0, a1, a2, a3, a4, a5, a6, a7, E, a8, a9, ba, F, bb, bc, bd int32
	var G, be, bf, bg, bh, bi, H, bj, bk, bl, bm, bn int32
	_ = Y
	d = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	p = d
c:
	Q = m.G1
	if Q == 2 {
		goto d
	}
	e = d
e:
	X = m.G1
	if X == 0 {
		goto f
	}
	c = p
	q = d
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
i:
	aa = m.G1
	r = 0
	if base.B2i32(aa == r)|base.B2i32(e == r) != 0 {
		goto j
	}
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
m:
	aG = m.G1
	if c != 0 {
		goto n
	}
	y = 1
o:
	if y != 0 {
		goto p
	}
q:
	bd = m.G1
	if bd == 0 {
		goto r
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
	p = P
	goto c
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + H
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = c
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + H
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
	e = W
	goto e
f:
	Y = 18691684
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = f + 1
	c = f
	q = base.B2i32(uint32(f) < 268435456)
	goto g
h:
	if q != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 268435456
	goto i
j:
	g = 0
	ab = m.G1
	if ab == 2 {
		goto s
	}
	t = g
	u = g
t:
	ai = m.G1
	if ai == 2 {
		goto u
	}
	v = g
v:
	ap = m.G1
	if ap == 0 {
		goto w
	}
	i = t
	j = u
x:
	as = m.G1
	w = 0
	if base.B2i32(as == w)|base.B2i32(v == w) != 0 {
		goto y
	}
z:
	au = m.G1
	if au == 0 {
		goto A
	}
B:
	aE = m.G1
	if aE == 1 {
		G = 0
		goto a
	}
	goto k
s:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 8
	af = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ah
	u = ag
	goto t
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 8
	goto B
u:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	v = ao
	goto v
w:
	aq = m.G0
	h = aq - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = 268435455
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	i = ar
	j = h
	goto x
y:
	m.StepsLeft = b - 1
	Fn3993(m, i, 16960063, j)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	y = aG
	goto o
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	goto q
D:
	k = 0
	aI = m.G1
	if aI == 2 {
		goto G
	}
	A = k
	B = k
H:
	aP = m.G1
	if aP == 2 {
		goto I
	}
	C = k
J:
	aW = m.G1
	if aW == 0 {
		goto K
	}
	n = A
	o = B
L:
	aZ = m.G1
	D = 0
	if base.B2i32(aZ == D)|base.B2i32(C == D) != 0 {
		goto M
	}
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
P:
	F = 1
	bb = m.G1
	if bb == F {
		G = F
		goto a
	}
	goto E
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = aO
	B = aN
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
	E = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 8
	goto P
I:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	C = aV
	goto J
K:
	aX = m.G0
	l = aX - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = 268435455
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	n = aY
	o = l
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, n, 16960063, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		goto Q
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b
	return c<<4 | 15
}
func Fn7949(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, t, u, v, f, w, x, y, e, j, k, z, A, B int32
	var C, D, E, F, l, G, H, n, o, I, g, c, p, J, K, h int32
	var L, q, N, O, P, Q, R, S, T, U, V, i, W, X, Y int32
	d = 0
	r = m.G1
	if r == 2 {
		goto a
	}
	e = l0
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
	c = k
	p = d
f:
	J = m.G1
	if J == 0 {
		goto g
	}
	h = e
h:
	L = m.G1
	q = 0
	if base.B2i32(L == q)|base.B2i32(l == q) != 0 {
		goto i
	}
j:
	O = m.G1
	if O == 0 {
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
	e = w
	j = y
	k = x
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
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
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
	l = F
	goto d
e:
	H = m.G0
	n = H - 16
	m.G0 = n
	o = 268369920 - e
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	g = o
	c = n
	p = base.B2i32(uint32(I) <= uint32(o))
	goto f
g:
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	h = K
	goto h
i:
	m.StepsLeft = b - 1
	Fn3993(m, h, 16891241, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return g<<4 | 15
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, t, u, v, w, d, x, y, z, A, g, h, k, l, B int32
	var C, D, E, F, G, H, n, I, J, o, i, p, K, L, q, j int32
	var c, N, r, O, P, Q, R, S, T, U, V, e, W, X, Y int32
	f = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l1
	h = l2
	k = f
	l = f
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = f
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	j = k
	c = l
f:
	N = m.G1
	r = 0
	if base.B2i32(N == r)|base.B2i32(n == r) != 0 {
		goto g
	}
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
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = x
	h = y
	k = A
	l = z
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
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	n = H
	goto d
e:
	J = m.G0
	o = 16
	i = J - o
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	p = l0 + 20
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	if K&1 != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L
l:
	j = q
	c = i
	goto f
k:
	q = p
	goto l
g:
	m.StepsLeft = b - 1
	Fn7976(m, j, g, h)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto j
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
}
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, t, u, v, w, d, x, y, z, A, g, h, k, l, B int32
	var C, D, E, F, G, H, n, I, J, o, i, p, K, L, q, j int32
	var c, N, r, O, P, Q, R, S, T, U, V, e, W, X, Y int32
	f = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l1
	h = l2
	k = f
	l = f
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	n = f
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	j = k
	c = l
f:
	N = m.G1
	r = 0
	if base.B2i32(N == r)|base.B2i32(n == r) != 0 {
		goto g
	}
h:
	P = m.G1
	if P == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = x
	h = y
	k = A
	l = z
	goto b
k:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 16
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
	n = H
	goto d
e:
	J = m.G0
	o = 16
	i = J - o
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	p = l0 + 20
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	if K&1 != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L
m:
	j = q
	c = i
	goto f
l:
	q = p
	goto m
g:
	m.StepsLeft = b - 1
	Fn7978(m, j, g, h)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto k
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	goto j
}
func Fn8000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, f, s, t, j, k, c, u, g, l, v, w, h, n, x int32
	var y, i, o, z, A, p, d, B, b, C, q int32
	e = 0
	r = m.G0
	f = r - 16
	if l1 == e {
		goto b
	}
	if l1&3 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s&31 != 20 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	b = t
a:
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C != 0 {
		goto d
	}
	q = 6
e:
	return q
b:
	j = 0
	if 44799 < uint32(l1) {
		goto f
	}
	k = 8
g:
	c = int32(uint32(l1) >> (uint(k) % 32))
	if c == 0 {
		b = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(u) <= uint32(c) {
		b = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	l = g + 20
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if v&1 == 0 {
		goto h
	}
	h = l
i:
	n = int32(uint32(c) >> 9)
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(x) <= uint32(n) {
		d = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = *(*int32)(unsafe.Add(a, uint32(y+n<<2)))
	if i == 0 {
		d = e
		goto c
	}
	o = i + 20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if z&1 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	p = A
k:
	d = p + c&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	if d == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b = B
	goto a
f:
	k = 12
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	h = w
	goto i
j:
	p = o
	goto k
l:
	b = 0
	goto a
d:
	q = 0
	goto e
}
func Fn8055(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, x, y, c, z, A, B, C, D, E, F int32
	var h, G, i, j, k, H, l, n, I, J, d, o, K, e, L, N int32
	var f, O, p, q, P, Q, R, S, T, U, V, r, W, X, Y, Z int32
	var aa int32
	g = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	c = l0
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	h = g
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	d = c
	o = g
g:
	K = m.G1
	if K == 0 {
		goto h
	}
	f = d
i:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(h == p) != 0 {
		goto j
	}
a:
	Q = m.G1
	if Q == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	c = y
	goto c
l:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = 4
	*(*int32)(unsafe.Add(a, uint32(T))) = V + r
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = f
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + r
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
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(j+4))) = i
	k = c + 20
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 40
	n = H + l
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	d = J
	o = k
	goto g
h:
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if N <= L {
		goto a
	}
	f = e + 44
	goto i
j:
	q = 1
	m.StepsLeft = b - 1
	Fn8044(m, f, q)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == q {
		goto l
	}
	goto a
k:
	m.StepsLeft = b
	return 0
}
func Fn8130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, L, N, O, P, Q, d, R, S, T, U, V, f, j, g, k int32
	var l, W, X, Y, Z, aa, ab, ac, n, ad, u, v, ae, af, ag, ah int32
	var ai, aj, ak, c, al, am, an, ao, ap, aq, ar, w, as, x, at, y int32
	var au, z, av, aw, o, ax, A, ay, az, aA, aB, aC, aD, B, aE, aF int32
	var aG, aH, aI, h, aJ, p, aK, aL, q, i, aM, r, C, aN, D, E int32
	var aO, aP, F, s, aQ, aR, G, aS, H, aT, I, J, K, aU, aV, aW int32
	var aX, aY, aZ, e, a0, a1, a2 int32
	t = 0
	L = m.G1
	if L == 2 {
		goto c
	}
	f = l0
	j = l1
	g = l2
	k = l3
	l = t
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	n = t
f:
	ad = m.G1
	u = 0
	if base.B2i32(ad == u)|base.B2i32(n == u) != 0 {
		goto g
	}
	p = g
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	s = l
j:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(n == 1) != 0 {
		goto k
	}
	H = f
l:
	aT = m.G1
	if aT == 0 {
		goto m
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
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = R
	j = V
	g = S
	k = T
	l = U
	goto d
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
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
	n = ac
	goto f
g:
	v = 0
	ae = m.G1
	if ae == 2 {
		goto n
	}
	c = g
o:
	al = m.G1
	if al == 2 {
		goto p
	}
	w = v
q:
	as = m.G1
	if as != 0 {
		goto r
	}
	x = base.B2i32(c == 0)
s:
	at = m.G1
	if at == 0 {
		goto t
	}
u:
	au = m.G1
	z = 0
	if base.B2i32(au == z)|base.B2i32(w == z) != 0 {
		goto v
	}
	o = c
w:
	ax = m.G1
	if ax == 0 {
		goto x
	}
	A = o
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aJ = m.G1
	if aJ == 1 {
		I = g
		J = l
		K = 0
		goto b
	}
	p = h
	goto h
n:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = ak
	goto o
A:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = 4
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + B
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + B
	h = 0
	goto a
p:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	w = ar
	goto q
r:
	x = v
	goto s
t:
	if x|c&3 == 0 {
		A = c
		goto y
	}
	if !(0 <= c+1073741824) {
		goto u
	}
	y = 1
	h = c<<(uint(y)%32) | y
	goto a
v:
	m.StepsLeft = b - 1
	av = Fn3269(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto A
	}
	o = av
	goto w
x:
	h = o
	goto a
z:
	h = A | 1
	goto a
i:
	aL = m.G0
	q = aL - 16
	m.G0 = q
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	r = aM
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	C = Fn8605(m, r)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto C
	}
D:
	E = r + 28
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(E) < uint32(aO+aP<<2) {
		r = E
		goto B
	}
	F = 0
E:
	m.G0 = q + 16
	s = F
	goto j
C:
	aN = *(*int32)(unsafe.Add(a, uint32(C+8)))
	D = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	if D != 0 {
		F = D
		goto E
	}
	goto D
k:
	m.StepsLeft = b - 1
	aR = Fn8127(m, f, j, p, k, 0, s)
	a = m.M
	b = m.StepsLeft
	G = 1
	aS = m.G1
	if aS == G {
		I = p
		J = s
		K = G
		goto b
	}
	H = aR
	goto l
m:
	m.StepsLeft = b
	return H
}
func Fn8163(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aq, ar, as, at, au, w, av, aw, ax, d, x, y, ay, az, aA int32
	var aB, aC, aD, aE, l, aF, P, e, aG, aH, aI, aJ, aK, f, aL, aM int32
	var aN, aO, aP, Q, R, S, z, n, aQ, aR, aS, aT, aU, aV, aW, o int32
	var aX, aY, T, aZ, a0, g, p, q, a1, U, a2, V, a3, a4, A, a5 int32
	var r, a6, W, s, a7, a8, X, a9, h, ba, Y, Z, B, C, bb, bc int32
	var bd, aa, be, ab, bf, D, E, F, G, bg, bh, bi, bj, bk, bl, i int32
	var bm, bn, bo, ac, bp, j, bq, br, bs, ad, ae, bt, af, bu, bv, bw int32
	var bx, by, ag, bz, bA, c, ah, bB, bC, bD, bE, bF, bG, bH, t, bI int32
	var bJ, k, bK, ai, bL, aj, bM, bN, u, bO, bP, ak, bQ, bR, bS, al int32
	var bT, bU, bV, am, bW, H, I, bX, bY, bZ, b0, b1, b2, an, b3, b4 int32
	var b5, ao, ap, b6, J, b7, b8, b9, K, L, N, ca, cb, cc, cd, ce int32
	var cf, O, cg, ch, ci int32
	_ = bP
	v = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	x = v
	y = v
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	l = v
i:
	aF = m.G1
	P = 0
	if base.B2i32(aF == P)|base.B2i32(l == P) != 0 {
		goto j
	}
	j = x
k:
	bq = m.G1
	br = m.G1
	if br != 0 {
		goto l
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ad = base.B2i32(bs&2 == 0)
m:
	if ad != 0 {
		goto n
	}
	ae = 1
o:
	if ae != 0 {
		goto p
	}
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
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
	w = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = av
	x = ax
	y = aw
	goto g
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = N
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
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
	l = aE
	goto i
j:
	e = 0
	aG = m.G1
	if aG == 2 {
		goto s
	}
	Q = e
	R = e
	S = e
	z = e
	n = e
t:
	aQ = m.G1
	if aQ == 2 {
		goto u
	}
	o = e
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	g = Q
	p = R
	q = S
x:
	a1 = m.G1
	if p != 0 {
		goto y
	}
	U = 1
z:
	if U != 0 {
		goto A
	}
	r = g
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	s = p
D:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 1) != 0 {
		goto E
	}
	h = r
F:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	B = s
	C = n
H:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	aa = z
J:
	be = m.G1
	if be == 0 {
		goto K
	}
L:
	ab = h
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		K = d
		L = x
		N = 0
		goto a
	}
	j = ac
	goto k
s:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = aL
	R = aM
	S = aN
	z = aP
	n = aO
	goto t
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = G
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	ac = 0
	goto d
u:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	o = aW
	goto v
w:
	aY = m.G0
	T = aY - 16
	m.G0 = T
	aZ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	a0 = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	g = aZ
	p = base.B2i32(a0 == 0)
	q = T
	goto x
y:
	U = a1
	goto z
A:
	a2 = m.G1
	V = 0
	if base.B2i32(a2 == V)|base.B2i32(o == V) != 0 {
		goto O
	}
	A = g
P:
	a5 = m.G1
	if a5 == 0 {
		ab = A
		goto M
	}
	r = A
	goto B
O:
	m.StepsLeft = b - 1
	a3 = Fn4463(m, g, 8199, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		D = g
		E = p
		F = n
		G = 0
		goto b
	}
	A = a3
	goto P
C:
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	s = W
	goto D
E:
	m.StepsLeft = b - 1
	a8 = Fn4462(m, s, r, 7, 24)
	a = m.M
	b = m.StepsLeft
	X = 1
	a9 = m.G1
	if a9 == X {
		D = r
		E = s
		F = n
		G = X
		goto b
	}
	h = a8
	goto F
G:
	Y = h + 20
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = h + 12
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	B = Y
	C = Z
	goto H
I:
	m.StepsLeft = b - 1
	bc = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		D = h
		E = B
		F = C
		G = 2
		goto b
	}
	aa = bc
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	goto L
N:
	m.G0 = q + 16
	ac = ab
	goto d
l:
	ad = y
	goto m
n:
	ae = bq
	goto o
p:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 1) != 0 {
		goto Q
	}
	J = d
R:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
T:
	goto q
Q:
	af = 0
	bu = m.G1
	if bu == 2 {
		goto U
	}
	c = d
	ah = af
V:
	bB = m.G1
	if bB == 2 {
		goto W
	}
	t = af
X:
	bI = m.G1
	if bI == 0 {
		goto Y
	}
	k = ah
Z:
	bK = m.G1
	if k != 0 {
		goto aa
	}
	ai = 1
ab:
	if ai != 0 {
		goto ac
	}
	al = k
ad:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(t == 2) != 0 {
		goto ae
	}
	am = c
af:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = 1
	b6 = m.G1
	if b6 == ap {
		K = d
		L = j
		N = ap
		goto a
	}
	J = ao
	goto R
U:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(ag)))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	c = bz
	ah = bA
	goto V
c:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = I
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = c
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = H
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	ao = 0
	goto e
W:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	t = bH
	goto X
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	k = bJ & 2
	goto Z
aa:
	ai = bK
	goto ab
ac:
	bL = m.G1
	aj = 0
	if base.B2i32(bL == aj)|base.B2i32(t == aj) != 0 {
		goto ah
	}
	u = k
ai:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(t == 1) != 0 {
		goto aj
	}
ak:
	bR = m.G1
	if bR == 0 {
		goto al
	}
am:
	al = u
	goto ad
ah:
	m.StepsLeft = b - 1
	bM = Fn4742(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		H = k
		I = 0
		goto c
	}
	u = bM
	goto ai
aj:
	m.StepsLeft = b - 1
	bP = Fn8500(m, c, 3633, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bQ = m.G1
	if bQ == ak {
		H = u
		I = ak
		goto c
	}
	goto ak
al:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bS | 33554432
	goto am
ae:
	m.StepsLeft = b - 1
	bU = Fn8487(m, c, 3633)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = al
		I = 2
		goto c
	}
	am = bU
	goto af
ag:
	ao = am
	goto e
S:
	m.StepsLeft = b - 1
	Fn4734(m, J, 4487, j)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = J
		L = j
		N = 2
		goto a
	}
	goto T
r:
	m.StepsLeft = b
	return j
}
func Fn8239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, al, am, an, ao, ap, L, aq, ar, r, N, as, at, au, av, aw int32
	var ax, ay, s, az, aA, O, e, aB, P, f, aC, aD, aE, aF, aG, g int32
	var aH, aI, aJ, aK, aL, c, h, i, Q, R, aM, aN, aO, aP, aQ, aR int32
	var aS, t, aT, aU, S, d, j, aV, aW, T, U, z, k, l, aX, u int32
	var A, B, aY, V, aZ, a0, W, a1, X, a2, v, a3, n, o, p, a4 int32
	var Y, a5, a6, Z, aa, ab, a7, a8, a9, C, ba, bb, bc, D, E, F int32
	var G, bd, be, bf, bg, bh, bi, q, bj, bk, bl, ac, bm, H, bn, w int32
	var bo, bp, ad, bq, x, br, bs, bt, bu, bv, bw, bx, by, y, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ae, af, bH, bI, ag, bJ, bK, bL, bM, bN int32
	var bO, ah, bP, bQ, bR, bS, bT, ai, bU, aj, bV, I, J, bW, bX, bY int32
	var bZ, b0, b1, ak, b2, b3, b4 int32
	var b5 int64
	K = 0
	al = m.G1
	if al == 2 {
		goto f
	}
	r = l0
	N = K
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	s = K
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	e = N
k:
	aB = m.G1
	P = 0
	if base.B2i32(aB == P)|base.B2i32(s == P) != 0 {
		goto l
	}
	H = r
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	w = H
o:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	x = w
q:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 2) != 0 {
		goto r
	}
	aj = x
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+4))
	r = aq
	N = ar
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
	ak = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = e
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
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
	s = ay
	goto i
j:
	aA = m.G0
	O = aA - 16
	m.G0 = O
	e = O
	goto k
l:
	f = 0
	aC = m.G1
	if aC == 2 {
		goto u
	}
	c = r
	h = f
	i = f
	Q = f
	R = f
v:
	aM = m.G1
	if aM == 2 {
		goto w
	}
	t = f
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	d = Q
	j = R
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	z = h
	k = i
	l = d
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
	B = z
D:
	aY = m.G1
	V = 0
	if base.B2i32(aY == V)|base.B2i32(t == V) != 0 {
		goto E
	}
F:
	a0 = m.G1
	if a0 == 0 {
		goto G
	}
	W = B
H:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	n = W
	o = k
	p = l
b:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(t == 1) != 0 {
		goto J
	}
K:
	a6 = m.G1
	if a6 == 0 {
		goto L
	}
	Z = n
	aa = o
	ab = p
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	C = Z
O:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(t == 2) != 0 {
		goto P
	}
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		I = r
		J = 0
		goto a
	}
	H = ac
	goto m
u:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aH
	h = aI
	i = aL
	Q = aJ
	R = aK
	goto v
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = G
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = E
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	ac = 0
	goto d
w:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	t = aS
	goto x
y:
	aU = m.G0
	S = aU - 16
	m.G0 = S
	d = base.B2i32(c == 0)
	j = S
	goto z
A:
	if d != 0 {
		n = h
		o = i
		p = d
		goto b
	}
	if c&3 != 0 {
		n = h
		o = i
		p = d
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		n = h
		o = i
		p = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	z = U
	k = T
	l = U
	goto B
C:
	u = z
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18085776 {
		W = u
		goto H
	}
	A = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if A != 0 {
		u = A
		goto S
	}
	B = A
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, l, 18085776)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		D = B
		E = k
		F = l
		G = 0
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	X = c + 20
	if k&1 == 0 {
		goto T
	}
	v = X
U:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(v+28))))
	if a3&14336 == 6144 {
		Z = v
		aa = k
		ab = l
		goto M
	}
	m.G0 = j + 16
	ac = v
	goto d
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	v = a2
	goto U
J:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16877298)
	a = m.M
	b = m.StepsLeft
	Y = 1
	a5 = m.G1
	if a5 == Y {
		D = n
		E = o
		F = p
		G = Y
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	a9 = Fn6057(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	C = a8
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, C, 16996176, j)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		D = C
		E = aa
		F = ab
		G = 2
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b5
	w = e + 8
	goto o
p:
	m.StepsLeft = b - 1
	bp = Fn8290(m, w)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bq = m.G1
	if bq == ad {
		I = w
		J = ad
		goto a
	}
	x = bp
	goto q
r:
	bs = m.G1
	if bs == 2 {
		goto V
	}
	y = x
W:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto X
	}
	ae = 0
Y:
	if base.B2i32(bz == 0)|base.B2i32(ae == 0) != 0 {
		goto Z
	}
	ag = y
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bU = m.G1
	if bU == 1 {
		I = x
		J = 2
		goto a
	}
	aj = ai
	goto s
V:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	y = by
	goto W
ac:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + ah
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = y
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + ah
	ai = 0
	goto e
X:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto Y
Z:
	af = 1
	m.StepsLeft = b - 1
	bH = Fn6111(m, y, af)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == af {
		goto ac
	}
	ag = bH
	goto aa
ab:
	ai = ag
	goto e
t:
	m.G0 = e + 16
	m.StepsLeft = b
	return aj
}
func Fn8439(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, A, B, C, D, e, E, F, G, H, c, p, q, r, I int32
	var J, K, L, N, O, P, s, Q, R, i, t, S, u, j, T, v int32
	var w, f, k, l, n, U, x, V, W, g, X, y, Y, Z, o, aa int32
	var ab, ac, ad, ae, af, h, ag, ah, ai int32
	d = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	c = l0
	p = d
	q = d
	r = d
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	s = d
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	f = c
	k = p
	l = q
	n = r
g:
	U = m.G1
	x = 0
	if base.B2i32(U == x)|base.B2i32(s == x) != 0 {
		goto h
	}
	g = f
i:
	X = m.G1
	if X == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G2
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = C - 16
	D = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = E
	p = H
	q = F
	r = G
	goto c
k:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 16
	m.StepsLeft = b
	return 0
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 4
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = P
	goto e
f:
	R = m.G0
	i = R - 16
	m.G0 = i
	t = 0
	if c == t {
		goto l
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if S&8220 != 0 {
		goto m
	}
	v = c
n:
	w = v
o:
	f = w
	k = i + 15
	l = t
	n = i
	goto g
l:
	w = 0
	goto o
m:
	u = c
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(u+20)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if T&8220 != 0 {
		u = j
		goto p
	}
	v = j
	goto n
h:
	m.StepsLeft = b - 1
	V = Fn8430(m, f, k, 4644)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto k
	}
	g = V
	goto i
j:
	if g == 2 {
		o = l
		goto a
	}
	y = g + 16
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Y&32 == 0 {
		o = y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	o = Z
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return o
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, v, w, e, x, y, z, A, f, c, d, l, n int32
	var B, h, C, D, E, F, G, H, I, i, J, o, K, L, j, N int32
	var O, p, P, Q, q, r, R, S, T, U, V, W, g, X, Y, Z int32
	k = 0
	s = m.G1
	if s == 2 {
		goto c
	}
	f = l0
	c = l1
	d = l2
	l = k
d:
	if d != 0 {
		goto e
	}
	n = 0
f:
	B = m.G1
	if B != 0 {
		goto g
	}
	h = n
h:
	C = m.G1
	if C == 2 {
		goto i
	}
	i = k
j:
	J = m.G1
	o = 0
	if base.B2i32(J == o)|base.B2i32(i == o) != 0 {
		goto k
	}
l:
	L = m.G1
	if L != 0 {
		goto m
	}
	j = base.B2i32(c == 0)
n:
	N = m.G1
	if N == 0 {
		goto o
	}
p:
	O = m.G1
	if base.B2i32(O == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
a:
	Q = m.G1
	if Q == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V + 4
	W = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 16
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = x
	c = y
	d = z
	l = A
	goto d
e:
	n = d + 12
	goto f
g:
	h = l
	goto h
i:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto j
k:
	m.StepsLeft = b - 1
	Fn7471(m, h, f, c)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		q = f
		r = 0
		goto b
	}
	goto l
m:
	j = f
	goto n
o:
	if j != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn4467(m, d, c)
	a = m.M
	b = m.StepsLeft
	p = 1
	P = m.G1
	if P == p {
		q = j
		r = p
		goto b
	}
	goto a
r:
	m.StepsLeft = b
	return 0
}
func Fn8575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ah, ai, aj, ak, al, j, am, an, ao, ap, k, c, J, K, aq int32
	var ar, as, at, au, av, aw, u, ax, ay, l, az, n, aA, L, o, aB int32
	var v, d, N, O, P, Q, w, R, S, T, x, U, V, aC, g, W int32
	var aD, y, z, aE, X, A, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN int32
	var aO, B, C, p, Y, Z, aP, aQ, aR, aS, aT, aU, aV, q, aW, aX int32
	var e, D, E, aY, aa, aZ, a0, f, a1, F, a2, a3, a4, a5, a6, ab int32
	var a7, G, H, a8, a9, ba, bb, bc, bd, i, be, bf, bg, ac, bh, r int32
	var bi, bj, bk, ad, bl, ae, bm, af, ag, bn, bo, bp, bq, br, bs, s int32
	var bt, bu, bv int32
	var I int64
	_ = a2
	t = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	k = l0
	c = l1
	J = t
	K = t
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	u = t
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	y = J
	z = K
k:
	aE = m.G1
	X = 0
	if base.B2i32(aE == X)|base.B2i32(u == X) != 0 {
		goto l
	}
	r = c
m:
	bi = m.G1
	if bi|r == 0 {
		goto n
	}
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(u == 1) != 0 {
		goto o
	}
	ae = k
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = am
	c = ap
	J = an
	K = ao
	goto g
d:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ag
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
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
	u = aw
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay == 0 {
		goto r
	}
	l = c + 1
	if l&3 == 0 {
		d = l
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		g = l
		goto b
	}
	n = c + 2
	if n&3 == 0 {
		d = n
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aA == 0 {
		g = n
		goto b
	}
	L = 3
	o = c + L
	if o&L == 0 {
		d = o
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aB == 0 {
		g = o
		goto b
	}
	v = c + 4
	if v&3 != 0 {
		g = v
		goto b
	}
	d = v
a:
	N = d - 5
	O = d - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto s
	}
	T = Q
	x = w
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = T + U
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aC != 0 {
		T = V
		x = x + U
		goto t
	}
	g = V
b:
	W = g - c
u:
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	y = aD
	z = W
	goto k
r:
	W = 0
	goto u
l:
	A = 0
	aF = m.G1
	if aF == 2 {
		goto v
	}
	B = c
	C = z
	p = y
	Y = A
	Z = A
w:
	aP = m.G1
	if aP == 2 {
		goto x
	}
	q = A
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	D = Y
	E = Z
A:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(q == aa) != 0 {
		goto B
	}
	f = p
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(q == 2) != 0 {
		goto F
	}
	ab = f
G:
	a7 = m.G1
	if a7 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = m.G1
	if bh == 1 {
		af = c
		ag = 0
		goto d
	}
	r = ac
	goto m
v:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = aK
	C = aO
	p = aL
	Y = aM
	Z = aN
	goto w
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	ac = 0
	goto e
x:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	q = aV
	goto y
z:
	aX = m.G0
	e = aX - 32
	m.G0 = e
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	D = e
	E = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	aZ = Fn7535(m, E, B, C, p)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = p
		H = 0
		goto c
	}
	f = aZ
	goto C
D:
	F = 1
	m.StepsLeft = b - 1
	a2 = Fn7931(m, f, F)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == F {
		G = f
		H = F
		goto c
	}
	goto E
F:
	m.StepsLeft = b - 1
	a5 = Fn7958(m, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		G = f
		H = 2
		goto c
	}
	ab = a5
	goto G
H:
	m.G0 = D + 32
	ac = ab
	goto e
n:
	m.StepsLeft = b
	return 2
o:
	m.StepsLeft = b - 1
	bk = Fn8485(m, k, r, 2)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bl = m.G1
	if bl == ad {
		af = r
		ag = ad
		goto d
	}
	ae = bk
	goto p
q:
	m.StepsLeft = b
	return ae
}
func Fn8607(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var p, h, f, q, j, r, k, s, i, t, l, d, e, u, n, v int32
	var w, g, x, o, y, z, b int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p&2 == 0 {
		goto c
	}
	l = l0
d:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if e == d {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(u)>>12)&31 - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = d
	case 5:
		goto g
	}
a:
	m.StepsLeft = c
	return b
c:
	h = l0
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if f == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(q)>>12)&31 - 1 {
	case 0:
		b = f
		goto a
	default:
	case 5:
		goto i
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(h-4)))
	i = s & -4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t&2 == 0 {
		h = i
		goto h
	}
	l = i
	goto d
i:
	j = *(*int32)(unsafe.Add(a, uint32(f+8)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r&15 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if k != 0 {
		b = k
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if g == 0 {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	switch int32(uint32(x)>>12)&31 - 1 {
	case 0:
		goto j
	default:
		b = d
		goto a
	case 5:
		goto k
	}
e:
	m.StepsLeft = c
	return e
g:
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if v&15 != 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+12)))
	m.StepsLeft = c
	return w
j:
	b = g
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y&15 != 0 {
		b = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+12)))
	m.StepsLeft = c
	return z
}
func Fn8644(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, x, y, e, z, A, B, C, c, i, n, o, D int32
	var E, F, G, H, I, J, j, K, L, N, f, g, k, O, p, P int32
	var Q, l, R, S, q, T, r, U, s, t, V, W, X, Y, Z, aa int32
	var h, ab, ac, ad int32
	d = 0
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	i = d
	n = d
	o = d
c:
	D = m.G1
	if D == 2 {
		goto d
	}
	j = d
e:
	K = m.G1
	if K == 0 {
		goto f
	}
	f = c
	g = n
	k = o
g:
	O = m.G1
	p = 0
	if base.B2i32(O == p)|base.B2i32(j == p) != 0 {
		goto h
	}
	l = i
i:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(j == 1) != 0 {
		goto j
	}
	r = f
k:
	U = m.G1
	if U == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 16
	y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = z
	i = C
	n = A
	o = B
	goto c
a:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 16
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
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = N
	g = L
	k = c + 8
	goto g
h:
	m.StepsLeft = b - 1
	P = Fn8651(m, g)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		s = i
		t = 0
		goto a
	}
	l = P
	goto i
j:
	m.StepsLeft = b - 1
	S = Fn8860(m, g, 0, f, l)
	a = m.M
	b = m.StepsLeft
	q = 1
	T = m.G1
	if T == q {
		s = l
		t = q
		goto a
	}
	r = S
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	goto m
}
func Fn8685(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ac, ad, ae, af, ag, q, ah, ai, aj, f, H, I, ak, al, am int32
	var an, ao, ap, aq, r, ar, as, J, K, at, g, c, au, L, h, av int32
	var aw, ax, ay, az, i, aA, aB, aC, aD, s, N, O, P, aE, aF, aG int32
	var aH, aI, aJ, aK, Q, aL, aM, t, aN, j, u, v, w, aO, R, aP int32
	var aQ, k, aR, S, aS, aT, x, aU, aV, aW, aX, aY, aZ, l, a0, a1 int32
	var a2, T, a3, y, a4, z, n, a5, A, e, a6, B, U, a7, a8, C int32
	var V, a9, ba, D, W, bb, bc, X, o, E, F, Y, bd, be, d, bf int32
	var Z, bg, bh, aa, ab, bi, bj, bk, bl, bm, bn, G, bo, bp, bq int32
	p = 0
	ac = m.G1
	if ac == 2 {
		goto f
	}
	f = l0
	H = p
	I = p
g:
	ak = m.G1
	if ak == 2 {
		goto h
	}
	r = p
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	g = H
	c = I
k:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(r == L) != 0 {
		goto l
	}
	y = g
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
o:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	f = ah
	H = aj
	I = ai
	goto g
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ab
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	m.StepsLeft = b
	return
h:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	r = aq
	goto i
j:
	as = m.G0
	J = 16
	K = as - J
	m.G0 = K
	at = *(*int32)(unsafe.Add(a, uint32(f+J)))
	g = at
	c = K
	goto k
l:
	h = 0
	av = m.G1
	if av == 2 {
		goto t
	}
	s = g
	N = h
	O = h
	P = h
u:
	aE = m.G1
	if aE == 2 {
		goto v
	}
	Q = h
w:
	aL = m.G1
	if aL == 0 {
		goto x
	}
	j = s
	u = N
	v = O
	w = P
y:
	aO = m.G1
	R = 0
	if base.B2i32(aO == R)|base.B2i32(Q == R) != 0 {
		goto z
	}
	k = j
A:
	aR = m.G1
	if aR == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		aa = g
		ab = 0
		goto b
	}
	y = T
	goto m
t:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = aA
	N = aD
	O = aB
	P = aC
	goto u
C:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	T = 0
	goto c
v:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Q = aK
	goto w
x:
	aM = m.G0
	t = aM - 16
	m.G0 = t
	m.StepsLeft = b - 1
	aN = Fn6056(m, s)
	a = m.M
	b = m.StepsLeft
	j = aN
	u = t + 15
	v = 0
	w = t
	goto y
z:
	m.StepsLeft = b - 1
	aP = Fn8430(m, j, u, 4644)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto C
	}
	k = aP
	goto A
B:
	if k == 2 {
		x = v
		goto d
	}
	S = k + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aS&32 == 0 {
		x = S
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	x = aT
d:
	m.G0 = w + 16
	T = x
	goto c
n:
	z = *(*int32)(unsafe.Add(a, uint32(f+12)))
	n = 0
	a5 = m.G0
	A = a5 - 16
	if 174 < uint32(z) {
		goto D
	}
	e = z
E:
	if e == 0 {
		d = n
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(a6) <= uint32(e) {
		d = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	U = B + 20
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if a7&1 == 0 {
		goto F
	}
	C = U
G:
	V = int32(uint32(e) >> 9)
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(a9) <= uint32(V) {
		o = n
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ba+V<<2)))
	if D == 0 {
		o = n
		goto e
	}
	W = D + 20
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if bb&1 != 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bc
I:
	o = X + e&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	E = 0
	if o == E {
		d = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if F == 0 {
		d = E
		goto a
	}
	Y = F + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bd&32 == 0 {
		d = Y
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = be
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto o
D:
	e = int32(uint32(z) >> 4)
	goto E
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	C = a8
	goto G
H:
	X = W
	goto I
p:
	m.StepsLeft = b - 1
	Fn4004(m, 3, 16806055, c)
	a = m.M
	b = m.StepsLeft
	Z = 1
	bg = m.G1
	if bg == Z {
		aa = y
		ab = Z
		goto b
	}
	goto q
r:
	m.G0 = c + 16
	goto s
}
func Fn8758(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, O, P, Q, R, S, w, T, U, x, y, V, W, X, Y, Z int32
	var aa, ab, z, ac, ad, k, l, c, A, f, ae, af, B, n, o, C int32
	var D, E, p, q, ag, ah, r, ai, F, s, aj, ak, al, am, an, G int32
	var ao, ap, d, e, aq, ar, as, at, au, av, aw, h, ax, ay, H, az int32
	var i, aA, I, aB, aC, t, aD, J, aE, aF, K, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, u, v, aO, aP, aQ, aR, aS, aT, L, aU, aV, aW, aX int32
	var aY, j, aZ, a0, a1, a2, a3, a4, a5, N, a6, a7, a8 int32
	g = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	x = g
	y = g
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	z = g
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	c = x
	A = g
	f = y
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	r = f
k:
	ai = m.G1
	F = 0
	if base.B2i32(ai == F)|base.B2i32(z == F) != 0 {
		goto l
	}
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	j = r
a:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 8
	S = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = U
	y = T
	goto e
q:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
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
	z = ab
	goto g
h:
	ad = m.G0
	k = ad - 16
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	c = l
	A = base.B2i32(l == 0)
	f = k
	goto i
j:
	if A != 0 {
		j = f
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if af&2 != 0 {
		j = f
		goto a
	}
	B = c + 104
	m.StepsLeft = b - 1
	Fn8091(m, B)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	o = *(*int32)(unsafe.Add(a, uint32(c+100)))
	if uint32(n) < uint32(o) {
		goto r
	}
	C = (n-o)>>2 + 1
s:
	D = *(*int32)(unsafe.Add(a, uint32(c+108)))
	E = int32(uint32(D) >> 2)
	if E == 0 {
		goto t
	}
	if uint32(D) < 8196 {
		goto u
	}
	p = base.B2i32(uint32(E-2048) < uint32(C))
c:
	if p == 0 {
		j = f
		goto a
	}
	q = c + 84
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ah = ag | 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ah)
	r = q
	goto k
r:
	C = (o - n) >> 2
	goto s
t:
	p = 0
	goto c
u:
	p = 1
	goto c
l:
	s = 0
	aj = m.G1
	if aj == 2 {
		goto v
	}
	d = c
	e = s
w:
	aq = m.G1
	if aq == 2 {
		goto x
	}
	h = s
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	H = s
A:
	az = m.G1
	if az == 0 {
		goto B
	}
	i = e
C:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(h == I) != 0 {
		goto D
	}
E:
	aC = m.G1
	if aC == 0 {
		goto F
	}
	t = i
G:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto J
	}
	K = t
K:
	aG = m.G1
	if aG == 0 {
		goto L
	}
M:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	aN = m.G1
	if aN == 0 {
		goto P
	}
Q:
	aX = m.G1
	if aX == 1 {
		goto q
	}
	goto m
v:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 8
	an = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = ao
	e = ap
	goto w
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = v
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = u
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	goto Q
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	h = aw
	goto y
z:
	m.StepsLeft = b - 1
	ay = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	H = ay
	goto A
B:
	if H != 0 {
		t = e
		goto G
	}
	if 2 <= uint32(e) {
		K = e
		goto K
	}
	i = e ^ 1
	goto C
D:
	m.StepsLeft = b - 1
	Fn8597(m, d, i)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		u = i
		v = 0
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn4013(m, 16939024, 0)
	a = m.M
	b = m.StepsLeft
	J = 1
	aE = m.G1
	if aE == J {
		u = t
		v = J
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aH = 2
	*(*uint8)(unsafe.Add(a, uint32(d+84))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+216)))
	*(*int32)(unsafe.Add(a, uint32(d+76))) = aK
	goto M
N:
	m.StepsLeft = b - 1
	Fn4142(m, d, 6)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		u = K
		v = 2
		goto b
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = j + 16
	goto p
}
func Fn8809(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, s, d, g, t, u, v, w, c, x, n, h, i, o, j, p int32
	var y, k, q, r, l, z, e int32
	f = 0
	s = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(s-16)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	t = *(*int32)(unsafe.Add(a, uint32(g+44)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u&128 == f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	c = g + 72
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v+w<<2) <= uint32(c-16) {
		e = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	if n&128 != 0 {
		goto e
	}
	h = c - 16
f:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+16)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	j = o & 2147418113
	if j == 858980353 {
		goto a
	}
	if j == 1145307137 {
		goto a
	}
	if o&2 == 0 {
		goto g
	}
	r = i
	l = j
h:
	if l == 858980353 {
		goto a
	}
	if l == 1145307137 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if z != 0 {
		e = 6
		goto b
	}
a:
	e = 0
b:
	m.StepsLeft = b
	return e
c:
	h = g + 28
	goto f
e:
	if n&2048 != 0 {
		c = c + 28
		goto d
	}
	e = f
	goto b
g:
	p = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(p-4)))
	k = y & -4
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q&2 == 0 {
		p = k
		goto i
	}
	r = k
	l = q & 2147418113
	goto h
}
func Fn8835(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, X, Y, Z, aa, ab, o, ac, ad, ae, c, p, q, af, ag, ah int32
	var ai, aj, ak, al, g, am, D, an, ao, d, ap, r, aq, ar, as, at int32
	var au, s, av, aw, ax, e, E, F, ay, az, aA, aB, aC, aD, aE, G int32
	var aF, H, aG, aH, I, aI, t, h, aJ, aK, u, aL, J, aM, aN, K int32
	var L, aO, aP, aQ, aR, aS, aT, aU, v, aV, aW, aX, N, O, aY, i int32
	var aZ, a0, P, Q, a1, w, a2, a3, a4, a5, a6, j, a7, a8, a9, ba int32
	var f, x, R, S, bb, bc, bd, be, bf, bg, bh, T, bi, U, bj, bk int32
	var bl, V, y, k, bm, W, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, l, by, bz, bA, bB, bC, z, A, B, bD, bE, bF, bG, bH, bI int32
	var C, bJ, bK, bL int32
	_ = bn
	n = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	p = n
	q = n
e:
	af = m.G1
	if af == 2 {
		goto f
	}
	g = n
g:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(g == D) != 0 {
		goto h
	}
	d = p
i:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(g == 1) != 0 {
		goto j
	}
	i = c
k:
	aZ = m.G1
	a0 = m.G1
	if a0 != 0 {
		goto l
	}
	P = base.B2i32(i == 2)
m:
	if P != 0 {
		goto n
	}
	Q = 1
o:
	if Q != 0 {
		goto p
	}
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = ac
	p = ae
	q = ad
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = B
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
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
	g = al
	goto g
h:
	m.StepsLeft = b - 1
	an = Fn8834(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = c
		A = p
		B = 0
		goto a
	}
	d = an
	goto i
j:
	r = 0
	aq = m.G1
	if aq == 2 {
		goto s
	}
	e = c
	E = r
	F = r
t:
	ay = m.G1
	if ay == 2 {
		goto u
	}
	G = r
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
	t = E
	h = F
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	u = t
z:
	aL = m.G1
	J = 0
	if base.B2i32(aL == J)|base.B2i32(G == J) != 0 {
		goto A
	}
	K = h
B:
	L = K
C:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = 1
	aY = m.G1
	if aY == O {
		z = c
		A = d
		B = O
		goto a
	}
	i = N
	goto k
s:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = av
	E = aw
	F = ax
	goto t
E:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
	N = 0
	goto b
u:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto v
w:
	H = e + 20
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if aG&1 != 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aH
G:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	t = base.B2i32(aI&8 == 0)
	h = 2
	goto x
F:
	I = H
	goto G
y:
	if t != 0 {
		L = h
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, _consts[66]))
	u = aK
	goto z
A:
	m.StepsLeft = b - 1
	aM = Fn8487(m, e, u)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto E
	}
	K = aM
	goto B
D:
	N = L
	goto b
l:
	P = q
	goto m
n:
	Q = aZ
	goto o
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	goto q
H:
	w = 0
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	f = d
	x = i
	R = w
	S = w
K:
	bb = m.G1
	if bb == 2 {
		goto L
	}
	T = w
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
	y = R
	k = S
O:
	bm = m.G1
	W = 0
	if base.B2i32(bm == W)|base.B2i32(T == W) != 0 {
		goto P
	}
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
c:
	bB = m.G1
	if bB == 1 {
		z = i
		A = d
		B = 2
		goto a
	}
	goto I
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = a7
	x = a8
	R = ba
	S = a9
	goto K
S:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	goto c
L:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	T = bh
	goto M
N:
	U = f + 20
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bk&1 != 0 {
		goto T
	}
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bl
U:
	y = bj
	k = V
	goto O
T:
	V = U
	goto U
P:
	m.StepsLeft = b - 1
	bn = Fn8500(m, f, y, x)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto S
	}
	goto Q
R:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	br = bq | 2048
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(br)
	goto c
r:
	m.StepsLeft = b
	return d
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, w, x, y, z, c, A, B, C, D, E, F, f, g, h int32
	var l, n, o, G, H, I, J, K, L, N, p, O, q, r, P, s int32
	var i, j, k, Q, t, R, S, u, T, U, V, W, X, Y, Z, d int32
	var aa, ab, ac int32
	e = 0
	v = m.G1
	if v == 2 {
		goto a
	}
	f = l0
	g = l1
	h = l2
	l = e
	n = e
	o = e
b:
	G = m.G1
	if G == 2 {
		goto c
	}
	p = e
d:
	O = m.G1
	if O == 0 {
		goto e
	}
	i = l
	j = n
	k = o
f:
	Q = m.G1
	t = 0
	if base.B2i32(Q == t)|base.B2i32(p == t) != 0 {
		goto g
	}
	u = f
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 24
	z = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = A
	g = B
	h = C
	l = F
	n = D
	o = E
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
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 24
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
	p = N
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(h+16)))
	r = 4
	P = *(*int32)(unsafe.Add(a, uint32(g+r)))
	s = P - q<<2
	i = q
	j = s
	k = s - r
	goto f
g:
	m.StepsLeft = b - 1
	R = Fn8967(m, f, g, h, i, j, k)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	u = R
	goto h
i:
	m.StepsLeft = b
	return u
}
func Fn8980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, t, u, v, w, c, x, y, z, A, B, C, f, h, e int32
	var i, n, o, D, E, F, G, H, I, J, p, K, L, N, O, j int32
	var k, l, P, q, Q, R, r, S, T, U, V, W, X, Y, d, Z int32
	var aa, ab int32
	g = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	f = l0
	h = l1
	e = l2
	i = l3
	n = g
	o = g
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	p = g
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	j = e
	k = n
	l = o
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(p == q) != 0 {
		goto g
	}
	r = f
h:
	S = m.G1
	if S == 0 {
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
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = x
	h = y
	e = z
	i = A
	n = C
	o = B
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
	d = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 24
	m.StepsLeft = b
	return 0
c:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	p = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	j = O
	k = N
	l = L
	goto f
g:
	m.StepsLeft = b - 1
	Q = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, h, l, k, j)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == 1 {
		goto j
	}
	r = Q
	goto h
i:
	m.StepsLeft = b
	return r
}
func Fn8997(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, u, v, w, x, g, y, z, A, d, l, n, B, C, D int32
	var E, F, G, H, h, I, J, o, K, e, c, L, p, N, O, i int32
	var P, j, Q, q, R, S, T, r, s, U, V, W, X, Y, Z, k int32
	var aa, ab, ac int32
	f = 0
	t = m.G1
	if t == 2 {
		goto b
	}
	d = l0
	l = f
	n = f
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	h = f
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	e = l
	c = n
g:
	L = m.G1
	p = 0
	if base.B2i32(L == p)|base.B2i32(h == p) != 0 {
		goto h
	}
	i = e
i:
	P = m.G1
	if P == 0 {
		goto j
	}
	j = i
k:
	Q = m.G1
	if base.B2i32(Q == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	S = m.G1
	if S == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = y
	l = A
	n = z
	goto c
a:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = s
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 12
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
	h = H
	goto e
f:
	J = m.G0
	o = J - 16
	m.G0 = o
	K = *(*int32)(unsafe.Add(a, _consts[67]))
	e = K
	c = o
	goto g
h:
	m.StepsLeft = b - 1
	N = m.T0[e].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.G1
	if O == 1 {
		r = e
		s = 0
		goto a
	}
	i = N
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = c + 12
	goto k
l:
	m.StepsLeft = b - 1
	Fn7979(m, d, 4818, j)
	a = m.M
	b = m.StepsLeft
	q = 1
	R = m.G1
	if R == q {
		r = j
		s = q
		goto a
	}
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return T
}
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, u, v, w, x, c, y, z, A, B, C, D, f, n, d int32
	var h, o, p, E, F, G, H, I, J, K, q, L, N, O, P, Q int32
	var i, j, k, l, R, r, S, T, s, U, V, W, X, Y, Z, aa int32
	var e, ab, ac, ad int32
	g = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	n = l1
	d = l2
	h = l3
	o = g
	p = g
b:
	E = m.G1
	if E == 2 {
		goto c
	}
	q = g
d:
	L = m.G1
	if L == 0 {
		goto e
	}
	i = n
	j = d
	k = o
	l = p
f:
	R = m.G1
	r = 0
	if base.B2i32(R == r)|base.B2i32(q == r) != 0 {
		goto g
	}
	s = f
h:
	U = m.G1
	if U == 0 {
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
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = y
	n = z
	d = A
	h = B
	o = D
	p = C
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
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 24
	m.StepsLeft = b
	return 0
c:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = K
	goto d
e:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = N
	j = Q
	k = P
	l = O
	goto f
g:
	m.StepsLeft = b - 1
	S = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, l, k, j)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto j
	}
	s = S
	goto h
i:
	m.StepsLeft = b
	return s
}
func Fn9116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, P, Q, t, R, S, i, u, T, U, V, W, X, Y int32
	var Z, j, aa, v, ab, k, e, ac, ad, f, ae, w, x, af, ag, g int32
	var ah, ai, y, l, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at int32
	var n, o, p, h, z, A, au, av, aw, ax, ay, az, aA, B, aB, aC int32
	var q, C, r, s, aD, D, aE, aF, E, aG, aH, aI, aJ, aK, aL, aM int32
	var d, aN, aO, aP, F, G, aQ, H, aR, I, J, aS, aT, aU, aV, aW int32
	var aX, K, aY, aZ, a0 int32
	L = m.G1
	if L == 2 {
		goto c
	}
	i = l0
	u = l1
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	j = 0
f:
	aa = m.G1
	if aa == 0 {
		goto g
	}
	k = i
	e = u
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	f = k
j:
	ae = m.G1
	w = 0
	if base.B2i32(ae == w)|base.B2i32(j == w) != 0 {
		goto k
	}
l:
	ag = m.G1
	if ag == 0 {
		goto m
	}
	g = f
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	H = g
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = R
	u = S
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = J
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 8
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
	j = Z
	goto f
g:
	v = i + 72
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	k = v
	e = ab
	goto h
i:
	if e != 0 {
		g = k
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	f = ad
	goto j
k:
	x = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16956154, x)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		I = f
		J = x
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto p
q:
	y = 2
	l = 0
	aj = m.G1
	if aj == y {
		goto t
	}
	n = 380
	o = y
	p = 4934
	h = e
	z = l
	A = l
u:
	au = m.G1
	if au == 2 {
		goto v
	}
	B = l
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	r = z
	s = A
y:
	aD = m.G1
	D = 0
	if base.B2i32(aD == D)|base.B2i32(B == D) != 0 {
		goto z
	}
	E = h
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = 1
	aQ = m.G1
	if aQ == G {
		I = g
		J = G
		goto a
	}
	H = F
	goto r
t:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 24
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = ao
	o = ap
	p = aq
	h = ar
	z = at
	A = as
	goto u
C:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 24
	F = 0
	goto b
v:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto w
x:
	aC = m.G0
	q = aC - 16
	m.G0 = q
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = C
	r = C
	s = q
	goto y
z:
	m.StepsLeft = b - 1
	aE = Fn4149(m, r, n, o, p, h)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto C
	}
	E = aE
	goto A
B:
	m.G0 = s + 16
	F = E
	goto b
s:
	m.StepsLeft = b
	return H
}
func Fn9117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, v, w, x, e, y, z, A, f, j, k, B, C, D int32
	var E, F, G, H, l, I, J, g, n, o, p, h, d, q, r, K int32
	var L, s, N, O, P, Q, R, S, T, U, V, i, W, X, Y int32
	c = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	j = c
	k = c
b:
	B = m.G1
	if B == 2 {
		goto c
	}
	l = c
d:
	I = m.G1
	if I == 0 {
		goto e
	}
	h = j
	d = k
	q = c
	r = c
f:
	K = m.G1
	if K == 0 {
		goto g
	}
h:
	L = m.G1
	s = 0
	if base.B2i32(L == s)|base.B2i32(l == s) != 0 {
		goto i
	}
j:
	O = m.G1
	if O == 0 {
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
a:
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 12
	x = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = y
	j = A
	k = z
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
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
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
	g = J - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	o = n + 72
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = o
	d = g
	q = base.B2i32(p == 0)
	r = p
	goto f
g:
	if q != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	goto h
i:
	m.StepsLeft = b - 1
	Fn4013(m, 16835145, d)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto n
	}
	goto j
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.G0 = d + 16
	m.StepsLeft = b
	return 2
}
func Fn9121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, i, z, A, j, k, B, C, D, E, F, G int32
	var H, e, I, J, f, l, K, g, c, L, N, d, O, n, o, P int32
	var Q, h, R, S, p, T, q, U, r, s, V, W, X, Y, Z, aa int32
	var t, ab, ac, ad int32
	u = m.G1
	if u == 2 {
		goto b
	}
	j = l0
	k = l1
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	e = 0
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	g = j
	c = k
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	d = g
i:
	O = m.G1
	n = 0
	if base.B2i32(O == n)|base.B2i32(e == n) != 0 {
		goto j
	}
k:
	Q = m.G1
	if Q == 0 {
		goto l
	}
	h = d
m:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	q = c
o:
	U = m.G1
	if U == 0 {
		goto p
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
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = z
	k = A
	goto c
a:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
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
	J = m.G0
	f = J - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l+72)))
	g = f
	c = K
	goto g
h:
	if c != 0 {
		h = g
		goto m
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	d = N
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	Fn3993(m, d, 16888673, o)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		r = d
		s = o
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	S = Fn9103(m, c)
	a = m.M
	b = m.StepsLeft
	p = 1
	T = m.G1
	if T == p {
		r = h
		s = p
		goto a
	}
	q = S
	goto o
p:
	m.G0 = h + 16
	m.StepsLeft = b
	return q
}
func Fn9122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, G, aq, ar, H, I, as, at, au, av, aw, ax int32
	var ay, o, az, aA, p, J, aB, q, f, aC, aD, h, aE, K, L, aF int32
	var aG, r, aH, i, aI, aJ, aK, aL, aM, s, aN, aO, aP, c, N, t int32
	var aQ, aR, aS, aT, aU, aV, aW, j, aX, aY, u, aZ, O, a0, a1, a2 int32
	var a3, P, e, v, k, a4, Q, a5, R, d, a6, S, a7, T, a8, a9 int32
	var w, ba, l, bb, bc, U, bd, x, be, V, W, bf, X, n, y, bg int32
	var Y, Z, aa, g, ab, bh, ac, ad, ae, z, bi, bj, bk, af, bl, A int32
	var B, C, D, bm, bn, bo, bp, bq, br, E, bs, bt, bu, F, ag, bv int32
	var ah, bw, ai, aj, bx, by, bz, bA, bB, bC, ak, bD, bE, bF int32
	al = m.G1
	if al == 2 {
		goto e
	}
	H = l0
	I = l1
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	o = 0
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	q = H
	f = I
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	h = q
l:
	aE = m.G1
	K = 0
	if base.B2i32(aE == K)|base.B2i32(o == K) != 0 {
		goto m
	}
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	r = h
p:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	ah = f
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 8
	ap = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = aq
	I = ar
	goto f
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aj
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	o = ay
	goto h
i:
	aA = m.G0
	p = aA - 16
	m.G0 = p
	J = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	aB = *(*int32)(unsafe.Add(a, uint32(J+72)))
	q = p
	f = aB
	goto j
k:
	if f != 0 {
		r = q
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	h = aD
	goto l
m:
	L = 0
	m.StepsLeft = b - 1
	Fn3993(m, h, 16888673, L)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		ai = h
		aj = L
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i = 0
	aI = m.G1
	if aI == 2 {
		goto t
	}
	c = f
	N = i
	t = i
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	j = i
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	u = N
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	e = u
	v = i
	k = t
A:
	a4 = m.G1
	if a4 == 0 {
		goto B
	}
	R = v
	d = k
C:
	a6 = m.G1
	if R != 0 {
		goto D
	}
	S = 1
E:
	if S != 0 {
		goto F
	}
	l = e
G:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
	x = l
I:
	be = m.G1
	if be == 0 {
		n = x
		y = d
		goto d
	}
	V = x
	W = d
J:
	bf = m.G1
	if bf == 0 {
		goto K
	}
	X = V
L:
	n = X
	y = W
d:
	bg = m.G1
	if bg == 0 {
		goto M
	}
	Z = c
N:
	aa = Z
	g = n
	ab = y
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	z = aa
Q:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
	af = z
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ag = 1
	bv = m.G1
	if bv == ag {
		ai = r
		aj = ag
		goto c
	}
	ah = F
	goto r
t:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = aN
	N = aO
	t = aP
	goto u
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = D
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	F = 0
	goto a
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	j = aW
	goto w
x:
	aY = *(*int32)(unsafe.Add(a, uint32(c+40)))
	u = base.B2i32(aY == 10)
	goto y
z:
	if u != 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(c)))
		a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
		a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
		m.StepsLeft = b - 1
		P = Fn8690(m, a2, a3)
		a = m.M
		b = m.StepsLeft
		e = P
		v = a1
		k = base.B2i32(P == 0)
		goto A
	}
	O = c + 36
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	aa = O
	g = a0
	ab = t
	goto O
B:
	if k != 0 {
		V = e
		W = k
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	a5 = Fn5667(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+40))) = a5
	R = base.B2i32(v&266 == 0)
	d = Q
	goto C
D:
	S = a6
	goto E
F:
	a7 = m.G1
	T = 0
	if base.B2i32(a7 == T)|base.B2i32(j == T) != 0 {
		goto U
	}
	w = e
V:
	ba = m.G1
	if ba == 0 {
		goto W
	}
	l = w
	goto G
U:
	m.StepsLeft = b - 1
	a8 = Fn5671(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		A = c
		B = e
		C = d
		D = 0
		goto b
	}
	w = a8
	goto V
W:
	n = w >> 1
	y = d
	goto d
H:
	m.StepsLeft = b - 1
	bc = Fn9045(m, l)
	a = m.M
	b = m.StepsLeft
	U = 1
	bd = m.G1
	if bd == U {
		A = c
		B = l
		C = d
		D = U
		goto b
	}
	x = bc
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 2
	X = 0
	goto L
M:
	Y = c + 36
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	Z = Y
	goto N
P:
	ac = 0
	ad = base.B2i32(g+1073741824 < ac)
	if ad != ac {
		z = ad
		goto Q
	}
	ae = 1
	F = g<<(uint(ae)%32) | ae
	goto a
R:
	m.StepsLeft = b - 1
	bj = Fn3269(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		A = z
		B = g
		C = ab
		D = 2
		goto b
	}
	af = bj
	goto S
T:
	F = af
	goto a
s:
	m.G0 = r + 16
	m.StepsLeft = b
	return ah
}
func Fn9138(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var c, a, k, e, n, l, o, f, p, g, q, h, r, s, t, i int32
	var j int32
	c = 3
	a = -256
	k = 0
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[68])))
	if e != 0 {
		goto f
	}
	n = l0
g:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = n
	l = k << 3
	if l0 != e {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[69])))
	if f != 0 {
		goto k
	}
	p = l0
l:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = p
	if f == 0 {
		goto b
	}
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	if g != 0 {
		goto m
	}
	q = l0
n:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = q
	if g == 0 {
		goto c
	}
	if l0 == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if h != 0 {
		goto o
	}
	r = l0
p:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = r
	if h == 0 {
		goto d
	}
	if l0 == h {
		goto d
	}
	s = 4
	t = a + 32
	if t != 0 {
		c = c + s
		a = t
		k = k + s
		goto e
	}
	m.StepsLeft = d
	return -1
a:
	*(*int32)(unsafe.Add(b, uint32(j+4))) = 0
	m.StepsLeft = d
	return i
b:
	i = c - 2
	j = l + 18733260
	goto a
c:
	i = c - 1
	j = l + 18733268
	goto a
d:
	i = c
	j = a + 18733532
	goto a
f:
	n = e
	goto g
h:
	o = e
	goto i
j:
	i = c - 3
	j = l + 18733252
	goto a
k:
	p = f
	goto l
m:
	q = g
	goto n
o:
	r = h
	goto p
}
func Fn9141(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, v, w, x, y, o, z, A, c, p, B, d, C, D, E int32
	var F, G, H, I, e, J, q, K, L, f, N, r, O, P, s, g int32
	var h, Q, i, R, S, j, k, l, T, U, V, W, X, Y, t, Z int32
	var aa, ab int32
	n = 0
	u = m.G1
	if u == 2 {
		goto c
	}
	c = l0
	p = n
d:
	B = m.G1
	if B != 0 {
		goto e
	}
	d = c + 24
f:
	C = m.G1
	if C == 2 {
		goto g
	}
	e = n
h:
	J = m.G1
	q = 0
	if base.B2i32(J == q)|base.B2i32(e == q) != 0 {
		goto i
	}
j:
	L = m.G1
	if L != 0 {
		goto k
	}
	f = c + 12
l:
	N = m.G1
	if base.B2i32(N == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
n:
	P = m.G1
	if P == 0 {
		goto o
	}
	g = c
	h = f
p:
	Q = m.G1
	if Q == 0 {
		goto q
	}
	i = g
r:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
a:
	m.StepsLeft = b
	return
b:
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = l
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 4
	Y = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 8
	m.StepsLeft = b
	return
c:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = z
	p = A
	goto d
e:
	d = p
	goto f
g:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn4520(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.G1
	if K == 1 {
		j = c
		k = d
		l = 0
		goto b
	}
	goto j
k:
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4520(m, f)
	a = m.M
	b = m.StepsLeft
	r = 1
	O = m.G1
	if O == r {
		j = c
		k = f
		l = r
		goto b
	}
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = s
	h = base.B2i32(s == 0)
	goto p
q:
	if h != 0 {
		goto a
	}
	i = g + 8
	goto r
s:
	m.StepsLeft = b - 1
	Fn4520(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		j = i
		k = h
		l = 2
		goto b
	}
	goto a
	goto a
}
func Fn9253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, q, r, s, t, u, e, v, w, x, y, g, b, d, j, z int32
	var A, B, C, D, E, F, k, G, l, h, H, n, I, J, K, o int32
	var p, L, N, O, P, Q, R, S, T, U, V, W, f, X, Y, Z int32
	i = 0
	q = m.G1
	if q == 2 {
		goto b
	}
	g = l0
	b = l1
	d = l2
	j = i
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	k = i
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	h = j
g:
	H = m.G1
	n = 0
	if base.B2i32(H == n)|base.B2i32(k == n) != 0 {
		goto h
	}
i:
	J = m.G1
	if J == 0 {
		goto j
	}
a:
	m.StepsLeft = c
	return
b:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 16
	u = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = v
	b = w
	d = x
	j = y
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
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = c
	return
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto a
	}
	h = l
	goto g
h:
	m.StepsLeft = c - 1
	Fn9252(m, g, b, h)
	a = m.M
	c = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto k
	}
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	o = K << 2
	if o != 0 {
		goto l
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + Q
	goto a
l:
	p = 8
	L = *(*int32)(unsafe.Add(a, uint32(b+p)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(d+p)))
	base.MemoryCopy(m, L+N<<2, O, o)
	goto m
}
func Fn9319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, z, A, B, f, C, D, E, c, d, k, F, G, H int32
	var I, J, K, L, g, N, O, e, l, P, n, o, Q, R, S, T int32
	var U, V, W, p, X, Y, Z, aa, ab, ac, ad, q, ae, af, h, ag int32
	var r, s, ah, ai, aj, ak, al, am, an, ao, t, ap, aq, ar, as, at int32
	var au, av, aw, ax, u, ay, v, az, aA, w, aB, aC, aD, aE, aF, aG int32
	var i, aH, aI, aJ int32
	_ = ah
	j = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	c = l0
	d = l1
	k = j
c:
	F = m.G1
	if F == 2 {
		goto d
	}
	g = j
e:
	N = m.G1
	O = m.G1
	if O != 0 {
		goto f
	}
	e = base.B2i32(uint32(d) < 536870912)
g:
	if e != 0 {
		goto h
	}
	l = 1
i:
	if l != 0 {
		goto j
	}
k:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 1) != 0 {
		goto l
	}
	v = e
m:
	az = m.G1
	if az == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 12
	B = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = C
	d = D
	k = E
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
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 12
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
	g = L
	goto e
f:
	e = k
	goto g
h:
	l = N
	goto i
j:
	P = m.G1
	n = 0
	if base.B2i32(P == n)|base.B2i32(g == n) != 0 {
		goto p
	}
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	goto k
p:
	o = 0
	Q = m.G1
	if Q == 2 {
		goto s
	}
	p = o
t:
	X = m.G1
	if X == 2 {
		goto u
	}
	q = o
v:
	ae = m.G1
	if ae == 0 {
		goto w
	}
	h = p
x:
	ag = m.G1
	r = 0
	if base.B2i32(ag == r)|base.B2i32(q == r) != 0 {
		goto y
	}
z:
	aj = m.G1
	if aj == 0 {
		goto A
	}
B:
	au = m.G1
	if au == 1 {
		w = 0
		goto a
	}
	goto q
s:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	p = W
	goto t
C:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	t = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + t
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = h
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + t
	goto B
u:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	q = ad
	goto v
w:
	af = *(*int32)(unsafe.Add(a, _consts[72]))
	h = af
	goto x
y:
	s = 1
	m.StepsLeft = b - 1
	ah = Fn9814(m, 17003065, 33, s, h)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == s {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	ax = Fn4475(m, d, 8)
	a = m.M
	b = m.StepsLeft
	u = 1
	ay = m.G1
	if ay == u {
		w = u
		goto a
	}
	v = ax
	goto m
n:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c+4))) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto o
}
func Fn9359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, E, F, j, G, H, I, f, k, c, J, g, K, L int32
	var N, O, P, Q, R, h, S, s, t, T, U, V, W, X, u, Y int32
	var Z, i, d, aa, ab, ac, ad, ae, af, ag, v, ah, ai, w, aj, ak int32
	var x, al, am, an, ao, ap, aq, ar, as, at, au, y, av, aw, ax, z int32
	var ay, e, az, A, aA, aB, aC, aD, l, n, aE, aF, o, p, q, aG int32
	var aH, aI, aJ, aK, aL, r, aM, aN, aO int32
	B = m.G1
	if B == 2 {
		goto d
	}
	f = l0
	k = l1
	c = l2
e:
	J = m.G1
	if J != 0 {
		goto f
	}
	g = k + 364
g:
	K = m.G1
	if K == 2 {
		goto h
	}
	h = 0
i:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(h == s) != 0 {
		goto j
	}
	e = g
k:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	l = e
	n = c
o:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
b:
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
	f = G
	k = H
	c = I
	goto e
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 12
	m.StepsLeft = b
	return
f:
	g = k
	goto g
h:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 4
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = R
	goto i
j:
	t = 0
	T = m.G1
	if T == 2 {
		goto q
	}
	i = g
	d = c
r:
	aa = m.G1
	if aa == 2 {
		goto s
	}
	v = t
t:
	ah = m.G1
	ai = m.G1
	if ai != 0 {
		goto u
	}
	w = base.B2i32(d == 0)
v:
	if ah|w == 0 {
		goto w
	}
x:
	ak = m.G1
	x = 0
	if base.B2i32(ak == x)|base.B2i32(v == x) != 0 {
		goto y
	}
z:
	am = m.G1
	if am == 0 {
		goto A
	}
B:
	an = m.G1
	if an == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = m.G1
	if ay == 1 {
		o = g
		p = c
		q = 0
		goto a
	}
	e = z
	goto k
q:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = Y
	d = Z
	goto r
D:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 8
	z = 0
	goto c
s:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	v = ag
	goto t
u:
	w = t
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(d) <= uint32(aj) {
		goto B
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn9753(m, 16864301, 16908837, 310, 16793404)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		goto D
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ao = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = ao + d<<3 - 8
	goto c
l:
	m.StepsLeft = b - 1
	Fn9198(m, f, 58)
	a = m.M
	b = m.StepsLeft
	A = 1
	aA = m.G1
	if aA == A {
		o = e
		p = c
		q = A
		goto a
	}
	goto m
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = aD
	n = aC
	goto o
p:
	m.StepsLeft = b - 1
	Fn9192(m, f, n, l)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		o = l
		p = n
		q = 2
		goto a
	}
	goto b
	goto b
}
func Fn9377(m *base.Module, l0 int32) int32 {
	var b, a int32
	b = 1
	switch l0 - 27 {
	case 0, 5, 24, 49, 53, 58, 61, 90, 97, 103, 105, 109, 116, 117, 120, 122, 129, 130, 132, 133, 135, 167, 187, 238, 242:
		a = b
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 50, 51, 52, 54, 55, 56, 57, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 91, 92, 93, 94, 95, 96, 98, 99, 100, 101, 102, 104, 106, 107, 108, 110, 111, 112, 113, 114, 115, 118, 119, 121, 123, 124, 125, 126, 127, 128, 131, 134, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 239, 240, 241:
		goto b
	default:
	}
	if l0 == 295 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, O, P, Q, R, S, p, T, U, V, i, x, y, W, X, Y int32
	var Z, aa, ab, ac, z, ad, ae, e, A, af, B, ag, j, q, k, ah int32
	var C, h, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, l, r int32
	var s, t, D, u, at, au, av, aw, ax, ay, az, E, aA, F, b, G int32
	var aB, aC, v, H, I, n, aD, J, aE, aF, K, c, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, g, aO, aP, aQ, L, aR, N, aS, aT, aU, aV, aW int32
	var aX, aY, w, aZ, a0, a1 int32
	var a2, a3 int64
	o = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	i = l0
	x = o
	y = o
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	z = o
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	j = i
	q = x
	k = y
h:
	ah = m.G1
	C = 0
	if base.B2i32(ah == C)|base.B2i32(z == C) != 0 {
		goto i
	}
	N = j
j:
	aS = m.G1
	if aS == 0 {
		goto k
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
	i = T
	x = V
	y = U
	goto d
l:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 12
	m.StepsLeft = d
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	z = ac
	goto f
g:
	ae = m.G0
	e = ae - 16
	m.G0 = e
	A = i + 28
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
	j = ag
	q = B
	k = e
	goto h
i:
	h = 0
	ai = m.G1
	if ai == 2 {
		goto m
	}
	l = j
	r = q
	s = k
	t = h
	D = h
	u = h
n:
	at = m.G1
	if at == 2 {
		goto o
	}
	E = h
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	b = D
	G = h
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
t:
	aD = m.G1
	J = 0
	if base.B2i32(aD == J)|base.B2i32(E == J) != 0 {
		goto u
	}
	K = b
v:
	c = K
w:
	aG = m.G1
	if aG == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aR = m.G1
	if aR == 1 {
		goto l
	}
	N = L
	goto j
m:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = an
	r = as
	s = ap
	t = aq
	D = ar
	u = ao
	goto n
y:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 24
	L = 0
	goto a
o:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = az
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	b = F
	G = base.B2i32(F == 0)
	goto r
s:
	if G != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, uint32(b+8)))
	H = aC - v
	I = b + v
	n = (-12 - I) & 3
	if uint32(H) < uint32(n) {
		goto b
	}
	if !(uint32(H-n) < 20) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = n + v + 20
		c = n + (I + 12)
		goto w
	}
b:
	goto t
u:
	m.StepsLeft = d - 1
	aE = Fn9182(m, l, 20, 4)
	a = m.M
	d = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		goto y
	}
	K = aE
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(u)
	aH = 51
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aH)
	a3 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	L = c
	goto a
k:
	m.G0 = k + 16
	m.StepsLeft = d
	return N
}
func Fn9464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, z, A, B, C, e, D, E, F, G, c, f, i, j, H int32
	var I, J, K, L, N, O, k, P, q, r, Q, R, d, S, T, U int32
	var l, n, o, p, V, s, W, t, u, v, w, x, X, Y, Z, aa int32
	var ab, ac, g, ad, ae, af int32
	h = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	f = l1
	i = h
	j = h
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	k = h
f:
	P = m.G1
	q = 0
	if base.B2i32(P == q)|base.B2i32(k == q) != 0 {
		goto g
	}
	d = f
h:
	S = m.G1
	if S == 0 {
		goto i
	}
	l = c
	n = d
	o = i
	p = j
j:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(k == 1) != 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = D
	f = G
	i = E
	j = F
	goto d
b:
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = x
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 4
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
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
	k = O
	goto f
g:
	r = 1
	m.StepsLeft = b - 1
	Q = Fn9462(m, c, f, r)
	a = m.M
	b = m.StepsLeft
	R = m.G1
	if R == r {
		t = c
		u = f
		v = i
		w = j
		x = 0
		goto b
	}
	d = Q
	goto h
i:
	if d == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = c + 276
	n = U
	o = c + 4
	p = T
	goto j
k:
	m.StepsLeft = b - 1
	Fn9227(m, o, l, p, n, 295)
	a = m.M
	b = m.StepsLeft
	s = 1
	W = m.G1
	if W == s {
		t = l
		u = n
		v = o
		w = p
		x = s
		goto b
	}
	goto a
	goto a
}
func Fn9637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, y, z, A, B, j, C, D, k, l, E, F, G, H, I int32
	var J, K, n, L, N, d, o, p, O, q, P, r, c, e, Q, s int32
	var g, R, t, u, h, i, S, v, T, U, V, W, X, Y, Z, aa int32
	var w, ab, ac, ad int32
	f = 0
	x = m.G1
	if x == 2 {
		goto d
	}
	k = f
	l = f
e:
	E = m.G1
	if E == 2 {
		goto f
	}
	n = f
g:
	L = m.G1
	if L == 0 {
		goto h
	}
	h = k
	i = l
i:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(n == v) != 0 {
		goto j
	}
k:
	U = m.G1
	if U == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = D
	l = C
	goto e
m:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	m.StepsLeft = b
	return 0
f:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	n = K
	goto g
h:
	N = m.G0
	d = N - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&31 != 5 {
		goto b
	}
	p = l0 + 16
	if o&8192 != 0 {
		goto n
	}
	q = p
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
b:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == 0 {
		goto c
	}
	if l0&3 != 0 {
		goto c
	}
	c = l0 + 4
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto p
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if Q&8220 != 0 {
		goto q
	}
	t = e
r:
	u = t
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	h = P
	i = d
	goto i
n:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = O
	goto o
c:
	switch l0 {
	case 0:
		c = 18725124
		goto a
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	if l0&1 != 0 {
		goto v
	}
	r = 18726620
w:
	c = r
	goto a
u:
	c = 18725120
	goto a
t:
	c = 18725116
	goto a
v:
	r = 18725052
	goto w
p:
	u = 0
	goto s
q:
	s = e
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(s+20)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if R&8220 != 0 {
		s = g
		goto x
	}
	t = g
	goto r
j:
	m.StepsLeft = b - 1
	Fn3993(m, h, 16966291, i)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto m
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, d, u, v, w, x, y, f, c, h, g, i int32
	var z, A, B, C, D, E, F, j, G, H, k, I, J, l, K, n int32
	var L, N, o, O, P, Q, R, S, T, U, e, V, W, X int32
	p = m.G1
	if p == 2 {
		goto a
	}
	f = l0
	c = l1
	h = l2
	g = l3
	i = l4
b:
	z = m.G1
	if z == 2 {
		goto c
	}
	j = 0
d:
	G = m.G1
	if G == 0 {
		goto e
	}
f:
	K = m.G1
	n = 0
	if base.B2i32(K == n)|base.B2i32(j == n) != 0 {
		goto g
	}
	o = f
h:
	O = m.G1
	if O == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = u
	c = v
	h = w
	g = x
	i = y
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
	e = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 20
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
	j = F
	goto d
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if !(0 <= k) {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[73]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J + l
	m.StepsLeft = b
	return l
g:
	m.StepsLeft = b - 1
	L = Fn9643(m, i, f, c, h, g)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto j
	}
	o = L
	goto h
i:
	m.StepsLeft = b
	return o
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, ae, af, ag, v, ah, ai, aj, c, d, j, ak, al, am, an int32
	var ao, ap, aq, w, ar, as, H, at, au, I, k, av, aw, ax, ay, az int32
	var e, aA, aB, aC, aD, aE, f, x, J, K, l, aF, aG, aH, aI, aJ int32
	var aK, aL, n, aM, aN, L, g, o, aO, h, aP, N, O, aQ, aR, y int32
	var aS, p, P, aT, aU, q, r, aV, aW, Q, aX, R, s, S, T, aY int32
	var U, z, A, aZ, a0, t, a1, a2, a3, V, W, a4, B, C, D, E int32
	var a5, a6, a7, a8, a9, ba, i, bb, bc, bd, X, be, F, bf, u, bg int32
	var bh, Y, bi, Z, bj, aa, ab, bk, bl, bm, bn, bo, bp, G, bq, br int32
	var bs int32
	ac = m.G1
	if ac == 2 {
		goto d
	}
	c = l0
	d = l1
	j = l2
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	w = 0
g:
	ar = m.G1
	as = m.G1
	if as != 0 {
		goto h
	}
	H = base.B2i32(c == -2)
i:
	if ar|H == 0 {
		goto j
	}
k:
	au = m.G1
	I = 0
	if base.B2i32(au == I)|base.B2i32(w == I) != 0 {
		goto l
	}
	F = c
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	u = F
o:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(w == 1) != 0 {
		goto p
	}
	Z = u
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
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 12
	ag = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = ah
	d = ai
	j = aj
	goto e
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ab
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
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
	w = aq
	goto g
h:
	H = 0
	goto i
j:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at != 47 {
		u = c
		goto o
	}
	goto k
l:
	k = 0
	av = m.G1
	if av == 2 {
		goto s
	}
	f = d
	x = j
	J = k
	K = k
	l = k
t:
	aF = m.G1
	if aF == 2 {
		goto u
	}
	n = k
v:
	aM = m.G1
	if aM == 0 {
		goto w
	}
	g = J
	o = K
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	h = o
z:
	aP = m.G1
	N = 0
	if base.B2i32(aP == N)|base.B2i32(n == N) != 0 {
		goto A
	}
	y = f
B:
	aS = m.G1
	if aS == 0 {
		s = y
		S = h
		T = l
		goto C
	}
	p = y
	P = h
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	q = P
	r = l
F:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(n == 1) != 0 {
		goto G
	}
	R = p
H:
	s = R
	S = q
	T = r
C:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	z = S
	A = T
J:
	aZ = m.G1
	if aZ == 0 {
		goto K
	}
	t = z
L:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
	V = t
N:
	W = V
O:
	a4 = m.G1
	if a4 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = m.G1
	if be == 1 {
		aa = c
		ab = 0
		goto b
	}
	F = X
	goto m
s:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aA
	x = aE
	J = aB
	K = aC
	l = aD
	goto t
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = E
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	X = 0
	goto c
u:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = aL
	goto v
w:
	aN = m.G0
	L = aN - 16
	m.G0 = L
	g = L
	o = 0
	goto x
y:
	if o != 0 {
		p = f
		P = o
		goto D
	}
	h = g + 12
	goto z
A:
	O = 1
	m.StepsLeft = b - 1
	aQ = Fn9729(m, f, h, 18890516, 18890520, O)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == O {
		B = f
		C = h
		D = l
		E = 0
		goto a
	}
	y = aQ
	goto B
E:
	aU = *(*int32)(unsafe.Add(a, _consts[74]))
	q = g + 12
	r = aU
	goto F
G:
	m.StepsLeft = b - 1
	aW = Fn9748(m, p, q, 18890516, r)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aX = m.G1
	if aX == Q {
		B = p
		C = q
		D = r
		E = Q
		goto a
	}
	R = aW
	goto H
I:
	U = -1
	z = U
	A = base.B2i32(s != U)
	goto J
K:
	if A != 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[75]))
		t = a0
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 44
	W = z
	goto O
M:
	m.StepsLeft = b - 1
	a2 = Fn9719(m, s, t, x)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		B = s
		C = t
		D = A
		E = 2
		goto a
	}
	V = a2
	goto N
P:
	m.G0 = g + 16
	X = W
	goto c
n:
	m.StepsLeft = b
	return F
p:
	m.StepsLeft = b - 1
	bh = Fn9719(m, u, d, j)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bi = m.G1
	if bi == Y {
		aa = u
		ab = Y
		goto b
	}
	Z = bh
	goto q
r:
	m.StepsLeft = b
	return Z
}
func Fn9733(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, t, u, v, w, f, x, y, z, d, l, n, A, B, C int32
	var D, E, F, G, o, H, I, g, h, c, J, p, K, L, i, N int32
	var q, O, P, j, r, Q, R, S, T, U, V, k, W, X, Y int32
	e = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	d = l0
	l = e
	n = e
c:
	A = m.G1
	if A == 2 {
		goto d
	}
	o = e
e:
	H = m.G1
	if H == 0 {
		goto f
	}
	h = l
	c = n
g:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(o == p) != 0 {
		goto h
	}
	i = d
i:
	N = m.G1
	if N == 0 {
		goto j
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
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = x
	l = z
	n = y
	goto c
k:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 12
	m.StepsLeft = b
	return 0
d:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	o = G
	goto e
f:
	I = m.G0
	g = I - 32
	m.G0 = g
	h = g + 8
	c = g
	goto g
h:
	m.StepsLeft = b - 1
	K = Fn9711(m, d, h)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto k
	}
	i = K
	goto i
j:
	if i != 0 {
		j = i
		goto a
	}
	q = 59
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 2 {
		j = q
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&36 != 0 {
		j = q
		goto a
	}
	r = 1
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return r
a:
	*(*int32)(unsafe.Add(a, _consts[37])) = j
	r = 0
	goto l
}
func Fn9750(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, ag, ah, ai, aj, ak, al, c, am, an, ao, ap, aq, ar, as int32
	var at, D, au, av, aw, ax, ay, az, aA, E, aB, aC, aD, F, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, G, h, H, i, I, J, j, K, e, t int32
	var L, u, N, O, P, v, w, Q, x, R, n, S, d, o, p, aM int32
	var y, T, q, z, U, V, A, f, B, k, W, C, X, Y, r, s int32
	var Z, aa, aN, ab, ac, aO, ad, l, aP, aQ, aR, aS, aT, ae, aU, aV int32
	var aW, aX, aY int32
	g = 0
	af = m.G1
	if af == 2 {
		goto i
	}
	c = l0
j:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto k
	}
	D = g
l:
	if base.B2i32(am == 0)|base.B2i32(D == 0) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = al
	goto j
p:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + ae
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = c
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + ae
	m.StepsLeft = b
	return 0
k:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = at
	goto l
m:
	au = m.G1
	if au == 2 {
		goto q
	}
	E = 0
r:
	aB = m.G1
	if aB == 0 {
		goto s
	}
t:
	aD = m.G1
	F = 0
	if base.B2i32(aD == F)|base.B2i32(E == F) != 0 {
		goto u
	}
d:
	aK = m.G1
	if aK == 1 {
		goto p
	}
	goto n
v:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	goto d
q:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	if aC != -1 {
		goto d
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn9731(m)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		goto v
	}
	goto d
o:
	if c&3 == 0 {
		e = c
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G == 0 {
		goto w
	}
	if G != 61 {
		goto x
	}
	o = c
f:
	if c == o {
		goto y
	}
	p = o - c
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	if aM != 0 {
		l = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if y == 0 {
		l = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if T == 0 {
		l = g
		goto c
	}
	q = T
	z = y + 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if U == 0 {
		goto B
	}
	V = 1
	A = c + V
	f = q
	B = p - V
	k = U
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != W {
		r = f
		s = k
		goto e
	}
	if W == 0 {
		r = f
		s = k
		goto e
	}
	if B == 0 {
		r = f
		s = k
		goto e
	}
	C = 1
	X = f + C
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Y != 0 {
		A = A + C
		f = X
		B = B - C
		k = Y
		goto C
	}
	r = X
	s = 0
e:
	Z = r
	aa = s
D:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = aa - aN
E:
	if ab == 0 {
		goto F
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad != 0 {
		q = ad
		z = z + 4
		goto z
	}
	l = g
c:
	m.StepsLeft = b
	return l
a:
	o = d
	goto f
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	L = -2139062144
	if (16843008-t|t)&L != L {
		x = e
		goto h
	}
	u = e
	N = t
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N ^ 1027423549
	P = -2139062144
	if (16843008-O|O)&P != P {
		x = u
		goto h
	}
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = -2139062144
	if (16843008-w|w)&Q == Q {
		u = v
		N = w
		goto G
	}
	x = v
h:
	R = x - 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S == 0 {
		d = n
		goto a
	}
	if S != 61 {
		R = n
		goto H
	}
	d = n
	goto a
x:
	h = c + 1
	if h&3 == 0 {
		goto I
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		d = h
		goto a
	}
	if H == 61 {
		d = h
		goto a
	}
	i = c + 2
	if i&3 == 0 {
		goto J
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		d = i
		goto a
	}
	if I == 61 {
		d = i
		goto a
	}
	J = 3
	j = c + J
	if j&J == 0 {
		goto K
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		d = j
		goto a
	}
	if K == 61 {
		d = j
		goto a
	}
	e = c + 4
	goto b
w:
	o = c
	goto f
I:
	e = h
	goto b
J:
	e = i
	goto b
K:
	e = j
	goto b
y:
	m.StepsLeft = b
	return 0
L:
	l = ac + 1
	goto c
A:
	ab = 0
	goto E
B:
	Z = q
	aa = 0
	goto D
F:
	ac = q + p
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aO == 61 {
		goto L
	}
	goto g
	goto g
}
