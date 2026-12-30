package p147

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p137"
	"math"
	"unsafe"
)

func Fn90(m *base.Module, l0 int32) int32 {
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
	if n == 17198480 {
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
	Fn4020(m, c, 16828288)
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
func Fn152(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16868816)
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
func Fn156(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+39)))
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
	Fn4020(m, c, 16868816)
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
func Fn158(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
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
	Fn4020(m, c, 16868816)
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
func Fn160(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = *(*int32)(unsafe.Add(a, uint32(w)+24))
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
	Fn4020(m, c, 16868816)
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
func Fn161(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+37)))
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
	Fn4020(m, c, 16868816)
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
func Fn163(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+38)))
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
	Fn4020(m, c, 16868816)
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
func Fn171(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w)+44))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16868816)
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
func Fn173(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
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
	Fn4020(m, c, 16868816)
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
func Fn175(m *base.Module, l0 int32) int32 {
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
	if n == 17198544 {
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
	Fn4019(m, h, 17198544)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+36)))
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
	Fn4020(m, c, 16868816)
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
func Fn202(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, am, an, ao, ap, aq, v, ar, as, at, w, c, P, au, av, aw int32
	var ax, ay, az, aA, d, aB, aC, k, aD, Q, aE, aF, R, aG, aH, f int32
	var aI, S, aJ, aK, aL, aM, aN, x, aO, aP, aQ, y, z, T, aR, aS int32
	var aT, aU, aV, aW, aX, A, aY, aZ, g, a0, l, n, a1, U, a2, a3 int32
	var V, a4, o, a5, B, a6, a7, W, a8, X, Y, a9, ba, bb, bc, bd int32
	var be, C, bf, bg, bh, Z, aa, bi, e, bj, ab, bk, bl, bm, bn, bo int32
	var D, bp, bq, br, p, q, ac, bs, bt, bu, bv, bw, bx, by, ad, bz int32
	var bA, r, bB, bC, s, bD, ae, bE, bF, E, bG, af, bH, bI, bJ, bK int32
	var bL, bM, bN, F, bO, bP, bQ, ag, bR, t, bS, bT, bU, bV, bW, bX int32
	var G, bY, bZ, b0, u, H, I, b1, b2, b3, b4, b5, b6, b7, J, b8 int32
	var ah, b9, ca, cb, ai, cc, cd, aj, ce, cf, cg, ch, ci, cj, K, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, L, cw, cx, cy, cz int32
	var cA, cB, cC, cD, ak, cE, cF, cG, cH, cI, cJ, cK, al, cL, cM, cN int32
	var cO, cP, cQ, cR, h, i, j, cS, cT, cU, cV, cW, cX, N, cY, cZ int32
	var c0 int32
	_ = cb
	O = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	w = l0
	c = l1
	P = O
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	d = O
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	k = P
l:
	aD = m.G1
	Q = 0
	if base.B2i32(aD == Q)|base.B2i32(d == Q) != 0 {
		goto m
	}
	R = k
n:
	aG = m.G1
	if aG == 0 {
		goto o
	}
	f = R
p:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	e = c
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	t = f
t:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 3) != 0 {
		goto u
	}
v:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 4) != 0 {
		goto w
	}
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	m.StepsLeft = b
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 12
	aq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	as = *(*int32)(unsafe.Add(a, uint32(v)+8))
	at = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ar
	c = at
	P = as
	goto h
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = j
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	m.StepsLeft = b
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	d = aA
	goto j
k:
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aC
	goto l
m:
	m.StepsLeft = b - 1
	aE = Fn3597(m, c, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = c
		i = k
		j = 0
		goto a
	}
	R = aE
	goto n
o:
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aH
	goto p
q:
	S = 0
	aJ = m.G1
	if aJ == 2 {
		goto z
	}
	y = f
	z = c
	T = S
A:
	aR = m.G1
	if aR == 2 {
		goto B
	}
	A = S
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	l = z
	n = T
E:
	a1 = m.G1
	U = 0
	if base.B2i32(a1 == U)|base.B2i32(A == U) != 0 {
		goto F
	}
	V = l
G:
	a4 = m.G1
	if a4 != 0 {
		goto H
	}
	o = n + 8
I:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(A == 1) != 0 {
		goto J
	}
	W = o
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = 1
	bi = m.G1
	if bi == aa {
		h = c
		i = f
		j = aa
		goto a
	}
	e = Z
	goto r
z:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = aO
	z = aQ
	T = aP
	goto A
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
	Z = 0
	goto b
B:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	A = aX
	goto C
D:
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	l = g + 8
	n = g
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn7606(m, l)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		X = l
		Y = 0
		goto c
	}
	V = a2
	goto G
H:
	o = V
	goto I
J:
	B = 1
	m.StepsLeft = b - 1
	a6 = Fn6087(m, B, o, y)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == B {
		X = o
		Y = B
		goto c
	}
	W = a6
	goto K
L:
	m.G0 = n + 16
	Z = W
	goto b
s:
	ab = 0
	bk = m.G1
	if bk == 2 {
		goto M
	}
	p = 18695004
	q = 16797560
	ac = ab
N:
	bs = m.G1
	if bs == 2 {
		goto O
	}
	ad = ab
P:
	bz = m.G1
	if bz == 0 {
		goto Q
	}
	r = ac
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	s = r
T:
	bD = m.G1
	ae = 0
	if base.B2i32(bD == ae)|base.B2i32(ad == ae) != 0 {
		goto U
	}
	E = s
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
X:
	af = E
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
		h = e
		i = f
		j = 2
		goto a
	}
	t = ag
	goto t
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	br = *(*int32)(unsafe.Add(a, uint32(D)+8))
	p = bp
	q = bq
	ac = br
	goto N
aa:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	ag = 0
	goto d
O:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ad = by
	goto P
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	r = bA
	goto R
S:
	if r != 0 {
		af = r
		goto Y
	}
	m.StepsLeft = b - 1
	bC = Fn9840(m, q)
	a = m.M
	b = m.StepsLeft
	s = bC
	goto T
U:
	m.StepsLeft = b - 1
	bE = Fn7939(m, q, s)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto aa
	}
	E = bE
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	goto X
Z:
	ag = af
	goto d
u:
	bT = m.G1
	if bT == 2 {
		goto ab
	}
	u = e
	H = t
	I = w
ac:
	b1 = m.G1
	if b1 == 2 {
		goto ad
	}
	J = 0
ae:
	b8 = m.G1
	ah = 0
	if base.B2i32(b8 == ah)|base.B2i32(J == ah) != 0 {
		goto af
	}
ag:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(J == 1) != 0 {
		goto ah
	}
ai:
	cd = m.G1
	if cd == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		h = e
		i = t
		j = 3
		goto a
	}
	goto v
ab:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	u = bY
	H = bZ
	I = b0
	goto ac
f:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aj
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = I
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto e
ad:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	J = b7
	goto ae
af:
	m.StepsLeft = b - 1
	Fn8498(m, u)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aj = 0
		goto f
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	cb = Fn8501(m, u, H, I)
	a = m.M
	b = m.StepsLeft
	ai = 1
	cc = m.G1
	if cc == ai {
		aj = ai
		goto f
	}
	goto ai
w:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	L = e
ak:
	cw = m.G1
	cx = m.G1
	if cx == 2 {
		goto al
	}
	ak = 0
am:
	if base.B2i32(cw == 0)|base.B2i32(ak == 0) != 0 {
		goto an
	}
ao:
	cF = m.G1
	if cF == 0 {
		goto ap
	}
aq:
	cQ = m.G1
	if cQ == 1 {
		h = e
		i = t
		j = 4
		goto a
	}
	goto x
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	L = cv
	goto ak
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + al
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = L
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + al
	goto aq
al:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	ak = cD
	goto am
an:
	m.StepsLeft = b - 1
	Fn4134(m, L, 6, 10)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ar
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
func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, e, s, i, n, j, t, u, c, v, w, x, y, z, A int32
	var B, C, d, g, k, l, o, D, E, F, p, q, r, G int32
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != s {
		d = h
		g = e
		k = f
		goto a
	}
	if h != f {
		d = h
		g = e
		k = f
		goto a
	}
	i = 1
	n = (f - e) << (uint(i) % 32)
	if uint32(n) <= uint32(i) {
		goto b
	}
	j = n
c:
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn9848(m, j)
	a = m.M
	b = m.StepsLeft
	c = u
e:
	if c == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + (v - w)
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + (x - y)
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + (z-A)<<1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = B
	g = c
	k = C
a:
	if d == k {
		goto g
	}
h:
	m.StepsLeft = b
	return 1
b:
	j = i
	goto c
d:
	m.StepsLeft = b - 1
	t = Fn9851(m, e, j)
	a = m.M
	b = m.StepsLeft
	c = t
	goto e
f:
	m.StepsLeft = b
	return 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == l {
		goto i
	}
	o = d - l
	if o != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = E
	q = D
	r = F
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r - p + q
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto h
i:
	p = d
	q = g
	r = d
	goto l
j:
	base.MemoryCopy(m, g, l, o)
	goto k
}
func Fn215(m *base.Module, l0 int32) {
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
	Fn9849(m, i)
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
	Fn9849(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16868552
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(d))) = 16846733
	j = d
	goto A
B:
	m.StepsLeft = c - 1
	ak = Fn9809(m, 18694048, 17011899, j)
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
	Fn9849(m, y)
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
func Fn427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, aX, aY, aZ, a0, a1, X, a2, a3, a4, w, Y, Z, a5, a6, a7 int32
	var a8, a9, ba, bb, q, bc, as, aa, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, bl, d, c, at, au, bm, bn, bo, bp, bq, br, bs, ab, bt, av int32
	var h, e, bu, bv, ac, ad, i, bw, aw, ax, ae, ay, bx, af, by, ag int32
	var ah, bz, bA, y, z, ai, A, bB, az, bC, bD, aA, j, k, f, l int32
	var bE, aB, aC, aD, aE, bF, bG, aj, bH, aF, bI, bJ, aG, aH, aI, aJ int32
	var aK, bK, bL, bM, bN, bO, bP, B, bQ, bR, bS, aL, bT, r, bU, bV int32
	var s, bW, aM, bX, bY, aN, bZ, ak, b0, al, b1, b2, C, b3, t, b4 int32
	var b5, b6, b7, b8, n, b9, ca, cb, cc, cd, ce, am, o, D, aO, E int32
	var F, cf, cg, ch, ci, cj, ck, cl, u, cm, cn, G, H, g, co, aP int32
	var cp, cq, aQ, cr, cs, I, ct, aR, cu, cv, an, aS, cw, cx, aT, aU int32
	var cy, J, K, L, cz, cA, cB, v, cC, ao, cD, cE, N, cF, cG, cH int32
	var O, cI, aV, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO, p, cP int32
	var cQ, cR, aW, cS, ap, cT, cU, cV, cW, U, V, W, cX, cY, cZ, c0 int32
	var c1, c2, aq, c3, c4, c5 int32
	_ = cU
	ar = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = l0
	Y = l1
	Z = ar
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	q = ar
k:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(q == as) != 0 {
		goto l
	}
	r = Z
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	s = w
o:
	bW = m.G1
	if s != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	al = s
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	C = al
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	ap = r
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = a2
	Y = a4
	Z = a3
	goto i
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = V
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	q = bb
	goto k
l:
	aa = 0
	bd = m.G1
	if bd == 2 {
		goto A
	}
	d = 1
	c = w
	at = aa
	au = aa
B:
	bm = m.G1
	if bm == 2 {
		goto C
	}
	ab = aa
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	h = at
	e = au
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	y = d
	z = c
	ai = h
	A = e
H:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(ab == az) != 0 {
		goto I
	}
	aA = ai
J:
	j = y
	k = z
	f = aA
	l = A
a:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	aB = j
	aC = k
	aD = f
	aE = l
L:
	bF = m.G1
	if bF == 0 {
		goto M
	}
	aj = aB
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		U = w
		V = Z
		W = 0
		goto b
	}
	r = aL
	goto m
A:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = bi
	c = bl
	at = bj
	au = bk
	goto B
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aK
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aL = 0
	goto d
C:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ab = bs
	goto D
E:
	av = 2
	h = av
	e = base.B2i32(c == av)
	goto F
G:
	if e != 0 {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv == 0 {
		aB = d
		aC = c
		aD = h
		aE = e
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ac <= d {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	if d < 0 {
		goto R
	}
	i = d
S:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw&32 == 0 {
		goto T
	}
	ay = 2
	bx = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(bx+i<<(uint(ay)%32))))
	if af == -1 {
		j = i
		k = c
		f = ay
		l = af
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ag = af
	ah = by
U:
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(ah+i<<2)))
	y = bA - ag
	z = bz
	ai = ah
	A = ag
	goto H
R:
	ad = d + ac
	if ad <= 0 {
		j = ad
		k = c
		f = h
		l = e
		goto a
	}
	i = ad
	goto S
T:
	aw = 2
	ax = c + 36
	ae = *(*int32)(unsafe.Add(a, uint32(ax+i<<(uint(aw)%32))))
	if ae == -1 {
		j = i
		k = c
		f = aw
		l = ae
		goto a
	}
	ag = ae
	ah = ax + ac<<2
	goto U
I:
	m.StepsLeft = b - 1
	bC = Fn7621(m, z, A, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aG = y
		aH = z
		aI = ai
		aJ = A
		aK = 0
		goto e
	}
	aA = bC
	goto J
K:
	aL = f
	goto d
M:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = bG
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bI = m.G1
	if bI == aF {
		aG = aj
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	s = bV
	goto o
p:
	aM = bW
	goto q
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
	ak = s
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
Y:
	al = ak
	goto s
V:
	m.StepsLeft = b - 1
	bY = Fn7939(m, 16781419, 5)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		U = s
		V = r
		W = aN
		goto b
	}
	ak = bY
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[3])) = ak
	goto Y
t:
	m.StepsLeft = b - 1
	b2 = Fn7945(m, al)
	a = m.M
	b = m.StepsLeft
	C = b2
	goto u
v:
	t = 0
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	am = r
	o = 10
	D = t
	aO = t
	E = t
	F = t
aa:
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	u = t
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	H = am
	g = aO
ae:
	co = m.G1
	aP = 0
	if base.B2i32(co == aP)|base.B2i32(u == aP) != 0 {
		goto af
	}
	aQ = H
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	I = aQ
ai:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	J = I
	K = E
	L = F
am:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 2) != 0 {
		goto an
	}
	v = J
ao:
	cC = m.G1
	if cC != 0 {
		goto ap
	}
	ao = base.B2i32(D == 0)
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	N = v
as:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	O = N
f:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		U = C
		V = r
		W = 2
		goto b
	}
	ap = aW
	goto w
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = b9
	o = ce
	D = ca
	aO = cb
	E = cc
	F = cd
	goto aa
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = T
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	aW = 0
	goto g
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	u = cl
	goto ac
ad:
	cn = m.G0
	G = cn - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	H = G + 12
	g = G
	goto ae
af:
	m.StepsLeft = b - 1
	cp = Fn7606(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		P = H
		Q = o
		R = E
		S = F
		T = 0
		goto c
	}
	aQ = cp
	goto ag
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = cs
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7610(m, I)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cu = m.G1
	if cu == aR {
		P = I
		Q = o
		R = E
		S = F
		T = aR
		goto c
	}
	goto ak
al:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = an + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if cw&32 != 0 {
		goto ax
	}
	aT = aS
ay:
	if D != 0 {
		goto az
	}
	aU = g + 8
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(an+12)))
	J = cy
	K = aT
	L = aU
	goto am
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cx
	goto ay
az:
	aU = 0
	goto aA
an:
	m.StepsLeft = b - 1
	cA = Fn3281(m, K, J, L, 0, o, 7)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		P = J
		Q = o
		R = K
		S = L
		T = 2
		goto c
	}
	v = cA
	goto ao
ap:
	ao = o
	goto aq
ar:
	if ao != 0 {
		O = v
		goto f
	}
	if v != 2 {
		O = v
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = cE
	goto as
at:
	m.StepsLeft = b - 1
	Fn3286(m, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = N
		Q = ao
		R = K
		S = L
		T = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = g + 16
	if O == 2 {
		goto aB
	}
	aV = O
aC:
	aW = aV
	goto g
aB:
	aV = 1
	goto aC
x:
	m.StepsLeft = b - 1
	cU = Fn4775(m, Y, C, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		U = C
		V = ap
		W = 3
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, aX, aY, aZ, a0, a1, X, a2, a3, a4, w, Y, Z, a5, a6, a7 int32
	var a8, a9, ba, bb, q, bc, as, aa, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, bl, d, c, at, au, bm, bn, bo, bp, bq, br, bs, ab, bt, av int32
	var h, e, bu, bv, ac, ad, i, bw, aw, ax, ae, ay, bx, af, by, ag int32
	var ah, bz, bA, y, z, ai, A, bB, az, bC, bD, aA, j, k, f, l int32
	var bE, aB, aC, aD, aE, bF, bG, aj, bH, aF, bI, bJ, aG, aH, aI, aJ int32
	var aK, bK, bL, bM, bN, bO, bP, B, bQ, bR, bS, aL, bT, r, bU, bV int32
	var s, bW, aM, bX, bY, aN, bZ, ak, b0, al, b1, b2, C, b3, t, b4 int32
	var b5, b6, b7, b8, n, b9, ca, cb, cc, cd, ce, am, o, D, aO, E int32
	var F, cf, cg, ch, ci, cj, ck, cl, u, cm, cn, G, H, g, co, aP int32
	var cp, cq, aQ, cr, cs, I, ct, aR, cu, cv, an, aS, cw, cx, aT, aU int32
	var cy, J, K, L, cz, cA, cB, v, cC, ao, cD, cE, N, cF, cG, cH int32
	var O, cI, aV, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO, p, cP int32
	var cQ, cR, aW, cS, ap, cT, cU, cV, cW, U, V, W, cX, cY, cZ, c0 int32
	var c1, c2, aq, c3, c4, c5 int32
	_ = cU
	ar = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = l0
	Y = l1
	Z = ar
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	q = ar
k:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(q == as) != 0 {
		goto l
	}
	r = Z
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	s = w
o:
	bW = m.G1
	if s != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	al = s
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	C = al
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	ap = r
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = a2
	Y = a4
	Z = a3
	goto i
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = V
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	q = bb
	goto k
l:
	aa = 0
	bd = m.G1
	if bd == 2 {
		goto A
	}
	d = 1
	c = w
	at = aa
	au = aa
B:
	bm = m.G1
	if bm == 2 {
		goto C
	}
	ab = aa
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	h = at
	e = au
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	y = d
	z = c
	ai = h
	A = e
H:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(ab == az) != 0 {
		goto I
	}
	aA = ai
J:
	j = y
	k = z
	f = aA
	l = A
a:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	aB = j
	aC = k
	aD = f
	aE = l
L:
	bF = m.G1
	if bF == 0 {
		goto M
	}
	aj = aB
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		U = w
		V = Z
		W = 0
		goto b
	}
	r = aL
	goto m
A:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = bi
	c = bl
	at = bj
	au = bk
	goto B
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aK
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aL = 0
	goto d
C:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ab = bs
	goto D
E:
	av = 2
	h = av
	e = base.B2i32(c == av)
	goto F
G:
	if e != 0 {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv == 0 {
		aB = d
		aC = c
		aD = h
		aE = e
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ac <= d {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	if d < 0 {
		goto R
	}
	i = d
S:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw&32 == 0 {
		goto T
	}
	ay = 2
	bx = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(bx+i<<(uint(ay)%32))))
	if af == -1 {
		j = i
		k = c
		f = ay
		l = af
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ag = af
	ah = by
U:
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(ah+i<<2)))
	y = bA - ag
	z = bz
	ai = ah
	A = ag
	goto H
R:
	ad = d + ac
	if ad <= 0 {
		j = ad
		k = c
		f = h
		l = e
		goto a
	}
	i = ad
	goto S
T:
	aw = 2
	ax = c + 36
	ae = *(*int32)(unsafe.Add(a, uint32(ax+i<<(uint(aw)%32))))
	if ae == -1 {
		j = i
		k = c
		f = aw
		l = ae
		goto a
	}
	ag = ae
	ah = ax + ac<<2
	goto U
I:
	m.StepsLeft = b - 1
	bC = Fn7621(m, z, A, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aG = y
		aH = z
		aI = ai
		aJ = A
		aK = 0
		goto e
	}
	aA = bC
	goto J
K:
	aL = f
	goto d
M:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = bG
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bI = m.G1
	if bI == aF {
		aG = aj
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	s = bV
	goto o
p:
	aM = bW
	goto q
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
	ak = s
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
Y:
	al = ak
	goto s
V:
	m.StepsLeft = b - 1
	bY = Fn7939(m, 16832027, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		U = s
		V = r
		W = aN
		goto b
	}
	ak = bY
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[5])) = ak
	goto Y
t:
	m.StepsLeft = b - 1
	b2 = Fn7945(m, al)
	a = m.M
	b = m.StepsLeft
	C = b2
	goto u
v:
	t = 0
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	am = r
	o = 10
	D = t
	aO = t
	E = t
	F = t
aa:
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	u = t
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	H = am
	g = aO
ae:
	co = m.G1
	aP = 0
	if base.B2i32(co == aP)|base.B2i32(u == aP) != 0 {
		goto af
	}
	aQ = H
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	I = aQ
ai:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	J = I
	K = E
	L = F
am:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 2) != 0 {
		goto an
	}
	v = J
ao:
	cC = m.G1
	if cC != 0 {
		goto ap
	}
	ao = base.B2i32(D == 0)
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	N = v
as:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	O = N
f:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		U = C
		V = r
		W = 2
		goto b
	}
	ap = aW
	goto w
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = b9
	o = ce
	D = ca
	aO = cb
	E = cc
	F = cd
	goto aa
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = T
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	aW = 0
	goto g
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	u = cl
	goto ac
ad:
	cn = m.G0
	G = cn - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	H = G + 12
	g = G
	goto ae
af:
	m.StepsLeft = b - 1
	cp = Fn7606(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		P = H
		Q = o
		R = E
		S = F
		T = 0
		goto c
	}
	aQ = cp
	goto ag
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = cs
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7610(m, I)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cu = m.G1
	if cu == aR {
		P = I
		Q = o
		R = E
		S = F
		T = aR
		goto c
	}
	goto ak
al:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = an + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if cw&32 != 0 {
		goto ax
	}
	aT = aS
ay:
	if D != 0 {
		goto az
	}
	aU = g + 8
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(an+12)))
	J = cy
	K = aT
	L = aU
	goto am
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cx
	goto ay
az:
	aU = 0
	goto aA
an:
	m.StepsLeft = b - 1
	cA = Fn3281(m, K, J, L, 0, o, 7)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		P = J
		Q = o
		R = K
		S = L
		T = 2
		goto c
	}
	v = cA
	goto ao
ap:
	ao = o
	goto aq
ar:
	if ao != 0 {
		O = v
		goto f
	}
	if v != 2 {
		O = v
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = cE
	goto as
at:
	m.StepsLeft = b - 1
	Fn3286(m, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = N
		Q = ao
		R = K
		S = L
		T = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = g + 16
	if O == 2 {
		goto aB
	}
	aV = O
aC:
	aW = aV
	goto g
aB:
	aV = 1
	goto aC
x:
	m.StepsLeft = b - 1
	cU = Fn4775(m, Y, C, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		U = C
		V = ap
		W = 3
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, aX, aY, aZ, a0, a1, X, a2, a3, a4, w, Y, Z, a5, a6, a7 int32
	var a8, a9, ba, bb, q, bc, as, aa, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, bl, d, c, at, au, bm, bn, bo, bp, bq, br, bs, ab, bt, av int32
	var h, e, bu, bv, ac, ad, i, bw, aw, ax, ae, ay, bx, af, by, ag int32
	var ah, bz, bA, y, z, ai, A, bB, az, bC, bD, aA, j, k, f, l int32
	var bE, aB, aC, aD, aE, bF, bG, aj, bH, aF, bI, bJ, aG, aH, aI, aJ int32
	var aK, bK, bL, bM, bN, bO, bP, B, bQ, bR, bS, aL, bT, r, bU, bV int32
	var s, bW, aM, bX, bY, aN, bZ, ak, b0, al, b1, b2, C, b3, t, b4 int32
	var b5, b6, b7, b8, n, b9, ca, cb, cc, cd, ce, am, o, D, aO, E int32
	var F, cf, cg, ch, ci, cj, ck, cl, u, cm, cn, G, H, g, co, aP int32
	var cp, cq, aQ, cr, cs, I, ct, aR, cu, cv, an, aS, cw, cx, aT, aU int32
	var cy, J, K, L, cz, cA, cB, v, cC, ao, cD, cE, N, cF, cG, cH int32
	var O, cI, aV, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO, p, cP int32
	var cQ, cR, aW, cS, ap, cT, cU, cV, cW, U, V, W, cX, cY, cZ, c0 int32
	var c1, c2, aq, c3, c4, c5 int32
	_ = cU
	ar = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = l0
	Y = l1
	Z = ar
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	q = ar
k:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(q == as) != 0 {
		goto l
	}
	r = Z
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	s = w
o:
	bW = m.G1
	if s != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	al = s
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	C = al
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	ap = r
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = a2
	Y = a4
	Z = a3
	goto i
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = V
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	q = bb
	goto k
l:
	aa = 0
	bd = m.G1
	if bd == 2 {
		goto A
	}
	d = 1
	c = w
	at = aa
	au = aa
B:
	bm = m.G1
	if bm == 2 {
		goto C
	}
	ab = aa
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	h = at
	e = au
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	y = d
	z = c
	ai = h
	A = e
H:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(ab == az) != 0 {
		goto I
	}
	aA = ai
J:
	j = y
	k = z
	f = aA
	l = A
a:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	aB = j
	aC = k
	aD = f
	aE = l
L:
	bF = m.G1
	if bF == 0 {
		goto M
	}
	aj = aB
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		U = w
		V = Z
		W = 0
		goto b
	}
	r = aL
	goto m
A:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = bi
	c = bl
	at = bj
	au = bk
	goto B
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aK
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aL = 0
	goto d
C:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ab = bs
	goto D
E:
	av = 2
	h = av
	e = base.B2i32(c == av)
	goto F
G:
	if e != 0 {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv == 0 {
		aB = d
		aC = c
		aD = h
		aE = e
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ac <= d {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	if d < 0 {
		goto R
	}
	i = d
S:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw&32 == 0 {
		goto T
	}
	ay = 2
	bx = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(bx+i<<(uint(ay)%32))))
	if af == -1 {
		j = i
		k = c
		f = ay
		l = af
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ag = af
	ah = by
U:
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(ah+i<<2)))
	y = bA - ag
	z = bz
	ai = ah
	A = ag
	goto H
R:
	ad = d + ac
	if ad <= 0 {
		j = ad
		k = c
		f = h
		l = e
		goto a
	}
	i = ad
	goto S
T:
	aw = 2
	ax = c + 36
	ae = *(*int32)(unsafe.Add(a, uint32(ax+i<<(uint(aw)%32))))
	if ae == -1 {
		j = i
		k = c
		f = aw
		l = ae
		goto a
	}
	ag = ae
	ah = ax + ac<<2
	goto U
I:
	m.StepsLeft = b - 1
	bC = Fn7621(m, z, A, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aG = y
		aH = z
		aI = ai
		aJ = A
		aK = 0
		goto e
	}
	aA = bC
	goto J
K:
	aL = f
	goto d
M:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = bG
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bI = m.G1
	if bI == aF {
		aG = aj
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	s = bV
	goto o
p:
	aM = bW
	goto q
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
	ak = s
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
Y:
	al = ak
	goto s
V:
	m.StepsLeft = b - 1
	bY = Fn7939(m, 16781491, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		U = s
		V = r
		W = aN
		goto b
	}
	ak = bY
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[6])) = ak
	goto Y
t:
	m.StepsLeft = b - 1
	b2 = Fn7945(m, al)
	a = m.M
	b = m.StepsLeft
	C = b2
	goto u
v:
	t = 0
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	am = r
	o = 10
	D = t
	aO = t
	E = t
	F = t
aa:
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	u = t
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	H = am
	g = aO
ae:
	co = m.G1
	aP = 0
	if base.B2i32(co == aP)|base.B2i32(u == aP) != 0 {
		goto af
	}
	aQ = H
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	I = aQ
ai:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	J = I
	K = E
	L = F
am:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 2) != 0 {
		goto an
	}
	v = J
ao:
	cC = m.G1
	if cC != 0 {
		goto ap
	}
	ao = base.B2i32(D == 0)
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	N = v
as:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	O = N
f:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		U = C
		V = r
		W = 2
		goto b
	}
	ap = aW
	goto w
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = b9
	o = ce
	D = ca
	aO = cb
	E = cc
	F = cd
	goto aa
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = T
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	aW = 0
	goto g
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	u = cl
	goto ac
ad:
	cn = m.G0
	G = cn - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	H = G + 12
	g = G
	goto ae
af:
	m.StepsLeft = b - 1
	cp = Fn7606(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		P = H
		Q = o
		R = E
		S = F
		T = 0
		goto c
	}
	aQ = cp
	goto ag
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = cs
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7610(m, I)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cu = m.G1
	if cu == aR {
		P = I
		Q = o
		R = E
		S = F
		T = aR
		goto c
	}
	goto ak
al:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = an + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if cw&32 != 0 {
		goto ax
	}
	aT = aS
ay:
	if D != 0 {
		goto az
	}
	aU = g + 8
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(an+12)))
	J = cy
	K = aT
	L = aU
	goto am
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cx
	goto ay
az:
	aU = 0
	goto aA
an:
	m.StepsLeft = b - 1
	cA = Fn3281(m, K, J, L, 0, o, 7)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		P = J
		Q = o
		R = K
		S = L
		T = 2
		goto c
	}
	v = cA
	goto ao
ap:
	ao = o
	goto aq
ar:
	if ao != 0 {
		O = v
		goto f
	}
	if v != 2 {
		O = v
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = cE
	goto as
at:
	m.StepsLeft = b - 1
	Fn3286(m, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = N
		Q = ao
		R = K
		S = L
		T = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = g + 16
	if O == 2 {
		goto aB
	}
	aV = O
aC:
	aW = aV
	goto g
aB:
	aV = 1
	goto aC
x:
	m.StepsLeft = b - 1
	cU = Fn4775(m, Y, C, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		U = C
		V = ap
		W = 3
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, aX, aY, aZ, a0, a1, X, a2, a3, a4, w, Y, Z, a5, a6, a7 int32
	var a8, a9, ba, bb, q, bc, as, aa, bd, be, bf, bg, bh, x, bi, bj int32
	var bk, bl, d, c, at, au, bm, bn, bo, bp, bq, br, bs, ab, bt, av int32
	var h, e, bu, bv, ac, ad, i, bw, aw, ax, ae, ay, bx, af, by, ag int32
	var ah, bz, bA, y, z, ai, A, bB, az, bC, bD, aA, j, k, f, l int32
	var bE, aB, aC, aD, aE, bF, bG, aj, bH, aF, bI, bJ, aG, aH, aI, aJ int32
	var aK, bK, bL, bM, bN, bO, bP, B, bQ, bR, bS, aL, bT, r, bU, bV int32
	var s, bW, aM, bX, bY, aN, bZ, ak, b0, al, b1, b2, C, b3, t, b4 int32
	var b5, b6, b7, b8, n, b9, ca, cb, cc, cd, ce, am, o, D, aO, E int32
	var F, cf, cg, ch, ci, cj, ck, cl, u, cm, cn, G, H, g, co, aP int32
	var cp, cq, aQ, cr, cs, I, ct, aR, cu, cv, an, aS, cw, cx, aT, aU int32
	var cy, J, K, L, cz, cA, cB, v, cC, ao, cD, cE, N, cF, cG, cH int32
	var O, cI, aV, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO, p, cP int32
	var cQ, cR, aW, cS, ap, cT, cU, cV, cW, U, V, W, cX, cY, cZ, c0 int32
	var c1, c2, aq, c3, c4, c5 int32
	_ = cU
	ar = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = l0
	Y = l1
	Z = ar
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	q = ar
k:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(q == as) != 0 {
		goto l
	}
	r = Z
m:
	bU = m.G1
	if bU == 0 {
		goto n
	}
	s = w
o:
	bW = m.G1
	if s != 0 {
		goto p
	}
	aM = 1
q:
	if aM != 0 {
		goto r
	}
	al = s
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	C = al
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	ap = r
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto x
	}
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = a2
	Y = a4
	Z = a3
	goto i
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = W
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = V
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	q = bb
	goto k
l:
	aa = 0
	bd = m.G1
	if bd == 2 {
		goto A
	}
	d = 1
	c = w
	at = aa
	au = aa
B:
	bm = m.G1
	if bm == 2 {
		goto C
	}
	ab = aa
D:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	h = at
	e = au
F:
	bu = m.G1
	if bu == 0 {
		goto G
	}
	y = d
	z = c
	ai = h
	A = e
H:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(ab == az) != 0 {
		goto I
	}
	aA = ai
J:
	j = y
	k = z
	f = aA
	l = A
a:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	aB = j
	aC = k
	aD = f
	aE = l
L:
	bF = m.G1
	if bF == 0 {
		goto M
	}
	aj = aB
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bJ = m.G1
	if bJ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		U = w
		V = Z
		W = 0
		goto b
	}
	r = aL
	goto m
A:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = bi
	c = bl
	at = bj
	au = bk
	goto B
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aK
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aJ
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aL = 0
	goto d
C:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ab = bs
	goto D
E:
	av = 2
	h = av
	e = base.B2i32(c == av)
	goto F
G:
	if e != 0 {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv == 0 {
		aB = d
		aC = c
		aD = h
		aE = e
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if ac <= d {
		j = d
		k = c
		f = h
		l = e
		goto a
	}
	if d < 0 {
		goto R
	}
	i = d
S:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bw&32 == 0 {
		goto T
	}
	ay = 2
	bx = *(*int32)(unsafe.Add(a, uint32(c+44)))
	af = *(*int32)(unsafe.Add(a, uint32(bx+i<<(uint(ay)%32))))
	if af == -1 {
		j = i
		k = c
		f = ay
		l = af
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ag = af
	ah = by
U:
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bA = *(*int32)(unsafe.Add(a, uint32(ah+i<<2)))
	y = bA - ag
	z = bz
	ai = ah
	A = ag
	goto H
R:
	ad = d + ac
	if ad <= 0 {
		j = ad
		k = c
		f = h
		l = e
		goto a
	}
	i = ad
	goto S
T:
	aw = 2
	ax = c + 36
	ae = *(*int32)(unsafe.Add(a, uint32(ax+i<<(uint(aw)%32))))
	if ae == -1 {
		j = i
		k = c
		f = aw
		l = ae
		goto a
	}
	ag = ae
	ah = ax + ac<<2
	goto U
I:
	m.StepsLeft = b - 1
	bC = Fn7621(m, z, A, y)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		aG = y
		aH = z
		aI = ai
		aJ = A
		aK = 0
		goto e
	}
	aA = bC
	goto J
K:
	aL = f
	goto d
M:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = bG
	goto N
O:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bI = m.G1
	if bI == aF {
		aG = aj
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto e
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	s = bV
	goto o
p:
	aM = bW
	goto q
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 1) != 0 {
		goto V
	}
	ak = s
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
Y:
	al = ak
	goto s
V:
	m.StepsLeft = b - 1
	bY = Fn7939(m, 16781414, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bZ = m.G1
	if bZ == aN {
		U = s
		V = r
		W = aN
		goto b
	}
	ak = bY
	goto W
X:
	*(*int32)(unsafe.Add(a, _consts[7])) = ak
	goto Y
t:
	m.StepsLeft = b - 1
	b2 = Fn7945(m, al)
	a = m.M
	b = m.StepsLeft
	C = b2
	goto u
v:
	t = 0
	b4 = m.G1
	if b4 == 2 {
		goto Z
	}
	am = r
	o = 10
	D = t
	aO = t
	E = t
	F = t
aa:
	cf = m.G1
	if cf == 2 {
		goto ab
	}
	u = t
ac:
	cm = m.G1
	if cm == 0 {
		goto ad
	}
	H = am
	g = aO
ae:
	co = m.G1
	aP = 0
	if base.B2i32(co == aP)|base.B2i32(u == aP) != 0 {
		goto af
	}
	aQ = H
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	I = aQ
ai:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(u == 1) != 0 {
		goto aj
	}
ak:
	cv = m.G1
	if cv == 0 {
		goto al
	}
	J = I
	K = E
	L = F
am:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 2) != 0 {
		goto an
	}
	v = J
ao:
	cC = m.G1
	if cC != 0 {
		goto ap
	}
	ao = base.B2i32(D == 0)
aq:
	cD = m.G1
	if cD == 0 {
		goto ar
	}
	N = v
as:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 3) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	O = N
f:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cS = m.G1
	if cS == 1 {
		U = C
		V = r
		W = 2
		goto b
	}
	ap = aW
	goto w
Z:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = b9
	o = ce
	D = ca
	aO = cb
	E = cc
	F = cd
	goto aa
c:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = T
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	aW = 0
	goto g
ab:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	u = cl
	goto ac
ad:
	cn = m.G0
	G = cn - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	H = G + 12
	g = G
	goto ae
af:
	m.StepsLeft = b - 1
	cp = Fn7606(m, H)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		P = H
		Q = o
		R = E
		S = F
		T = 0
		goto c
	}
	aQ = cp
	goto ag
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = cs
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7610(m, I)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cu = m.G1
	if cu == aR {
		P = I
		Q = o
		R = E
		S = F
		T = aR
		goto c
	}
	goto ak
al:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = an + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if cw&32 != 0 {
		goto ax
	}
	aT = aS
ay:
	if D != 0 {
		goto az
	}
	aU = g + 8
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(an+12)))
	J = cy
	K = aT
	L = aU
	goto am
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cx
	goto ay
az:
	aU = 0
	goto aA
an:
	m.StepsLeft = b - 1
	cA = Fn3281(m, K, J, L, 0, o, 7)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		P = J
		Q = o
		R = K
		S = L
		T = 2
		goto c
	}
	v = cA
	goto ao
ap:
	ao = o
	goto aq
ar:
	if ao != 0 {
		O = v
		goto f
	}
	if v != 2 {
		O = v
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = cE
	goto as
at:
	m.StepsLeft = b - 1
	Fn3286(m, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		P = N
		Q = ao
		R = K
		S = L
		T = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = g + 16
	if O == 2 {
		goto aB
	}
	aV = O
aC:
	aW = aV
	goto g
aB:
	aV = 1
	goto aC
x:
	m.StepsLeft = b - 1
	cU = Fn4775(m, Y, C, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		U = C
		V = ap
		W = 3
		goto b
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn465(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, u, aB, aC, aD, k, O, P, aE, aF, aG int32
	var aH, aI, aJ, aK, v, aL, aM, w, c, l, aN, Q, R, S, aO, aP int32
	var d, aQ, f, n, x, g, y, o, aR, T, p, U, V, z, W, X int32
	var aS, Y, Z, A, aT, B, aa, C, D, ab, aU, h, E, ac, ad, ae int32
	var F, q, af, i, G, ag, aV, aW, H, aX, aY, aZ, a0, a1, I, a2 int32
	var a3, a4, j, ah, ai, a5, a6, a7, a8, a9, ba, bb, aj, bc, ak, bd int32
	var r, s, be, al, J, bf, bg, e, bh, K, am, bi, an, ao, bj, bk int32
	var bl, bm, bn, bo, L, bp, bq, br, ap, aq, bs, ar, as, bt, at, au int32
	var av, bu, bv, bw, bx, by, bz, N, bA, bB, bC int32
	t = 0
	aw = m.G1
	if aw == 2 {
		goto g
	}
	k = l0
	O = t
	P = t
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	v = t
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	c = O
	l = P
l:
	aN = m.G1
	Q = 0
	if base.B2i32(aN == Q)|base.B2i32(v == Q) != 0 {
		goto m
	}
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	i = k
	G = l
p:
	ag = 1
	aV = m.G1
	if aV|G == 0 {
		as = i<<(uint(ag)%32) | ag
		goto q
	}
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	ar = i
s:
	as = ar
q:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k = aB
	O = aC
	P = aD
	goto h
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = av
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = at
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = au
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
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
	v = aK
	goto j
k:
	aM = m.G0
	w = aM - 32
	m.G0 = w
	c = w
	l = w + 24
	goto l
m:
	R = 0
	S = 1
	m.StepsLeft = b - 1
	Fn520(m, l, k, R, S)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == S {
		at = k
		au = l
		av = R
		goto e
	}
	goto n
o:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	f = 0
	n = c + 12
	if f|n == f {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if base.B2i32(uint32(x) <= 3)&base.B2i32(x != 2) != 0 {
		goto a
	}
	switch x - 65533 {
	case 0, 2:
		goto a
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < g {
		goto u
	}
	if g == 0 {
		goto a
	}
	p = g
v:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V != 0 {
		goto w
	}
	Y = U
x:
	Z = p - 1
	A = *(*int32)(unsafe.Add(a, uint32(d+16+Z<<2)))
	aT = base.I32_rem_u_s(A, int32(10))
	if A == 0 {
		h = f
		goto c
	}
	if aT != 0 {
		h = f
		goto c
	}
	B = A
	aa = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aa + 1
	D = 10
	ab = base.I32_div_u_s(B, D)
	aU = base.I32_rem_u_s(ab, D)
	if uint32(B) < uint32(D) {
		h = C
		goto c
	}
	if aU == 0 {
		B = ab
		aa = C
		goto y
	}
	h = C
c:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = 9
	if E != 0 {
		goto z
	}
	ad = ac
A:
	if E < 0 {
		goto B
	}
	ae = ad
C:
	if n == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F < 0 {
		q = Z*9 - h + ae
		goto d
	}
	if p <= F {
		q = 0
		goto d
	}
	q = (p-F)*9 - h
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = q
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = af
	G = base.B2i32(af+1073741824 < 0)
	goto p
a:
	if n == 0 {
		goto b
	}
	q = 0
	goto d
u:
	y = g<<2 + d + 12
	o = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR != 0 {
		p = o
		goto v
	}
	T = 1
	if T < o {
		y = y - 4
		o = o - T
		goto D
	}
	goto a
w:
	z = V
	W = U
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	aS = base.I32_div_u_s(z, int32(10))
	if 9 < uint32(z) {
		z = aS
		W = X
		goto E
	}
	Y = X
	goto x
z:
	ad = Y
	goto A
B:
	ae = E*-9 + ac
	goto C
r:
	H = 0
	aX = m.G1
	if aX == 2 {
		goto F
	}
	j = i
	ah = H
	ai = H
G:
	a5 = m.G1
	if a5 == 2 {
		goto H
	}
	aj = H
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	r = ah
	s = ai
K:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(aj == al) != 0 {
		goto L
	}
	e = r
M:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bs = m.G1
	if bs == aq {
		at = i
		au = G
		av = aq
		goto e
	}
	ar = ap
	goto s
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	j = a2
	ah = a3
	ai = a4
	goto G
O:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = s
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 12
	ap = 0
	goto f
H:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aj = bb
	goto I
J:
	ak = j >> 31
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	r = bd
	s = ak ^ j - ak
	goto K
L:
	J = 1
	m.StepsLeft = b - 1
	bf = Fn3252(m, r, J, J)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == J {
		goto O
	}
	e = bf
	goto M
N:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K&16384 != 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = s
	an = K
	ao = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ao
	if j < 0 {
		goto R
	}
S:
	ap = e
	goto f
P:
	am = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	an = am
	ao = s
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = an & -8193
	goto S
t:
	m.G0 = c + 32
	m.StepsLeft = b
	return as
}
func Fn468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, z, A, B, C, D, e, E, F, G, H, f, n, c, t, I int32
	var J, K, L, N, O, P, g, Q, h, R, S, u, T, U, v, d int32
	var V, i, W, X, j, Y, w, Z, aa, k, ab, x, ac, ad, y, ae int32
	var o, p, q, r, af, ag, ah, ai, aj, ak, l, al, am, an int32
	s = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	f = l0
	n = l1
	c = l2
	t = s
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	g = s
e:
	Q = m.G1
	if Q != 0 {
		goto f
	}
	h = base.B2i32(c&1 == 0)
g:
	R = m.G1
	if h|R != 0 {
		goto h
	}
	d = c >> 1
i:
	V = m.G1
	if V != 0 {
		goto j
	}
	i = base.B2i32(0 <= d)
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	j = f
m:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	aa = m.G1
	if aa == 0 {
		goto p
	}
	k = j
q:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	y = k
s:
	ae = m.G1
	if ae == 0 {
		goto t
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
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = E
	n = H
	c = F
	t = G
	goto c
a:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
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
	g = P
	goto e
f:
	h = t
	goto g
h:
	S = m.G1
	u = 0
	if base.B2i32(S == u)|base.B2i32(g == u) != 0 {
		goto u
	}
	v = c
v:
	d = v
	goto i
u:
	m.StepsLeft = b - 1
	T = Fn5901(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		o = f
		p = c
		q = h
		r = 0
		goto a
	}
	v = T
	goto v
j:
	i = h
	goto k
l:
	if i != 0 {
		k = f
		goto q
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	j = X
	goto m
n:
	m.StepsLeft = b - 1
	Fn3993(m, j, 16844024, 0)
	a = m.M
	b = m.StepsLeft
	w = 1
	Z = m.G1
	if Z == w {
		o = j
		p = d
		q = i
		r = w
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	x = 1
	m.StepsLeft = b - 1
	ac = Fn522(m, k, n, d, x)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == x {
		o = k
		p = d
		q = i
		r = 2
		goto a
	}
	y = ac
	goto s
t:
	m.StepsLeft = b
	return y
}
func Fn554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, I, q, g, d, r, s, t, u, v, w, e, c, x, h, i int32
	var j, y, k, z, A, B, C, D, l, n, E, F, G, o, H, p int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if I != 0 {
		goto b
	}
	if !(2 <= f) {
		m.StepsLeft = a
		return l0
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = int32(uint32(l1) >> 5)
	d = f + g
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r <= d {
		goto c
	}
	e = q
d:
	m.StepsLeft = a - 1
	c = Fn9848(m, int32(int64(int32(4)<<(uint(e)%32))+int64(int32(20))))
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = int32(1) << (uint(e) % 32)
	x = c + 20
	if g != 0 {
		goto f
	}
	i = x
g:
	j = l0 + 20
	y = f << 2
	k = l1 & 31
	if k == 0 {
		goto h
	}
	D = 0
	l = i
	n = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(l))) = int32(int64(E<<(uint(k)%32)) | int64(D))
	F = 4
	G = l + F
	o = int32(uint32(E) >> (uint(32-k) % 32))
	H = n + F
	if uint32(H) < uint32(y+j) {
		D = o
		l = G
		n = H
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(G))) = o
	p = d + base.B2i32(o != 0)
a:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = p
	m.StepsLeft = a - 1
	Fn9849(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
c:
	s = q
	t = r
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = s + u
	w = t << (uint(u) % 32)
	if w <= d {
		s = v
		t = w
		goto j
	}
	e = v
	goto d
e:
	m.StepsLeft = a - 1
	Fn9849(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
f:
	h = g << 2
	if h != 0 {
		goto k
	}
l:
	i = h + c + 20
	goto g
k:
	base.MemoryFill(m, x, int32(0), h)
	goto l
h:
	z = l0 + y + 20
	A = l0 + 24
	if uint32(A) < uint32(z) {
		goto m
	}
	B = A
n:
	C = (B-l0-21)&-4 + 4
	if C == 0 {
		p = d
		goto a
	}
	base.MemoryCopy(m, i, j, C)
	p = d
	goto a
m:
	B = z
	goto n
}
func Fn637(m *base.Module, l0 int32) int32 {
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
	bg = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = bF
ae:
	ak = aj
	goto J
L:
	af = 0
	m.StepsLeft = b - 1
	bj = Fn4473(m, af, 24, 17218012)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = H
	I = H
	goto O
af:
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	H = bn
	goto ag
P:
	m.StepsLeft = b - 1
	Fn4551(m, c)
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
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	br = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = br
	J = q
	goto S
T:
	m.StepsLeft = b - 1
	bt = Fn7454(m)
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
	bw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = r
	goto W
X:
	m.StepsLeft = b - 1
	by = Fn7456(m)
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
	bB = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = K
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4477(m, c)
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
	N = 468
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
	cf = Fn4021(m, o, 18089328)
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
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	u = ci
	goto ay
az:
	m.StepsLeft = b - 1
	ck = Fn9111(m, u, O, N, L, 10)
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
	cz = Fn9105(m, w)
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
	T = 380
	U = aC
	V = 460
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
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aG
	X = aG
	Y = W
	goto aH
aI:
	m.StepsLeft = b - 1
	cX = Fn4149(m, X, T, U, V, x)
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
func Fn642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, E, j, F, G int32
	var H, am, an, ao, ap, aq, ar, as, q, at, au, I, J, e, r, c int32
	var s, av, aw, t, u, ax, K, ay, az, v, aA, L, N, w, aB, k int32
	var aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, n, x, y, z, aL, aM int32
	var aN, aO, aP, aQ, aR, A, aS, aT, o, aU, O, P, aV, aW, f, aX int32
	var aY, aZ, a0, B, C, D, a1, a2, Q, a3, R, a4, S, T, U, V int32
	var W, a5, a6, a7, a8, a9, ba, p, bb, bc, bd, X, Y, be, Z, g int32
	var bf, aa, ab, bg, bh, bi, bj, bk, bl, h, bm, bn, bo int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	E = l0
	j = l1
	F = i
	G = i
	H = i
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	q = i
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	e = E
	r = F
	c = G
	s = H
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = r
	u = s
l:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(q == K) != 0 {
		goto m
	}
	v = j
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	w = v
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
	Z = c
r:
	g = Z
a:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = ah
	j = al
	F = ai
	G = ak
	H = aj
	goto f
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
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
	q = as
	goto h
i:
	au = m.G0
	I = au - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	e = I
	r = J
	c = 2
	s = base.B2i32(J == 0)
	goto j
k:
	if s != 0 {
		g = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = aw
	u = e + 12
	goto l
m:
	m.StepsLeft = b - 1
	ay = Fn7464(m, t, j, u)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		aa = j
		ab = 0
		goto b
	}
	v = ay
	goto n
o:
	if v == 0 {
		g = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		g = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if N == 0 {
		g = c
		goto a
	}
	w = N
	goto p
q:
	k = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	n = w
	x = k
	y = k
	z = k
u:
	aL = m.G1
	if aL == 2 {
		goto v
	}
	A = k
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	o = n
y:
	aU = m.G1
	O = 0
	if base.B2i32(aU == O)|base.B2i32(A == O) != 0 {
		goto z
	}
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	f = o
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	B = x
	C = y
	D = z
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(A == 1) != 0 {
		goto F
	}
	R = f
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	be = m.G1
	if be == Y {
		aa = w
		ab = Y
		goto b
	}
	Z = X
	goto r
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aH
	x = aK
	y = aI
	z = aJ
	goto u
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = W
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	X = 0
	goto c
v:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	A = aR
	goto w
x:
	if n != 0 {
		f = n
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	o = aT
	goto y
z:
	P = 0
	m.StepsLeft = b - 1
	Fn3993(m, o, 16845420, P)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		S = o
		T = x
		U = y
		V = z
		W = P
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	aZ = Fn9840(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	B = aZ
	C = a0
	D = aY
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn7527(m, D, f, B, C)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a3 = m.G1
	if a3 == Q {
		S = f
		T = B
		U = C
		V = D
		W = Q
		goto d
	}
	R = a2
	goto G
H:
	X = R
	goto c
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, E, j, F, G int32
	var H, am, an, ao, ap, aq, ar, as, q, at, au, I, J, e, r, c int32
	var s, av, aw, t, u, ax, K, ay, az, v, aA, L, N, w, aB, k int32
	var aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, n, x, y, z, aL, aM int32
	var aN, aO, aP, aQ, aR, A, aS, aT, o, aU, O, P, aV, aW, f, aX int32
	var aY, aZ, a0, B, C, D, a1, a2, Q, a3, R, a4, S, T, U, V int32
	var W, a5, a6, a7, a8, a9, ba, p, bb, bc, bd, X, Y, be, Z, g int32
	var bf, aa, ab, bg, bh, bi, bj, bk, bl, h, bm, bn, bo int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	E = l0
	j = l1
	F = i
	G = i
	H = i
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	q = i
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	e = E
	r = F
	c = G
	s = H
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	t = r
	u = s
l:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(q == K) != 0 {
		goto m
	}
	v = j
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	w = v
p:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(q == 1) != 0 {
		goto q
	}
	Z = c
r:
	g = Z
a:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = ah
	j = al
	F = ai
	G = ak
	H = aj
	goto f
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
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
	q = as
	goto h
i:
	au = m.G0
	I = au - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	e = I
	r = J
	c = 2
	s = base.B2i32(J == 0)
	goto j
k:
	if s != 0 {
		g = c
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = aw
	u = e + 12
	goto l
m:
	m.StepsLeft = b - 1
	ay = Fn7464(m, t, j, u)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		aa = j
		ab = 0
		goto b
	}
	v = ay
	goto n
o:
	if v == 0 {
		g = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		g = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N == 0 {
		g = c
		goto a
	}
	w = N
	goto p
q:
	k = 0
	aC = m.G1
	if aC == 2 {
		goto t
	}
	n = w
	x = k
	y = k
	z = k
u:
	aL = m.G1
	if aL == 2 {
		goto v
	}
	A = k
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	o = n
y:
	aU = m.G1
	O = 0
	if base.B2i32(aU == O)|base.B2i32(A == O) != 0 {
		goto z
	}
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	f = o
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	B = x
	C = y
	D = z
E:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(A == 1) != 0 {
		goto F
	}
	R = f
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = 1
	be = m.G1
	if be == Y {
		aa = w
		ab = Y
		goto b
	}
	Z = X
	goto r
t:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aH
	x = aK
	y = aI
	z = aJ
	goto u
d:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = W
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = T
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	X = 0
	goto c
v:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	A = aR
	goto w
x:
	if n != 0 {
		f = n
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	o = aT
	goto y
z:
	P = 0
	m.StepsLeft = b - 1
	Fn3993(m, o, 16845420, P)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		S = o
		T = x
		U = y
		V = z
		W = P
		goto d
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	aZ = Fn9840(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	B = aZ
	C = a0
	D = aY
	goto E
F:
	m.StepsLeft = b - 1
	a2 = Fn7527(m, D, f, B, C)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a3 = m.G1
	if a3 == Q {
		S = f
		T = B
		U = C
		V = D
		W = Q
		goto d
	}
	R = a2
	goto G
H:
	X = R
	goto c
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn734(m *base.Module, l0 int32) int32 {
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
	if n == 17218296 {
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
	Fn4019(m, h, 17218296)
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
	ab = *(*int32)(unsafe.Add(a, uint32(w)+64))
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
	Fn4020(m, c, 16826116)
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
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn6204(m, e, 16783234, t)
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
	Fn6204(m, e, 16907140, f)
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
	Fn6204(m, e, 17013873, 0)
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
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	O = Fn5868(m, i, 83, 48)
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
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, t, u, v, w, x, d, y, z, A, B, C, D, f, i, j int32
	var k, g, n, E, F, G, H, I, J, K, o, L, N, h, O, p int32
	var q, P, Q, b, R, r, S, T, U, V, W, X, Y, Z, e, aa int32
	var ab, ac int32
	var s, ad, ae int64
	l = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	f = l0
	i = l1
	j = l2
	k = l3
	g = l4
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
	f = y
	i = z
	j = A
	k = B
	g = C
	n = D
	goto b
j:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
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
	N = *(*int32)(unsafe.Add(a, uint32(f)+204))
	h = N
	goto f
g:
	q = 0
	m.StepsLeft = c - 1
	P = Fn5868(m, h, q, 40)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	r = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S&32767 | T<<15
	m.StepsLeft = c
	return b
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	O = Fn5868(m, i, 90, 48)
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
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	O = Fn5868(m, i, 91, 48)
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
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = Fn5868(m, i, 79, 52)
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
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = Fn774(m, d, g, h, o, e)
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
	S = Fn5868(m, j, 11, 32)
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
	if n == 17313032 {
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
	Fn4019(m, h, 17313032)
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
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab+240))))
	if int32(uint32(ac)>>7)&1 != 0 {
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
	Fn4020(m, c, 16828354)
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
func Fn958(m *base.Module, l0 int32) int32 {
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
	if n == 17313032 {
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
	Fn4019(m, h, 17313032)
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
	Fn4020(m, c, 16828354)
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
func Fn960(m *base.Module, l0 int32) int32 {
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
	if n == 17313032 {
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
	Fn4019(m, h, 17313032)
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
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+180))
	m.StepsLeft = b
	return ab
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828354)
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
func Fn970(m *base.Module, l0 int32) int32 {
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
	if n == 17313032 {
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
	Fn4019(m, h, 17313032)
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
	x = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+264)) = x
	m.StepsLeft = b
	return x
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16828354)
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
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	aX = Fn8588(m, aW)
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
	bj = Fn8625(m, c, 3473, H, H)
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
	bp = Fn6072(m, c)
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
	n = 16903353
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
	bX = Fn8728(m)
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
	b1 = Fn8830(m, t)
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
	b6 = Fn4000(m, 0, u, v, n, g)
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
	b9 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	ca = *(*int32)(unsafe.Add(a, _consts[16]))
	P = b9
	Q = ca
	R = d + 12
	goto ai
aj:
	aw = 1
	m.StepsLeft = b - 1
	cc = Fn8712(m, P, Q, aw, R)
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
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aA
	cr = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	cs = Fn8587(m, cr)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + az
	Y = base.B2i32(cs != 0)
	goto t
u:
	m.StepsLeft = b - 1
	cu = Fn6086(m, x, y, i, Y)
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
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ae, af, ag, ah, ai, k, aj, ak, al, am, l, x, g, y, an int32
	var ao, ap, aq, ar, as, at, h, au, H, n, av, aw, ax, ay, az, o int32
	var aA, aB, aC, aD, c, d, i, I, aE, aF, aG, aH, aI, aJ, aK, z int32
	var aL, e, aM, aN, J, K, L, p, q, aO, A, N, aP, O, aQ, aR int32
	var aS, P, aT, Q, r, s, aU, aV, B, aW, R, aX, aY, S, T, U int32
	var V, aZ, a0, a1, a2, a3, a4, t, a5, a6, a7, W, a8, j, a9, X int32
	var ba, bb, Y, bc, f, bd, C, be, D, bf, bg, bh, bi, bj, Z, bk int32
	var bl, E, F, bm, bn, bo, bp, bq, br, bs, bt, aa, ab, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, ac, bD, bE, bF, bG, bH, bI, bJ, ad, bK int32
	var u, v, bL, bM, bN, bO, bP, bQ, w, bR, bS, bT int32
	_ = bu
	G = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	l = l0
	x = l1
	g = l2
	y = G
g:
	an = m.G1
	if an == 2 {
		goto h
	}
	h = G
i:
	au = m.G1
	H = 0
	if base.B2i32(au == H)|base.B2i32(h == H) != 0 {
		goto j
	}
	j = y
k:
	a9 = m.G1
	if j != 0 {
		goto l
	}
	X = 1
m:
	if X != 0 {
		goto n
	}
	C = j
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(h == 2) != 0 {
		goto p
	}
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 3) != 0 {
		goto r
	}
	ad = l
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = aj
	x = am
	g = ak
	y = al
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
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
	n = 0
	av = m.G1
	if av == 2 {
		goto u
	}
	c = g
	d = 17317276
	i = n
	I = n
v:
	aE = m.G1
	if aE == 2 {
		goto w
	}
	z = n
x:
	aL = m.G1
	if aL != 0 {
		goto y
	}
	e = base.B2i32(c == 0)
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	L = n
	p = i
	q = e
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
D:
	aP = m.G1
	O = 0
	if base.B2i32(aP == O)|base.B2i32(z == O) != 0 {
		goto E
	}
F:
	aR = m.G1
	if aR == 0 {
		goto G
	}
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
	r = p
	s = q
b:
	aU = m.G1
	if aU == 0 {
		goto J
	}
	B = d
K:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G1
	if a8 == 1 {
		u = y
		v = 0
		goto a
	}
	j = W
	goto k
u:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = aA
	d = aB
	i = aD
	I = aC
	goto v
d:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = V
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = T
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
	W = 0
	goto c
w:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	z = aK
	goto x
y:
	e = I
	goto z
A:
	if e != 0 {
		r = i
		s = e
		goto b
	}
	if c&3 != 0 {
		r = i
		s = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		r = i
		s = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = J & -2
	L = K
	p = J
	q = K
	goto B
C:
	A = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == A {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if N != 0 {
		A = N
		goto O
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, q, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		S = d
		T = p
		U = q
		V = 0
		goto d
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	P = c + 20
	if p&1 != 0 {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aT
Q:
	W = Q
	goto c
P:
	Q = P
	goto Q
J:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aV
	goto K
L:
	m.StepsLeft = b - 1
	Fn4020(m, c, B)
	a = m.M
	b = m.StepsLeft
	R = 1
	aX = m.G1
	if aX == R {
		S = B
		T = r
		U = s
		V = R
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = a9
	goto m
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 1) != 0 {
		goto R
	}
	f = j
S:
	bd = m.G1
	if bd == 0 {
		goto T
	}
U:
	C = f
	goto o
R:
	m.StepsLeft = b - 1
	bb = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = 1
	bc = m.G1
	if bc == Y {
		u = j
		v = Y
		goto a
	}
	f = bb
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	goto U
p:
	D = 0
	bf = m.G1
	if bf == 2 {
		goto V
	}
	E = D
	F = D
W:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto X
	}
	aa = D
Y:
	if base.B2i32(bm == 0)|base.B2i32(aa == 0) != 0 {
		goto Z
	}
aa:
	bw = m.G1
	if bw == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G1
	if bG == 1 {
		u = C
		v = 2
		goto a
	}
	goto q
V:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	E = bk
	F = bl
	goto W
ab:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ab
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = E
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = F
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto e
X:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aa = bt
	goto Y
Z:
	ab = 0
	m.StepsLeft = b - 1
	bu = Fn8697(m, E, F, ab)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto ab
	}
	goto aa
r:
	m.StepsLeft = b - 1
	bI = Fn1072(m, l, x, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		u = C
		v = 3
		goto a
	}
	ad = bI
	goto s
t:
	m.StepsLeft = b
	return ad
}
func Fn1040(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, c)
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
	e = 17317276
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
	Fn4019(m, o, e)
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
	Fn4020(m, d, y)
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
	Fn4103(m, g)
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
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	z = ba
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, z, 16848498, 0)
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
func Fn1274(m *base.Module, l0 int32) int32 {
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
	if n == 17924504 {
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
	Fn4019(m, h, 17924504)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ab&1 != 0 {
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
	Fn4020(m, c, 16848381)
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
func Fn1314(m *base.Module, l0 int32) int32 {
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
	if n == 17924592 {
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
	Fn4019(m, h, 17924592)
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
	ab = *(*int32)(unsafe.Add(a, uint32(w)+80))
	if ab == 2 {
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
	Fn4020(m, c, 16879315)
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
func Fn1405(m *base.Module, l0 int32) int32 {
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
	if n == 17924592 {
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
	Fn4019(m, h, 17924592)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w)+148))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16879315)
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
func Fn1546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Y, Z, aa, ab, ac, g, ad, ae, af, ag, c, h, I, J, ah int32
	var ai, aj, ak, al, am, an, i, ao, ap, r, s, aq, t, K, ar, as int32
	var j, k, at, au, u, L, av, N, aw, ax, O, ay, l, n, az, P int32
	var v, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, o, w, x int32
	var y, z, Q, aL, aM, aN, aO, aP, aQ, aR, R, aS, aT, A, aU, S int32
	var aV, aW, T, aX, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6, U, a7 int32
	var B, a8, f, C, a9, ba, V, bb, D, bc, bd, be, W, X, bf, E int32
	var F, G, H, bg, bh, bi, bj, bk, bl, p, bm, bn, bo int32
	q = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	c = l0
	h = l1
	I = q
	J = q
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	i = q
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	j = I
	k = J
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	l = h
	n = j
j:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(i == P) != 0 {
		goto k
	}
	B = l
l:
	a8 = m.G1
	if a8 == 0 {
		X = B
		goto m
	}
	f = B
	C = n
n:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
	D = c
p:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
	W = f
r:
	X = W
m:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ad
	h = ag
	I = ae
	J = af
	goto d
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = H
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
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
	i = an
	goto f
g:
	ap = m.G0
	r = 16
	s = ap - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	aq = m.G0
	t = aq - r
	m.G0 = t
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = K
	ar = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b - 1
	as = Fn8588(m, ar)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + r
	j = base.B2i32(as != 0)
	k = s
	goto h
i:
	if j != 0 {
		f = h
		C = j
		goto n
	}
	au = m.G0
	u = au - 16
	m.G0 = u
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L+8)))
	m.StepsLeft = b - 1
	N = Fn8605(m, av)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto t
	}
	O = 0
u:
	m.G0 = u + 16
	m.StepsLeft = b - 1
	ay = Fn7945(m, O)
	a = m.M
	b = m.StepsLeft
	l = ay
	n = k + 12
	goto j
t:
	aw = *(*int32)(unsafe.Add(a, uint32(N+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+32)))
	O = ax
	goto u
k:
	v = 0
	aA = m.G1
	if aA == 2 {
		goto v
	}
	o = c
	w = l
	x = 1
	y = n
	z = v
	Q = v
w:
	aL = m.G1
	if aL == 2 {
		goto x
	}
	R = v
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	A = Q
A:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(R == S) != 0 {
		goto B
	}
	T = o
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a7 = m.G1
	if a7 == 1 {
		E = c
		F = l
		G = n
		H = 0
		goto a
	}
	B = U
	goto l
v:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = aF
	w = aG
	x = aH
	y = aI
	z = aJ
	Q = aK
	goto w
E:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	U = 0
	goto b
x:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	R = aR
	goto y
z:
	m.StepsLeft = b - 1
	aT = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	A = aT
	goto A
B:
	m.StepsLeft = b - 1
	aV = Fn3843(m, o, w, x, y, z, A)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto E
	}
	T = aV
	goto C
D:
	U = T
	goto b
o:
	m.StepsLeft = b - 1
	ba = Fn1544(m, c, f)
	a = m.M
	b = m.StepsLeft
	V = 1
	bb = m.G1
	if bb == V {
		E = c
		F = f
		G = C
		H = V
		goto a
	}
	D = ba
	goto p
q:
	m.StepsLeft = b - 1
	bd = Fn1545(m, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		E = D
		F = f
		G = C
		H = 2
		goto a
	}
	W = bd
	goto r
s:
	m.G0 = k + 16
	m.StepsLeft = b
	return X
}
func Fn1588(m *base.Module, l0 int32) int32 {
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
	if n == 17925172 {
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
	Fn4019(m, h, 17925172)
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
	Fn4020(m, c, 16873807)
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
func Fn1615(m *base.Module, l0 int32) int32 {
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
	k = 18664800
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
	ay = Fn9710(m, g, 1, n)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = o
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
func Fn1634(m *base.Module, l0 int32) int32 {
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
	if n == 17925240 {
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
	Fn4019(m, h, 17925240)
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
	Fn4020(m, c, 16793025)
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
func Fn1639(m *base.Module, l0 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aZ = Fn4579(m, 24)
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
	a2 = Fn4463(m, g, 8199, 24)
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
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	w = Y
	goto C
D:
	m.StepsLeft = b - 1
	a7 = Fn4462(m, w, v, 7, 24)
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
	bb = Fn4537(m, 0, 4)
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
	bq = Fn1638(m, p)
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
	bv = Fn3077(m, c, x)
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
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al
	O = al
	P = N
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn8087(m, O)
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
	b2 = Fn1638(m, p)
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
func Fn1640(m *base.Module, l0 int32) int32 {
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
	if n == 17925240 {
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
	Fn4019(m, h, 17925240)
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
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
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
	Fn4020(m, c, 16793025)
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
func Fn1732(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, E, F, i, G, H, I, d, e, o, J, K, L int32
	var N, O, P, Q, j, R, p, c, k, S, T, U, q, r, V, s int32
	var W, X, Y, Z, aa, l, ab, t, ac, f, g, ad, ae, u, af, v int32
	var ag, w, x, ah, y, z, A, ai, aj, ak, al, am, an, n, ao, ap int32
	var aq int32
	h = 0
	B = m.G1
	if B == 2 {
		goto d
	}
	d = l0
	e = l1
	o = h
e:
	J = m.G1
	if J == 2 {
		goto f
	}
	j = h
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	c = o
	k = h
i:
	S = m.G1
	T = m.G1
	if T != 0 {
		goto j
	}
	if k != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	q = base.B2i32(U&144 == 0)
k:
	if q != 0 {
		goto l
	}
	r = 1
m:
	if r != 0 {
		goto n
	}
o:
	Y = m.G1
	if Y == 0 {
		goto p
	}
a:
	aa = m.G1
	if aa != 0 {
		goto q
	}
	l = base.B2i32(e == 3082)
r:
	ab = m.G1
	if ab == 0 {
		goto s
	}
	f = e
	g = l
t:
	ad = m.G1
	if ad|g != 0 {
		goto u
	}
	x = 0
v:
	ah = m.G1
	if ah == 0 {
		goto w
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
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = G
	e = H
	o = I
	goto e
c:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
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
	j = Q
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+312))
	c = p
	k = base.B2i32(p == 0)
	goto i
j:
	q = k
	goto k
l:
	r = S
	goto m
n:
	V = m.G1
	s = 0
	if base.B2i32(V == s)|base.B2i32(j == s) != 0 {
		goto x
	}
y:
	X = m.G1
	if X == 0 {
		goto a
	}
	goto o
x:
	m.StepsLeft = b - 1
	Fn1730(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		y = e
		z = c
		A = 0
		goto c
	}
	goto y
p:
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(Z)
	goto a
q:
	l = c
	goto r
s:
	if l != 0 {
		goto b
	}
	if e&251 != 10 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)+68))
	f = t
	g = ac
	goto t
u:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	w = f
A:
	x = w
	goto v
z:
	u = 0
	m.StepsLeft = b - 1
	af = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, u, u)
	a = m.M
	b = m.StepsLeft
	v = 1
	ag = m.G1
	if ag == v {
		y = f
		z = g
		A = v
		goto c
	}
	w = af
	goto A
w:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = x
	goto b
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, c, d, t, u, T int32
	var U, V, W, X, Y, Z, o, aa, v, w, x, i, j, ab, ac, e int32
	var ad, y, ae, af, f, ag, p, q, ah, z, ai, A, B, aj, ak, r int32
	var k, s, al, am, C, an, D, l, ao, E, F, G, H, I, ap, aq int32
	var ar, as, at, au, n, av, aw, ax int32
	g = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	c = l0
	d = l1
	t = g
	u = g
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	o = g
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	x = g
	i = t
	j = u
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	e = j
k:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(o == y) != 0 {
		goto l
	}
	f = d
m:
	ag = m.G1
	if ag == 0 {
		goto n
	}
	p = f
	q = e
b:
	ah = m.G1
	if ah == 0 {
		goto o
	}
	r = c
	k = p
	s = i
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	D = k
r:
	l = D
a:
	ao = m.G1
	if ao == 0 {
		goto s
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = P
	d = Q
	t = S
	u = R
	goto e
c:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = I
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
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
	o = Z
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = base.B2i32(w == 0)
	i = v
	j = w
	goto i
j:
	if x != 0 {
		p = d
		q = j
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+40))
	e = ac
	goto k
l:
	m.StepsLeft = b - 1
	ae = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, i, 21, d)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = c
		F = d
		G = i
		H = e
		I = 0
		goto c
	}
	f = ae
	goto m
n:
	switch f {
	case 0, 12:
		p = f
		q = e
		goto b
	default:
		l = f
		goto a
	}
o:
	z = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if ai != 0 {
		l = z
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if A == 0 {
		l = z
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	r = B
	k = ak
	s = A
	goto p
q:
	m.StepsLeft = b - 1
	am = m.T0[k].(func(*base.Module, int32, int32) int32)(m, r, s)
	a = m.M
	b = m.StepsLeft
	C = 1
	an = m.G1
	if an == C {
		E = r
		F = k
		G = s
		H = q
		I = C
		goto c
	}
	D = am
	goto r
s:
	m.StepsLeft = b
	return l
}
func Fn1811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, aa, ab, ac, ad, f, ae, af, ag, ah, d, c, z, A, ai int32
	var aj, ak, al, am, an, ao, r, ap, B, s, g, aq, C, ar, k, as int32
	var l, at, D, n, au, t, e, E, F, G, H, u, I, J, K, v int32
	var L, N, av, h, O, P, o, Q, aw, R, ax, S, ay, az, w, aA int32
	var x, aB, aC, T, aD, U, p, aE, V, y, aF, W, X, aG, aH, aI int32
	var aJ, aK, aL, i, aM, aN, aO int32
	var aP, Y, q int64
	j = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	d = l0
	c = l1
	z = j
	A = j
	Y = 0
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	r = j
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	s = z
	g = A
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	o = s
	Q = j
	q = Y
l:
	aw = m.G1
	R = 0
	if Q&base.B2i32(aw == R) == R {
		goto m
	}
	x = d
n:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	U = x
p:
	p = U
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	V = g
s:
	y = V
c:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ae
	c = ah
	z = af
	A = ag
	Y = aP
	goto f
d:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = X
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = q
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 24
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
	r = ao
	goto h
i:
	B = 0
	s = base.B2i32(c == B)
	g = B
	goto j
k:
	if s != 0 {
		y = g
		goto c
	}
	C = 0
	if c&3 == C {
		e = c
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar == 0 {
		goto u
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if at == 0 {
		h = l
		goto b
	}
	D = 3
	n = c + D
	if n&D == 0 {
		e = n
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if au == 0 {
		h = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto b
	}
	e = t
a:
	E = e - 5
	F = e - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	u = F + G
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = u
		goto v
	}
	K = H
	v = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av != 0 {
		K = N
		v = v + L
		goto w
	}
	h = N
b:
	O = h - c
x:
	P = O + 1
	o = P
	Q = base.B2i32(d == C)
	q = base.I64_extend_i32_u(P)
	goto l
u:
	O = 0
	goto x
m:
	ax = m.G1
	S = 0
	if base.B2i32(ax == S)|base.B2i32(r == S) != 0 {
		goto y
	}
	w = d
z:
	aA = m.G1
	if aA == 0 {
		p = w
		goto q
	}
	x = w
	goto n
y:
	m.StepsLeft = b - 1
	ay = Fn1684(m, d, q)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		W = d
		X = 0
		goto d
	}
	w = ay
	goto z
o:
	m.StepsLeft = b - 1
	aC = Fn1669(m, q)
	a = m.M
	b = m.StepsLeft
	T = 1
	aD = m.G1
	if aD == T {
		W = x
		X = T
		goto d
	}
	U = aC
	goto p
r:
	if p == 0 {
		y = g
		goto c
	}
	if o != 0 {
		goto A
	}
B:
	V = p
	goto s
A:
	base.MemoryCopy(m, p, c, o)
	goto B
t:
	m.StepsLeft = b
	return y
}
func Fn1831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, A, B, C, D, g, E, F, G, H, e, h, p, k, I int32
	var J, K, L, N, O, P, q, Q, R, r, c, s, S, i, T, t int32
	var d, l, U, u, V, W, X, Y, n, v, Z, w, x, y, o, aa int32
	var ab, ac, ad, ae, af, ag, j, ah, ai, aj int32
	f = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	e = l0
	h = l1
	p = f
	k = f
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	q = f
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	c = p
	s = f
g:
	S = m.G1
	if S == 0 {
		goto h
	}
	d = h
	l = k
i:
	U = m.G1
	u = 0
	if base.B2i32(U == u)|base.B2i32(q == u) != 0 {
		goto j
	}
k:
	W = m.G1
	if W == 0 {
		goto l
	}
	n = d
	v = l
m:
	Z = m.G1
	if Z == 0 {
		goto n
	}
	y = n
o:
	o = y
a:
	aa = m.G1
	if aa == 0 {
		goto p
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
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = E
	h = F
	p = H
	k = G
	goto c
q:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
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
	q = P
	goto e
f:
	R = m.G0
	r = R - 16
	m.G0 = r
	c = r
	s = base.B2i32(h != 99)
	goto g
h:
	if s != 0 {
		n = h
		v = k
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+376))
	*(*int32)(unsafe.Add(a, uint32(i)+380)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = c + 12
	*(*int32)(unsafe.Add(a, uint32(i)+552)) = t
	d = i
	l = t
	goto i
j:
	m.StepsLeft = b - 1
	Fn1661(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto q
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+552)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+384))
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = Y
	goto a
n:
	w = n<<2 + e + 164
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if v == 0 {
		o = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	y = x
	goto o
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	ao = Fn1894(m, f, o, p, q, r, s, t, g, i, i, i)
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
	Fn1732(m, b, 7)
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
func Fn2019(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, c, o, p, G, H, I int32
	var J, K, L, N, i, O, q, j, d, P, Q, e, R, S, f, T int32
	var r, U, V, k, W, X, Y, Z, aa, s, t, u, ab, ac, l, ad int32
	var v, ae, af, ag, w, x, ah, ai, aj, ak, al, am, n, an, ao, ap int32
	_, _ = X, Z
	g = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	c = l0
	o = g
	p = g
d:
	G = m.G1
	if G == 2 {
		goto e
	}
	i = g
f:
	O = m.G1
	if O == 0 {
		goto g
	}
	j = o
	d = p
h:
	P = m.G1
	if P == 0 {
		goto i
	}
	e = j
j:
	R = m.G1
	if R == 0 {
		goto k
	}
	f = e
l:
	T = m.G1
	r = 0
	if base.B2i32(T == r)|base.B2i32(i == r) != 0 {
		goto m
	}
	k = f
n:
	W = m.G1
	if W == 0 {
		goto o
	}
	t = k
p:
	u = t
q:
	ab = m.G1
	if ab == 0 {
		goto r
	}
	l = u
s:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
a:
	af = m.G1
	if af == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 12
	C = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = D
	o = F
	p = E
	goto d
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 12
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
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = base.B2i32(q == 0)
	d = q
	goto h
i:
	if j != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	e = base.B2i32(Q == 0)
	goto j
k:
	if e != 0 {
		u = e
		goto q
	}
	S = *(*int32)(unsafe.Add(a, _consts[22]))
	f = S
	goto l
m:
	m.StepsLeft = b - 1
	U = m.T0[f].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		w = f
		x = 0
		goto b
	}
	k = U
	goto n
o:
	X = 18699368
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = Y - k
	Z = 18699404
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	s = aa - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = s
	t = s
	goto p
r:
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	l = ac
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	v = 1
	ae = m.G1
	if ae == v {
		w = l
		x = v
		goto b
	}
	goto a
u:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto v
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, e, p, q, r, h, c, f, i, s, D, E, j, F, G, aj int32
	var ak, H, I, al, g, J, K, k, am, t, u, v, L, an, ao, N int32
	var l, w, O, ap, aq, P, Q, x, R, S, T, y, U, ar, as, V int32
	var W, X, Y, Z, aa, ab, n, at, au, z, A, B, ac, av, aw, ad int32
	var ae, C, af, ag, o, ax, ah, d, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ int32
	ai = m.G0
	e = ai - 80
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn1852(m, r, p, h)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f == 0 {
		goto b
	}
	i = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i+f))))
	if s == D {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[25]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[25]))))
	if aj != ak {
		goto j
	}
k:
	i = i + 1
	goto h
a:
	m.G0 = e + 80
	m.StepsLeft = b
	return 0
b:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(aH)
	m.StepsLeft = b - 1
	Fn2141(m, q, 1, c+38, e+8)
	a = m.M
	b = m.StepsLeft
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ | 16
	goto a
f:
	ay = ah & 65531
	*(*uint16)(unsafe.Add(a, uint32(d)+55)) = uint16(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn2141(m, q, az+1, aA, d)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+55)))
	aC = aB | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+55)) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	*(*uint16)(unsafe.Add(a, uint32(c)+38)) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG | 16
	goto a
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H < I {
		goto l
	}
m:
	o = 0
n:
	if o == 0 {
		goto b
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(o)+55)))
	ah = ax
	d = o
	goto f
i:
	if s != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto b
	}
	j = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+55)))
	if F&3 == 2 {
		ah = F
		d = j
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if G != 0 {
		j = G
		goto o
	}
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	g = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = base.B2i32(uint32(g) < 2)
	K = al + (g^J)<<4
	k = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if h == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	t = am
	u = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == L {
		goto r
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[25]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[25]))))
	if an != ao {
		goto s
	}
t:
	N = 1
	t = t + N
	u = u + N
	goto q
d:
	ag = g + 1
	if ag != I {
		g = ag
		goto p
	}
	goto m
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P == 0 {
		goto u
	}
	Q = P
	x = f + 1
	R = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (R + Q&223) * -1640531535
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T != 0 {
		Q = T
		x = x + 1
		R = S
		goto v
	}
	y = S
w:
	U = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if U != 0 {
		goto x
	}
	W = k + 28
	X = k + 32
y:
	Y = 18699764
	Z = *(*int32)(unsafe.Add(a, uint32(W)))
	if Z == 0 {
		C = Y
		goto e
	}
	aa = X
	ab = Z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if y != at {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = au
	A = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == ac {
		goto B
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[25]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[25]))))
	if av != aw {
		goto g
	}
C:
	ad = 1
	z = z + ad
	A = A + ad
	goto A
s:
	if J != g {
		goto d
	}
	l = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	if w == O {
		goto E
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[25]))))
	if ap != aq {
		goto d
	}
F:
	l = l + 1
	goto D
r:
	if v != 0 {
		goto t
	}
	goto c
E:
	if w != 0 {
		goto F
	}
	goto c
u:
	y = 0
	goto w
x:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+24))
	as = base.I32_rem_u_s(y, ar)
	V = U + as<<3
	W = V
	X = V + 4
	goto y
e:
	af = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if af != 0 {
		o = af
		goto n
	}
	goto d
G:
	C = Y
	goto e
g:
	ae = ab - 1
	if ae != 0 {
		aa = n
		ab = ae
		goto z
	}
	goto G
B:
	if B != 0 {
		goto C
	}
	C = n
	goto e
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, w, x, y, z, A, e, B, C, D, E, F, G, c, h, i int32
	var j, k, l, H, I, J, K, L, N, O, r, P, Q, s, R, g int32
	var t, u, S, v, T, U, n, V, o, W, X, d, p, Y, Z, aa int32
	var ab, ac, ad, f, ae, af, ag int32
	q = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	c = l0
	h = l1
	i = l2
	j = l3
	k = l4
	l = q
b:
	H = m.G1
	if H == 2 {
		goto c
	}
	r = q
d:
	P = m.G1
	Q = m.G1
	if Q != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	g = s
	t = base.B2i32(s < R)
f:
	if t != 0 {
		goto g
	}
	u = 1
h:
	if u != 0 {
		goto i
	}
	o = c
j:
	W = m.G1
	if W == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 24
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = B
	h = C
	i = D
	j = E
	k = F
	l = G
	goto b
l:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 24
	m.StepsLeft = b
	return 0
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	r = O
	goto d
e:
	g = l
	t = l
	goto f
g:
	u = P
	goto h
i:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(r == v) != 0 {
		goto m
	}
	n = c
n:
	V = m.G1
	if V == 0 {
		goto o
	}
	o = n
	goto j
m:
	m.StepsLeft = b - 1
	T = Fn1858(m, c, h, i, j, k)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto l
	}
	n = T
	goto n
o:
	m.StepsLeft = b
	return n
k:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = g + 1
	X = *(*int32)(unsafe.Add(a, uint32(o)+104))
	d = X + g*20
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(p)
	m.StepsLeft = b
	return g
}
func Fn2506(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, x, y, z, A, B, g, C, D, E, F, G, e, f, n, o int32
	var p, H, I, J, K, L, N, O, q, P, Q, r, s, t, R, j int32
	var k, b, h, u, S, T, U, v, V, W, X, Y, w, l, Z, aa int32
	var ab, ac, ad, ae, af, i, ag, ah, ai int32
	_ = V
	d = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	e = l0
	f = l1
	n = d
	o = d
	p = d
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	q = d
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	j = n
	k = d
	b = o
	h = p
	u = d
g:
	S = m.G1
	if S == 0 {
		goto h
	}
i:
	U = m.G1
	v = 0
	if base.B2i32(U == v)|base.B2i32(q == v) != 0 {
		goto j
	}
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	w = h
m:
	l = w
a:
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
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 20
	B = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = C
	f = D
	n = G
	o = E
	p = F
	goto c
o:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	af = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = j
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 20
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
	Q = m.G0
	r = Q - 16
	m.G0 = r
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	j = t
	k = s
	b = r
	h = 0
	u = base.B2i32(s == R)
	goto g
h:
	if u != 0 {
		l = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T == 0 {
		l = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	goto i
j:
	m.StepsLeft = c - 1
	V = Fn2160(m, e, f)
	a = m.M
	c = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto o
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y & -1073741825
	w = 1
	goto m
n:
	m.G0 = b + 16
	m.StepsLeft = c
	return l
}
func Fn2703(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, t, aj, ak, al, d, H, I, am, an, ao int32
	var ap, aq, ar, as, h, at, J, au, i, j, av, K, aw, L, u, ax int32
	var ay, az, aA, aB, k, aC, aD, aE, aF, l, e, N, O, aG, aH, aI int32
	var aJ, aK, aL, aM, v, aN, aO, n, b, aP, aQ, o, aR, P, aS, Q int32
	var aT, aU, aV, aW, aX, R, w, aY, aZ, g, a0, S, a1, a2, T, a3 int32
	var U, a4, a5, V, a6, W, X, x, a7, a8, a9, ba, Y, Z, aa, bb int32
	var bc, bd, be, bf, bg, p, bh, bi, bj, q, bk, y, bl, z, bm, bn int32
	var ab, f, bo, A, bp, ac, r, bq, ad, br, bs, bt, B, bu, bv, bw int32
	var C, D, E, F, bx, by, bz, bA, bB, bC, G, bD, bE, bF int32
	s = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	d = l0
	H = s
	I = s
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	h = s
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	i = H
	j = I
k:
	av = m.G1
	if j != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
	z = i
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ab = z
q:
	f = ab
r:
	bo = m.G1
	if bo != 0 {
		goto s
	}
	A = base.B2i32(f == 0)
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	r = A
v:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	B = d
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = aj
	H = al
	I = ak
	goto g
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	m.StepsLeft = c
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(J)+16)))
	i = J
	j = base.B2i32(au < 0)
	goto k
l:
	K = av
	goto m
n:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(h == L) != 0 {
		goto D
	}
	y = i
E:
	bl = m.G1
	if bl == 0 {
		f = y
		goto r
	}
	z = y
	goto o
D:
	u = 0
	ax = m.G1
	if ax == 2 {
		goto F
	}
	l = d
	e = 8
	N = u
	O = u
G:
	aG = m.G1
	if aG == 2 {
		goto H
	}
	v = u
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	n = N
	b = O
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	o = l
M:
	aR = m.G1
	if o != 0 {
		goto N
	}
	P = 1
O:
	if P != 0 {
		goto P
	}
Q:
	aV = m.G1
	if aV == 0 {
		goto R
	}
d:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	w = o
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	g = n
V:
	a0 = m.G1
	if g != 0 {
		goto W
	}
	S = 1
X:
	if S != 0 {
		goto Y
	}
	V = g
Z:
	a6 = m.G1
	if a6 == 0 {
		goto aa
	}
	X = V
ab:
	x = X
ac:
	a7 = m.G1
	if a7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bk = m.G1
	if bk == 1 {
		C = d
		D = i
		E = j
		F = 0
		goto c
	}
	y = q
	goto E
F:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = aC
	e = aD
	N = aF
	O = aE
	goto G
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	q = 0
	goto a
H:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	v = aM
	goto I
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = base.B2i32(0 < e)
	b = aO
	goto K
L:
	if n != 0 {
		w = l
		goto T
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	o = base.B2i32(aQ&144 == 0)
	goto M
N:
	P = aR
	goto O
P:
	aS = m.G1
	Q = 0
	if base.B2i32(aS == Q)|base.B2i32(v == Q) != 0 {
		goto ae
	}
af:
	aU = m.G1
	if aU == 0 {
		goto d
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Y = o
		Z = n
		aa = 0
		goto e
	}
	goto af
R:
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	goto d
S:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	q = R
	goto a
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(e <= aZ)
	goto V
W:
	S = a0
	goto X
Y:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
	U = g
ah:
	a4 = m.G1
	if a4 == 0 {
		goto ai
	}
	V = U
	goto Z
ag:
	m.StepsLeft = c - 1
	a2 = Fn1726(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	T = 1
	a3 = m.G1
	if a3 == T {
		Y = w
		Z = g
		aa = T
		goto e
	}
	U = a2
	goto ah
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a5
	goto ac
aa:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = W
	goto ab
ad:
	a8 = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if x == 0 {
		goto aj
	}
	if e != 0 {
		goto ak
	}
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = ba
	goto a
aj:
	q = 0
	goto a
ak:
	base.MemoryFill(m, x, int32(0), e)
	goto al
p:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ab = bn
	goto q
s:
	A = j
	goto t
u:
	if A != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto b
	}
	r = ac
	goto v
w:
	m.StepsLeft = c - 1
	Fn1808(m, d, r)
	a = m.M
	c = m.StepsLeft
	ad = 1
	br = m.G1
	if br == ad {
		C = d
		D = f
		E = r
		F = ad
		goto c
	}
	goto x
y:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bt
	goto z
A:
	m.StepsLeft = c - 1
	Fn1787(m, B)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		C = B
		D = f
		E = r
		F = 2
		goto c
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
}
func Fn2707(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, ae, af, ag, ah, ai, u, aj, ak, al, d, H, I, am, an, ao int32
	var ap, aq, ar, as, h, at, J, au, i, j, av, K, aw, L, k, ax int32
	var ay, az, aA, aB, l, aC, aD, aE, aF, n, e, N, O, aG, aH, aI int32
	var aJ, aK, aL, aM, v, aN, aO, o, b, aP, aQ, p, aR, P, aS, Q int32
	var aT, aU, aV, aW, aX, R, w, aY, aZ, g, a0, S, a1, a2, T, a3 int32
	var U, a4, a5, V, a6, W, X, x, a7, a8, a9, ba, Y, Z, aa, bb int32
	var bc, bd, be, bf, bg, q, bh, bi, bj, r, bk, y, bl, z, bm, bn int32
	var ab, f, bo, A, bp, ac, s, bq, ad, br, bs, bt, B, bu, bv, bw int32
	var C, D, E, F, bx, by, bz, bA, bB, bC, G, bD, bE, bF int32
	t = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	d = l0
	H = t
	I = t
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	h = t
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	i = H
	j = I
k:
	av = m.G1
	if j != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
	z = i
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ab = z
q:
	f = ab
r:
	bo = m.G1
	if bo != 0 {
		goto s
	}
	A = base.B2i32(f == 0)
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	s = A
v:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	B = d
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+8))
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = aj
	H = al
	I = ak
	goto g
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	m.StepsLeft = c
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(J)+16)))
	i = J
	j = base.B2i32(au < 0)
	goto k
l:
	K = av
	goto m
n:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(h == L) != 0 {
		goto D
	}
	y = i
E:
	bl = m.G1
	if bl == 0 {
		f = y
		goto r
	}
	z = y
	goto o
D:
	k = 0
	ax = m.G1
	if ax == 2 {
		goto F
	}
	n = d
	e = k
	N = k
	O = k
G:
	aG = m.G1
	if aG == 2 {
		goto H
	}
	v = k
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	o = N
	b = O
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	p = n
M:
	aR = m.G1
	if p != 0 {
		goto N
	}
	P = 1
O:
	if P != 0 {
		goto P
	}
Q:
	aV = m.G1
	if aV == 0 {
		goto R
	}
d:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	w = p
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	g = o
V:
	a0 = m.G1
	if g != 0 {
		goto W
	}
	S = 1
X:
	if S != 0 {
		goto Y
	}
	V = g
Z:
	a6 = m.G1
	if a6 == 0 {
		goto aa
	}
	X = V
ab:
	x = X
ac:
	a7 = m.G1
	if a7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bk = m.G1
	if bk == 1 {
		C = d
		D = i
		E = j
		F = 0
		goto c
	}
	y = r
	goto E
F:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aC
	e = aD
	N = aF
	O = aE
	goto G
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	r = 0
	goto a
H:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	v = aM
	goto I
J:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = base.B2i32(0 < e)
	b = aO
	goto K
L:
	if o != 0 {
		w = n
		goto T
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	p = base.B2i32(aQ&144 == 0)
	goto M
N:
	P = aR
	goto O
P:
	aS = m.G1
	Q = 0
	if base.B2i32(aS == Q)|base.B2i32(v == Q) != 0 {
		goto ae
	}
af:
	aU = m.G1
	if aU == 0 {
		goto d
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Y = p
		Z = o
		aa = 0
		goto e
	}
	goto af
R:
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	goto d
S:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	r = R
	goto a
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(e <= aZ)
	goto V
W:
	S = a0
	goto X
Y:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
	U = g
ah:
	a4 = m.G1
	if a4 == 0 {
		goto ai
	}
	V = U
	goto Z
ag:
	m.StepsLeft = c - 1
	a2 = Fn1726(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	T = 1
	a3 = m.G1
	if a3 == T {
		Y = w
		Z = g
		aa = T
		goto e
	}
	U = a2
	goto ah
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a5
	goto ac
aa:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = W
	goto ab
ad:
	a8 = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if x == 0 {
		goto aj
	}
	if e != 0 {
		goto ak
	}
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = ba
	goto a
aj:
	r = 0
	goto a
ak:
	base.MemoryFill(m, x, int32(0), e)
	goto al
p:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ab = bn
	goto q
s:
	A = j
	goto t
u:
	if A != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac == 0 {
		goto b
	}
	s = ac
	goto v
w:
	m.StepsLeft = c - 1
	Fn1808(m, d, s)
	a = m.M
	c = m.StepsLeft
	ad = 1
	br = m.G1
	if br == ad {
		C = d
		D = f
		E = s
		F = ad
		goto c
	}
	goto x
y:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = bt
	goto z
A:
	m.StepsLeft = c - 1
	Fn1787(m, B)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		C = B
		D = f
		E = s
		F = 2
		goto c
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto b
}
func Fn2709(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1730(m, c)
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
	bt = Fn1726(m, c, e, 0)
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
	bU = Fn1797(m, y)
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
	Fn1730(m, j)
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
	Fn1725(m, L, 16779118, 0)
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
func Fn2710(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, t, aj, ak, al, d, H, I, am, an, ao int32
	var ap, aq, ar, as, h, at, J, au, i, j, av, K, aw, L, u, ax int32
	var ay, az, aA, aB, k, aC, aD, aE, aF, l, e, N, O, aG, aH, aI int32
	var aJ, aK, aL, aM, v, aN, aO, n, b, aP, aQ, o, aR, P, aS, Q int32
	var aT, aU, aV, aW, aX, R, w, aY, aZ, g, a0, S, a1, a2, T, a3 int32
	var U, a4, a5, V, a6, W, X, x, a7, a8, a9, ba, Y, Z, aa, bb int32
	var bc, bd, be, bf, bg, p, bh, bi, bj, q, bk, y, bl, z, bm, bn int32
	var ab, f, bo, A, bp, ac, r, bq, ad, br, bs, bt, B, bu, bv, bw int32
	var C, D, E, F, bx, by, bz, bA, bB, bC, G, bD, bE, bF int32
	s = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	d = l0
	H = s
	I = s
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	h = s
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	i = H
	j = I
k:
	av = m.G1
	if j != 0 {
		goto l
	}
	K = 1
m:
	if K != 0 {
		goto n
	}
	z = i
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ab = z
q:
	f = ab
r:
	bo = m.G1
	if bo != 0 {
		goto s
	}
	A = base.B2i32(f == 0)
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	r = A
v:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
	B = d
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
b:
	m.StepsLeft = c
	return
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 12
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = aj
	H = al
	I = ak
	goto g
c:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 12
	m.StepsLeft = c
	return
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(J)+16)))
	i = J
	j = base.B2i32(au < 0)
	goto k
l:
	K = av
	goto m
n:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(h == L) != 0 {
		goto D
	}
	y = i
E:
	bl = m.G1
	if bl == 0 {
		f = y
		goto r
	}
	z = y
	goto o
D:
	u = 0
	ax = m.G1
	if ax == 2 {
		goto F
	}
	l = d
	e = 16
	N = u
	O = u
G:
	aG = m.G1
	if aG == 2 {
		goto H
	}
	v = u
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	n = N
	b = O
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	o = l
M:
	aR = m.G1
	if o != 0 {
		goto N
	}
	P = 1
O:
	if P != 0 {
		goto P
	}
Q:
	aV = m.G1
	if aV == 0 {
		goto R
	}
d:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	w = o
T:
	aY = m.G1
	if aY == 0 {
		goto U
	}
	g = n
V:
	a0 = m.G1
	if g != 0 {
		goto W
	}
	S = 1
X:
	if S != 0 {
		goto Y
	}
	V = g
Z:
	a6 = m.G1
	if a6 == 0 {
		goto aa
	}
	X = V
ab:
	x = X
ac:
	a7 = m.G1
	if a7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bk = m.G1
	if bk == 1 {
		C = d
		D = i
		E = j
		F = 0
		goto c
	}
	y = q
	goto E
F:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = aC
	e = aD
	N = aF
	O = aE
	goto G
e:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Z
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	q = 0
	goto a
H:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	v = aM
	goto I
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = base.B2i32(0 < e)
	b = aO
	goto K
L:
	if n != 0 {
		w = l
		goto T
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	o = base.B2i32(aQ&144 == 0)
	goto M
N:
	P = aR
	goto O
P:
	aS = m.G1
	Q = 0
	if base.B2i32(aS == Q)|base.B2i32(v == Q) != 0 {
		goto ae
	}
af:
	aU = m.G1
	if aU == 0 {
		goto d
	}
	goto Q
ae:
	m.StepsLeft = c - 1
	Fn1730(m, b)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		Y = o
		Z = n
		aa = 0
		goto e
	}
	goto af
R:
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aW)
	goto d
S:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	q = R
	goto a
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = base.B2i32(e <= aZ)
	goto V
W:
	S = a0
	goto X
Y:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(v == 1) != 0 {
		goto ag
	}
	U = g
ah:
	a4 = m.G1
	if a4 == 0 {
		goto ai
	}
	V = U
	goto Z
ag:
	m.StepsLeft = c - 1
	a2 = Fn1726(m, b, e, 0)
	a = m.M
	c = m.StepsLeft
	T = 1
	a3 = m.G1
	if a3 == T {
		Y = w
		Z = g
		aa = T
		goto e
	}
	U = a2
	goto ah
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = a5
	goto ac
aa:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = W
	goto ab
ad:
	a8 = 32768
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	if x == 0 {
		goto aj
	}
	if e != 0 {
		goto ak
	}
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = ba
	goto a
aj:
	q = 0
	goto a
ak:
	base.MemoryFill(m, x, int32(0), e)
	goto al
p:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ab = bn
	goto q
s:
	A = j
	goto t
u:
	if A != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac == 0 {
		goto b
	}
	r = ac
	goto v
w:
	m.StepsLeft = c - 1
	Fn1808(m, d, r)
	a = m.M
	c = m.StepsLeft
	ad = 1
	br = m.G1
	if br == ad {
		C = d
		D = f
		E = r
		F = ad
		goto c
	}
	goto x
y:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = bt
	goto z
A:
	m.StepsLeft = c - 1
	Fn1787(m, B)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		C = B
		D = f
		E = r
		F = 2
		goto c
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto b
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, S, T, U, V, W, f, X, Y, Z, aa, g, j, o, w, ab int32
	var ac, ad, ae, af, ag, ah, p, ai, aj, x, b, ak, y, al, am, q int32
	var an, ao, ap, k, r, aq, ar, z, as, at, d, l, n, A, au, av int32
	var aw, B, C, ax, D, E, ay, F, az, aA, aB, aC, aD, G, H, aE int32
	var I, aF, h, s, aG, J, aH, K, aI, aJ, aK, aL, L, N, O, aM int32
	var aN, aO, aP, aQ, aR, i, aS, aT, aU int32
	var aV, t, aW, u, P float64
	var e, Q, R, aX int64
	v = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	g = l0
	j = l1
	o = l2
	w = v
	t = float64(0)
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	p = v
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	b = w
j:
	ak = m.G1
	y = 0
	if base.B2i32(ak == y)|base.B2i32(p == y) != 0 {
		goto k
	}
	q = j
l:
	an = m.G1
	if an == 0 {
		goto m
	}
	h = g
	s = q
	u = t
n:
	aG = m.G1
	if s != 0 {
		goto o
	}
	J = 1
p:
	if J != 0 {
		goto q
	}
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
c:
	aL = m.G1
	if aL == 0 {
		goto t
	}
u:
	m.StepsLeft = c
	return
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 24
	W = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*float64)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = X
	j = aa
	o = Y
	w = Z
	t = aV
	goto f
d:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = P
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 24
	m.StepsLeft = c
	return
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
	aj = m.G0
	x = aj - 48
	m.G0 = x
	b = x
	goto j
k:
	m.StepsLeft = c - 1
	al = Fn2712(m, g, j, o, b)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == 1 {
		L = g
		N = j
		P = t
		O = 0
		goto d
	}
	q = al
	goto l
m:
	if q != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ap == 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(z-10000) < 4294952583 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = as
	l = z
	n = at
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if A&1 == 0 {
		goto x
	}
w:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	au = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(au)
y:
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	h = I
	s = base.B2i32(aF&144 == 0)
	u = base.F64_div(base.F64_convert_i64_s(aX), float64(8.64e+07))
	goto n
a:
	goto y
x:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(av)
	aw = base.B2i32(d < 3)
	if d < 3 {
		goto z
	}
	B = d
A:
	C = 306001
	ax = base.I32_div_s(B*C+C, int32(10000))
	D = l - aw
	E = 100
	ay = base.I32_div_u_s(D*36525+172251900, E)
	F = (D + 4800) & 65535
	az = base.I32_div_u_s(F, E)
	aA = base.I32_div_u_s(F, int32(400))
	Q = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(n+ax+ay-az+aA+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+32))
	R = base.I64_extend_i32_s(aC*60000+aD*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(aW, float64(1000)), float64(0.5))) + Q)
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto a
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	aE = A&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(b))) = R - base.I64_extend_i32_s(G*60000)
	goto a
v:
	k = 1
	r = 2000
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if aq == 0 {
		d = k
		l = r
		n = k
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar != 24 {
		d = k
		l = r
		n = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = k
	l = r
	n = 2
	goto b
z:
	B = d + 12
	goto A
o:
	J = aG
	goto p
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(p == 1) != 0 {
		goto B
	}
C:
	goto r
B:
	m.StepsLeft = c - 1
	Fn1730(m, h)
	a = m.M
	c = m.StepsLeft
	K = 1
	aI = m.G1
	if aI == K {
		L = h
		N = s
		P = u
		O = K
		goto d
	}
	goto C
s:
	aK = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aK)
	*(*float64)(unsafe.Add(a, uint32(h))) = u
	goto c
t:
	m.G0 = b + 48
	goto u
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Y = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, p, q, i, j, k, l, n, 1310)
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
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = Fn3078(m, b, e)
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
	Fn3067(m, b, g, e, i, l)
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
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = Fn3078(m, b, e)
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
	Fn3067(m, b, g, e, i, l)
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
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, G, H, I, J, i, K, L, N, c, d, j, O, P, Q int32
	var R, S, T, U, f, V, w, W, k, X, x, l, n, o, g, Y int32
	var y, z, A, Z, aa, B, e, h, ab, ac, C, ad, p, ae, q, D int32
	var af, E, ag, ah, r, s, t, ai, aj, ak, al, am, an, u, ao, ap int32
	var aq int32
	v = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	d = l1
	j = l2
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	f = v
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	w = base.B2i32(2 <= uint32(c))
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	k = c
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	o = k
	g = d
l:
	Y = m.G1
	y = 0
	if base.B2i32(Y == y)|base.B2i32(f == y) != 0 {
		goto m
	}
n:
	aa = m.G1
	if aa != 0 {
		goto o
	}
	B = g
p:
	e = B
	h = g
b:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	p = e
r:
	ae = m.G1
	if ae == 0 {
		goto s
	}
	q = p
	D = h
t:
	af = m.G1
	if base.B2i32(af == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	ah = m.G1
	if ah == 0 {
		goto w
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
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = K
	d = L
	j = N
	goto d
a:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = t
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 4
	an = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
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
	f = U
	goto f
g:
	w = v
	goto h
i:
	if w != 0 {
		q = c
		D = d
		goto t
	}
	k = base.B2i32(c == 0)
	goto j
k:
	if k == 0 {
		goto x
	}
y:
	l = 2
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if n == l {
		e = l
		h = n
		goto b
	}
	o = l
	g = n
	goto l
x:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 2 {
		e = x
		h = d
		goto b
	}
	goto y
m:
	z = 1
	A = 0
	m.StepsLeft = b - 1
	Fn4004(m, z, 16867542, A)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == z {
		r = o
		s = g
		t = A
		goto a
	}
	goto n
o:
	B = o
	goto p
q:
	m.StepsLeft = b - 1
	ac = Fn3107(m, j, e)
	a = m.M
	b = m.StepsLeft
	C = 1
	ad = m.G1
	if ad == C {
		r = e
		s = h
		t = C
		goto a
	}
	p = ac
	goto r
s:
	m.StepsLeft = b
	return p
u:
	E = 1
	m.StepsLeft = b - 1
	Fn8601(m, q, 0, E)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == E {
		r = q
		s = D
		t = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, D, E, q, F, G, f, c, H, I, J, K, L, N int32
	var O, g, P, r, Q, s, R, S, t, u, d, h, v, T, i, U int32
	var w, V, W, k, X, e, j, Y, Z, x, aa, l, ab, ac, ad, y int32
	var ae, n, o, p, af, ag, ah, ai, aj, ak, z, al, am, an int32
	A = m.G1
	if A == 2 {
		goto b
	}
	f = l0
	c = l1
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	g = 0
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	d = f
	h = c
	v = l2
g:
	T = m.G1
	if T == 0 {
		goto h
	}
	i = h
i:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(g == w) != 0 {
		goto j
	}
	k = d
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	e = k
	j = i
m:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	l = j
o:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(g == 2) != 0 {
		goto p
	}
	y = e
q:
	ae = m.G1
	if ae == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 8
	E = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = F
	c = G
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
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = o
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 8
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
	g = O
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r&8192 != 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+12)))
	s = Q
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R&32 != 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+20)))
	t = S
v:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = s
	h = u
	v = base.B2i32(u&1 == 0)
	goto g
s:
	s = int32(uint32(r)>>15) & 127
	goto t
u:
	t = c + 12
	goto v
h:
	if v != 0 {
		e = d
		j = h
		goto m
	}
	i = h >> 1
	goto i
j:
	m.StepsLeft = b - 1
	V = Fn3251(m, i, d)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == 1 {
		n = d
		o = i
		p = 0
		goto a
	}
	k = V
	goto k
l:
	m.StepsLeft = b
	return k
n:
	m.StepsLeft = b - 1
	Z = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	x = 1
	aa = m.G1
	if aa == x {
		n = e
		o = j
		p = x
		goto a
	}
	l = Z
	goto o
p:
	m.StepsLeft = b - 1
	ac = Fn3251(m, l, e)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		n = e
		o = l
		p = 2
		goto a
	}
	y = ac
	goto q
r:
	m.StepsLeft = b
	return y
}
func Fn3373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ap, aq, ar, as, at, r, au, av, aw, ax, e, s, V, W, ay int32
	var az, aA, aB, aC, aD, aE, H, aF, aG, X, t, I, Y, aH, aI, J int32
	var Z, K, aJ, aa, ab, aK, aL, L, aM, aN, ac, aO, ad, aP, u, aQ int32
	var v, aR, aS, aT, aU, aV, o, aW, aX, aY, aZ, a0, w, x, N, y int32
	var g, a1, a2, a3, a4, a5, a6, a7, f, a8, ae, a9, ba, h, bb, bc int32
	var z, bd, O, P, be, Q, bf, bg, R, bh, d, A, bi, c, bj, bk int32
	var bl, B, bm, af, bn, bo, ag, C, p, bp, bq, br, D, bs, E, S int32
	var T, bt, bu, bv, ah, ai, aj, bw, bx, by, i, j, k, l, n, bz int32
	var bA, bB, bC, bD, bE, q, bF, bG, bH, U, ak, bI, al, bJ, am, an int32
	var ao, bK, bL, bM, bN, bO, bP, F, bQ, bR, bS int32
	G = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = l0
	s = l1
	V = l2
	W = G
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	H = G
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	t = V
	I = W
	Y = G
j:
	aH = m.G1
	if aH|I == 0 {
		goto k
	}
	K = I
l:
	aJ = m.G1
	aa = 0
	if base.B2i32(aJ == aa)|base.B2i32(H == aa) != 0 {
		goto m
	}
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	L = K
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	u = e
r:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(H == 1) != 0 {
		goto s
	}
	al = u
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = au
	s = av
	V = aw
	W = ax
	goto f
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	m.StepsLeft = b
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE
	goto h
i:
	aG = m.G0
	X = aG - 16
	m.G0 = X
	t = X
	I = base.B2i32(e <= 0)
	Y = 1
	goto j
k:
	if e != 1 {
		goto v
	}
	J = 2
	Z = Y
w:
	if Z != 0 {
		L = J
		goto p
	}
	K = J
	goto l
v:
	aI = *(*int32)(unsafe.Add(a, uint32(s+4)))
	J = aI
	Z = base.B2i32(e == 2)
	goto w
m:
	ab = 1
	m.StepsLeft = b - 1
	Fn8601(m, e, ab, 2)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == ab {
		am = e
		an = K
		ao = 0
		goto c
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aP | 4096
	u = aN
	goto r
s:
	v = 0
	aR = m.G1
	if aR == 2 {
		goto x
	}
	w = u
	x = L
	N = v
	y = v
	g = v
y:
	a1 = m.G1
	if a1 == 2 {
		goto z
	}
	f = v
A:
	a8 = m.G1
	ae = 0
	if base.B2i32(a8 == ae)|base.B2i32(f == ae) != 0 {
		goto B
	}
	h = w
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	z = N
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	P = z
G:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	R = h
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
	d = R
	A = P
d:
	bi = m.G1
	if bi != 0 {
		goto K
	}
	c = d
L:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	B = A
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	C = B
	p = g
P:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	D = c
R:
	bs = m.G1
	if bs|D == 0 {
		ah = C
		ai = D
		aj = p
		goto S
	}
	E = C
	S = D
	T = p
T:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	bv = m.G1
	if bv == 0 {
		goto W
	}
	ah = E
	ai = S
	aj = T
S:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ak = 1
	bI = m.G1
	if bI == ak {
		am = u
		an = L
		ao = ak
		goto c
	}
	al = U
	goto t
x:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w = aW
	x = a0
	N = aX
	y = aY
	g = aZ
	goto y
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	U = 0
	goto b
z:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	f = a7
	goto A
B:
	m.StepsLeft = b - 1
	a9 = Fn4282(m, w)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = w
		j = N
		k = y
		l = g
		n = 0
		goto a
	}
	h = a9
	goto C
D:
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	z = bc
	goto E
F:
	if z != 0 {
		d = h
		A = z
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn6638(m)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		d = h
		A = O
		goto d
	}
	P = O
	goto G
H:
	Q = 1
	m.StepsLeft = b - 1
	bf = Fn6697(m, h, x, Q)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == Q {
		i = h
		j = P
		k = y
		l = g
		n = Q
		goto a
	}
	R = bf
	goto I
J:
	U = R
	goto b
K:
	c = y
	goto L
M:
	m.StepsLeft = b - 1
	bk = Fn4320(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		i = d
		j = A
		k = c
		l = g
		n = 2
		goto a
	}
	B = bk
	goto N
O:
	if B != 0 {
		E = B
		S = c
		T = g
		goto T
	}
	af = c + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bn&32 != 0 {
		goto aa
	}
	ag = af
ab:
	C = c
	p = ag
	goto P
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bo
	goto ab
Q:
	m.StepsLeft = b - 1
	bq = Fn4316(m, p)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		i = d
		j = C
		k = c
		l = p
		n = 3
		goto a
	}
	D = bq
	goto R
U:
	m.StepsLeft = b - 1
	Fn5734(m, E, x)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = d
		j = E
		k = S
		l = T
		n = 4
		goto a
	}
	goto V
W:
	U = 6
	goto b
X:
	m.StepsLeft = b - 1
	Fn5735(m, d)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		i = d
		j = ah
		k = ai
		l = aj
		n = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = t + 16
	m.StepsLeft = b
	return al
}
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, e, I, J, K, L, l, f, r, s, N int32
	var O, P, Q, R, S, T, n, U, V, d, W, X, g, h, c, i int32
	var Y, t, u, Z, aa, v, ab, w, ac, ad, x, o, p, q, ae, af int32
	var y, ag, ah, ai, z, A, B, C, aj, ak, al, am, an, ao, j, ap int32
	var aq, ar int32
	_ = af
	k = 0
	D = m.G1
	if D == 2 {
		goto b
	}
	l = l0
	f = l1
	r = k
	s = k
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	n = k
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	g = l
	h = f
	c = r
	i = s
g:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(n == t) != 0 {
		goto h
	}
	v = h
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	o = g
	p = v
	q = i
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(n == 1) != 0 {
		goto l
	}
m:
	ah = m.G1
	if ah == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = I
	f = L
	r = J
	s = K
	goto c
a:
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 4
	ao = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 16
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
	n = T
	goto e
f:
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f+68)))
	g = 0
	h = X
	c = d
	i = d + 12
	goto g
h:
	u = 0
	m.StepsLeft = b - 1
	Z = Fn7475(m, h, i, u)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		z = g
		A = h
		B = i
		C = u
		goto a
	}
	v = Z
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if ac&1 != 0 {
		goto o
	}
	x = g
p:
	o = x
	p = c + 4
	q = c + 8
	goto k
o:
	ad = *(*int32)(unsafe.Add(a, uint32(w+96)))
	x = ad
	goto p
l:
	m.StepsLeft = b - 1
	af = Fn7475(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	y = 1
	ag = m.G1
	if ag == y {
		z = o
		A = p
		B = q
		C = y
		goto a
	}
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return ai
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, R, S, T, U, c, V, W, X, Y, Z, aa, d, i, j int32
	var k, D, E, ab, ac, ad, ae, af, ag, ah, r, ai, aj, F, ak, e int32
	var l, al, s, n, o, am, G, H, an, ao, ap, aq, ar, p, as, at int32
	var au, av, t, u, v, I, aw, ax, ay, az, aA, aB, aC, J, aD, aE int32
	var g, w, x, aF, K, y, aG, aH, aI, aJ, aK, aL, aM, aN, aO, q int32
	var aP, aQ, aR, aS, z, A, aT, B, aU, C, aV, aW, L, N, O, P int32
	var aX, aY, aZ, a0, a1, a2, f, a3, a4, a5 int32
	_ = aG
	h = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	d = l0
	i = l1
	j = l2
	k = h
	D = h
	E = h
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	r = h
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	e = D
	l = E
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	n = k
	o = l
k:
	am = m.G1
	G = 0
	if base.B2i32(am == G)|base.B2i32(r == G) != 0 {
		goto l
	}
m:
	z = n
	A = o
a:
	aT = m.G1
	if aT != 0 {
		goto n
	}
	B = d + 16
o:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(r == 1) != 0 {
		goto p
	}
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = V
	i = W
	j = X
	k = aa
	D = Y
	E = Z
	goto e
b:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = P
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 24
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	r = ah
	goto g
h:
	aj = m.G0
	F = aj - 16
	m.G0 = F
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	e = F
	l = base.B2i32(ak&1 == 0)
	goto i
j:
	if l != 0 {
		z = k
		A = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if s == 0 {
		z = k
		A = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	n = e + 8
	o = s
	goto k
l:
	H = 0
	an = m.G1
	if an == 2 {
		goto t
	}
	t = o
	u = 1818
	v = n
	I = H
u:
	aw = m.G1
	if aw == 2 {
		goto v
	}
	J = H
w:
	aD = m.G1
	if aD == 0 {
		goto x
	}
	w = u
	x = I
y:
	aF = m.G1
	K = 0
	if base.B2i32(aF == K)|base.B2i32(J == K) != 0 {
		goto z
	}
A:
	aI = m.G1
	if aI == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aS = m.G1
	if aS == 1 {
		L = d
		N = n
		O = o
		P = 0
		goto b
	}
	goto m
t:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 16
	ar = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = *(*int32)(unsafe.Add(a, uint32(p)+8))
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	t = as
	u = at
	v = au
	I = av
	goto u
C:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 16
	goto c
v:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	J = aC
	goto w
x:
	aE = m.G0
	g = aE - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	w = g + 8
	x = g
	goto y
z:
	y = 0
	m.StepsLeft = b - 1
	aG = Fn7479(m, t, 4158, y, w, y)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto C
	}
	goto A
B:
	m.G0 = x + 16
	goto c
n:
	B = d
	goto o
p:
	C = 1
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, B, C, 0, j)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == C {
		L = B
		N = z
		O = A
		P = C
		goto b
	}
	goto q
r:
	m.G0 = e + 16
	goto s
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, aX, aY, aZ, a0, a1, r, a2, a3, a4, a5, a6, f, c, D, E int32
	var N, a7, a8, a9, ba, bb, bc, bd, g, be, aq, O, bf, bg, bh, bi int32
	var bj, P, bk, bl, bm, s, ar, as, bn, bo, bp, bq, br, bs, bt, at int32
	var bu, bv, bw, Q, R, bx, au, av, by, bz, aw, bA, bB, bC, bD, bE int32
	var bF, bG, S, bH, bI, bJ, ax, bK, h, bL, ay, T, bM, bN, bO, bP int32
	var bQ, i, bR, bS, bT, bU, bV, bW, j, F, k, t, G, az, bX, bY int32
	var bZ, b0, b1, b2, b3, H, b4, b5, aA, aB, d, U, b6, aC, b7, u int32
	var b8, aD, aE, b9, ca, V, cb, W, cc, aF, cd, aG, ce, cf, X, cg int32
	var ch, ci, Y, Z, aa, cj, ck, cl, cm, cn, co, l, cp, cq, cr, aH int32
	var cs, ct, cu, cv, I, cw, ab, cx, cy, cz, cA, cB, ac, cC, cD, cE int32
	var v, aI, aJ, cF, cG, cH, cI, cJ, cK, cL, aK, cM, cN, cO, ad, ae int32
	var cP, aL, aM, cQ, cR, aN, cS, cT, cU, cV, cW, cX, cY, af, cZ, c0 int32
	var c1, aO, c2, ag, c3, ah, c4, c5, c6, c7, c8, n, c9, da, db, dc int32
	var dd, de, o, J, p, w, K, aP, df, dg, dh, di, dj, dk, dl, L int32
	var dm, dn, aQ, aR, e, ai, do, aS, dp, x, dq, aT, aU, dr, ds, aj int32
	var dt, ak, du, aV, dv, aW, dw, dx, al, dy, dz, dA, am, an, ao, dB int32
	var dC, dD, dE, dF, dG, q, dH, dI, dJ, dK, y, z, A, B, dL, dM int32
	var dN, dO, dP, dQ, C, dR, dS, dT int32
	ap = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	f = l0
	c = l1
	D = l2
	E = l3
	N = ap
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	g = ap
k:
	be = m.G1
	aq = 0
	if base.B2i32(be == aq)|base.B2i32(g == aq) != 0 {
		goto l
	}
	h = N
m:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 2) != 0 {
		goto p
	}
	I = f
q:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 3) != 0 {
		goto r
	}
	ag = c
s:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 20
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = a2
	c = a6
	D = a3
	E = a4
	N = a5
	goto i
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = B
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = A
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	g = bd
	goto k
l:
	O = 0
	bf = m.G1
	if bf == 2 {
		goto v
	}
	s = c
	ar = O
	as = O
w:
	bn = m.G1
	if bn == 2 {
		goto x
	}
	at = O
y:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	Q = ar
	R = as
A:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(at == au) != 0 {
		goto B
	}
	aw = s
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		y = f
		z = c
		A = N
		B = 0
		goto a
	}
	h = ax
	goto m
v:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	bl = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	s = bk
	ar = bm
	as = bl
	goto w
E:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = av
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	ax = 0
	goto d
x:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	at = bt
	goto y
z:
	m.StepsLeft = b - 1
	bv = Fn9840(m, s)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = bv
	R = bw
	goto A
B:
	av = 0
	m.StepsLeft = b - 1
	by = Fn7938(m, s, Q, R, av)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto E
	}
	aw = by
	goto C
D:
	ax = aw
	goto d
n:
	ay = 2
	T = 0
	bM = m.G1
	if bM == ay {
		goto F
	}
	j = f
	F = h
	k = D
	t = E
	G = ay
	az = T
G:
	bX = m.G1
	if bX == 2 {
		goto H
	}
	H = T
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	d = az
	U = T
K:
	b6 = m.G1
	if b6 == 0 {
		goto L
	}
	aC = U
M:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	u = k
O:
	b8 = m.G1
	aD = 0
	if base.B2i32(b8 == aD)|base.B2i32(H == aD) != 0 {
		goto P
	}
Q:
	ca = m.G1
	if ca == 0 {
		aF = u
		goto R
	}
	V = u
S:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(H == 1) != 0 {
		goto T
	}
U:
	aF = V
R:
	cd = m.G1
	if cd == 0 {
		goto V
	}
	aG = aF
W:
	ce = m.G1
	if ce == 0 {
		goto X
	}
	X = j
Y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(H == 2) != 0 {
		goto Z
	}
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
e:
	aH = 1
	cs = m.G1
	if cs == aH {
		y = f
		z = c
		A = h
		B = aH
		goto a
	}
	goto o
F:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = bR
	F = bS
	k = bT
	t = bU
	G = bV
	az = bW
	goto G
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aa
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	goto e
H:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	H = b3
	goto I
J:
	b5 = m.G0
	aA = 16
	aB = b5 - aA
	m.G0 = aB
	d = aB
	U = base.B2i32(uint32(t-aA) <= 4294967277)
	goto K
L:
	if U != 0 {
		aG = k
		goto W
	}
	aC = base.B2i32(k == 410)
	goto M
N:
	if aC != 0 {
		V = k
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	u = d + 4
	goto O
P:
	aE = 1
	m.StepsLeft = b - 1
	Fn8683(m, j, F, aE, u, G)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aE {
		Y = j
		Z = u
		aa = 0
		goto b
	}
	goto Q
T:
	W = 1
	m.StepsLeft = b - 1
	Fn8683(m, j, F, 8, W, G)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == W {
		Y = j
		Z = V
		aa = W
		goto b
	}
	goto U
V:
	m.G0 = d + 16
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	cf = *(*int32)(unsafe.Add(a, _consts[9]))
	X = cf
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, X, 16947591, d)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		Y = X
		Z = aG
		aa = 2
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	cu = Fn3433(m, f, 0, 10)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		y = f
		z = c
		A = h
		B = 2
		goto a
	}
	I = cu
	goto q
r:
	ab = 0
	cx = m.G1
	if cx == 2 {
		goto ac
	}
	v = c
	aI = ab
	aJ = ab
ad:
	cF = m.G1
	if cF == 2 {
		goto ae
	}
	aK = ab
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	ad = aI
	ae = aJ
ah:
	cP = m.G1
	aL = 0
	if base.B2i32(cP == aL)|base.B2i32(aK == aL) != 0 {
		goto ai
	}
	aN = v
aj:
	cS = m.G1
	if cS == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c2 = m.G1
	if c2 == 1 {
		y = I
		z = c
		A = h
		B = 3
		goto a
	}
	ag = aO
	goto s
ac:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	cD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	v = cC
	aI = cE
	aJ = cD
	goto ad
al:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(af))) = v
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aO = 0
	goto f
ae:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aK = cL
	goto af
ag:
	m.StepsLeft = b - 1
	cN = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, _consts[29]))
	ad = cN
	ae = cO
	goto ah
ai:
	aM = 0
	m.StepsLeft = b - 1
	cQ = Fn7938(m, v, ad, ae, aM)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto al
	}
	aN = cQ
	goto aj
ak:
	aO = aN
	goto f
t:
	ah = 0
	c4 = m.G1
	if c4 == 2 {
		goto am
	}
	o = I
	J = ag
	p = D
	w = E
	K = 1
	aP = ah
an:
	df = m.G1
	if df == 2 {
		goto ao
	}
	L = ah
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	e = aP
	ai = ah
ar:
	do = m.G1
	if do == 0 {
		goto as
	}
	aS = ai
at:
	dp = m.G1
	if dp == 0 {
		goto au
	}
	x = p
av:
	dq = m.G1
	aT = 0
	if base.B2i32(dq == aT)|base.B2i32(L == aT) != 0 {
		goto aw
	}
ax:
	ds = m.G1
	if ds == 0 {
		aV = x
		goto ay
	}
	aj = x
az:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(L == 1) != 0 {
		goto aA
	}
aB:
	aV = aj
ay:
	dv = m.G1
	if dv == 0 {
		goto aC
	}
	aW = aV
aD:
	dw = m.G1
	if dw == 0 {
		goto aE
	}
	al = o
aF:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(L == 2) != 0 {
		goto aG
	}
aH:
	dA = m.G1
	if dA == 0 {
		goto aI
	}
g:
	dK = m.G1
	if dK == 1 {
		y = I
		z = ag
		A = h
		B = 4
		goto a
	}
	goto u
am:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 24
	c8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	de = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = c9
	J = da
	p = db
	w = dc
	K = dd
	aP = de
	goto an
c:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ao
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	goto g
ao:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	L = dl
	goto ap
aq:
	dn = m.G0
	aQ = 16
	aR = dn - aQ
	m.G0 = aR
	e = aR
	ai = base.B2i32(uint32(w-aQ) <= 4294967277)
	goto ar
as:
	if ai != 0 {
		aW = p
		goto aD
	}
	aS = base.B2i32(p == 410)
	goto at
au:
	if aS != 0 {
		aj = p
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	x = e + 4
	goto av
aw:
	aU = 1
	m.StepsLeft = b - 1
	Fn8683(m, o, J, aU, x, K)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == aU {
		am = o
		an = x
		ao = 0
		goto c
	}
	goto ax
aA:
	ak = 1
	m.StepsLeft = b - 1
	Fn8683(m, o, J, 8, ak, K)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == ak {
		am = o
		an = aj
		ao = ak
		goto c
	}
	goto aB
aC:
	m.G0 = e + 16
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	dx = *(*int32)(unsafe.Add(a, _consts[9]))
	al = dx
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16947591, e)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		am = al
		an = aW
		ao = 2
		goto c
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3500(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, V, W, X, Y, Z, w, aa, ab, b, x, ac, ad, ae, af, ag int32
	var ah, ai, o, aj, y, p, e, ak, z, al, am, an, ao, A, q, ap int32
	var aq, ar, as, at, B, au, av, r, C, aw, ax, ay, az, aA, aB, aC int32
	var D, aD, d, E, aE, aF, aG, f, j, F, aH, g, G, aI, aJ, s int32
	var t, aK, H, I, aL, aM, J, aN, K, u, aO, aP, aQ, aR, aS, aT int32
	var aU, L, aV, aW, aX, i, aY, v, aZ, h, a0, a1, k, a2, N, a3 int32
	var O, a4, P, a5, Q, l, a6, R, S, T, a7, a8, a9, ba, bb, bc int32
	var U, bd, be, bf int32
	var bg float64
	n = 0
	V = m.G1
	if V == 2 {
		goto i
	}
	b = l0
	x = n
j:
	ac = m.G1
	if ac == 2 {
		goto k
	}
	o = n
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	p = n
	e = x
n:
	ak = m.G1
	if ak == 0 {
		goto o
	}
	z = p
p:
	al = m.G1
	if al == 0 {
		goto q
	}
r:
	ao = m.G1
	A = 0
	if base.B2i32(ao == A)|base.B2i32(o == A) != 0 {
		goto s
	}
	v = b
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	h = v
b:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	k = e
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	P = h
y:
	a5 = m.G1
	if a5 != 0 {
		goto z
	}
	Q = base.B2i32(P != 0)
A:
	l = Q
c:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 8
	Z = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b = aa
	x = ab
	goto j
d:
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
	m.StepsLeft = c
	return 0
k:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	o = ai
	goto l
m:
	y = 1
	p = b & y
	e = y
	goto n
o:
	if p != 0 {
		l = e
		goto c
	}
	z = base.B2i32(b == 0)
	goto p
q:
	if z != 0 {
		h = b
		goto b
	}
	if b&2 != 0 {
		h = b
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&31 == 10 {
		l = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	switch an&31 - 4 {
	case 0, 11:
		l = e
		goto c
	default:
		h = b
		goto b
	case 10:
	}
	goto r
s:
	q = 0
	ap = m.G1
	if ap == 2 {
		goto C
	}
	r = b
	C = q
D:
	aw = m.G1
	if aw == 2 {
		goto E
	}
	D = q
F:
	aD = m.G1
	if aD == 0 {
		goto G
	}
	f = r
	j = C
	F = q
H:
	aH = m.G1
	if aH == 0 {
		goto I
	}
	t = j
J:
	aK = m.G1
	H = 0
	if base.B2i32(aK == H)|base.B2i32(D == H) != 0 {
		goto K
	}
	J = f
L:
	aN = m.G1
	if aN != 0 {
		goto M
	}
	K = base.B2i32(J != 0)
N:
	u = K
e:
	aO = m.G1
	if aO == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aY = m.G1
	if aY == 1 {
		R = b
		S = e
		T = 0
		goto d
	}
	v = i
	goto t
C:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 8
	at = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	av = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = au
	C = av
	goto D
P:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 8
	i = 0
	goto a
E:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	D = aC
	goto F
G:
	d = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if d&1 != 0 {
		goto f
	}
	E = d & 2
	if d == 0 {
		goto g
	}
	if E != 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aE&31 - 4 {
	case 0:
		goto Q
	default:
	case 6:
		goto f
	case 11:
		goto R
	}
g:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	f = d
	j = aG & 32
	F = E
	goto H
R:
	aF = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = base.B2i32(aF == 1)
	goto a
Q:
	bg = *(*float64)(unsafe.Add(a, uint32(d+12)))
	i = base.F64_eq(bg, float64(0))
	goto a
f:
	i = base.B2i32(d == 1)
	goto a
I:
	if j != 0 {
		s = j
		goto h
	}
	g = 0
	if base.B2i32(F == g) == base.B2i32(f == g) {
		u = g
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	if G == aI {
		s = g
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if aJ == G {
		u = g
		goto e
	}
	s = g
h:
	t = s
	goto J
K:
	I = 1
	m.StepsLeft = c - 1
	aL = Fn8623(m, f, I)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == I {
		goto P
	}
	J = aL
	goto L
M:
	K = t
	goto N
O:
	i = u
	goto a
u:
	m.StepsLeft = c
	return v
v:
	a1 = *(*int32)(unsafe.Add(a, _consts[30]))
	k = a1
	goto w
x:
	N = 0
	m.StepsLeft = c - 1
	a3 = Fn8625(m, h, k, N, N)
	a = m.M
	c = m.StepsLeft
	O = 1
	a4 = m.G1
	if a4 == O {
		R = h
		S = k
		T = O
		goto d
	}
	P = a3
	goto y
z:
	Q = k
	goto A
B:
	m.StepsLeft = c
	return l
}
func Fn3594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, H, I, J, K, L, h, N, O, P, c, e, v, Q, R, S int32
	var T, U, V, W, i, X, Y, j, w, Z, aa, ab, f, d, ac, x int32
	var ad, y, ae, af, k, ag, l, z, ah, n, ai, aj, ak, al, am, an int32
	var o, ao, ap, aq, g, p, q, ar, as, at, au, av, aw, ax, r, ay int32
	var A, az, aA, aB, B, aC, aD, C, aE, aF, aG, aH, aI, aJ, s, aK int32
	var aL, aM, D, aN, E, F, G, aO, aP, aQ, aR, aS, aT, t, aU, aV int32
	var aW int32
	_ = aB
	u = 0
	H = m.G1
	if H == 2 {
		goto d
	}
	c = l0
	e = l1
	v = u
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	i = u
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	f = e
	d = v
i:
	ac = m.G1
	if d != 0 {
		goto j
	}
	x = 1
k:
	if x != 0 {
		goto l
	}
	l = d
m:
	z = 1
	ah = m.G1
	if ah != 0 {
		goto n
	}
	n = f<<(uint(z)%32) | z
o:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	m.StepsLeft = b
	return
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = N
	e = P
	v = O
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = G
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 12
	m.StepsLeft = b
	return
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	i = W
	goto g
h:
	if e == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+68)))
	j = Y & 16777215
	if 126 < uint32(j) {
		goto s
	}
	w = j
t:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z&-532676609 | w<<22
	m.StepsLeft = b
	return
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa | 532676608
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	f = j
	d = ab
	goto i
r:
	w = 0
	goto t
j:
	x = ac
	goto k
l:
	ad = m.G1
	y = 0
	if base.B2i32(ad == y)|base.B2i32(i == y) != 0 {
		goto u
	}
	k = d
v:
	ag = m.G1
	if ag == 0 {
		goto w
	}
x:
	l = k
	goto m
u:
	m.StepsLeft = b - 1
	ae = Fn7939(m, 16862160, 8)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		E = f
		F = d
		G = 0
		goto b
	}
	k = ae
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[33])) = k
	goto x
n:
	n = f
	goto o
p:
	aj = m.G1
	if aj == 2 {
		goto y
	}
	g = c
	p = l
	q = n
z:
	ar = m.G1
	if ar == 2 {
		goto A
	}
	r = 0
B:
	ay = m.G1
	A = 0
	if base.B2i32(ay == A)|base.B2i32(r == A) != 0 {
		goto C
	}
D:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	aD = m.G1
	if aD == 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = 1
	aN = m.G1
	if aN == D {
		E = n
		F = l
		G = D
		goto b
	}
	goto q
y:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 12
	an = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = ao
	p = ap
	q = aq
	goto z
c:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = C
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	goto a
A:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = ax
	goto B
C:
	m.StepsLeft = b - 1
	Fn8498(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		C = 0
		goto c
	}
	goto D
E:
	m.StepsLeft = b - 1
	aB = Fn8501(m, g, p, q)
	a = m.M
	b = m.StepsLeft
	B = 1
	aC = m.G1
	if aC == B {
		C = B
		goto c
	}
	goto F
	goto a
}
func Fn3629(m *base.Module, l0 int32) int32 {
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
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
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
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	if Y != 0 {
		l = Y
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	if ag != 0 {
		z = ag
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn9086(m, A, o, k)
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
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[19]))
	B = bN
	goto S
T:
	m.StepsLeft = b - 1
	bP = Fn3063(m, B, r)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[34]))
	C = b3
	goto x
y:
	av = 0
	b5 = m.G1
	if b5 == 2 {
		goto X
	}
	D = C
	E = 1918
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
	co = Fn7479(m, D, 4158, I, G, I)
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
	cC = *(*int32)(unsafe.Add(a, _consts[28]))
	if cC == 0 {
		goto ah
	}
ai:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
ah:
	v = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn3637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, z, A, B, C, n, D, E, o, p, F, G, H, I, J int32
	var K, L, q, N, O, r, e, s, t, P, Q, f, g, d, c, R int32
	var S, h, u, T, i, v, j, U, w, V, W, k, X, Y, Z, aa int32
	var ab, ac, ad, x, ae, af, ag int32
	l = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	o = l0
	p = l
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	q = l
f:
	N = m.G1
	if N == 0 {
		goto g
	}
	d = o
	c = p
h:
	R = m.G1
	if R == 0 {
		goto i
	}
	j = d
j:
	U = m.G1
	w = 0
	if base.B2i32(U == w)|base.B2i32(q == w) != 0 {
		goto k
	}
l:
	W = m.G1
	if W == 0 {
		goto m
	}
	k = j
a:
	X = m.G1
	if X == 0 {
		goto n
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
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = E
	goto d
o:
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 4
	ad = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 8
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
	q = L
	goto f
g:
	O = m.G0
	r = O - 16
	m.G0 = r
	e = *(*int32)(unsafe.Add(a, _consts[36]))
	if e != 0 {
		g = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	if s < 0 {
		g = e
		goto b
	}
	t = s & 16777215
	P = *(*int32)(unsafe.Add(a, _consts[38]))
	if t < P {
		goto p
	}
	f = 0
q:
	*(*int32)(unsafe.Add(a, _consts[36])) = f
	g = f
b:
	d = g
	c = r
	goto h
p:
	Q = *(*int32)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[39])))
	f = Q
	goto q
i:
	if d == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+68)))
	h = S & 16777215
	u = base.B2i32(255 < uint32(h))
	if u == 0 {
		goto s
	}
	v = u
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	j = v
	goto j
r:
	k = 2
	goto a
s:
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	i = Fn3087(m, T, h)
	a = m.M
	b = m.StepsLeft
	if i != 2 {
		k = i
		goto a
	}
	v = i
	goto t
k:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, c)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == 1 {
		goto o
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bp = Fn5901(m, g)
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
	bv = Fn3062(m, 0)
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
	bz = Fn3062(m, c)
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
	bC = Fn4952(m, j, 0, c)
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
	bF = Fn8782(m, i, 3169, as, as, 2029, A)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	N = bJ
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, N, 16864607, 0)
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
	cg = Fn4463(m, az, 20506, 16)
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
	G = 1997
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
	cQ = Fn6413(m, G, Y, aF, -1)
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
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = aG
	ae = v + 8
	af = aG
	goto aH
aI:
	m.StepsLeft = b - 1
	cU = Fn8784(m, 4743, ae, ad, af)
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
	Fn8601(m, ag, 0, aM)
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
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, a8, a9, ba, bb, x, bc, bd, be, bf, I, d, J, K, bg, bh int32
	var bi, bj, bk, bl, bm, g, bn, ah, e, bo, bp, bq, br, bs, l, bt int32
	var bu, bv, bw, bx, L, N, ai, aj, ak, by, bz, bA, bB, bC, bD, bE int32
	var O, bF, bG, al, P, Q, bH, am, an, ao, ap, h, R, S, T, aq int32
	var bI, ar, bJ, U, as, y, V, W, n, X, bK, at, au, bL, bM, z int32
	var bN, A, bO, av, bP, aw, bQ, ax, ay, bR, bS, bT, bU, bV, bW, o int32
	var bX, bY, bZ, az, b0, Y, b1, b2, p, aA, b3, aB, b4, b5, b6, b7 int32
	var b8, b9, ca, aC, cb, cc, cd, ce, cf, cg, ch, aD, ci, cj, ck, aE int32
	var f, cl, aF, cm, aG, cn, co, aH, aI, cp, cq, cr, cs, ct, cu, aJ int32
	var cv, cw, cx, cy, cz, Z, aK, cA, q, cB, aL, cC, cD, cE, cF, cG int32
	var aM, cH, cI, B, i, cJ, cK, cL, cM, cN, cO, cP, aN, cQ, aO, cR int32
	var cS, aP, cT, cU, cV, cW, cX, cY, cZ, aQ, c0, c1, c2, c3, c4, aR int32
	var c5, c6, c7, c8, c9, da, db, aS, dc, dd, de, df, dg, dh, di, aT int32
	var dj, dk, aU, aV, aa, dl, aW, dm, dn, do, dp, dq, dr, ds, aX, dt int32
	var du, dv, dw, dx, dy, dz, aY, dA, C, dB, dC, dD, dE, dF, ab, dG int32
	var dH, dI, c, aZ, a0, dJ, dK, dL, dM, dN, dO, dP, r, dQ, a1, dR int32
	var dS, s, j, a2, dT, a3, dU, a4, dV, dW, k, dX, ac, dY, ad, ae int32
	var t, dZ, d0, a5, d1, D, d2, d3, d4, u, d5, af, a6, d6, d7, d8 int32
	var d9, E, F, G, ea, eb, ec, ed, ee, ef, ag, eg, eh, ei, ej, ek int32
	var v, w, el, em, en, eo, ep, eq, H, er, es, et int32
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	I = l0
	d = l1
	J = l2
	K = l3
k:
	bg = m.G1
	if bg == 2 {
		goto l
	}
	g = 0
m:
	bn = m.G1
	ah = 0
	if base.B2i32(bn == ah)|base.B2i32(g == ah) != 0 {
		goto n
	}
	Y = I
o:
	b1 = m.G1
	b2 = m.G1
	if b2 != 0 {
		goto p
	}
	p = base.B2i32(Y&-3 == 0)
q:
	if p != 0 {
		goto r
	}
	aA = 1
s:
	if aA != 0 {
		goto t
	}
	aY = p
u:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 4) != 0 {
		goto v
	}
w:
	ek = m.G1
	if ek == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	I = bc
	d = bd
	J = be
	K = bf
	goto k
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = w
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = K
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	m.StepsLeft = b
	return 0
l:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto m
n:
	e = 0
	bo = m.G1
	if bo == 2 {
		goto y
	}
	L = J
	N = K
	ai = e
	aj = e
	ak = e
z:
	by = m.G1
	if by == 2 {
		goto A
	}
	O = e
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	ap = e
	h = ai
	R = aj
	S = e
	T = ak
	aq = e
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	X = h
F:
	bK = m.G1
	at = 0
	if base.B2i32(bK == at)|base.B2i32(O == at) != 0 {
		goto G
	}
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	z = X
J:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(O == 1) != 0 {
		goto K
	}
	aw = z
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b0 = m.G1
	if b0 == 1 {
		v = I
		w = 0
		goto a
	}
	Y = az
	goto o
y:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	L = bt
	N = bu
	ai = bv
	aj = bx
	ak = bw
	goto z
i:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ay
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	az = 0
	goto h
A:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	O = bE
	goto B
C:
	bG = m.G0
	al = 16
	P = bG - al
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	bH = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	am = *(*int32)(unsafe.Add(a, uint32(bH+al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = an & 2147418113
	ap = base.B2i32(ao == 858980353)
	h = am
	R = Q
	S = ao
	T = P
	aq = an
	goto D
E:
	if ap != 0 {
		n = h
		goto c
	}
	if S == 1145307137 {
		n = h
		goto c
	}
	if aq&2 == 0 {
		goto N
	}
	y = h
	V = S
O:
	if V == 858980353 {
		n = y
		goto c
	}
	if V == 1145307137 {
		n = y
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(y-4)))
	if W != 0 {
		z = W
		goto J
	}
	n = W
c:
	X = n
	goto F
N:
	ar = h
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	U = bJ & -4
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as&2 == 0 {
		ar = U
		goto P
	}
	y = U
	V = as & 2147418113
	goto O
G:
	au = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, au)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ax = X
		ay = au
		goto i
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	A = 0
	m.StepsLeft = b - 1
	bO = Fn8776(m, R, z, L, N, A, A, A, A)
	a = m.M
	b = m.StepsLeft
	av = 1
	bP = m.G1
	if bP == av {
		ax = z
		ay = av
		goto i
	}
	aw = bO
	goto L
M:
	m.G0 = T + 16
	az = aw
	goto h
p:
	p = Y
	goto q
r:
	aA = b1
	goto s
t:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	q = p
R:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
V:
	dz = m.G1
	if dz == 0 {
		goto W
	}
	aY = q
	goto u
Q:
	aB = 0
	b4 = m.G1
	if b4 == 2 {
		goto X
	}
	aC = aB
Y:
	cb = m.G1
	if cb == 2 {
		goto Z
	}
	aD = aB
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	aE = d
	f = aC
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
ae:
	cm = m.G1
	aG = 0
	if base.B2i32(cm == aG)|base.B2i32(aD == aG) != 0 {
		goto af
	}
	aH = f
ag:
	aI = aH
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = 1
	cA = m.G1
	if cA == aK {
		v = p
		w = aK
		goto a
	}
	q = Z
	goto R
X:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aC = ca
	goto Y
aj:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aJ
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = f
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aJ
	Z = 0
	goto f
Z:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aD = ch
	goto aa
ab:
	cj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aE = ck & 4
	f = cj
	goto ac
ad:
	if aE != 0 {
		aI = f
		goto ah
	}
	if !(uint32(f) <= 1073741823) {
		goto ae
	}
	aF = 1
	Z = f<<(uint(aF)%32) | aF
	goto f
af:
	m.StepsLeft = b - 1
	cn = Fn3268(m, f)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto aj
	}
	aH = cn
	goto ag
ai:
	Z = aI
	goto f
S:
	aL = 0
	cC = m.G1
	if cC == 2 {
		goto ak
	}
	B = d
	i = q
al:
	cJ = m.G1
	if cJ == 2 {
		goto am
	}
	aN = aL
an:
	cQ = m.G1
	if cQ == 0 {
		goto ao
	}
	aO = aL
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
ar:
	cS = m.G1
	aP = 0
	if base.B2i32(cS == aP)|base.B2i32(aN == aP) != 0 {
		goto as
	}
d:
	c3 = m.G1
	if c3 == 1 {
		v = q
		w = 2
		goto a
	}
	goto T
ak:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	cI = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	B = cH
	i = cI
	goto al
at:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = i
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	goto d
am:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aN = cP
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(B+4))) = i
	aO = base.B2i32(i == 0)
	goto ap
aq:
	if aO != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4467(m, B, i)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto at
	}
	goto d
U:
	aR = 0
	c5 = m.G1
	if c5 == 2 {
		goto au
	}
	aS = aR
av:
	dc = m.G1
	if dc == 2 {
		goto aw
	}
	aT = aR
ax:
	dj = m.G1
	if dj == 0 {
		goto ay
	}
	aa = aS
az:
	dl = m.G1
	aW = 0
	if base.B2i32(dl == aW)|base.B2i32(aT == aW) != 0 {
		goto aA
	}
aB:
	dn = m.G1
	if dn == 0 {
		goto aC
	}
aD:
	dy = m.G1
	if dy == 1 {
		v = q
		w = 3
		goto a
	}
	goto V
au:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aS = db
	goto av
aE:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + aX
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aa
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + aX
	goto aD
aw:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aT = di
	goto ax
ay:
	dk = m.G0
	aU = dk - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	aa = aV
	goto az
aA:
	m.StepsLeft = b - 1
	Fn8856(m, aa, 2)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = 0
	dB = m.G1
	if dB == 2 {
		goto aF
	}
	c = d
	aZ = C
	a0 = C
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	r = C
aI:
	dQ = m.G1
	if dQ != 0 {
		goto aJ
	}
	a1 = c + 12
	dR = *(*int32)(unsafe.Add(a, uint32(a1)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = dR
	j = a1
	a2 = base.B2i32(dS&4 == 0)
aK:
	dT = m.G1
	a3 = 0
	if a2&base.B2i32(dT == a3) == a3 {
		goto aL
	}
	ac = s
aM:
	dY = m.G1
	if dY == 0 {
		goto aN
	}
	ae = ac
	t = j
aO:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(r == 1) != 0 {
		goto aP
	}
	D = ae
aQ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(r == 2) != 0 {
		goto aR
	}
	u = D
aS:
	d5 = m.G1
	if d5 == 0 {
		goto aT
	}
aU:
	af = u
	a6 = t
aV:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(r == 3) != 0 {
		goto aW
	}
b:
	d8 = m.G1
	if d8 == 0 {
		goto aX
	}
g:
	ej = m.G1
	if ej == 1 {
		v = aY
		w = 4
		goto a
	}
	goto w
aF:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(ab)))
	dH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c = dG
	aZ = dH
	a0 = dI
	goto aG
e:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = G
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = F
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	goto g
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	r = dP
	goto aI
aJ:
	s = aZ
	j = a0
	a2 = C
	goto aK
aL:
	dU = m.G1
	a4 = 0
	if base.B2i32(dU == a4)|base.B2i32(r == a4) != 0 {
		goto aY
	}
	k = s
aZ:
	dX = m.G1
	if dX == 0 {
		goto a0
	}
	ac = k
	goto aM
aY:
	m.StepsLeft = b - 1
	dV = Fn5935(m, s)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		E = s
		F = j
		G = 0
		goto e
	}
	k = dV
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k == 0 {
		goto b
	}
	if k&3 == 0 {
		af = k
		a6 = j
		goto aV
	}
	goto b
aN:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto g
	}
	ae = ad
	t = c + 12
	goto aO
aP:
	m.StepsLeft = b - 1
	d0 = Fn3268(m, -1)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	d1 = m.G1
	if d1 == a5 {
		E = ae
		F = t
		G = a5
		goto e
	}
	D = d0
	goto aQ
aR:
	m.StepsLeft = b - 1
	d3 = Fn5935(m, D)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		E = D
		F = t
		G = 2
		goto e
	}
	u = d3
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto b
	}
	if u&3 != 0 {
		goto b
	}
	goto aU
aW:
	m.StepsLeft = b - 1
	Fn4467(m, c, af)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		E = af
		F = a6
		G = 3
		goto e
	}
	goto b
aX:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 | 262144
	goto g
x:
	m.StepsLeft = b
	return 2
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, bi, bj, bk, bl, O, bm, bn, bo, l, f, g, bp, bq, br, bs int32
	var bt, bu, bv, n, bw, bx, aw, P, by, bz, bA, bB, bC, v, bD, bE int32
	var bF, bG, e, w, ax, Q, bH, bI, bJ, bK, bL, bM, bN, R, bO, bP int32
	var x, bQ, ay, bR, bS, c, bT, S, bU, bV, az, bW, bX, aA, bY, aB int32
	var aC, aD, bZ, b0, b1, b2, b3, b4, y, b5, b6, b7, T, b8, o, b9 int32
	var aE, U, ca, h, cb, cc, cd, ce, cf, z, cg, ch, ci, cj, V, aF int32
	var aG, aH, ck, cl, cm, cn, co, cp, cq, W, cr, cs, aI, A, X, ct int32
	var aJ, aK, aL, i, j, aM, Y, B, aN, cu, aO, cv, Z, aP, C, p int32
	var aa, ab, q, r, ac, ad, cw, aQ, aR, cx, cy, D, aS, cz, ae, cA int32
	var E, af, cB, cC, aT, cD, aU, aV, aW, cE, cF, cG, cH, cI, cJ, F int32
	var cK, cL, cM, aX, aY, cN, aZ, cO, a0, G, cP, cQ, H, cR, cS, cT int32
	var cU, ag, ah, cV, d, cW, cX, cY, cZ, c0, s, c1, c2, c3, c4, c5 int32
	var ai, aj, a1, a2, a3, c6, c7, c8, c9, da, db, dc, ak, dd, de, a4 int32
	var al, am, df, a5, a6, a7, a8, k, an, ao, ap, a9, dg, ba, dh, aq int32
	var bb, I, ar, as, t, at, di, bc, bd, dj, dk, au, dl, J, dm, be int32
	var dn, do, bf, bg, dp, dq, dr, ds, dt, du, u, dv, dw, dx, dy, dz int32
	var K, L, N, dA, dB, dC, dD, dE, dF, av, dG, dH, dI int32
	_, _ = cS, dm
	bh = m.G1
	if bh == 2 {
		goto l
	}
	l = l0
	f = l2
	g = l3
m:
	bp = m.G1
	if bp == 2 {
		goto n
	}
	n = 0
o:
	bw = m.G1
	if bw == 0 {
		goto p
	}
q:
	bx = m.G1
	aw = 0
	if base.B2i32(bx == aw)|base.B2i32(n == aw) != 0 {
		goto r
	}
	o = g
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	U = l
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	aZ = U
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	a0 = aZ
	G = o
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	H = a0
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 2) != 0 {
		goto B
	}
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	ag = H
	ah = G
f:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 3) != 0 {
		goto E
	}
F:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l = bm
	f = bo
	g = bn
	goto m
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = N
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = L
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	m.StepsLeft = b
	return 0
n:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	n = bv
	goto o
p:
	switch f {
	case 0:
		ag = l
		ah = g
		goto f
	case 1:
		a0 = l
		G = g
		goto y
	default:
	}
	goto q
r:
	P = 0
	by = m.G1
	if by == 2 {
		goto H
	}
	e = f
	w = g
	ax = P
	Q = P
I:
	bH = m.G1
	if bH == 2 {
		goto J
	}
	R = P
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	x = ax
M:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(R == ay) != 0 {
		goto N
	}
	c = x
O:
	bT = m.G1
	if bT != 0 {
		goto P
	}
	S = base.B2i32(e <= 0)
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
S:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(R == 1) != 0 {
		goto T
	}
U:
	bX = m.G1
	if bX == 0 {
		goto V
	}
d:
	bY = m.G1
	if bY == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		K = l
		L = g
		N = 0
		goto a
	}
	o = T
	goto s
H:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = bD
	w = bG
	ax = bE
	Q = bF
	goto I
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	T = 0
	goto e
J:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	R = bN
	goto K
L:
	bP = *(*int32)(unsafe.Add(a, _consts[19]))
	x = bP
	goto M
N:
	m.StepsLeft = b - 1
	bR = Fn3063(m, x, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aB = x
		aC = Q
		aD = 0
		goto g
	}
	c = bR
	goto O
P:
	S = Q
	goto Q
R:
	if S != 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn3067(m, c, 0, e, w, c)
	a = m.M
	b = m.StepsLeft
	az = 1
	bW = m.G1
	if bW == az {
		aB = c
		aC = S
		aD = az
		goto g
	}
	goto U
V:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA&-4161537 | e<<15
	T = c
	goto e
W:
	T = c
	goto e
t:
	aE = base.B2i32(f < 2)
	if f < 2 {
		ag = aE
		ah = o
		goto f
	}
	U = aE
	goto u
v:
	h = 0
	cb = m.G1
	if cb == 2 {
		goto X
	}
	V = o
	aF = h
	aG = h
	aH = h
Y:
	ck = m.G1
	if ck == 2 {
		goto Z
	}
	W = h
aa:
	cr = m.G1
	if cr == 0 {
		goto ab
	}
	i = V
	j = aF
	aM = h
	Y = aG
	B = aH
	aN = h
ac:
	cu = m.G1
	if cu == 0 {
		goto ad
	}
	ac = i
	ad = j
ae:
	cw = m.G1
	aQ = 0
	if base.B2i32(cw == aQ)|base.B2i32(W == aQ) != 0 {
		goto af
	}
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	D = ac
	aS = ad
ai:
	cz = m.G1
	if cz != 0 {
		goto aj
	}
	ae = B + 12
ak:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(W == 1) != 0 {
		goto al
	}
	aT = D
am:
	cD = m.G1
	if cD == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = 1
	cN = m.G1
	if cN == aY {
		K = U
		L = o
		N = aY
		goto a
	}
	aZ = aX
	goto w
X:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	V = cg
	aF = ch
	aG = cj
	aH = ci
	goto Y
i:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aW
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aU
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Y
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	aX = 0
	goto h
Z:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	W = cq
	goto aa
ab:
	cs = m.G0
	aI = 16
	A = cs - aI
	m.G0 = A
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = V
	ct = *(*int32)(unsafe.Add(a, uint32(X+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ct+aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = aK & 2147418113
	i = aJ
	j = aL
	aM = base.B2i32(aL == 858980353)
	Y = X
	B = A
	aN = aK
	goto ac
ad:
	if aM != 0 {
		q = i
		r = j
		goto b
	}
	if j == 1145307137 {
		q = i
		r = j
		goto b
	}
	if aN&2 == 0 {
		goto ao
	}
	C = i
	p = j
ap:
	if p == 858980353 {
		q = C
		r = p
		goto b
	}
	aa = base.B2i32(p == 1145307137)
	if p == 1145307137 {
		q = C
		r = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C-4)))
	if ab != 0 {
		D = ab
		aS = aa
		goto ai
	}
	q = ab
	r = aa
b:
	ac = q
	ad = r
	goto ae
ao:
	aO = i
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	Z = cv & -4
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aP&2 == 0 {
		aO = Z
		goto aq
	}
	C = Z
	p = aP & 2147418113
	goto ap
af:
	aR = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, aR)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aU = ac
		aV = ad
		aW = aR
		goto i
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ae = aS
	goto ak
al:
	E = 1
	af = 0
	m.StepsLeft = b - 1
	cB = Fn8776(m, Y, D, E, ae, af, af, af, E)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == E {
		aU = D
		aV = ae
		aW = E
		goto i
	}
	aT = cB
	goto am
an:
	m.G0 = B + 16
	aX = aT
	goto h
x:
	m.StepsLeft = b
	return 2
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = cQ
	goto A
B:
	m.StepsLeft = b - 1
	cS = Fn8777(m, H)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		K = H
		L = G
		N = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return 2
E:
	d = 0
	cW = m.G1
	if cW == 2 {
		goto ar
	}
	ai = d
	aj = d
	a1 = d
	a2 = d
	a3 = d
as:
	c6 = m.G1
	if c6 == 2 {
		goto at
	}
	ak = d
au:
	dd = m.G1
	if dd == 0 {
		goto av
	}
	a8 = d
	k = a1
	an = a2
	ao = d
	ap = a3
	a9 = d
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	at = k
ay:
	di = m.G1
	bc = 0
	if base.B2i32(di == bc)|base.B2i32(ak == bc) != 0 {
		goto az
	}
aA:
	dk = m.G1
	if dk == 0 {
		goto aB
	}
	au = at
aC:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ak == 1) != 0 {
		goto aD
	}
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dy = m.G1
	if dy == 1 {
		K = ag
		L = ah
		N = 3
		goto a
	}
	goto F
ar:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 20
	c0 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ai = c1
	aj = c2
	a1 = c3
	a2 = c5
	a3 = c4
	goto as
k:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bg
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = an
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 20
	goto j
at:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	ak = dc
	goto au
av:
	de = m.G0
	a4 = 16
	al = de - a4
	m.G0 = al
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	df = *(*int32)(unsafe.Add(a, uint32(am+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(df+a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = a6 & 2147418113
	a8 = base.B2i32(a7 == 858980353)
	k = a5
	an = am
	ao = a7
	ap = al
	a9 = a6
	goto aw
ax:
	if a8 != 0 {
		t = k
		goto c
	}
	if ao == 1145307137 {
		t = k
		goto c
	}
	if a9&2 == 0 {
		goto aG
	}
	I = k
	ar = ao
aH:
	if ar == 858980353 {
		t = I
		goto c
	}
	if ar == 1145307137 {
		t = I
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(I-4)))
	if as != 0 {
		au = as
		goto aC
	}
	t = as
c:
	at = t
	goto ay
aG:
	ba = k
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ba-4)))
	aq = dh & -4
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bb&2 == 0 {
		ba = aq
		goto aI
	}
	I = aq
	ar = bb & 2147418113
	goto aH
az:
	bd = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bd)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bf = at
		bg = bd
		goto k
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	J = 0
	m.StepsLeft = b - 1
	dm = Fn8776(m, an, au, ai, aj, J, J, J, J)
	a = m.M
	b = m.StepsLeft
	be = 1
	dn = m.G1
	if dn == be {
		bf = au
		bg = be
		goto k
	}
	goto aE
aF:
	m.G0 = ap + 16
	goto j
G:
	m.StepsLeft = b
	return 2
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, D, E, F, G, c, H, I, J, K, L, i, j, q, r int32
	var s, N, O, P, Q, R, S, T, k, U, V, t, l, u, W, X int32
	var Y, v, Z, d, n, o, aa, ab, f, ac, w, x, ad, ae, g, af int32
	var y, ag, p, ah, ai, z, aj, A, B, ak, al, am, an, ao, ap, e int32
	var aq, ar, as int32
	h = 0
	C = m.G1
	if C == 2 {
		goto b
	}
	i = l0
	j = l1
	q = l2
	r = h
	s = h
c:
	N = m.G1
	if N == 2 {
		goto d
	}
	k = h
e:
	U = m.G1
	if U == 0 {
		goto f
	}
	d = q
	n = r
	o = s
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	f = i
i:
	ac = m.G1
	w = 0
	if base.B2i32(ac == w)|base.B2i32(k == w) != 0 {
		goto j
	}
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	g = f
m:
	af = m.G1
	if af == 0 {
		goto n
	}
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	z = g
q:
	aj = m.G1
	if aj == 0 {
		goto r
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
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = H
	j = I
	q = J
	r = L
	s = K
	goto c
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 20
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
	k = T
	goto e
f:
	V = m.G0
	t = 16
	l = V - t
	m.G0 = l
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	W = *(*int32)(unsafe.Add(a, uint32(u+8)))
	m.StepsLeft = b - 1
	X = Fn8587(m, W)
	a = m.M
	b = m.StepsLeft
	m.G0 = l + t
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41])))
	d = Z
	n = v + 49372
	o = X
	goto g
h:
	if d != 0 {
		g = i
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, _consts[43]))
	f = ab
	goto i
j:
	x = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16831253, x)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		A = f
		B = x
		goto a
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = y
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	goto o
p:
	p = 1
	m.StepsLeft = b - 1
	ah = Fn3802(m, d, g, j, o, 0, p)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == p {
		A = g
		B = p
		goto a
	}
	z = ah
	goto q
r:
	m.StepsLeft = b
	return z
}
func Fn3840(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, w, x, y, z, A, g, B, C, D, b, o, p, E, F, G int32
	var H, I, J, K, q, L, r, h, e, s, N, O, P, Q, i, f int32
	var R, t, S, T, j, U, u, k, V, W, X, Y, l, Z, aa, v int32
	var ab, ac, ad, ae, af, ag, n, ah, ai, aj int32
	d = 0
	w = m.G1
	if w == 2 {
		goto b
	}
	b = l0
	o = d
	p = d
c:
	E = m.G1
	if E == 2 {
		goto d
	}
	q = d
e:
	L = m.G1
	if L == 0 {
		goto f
	}
	h = o
	e = p
	s = d
g:
	N = m.G1
	if N == 0 {
		goto h
	}
	i = h
	f = e
i:
	R = m.G1
	t = 0
	if base.B2i32(R == t)|base.B2i32(q == t) != 0 {
		goto j
	}
	j = f
k:
	U = m.G1
	if U != 0 {
		goto l
	}
	u = i + j + 114992
m:
	k = u
a:
	V = m.G1
	if V == 0 {
		goto n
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
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = B
	o = D
	p = C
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
	n = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 12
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
	q = K
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(b+96)))
	h = r
	e = 114992
	s = base.B2i32(r == 0)
	goto g
h:
	if s != 0 {
		k = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if O == 0 {
		k = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+108)))
	i = P<<3 + 16
	f = Q
	goto i
j:
	m.StepsLeft = c - 1
	S = Fn4503(m, f)
	a = m.M
	c = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto o
	}
	j = S
	goto k
l:
	u = j
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if W != 0 {
		goto p
	}
	l = 49368
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if Z != 0 {
		goto r
	}
	v = l
s:
	m.StepsLeft = c
	return v + k
p:
	X = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = (X+Y)<<2 + 49368
	goto q
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b+44)))
	v = l + aa<<2
	goto s
}
func Fn3848(m *base.Module, l0 int32) int32 {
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
	if n == 17966032 {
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
	Fn4019(m, h, 17966032)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w+48)))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16823649)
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
func Fn3849(m *base.Module, l0 int32) int32 {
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
	if n == 17966032 {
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
	Fn4019(m, h, 17966032)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w+52)))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16823649)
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
func Fn3850(m *base.Module, l0 int32) int32 {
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
	if n == 17966032 {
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
	Fn4019(m, h, 17966032)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w+56)))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16823649)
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
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	ak = *(*int32)(unsafe.Add(a, uint32(z+8)))
	m.StepsLeft = b - 1
	al = Fn8588(m, ak)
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
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(A+8)))
	m.StepsLeft = b - 1
	B = Fn8605(m, ao)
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
	ar = Fn7945(m, j)
	a = m.M
	b = m.StepsLeft
	C = ar
t:
	as = m.G0
	D = 16
	v = as - D
	m.G0 = v
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	at = *(*int32)(unsafe.Add(a, uint32(E+8)))
	m.StepsLeft = b - 1
	au = Fn8587(m, at)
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
	aw = Fn3843(m, f, k, G, l, 2167, n)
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
	aA = Fn3927(m, f, 2168, o)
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
func Fn3918(m *base.Module, l0 int32) int32 {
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
	if n == 17966032 {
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
	Fn4019(m, h, 17966032)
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
	Fn4020(m, c, 16823649)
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
func Fn3956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, H, I, J, K, e, L, N, O, P, c, n, o, u, Q int32
	var R, S, T, U, V, W, p, X, Y, v, d, w, Z, aa, ab, f int32
	var ac, x, y, ad, ae, g, af, ag, z, ah, ai, aj, ak, al, h, am int32
	var an, ao, ap, q, r, i, A, aq, ar, as, at, au, av, aw, B, ax int32
	var ay, s, t, az, C, aA, aB, aC, aD, aE, aF, aG, aH, aI, j, aJ int32
	var aK, aL, D, aM, aN, E, F, aO, aP, aQ, aR, aS, aT, k, aU, aV int32
	var aW int32
	_ = aA
	l = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	c = l0
	n = l1
	o = l2
	u = l
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	p = l
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	d = u
	w = l
j:
	Z = m.G1
	if Z == 0 {
		goto k
	}
	f = c
l:
	ac = m.G1
	x = 0
	if base.B2i32(ac == x)|base.B2i32(p == x) != 0 {
		goto m
	}
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	g = f
a:
	af = m.G1
	if af == 0 {
		goto p
	}
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = L
	n = N
	o = O
	u = P
	goto f
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = F
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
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
	p = W
	goto h
i:
	Y = m.G0
	v = Y - 16
	m.G0 = v
	d = v
	w = base.B2i32(c&255 == 14)
	goto j
k:
	if w != 0 {
		g = c
		goto a
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&31 == 20 {
		g = c
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, _consts[45]))
	f = ab
	goto l
m:
	y = 0
	m.StepsLeft = b - 1
	Fn3993(m, f, 16897130, y)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		E = f
		F = y
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	goto q
r:
	z = 0
	ah = m.G1
	if ah == 2 {
		goto u
	}
	q = o
	r = 16994176
	i = d
	A = z
v:
	aq = m.G1
	if aq == 2 {
		goto w
	}
	B = z
x:
	ax = m.G1
	if ax == 0 {
		goto y
	}
	t = A
z:
	az = m.G1
	C = 0
	if base.B2i32(az == C)|base.B2i32(B == C) != 0 {
		goto A
	}
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = 1
	aM = m.G1
	if aM == D {
		E = g
		F = D
		goto b
	}
	goto s
u:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = am
	r = an
	i = ao
	A = ap
	goto v
D:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	goto d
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
	s = ay - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	t = s
	goto z
A:
	m.StepsLeft = b - 1
	aA = Fn7440(m, q, r, i)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto D
	}
	goto B
C:
	m.G0 = t + 16
	goto d
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return 0
}
func Fn3977(m *base.Module, l0 int32) int32 {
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
	if n == 17966328 {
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
	Fn4019(m, h, 17966328)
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
	Fn4020(m, c, 16778307)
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
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, d, V, W, X, Y, Z, g, h, i, e int32
	var x, aa, ab, ac, ad, ae, af, ag, n, ah, ai, y, z, aj, A, B int32
	var C, D, ak, o, al, c, E, am, an, F, G, ao, ap, p, aq, ar int32
	var as, q, r, s, at, au, av, aw, ax, ay, j, az, aA, aB, aC, t int32
	var u, v, w, aD, aE, aF, aG, aH, aI, aJ, aK, H, I, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, k, aU, aV, aW, J, aX, aY, K, L, N int32
	var O, P, aZ, a0, a1, a2, a3, a4, f, a5, a6, a7 int32
	_ = aL
	l = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	g = l0
	h = l1
	i = l2
	e = l3
	x = l
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	n = l
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	c = x
	E = l
j:
	am = m.G1
	if am == 0 {
		goto k
	}
l:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(n == F) != 0 {
		goto m
	}
	p = e
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	q = g
	r = h
	s = i
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
a:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = V
	h = W
	i = X
	e = Y
	x = Z
	goto f
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	n = ag
	goto h
i:
	ai = m.G0
	y = 16
	z = ai - y
	m.G0 = z
	aj = m.G0
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	if A != 0 {
		o = A
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj-y)+12)) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if D == C {
		o = C
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D+12)))
	o = ak
c:
	al = *(*int32)(unsafe.Add(a, uint32(o+312)))
	c = z
	E = base.B2i32(al == 2)
	goto j
k:
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto l
m:
	G = 0
	m.StepsLeft = b - 1
	ao = Fn4000(m, G, g, h, i, e)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		K = g
		L = h
		N = i
		O = e
		P = G
		goto b
	}
	p = ao
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	q = as
	r = c + 12
	s = ar
	goto p
q:
	au = m.G1
	if au == 2 {
		goto t
	}
	t = s
	u = q
	v = 1
	w = r
u:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto v
	}
	H = 0
w:
	if base.B2i32(aD == 0)|base.B2i32(H == 0) != 0 {
		goto x
	}
y:
	aN = m.G1
	if aN == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aX = m.G1
	if aX == J {
		K = q
		L = r
		N = s
		O = p
		P = J
		goto b
	}
	goto a
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = az
	u = aA
	v = aB
	w = aC
	goto u
z:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	goto d
v:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto w
x:
	I = 1
	m.StepsLeft = b - 1
	aL = Fn8649(m, t, u, v, w, I)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == I {
		goto z
	}
	goto y
r:
	m.G0 = c + 16
	goto s
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, d, V, W, X, Y, Z, g, h, i, e int32
	var x, aa, ab, ac, ad, ae, af, ag, n, ah, ai, y, z, aj, A, B int32
	var C, D, ak, o, al, c, E, am, an, F, G, ao, ap, p, aq, ar int32
	var as, q, r, s, at, au, av, aw, ax, ay, j, az, aA, aB, aC, t int32
	var u, v, w, aD, aE, aF, aG, aH, aI, aJ, aK, H, I, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, k, aU, aV, aW, J, aX, aY, K, L, N int32
	var O, P, aZ, a0, a1, a2, a3, a4, f, a5, a6, a7 int32
	_ = aL
	l = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	g = l0
	h = l1
	i = l2
	e = l3
	x = l
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	n = l
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	c = x
	E = l
j:
	am = m.G1
	if am == 0 {
		goto k
	}
l:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(n == F) != 0 {
		goto m
	}
	p = e
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	q = g
	r = h
	s = i
p:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
a:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = V
	h = W
	i = X
	e = Y
	x = Z
	goto f
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = P
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	n = ag
	goto h
i:
	ai = m.G0
	y = 16
	z = ai - y
	m.G0 = z
	aj = m.G0
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	if A != 0 {
		o = A
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj-y)+12)) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if D == C {
		o = C
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D+12)))
	o = ak
c:
	al = *(*int32)(unsafe.Add(a, uint32(o+312)))
	c = z
	E = base.B2i32(al&-3 == 0)
	goto j
k:
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto l
m:
	G = 0
	m.StepsLeft = b - 1
	ao = Fn4000(m, G, g, h, i, e)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		K = g
		L = h
		N = i
		O = e
		P = G
		goto b
	}
	p = ao
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	q = as
	r = c + 12
	s = ar
	goto p
q:
	au = m.G1
	if au == 2 {
		goto t
	}
	t = s
	u = q
	v = 1
	w = r
u:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto v
	}
	H = 0
w:
	if base.B2i32(aD == 0)|base.B2i32(H == 0) != 0 {
		goto x
	}
y:
	aN = m.G1
	if aN == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = 1
	aX = m.G1
	if aX == J {
		K = q
		L = r
		N = s
		O = p
		P = J
		goto b
	}
	goto a
t:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = az
	u = aA
	v = aB
	w = aC
	goto u
z:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	goto d
v:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	H = aK
	goto w
x:
	I = 1
	m.StepsLeft = b - 1
	aL = Fn8649(m, t, u, v, w, I)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == I {
		goto z
	}
	goto y
r:
	m.G0 = c + 16
	goto s
}
func Fn4177(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, am, an, ao, ap, aq, L, ar, as, d, N, at, au, av, aw, ax int32
	var ay, az, e, aA, aB, f, aC, O, aD, P, aE, aF, y, aG, n, aH int32
	var aI, aJ, aK, aL, aM, Q, aN, aO, o, z, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, R, aX, aY, S, aZ, a0, a1, a2, a3, a4, a5, T, a6, a7 int32
	var a8, U, V, a9, g, ba, bb, h, W, bc, c, bd, be, bf, bg, bh int32
	var i, bi, bj, bk, bl, bm, X, Y, Z, A, p, bn, bo, bp, bq, br int32
	var bs, bt, q, bu, bv, aa, bw, bx, j, r, s, by, ab, bz, ac, bA int32
	var bB, B, bC, t, bD, ad, u, bE, bF, ae, bG, k, bH, af, ag, C int32
	var D, bI, bJ, bK, ah, bL, ai, bM, E, F, G, H, bN, bO, bP, bQ int32
	var bR, bS, l, bT, bU, bV, aj, bW, I, bX, J, bY, bZ, b0, ak, b1 int32
	var v, w, x, b2, b3, b4, b5, b6, b7, al, b8, b9, ca int32
	K = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	d = l0
	N = K
f:
	at = m.G1
	if at == 2 {
		goto g
	}
	e = K
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	f = N
j:
	aC = m.G1
	if f != 0 {
		goto k
	}
	O = 1
l:
	if O != 0 {
		goto m
	}
	n = f
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	g = n
p:
	ba = m.G1
	bb = m.G1
	if bb != 0 {
		goto q
	}
	h = base.B2i32(g != 2)
r:
	if h != 0 {
		goto s
	}
	W = 1
t:
	if W != 0 {
		goto u
	}
	J = h
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
	ak = J
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 8
	aq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	as = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d = ar
	N = as
	goto f
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = x
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = w
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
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
	e = az
	goto h
i:
	aB = *(*int32)(unsafe.Add(a, _consts[46]))
	f = aB
	goto j
k:
	O = aC
	goto l
m:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(e == P) != 0 {
		goto z
	}
	y = f
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
C:
	n = y
	goto n
z:
	m.StepsLeft = b - 1
	aE = Fn7939(m, 16912519, 15)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		v = d
		w = f
		x = 0
		goto a
	}
	y = aE
	goto A
B:
	*(*int32)(unsafe.Add(a, _consts[46])) = y
	goto C
o:
	aI = m.G1
	if aI == 2 {
		goto D
	}
	o = d
	z = n
E:
	aP = m.G1
	aQ = m.G1
	if aQ == 2 {
		goto F
	}
	R = 0
G:
	if base.B2i32(aP == 0)|base.B2i32(R == 0) != 0 {
		goto H
	}
	S = o
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = 1
	a9 = m.G1
	if a9 == V {
		v = d
		w = n
		x = V
		goto a
	}
	g = U
	goto p
D:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	o = aN
	z = aO
	goto E
K:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = z
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	U = 0
	goto c
F:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	R = aW
	goto G
H:
	m.StepsLeft = b - 1
	aX = Fn8485(m, o, z, 2)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	S = aX
	goto I
J:
	U = S
	goto c
q:
	h = d
	goto r
s:
	W = ba
	goto t
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
	I = h
M:
	bX = m.G1
	if bX == 0 {
		goto N
	}
	J = I
	goto v
L:
	c = 0
	bd = m.G1
	if bd == 2 {
		goto O
	}
	X = c
	Y = c
	Z = c
	A = c
	p = c
P:
	bn = m.G1
	if bn == 2 {
		goto Q
	}
	q = c
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	j = X
	r = Y
	s = Z
T:
	by = m.G1
	if r != 0 {
		goto U
	}
	ab = 1
V:
	if ab != 0 {
		goto W
	}
	t = j
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	u = r
Z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto aa
	}
	k = t
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
	C = u
	D = p
ad:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(q == 2) != 0 {
		goto ae
	}
	ah = A
af:
	bL = m.G1
	if bL == 0 {
		goto ag
	}
ah:
	ai = k
ai:
	bM = m.G1
	if bM == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bW = m.G1
	if bW == 1 {
		v = h
		w = g
		x = 2
		goto a
	}
	I = aj
	goto M
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	X = bi
	Y = bj
	Z = bk
	A = bm
	p = bl
	goto P
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = H
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	aj = 0
	goto d
Q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	q = bt
	goto R
S:
	bv = m.G0
	aa = bv - 16
	m.G0 = aa
	bw = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bx = Fn4579(m, 24)
	a = m.M
	b = m.StepsLeft
	j = bw
	r = base.B2i32(bx == 0)
	s = aa
	goto T
U:
	ab = by
	goto V
W:
	bz = m.G1
	ac = 0
	if base.B2i32(bz == ac)|base.B2i32(q == ac) != 0 {
		goto ak
	}
	B = j
al:
	bC = m.G1
	if bC == 0 {
		ai = B
		goto ai
	}
	t = B
	goto X
ak:
	m.StepsLeft = b - 1
	bA = Fn4463(m, j, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		E = j
		F = r
		G = p
		H = 0
		goto b
	}
	B = bA
	goto al
Y:
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ad
	u = ad
	goto Z
aa:
	m.StepsLeft = b - 1
	bF = Fn4462(m, u, t, 7, 24)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bG = m.G1
	if bG == ae {
		E = t
		F = u
		G = p
		H = ae
		goto b
	}
	k = bF
	goto ab
ac:
	af = k + 20
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = k + 12
	*(*int64)(unsafe.Add(a, uint32(ag))) = 0
	C = af
	D = ag
	goto ad
ae:
	m.StepsLeft = b - 1
	bJ = Fn4537(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		E = k
		F = C
		G = D
		H = 2
		goto b
	}
	ah = bJ
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	goto ah
aj:
	m.G0 = s + 16
	aj = ai
	goto d
N:
	m.StepsLeft = b
	return I
w:
	m.StepsLeft = b - 1
	bZ = Fn4786(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		v = J
		w = g
		x = 3
		goto a
	}
	ak = bZ
	goto x
y:
	m.StepsLeft = b
	return ak
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, l, K, L, N, c, e, w, O, P, Q, R int32
	var S, T, U, f, V, g, W, h, n, X, i, x, y, j, o, Y int32
	var z, Z, aa, A, p, d, ab, ac, k, ad, ae, B, af, q, ag, r int32
	var C, ah, D, E, ai, aj, s, t, u, ak, al, am, an, ao, ap, v int32
	var aq, ar, as int32
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	e = l1
	w = l2
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	f = 0
f:
	V = m.G1
	if V != 0 {
		goto g
	}
	g = base.B2i32(uint32(c-3) <= 4294967293)
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	h = c
	n = g
j:
	X = m.G1
	if X == 0 {
		goto k
	}
	j = h
	o = n
l:
	Y = m.G1
	z = 0
	if base.B2i32(Y == z)|base.B2i32(f == z) != 0 {
		goto m
	}
	A = o
n:
	p = j
	d = A
b:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	k = p
p:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	q = k
r:
	ag = m.G1
	if ag == 0 {
		goto s
	}
	r = q
	C = d
t:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
v:
	aj = m.G1
	if aj == 0 {
		goto w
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
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c = K
	e = L
	w = N
	goto d
a:
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 4
	ap = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 12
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
	f = U
	goto f
g:
	g = w
	goto h
i:
	if g != 0 {
		r = c
		C = g
		goto t
	}
	h = base.B2i32(uint32(c) < 2)
	n = 1
	goto j
k:
	if h != 0 {
		p = h
		d = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = 0
	y = base.B2i32(i&1 == x)
	if y != x {
		j = i
		o = y
		goto l
	}
	p = i
	d = i >> 1
	goto b
m:
	m.StepsLeft = b - 1
	Z = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		s = j
		t = o
		u = 0
		goto a
	}
	A = Z
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	k = ac
	goto p
q:
	m.StepsLeft = b - 1
	ae = Fn4314(m, k, d)
	a = m.M
	b = m.StepsLeft
	B = 1
	af = m.G1
	if af == B {
		s = k
		t = d
		u = B
		goto a
	}
	q = ae
	goto r
s:
	m.StepsLeft = b
	return q
u:
	D = 1
	E = 2
	m.StepsLeft = b - 1
	Fn8601(m, r, D, E)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == D {
		s = r
		t = C
		u = E
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, R, S, T, U, p, V, W, q, r, X, Y, Z, aa, ab int32
	var ac, ad, s, ae, af, i, j, t, k, u, ag, e, ah, f, ai, aj int32
	var v, ak, al, am, an, w, ao, x, ap, y, z, d, l, A, aq, B int32
	var ar, C, D, as, at, au, av, aw, E, ax, ay, g, F, az, aA, aB int32
	var aC, aD, aE, aF, G, aG, aH, h, aI, H, n, aJ, aK, c, aL, I int32
	var aM, J, aN, aO, aP, aQ, aR, aS, K, aT, aU, aV, L, aW, N, O int32
	var aX, aY, aZ, a0, a1, a2, a3, P, a4, a5, a6 int32
	o = 0
	Q = m.G1
	if Q == 2 {
		goto c
	}
	q = l0
	r = o
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	s = o
f:
	ae = m.G1
	if ae != 0 {
		goto g
	}
	af = m.G0
	i = af - 16
	m.G0 = i
	j = 0
	t = *(*int32)(unsafe.Add(a, _consts[28]))
	if t == j {
		goto h
	}
	e = t
i:
	if e != 0 {
		goto j
	}
k:
	f = e
a:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if ai == 1 {
		goto l
	}
m:
	if f == 0 {
		goto n
	}
	w = f + 328
o:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ao
p:
	y = x
q:
	z = *(*int32)(unsafe.Add(a, uint32(y+712)))
	d = z
	l = i
	A = base.B2i32(1073741823 < uint32(z))
r:
	aq = m.G1
	if A|aq == 0 {
		goto s
	}
	ar = m.G1
	C = 0
	if base.B2i32(ar == C)|base.B2i32(s == C) != 0 {
		goto t
	}
	N = d
u:
	O = N
v:
	aX = m.G1
	if aX == 0 {
		goto w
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
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = V
	r = W
	goto d
x:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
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
	s = ad
	goto f
g:
	d = q
	l = r
	A = l1
	goto r
y:
	ap = *(*int32)(unsafe.Add(a, uint32(e+328)))
	y = ap
	goto q
h:
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	if k == 0 {
		f = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if u == 0 {
		f = j
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u+12)))
	e = ag
	goto i
j:
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	if ah == 0 {
		goto y
	}
	goto k
l:
	aj = *(*int32)(unsafe.Add(a, _consts[35]))
	v = aj + 616
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak != 0 {
		w = v
		goto o
	}
	goto m
n:
	al = *(*int32)(unsafe.Add(a, _consts[35]))
	am = *(*int32)(unsafe.Add(a, uint32(al+32)))
	an = *(*int32)(unsafe.Add(a, uint32(am+328)))
	x = an
	goto p
s:
	B = 1
	O = d<<(uint(B)%32) | B
	goto v
t:
	D = 0
	as = m.G1
	if as == 2 {
		goto z
	}
	g = d
	F = D
A:
	az = m.G1
	if az == 2 {
		goto B
	}
	G = D
C:
	aG = m.G1
	if aG == 0 {
		goto D
	}
	h = F
E:
	aI = m.G1
	H = 0
	if base.B2i32(aI == H)|base.B2i32(G == H) != 0 {
		goto F
	}
	c = h
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = m.G1
	if aW == 1 {
		goto x
	}
	N = L
	goto u
z:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 8
	aw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	ay = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = ax
	F = ay
	goto A
I:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 8
	L = 0
	goto b
B:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	G = aF
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	h = aH
	goto E
F:
	n = 1
	m.StepsLeft = b - 1
	aJ = Fn3252(m, h, n, n)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == n {
		goto I
	}
	c = aJ
	goto G
H:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&16384 != 0 {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	J = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = J
	L = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = I&-16744449 | 32768
	J = g
	goto K
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return O
}
func Fn4636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, x, y, z, A, B, d, C, D, E, F, e, k, f, l, G int32
	var H, I, J, K, L, N, g, O, s, P, Q, h, R, S, c, T int32
	var t, U, V, u, W, n, X, i, Y, Z, v, w, aa, ab, ac, ad int32
	var o, p, q, ae, af, ag, ah, ai, aj, j, ak, al, am int32
	r = 0
	x = m.G1
	if x == 2 {
		goto b
	}
	e = l0
	k = l1
	f = l2
	l = r
c:
	G = m.G1
	if G == 2 {
		goto d
	}
	g = r
e:
	O = m.G1
	s = 0
	if base.B2i32(O == s)|base.B2i32(g == s) != 0 {
		goto f
	}
	h = l
g:
	R = m.G1
	if R == 0 {
		goto h
	}
	c = e
i:
	T = m.G1
	if c != 0 {
		goto j
	}
	t = 1
k:
	if t != 0 {
		goto l
	}
	i = c
m:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto n
	}
	v = base.B2i32(i != h)
o:
	if v != 0 {
		goto p
	}
	w = 1
q:
	if w != 0 {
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
b:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 16
	B = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = C
	k = F
	f = D
	l = E
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 16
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
	g = N
	goto e
f:
	m.StepsLeft = b - 1
	P = Fn7932(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		o = e
		p = l
		q = 0
		goto a
	}
	h = P
	goto g
h:
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	c = S
	goto i
j:
	t = T
	goto k
l:
	U = m.G1
	if base.B2i32(U == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	n = c
v:
	X = m.G1
	if X == 0 {
		goto w
	}
x:
	i = n
	goto m
u:
	m.StepsLeft = b - 1
	V = Fn7939(m, 16852467, 22)
	a = m.M
	b = m.StepsLeft
	u = 1
	W = m.G1
	if W == u {
		o = c
		p = h
		q = u
		goto a
	}
	n = V
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[49])) = n
	goto x
n:
	v = i
	goto o
p:
	w = Y
	goto q
r:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	ac = m.G1
	if ac == 0 {
		goto A
	}
B:
	goto s
y:
	m.StepsLeft = b - 1
	Fn4497(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		o = i
		p = h
		q = 2
		goto a
	}
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(f+12))) = uint8(base.B2i32(k&-3 != 0))
	goto B
t:
	m.StepsLeft = b
	return 0
}
func Fn4679(m *base.Module, l0 int32) {
	f := m.StepsLeft
	a := m.M
	var l, i, n, o, C, b, p, q, r, j, D, c, s, d, t, E int32
	var k, u, F, e, v, g, G, w, x, h, H, y, z, I, A, J int32
	var B, K int32
	var L, N int64
	l = l0 & -65536
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	n = i + 2108
	L = *(*int64)(unsafe.Add(a, uint32(i+8)))
	o = 4
	C = *(*int32)(unsafe.Add(a, uint32(i+o)))
	b = base.I32_wrap_i64(int64(uint64(L*base.I64_extend_i32_u(l0-C)) >> 48))
	p = 2
	q = int32(uint32(b) >> (uint(p) % 32))
	r = n + q&16376
	j = n + (q|o)&16380
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	c = 1
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = int32(uint32(D)>>(uint(b)%32))<<(uint(c)%32)&p | int32(uint32(s)>>(uint(b)%32))&c + c
	t = base.I32_rotl(int32(-2), b)
	*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(d&c<<(uint(b)%32)) | int64(s&t))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = int32(int64(E&t) | int64(int32(uint32(d)>>(uint(c)%32))&c<<(uint(b)%32)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k&256 != 0 {
		goto b
	}
	if d == 3 {
		goto c
	}
	x = k & -289
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
a:
	if d == 3 {
		goto e
	}
f:
	m.StepsLeft = f
	return
b:
	if d == 3 {
		goto g
	}
	u = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	v = e&-33 | u
	if v == e {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = base.B2i32(e == g)
	if e == g {
		goto j
	}
	w = g
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if G == 0 {
		e = g
		goto i
	}
	goto a
g:
	u = 32
	goto h
j:
	w = v
	goto k
c:
	x = k | 32
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int64)(unsafe.Add(a, uint32(h+8)))
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = base.I32_wrap_i64(int64(uint64(N*base.I64_extend_i32_u(l0-H)) >> 48))
	z = h + int32(uint32(y)>>3)&8188 + 572
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(I) | int64(A<<(uint(y)%32)))
	J = *(*int32)(unsafe.Add(a, uint32(h+36)))
	B = J + 804
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = K + A
	goto f
}
func Fn4743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ap, aq, ar, as, at, k, au, av, aw, ax, l, e, E, F, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, aG, G, n, o, aH, H, p, aI int32
	var aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, g, q, r, I, J int32
	var K, aT, aU, aV, aW, aX, aY, aZ, y, a0, a1, s, L, N, a2, a3 int32
	var a4, t, j, z, a5, O, P, a6, a7, c, a8, a9, Q, h, A, u int32
	var B, ba, R, S, T, U, bb, V, W, X, Y, Z, bc, aa, bd, be int32
	var ab, ac, ad, ae, af, bf, bg, bh, bi, bj, bk, i, bl, bm, bn, ag int32
	var bo, d, bp, ah, ai, bq, br, aj, C, D, bs, bt, ak, bu, bv, bw int32
	var bx, al, am, an, ao, by, bz, bA, bB, bC, bD, v, bE, bF, bG int32
	_ = bt
	w = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	l = l0
	e = l1
	E = w
	F = w
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	x = w
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	n = E
	o = F
k:
	aH = m.G1
	H = 0
	if base.B2i32(aH == H)|base.B2i32(x == H) != 0 {
		goto l
	}
	d = l
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ai = n
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	C = ai
	D = o
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 1) != 0 {
		goto r
	}
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
b:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = au
	e = ax
	E = av
	F = aw
	goto g
c:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ao
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = an
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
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
	x = aE
	goto i
j:
	aG = base.B2i32(uint32(e) < 5)
	if uint32(e) < 5 {
		goto v
	}
	G = 40
w:
	n = G
	o = aG
	goto k
v:
	G = e<<3 + 20
	goto w
l:
	p = 0
	aI = m.G1
	if aI == 2 {
		goto x
	}
	g = l
	q = 8
	r = n
	I = p
	J = p
	K = p
y:
	aT = m.G1
	if aT == 2 {
		goto z
	}
	y = p
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	t = I
	j = J
	z = K
C:
	a5 = m.G1
	O = 0
	if base.B2i32(a5 == O)|base.B2i32(y == O) != 0 {
		goto D
	}
	c = r
E:
	a8 = m.G1
	a9 = m.G1
	if a9 != 0 {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c&3 != 0 {
		A = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h&31 != 26 {
		A = h
		goto a
	}
	if h&127002 == 53274 {
		A = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h & -131078
	S = h
	T = Q
	U = j
G:
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	V = S
	W = T
	X = U
	Y = base.B2i32(bb&64 == 0)
H:
	if Y != 0 {
		goto I
	}
	Z = 1
J:
	if Z != 0 {
		goto K
	}
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bo = m.G1
	if bo == 1 {
		al = l
		am = n
		an = o
		ao = 0
		goto c
	}
	d = ag
	goto m
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aN
	q = aS
	r = aO
	I = aP
	J = aQ
	K = aR
	goto y
e:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = af
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	ag = 0
	goto d
z:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	y = aZ
	goto A
B:
	a1 = m.G0
	s = a1 - 16
	m.G0 = s
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = L
	N = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+N)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+328)))
	t = s
	j = a4
	z = s + N
	goto C
D:
	P = 1
	m.StepsLeft = b - 1
	a6 = Fn4460(m, j, g, q, P, r, z)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == P {
		ab = g
		ac = q
		ad = r
		ae = j
		af = 0
		goto e
	}
	c = a6
	goto E
F:
	V = g
	W = q
	X = j
	Y = g
	goto H
a:
	u = int32(uint32(Q-12) >> 2)
	B = 127
	ba = base.B2i32(uint32(u) < uint32(B))
	if uint32(u) < uint32(B) {
		goto N
	}
	R = B
O:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R<<19 | 1610612736
	S = A
	T = u
	U = ba
	goto G
N:
	R = u
	goto O
I:
	Z = a8
	goto J
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(y == 1) != 0 {
		goto P
	}
Q:
	goto L
P:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bd = m.G1
	if bd == aa {
		ab = V
		ac = W
		ad = c
		ae = X
		af = aa
		goto e
	}
	goto Q
M:
	m.G0 = t + 16
	ag = c
	goto d
n:
	ah = d + 12
	*(*int64)(unsafe.Add(a, uint32(ah))) = 2
	ai = ah
	goto o
p:
	if o != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br&16777216 != 0 {
		goto R
	}
	aj = 17968704
S:
	C = aj
	D = d + 16
	goto q
R:
	aj = 17968592
	goto S
r:
	m.StepsLeft = b - 1
	bt = Fn7450(m, D, C, e)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bu = m.G1
	if bu == ak {
		al = d
		am = C
		an = D
		ao = ak
		goto c
	}
	goto s
t:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bw | 32768
	goto b
u:
	m.StepsLeft = b
	return d
}
func Fn4817(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, F, G, H, I, f, J, K, L, N, c, p, q, r, O int32
	var P, Q, R, S, T, U, s, V, W, i, t, X, j, Y, u, v int32
	var w, x, k, g, d, Z, l, aa, y, ab, ac, ad, z, n, ae, A int32
	var B, C, D, o, af, ag, ah, ai, aj, ak, h, al, am, an int32
	e = 0
	E = m.G1
	if E == 2 {
		goto a
	}
	c = l0
	p = e
	q = e
	r = e
b:
	O = m.G1
	if O == 2 {
		goto c
	}
	s = e
d:
	V = m.G1
	if V == 0 {
		goto e
	}
	k = p
	g = q
	d = r
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	l = k
h:
	aa = m.G1
	y = 0
	if base.B2i32(aa == y)|base.B2i32(s == y) != 0 {
		goto i
	}
j:
	ac = m.G1
	if ac == 0 {
		goto k
	}
	z = g
l:
	n = z
m:
	ae = m.G1
	if ae == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = J
	p = K
	q = N
	r = L
	goto b
o:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 16
	m.StepsLeft = b
	return 0
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	s = U
	goto d
e:
	W = m.G0
	i = W - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&32768 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	j = X
q:
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	u = Y + j
	v = u + 2649
	w = int32(uint32(v*-862048943)>>15) | v*1520566272 ^ u
	x = int32(uint32(w*461845907)>>21) | w*967612416
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	k = base.B2i32(j == 0)
	g = x
	d = i
	goto f
p:
	j = int32(uint32(t)>>16) & 15
	goto q
g:
	if k != 0 {
		n = g
		goto m
	}
	l = d + 12
	goto h
i:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2746, l)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		goto o
	}
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = ad
	goto l
n:
	A = 16
	B = (int32(uint32(n)>>(uint(A)%32)) ^ n) * -2048144789
	C = (int32(uint32(B)>>13) ^ B) * -1028477387
	D = int32(uint32(C)>>(uint(A)%32)) ^ C
	m.G0 = d + 16
	o = 1
	m.StepsLeft = b
	return (D&1073741823|int32(uint32(D)>>(uint(o)%32))&1073741824)<<(uint(o)%32) | o
}
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, L, N, O, P, Q, o, R, S, T, b, x, y, U, V, W int32
	var X, Y, Z, aa, p, ab, ac, z, i, e, ad, ae, d, A, af, ag int32
	var ah, j, ai, B, q, aj, ak, al, am, an, k, ao, ap, aq, ar, l int32
	var r, s, t, as, at, au, av, aw, ax, ay, az, C, D, aA, aB, E int32
	var aC, aD, aE, aF, aG, aH, aI, n, aJ, aK, aL, F, aM, G, g, f int32
	var aN, u, H, aO, v, aP, aQ, I, J, K, aR, aS, aT, aU, aV, aW int32
	var w, aX, aY, aZ int32
	h = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	b = l0
	x = h
	y = h
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	p = h
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	i = x
	e = y
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
	d = i
	A = h
k:
	af = m.G1
	if af == 0 {
		goto l
	}
	j = b
m:
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(p == B) != 0 {
		goto n
	}
	G = d
o:
	g = j
	f = G
a:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	u = g
	H = f
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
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
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = R
	x = S
	y = T
	goto e
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 12
	m.StepsLeft = c
	return 0
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	p = aa
	goto g
h:
	ac = m.G0
	z = ac - 16
	m.G0 = z
	i = base.B2i32(2 <= uint32(b))
	e = z
	goto i
j:
	if i != 0 {
		u = b
		H = i
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	d = ae
	A = base.B2i32(l2 == 0)
	goto k
l:
	if A != 0 {
		g = b
		f = d
		goto a
	}
	if l2&3 != 0 {
		g = b
		f = d
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if ag&64 == 0 {
		g = b
		f = d
		goto a
	}
	if b != 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
		j = e + 8
		goto m
	}
	g = b
	f = 2
	goto a
n:
	q = 2
	aj = m.G1
	if aj == q {
		goto u
	}
	l = d
	r = q
	s = j
	t = q
v:
	as = m.G1
	at = m.G1
	if at == 2 {
		goto w
	}
	C = 0
x:
	if base.B2i32(as == 0)|base.B2i32(C == 0) != 0 {
		goto y
	}
	E = l
z:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = m.G1
	if aM == 1 {
		I = j
		J = d
		K = 0
		goto b
	}
	G = F
	goto o
u:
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
	r = ap
	s = aq
	t = ar
	goto v
B:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = D
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	F = 0
	goto c
w:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	C = az
	goto x
y:
	D = 0
	m.StepsLeft = c - 1
	aA = Fn6421(m, l, r, s, t, D)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto B
	}
	E = aA
	goto z
A:
	F = E
	goto c
p:
	m.G0 = e + 16
	m.StepsLeft = c
	return f
r:
	v = 1
	m.StepsLeft = c - 1
	Fn8601(m, u, 0, v)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == v {
		I = u
		J = H
		K = v
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, H, I, J, K, L, g, N, O, P, Q, d, c, e, x, R int32
	var S, T, U, V, W, X, h, Y, i, Z, aa, j, ab, y, ac, ad int32
	var f, ae, z, k, l, af, n, ag, ah, A, ai, B, C, p, aj, q int32
	var D, E, F, ak, G, al, am, r, s, t, u, v, an, ao, ap, aq int32
	var ar, as, o, at, au, av int32
	w = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	d = l0
	c = l1
	e = l2
	x = w
c:
	R = m.G1
	if R == 2 {
		goto d
	}
	h = w
e:
	Y = m.G1
	if Y != 0 {
		goto f
	}
	i = base.B2i32(d <= 0)
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	j = i
i:
	ab = m.G1
	y = 0
	if base.B2i32(ab == y)|base.B2i32(h == y) != 0 {
		goto j
	}
	f = e
k:
	ae = m.G1
	if ae == 0 {
		goto l
	}
	k = d
	l = j
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	n = c
o:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
	B = f
q:
	C = n
	p = B
r:
	aj = m.G1
	if aj == 0 {
		goto s
	}
	q = k
	D = C
	E = p
	F = l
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
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 16
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = N
	c = Q
	e = O
	x = P
	goto c
a:
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + 4
	as = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 16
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
	h = X
	goto e
f:
	i = x
	goto g
h:
	if i != 0 {
		q = d
		D = c
		E = e
		F = i
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aa
	goto i
j:
	m.StepsLeft = b - 1
	ac = Fn4760(m, e, j)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		r = d
		s = c
		t = e
		u = j
		v = 0
		goto a
	}
	f = ac
	goto k
l:
	z = d - 1
	k = z
	l = base.B2i32(z == 0)
	goto m
n:
	if l != 0 {
		C = c
		p = f
		goto r
	}
	n = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	ah = Fn6120(m, k, n, f)
	a = m.M
	b = m.StepsLeft
	A = 1
	ai = m.G1
	if ai == A {
		r = k
		s = n
		t = f
		u = l
		v = A
		goto a
	}
	B = ah
	goto q
s:
	m.StepsLeft = b
	return p
u:
	G = 1
	m.StepsLeft = b - 1
	Fn8601(m, q, G, -1)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == G {
		r = q
		s = D
		t = E
		u = F
		v = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, z, A, B, C, e, D, E, F, G, H, f, d, t, l int32
	var n, I, J, K, L, N, O, P, i, Q, R, u, c, S, v, T int32
	var U, g, V, j, W, X, Y, w, Z, x, o, aa, ab, ac, ad, p int32
	var q, r, s, ae, af, ag, ah, ai, aj, h, ak, al, am int32
	_ = ab
	k = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	f = l0
	d = l1
	t = l2
	l = k
	n = k
c:
	I = m.G1
	if I == 2 {
		goto d
	}
	i = k
e:
	Q = m.G1
	if Q == 0 {
		goto f
	}
	c = t
g:
	S = m.G1
	v = 0
	if base.B2i32(S == v)|base.B2i32(i == v) != 0 {
		goto h
	}
	g = l
i:
	V = m.G1
	if V != 0 {
		goto j
	}
	j = base.B2i32(g == 2)
k:
	W = m.G1
	if W == 0 {
		goto l
	}
m:
	X = m.G1
	if base.B2i32(X == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	x = d
o:
	o = x
p:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
r:
	ad = m.G1
	if ad == 0 {
		goto s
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
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = D
	d = H
	t = E
	l = F
	n = G
	goto c
a:
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = s
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai + 4
	aj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + 20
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
	i = P
	goto e
f:
	R = m.G0
	u = R - 16
	m.G0 = u
	c = u
	goto g
h:
	m.StepsLeft = b - 1
	T = Fn4858(m, c, f)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		p = d
		q = l
		r = n
		s = 0
		goto a
	}
	g = T
	goto i
j:
	j = n
	goto k
l:
	if j != 0 {
		o = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn8779(m, 3, c)
	a = m.M
	b = m.StepsLeft
	w = 1
	Z = m.G1
	if Z == w {
		p = d
		q = g
		r = j
		s = w
		goto a
	}
	x = Y
	goto o
q:
	m.StepsLeft = b - 1
	ab = Fn4928(m, f, o)
	a = m.M
	b = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		p = o
		q = g
		r = j
		s = 2
		goto a
	}
	goto r
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
}
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, J, K, L, N, l, O, P, Q, c, n, w, R, S, T int32
	var U, V, W, X, g, Y, h, x, Z, aa, o, y, ab, i, d, ac int32
	var z, p, ad, ae, e, af, f, j, ag, q, ah, ai, A, B, aj, C int32
	var ak, al, am, an, ao, ap, aq, D, ar, as, at, au, av, aw, ax, E int32
	var ay, az, r, aA, F, G, aB, aC, aD, aE, aF, aG, aH, H, aI, aJ int32
	var aK, aL, aM, aN, aO, s, t, u, aP, aQ, aR, aS, aT, aU, v, aV int32
	var aW, aX int32
	k = 0
	I = m.G1
	if I == 2 {
		goto c
	}
	c = l0
	n = l2
	w = k
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	g = k
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	h = w
	x = k
h:
	Z = m.G1
	if Z == 0 {
		goto i
	}
	i = c
	d = h
j:
	ac = m.G1
	z = 0
	if base.B2i32(ac == z)|base.B2i32(g == z) != 0 {
		goto k
	}
	e = i
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	f = e
	j = d
b:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
o:
	ai = m.G1
	if ai == 0 {
		goto p
	}
	A = f
	B = j
q:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
s:
	aO = m.G1
	if aO == 0 {
		goto t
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
	n = P
	w = Q
	goto d
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = u
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 12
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
	h = base.B2i32(c <= 0)
	x = 1
	goto h
i:
	if h != 0 {
		f = c
		j = h
		goto b
	}
	if c != 1 {
		goto u
	}
	o = 2
	y = x
v:
	if y == 0 {
		f = c
		j = o
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = ab
	d = o
	goto j
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = aa
	y = base.B2i32(c == 2)
	goto v
k:
	p = 0
	m.StepsLeft = b - 1
	ad = Fn5264(m, n, i, d, p, p)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		s = i
		t = d
		u = p
		goto a
	}
	e = ad
	goto l
m:
	if e == 2 {
		A = e
		B = d
		goto q
	}
	m.StepsLeft = b
	return e
n:
	q = 1
	m.StepsLeft = b - 1
	Fn8601(m, f, q, 2)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == q {
		s = f
		t = j
		u = q
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = 0
	ak = m.G1
	if ak == 2 {
		goto w
	}
	D = C
x:
	ar = m.G1
	if ar == 2 {
		goto y
	}
	E = C
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
	r = D
B:
	aA = m.G1
	F = 0
	if base.B2i32(aA == F)|base.B2i32(E == F) != 0 {
		goto C
	}
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
F:
	aN = m.G1
	if aN == 1 {
		s = A
		t = B
		u = 2
		goto a
	}
	goto s
w:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	D = aq
	goto x
G:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = G
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	H = 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + H
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = r
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + H
	goto F
y:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = ax
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[52]))
	r = az
	goto B
C:
	G = 0
	m.StepsLeft = b - 1
	Fn3993(m, r, 16902570, G)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aG, aH, aI, aJ, aK, g, aL, aM, aN, aO, aP, c, f, W, w int32
	var X, aQ, aR, aS, aT, aU, aV, aW, x, aX, aY, Y, aZ, d, e, a0 int32
	var Z, y, a1, a2, a3, a4, a5, l, a6, a7, a8, a9, z, n, aa, ab int32
	var ba, bb, bc, bd, be, bf, bg, ac, bh, bi, A, ad, B, C, bj, ae int32
	var af, bk, bl, ag, bm, bn, bo, bp, bq, br, bs, o, bt, bu, bv, ah int32
	var bw, D, bx, by, p, bz, E, h, bA, F, ai, bB, bC, G, aj, bD int32
	var bE, H, ak, bF, bG, al, q, bH, I, J, r, bI, K, i, bJ, L int32
	var am, bK, bL, N, an, bM, bN, O, ao, bO, bP, ap, s, bQ, P, Q int32
	var aq, j, t, bR, ar, R, bS, as, S, T, at, U, au, bT, av, bU int32
	var bV, V, bW, bX, u, bY, aw, ax, bZ, b0, b1, ay, az, b2, b3, aA int32
	var aB, aC, aD, aE, aF, b4, b5, b6, b7, b8, b9, k, ca, cb, cc int32
	v = 0
	aG = m.G1
	if aG == 2 {
		goto i
	}
	c = l0
	f = l1
	W = l2
	w = v
	X = v
j:
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	x = v
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	d = W
	e = X
n:
	a0 = m.G1
	Z = 0
	if base.B2i32(a0 == Z)|base.B2i32(x == Z) != 0 {
		goto o
	}
	D = w
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	T = c
	at = f
	U = D
	au = e
r:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	V = T
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = aL
	f = aM
	W = aN
	w = aP
	X = aO
	goto j
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aF
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aD
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	m.StepsLeft = b
	return
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	x = aW
	goto l
m:
	aY = m.G0
	Y = aY - 16
	m.G0 = Y
	aZ = *(*int32)(unsafe.Add(a, _consts[53]))
	d = Y
	e = aZ
	goto n
o:
	y = 0
	a1 = m.G1
	if a1 == 2 {
		goto y
	}
	z = c
	n = e
	aa = y
	ab = y
z:
	ba = m.G1
	if ba == 2 {
		goto A
	}
	ac = y
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	B = aa
	C = ab
D:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(ac == ae) != 0 {
		goto E
	}
	ag = n
F:
	bm = m.G1
	if bm == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bw = m.G1
	if bw == 1 {
		aB = c
		aC = f
		aD = w
		aE = e
		aF = 0
		goto b
	}
	D = ah
	goto p
y:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	z = a6
	n = a7
	aa = a9
	ab = a8
	goto z
H:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ah = 0
	goto c
A:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bg
	goto B
C:
	bi = m.G0
	A = bi - 16
	m.G0 = A
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ad
	B = ad
	C = A
	goto D
E:
	af = 0
	m.StepsLeft = b - 1
	bk = Fn8635(m, B, z, n, af)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto H
	}
	ag = bk
	goto F
G:
	m.G0 = C + 16
	ah = ag
	goto c
q:
	if D != 0 {
		V = c
		goto v
	}
	by = *(*int32)(unsafe.Add(a, _consts[4]))
	p = 0
	bz = m.G0
	E = bz - 16
	if 174 < uint32(f) {
		goto I
	}
	h = f
J:
	if h == 0 {
		I = p
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(bA) <= uint32(h) {
		I = p
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	ai = F + 20
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if bB&1 == 0 {
		goto K
	}
	G = ai
L:
	aj = int32(uint32(h) >> 9)
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bD) <= uint32(aj) {
		q = p
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = *(*int32)(unsafe.Add(a, uint32(bE+aj<<2)))
	if H == 0 {
		q = p
		goto e
	}
	ak = H + 20
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if bF&1 != 0 {
		goto M
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bG
N:
	q = al + h&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = E + 12
	if q == 0 {
		goto O
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q+4)))
	I = bH
d:
	J = I
P:
	r = 0
	bI = m.G0
	K = bI - 16
	if 174 < uint32(e) {
		goto Q
	}
	i = e
R:
	if i == 0 {
		P = r
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(bJ) <= uint32(i) {
		P = r
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	am = L + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bK&1 == 0 {
		goto S
	}
	N = am
T:
	an = int32(uint32(i) >> 9)
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bM) <= uint32(an) {
		s = r
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(bN+an<<2)))
	if O == 0 {
		s = r
		goto g
	}
	ao = O + 20
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bO&1 != 0 {
		goto U
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bP
V:
	s = ap + i&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = K + 12
	if s == 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	P = bQ
f:
	Q = P
X:
	if c == 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	j = c + 4
a:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t == 0 {
		goto Y
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bR&8220 != 0 {
		goto Z
	}
	as = t
aa:
	S = as
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	T = S
	at = J
	U = by
	au = Q
	goto r
I:
	h = int32(uint32(f) >> 4)
	goto J
K:
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = bC
	goto L
M:
	al = ak
	goto N
O:
	J = 0
	goto P
Q:
	i = int32(uint32(e) >> 4)
	goto R
S:
	bL = *(*int32)(unsafe.Add(a, uint32(am)))
	N = bL
	goto T
U:
	ap = ao
	goto V
W:
	Q = 0
	goto X
h:
	switch c {
	case 0:
		j = 18725124
		goto a
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if c&1 != 0 {
		goto ae
	}
	aq = 18726620
af:
	j = aq
	goto a
ad:
	j = 18725120
	goto a
ac:
	j = 18725116
	goto a
ae:
	aq = 18725052
	goto af
Y:
	S = 0
	goto ab
Z:
	ar = t
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(ar+20)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if bS&8220 != 0 {
		ar = R
		goto ag
	}
	as = R
	goto aa
s:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16846008, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bU = m.G1
	if bU == av {
		aB = T
		aC = at
		aD = U
		aE = au
		aF = av
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bX = m.G0
	u = bX - 16
	m.G0 = u
	bY = *(*int32)(unsafe.Add(a, _consts[28]))
	if bY == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[54])) = V
aj:
	m.G0 = u + 16
	m.G0 = d + 16
	goto x
ak:
	ay = *(*int32)(unsafe.Add(a, _consts[28]))
	if ay != 0 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	b2 = *(*int32)(unsafe.Add(a, uint32(az+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	aA = b3
am:
	*(*int32)(unsafe.Add(a, uint32(aA+304))) = V
	goto aj
ah:
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+32)))
	if bZ != b1 {
		goto ak
	}
	goto ai
al:
	aA = ay
	goto am
}
func Fn5189(m *base.Module, l0 int32) int32 {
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
	p = 17969380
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
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+328)))
	E = a7
	F = D
	goto A
B:
	m.StepsLeft = b - 1
	a9 = Fn4474(m, E, B, C, p)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	bK = Fn4579(m, 24)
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
	bN = Fn4463(m, j, 8199, 24)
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
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	v = an
	goto S
T:
	m.StepsLeft = b - 1
	bS = Fn4462(m, v, u, 7, 24)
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
	bW = Fn4537(m, 0, 4)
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
	Fn4467(m, c, f)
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
func Fn5278(m *base.Module, l0 int32) int32 {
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
	aI = Fn9715(m, t, w, K, k)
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
	*(*int32)(unsafe.Add(a, _consts[18])) = L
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
	*(*int32)(unsafe.Add(a, _consts[18])) = 6
	goto B
}
func Fn5355(m *base.Module, l0 int32) int32 {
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
	if n == 17969552 {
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
	Fn4019(m, h, 17969552)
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
	Fn4020(m, c, 16829911)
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
func Fn5363(m *base.Module, l0 int32) int32 {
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
	if n == 17969552 {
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
	Fn4019(m, h, 17969552)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w+12)))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16829911)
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
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, A, B, C, D, e, E, F, G, H, I, d, g, k, o int32
	var p, J, K, L, N, O, P, Q, l, R, S, q, h, c, T, r int32
	var U, s, t, V, W, X, Y, i, n, Z, aa, u, ab, v, ac, w int32
	var x, y, ad, ae, af, ag, ah, ai, f, aj, ak, al int32
	j = 0
	z = m.G1
	if z == 2 {
		goto b
	}
	d = l0
	g = l1
	k = l2
	o = j
	p = j
c:
	J = m.G1
	if J == 2 {
		goto d
	}
	l = j
e:
	R = m.G1
	if R == 0 {
		goto f
	}
	h = o
	c = p
g:
	T = m.G1
	if h != 0 {
		goto h
	}
	r = 1
i:
	if r != 0 {
		goto j
	}
k:
	X = m.G1
	if X == 0 {
		goto l
	}
	i = d
	n = h
m:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(l == 1) != 0 {
		goto n
	}
	v = i
o:
	ac = m.G1
	if ac == 0 {
		goto p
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
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = E
	g = F
	k = G
	o = I
	p = H
	goto c
a:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 20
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
	l = Q
	goto e
f:
	S = m.G0
	q = S - 32
	m.G0 = q
	h = base.B2i32(4294967291 < uint32(d-5))
	c = q
	goto g
h:
	r = T
	goto i
j:
	U = m.G1
	s = 0
	if base.B2i32(U == s)|base.B2i32(l == s) != 0 {
		goto q
	}
r:
	W = m.G1
	if W == 0 {
		goto s
	}
	goto k
q:
	t = 1
	m.StepsLeft = b - 1
	Fn8601(m, d, t, 4)
	a = m.M
	b = m.StepsLeft
	V = m.G1
	if V == t {
		w = d
		x = h
		y = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	i = c + 12
	n = Y
	goto m
n:
	m.StepsLeft = b - 1
	aa = Fn5331(m, n, 3103, i)
	a = m.M
	b = m.StepsLeft
	u = 1
	ab = m.G1
	if ab == u {
		w = i
		x = n
		y = u
		goto a
	}
	v = aa
	goto o
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return v
}
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, o, e, f, z int32
	var A, ag, ah, ai, aj, ak, al, am, p, an, B, q, C, D, r, s int32
	var t, ao, E, F, ap, h, u, aq, G, H, ar, as, i, I, at, au int32
	var J, j, v, av, K, aw, ax, ay, az, aA, k, aB, aC, aD, aE, l int32
	var w, x, L, aF, aG, aH, aI, aJ, aK, aL, N, aM, aN, y, aO, O int32
	var aP, aQ, P, aR, aS, aT, aU, aV, aW, aX, n, aY, aZ, a0, Q, R int32
	var a1, S, a2, T, U, V, a3, a4, a5, a6, a7, a8, g, a9, ba, bb int32
	c = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	o = l0
	e = l1
	f = l2
	z = c
	A = c
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	p = c
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	D = c
	r = z
	s = A
	t = c
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	h = o
	u = e
j:
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(p == G) != 0 {
		goto k
	}
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	i = h
	I = u
n:
	at = m.G1
	if at == 0 {
		goto o
	}
	j = i
	v = I
p:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	S = j
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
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
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = ab
	e = ac
	f = ad
	z = af
	A = ae
	goto d
a:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = V
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	C = B + q
	D = base.B2i32(uint32(C) < uint32(q))
	r = B
	s = q
	t = C
	goto h
i:
	if D == 0 {
		goto t
	}
	F = e
u:
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	h = ap
	u = F
	goto j
t:
	E = base.B2i32(uint32(t) <= uint32(e))
	if uint32(t) <= uint32(e) {
		i = o
		I = E
		goto n
	}
	F = E
	goto u
k:
	H = 0
	m.StepsLeft = b - 1
	Fn3993(m, h, 16985702, H)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		T = h
		U = u
		V = H
		goto a
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if i != 0 {
		goto v
	}
	J = 0
w:
	j = J
	v = au
	goto p
v:
	J = i + s
	goto w
q:
	K = 0
	aw = m.G1
	if aw == 2 {
		goto x
	}
	l = j
	w = r
	x = v
	L = K
y:
	aF = m.G1
	if aF == 2 {
		goto z
	}
	N = K
A:
	aM = m.G1
	if aM == 0 {
		goto B
	}
	y = L
C:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(N == O) != 0 {
		goto D
	}
	P = l
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = 1
	a1 = m.G1
	if a1 == R {
		T = j
		U = v
		V = R
		goto a
	}
	S = Q
	goto r
x:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 16
	aA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = aB
	w = aC
	x = aD
	L = aE
	goto y
G:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	Q = 0
	goto b
z:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	N = aL
	goto A
B:
	aN = *(*int32)(unsafe.Add(a, _consts[13]))
	y = aN
	goto C
D:
	m.StepsLeft = b - 1
	aP = Fn7527(m, y, l, w, x)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto G
	}
	P = aP
	goto E
F:
	Q = P
	goto b
s:
	m.StepsLeft = b
	return S
}
func Fn5425(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, w, x, y, z, A, e, B, C, D, E, d, h, l, n, F int32
	var G, H, I, J, K, L, o, N, O, P, i, j, k, Q, p, R int32
	var S, b, T, U, q, r, s, t, V, u, W, X, Y, Z, aa, ab int32
	var ac, f, ad, ae, af int32
	var v int64
	g = 0
	w = m.G1
	if w == 2 {
		goto a
	}
	d = l0
	h = l1
	l = g
	n = g
b:
	F = m.G1
	if F == 2 {
		goto c
	}
	o = g
d:
	N = m.G1
	if N == 0 {
		goto e
	}
	j = l
	k = n
f:
	Q = m.G1
	p = 0
	if base.B2i32(Q == p)|base.B2i32(o == p) != 0 {
		goto g
	}
	b = j
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 16
	A = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = B
	h = C
	l = D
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
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 16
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if O&16 != 0 {
		goto k
	}
	i = 0
l:
	j = i
	k = i + 44
	goto f
k:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	i = P
	goto l
g:
	m.StepsLeft = c - 1
	R = Fn5418(m, k, 36)
	a = m.M
	c = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto j
	}
	b = R
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	U = *(*int32)(unsafe.Add(a, uint32(d+8)))
	q = U + 68
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	v = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b+24))) = v
	*(*int64)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	s = 32
	t = b + s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if h != 0 {
		goto m
	}
	u = 0
n:
	W = V&192 | u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(W)
	m.StepsLeft = c
	return b
m:
	u = s
	goto n
}
func Fn5789(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, O, P, Q, R, S, e, T, U, V, W, q, d, B, C, X int32
	var Y, Z, aa, ab, ac, ad, f, ae, af, g, ag, c, h, r, ah, D int32
	var E, ai, aj, F, ak, G, i, j, al, am, an, s, ao, ap, aq, ar int32
	var as, k, at, au, av, aw, t, u, H, I, ax, ay, az, aA, aB, aC int32
	var aD, J, aE, aF, l, aG, v, w, x, aH, K, L, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, n, aR, aS, aT, N, aU, aV, aW, aX, aY, y int32
	var z, A, aZ, a0, a1, a2, a3, a4, o, a5, a6, a7 int32
	_, _ = aI, aW
	p = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	q = l0
	d = l1
	B = p
	C = p
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	f = p
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	c = q
	h = B
	r = C
i:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(f == D) != 0 {
		goto j
	}
	F = h
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	i = d
	j = F
m:
	al = m.G1
	if al == 0 {
		goto n
	}
o:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
a:
	aY = m.G1
	if aY == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = T
	d = W
	B = U
	C = V
	goto e
b:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = r
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 16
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
	f = ad
	goto g
h:
	af = m.G0
	g = af - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(q)
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ag
	h = g + 15
	r = g
	goto i
j:
	E = 1
	m.StepsLeft = b - 1
	ai = Fn7565(m, c, h, E)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == E {
		y = d
		z = h
		A = 0
		goto b
	}
	F = ai
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	i = G
	j = base.B2i32(G == 0)
	goto m
n:
	if j != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if am < 1024 {
		goto a
	}
	goto o
p:
	s = 0
	ao = m.G1
	if ao == 2 {
		goto u
	}
	t = i
	u = c
	H = s
	I = s
v:
	ax = m.G1
	if ax == 2 {
		goto w
	}
	J = s
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	v = u
	w = H
	x = I
z:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(J == K) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 1
	aU = m.G1
	if aU == N {
		y = i
		z = j
		A = N
		goto b
	}
	goto q
u:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = at
	u = au
	H = aw
	I = av
	goto v
D:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	goto c
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	J = aD
	goto x
y:
	aF = m.G0
	l = aF - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	v = aG
	w = l + 12
	x = l
	goto z
A:
	L = 1
	m.StepsLeft = b - 1
	aI = Fn8712(m, t, v, L, w)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == L {
		goto D
	}
	goto B
C:
	m.G0 = x + 16
	goto c
r:
	m.StepsLeft = b - 1
	aW = Fn7528(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		y = i
		z = j
		A = 2
		goto b
	}
	goto a
s:
	m.G0 = r + 16
	goto t
}
func Fn5842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, aI, aJ, aK, aL, u, aM, aN, v, w, aO, aP, aQ, aR, aS, aT int32
	var aU, x, aV, R, aW, aX, aY, j, y, S, T, aZ, U, a0, V, W int32
	var X, a1, Y, Z, a2, n, a3, a4, a5, a6, a7, o, a8, a9, ba, aa int32
	var ab, ac, bb, bc, bd, be, bf, bg, bh, z, bi, bj, A, ad, bk, p int32
	var q, B, bl, ae, bm, bn, f, bo, C, bp, bq, br, af, bs, bt, ag int32
	var ah, ai, bu, bv, bw, bx, by, bz, r, bA, bB, bC, aj, ak, bD, al int32
	var bE, am, bF, bG, bH, bI, bJ, bK, D, bL, bM, bN int32
	var bO, E, bP, c, F, an, h, G, k, ao, d, ap, s, aq, ar, as float64
	var at, au, H, I, av, g, J, l, aw, e, K, i, ax, ay, az, aA float64
	var aB, L, aC, aD, aE, t, N, bQ, O, aF float64
	var P, Q, aG int64
	aH = m.G1
	if aH == 2 {
		goto f
	}
	v = l0
	w = l1
	E = float64(0)
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	x = 0
i:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(x == R) != 0 {
		goto j
	}
	c = E
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	N = c
m:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(x == 1) != 0 {
		goto n
	}
	al = v
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	bO = *(*float64)(unsafe.Add(a, uint32(u)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = aM
	w = aN
	E = bO
	goto g
c:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = am
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = aF
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = aU
	goto i
j:
	m.StepsLeft = b - 1
	bP = Fn6117(m, w)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		aF = E
		am = 0
		goto c
	}
	c = bP
	goto k
l:
	aY = m.G0
	j = aY - 16
	m.G0 = j
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(y) {
		goto r
	}
	m.StepsLeft = b - 1
	a0 = Fn9768(m, c, j)
	a = m.M
	b = m.StepsLeft
	H = *(*float64)(unsafe.Add(a, uint32(j)))
	I = *(*float64)(unsafe.Add(a, uint32(j)+8))
	V = a0 & 1
	W = 0
	Q = base.I64_reinterpret_f64(H)
	X = base.B2i32(uint64(Q&9223372002495037440) < 4604249089280835585)
	if X == W {
		goto s
	}
	g = H
	J = I
	Y = W
t:
	l = base.F64_mul(g, g)
	aw = base.F64_mul(g, l)
	e = base.F64_mul(l, l)
	K = base.F64_add(base.F64_mul(aw, float64(0.3333333333333341)), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(aw, base.F64_add(base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(l, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), J)), J))
	i = base.F64_add(g, K)
	if X == 0 {
		goto u
	}
	if V != 0 {
		goto v
	}
	aD = i
w:
	aE = aD
x:
	t = aE
b:
	m.G0 = j + 16
	N = t
	goto m
q:
	if uint32(y) < 1044381696 {
		t = c
		goto b
	}
	F = float64(0)
	S = 0
	P = base.I64_reinterpret_f64(c)
	T = base.B2i32(uint64(P&9223372002495037440) < 4604249089280835585)
	if T == S {
		goto y
	}
	h = c
	G = F
	U = S
z:
	k = base.F64_mul(h, h)
	ao = base.F64_mul(h, k)
	d = base.F64_mul(k, k)
	ap = base.F64_add(base.F64_mul(ao, float64(0.3333333333333341)), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(ao, base.F64_add(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), G)), G))
	s = base.F64_add(h, ap)
	if T == 0 {
		goto A
	}
	au = s
B:
	t = au
	goto b
y:
	aZ = base.B2i32(0 <= P)
	if 0 <= P {
		goto C
	}
	an = base.F64_neg(F)
D:
	h = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(c)), base.F64_sub(float64(3.061616997868383e-17), an))
	G = float64(0)
	U = aZ
	goto z
C:
	an = F
	goto D
A:
	aq = base.F64_convert_i32_s(int32(1))
	ar = base.F64_add(h, base.F64_sub(ap, base.F64_div(base.F64_mul(s, s), base.F64_add(s, aq))))
	as = base.F64_sub(aq, base.F64_add(ar, ar))
	if U != 0 {
		goto E
	}
	at = base.F64_neg(as)
F:
	au = at
	goto B
E:
	at = as
	goto F
r:
	t = base.F64_sub(c, c)
	goto b
s:
	a1 = base.B2i32(0 <= Q)
	if 0 <= Q {
		goto G
	}
	av = base.F64_neg(I)
H:
	g = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(H)), base.F64_sub(float64(3.061616997868383e-17), av))
	J = float64(0)
	Y = a1
	goto t
G:
	av = I
	goto H
u:
	Z = 1
	ax = base.F64_convert_i32_s(Z - V<<(uint(Z)%32))
	ay = base.F64_add(g, base.F64_sub(K, base.F64_div(base.F64_mul(i, i), base.F64_add(i, ax))))
	az = base.F64_sub(ax, base.F64_add(ay, ay))
	if Y != 0 {
		goto I
	}
	aA = base.F64_neg(az)
J:
	aE = aA
	goto x
I:
	aA = az
	goto J
v:
	aB = base.F64_div(float64(-1), i)
	aG = -4294967296
	L = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aB) & aG)
	aC = base.F64_reinterpret_i64(base.I64_reinterpret_f64(i) & aG)
	aD = base.F64_add(base.F64_mul(aB, base.F64_add(base.F64_mul(L, base.F64_sub(K, base.F64_sub(aC, g))), base.F64_add(base.F64_mul(L, aC), float64(1)))), L)
	goto w
n:
	n = 0
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	O = N
	aa = n
	ab = n
	ac = n
L:
	bb = m.G1
	if bb == 2 {
		goto M
	}
	z = n
N:
	bi = m.G1
	if bi == 0 {
		goto O
	}
	p = aa
	q = ab
	B = ac
P:
	bl = m.G1
	ae = 0
	if base.B2i32(bl == ae)|base.B2i32(z == ae) != 0 {
		goto Q
	}
	f = p
R:
	bo = m.G1
	if bo == 0 {
		goto S
	}
	C = q
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
V:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(z == 1) != 0 {
		goto W
	}
a:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = 1
	bD = m.G1
	if bD == ak {
		aF = N
		am = ak
		goto c
	}
	al = aj
	goto o
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	bQ = *(*float64)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	O = bQ
	aa = ba
	ab = a8
	ac = a9
	goto L
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ai
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*float64)(unsafe.Add(a, uint32(r))) = O
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = B
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	aj = 0
	goto d
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	z = bh
	goto N
O:
	bj = m.G0
	A = bj - 16
	m.G0 = A
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ad
	bk = *(*int32)(unsafe.Add(a, _consts[57]))
	p = ad
	q = bk
	B = A
	goto P
Q:
	m.StepsLeft = b - 1
	bm = Fn4462(m, p, q, 4, 20)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ag = p
		ah = q
		ai = 0
		goto e
	}
	f = bm
	goto R
S:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = O
	C = base.B2i32(f == 0)
	goto T
U:
	if C != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bq&8 != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	af = 1
	bs = m.G1
	if bs == af {
		ag = f
		ah = C
		ai = af
		goto e
	}
	goto a
X:
	m.G0 = B + 16
	aj = f
	goto d
p:
	m.StepsLeft = b
	return al
}
func Fn5878(m *base.Module, l0 int32, l1 int32) int32 {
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
	a3 = Fn6098(m, k)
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
	bB = Fn3294(m, i, 16859018)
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
	bF = *(*int32)(unsafe.Add(a, _consts[58]))
	G = bF
	goto aa
ae:
	ae = j
	goto ag
ab:
	m.StepsLeft = b - 1
	Fn3993(m, G, 16858995, 0)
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
func Fn5889(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ai, aj, ak, al, am, g, an, ao, ap, t, F, G, aq, ar, as int32
	var at, au, av, aw, u, ax, ay, v, H, az, h, i, w, aA, I, x int32
	var aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, y, j, k, l int32
	var J, K, aM, aN, aO, aP, aQ, aR, aS, z, aT, aU, A, L, aV, aW int32
	var aX, n, o, B, aY, N, O, aZ, a0, c, a1, a2, P, p, q, C int32
	var a3, Q, R, S, a4, T, U, V, W, a5, X, a6, a7, Y, Z, aa int32
	var ab, a8, a9, ba, bb, bc, bd, f, be, bf, bg, ac, bh, d, bi, D int32
	var bj, bk, bl, ad, bm, bn, ae, af, ag, bo, bp, bq, br, bs, bt, r int32
	var bu, bv, bw int32
	var bx, ah, by, E float64
	s = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = l0
	F = s
	G = s
	ah = float64(0)
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	u = s
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	h = t
	i = F
	w = G
	E = ah
k:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(u == I) != 0 {
		goto l
	}
	d = h
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	D = i
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = an
	F = ap
	G = ao
	ah = bx
	goto g
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = E
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	ay = m.G0
	v = ay - 16
	m.G0 = v
	by = *(*float64)(unsafe.Add(a, uint32(t+12)))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	h = H
	i = az
	w = v
	E = by
	goto k
l:
	x = 0
	aB = m.G1
	if aB == 2 {
		goto t
	}
	y = h
	j = i
	k = 4
	l = 20
	J = x
	K = x
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	z = x
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	n = y
	o = J
	B = K
y:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(z == N) != 0 {
		goto z
	}
	c = n
A:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 26 {
		goto b
	}
	if p&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & -131078
	R = p
	S = P
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	T = R
	U = S
	V = base.B2i32(a4&64 == 0)
D:
	if V != 0 {
		goto E
	}
	W = 1
F:
	if W != 0 {
		goto G
	}
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		ae = h
		af = i
		ag = 0
		goto c
	}
	d = ac
	goto m
t:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aG
	j = aL
	k = aH
	l = aI
	J = aJ
	K = aK
	goto u
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	ac = 0
	goto d
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto w
x:
	aU = m.G0
	A = aU - 16
	m.G0 = A
	L = 12
	aV = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	n = aX
	o = A
	B = A + L
	goto y
z:
	O = 1
	m.StepsLeft = b - 1
	aZ = Fn4460(m, n, j, k, O, l, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == O {
		Y = n
		Z = k
		aa = l
		ab = 0
		goto e
	}
	c = aZ
	goto A
B:
	T = k
	U = l
	V = j
	goto D
b:
	q = int32(uint32(P-12) >> 2)
	C = 127
	a3 = base.B2i32(uint32(q) < uint32(C))
	if uint32(q) < uint32(C) {
		goto J
	}
	Q = C
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q<<19 | 1610612736
	R = a3
	S = q
	goto C
J:
	Q = q
	goto K
E:
	W = a1
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Y = c
		Z = T
		aa = U
		ab = X
		goto e
	}
	goto M
I:
	m.G0 = o + 16
	ac = c
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = base.F64_neg(E)
	D = base.B2i32(d == 0)
	goto o
p:
	if D != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		ae = d
		af = D
		ag = ad
		goto c
	}
	goto a
s:
	m.G0 = w + 16
	m.StepsLeft = b
	return d
}
func Fn5904(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ai, aj, ak, al, am, g, an, ao, ap, t, F, G, aq, ar, as int32
	var at, au, av, aw, u, ax, ay, v, H, az, h, i, w, aA, I, x int32
	var aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, y, j, k, l int32
	var J, K, aM, aN, aO, aP, aQ, aR, aS, z, aT, aU, A, L, aV, aW int32
	var aX, n, o, B, aY, N, O, aZ, a0, c, a1, a2, P, p, q, C int32
	var a3, Q, R, S, a4, T, U, V, W, a5, X, a6, a7, Y, Z, aa int32
	var ab, a8, a9, ba, bb, bc, bd, f, be, bf, bg, ac, bh, d, bi, D int32
	var bj, bk, bl, ad, bm, bn, ae, af, ag, bo, bp, bq, br, bs, bt, r int32
	var bu, bv, bw int32
	var bx, ah, by, E float64
	s = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = l0
	F = s
	G = s
	ah = float64(0)
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	u = s
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	h = t
	i = F
	w = G
	E = ah
k:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(u == I) != 0 {
		goto l
	}
	d = h
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	D = i
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
a:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = an
	F = ap
	G = ao
	ah = bx
	goto g
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = E
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	ay = m.G0
	v = ay - 16
	m.G0 = v
	by = *(*float64)(unsafe.Add(a, uint32(t+12)))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = H
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	h = H
	i = az
	w = v
	E = by
	goto k
l:
	x = 0
	aB = m.G1
	if aB == 2 {
		goto t
	}
	y = h
	j = i
	k = 4
	l = 20
	J = x
	K = x
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	z = x
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	n = y
	o = J
	B = K
y:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(z == N) != 0 {
		goto z
	}
	c = n
A:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 26 {
		goto b
	}
	if p&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & -131078
	R = p
	S = P
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	T = R
	U = S
	V = base.B2i32(a4&64 == 0)
D:
	if V != 0 {
		goto E
	}
	W = 1
F:
	if W != 0 {
		goto G
	}
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		ae = h
		af = i
		ag = 0
		goto c
	}
	d = ac
	goto m
t:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = aG
	j = aL
	k = aH
	l = aI
	J = aJ
	K = aK
	goto u
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	ac = 0
	goto d
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aS
	goto w
x:
	aU = m.G0
	A = aU - 16
	m.G0 = A
	L = 12
	aV = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	n = aX
	o = A
	B = A + L
	goto y
z:
	O = 1
	m.StepsLeft = b - 1
	aZ = Fn4460(m, n, j, k, O, l, B)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == O {
		Y = n
		Z = k
		aa = l
		ab = 0
		goto e
	}
	c = aZ
	goto A
B:
	T = k
	U = l
	V = j
	goto D
b:
	q = int32(uint32(P-12) >> 2)
	C = 127
	a3 = base.B2i32(uint32(q) < uint32(C))
	if uint32(q) < uint32(C) {
		goto J
	}
	Q = C
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q<<19 | 1610612736
	R = a3
	S = q
	goto C
J:
	Q = q
	goto K
E:
	W = a1
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(z == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Y = c
		Z = T
		aa = U
		ab = X
		goto e
	}
	goto M
I:
	m.G0 = o + 16
	ac = c
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = base.F64_abs(E)
	D = base.B2i32(d == 0)
	goto o
p:
	if D != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		ae = d
		af = D
		ag = ad
		goto c
	}
	goto a
s:
	m.G0 = w + 16
	m.StepsLeft = b
	return d
}
func Fn5964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ah, ai, aj, ak, al, p, am, an, ao, d, D, q, ap, aq, ar int32
	var as, at, au, av, r, aw, i, ax, E, s, F, G, t, u, ay, H int32
	var v, az, aA, aB, aC, aD, w, aE, aF, aG, h, I, J, aH, aI, aJ int32
	var aK, aL, aM, aN, K, aO, L, aP, j, k, aQ, N, x, aR, aS, c int32
	var aT, y, O, aU, P, Q, aV, aW, aX, aY, aZ, a0, z, a1, a2, a3 int32
	var R, a4, A, a5, e, S, a6, f, B, a7, a8, a9, T, ba, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, bn, U, bo, bp, bq int32
	var V, W, br, X, bs, bt, l, bu, bv, Y, bw, bx, by, bz, bA, bB int32
	var Z, bC, bD, bE, bF, bG, aa, ab, bH, ac, n, bI, ad, ae, af, ag int32
	var bJ, bK, bL, bM, bN, bO, C, bP, bQ, bR int32
	o = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	d = l0
	D = o
	q = o
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	r = o
h:
	aw = m.G1
	if aw != 0 {
		goto i
	}
	i = base.B2i32(d&1 == 0)
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	t = d
	u = i
l:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(r == H) != 0 {
		goto m
	}
	A = t
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	e = A
	S = u
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	f = S
	B = q
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	ac = f
v:
	n = ac
a:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = am
	D = ao
	q = an
	goto f
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = af
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	r = av
	goto h
i:
	i = D
	goto j
k:
	if i != 0 {
		e = d
		S = i
		goto p
	}
	E = d >> 31
	s = d>>1 ^ E - E
	F = base.B2i32(1073741823 < uint32(s))
	if F != 0 {
		t = s
		u = F
		goto l
	}
	G = 1
	m.StepsLeft = b
	return s<<(uint(G)%32) | G
m:
	v = 0
	az = m.G1
	if az == 2 {
		goto x
	}
	h = 1073741824
	I = v
	J = v
y:
	aH = m.G1
	if aH == 2 {
		goto z
	}
	K = v
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	j = I
	k = J
C:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(K == N) != 0 {
		goto D
	}
	c = j
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		ad = t
		ae = u
		af = q
		ag = 0
		goto b
	}
	A = R
	goto n
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	h = aE
	I = aF
	J = aG
	goto y
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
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
	K = aN
	goto A
B:
	L = h >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aP
	k = L ^ h - L
	goto C
D:
	x = 1
	m.StepsLeft = b - 1
	aR = Fn3252(m, j, x, x)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == x {
		goto G
	}
	c = aR
	goto E
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&16384 != 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = k
	P = y
	Q = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Q
	if h < 0 {
		goto J
	}
K:
	R = c
	goto c
H:
	O = y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = O
	Q = k
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = P & -8193
	goto K
o:
	m.StepsLeft = b
	return A
q:
	f = 2
	B = base.B2i32(e == 0)
	goto r
s:
	if B != 0 {
		n = f
		goto a
	}
	if e&2 != 0 {
		n = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8&31 != 10 {
		n = f
		goto a
	}
	goto t
u:
	T = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	g = e
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	U = T
O:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto P
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	V = bq & 32
Q:
	if V != 0 {
		goto R
	}
	W = 1
S:
	if W != 0 {
		goto T
	}
	Y = g
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	bH = m.G1
	if bH == ab {
		ad = e
		ae = f
		af = B
		ag = ab
		goto b
	}
	ac = aa
	goto v
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	g = bg
	goto M
W:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Z
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = g
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + Z
	aa = 0
	goto d
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = bn
	goto O
P:
	V = T
	goto Q
R:
	W = bo
	goto S
T:
	br = m.G1
	X = 0
	if base.B2i32(br == X)|base.B2i32(U == X) != 0 {
		goto X
	}
	l = g
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
aa:
	Y = l
	goto U
X:
	m.StepsLeft = b - 1
	bs = Fn3264(m, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto W
	}
	l = bs
	goto Y
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bv | 8192
	goto aa
V:
	aa = Y
	goto d
w:
	m.StepsLeft = b
	return n
}
func Fn6010(m *base.Module, l0 int32, l1 int32) int32 {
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
	bC = Fn9788(m, d, i+8)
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
	a1 = Fn3299(m, G)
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
	a4 = Fn3267(m, q)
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
	a7 = Fn3303(m, h, r)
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
	bo = Fn5886(m, f, l, 139)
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
func Fn6032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ah, ai, aj, ak, al, o, am, an, ao, D, d, p, ap, aq, ar int32
	var as, at, au, av, q, aw, i, ax, E, r, F, G, s, t, ay, H int32
	var u, az, aA, aB, aC, aD, v, aE, aF, aG, h, I, J, aH, aI, aJ int32
	var aK, aL, aM, aN, K, aO, L, aP, j, k, aQ, N, w, aR, aS, c int32
	var aT, x, O, aU, P, Q, aV, aW, aX, aY, aZ, a0, y, a1, a2, a3 int32
	var R, a4, z, a5, S, e, a6, f, A, a7, a8, a9, T, ba, bb, bc int32
	var bd, be, bf, bg, g, bh, bi, bj, bk, bl, bm, bn, U, bo, bp, bq int32
	var V, W, br, X, bs, bt, l, bu, bv, Y, bw, bx, by, bz, bA, bB int32
	var Z, bC, bD, bE, bF, bG, aa, ab, bH, ac, n, bI, ad, ae, af, ag int32
	var bJ, bK, bL, bM, bN, bO, B, bP, bQ, bR int32
	C = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	D = l0
	d = l1
	p = C
f:
	ap = m.G1
	if ap == 2 {
		goto g
	}
	q = C
h:
	aw = m.G1
	if aw != 0 {
		goto i
	}
	i = base.B2i32(d&1 == 0)
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	s = i
	t = d
l:
	ay = m.G1
	H = 0
	if base.B2i32(ay == H)|base.B2i32(q == H) != 0 {
		goto m
	}
	z = s
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	S = z
	e = t
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	f = S
	A = p
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	ac = f
v:
	n = ac
a:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 12
	al = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = am
	d = ao
	p = an
	goto f
b:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 12
	m.StepsLeft = b
	return 0
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	q = av
	goto h
i:
	i = D
	goto j
k:
	if i != 0 {
		S = i
		e = d
		goto p
	}
	E = d >> 31
	r = d>>1 ^ E - E
	F = base.B2i32(1073741823 < uint32(r))
	if F != 0 {
		s = F
		t = r
		goto l
	}
	G = 1
	m.StepsLeft = b
	return r<<(uint(G)%32) | G
m:
	u = 0
	az = m.G1
	if az == 2 {
		goto x
	}
	h = 1073741824
	I = u
	J = u
y:
	aH = m.G1
	if aH == 2 {
		goto z
	}
	K = u
A:
	aO = m.G1
	if aO == 0 {
		goto B
	}
	j = I
	k = J
C:
	aQ = m.G1
	N = 0
	if base.B2i32(aQ == N)|base.B2i32(K == N) != 0 {
		goto D
	}
	c = j
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		ad = s
		ae = t
		af = p
		ag = 0
		goto b
	}
	z = R
	goto n
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	h = aE
	I = aF
	J = aG
	goto y
G:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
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
	K = aN
	goto A
B:
	L = h >> 31
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	j = aP
	k = L ^ h - L
	goto C
D:
	w = 1
	m.StepsLeft = b - 1
	aR = Fn3252(m, j, w, w)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == w {
		goto G
	}
	c = aR
	goto E
F:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&16384 != 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = k
	P = x
	Q = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Q
	if h < 0 {
		goto J
	}
K:
	R = c
	goto c
H:
	O = x&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = O
	Q = k
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = P & -8193
	goto K
o:
	m.StepsLeft = b
	return z
q:
	f = 2
	A = base.B2i32(e == 0)
	goto r
s:
	if A != 0 {
		n = f
		goto a
	}
	if e&2 != 0 {
		n = f
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a8&31 != 10 {
		n = f
		goto a
	}
	goto t
u:
	T = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	g = e
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	U = T
O:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto P
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	V = bq & 32
Q:
	if V != 0 {
		goto R
	}
	W = 1
S:
	if W != 0 {
		goto T
	}
	Y = g
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = 1
	bH = m.G1
	if bH == ab {
		ad = f
		ae = e
		af = A
		ag = ab
		goto b
	}
	ac = aa
	goto v
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	g = bg
	goto M
W:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Z
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = g
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + Z
	aa = 0
	goto d
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = bn
	goto O
P:
	V = T
	goto Q
R:
	W = bo
	goto S
T:
	br = m.G1
	X = 0
	if base.B2i32(br == X)|base.B2i32(U == X) != 0 {
		goto X
	}
	l = g
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
aa:
	Y = l
	goto U
X:
	m.StepsLeft = b - 1
	bs = Fn3264(m, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto W
	}
	l = bs
	goto Y
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bv | 8192
	goto aa
V:
	aa = Y
	goto d
w:
	m.StepsLeft = b
	return n
}
func Fn6044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ai, aj, ak, al, am, g, an, ao, ap, F, s, G, aq, ar, as int32
	var at, au, av, aw, t, ax, ay, u, H, az, v, h, i, aA, I, w int32
	var aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, x, j, k, l int32
	var J, K, aM, aN, aO, aP, aQ, aR, aS, y, aT, aU, z, L, aV, aW int32
	var aX, n, o, A, aY, N, O, aZ, a0, c, a1, a2, P, p, q, B int32
	var a3, Q, R, S, a4, T, U, V, W, a5, X, a6, a7, Y, Z, aa int32
	var ab, a8, a9, ba, bb, bc, bd, f, be, bf, bg, ac, bh, d, bi, C int32
	var bj, bk, bl, ad, bm, bn, ae, af, ag, bo, bp, bq, br, bs, bt, r int32
	var bu, bv, bw int32
	var bx, ah, by, D float64
	E = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	F = l0
	s = l1
	G = E
	ah = float64(0)
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	t = E
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	v = F
	h = s
	i = G
	D = ah
k:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(t == I) != 0 {
		goto l
	}
	d = h
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	C = i
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
a:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = an
	s = ap
	G = ao
	ah = bx
	goto g
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	t = aw
	goto i
j:
	ay = m.G0
	u = ay - 16
	m.G0 = u
	by = *(*float64)(unsafe.Add(a, uint32(s+12)))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	v = u
	h = H
	i = az
	D = by
	goto k
l:
	w = 0
	aB = m.G1
	if aB == 2 {
		goto t
	}
	x = h
	j = i
	k = 4
	l = 20
	J = w
	K = w
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	y = w
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	n = x
	o = J
	A = K
y:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(y == N) != 0 {
		goto z
	}
	c = n
A:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 26 {
		goto b
	}
	if p&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & -131078
	R = p
	S = P
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	T = R
	U = S
	V = base.B2i32(a4&64 == 0)
D:
	if V != 0 {
		goto E
	}
	W = 1
F:
	if W != 0 {
		goto G
	}
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		ae = h
		af = i
		ag = 0
		goto c
	}
	d = ac
	goto m
t:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aG
	j = aL
	k = aH
	l = aI
	J = aJ
	K = aK
	goto u
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	ac = 0
	goto d
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto w
x:
	aU = m.G0
	z = aU - 16
	m.G0 = z
	L = 12
	aV = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	n = aX
	o = z
	A = z + L
	goto y
z:
	O = 1
	m.StepsLeft = b - 1
	aZ = Fn4460(m, n, j, k, O, l, A)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == O {
		Y = n
		Z = k
		aa = l
		ab = 0
		goto e
	}
	c = aZ
	goto A
B:
	T = k
	U = l
	V = j
	goto D
b:
	q = int32(uint32(P-12) >> 2)
	B = 127
	a3 = base.B2i32(uint32(q) < uint32(B))
	if uint32(q) < uint32(B) {
		goto J
	}
	Q = B
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q<<19 | 1610612736
	R = a3
	S = q
	goto C
J:
	Q = q
	goto K
E:
	W = a1
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(y == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Y = c
		Z = T
		aa = U
		ab = X
		goto e
	}
	goto M
I:
	m.G0 = o + 16
	ac = c
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = base.F64_abs(D)
	C = base.B2i32(d == 0)
	goto o
p:
	if C != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		ae = d
		af = C
		ag = ad
		goto c
	}
	goto a
s:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
}
func Fn6045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ai, aj, ak, al, am, g, an, ao, ap, F, s, G, aq, ar, as int32
	var at, au, av, aw, t, ax, ay, u, H, az, v, h, i, aA, I, w int32
	var aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, x, j, k, l int32
	var J, K, aM, aN, aO, aP, aQ, aR, aS, y, aT, aU, z, L, aV, aW int32
	var aX, n, o, A, aY, N, O, aZ, a0, c, a1, a2, P, p, q, B int32
	var a3, Q, R, S, a4, T, U, V, W, a5, X, a6, a7, Y, Z, aa int32
	var ab, a8, a9, ba, bb, bc, bd, f, be, bf, bg, ac, bh, d, bi, C int32
	var bj, bk, bl, ad, bm, bn, ae, af, ag, bo, bp, bq, br, bs, bt, r int32
	var bu, bv, bw int32
	var bx, ah, by, D float64
	E = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	F = l0
	s = l1
	G = E
	ah = float64(0)
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	t = E
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	v = F
	h = s
	i = G
	D = ah
k:
	aA = m.G1
	I = 0
	if base.B2i32(aA == I)|base.B2i32(t == I) != 0 {
		goto l
	}
	d = h
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	C = i
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
a:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 20
	am = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = an
	s = ap
	G = ao
	ah = bx
	goto g
c:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ag
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*float64)(unsafe.Add(a, uint32(r)+12)) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 20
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
	t = aw
	goto i
j:
	ay = m.G0
	u = ay - 16
	m.G0 = u
	by = *(*float64)(unsafe.Add(a, uint32(s+12)))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = H
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	v = u
	h = H
	i = az
	D = by
	goto k
l:
	w = 0
	aB = m.G1
	if aB == 2 {
		goto t
	}
	x = h
	j = i
	k = 4
	l = 20
	J = w
	K = w
u:
	aM = m.G1
	if aM == 2 {
		goto v
	}
	y = w
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	n = x
	o = J
	A = K
y:
	aY = m.G1
	N = 0
	if base.B2i32(aY == N)|base.B2i32(y == N) != 0 {
		goto z
	}
	c = n
A:
	a1 = m.G1
	a2 = m.G1
	if a2 != 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c&3 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p&31 != 26 {
		goto b
	}
	if p&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p & -131078
	R = p
	S = P
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	T = R
	U = S
	V = base.B2i32(a4&64 == 0)
D:
	if V != 0 {
		goto E
	}
	W = 1
F:
	if W != 0 {
		goto G
	}
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bh = m.G1
	if bh == 1 {
		ae = h
		af = i
		ag = 0
		goto c
	}
	d = ac
	goto m
t:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = aG
	j = aL
	k = aH
	l = aI
	J = aJ
	K = aK
	goto u
e:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 24
	ac = 0
	goto d
v:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	y = aS
	goto w
x:
	aU = m.G0
	z = aU - 16
	m.G0 = z
	L = 12
	aV = *(*int32)(unsafe.Add(a, uint32(x+28)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+L)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+328)))
	n = aX
	o = z
	A = z + L
	goto y
z:
	O = 1
	m.StepsLeft = b - 1
	aZ = Fn4460(m, n, j, k, O, l, A)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == O {
		Y = n
		Z = k
		aa = l
		ab = 0
		goto e
	}
	c = aZ
	goto A
B:
	T = k
	U = l
	V = j
	goto D
b:
	q = int32(uint32(P-12) >> 2)
	B = 127
	a3 = base.B2i32(uint32(q) < uint32(B))
	if uint32(q) < uint32(B) {
		goto J
	}
	Q = B
K:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q<<19 | 1610612736
	R = a3
	S = q
	goto C
J:
	Q = q
	goto K
E:
	W = a1
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(y == 1) != 0 {
		goto L
	}
M:
	goto H
L:
	m.StepsLeft = b - 1
	Fn4461(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		Y = c
		Z = T
		aa = U
		ab = X
		goto e
	}
	goto M
I:
	m.G0 = o + 16
	ac = c
	goto d
n:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = base.F64_neg(D)
	C = base.B2i32(d == 0)
	goto o
p:
	if C != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bk&8 != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn8431(m, d)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bm = m.G1
	if bm == ad {
		ae = d
		af = C
		ag = ad
		goto c
	}
	goto a
s:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
}
func Fn6093(m *base.Module, l0 int32) int32 {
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
	aa = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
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
	aY = 17977833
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
	W = int32(*(*uint8)(unsafe.Add(b, _consts[60])))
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
	aU = 17977825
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
	O = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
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
	aM = 17977809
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
	J = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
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
	aI = 17977801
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
	F = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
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
	aE = 17977793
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[64])))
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
	ag = 17977745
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
	B = int32(*(*uint8)(unsafe.Add(b, _consts[65])))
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
	aA = 17977785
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
	x = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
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
	aw = 17977777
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
	p = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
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
	ao = 17977761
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
	t = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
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
	as = 17977769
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
	k = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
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
	ak = 17977753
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
	S = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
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
	aQ = 17977817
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
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, t, u, v, w, x, d, y, z, A, B, C, g, i, e, j int32
	var l, D, E, F, G, H, I, J, n, K, L, k, N, o, O, P int32
	var b, Q, p, q, r, R, S, T, U, V, W, X, Y, f, Z, aa int32
	var ab int32
	var s, ac, ad int64
	h = 0
	t = m.G1
	if t == 2 {
		goto a
	}
	g = l0
	i = l1
	e = l2
	j = h
	l = h
b:
	D = m.G1
	if D == 2 {
		goto c
	}
	n = h
d:
	K = m.G1
	if K == 0 {
		goto e
	}
	k = l
f:
	N = m.G1
	o = 0
	if base.B2i32(N == o)|base.B2i32(n == o) != 0 {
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
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w - 20
	x = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = y
	i = z
	e = A
	j = B
	l = C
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
	f = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab + 20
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
	n = J
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(g+204)))
	k = L
	goto f
g:
	m.StepsLeft = c - 1
	O = Fn5868(m, k, 43, 36)
	a = m.M
	c = m.StepsLeft
	P = m.G1
	if P == 1 {
		goto j
	}
	b = O
	goto h
i:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = s
	*(*int64)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	ac = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ad
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q + r
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R&32767 | S<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	m.StepsLeft = c
	return b
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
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
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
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
	i = y
	j = z
	e = A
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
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
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn5868(m, h, 24, 36)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 6144
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+32))) = j
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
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
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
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
	i = y
	j = z
	e = A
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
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
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn5868(m, h, 75, 32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 19200
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn6309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, t, u, v, w, d, x, y, z, A, B, g, i, j, e int32
	var l, C, D, E, F, G, H, I, n, J, K, h, L, o, N, O int32
	var b, P, p, q, Q, R, S, T, U, V, W, X, f, Y, Z, aa int32
	var r, ab, ac int64
	k = 0
	s = m.G1
	if s == 2 {
		goto a
	}
	g = l0
	i = l1
	j = l2
	e = l3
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
	h = l
f:
	L = m.G1
	o = 0
	if base.B2i32(L == o)|base.B2i32(n == o) != 0 {
		goto g
	}
	b = h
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
	i = y
	j = z
	e = A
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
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
	h = K
	goto f
g:
	m.StepsLeft = c - 1
	N = Fn5868(m, h, 76, 32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 19456
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	p = g + 208
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&32767 | R<<15
	m.StepsLeft = c
	return b
}
func Fn6448(m *base.Module, l0 int32) int32 {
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
	if n == 18074624 {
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
	Fn4019(m, h, 18074624)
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
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16892237)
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
func Fn6455(m *base.Module, l0 int32) int32 {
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
	if n == 18074432 {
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
	Fn4019(m, h, 18074432)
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
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16883506)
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
func Fn6456(m *base.Module, l0 int32) int32 {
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
	if n == 18074432 {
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
	Fn4019(m, h, 18074432)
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
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16883506)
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
func Fn6492(m *base.Module, l0 int32) int32 {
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
	if n == 18074624 {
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
	Fn4019(m, h, 18074624)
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
	aa = *(*int32)(unsafe.Add(a, uint32(w+12)))
	m.StepsLeft = b
	return aa
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16892237)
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
func Fn6500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Y, Z, aa, ab, ac, g, ad, ae, af, ag, h, v, L, i, ah int32
	var ai, aj, ak, al, am, an, j, ao, ap, k, l, n, aq, N, ar, as int32
	var o, at, au, p, av, w, aw, ax, ay, az, aA, x, aB, aC, aD, c int32
	var y, O, aE, aF, aG, aH, aI, aJ, aK, q, aL, P, d, Q, aM, z int32
	var aN, R, S, A, aO, T, aP, aQ, r, aR, e, f, aS, aT, U, aU int32
	var V, B, C, aV, aW, aX, D, E, F, aY, aZ, a0, a1, a2, a3, G int32
	var a4, a5, a6, W, a7, a8, s, a9, ba, H, bb, bc, bd, X, be, I int32
	var J, K, bf, bg, bh, bi, bj, bk, t, bl, bm, bn int32
	u = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	h = l0
	v = l1
	L = u
	i = u
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	j = u
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	l = v
	n = L
i:
	aq = m.G1
	N = 0
	if base.B2i32(aq == N)|base.B2i32(j == N) != 0 {
		goto j
	}
	o = l
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	p = o
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	s = p
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	H = i
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	X = s
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ad
	v = ag
	L = ae
	i = af
	goto e
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = K
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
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
	j = an
	goto g
h:
	ap = m.G0
	k = ap - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	l = k + 12
	n = k
	goto i
j:
	m.StepsLeft = b - 1
	ar = Fn7957(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		I = l
		J = i
		K = 0
		goto b
	}
	o = ar
	goto k
l:
	if o != 0 {
		s = o
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = au
	goto m
n:
	w = 0
	aw = m.G1
	if aw == 2 {
		goto w
	}
	c = h
	y = p
	O = w
x:
	aE = m.G1
	if aE == 2 {
		goto y
	}
	q = w
z:
	aL = m.G1
	if aL == 0 {
		goto A
	}
	d = O
	Q = w
B:
	aM = m.G1
	if aM == 0 {
		goto C
	}
	A = d
D:
	aO = m.G1
	T = 0
	if base.B2i32(aO == T)|base.B2i32(q == T) != 0 {
		goto E
	}
	r = A
F:
	aR = m.G1
	if base.B2i32(aR == 0)&base.B2i32(r != 10) != 0 {
		B = c
		C = r
		goto G
	}
	e = c
	f = r
a:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
	V = f
I:
	B = e
	C = V
G:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 2) != 0 {
		goto J
	}
K:
	aX = m.G1
	if aX == 0 {
		goto L
	}
M:
	W = 1
	a7 = m.G1
	if a7 == W {
		I = p
		J = i
		K = W
		goto b
	}
	goto o
w:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aB
	y = aD
	O = aC
	goto x
c:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = F
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 12
	goto M
y:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	q = aK
	goto z
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	d = P
	Q = base.B2i32(P&8223 != 8194)
	goto B
C:
	if Q == 0 {
		goto N
	}
	if c == 0 {
		e = c
		f = d
		goto a
	}
	if c&3 != 0 {
		e = c
		f = d
		goto a
	}
	S = base.B2i32(d&31 != 3)
	if d&31 != 3 {
		e = c
		f = S
		goto a
	}
	A = S
	goto D
N:
	z = *(*int32)(unsafe.Add(a, uint32(c+68)))
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if aN&30 == 2 {
		goto O
	}
	R = c
P:
	e = R
	f = z
	goto a
O:
	R = z
	goto P
E:
	m.StepsLeft = b - 1
	aP = Fn7536(m, 16978003, 41)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		D = c
		E = A
		F = 0
		goto c
	}
	r = aP
	goto F
H:
	m.StepsLeft = b - 1
	aT = Fn7536(m, 16977815, 40)
	a = m.M
	b = m.StepsLeft
	U = 1
	aU = m.G1
	if aU == U {
		D = e
		E = f
		F = U
		goto c
	}
	V = aT
	goto I
J:
	m.StepsLeft = b - 1
	Fn4121(m, C, B, y)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		D = B
		E = C
		F = 2
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ba = *(*int32)(unsafe.Add(a, _consts[71]))
	H = ba
	goto s
t:
	m.StepsLeft = b - 1
	bc = Fn6512(m, h, s, H, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		I = s
		J = H
		K = 2
		goto b
	}
	X = bc
	goto u
v:
	m.G0 = n + 16
	m.StepsLeft = b
	return X
}
func Fn6501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Z, aa, ab, ac, ad, g, ae, af, ag, ah, h, v, L, i, ai int32
	var aj, ak, al, am, an, ao, j, ap, aq, k, l, n, ar, N, as, at int32
	var o, au, av, p, aw, w, ax, ay, az, aA, aB, x, aC, aD, aE, c int32
	var y, O, aF, aG, aH, aI, aJ, aK, aL, q, aM, P, d, Q, aN, z int32
	var aO, R, S, A, aP, T, aQ, aR, r, aS, e, f, aT, aU, U, aV int32
	var V, B, C, aW, aX, aY, D, E, F, aZ, a0, a1, a2, a3, a4, G int32
	var a5, a6, a7, W, a8, a9, s, ba, bb, H, bc, X, bd, be, Y, bf int32
	var I, J, K, bg, bh, bi, bj, bk, bl, t, bm, bn, bo int32
	u = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	h = l0
	v = l1
	L = u
	i = u
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	j = u
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	l = v
	n = L
i:
	ar = m.G1
	N = 0
	if base.B2i32(ar == N)|base.B2i32(j == N) != 0 {
		goto j
	}
	o = l
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	p = o
m:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	s = p
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	H = i
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	Y = s
u:
	bf = m.G1
	if bf == 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ae
	v = ah
	L = af
	i = ag
	goto e
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = K
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 16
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
	j = ao
	goto g
h:
	aq = m.G0
	k = aq - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	l = k + 12
	n = k
	goto i
j:
	m.StepsLeft = b - 1
	as = Fn7957(m, l)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		I = l
		J = i
		K = 0
		goto b
	}
	o = as
	goto k
l:
	if o != 0 {
		s = o
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = av
	goto m
n:
	w = 0
	ax = m.G1
	if ax == 2 {
		goto w
	}
	c = h
	y = p
	O = w
x:
	aF = m.G1
	if aF == 2 {
		goto y
	}
	q = w
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	d = O
	Q = w
B:
	aN = m.G1
	if aN == 0 {
		goto C
	}
	A = d
D:
	aP = m.G1
	T = 0
	if base.B2i32(aP == T)|base.B2i32(q == T) != 0 {
		goto E
	}
	r = A
F:
	aS = m.G1
	if base.B2i32(aS == 0)&base.B2i32(r != 10) != 0 {
		B = c
		C = r
		goto G
	}
	e = c
	f = r
a:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
	V = f
I:
	B = e
	C = V
G:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(q == 2) != 0 {
		goto J
	}
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
M:
	W = 1
	a8 = m.G1
	if a8 == W {
		I = p
		J = i
		K = W
		goto b
	}
	goto o
w:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 12
	aB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aC
	y = aE
	O = aD
	goto x
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = F
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = D
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = E
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	goto M
y:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	q = aL
	goto z
A:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	d = P
	Q = base.B2i32(P&8223 != 8194)
	goto B
C:
	if Q == 0 {
		goto N
	}
	if c == 0 {
		e = c
		f = d
		goto a
	}
	if c&3 != 0 {
		e = c
		f = d
		goto a
	}
	S = base.B2i32(d&31 != 3)
	if d&31 != 3 {
		e = c
		f = S
		goto a
	}
	A = S
	goto D
N:
	z = *(*int32)(unsafe.Add(a, uint32(c+68)))
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO&30 == 2 {
		goto O
	}
	R = c
P:
	e = R
	f = z
	goto a
O:
	R = z
	goto P
E:
	m.StepsLeft = b - 1
	aQ = Fn7536(m, 16978003, 41)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		D = c
		E = A
		F = 0
		goto c
	}
	r = aQ
	goto F
H:
	m.StepsLeft = b - 1
	aU = Fn7536(m, 16977815, 40)
	a = m.M
	b = m.StepsLeft
	U = 1
	aV = m.G1
	if aV == U {
		D = e
		E = f
		F = U
		goto c
	}
	V = aU
	goto I
J:
	m.StepsLeft = b - 1
	Fn4121(m, C, B, y)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		D = B
		E = C
		F = 2
		goto c
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bb = *(*int32)(unsafe.Add(a, _consts[71]))
	H = bb
	goto s
t:
	X = 1
	m.StepsLeft = b - 1
	bd = Fn6512(m, h, s, H, X)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == X {
		I = s
		J = H
		K = 2
		goto b
	}
	Y = bd
	goto u
v:
	m.G0 = n + 16
	m.StepsLeft = b
	return Y
}
func Fn6543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn6539(m, i, f, g)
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
	aA = *(*int32)(unsafe.Add(a, _consts[72]))
	l = aA
	goto E
F:
	m.StepsLeft = b - 1
	aC = Fn4463(m, l, 8, 40)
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
	aS = Fn4775(m, t, f, g)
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
func Fn6595(m *base.Module, l0 int32) int32 {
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
	Fn4020(m, c, 16799999)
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
func Fn6755(m *base.Module, l0 int32) {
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
	Fn4514(m, j)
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
	q = *(*int32)(unsafe.Add(a, _consts[35]))
	an = *(*int32)(unsafe.Add(a, _consts[28]))
	if an == f {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if ap != 0 {
		d = f
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[73]))
	if aq != 0 {
		d = f
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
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
	E = *(*int32)(unsafe.Add(a, _consts[28]))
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
	aw = Fn4448(m, u)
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
	t = *(*int32)(unsafe.Add(a, _consts[2]))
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
	av = *(*int32)(unsafe.Add(a, _consts[48]))
	if av == 0 {
		goto E
	}
	goto C
q:
	m.StepsLeft = b - 1
	aC = Fn7464(m, v, l, w)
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
func Fn6860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, A, B, C, g, D, E, F, G, j, c, n, o, H int32
	var I, J, K, L, N, O, k, P, Q, p, q, d, e, r, R, S int32
	var s, t, T, U, u, h, V, l, W, X, Y, Z, v, aa, ab, w int32
	var x, ac, ad, ae, af, ag, ah, i, ai, aj, ak int32
	_ = Z
	f = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	j = l0
	c = l1
	n = f
	o = f
d:
	H = m.G1
	if H == 2 {
		goto e
	}
	k = f
f:
	P = m.G1
	if P == 0 {
		goto g
	}
	d = n
	e = o
	r = f
h:
	R = m.G1
	if R == 0 {
		goto i
	}
j:
	S = m.G1
	s = 0
	if base.B2i32(S == s)|base.B2i32(k == s) != 0 {
		goto k
	}
	u = d
l:
	h = u
m:
	V = m.G1
	if V == 0 {
		goto n
	}
	l = h
o:
	W = m.G1
	if W == 0 {
		goto p
	}
q:
	Y = m.G1
	if base.B2i32(Y == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
a:
	ab = m.G1
	if ab == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = D
	c = E
	n = F
	o = G
	goto d
b:
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 4
	ah = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 16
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
	k = O
	goto f
g:
	Q = m.G0
	p = Q - 16
	m.G0 = p
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	d = q
	e = p
	r = base.B2i32(q&1 == 0)
	goto h
i:
	if r == 0 {
		h = d - 2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto j
k:
	t = 1
	m.StepsLeft = b - 1
	T = Fn8625(m, d, 45, t, e)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == t {
		w = d
		x = 0
		goto b
	}
	u = T
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	l = base.B2i32(h != 1)
	goto o
p:
	if l != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	goto q
r:
	m.StepsLeft = b - 1
	Z = Fn8777(m, j)
	a = m.M
	b = m.StepsLeft
	v = 1
	aa = m.G1
	if aa == v {
		w = l
		x = v
		goto b
	}
	goto a
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return 0
}
func Fn6869(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, W, X, Y, Z, n, aa, ab, ac, c, v, w, ad, ae, af int32
	var ag, ah, ai, aj, o, ak, x, d, al, am, p, f, an, y, z, ao int32
	var ap, aq, ar, as, A, at, au, e, B, av, aw, ax, ay, az, aA, aB int32
	var q, aC, g, aD, C, D, E, F, G, r, h, aE, H, aF, aG, s int32
	var aH, i, I, aI, aJ, J, aK, K, aL, L, N, O, aM, aN, aO, aP int32
	var aQ, aR, P, aS, aT, aU, j, aV, t, aW, aX, k, aY, aZ, Q, a0 int32
	var R, a1, S, T, U, a2, a3, a4, a5, a6, a7, u, a8, a9, ba int32
	l = 0
	V = m.G1
	if V == 2 {
		goto f
	}
	c = l0
	v = l
	w = l
g:
	ad = m.G1
	if ad == 2 {
		goto h
	}
	o = l
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	p = v
	f = w
k:
	an = m.G1
	y = 0
	if base.B2i32(an == y)|base.B2i32(o == y) != 0 {
		goto l
	}
	t = f
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	k = c
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
	R = k
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 12
	Z = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = aa
	v = ab
	w = ac
	goto g
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = U
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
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
	o = aj
	goto i
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	d = c + 4
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = al
	f = am
	goto k
d:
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
	x = 18726620
v:
	d = x
	goto a
t:
	d = 18725120
	goto a
s:
	d = 18725116
	goto a
u:
	x = 18725052
	goto v
l:
	z = 0
	ao = m.G1
	if ao == 2 {
		goto w
	}
	e = f
	B = z
x:
	av = m.G1
	if av == 2 {
		goto y
	}
	q = z
z:
	aC = m.G1
	if aC != 0 {
		goto A
	}
	g = base.B2i32(e&1 == 0)
B:
	aD = m.G1
	if aD == 0 {
		goto C
	}
	r = e
	h = g
D:
	aE = m.G1
	H = 0
	if base.B2i32(aE == H)|base.B2i32(q == H) != 0 {
		goto E
	}
	s = r
F:
	aH = m.G1
	if aH == 0 {
		goto G
	}
	i = s
	I = h
H:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	K = i
J:
	aL = m.G1
	if aL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aV = m.G1
	if aV == 1 {
		S = c
		T = f
		U = 0
		goto c
	}
	t = j
	goto m
w:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 8
	as = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = at
	B = au
	goto x
e:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 8
	j = 0
	goto b
y:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto z
A:
	g = B
	goto B
C:
	if g != 0 {
		i = e
		I = g
		goto H
	}
	C = 0
	D = e >> 1
	E = C - D
	F = base.B2i32(D == -1073741824)
	if F != C {
		r = F
		h = E
		goto D
	}
	G = 1
	j = E<<(uint(G)%32) | G
	goto b
E:
	m.StepsLeft = b - 1
	aF = Fn3269(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		L = r
		N = h
		O = 0
		goto e
	}
	s = aF
	goto F
G:
	j = s
	goto b
I:
	m.StepsLeft = b - 1
	aJ = Fn3308(m, i)
	a = m.M
	b = m.StepsLeft
	J = 1
	aK = m.G1
	if aK == J {
		L = i
		N = I
		O = J
		goto e
	}
	K = aJ
	goto J
K:
	j = K
	goto b
n:
	aX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = aX
	goto o
p:
	m.StepsLeft = b - 1
	aZ = Fn6870(m, p, t, k)
	a = m.M
	b = m.StepsLeft
	Q = 1
	a0 = m.G1
	if a0 == Q {
		S = k
		T = t
		U = Q
		goto c
	}
	R = aZ
	goto q
r:
	m.StepsLeft = b
	return R
}
func Fn6962(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, U, V, W, X, Y, p, Z, aa, ab, b, z, A, ac, ad, ae int32
	var af, ag, ah, ai, q, aj, B, d, e, ak, al, am, r, an, s, C int32
	var ao, g, h, ap, D, E, aq, ar, as, at, au, t, av, aw, ax, i int32
	var u, j, ay, az, aA, aB, aC, aD, aE, v, aF, F, aG, aH, k, aI int32
	var G, aJ, aK, H, I, aL, aM, aN, aO, aP, aQ, w, aR, aS, aT, J int32
	var aU, K, l, f, n, aV, L, N, O, aW, aX, x, aY, P, aZ, a0 int32
	var Q, R, S, T, a1, a2, a3, a4, a5, a6, y, a7, a8, a9 int32
	o = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	b = l0
	z = o
	A = o
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	q = o
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	d = z
	e = A
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	g = b
	h = e
l:
	ap = m.G1
	D = 0
	if base.B2i32(ap == D)|base.B2i32(q == D) != 0 {
		goto m
	}
	K = d
n:
	l = g
	f = K
	n = h
a:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	L = l
	N = f
	O = n
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	x = L
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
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
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b = Z
	z = ab
	A = aa
	goto f
b:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = T
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	m.StepsLeft = c
	return 0
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	q = ai
	goto h
i:
	B = 2
	d = B
	e = base.B2i32(b == B)
	goto j
k:
	if e != 0 {
		l = b
		f = d
		n = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if al == 0 {
		L = b
		N = d
		O = e
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if am&32 == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+44)))
	s = *(*int32)(unsafe.Add(a, uint32(an)))
	if s == -1 {
		l = b
		f = d
		n = s
		goto a
	}
	C = s
w:
	ao = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = ao
	h = C
	goto l
v:
	r = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if r != -1 {
		C = r
		goto w
	}
	l = b
	f = d
	n = r
	goto a
m:
	E = 0
	aq = m.G1
	if aq == 2 {
		goto x
	}
	i = g
	u = E
	j = h
y:
	ay = m.G1
	if ay == 2 {
		goto z
	}
	v = E
A:
	aF = m.G1
	F = 0
	if base.B2i32(aF == F)|base.B2i32(v == F) != 0 {
		goto B
	}
	k = j
C:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(v == 1) != 0 {
		goto D
	}
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aU = m.G1
	if aU == 1 {
		Q = g
		R = d
		S = h
		T = 0
		goto b
	}
	K = J
	goto n
x:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 12
	au = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = av
	u = aw
	j = ax
	goto y
d:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = I
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = H
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	J = 0
	goto c
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	v = aE
	goto A
B:
	m.StepsLeft = c - 1
	aG = Fn7622(m, i, u, j)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = j
		I = 0
		goto d
	}
	k = aG
	goto C
D:
	m.StepsLeft = c - 1
	Fn7608(m, k, i)
	a = m.M
	c = m.StepsLeft
	G = 1
	aJ = m.G1
	if aJ == G {
		H = k
		I = G
		goto d
	}
	goto E
F:
	J = k
	goto c
o:
	m.StepsLeft = c
	return f
q:
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	x = aX
	goto r
s:
	m.StepsLeft = c - 1
	Fn3993(m, x, 16910062, 0)
	a = m.M
	c = m.StepsLeft
	P = 1
	aZ = m.G1
	if aZ == P {
		Q = x
		R = N
		S = O
		T = P
		goto b
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6976(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a4, a5, a6, a7, a8, t, a9, ba, bb, g, H, u, bc, bd, be int32
	var bf, bg, bh, bi, I, bj, bk, h, bl, c, bm, i, bn, v, j, k int32
	var bo, l, w, x, bp, J, K, bq, br, y, n, z, bs, L, A, N int32
	var d, B, O, P, Q, R, S, T, U, V, C, bt, bu, bv, bw, bx int32
	var by, D, bz, bA, bB int32
	var W, X, Y, Z, aa, ab, E, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, F, as, at, au, e, bC, av, bD, aw int64
	var bE, ax, bF, ay, bG, az, bH, aA, bI, G, aB, o, aC, aD, p, aE int64
	var f, aF, aG, q, aH, aI, aJ, aK, r, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	s = 0
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	g = l0
	H = s
	u = s
j:
	bc = m.G1
	if bc == 2 {
		goto k
	}
	I = s
l:
	bj = m.G1
	if bj == 0 {
		goto m
	}
	h = H
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	l = g
	w = h
	x = u
p:
	bp = m.G1
	J = 0
	if base.B2i32(bp == J)|base.B2i32(I == J) != 0 {
		goto q
	}
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	y = l
	n = w
	z = x
b:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g = a9
	H = ba
	u = bb
	goto j
u:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = K
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = x
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	m.StepsLeft = b
	return 0
k:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	I = bi
	goto l
m:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	h = base.B2i32(bk&2 == 0)
	goto n
o:
	if h != 0 {
		j = h
		k = u
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bm = base.B2i32(c == 0)
	if c == 0 {
		j = bm
		k = c
		goto a
	}
	i = c + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bn&32 == 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		y = g
		n = v
		z = c
		goto b
	}
	j = v
	k = c
a:
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	l = bo
	w = j
	x = k
	goto p
v:
	if i == 0 {
		j = i
		k = c
		goto a
	}
	y = g
	n = i
	z = c
	goto b
q:
	K = 0
	m.StepsLeft = b - 1
	Fn3993(m, l, 16832559, K)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto u
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(y+72)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	W = *(*int64)(unsafe.Add(a, _consts[75]))
	X = W ^ 7816392313619706465
	Y = W ^ 8317987319222330741
	N = A & -8
	d = n + N
	Z = *(*int64)(unsafe.Add(a, _consts[76]))
	aa = Z ^ 8387220255154660723
	ab = Z ^ 7237128888997146477
	if N != 0 {
		goto w
	}
	F = ab
	as = X
	at = Y
	au = aa
x:
	e = base.I64_extend_i32_u(A) << 56
	switch A&7 - 1 {
	case 0:
		aA = e
		goto c
	case 1:
		az = e
		goto d
	case 2:
		ay = e
		goto e
	case 3:
		ax = e
		goto f
	case 4:
		aw = e
		goto g
	case 5:
		av = e
		goto h
	case 6:
		goto y
	default:
		G = e
	}
z:
	aB = G ^ au
	o = 16
	aC = as + aB
	aD = base.I64_rotl(aB, o) ^ aC
	p = 21
	aE = F + at
	f = 32
	aF = aD + base.I64_rotl(aE, f)
	aG = base.I64_rotl(aD, p) ^ aF
	q = 13
	aH = aE ^ base.I64_rotl(F, q)
	aI = aC + aH
	aJ = base.I64_rotl(aI, f) ^ 255 + aG
	aK = base.I64_rotl(aG, o) ^ aJ
	r = 17
	aL = aI ^ base.I64_rotl(aH, r)
	aM = aL + (G ^ aF)
	aN = base.I64_rotl(aM, f) + aK
	aO = base.I64_rotl(aK, p) ^ aN
	aP = aM ^ base.I64_rotl(aL, q)
	aQ = aP + aJ
	aR = base.I64_rotl(aQ, f) + aO
	aS = base.I64_rotl(aO, o) ^ aR
	aT = base.I64_rotl(aP, r) ^ aQ
	aU = aT + aN
	aV = base.I64_rotl(aU, f) + aS
	aW = base.I64_rotl(aS, p) ^ aV
	aX = base.I64_rotl(aT, q) ^ aU
	aY = aX + aR
	aZ = base.I64_rotl(aY, f) + aW
	a0 = base.I64_rotl(aX, r) ^ aY
	a1 = base.I64_rotl(a0, q) ^ (a0 + aV)
	a2 = a1 + aZ
	a3 = base.I64_rotl(base.I64_rotl(aW, o)^aZ, p) ^ base.I64_rotl(a1, r) ^ base.I64_rotl(a2, f) ^ a2
	P = L + base.I32_wrap_i64(int64(uint64(a3)>>(uint(f)%64))^a3)
	Q = int32(uint32(P*-862048943)>>15) | P*1520566272 ^ L
	R = int32(uint32(Q*461845907)>>21) | Q*967612416
	S = 16
	T = (int32(uint32(R)>>(uint(S)%32)) ^ R) * -2048144789
	U = (int32(uint32(T)>>13) ^ T) * -1028477387
	V = int32(uint32(U)>>(uint(S)%32)) ^ U
	C = 1
	m.StepsLeft = b
	return (int32(uint32(V)>>(uint(C)%32))&1073741824|V&1073741823)<<(uint(C)%32) | C
w:
	B = n
	E = ab
	ac = X
	ad = Y
	ae = aa
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int64)(unsafe.Add(a, uint32(B)))
	ag = af ^ ae
	ah = ag + ac
	ai = E + ad
	aj = ai ^ base.I64_rotl(E, int64(13))
	ak = ah + aj
	al = ak ^ base.I64_rotl(aj, int64(17))
	am = base.I64_rotl(ag, int64(16)) ^ ah
	an = 32
	ao = am + base.I64_rotl(ai, an)
	ap = base.I64_rotl(am, int64(21)) ^ ao
	aq = base.I64_rotl(ak, an)
	ar = af ^ ao
	O = B + 8
	if O != d {
		B = O
		E = al
		ac = aq
		ad = ar
		ae = ap
		goto A
	}
	F = al
	as = aq
	at = ar
	au = ap
	goto x
c:
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = aA | bI
	goto z
d:
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aA = bH<<8 | az
	goto c
e:
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	az = bG<<16 | ay
	goto d
f:
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ay = bF<<24 | ax
	goto e
g:
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ax = bE<<32 | aw
	goto f
h:
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aw = bD<<40 | av
	goto g
y:
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	av = bC<<48 | e
	goto h
}
func Fn6993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ah, ai, aj, ak, al, s, am, an, ao, G, H, I, ap, aq, ar int32
	var as, at, au, av, t, aw, ax, f, ay, d, az, aA, aB, aC, J, aD int32
	var aE, u, aF, K, aG, v, aH, aI, L, g, aJ, aK, N, aL, aM, O int32
	var P, w, aN, aO, j, c, h, e, aP, aQ, aR, x, aS, y, Q, aT int32
	var k, l, aU, R, S, aV, aW, aX, aY, aZ, z, a0, a1, a2, n, A int32
	var o, a3, a4, a5, a6, a7, a8, a9, B, ba, T, bb, bc, p, bd, U int32
	var be, bf, V, W, bg, bh, bi, bj, bk, bl, C, bm, bn, bo, X, bp int32
	var Y, q, r, i, bq, Z, aa, ab, br, bs, D, bt, ac, bu, bv, ad int32
	var ae, af, ag, bw, bx, by, bz, bA, bB, E, bC, bD, bE int32
	F = 0
	ah = m.G1
	if ah == 2 {
		goto i
	}
	G = l0
	H = l1
	I = F
j:
	ap = m.G1
	if ap == 2 {
		goto k
	}
	t = F
l:
	aw = m.G1
	if aw == 0 {
		goto m
	}
	c = G
	h = H
	e = I
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	k = c
	l = h
p:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)|base.B2i32(t == R) != 0 {
		goto q
	}
	Y = e
r:
	q = k
	r = l
	i = Y
a:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	Z = q
	aa = r
	ab = i
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	D = Z
v:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	bv = m.G1
	if bv == 0 {
		goto y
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
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	G = am
	H = ao
	I = an
	goto j
d:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ag
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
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
	t = av
	goto l
m:
	ax = m.G0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax-16)+12)) = f
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	d = ay
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 0 {
		goto A
	}
B:
	aB = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC&2147418113 == 1717960705 {
		goto C
	}
	J = d + 28
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(J) < uint32(aD+aE<<2) {
		d = J
		goto z
	}
b:
	O = f + 68
D:
	P = 2
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	if w == 0 {
		j = P
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if aN&126976 != 8192 {
		j = P
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w+12)))
	j = aO
e:
	c = j
	h = base.B2i32(j == 2)
	e = 2
	goto n
f:
	O = g - 8
	goto D
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if aJ == g {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	N = 5
	if aK&N != N {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if aM&1 == 0 {
		goto f
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if L == 0 {
		goto b
	}
	g = L
	goto c
E:
	u = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF&2 != 0 {
		g = u
		goto c
	}
	K = u
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K-4)))
	v = aG & -4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aH&2 == 0 {
		K = v
		goto F
	}
	g = v
	goto c
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA != 0 {
		goto E
	}
	goto B
o:
	if h != 0 {
		q = c
		r = h
		i = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ == 0 {
		Z = c
		aa = h
		ab = e
		goto t
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aR&32 == 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+44)))
	y = *(*int32)(unsafe.Add(a, uint32(aS)))
	if y == -1 {
		q = c
		r = y
		i = e
		goto a
	}
	Q = y
H:
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = aT
	l = Q
	goto p
G:
	x = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if x != -1 {
		Q = x
		goto H
	}
	q = c
	r = x
	i = e
	goto a
q:
	S = 0
	aV = m.G1
	if aV == 2 {
		goto I
	}
	n = k
	A = S
	o = l
J:
	a3 = m.G1
	if a3 == 2 {
		goto K
	}
	B = S
L:
	ba = m.G1
	T = 0
	if base.B2i32(ba == T)|base.B2i32(B == T) != 0 {
		goto M
	}
	p = o
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(B == 1) != 0 {
		goto O
	}
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bp = m.G1
	if bp == 1 {
		ad = k
		ae = l
		af = e
		ag = 0
		goto d
	}
	Y = X
	goto r
I:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 12
	aZ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	n = a0
	A = a1
	o = a2
	goto J
h:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = W
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = V
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	X = 0
	goto g
K:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	B = a9
	goto L
M:
	m.StepsLeft = b - 1
	bb = Fn7622(m, n, A, o)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		V = o
		W = 0
		goto h
	}
	p = bb
	goto N
O:
	m.StepsLeft = b - 1
	Fn7608(m, p, n)
	a = m.M
	b = m.StepsLeft
	U = 1
	be = m.G1
	if be == U {
		V = p
		W = U
		goto h
	}
	goto P
Q:
	X = p
	goto g
s:
	m.StepsLeft = b
	return i
u:
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	D = bs
	goto v
w:
	m.StepsLeft = b - 1
	Fn3993(m, D, 16910062, 0)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bu = m.G1
	if bu == ac {
		ad = D
		ae = aa
		af = ab
		ag = ac
		goto d
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7013(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ah, ai, aj, ak, al, D, am, an, d, E, ao, ap, aq, ar, as int32
	var at, au, g, av, aw, h, ax, i, F, G, H, ay, I, s, az, j int32
	var t, aA, J, K, aB, aC, k, L, aD, N, aE, O, l, n, aF, P int32
	var aG, aH, aI, aJ, aK, Q, aL, aM, o, R, aN, aO, aP, aQ, aR, aS int32
	var aT, S, aU, aV, u, aW, T, aX, aY, U, aZ, a0, a1, a2, a3, a4 int32
	var a5, V, a6, a7, a8, W, X, a9, p, ba, e, bb, bc, bd, be, bf int32
	var q, bg, bh, bi, bj, f, Y, Z, aa, bk, bl, bm, bn, bo, bp, bq int32
	var ab, br, bs, v, w, ac, c, x, ad, ae, bt, bu, y, bv, af, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, r, bG, bH, bI, bJ, bK, z int32
	var A, B, bL, bM, bN, bO, bP, bQ, ag, bR, bS, bT int32
	_ = bw
	C = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	d = l0
	E = C
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	g = C
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	h = E
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	j = d
	t = h
l:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(g == J) != 0 {
		goto m
	}
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	k = j
	L = t
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	l = k
	n = L
r:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	p = n
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	bK = m.G1
	if bK == 0 {
		goto w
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
	D = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = am
	E = an
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = B
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = A
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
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
	g = au
	goto h
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = base.B2i32(aw&2 == 0)
	goto j
k:
	if h != 0 {
		s = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if i == 0 {
		s = i
		goto b
	}
	F = i + 16
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	H = base.B2i32(G&32 == 0)
	if G&32 == 0 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	I = ay
y:
	if I != 0 {
		k = d
		L = H
		goto p
	}
	s = H
b:
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	j = az
	t = s
	goto l
x:
	I = F
	goto y
m:
	K = 0
	m.StepsLeft = b - 1
	Fn3993(m, j, 16832559, K)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		z = j
		A = t
		B = K
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if N == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N+12)))
	O = aE
A:
	l = k + 20
	n = O
	goto r
z:
	O = 0
	goto A
s:
	P = 0
	aG = m.G1
	if aG == 2 {
		goto B
	}
	o = n
	R = P
C:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	S = P
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
	u = R
G:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(S == T) != 0 {
		goto H
	}
	U = o
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = 1
	a9 = m.G1
	if a9 == X {
		z = l
		A = n
		B = X
		goto a
	}
	p = W
	goto t
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	o = aL
	R = aM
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
	V = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(V))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = u
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	W = 0
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = aT
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, _consts[19]))
	u = aV
	goto G
H:
	m.StepsLeft = b - 1
	aX = Fn3063(m, u, o)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	U = aX
	goto I
J:
	W = U
	goto c
u:
	e = 0
	bb = m.G1
	if bb == 2 {
		goto L
	}
	f = l
	Y = e
	Z = e
	aa = e
M:
	bk = m.G1
	if bk == 2 {
		goto N
	}
	ab = e
O:
	br = m.G1
	if br == 0 {
		goto P
	}
	c = Y
	x = Z
	ad = aa
	ae = e
Q:
	bt = m.G1
	if bt == 0 {
		goto R
	}
	y = f
S:
	bv = m.G1
	af = 0
	if base.B2i32(bv == af)|base.B2i32(ab == af) != 0 {
		goto T
	}
U:
	by = m.G1
	if by != 0 {
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		z = l
		A = p
		B = 2
		goto a
	}
	goto v
L:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	f = bg
	Y = bh
	Z = bj
	aa = bi
	goto M
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = x
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	goto d
N:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = bq
	goto O
P:
	bs = m.G0
	v = bs - 32
	m.G0 = v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = w
	ac = *(*int32)(unsafe.Add(a, uint32(f+68)))
	c = v
	x = ac
	ad = w
	ae = base.B2i32(ac == w)
	goto Q
R:
	if ae != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3990
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f+60)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	y = c + 12
	goto S
T:
	m.StepsLeft = b - 1
	bw = Fn7480(m, x, 3997, y)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto X
	}
	goto U
W:
	m.G0 = c + 32
	goto d
w:
	m.StepsLeft = b
	return p
}
func Fn7014(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aH, aI, aJ, aK, aL, W, aM, aN, f, X, aO, aP, aQ, aR, aS int32
	var aT, aU, j, aV, aW, k, aX, l, Y, Z, aa, aY, ab, E, aZ, n int32
	var F, a0, ac, ad, a1, a2, o, ae, a3, af, a4, ag, p, q, a5, r int32
	var a6, a7, a8, a9, ba, s, bb, bc, bd, be, c, ah, G, g, bf, bg int32
	var bh, bi, bj, bk, bl, t, bm, u, bn, bo, ai, v, w, bp, aj, bq int32
	var br, d, bs, x, bt, bu, ak, y, z, bv, bw, al, bx, am, by, bz int32
	var an, ao, ap, aq, ar, bA, as, at, au, av, bB, bC, H, bD, bE, bF int32
	var I, J, K, L, N, bG, bH, bI, bJ, bK, bL, A, bM, bN, bO, aw int32
	var ax, bP, B, bQ, h, bR, bS, bT, bU, bV, C, bW, bX, bY, bZ, i int32
	var ay, az, aA, b0, b1, b2, b3, b4, b5, b6, aB, b7, b8, O, P, aC int32
	var e, Q, aD, aE, b9, ca, R, cb, aF, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, D, cm, cn, co, cp, cq, S, T, U, cr, cs, ct, cu int32
	var cv, cw, aG, cx, cy, cz int32
	_ = cc
	V = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	f = l0
	X = V
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	j = V
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	k = X
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	n = f
	F = k
n:
	a0 = m.G1
	ac = 0
	if base.B2i32(a0 == ac)|base.B2i32(j == ac) != 0 {
		goto o
	}
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	o = n
	ae = F
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	p = o
	q = ae
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	B = q
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = aM
	X = aN
	goto h
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = U
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = S
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = T
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	m.StepsLeft = b
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	j = aU
	goto j
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	k = base.B2i32(aW&2 == 0)
	goto l
m:
	if k != 0 {
		E = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if l == 0 {
		E = l
		goto c
	}
	Y = l + 16
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aa = base.B2i32(Z&32 == 0)
	if Z&32 == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = aY
A:
	if ab != 0 {
		o = f
		ae = aa
		goto r
	}
	E = aa
c:
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	n = aZ
	F = E
	goto n
z:
	ab = Y
	goto A
o:
	ad = 0
	m.StepsLeft = b - 1
	Fn3993(m, n, 16832559, ad)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		S = n
		T = F
		U = ad
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if af == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = a4
C:
	p = o + 20
	q = ag
	goto t
B:
	ag = 0
	goto C
u:
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto D
	}
	c = q
	ah = r
	G = r
	g = r
E:
	bf = m.G1
	if bf == 2 {
		goto F
	}
	t = r
G:
	bm = m.G1
	if bm != 0 {
		goto H
	}
	u = base.B2i32(c < 0)
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	v = u
	w = G
K:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(t == aj) != 0 {
		goto L
	}
	d = v
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	x = w
O:
	bt = m.G1
	if bt == 0 {
		goto P
	}
	y = x
	z = g
Q:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(t == 1) != 0 {
		goto R
	}
	am = c
S:
	by = m.G1
	if by == 0 {
		goto T
	}
	ao = am
U:
	ap = ao
	aq = y
	ar = z
V:
	bA = m.G1
	if bA == 0 {
		goto W
	}
	as = ap
	at = d
	au = aq
	av = ar
X:
	bB = m.G1
	if bB == 0 {
		goto Y
	}
	H = as
Z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(t == 2) != 0 {
		goto aa
	}
ab:
	bF = m.G1
	if bF == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = 1
	bP = m.G1
	if bP == ax {
		S = p
		T = q
		U = ax
		goto a
	}
	B = aw
	goto v
D:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	be = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bb
	ah = be
	G = bc
	g = bd
	goto E
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = N
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = I
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = L
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 16
	aw = 0
	goto d
F:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	t = bl
	goto G
H:
	u = ah
	goto I
J:
	if u != 0 {
		as = c
		at = u
		au = G
		av = g
		goto X
	}
	bo = *(*int32)(unsafe.Add(a, _consts[72]))
	if 4 < uint32(c) {
		goto e
	}
	if uint32(c) <= 2 {
		goto e
	}
	ai = c<<3 + 20
ad:
	v = bo
	w = ai
	goto K
e:
	ai = 40
	goto ad
L:
	m.StepsLeft = b - 1
	bq = Fn4463(m, v, 8, w)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		I = c
		J = v
		K = w
		L = g
		N = 0
		goto b
	}
	d = bq
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	x = base.B2i32(uint32(c) < 5)
	goto O
P:
	if x != 0 {
		ap = c
		aq = x
		ar = g
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu&16777216 != 0 {
		goto ae
	}
	ak = 17968704
af:
	y = d + 16
	z = ak
	goto Q
ae:
	ak = 17968592
	goto af
R:
	m.StepsLeft = b - 1
	bw = Fn7450(m, y, z, c)
	a = m.M
	b = m.StepsLeft
	al = 1
	bx = m.G1
	if bx == al {
		I = c
		J = d
		K = y
		L = z
		N = al
		goto b
	}
	am = bw
	goto S
T:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	an = bz | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	ao = an
	goto U
W:
	aw = d
	goto d
Y:
	bC = *(*int32)(unsafe.Add(a, _consts[9]))
	H = bC
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3993(m, H, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		I = H
		J = at
		K = au
		L = av
		N = 2
		goto b
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = 0
	bR = m.G1
	if bR == 2 {
		goto ag
	}
	i = p
	ay = h
	az = h
	aA = h
ah:
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	aB = h
aj:
	b7 = m.G1
	if b7 == 0 {
		goto ak
	}
	e = ay
	Q = az
	aD = aA
	aE = h
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	R = i
an:
	cb = m.G1
	aF = 0
	if base.B2i32(cb == aF)|base.B2i32(aB == aF) != 0 {
		goto ao
	}
ap:
	ce = m.G1
	if ce != 0 {
	}
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cp = m.G1
	if cp == 1 {
		S = p
		T = B
		U = 2
		goto a
	}
	goto x
ag:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = bW
	ay = bX
	az = bZ
	aA = bY
	goto ah
as:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(D))) = R
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Q
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	goto f
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aB = b6
	goto aj
ak:
	b8 = m.G0
	O = b8 - 32
	m.G0 = O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = P
	aC = *(*int32)(unsafe.Add(a, uint32(i+68)))
	e = O
	Q = aC
	aD = P
	aE = base.B2i32(aC == P)
	goto al
am:
	if aE != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3991
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	ca = *(*int32)(unsafe.Add(a, uint32(i+60)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ca
	R = e + 12
	goto an
ao:
	m.StepsLeft = b - 1
	cc = Fn7480(m, Q, 3997, R)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto as
	}
	goto ap
ar:
	m.G0 = e + 32
	goto f
y:
	m.StepsLeft = b
	return B
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Q, R, S, T, U, d, V, W, X, Y, Z, aa, j, c, r int32
	var e, w, x, ab, ac, ad, ae, af, ag, ah, s, ai, aj, k, ak, l int32
	var al, y, n, am, t, f, z, A, B, C, u, D, E, F, v, G int32
	var H, an, h, I, ao, ap, o, p, aq, J, ar, as, i, at, K, au int32
	var av, L, aw, N, ax, O, P, ay, az, aA, aB, aC, aD, g, aE, aF int32
	var aG int32
	q = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	j = l0
	c = l1
	r = l2
	e = l3
	w = q
	x = q
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = q
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	o = w
	p = x
i:
	aq = m.G1
	J = 0
	if base.B2i32(aq == J)|base.B2i32(s == J) != 0 {
		goto j
	}
	i = o
k:
	at = m.G1
	K = 0
	if base.B2i32(at == K)&base.B2i32(i < K) != 0 {
		goto l
	}
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(s == 1) != 0 {
		goto m
	}
	N = j
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = V
	c = aa
	r = W
	e = X
	w = Y
	x = Z
	goto e
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 24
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
	s = ah
	goto g
h:
	if c&3 == 0 {
		f = c
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 0 {
		goto p
	}
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ak == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if al == 0 {
		h = l
		goto b
	}
	y = 3
	n = c + y
	if n&y == 0 {
		f = n
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am == 0 {
		h = n
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto b
	}
	f = t
a:
	z = f - 5
	A = f - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	u = A + B
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = u
		goto q
	}
	F = C
	v = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if an != 0 {
		F = H
		v = v + G
		goto r
	}
	h = H
b:
	I = h - c
s:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	o = ap
	p = I + c
	goto i
p:
	I = 0
	goto s
j:
	m.StepsLeft = b - 1
	ar = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 18108848, c, p)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		O = o
		P = 0
		goto c
	}
	i = ar
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = p
	*(*int32)(unsafe.Add(a, uint32(e+40))) = c
	m.StepsLeft = b
	return i
m:
	m.StepsLeft = b - 1
	av = Fn7185(m, j, i, r, 0, e)
	a = m.M
	b = m.StepsLeft
	L = 1
	aw = m.G1
	if aw == L {
		O = i
		P = L
		goto c
	}
	N = av
	goto n
o:
	m.StepsLeft = b
	return N
}
func Fn7337(m *base.Module, l0 int32) int32 {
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
	if n == 18081180 {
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
	Fn4019(m, h, 18081180)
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
	ab = *(*int32)(unsafe.Add(a, uint32(w+12)))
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
	Fn4020(m, c, 16796388)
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
func Fn7389(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, t, u, e, v, w, x, y, z, A, B, C int32
	var j, D, E, F, G, H, c, I, J, K, L, f, g, h, i, N int32
	var O, P, Q, R, S, T, U, k, l, V, W, X, Y, Z, aa, ab int32
	var ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am, n, an, ao, ap int32
	var aq, ar int32
	_ = V
	o = m.G1
	if o == 2 {
		goto c
	}
	e = l0
d:
	v = m.G1
	w = m.G1
	if w == 2 {
		goto e
	}
	j = 0
f:
	if base.B2i32(v == 0)|base.B2i32(j == 0) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
c:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	e = u
	goto d
i:
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	n = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = am + n
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = e
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar + n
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
	j = C
	goto f
g:
	D = m.G1
	if D == 2 {
		goto j
	}
	f = 0
	g = e
	h = 4133
	i = 4132
k:
	N = m.G1
	O = m.G1
	if O == 2 {
		goto l
	}
	k = 0
m:
	if base.B2i32(N == 0)|base.B2i32(k == 0) != 0 {
		goto n
	}
a:
	X = m.G1
	if X == 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 16
	H = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = L
	g = I
	h = K
	i = J
	goto k
b:
	ah = m.G1
	if ah == 1 {
		goto i
	}
	goto h
o:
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag + 16
	goto b
l:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	k = U
	goto m
n:
	l = 1
	m.StepsLeft = b - 1
	V = Fn7504(m, g, i, h, f, l)
	a = m.M
	b = m.StepsLeft
	W = m.G1
	if W == l {
		goto o
	}
	goto a
	goto a
}
func Fn7473(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, s, t, u, v, w, f, x, y, z, A, b, c, o, p, B int32
	var C, D, E, F, G, H, q, I, i, J, j, k, e, K, r, L int32
	var N, l, O, P, Q, R, S, T, U, V, W, g, X, Y, Z int32
	var n, aa, ab int64
	h = 0
	s = m.G1
	if s == 2 {
		goto b
	}
	b = l0
	c = l1
	o = h
	p = h
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	q = h
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	k = o
	e = p
g:
	K = m.G1
	r = 0
	if base.B2i32(K == r)|base.B2i32(q == r) != 0 {
		goto h
	}
	l = k
i:
	O = m.G1
	if O == 0 {
		goto j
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
	b = x
	c = y
	o = A
	p = z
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
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 16
	m.StepsLeft = d
	return 0
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	q = H
	goto e
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(i) {
		goto l
	}
	j = 0
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	k = j
	e = int32(int64(j) + int64(int32(12)<<(uint(i)%32)))
	goto g
l:
	J = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[77])))
	j = J << 2
	goto m
h:
	m.StepsLeft = d - 1
	L = Fn4592(m, e)
	a = m.M
	d = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto k
	}
	l = L
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+20)))
	base.MemoryCopy(m, l, Q, e)
a:
	m.StepsLeft = d
	return b
}
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, r, s, t, u, e, v, w, x, y, b, f, d, g, z, A int32
	var B, C, D, E, F, l, G, H, n, i, I, o, j, J, p, K int32
	var L, k, N, O, P, Q, R, S, T, U, h, V, W, X int32
	q = m.G1
	if q == 2 {
		goto b
	}
	b = l0
	f = l1
	d = l2
	g = l3
c:
	z = m.G1
	if z == 2 {
		goto d
	}
	l = 0
e:
	G = m.G1
	if G == 0 {
		goto f
	}
	i = g
g:
	I = m.G1
	if I == 0 {
		goto h
	}
	j = f
i:
	J = m.G1
	p = 0
	if base.B2i32(J == p)|base.B2i32(l == p) != 0 {
		goto j
	}
k:
	L = m.G1
	if L == 0 {
		goto l
	}
	k = j
a:
	N = m.G1
	if N == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
	b = v
	f = w
	d = x
	g = y
	goto c
n:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 16
	m.StepsLeft = c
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
	if g == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+68)))
	n = H & 16777215
p:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(b))) = -1073733627
	i = n
	goto g
o:
	n = 0
	goto p
h:
	if f != 0 {
		k = f
		goto a
	}
	o = 17013876
	if d == 0 {
		k = o
		goto a
	}
	j = o
	goto i
j:
	m.StepsLeft = c - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	c = m.StepsLeft
	K = m.G1
	if K == 1 {
		goto n
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = i<<22 | -1073733627
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+16))) = k
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+4))) = O
	m.StepsLeft = c
	return b
}
func Fn7538(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, R, S, T, U, V, p, W, X, Y, c, y, z, Z, aa, ab int32
	var ac, ad, ae, af, q, ag, ah, d, ai, h, aj, i, ak, A, j, al int32
	var r, e, B, C, D, E, s, F, G, H, t, I, J, am, g, k int32
	var an, ao, l, f, u, ap, K, aq, ar, v, as, n, w, at, au, L int32
	var av, N, aw, O, P, Q, ax, ay, az, aA, aB, aC, x, aD, aE, aF int32
	o = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	c = l0
	y = o
	z = o
e:
	Z = m.G1
	if Z == 2 {
		goto f
	}
	q = o
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	l = c
	f = y
	u = z
i:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(q == K) != 0 {
		goto j
	}
	v = l
k:
	as = m.G1
	if as == 0 {
		goto l
	}
	n = v
	w = u
m:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	N = n
o:
	aw = m.G1
	if aw == 0 {
		goto p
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
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = W
	y = Y
	z = X
	goto e
c:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Q
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = P
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 12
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
	q = af
	goto g
h:
	ah = m.G0
	d = ah - 32
	m.G0 = d
	if c&3 == 0 {
		e = c
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai == 0 {
		goto q
	}
	h = c + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj == 0 {
		g = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ak == 0 {
		g = i
		goto b
	}
	A = 3
	j = c + A
	if j&A == 0 {
		e = j
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if al == 0 {
		g = j
		goto b
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto b
	}
	e = r
a:
	B = e - 5
	C = e - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	s = C + D
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = s
		goto r
	}
	H = E
	t = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if am != 0 {
		H = J
		t = t + I
		goto s
	}
	g = J
b:
	k = g - c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(ao)
	l = d + 4
	f = d
	u = k
	goto i
q:
	k = 0
	goto t
j:
	m.StepsLeft = b - 1
	aq = Fn7529(m, l)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		O = l
		P = u
		Q = 0
		goto c
	}
	v = aq
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	n = f + 4
	w = f + 30
	goto m
n:
	m.StepsLeft = b - 1
	au = Fn7513(m, 18726576, n, w)
	a = m.M
	b = m.StepsLeft
	L = 1
	av = m.G1
	if av == L {
		O = n
		P = w
		Q = L
		goto c
	}
	N = au
	goto o
p:
	m.G0 = f + 32
	m.StepsLeft = b
	return N
}
func Fn7541(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, H, I, J, K, L, e, N, O, P, Q, b, s, t, j, R int32
	var S, T, U, V, W, X, k, Y, Z, u, v, f, l, aa, w, n int32
	var ab, x, ac, ad, g, ae, y, z, A, af, ag, o, ah, ai, aj, B int32
	var h, p, q, ak, al, C, am, r, an, ao, D, E, F, G, ap, aq int32
	var ar, as, at, au, i, av, aw, ax int32
	d = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	b = l0
	s = d
	t = d
	j = d
d:
	R = m.G1
	if R == 2 {
		goto e
	}
	k = d
f:
	Y = m.G1
	if Y == 0 {
		goto g
	}
	f = s
	l = t
h:
	aa = m.G1
	if f != 0 {
		goto i
	}
	w = 1
j:
	n = 0
	ab = m.G1
	if base.B2i32(ab == n)|base.B2i32(k == n) != 0 {
		goto k
	}
	x = n
l:
	if x != 0 {
		goto m
	}
	g = l
n:
	ae = m.G1
	if ae == 0 {
		goto o
	}
	h = f
	p = g
	q = j
p:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	r = h
r:
	an = m.G1
	if an == 0 {
		goto s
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
	b = N
	s = Q
	t = O
	j = P
	goto d
a:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 16
	m.StepsLeft = c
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
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 127
	v = int32(uint32(Z)>>22) & u
	f = base.B2i32(v != u)
	l = v
	goto h
i:
	w = aa
	goto j
k:
	x = w
	goto l
m:
	m.StepsLeft = c - 1
	ac = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		D = f
		E = l
		F = j
		G = 0
		goto a
	}
	g = ac
	goto n
o:
	y = b + 16
	z = 0
	if g < z {
		o = z
		goto b
	}
	A = g & 16777215
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	if af <= A {
		o = 0
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(A<<4)+uint32(_consts[39])))
	o = ag
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai&32 != 0 {
		goto t
	}
	B = y
u:
	h = B
	p = o
	q = ah
	goto p
t:
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	B = aj
	goto u
q:
	m.StepsLeft = c - 1
	al = Fn7540(m, h, q, p)
	a = m.M
	c = m.StepsLeft
	C = 1
	am = m.G1
	if am == C {
		D = h
		E = p
		F = q
		G = C
		goto a
	}
	r = al
	goto r
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao&-3145729 | r
	m.StepsLeft = c
	return r
}
func Fn7638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, J, K, L, N, e, O, P, Q, R, S, T, c, f, q int32
	var r, s, t, U, V, W, X, Y, Z, aa, u, ab, v, ac, ad, w int32
	var x, y, ae, af, z, ag, i, j, k, h, A, ah, ai, B, aj, ak int32
	var C, al, l, n, D, am, an, E, o, F, G, H, p, ao, ap, aq int32
	var ar, as, at, au, g, av, aw, ax int32
	d = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	c = l0
	f = l1
	q = d
	r = d
	s = d
	t = d
c:
	U = m.G1
	if U == 2 {
		goto d
	}
	u = d
e:
	ab = m.G1
	if ab != 0 {
		goto f
	}
	v = c + 16
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&32 != 0 {
		goto g
	}
	w = v
h:
	x = f + 16
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ae&32 != 0 {
		goto i
	}
	z = x
j:
	ag = *(*int32)(unsafe.Add(a, uint32(f+12)))
	i = y
	j = w
	k = z
	h = 1
	A = base.B2i32(y != ag)
k:
	ah = m.G1
	if A&base.B2i32(ah == 0) != 0 {
		p = h
		goto a
	}
	ai = m.G1
	B = 0
	if base.B2i32(ai == B)|base.B2i32(u == B) != 0 {
		goto l
	}
	C = c
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	H = h
o:
	p = H
a:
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
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = O
	f = P
	q = T
	r = Q
	s = R
	t = S
	goto c
q:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + 4
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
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
	u = aa
	goto e
f:
	i = q
	j = r
	k = s
	h = t
	A = d
	goto k
g:
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad
	goto h
i:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	z = af
	goto j
l:
	m.StepsLeft = b - 1
	aj = Fn7639(m, c, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		goto q
	}
	C = aj
	goto m
n:
	if C == 0 {
		p = h
		goto a
	}
	if i != 0 {
		goto r
	}
s:
	G = 0
t:
	H = base.B2i32(G != 0)
	goto o
r:
	l = j
	n = k
	D = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = am - an
	if E != 0 {
		G = E
		goto t
	}
	o = 1
	F = D - o
	if F != 0 {
		l = l + o
		n = n + o
		D = F
		goto u
	}
	goto s
p:
	m.StepsLeft = b
	return p
}
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ar = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(ar) <= uint32(f) {
		v = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn4008(m, 16980601, N, j)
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
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(aF) <= uint32(g) {
		A = l
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn3993(m, B, 16860743, e)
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
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn7851(m, h, c)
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
	ae = Fn7852(m, h, c, k, 0)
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
	Fn8601(m, p, A, B)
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
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, Y, Z, aa, ab, ac, h, ad, ae, af, ag, d, c, f, F, ah int32
	var ai, aj, ak, al, am, an, i, ao, j, ap, aq, k, ar, G, H, as int32
	var at, au, av, aw, s, ax, ay, az, e, t, I, aA, aB, aC, aD, aE int32
	var aF, aG, J, aH, aI, l, n, u, aJ, K, L, aK, aL, v, aM, aN int32
	var aO, N, aP, O, aQ, aR, aS, aT, aU, aV, w, aW, aX, aY, P, aZ int32
	var g, a0, Q, o, p, a1, q, a2, a3, R, a4, S, T, x, a5, y int32
	var U, V, W, a6, X, a7, a8, z, A, B, C, D, a9, ba, bb, bc int32
	var bd, be, r, bf, bg, bh int32
	E = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	d = l0
	c = l1
	f = l2
	F = E
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	i = E
f:
	ao = m.G1
	if ao != 0 {
		goto g
	}
	j = base.B2i32(d <= 0)
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = j
j:
	ar = m.G1
	G = 0
	if base.B2i32(ar == G)|base.B2i32(i == G) != 0 {
		goto k
	}
	g = f
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	o = d
	p = k
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	q = c
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	S = g
r:
	T = q
	x = S
s:
	a5 = m.G1
	if a5 == 0 {
		goto t
	}
	y = o
	U = T
	V = x
	W = p
u:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = ad
	c = ag
	f = ae
	F = af
	goto d
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = D
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 16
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
	i = an
	goto f
g:
	j = F
	goto h
i:
	if j != 0 {
		y = d
		U = c
		V = f
		W = j
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aq
	goto j
k:
	H = 0
	as = m.G1
	if as == 2 {
		goto y
	}
	e = f
	t = k
	I = H
z:
	aA = m.G1
	if aA == 2 {
		goto A
	}
	J = H
B:
	aH = m.G1
	if aH == 0 {
		goto C
	}
	n = t
	u = I
D:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(J == K) != 0 {
		goto E
	}
	v = n
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aZ = m.G1
	if aZ == 1 {
		z = d
		A = c
		B = f
		C = k
		D = 0
		goto a
	}
	g = P
	goto l
y:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	az = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = ax
	t = ay
	I = az
	goto z
H:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = L
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 12
	P = 0
	goto b
A:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	J = aG
	goto B
C:
	aI = m.G0
	l = aI - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	n = l + 12
	u = l
	goto D
E:
	L = 0
	m.StepsLeft = b - 1
	aK = Fn7892(m, e, n, L)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto H
	}
	v = aK
	goto F
G:
	if v < 0 {
		goto I
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if aN&4064 != 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = aO
K:
	aP = *(*int32)(unsafe.Add(a, uint32(N+v<<2)))
	O = aP
L:
	m.G0 = u + 16
	P = O
	goto b
I:
	O = 2
	goto L
J:
	N = e + 16
	goto K
m:
	Q = d - 1
	o = Q
	p = base.B2i32(Q == 0)
	goto n
o:
	if p != 0 {
		T = c
		x = g
		goto s
	}
	q = c + 4
	goto p
q:
	m.StepsLeft = b - 1
	a3 = Fn6120(m, o, q, g)
	a = m.M
	b = m.StepsLeft
	R = 1
	a4 = m.G1
	if a4 == R {
		z = o
		A = q
		B = g
		C = p
		D = R
		goto a
	}
	S = a3
	goto r
t:
	m.StepsLeft = b
	return x
v:
	X = 1
	m.StepsLeft = b - 1
	Fn8601(m, y, X, -1)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == X {
		z = y
		A = U
		B = V
		C = W
		D = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, t, J, u, v, ar int32
	var as, at, au, av, aw, ax, g, ay, az, h, i, d, aA, K, w, aB int32
	var aC, aD, aE, aF, x, aG, aH, aI, j, L, N, aJ, aK, aL, aM, aN int32
	var aO, aP, O, aQ, P, k, c, aR, Q, y, z, A, aS, R, aT, aU int32
	var l, aV, aW, S, T, U, aX, V, aY, W, aZ, a0, a1, a2, a3, a4 int32
	var B, a5, a6, a7, X, a8, n, a9, Y, ba, o, p, bb, Z, bc, bd int32
	var be, bf, bg, aa, bh, bi, q, ab, bj, C, bk, bl, bm, bn, bo, bp int32
	var bq, br, ac, bs, bt, D, bu, ad, bv, bw, E, bx, by, bz, bA, bB int32
	var bC, ae, bD, bE, bF, af, ag, bG, r, bH, bI, bJ, ah, bK, F, G int32
	var H, I, bL, bM, bN, bO, bP, bQ, s, bR, bS, bT int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = l0
	J = e
	u = e
	v = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	g = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = t
	d = J
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = u
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	o = i
	p = v
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = o
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = r
s:
	bK = m.G1
	if bK == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = an
	J = ao
	u = aq
	v = ap
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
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
	g = ax
	goto i
j:
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	i = h + 12
	d = h
	goto k
l:
	w = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	j = i
	L = w
	N = w
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	O = w
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	k = L
	c = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	A = k
B:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	S = A
F:
	T = S
	U = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		F = i
		G = u
		H = v
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = aG
	L = aI
	N = aH
	goto v
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto b
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		z = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		z = Q
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 5 {
		T = y
		U = c
		goto G
	}
	z = y
c:
	A = z
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	l = aT
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aW
	goto F
H:
	V = U + 16
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	o = Y
	p = ba
	goto o
p:
	Z = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bj = m.G1
	if bj != 0 {
		goto N
	}
	C = 0
O:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bk == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	r = af
	goto q
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	af = 0
	goto d
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bh
	ab = bi
	goto M
N:
	C = ab
	goto O
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ac = br
	goto Q
R:
	m.StepsLeft = b - 1
	bs = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	D = bs
	goto S
T:
	if D < 0 {
		E = C
		goto e
	}
	ad = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if bv <= ad {
		E = 0
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[39])))
	E = bw
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bI = Fn7935(m, n, p, r, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = r
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == 10)
}
func Fn7965(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, am, an, f, ao, ap, aq, ar, t, J, u, v, as int32
	var at, au, av, aw, ax, ay, g, az, aA, h, i, d, aB, K, w, aC int32
	var aD, aE, aF, aG, x, aH, aI, aJ, j, L, N, aK, aL, aM, aN, aO int32
	var aP, aQ, O, aR, P, k, c, aS, Q, y, z, A, aT, R, aU, aV int32
	var l, aW, aX, S, T, U, aY, V, aZ, W, a0, a1, a2, a3, a4, a5 int32
	var B, a6, a7, a8, X, a9, n, ba, Y, bb, o, p, bc, Z, bd, be int32
	var bf, bg, bh, aa, bi, bj, q, ab, bk, C, bl, bm, bn, bo, bp, bq int32
	var br, bs, ac, bt, bu, D, bv, ad, bw, bx, E, by, bz, bA, bB, bC int32
	var bD, ae, bE, bF, bG, af, ag, bH, r, bI, bJ, bK, ah, bL, ai, F int32
	var G, H, I, bM, bN, bO, bP, bQ, bR, s, bS, bT, bU int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto f
	}
	t = l0
	J = e
	u = e
	v = e
g:
	as = m.G1
	if as == 2 {
		goto h
	}
	g = e
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	i = t
	d = J
k:
	aB = m.G1
	K = 0
	if base.B2i32(aB == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = u
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	o = i
	p = v
o:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = o
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = r
s:
	bL = m.G1
	if bL == 0 {
		goto t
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
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = ao
	J = ap
	u = ar
	v = aq
	goto g
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = I
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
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
	g = ay
	goto i
j:
	aA = m.G0
	h = aA - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	i = h + 12
	d = h
	goto k
l:
	w = 0
	aC = m.G1
	if aC == 2 {
		goto u
	}
	j = i
	L = w
	N = w
v:
	aK = m.G1
	if aK == 2 {
		goto w
	}
	O = w
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	k = L
	c = N
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	A = k
B:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	S = A
F:
	T = S
	U = l
G:
	aY = m.G1
	if aY == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a9 = m.G1
	if a9 == 1 {
		F = i
		G = u
		H = v
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 12
	aG = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = aH
	L = aJ
	N = aI
	goto v
I:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 12
	X = 0
	goto b
w:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		z = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		z = Q
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 5 {
		T = y
		U = c
		goto G
	}
	z = y
c:
	A = z
	goto B
C:
	m.StepsLeft = b - 1
	aU = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto I
	}
	l = aU
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aX
	goto F
H:
	V = U + 16
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aZ
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	o = Y
	p = bb
	goto o
p:
	Z = 0
	bd = m.G1
	if bd == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bk = m.G1
	if bk != 0 {
		goto N
	}
	C = 0
O:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bl == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bv = m.G1
	if bv == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bH = m.G1
	if bH == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	r = af
	goto q
U:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	af = 0
	goto d
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bi
	ab = bj
	goto M
N:
	C = ab
	goto O
P:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ac = bs
	goto Q
R:
	m.StepsLeft = b - 1
	bt = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto U
	}
	D = bt
	goto S
T:
	if D < 0 {
		E = C
		goto e
	}
	ad = D & 16777215
	bw = *(*int32)(unsafe.Add(a, _consts[38]))
	if bw <= ad {
		E = 0
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[39])))
	E = bx
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bJ = Fn7935(m, n, p, r, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		F = r
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bJ
	goto s
t:
	ai = 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + ai
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == ai)
}
func Fn7966(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, t, J, u, v, ar int32
	var as, at, au, av, aw, ax, g, ay, az, h, i, d, aA, K, w, aB int32
	var aC, aD, aE, aF, x, aG, aH, aI, j, L, N, aJ, aK, aL, aM, aN int32
	var aO, aP, O, aQ, P, k, c, aR, Q, y, z, A, aS, R, aT, aU int32
	var l, aV, aW, S, T, U, aX, V, aY, W, aZ, a0, a1, a2, a3, a4 int32
	var B, a5, a6, a7, X, a8, n, a9, Y, ba, o, p, bb, Z, bc, bd int32
	var be, bf, bg, aa, bh, bi, q, ab, bj, C, bk, bl, bm, bn, bo, bp int32
	var bq, br, ac, bs, bt, D, bu, ad, bv, bw, E, bx, by, bz, bA, bB int32
	var bC, ae, bD, bE, bF, af, ag, bG, r, bH, bI, bJ, ah, bK, F, G int32
	var H, I, bL, bM, bN, bO, bP, bQ, s, bR, bS, bT int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = l0
	J = e
	u = e
	v = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	g = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = t
	d = J
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = u
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	o = i
	p = v
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = o
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = r
s:
	bK = m.G1
	if bK == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = an
	J = ao
	u = aq
	v = ap
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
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
	g = ax
	goto i
j:
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	i = h + 12
	d = h
	goto k
l:
	w = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	j = i
	L = w
	N = w
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	O = w
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	k = L
	c = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	A = k
B:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	S = A
F:
	T = S
	U = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		F = i
		G = u
		H = v
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = aG
	L = aI
	N = aH
	goto v
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto b
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		z = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		z = Q
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 5 {
		T = y
		U = c
		goto G
	}
	z = y
c:
	A = z
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	l = aT
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aW
	goto F
H:
	V = U + 16
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	o = Y
	p = ba
	goto o
p:
	Z = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bj = m.G1
	if bj != 0 {
		goto N
	}
	C = 0
O:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bk == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	r = af
	goto q
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	af = 0
	goto d
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bh
	ab = bi
	goto M
N:
	C = ab
	goto O
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ac = br
	goto Q
R:
	m.StepsLeft = b - 1
	bs = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	D = bs
	goto S
T:
	if D < 0 {
		E = C
		goto e
	}
	ad = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if bv <= ad {
		E = 0
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[39])))
	E = bw
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bI = Fn7935(m, n, p, r, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = r
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == 2)
}
func Fn7967(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ai, aj, ak, al, am, f, an, ao, ap, aq, t, J, u, v, ar int32
	var as, at, au, av, aw, ax, g, ay, az, h, i, d, aA, K, w, aB int32
	var aC, aD, aE, aF, x, aG, aH, aI, j, L, N, aJ, aK, aL, aM, aN int32
	var aO, aP, O, aQ, P, k, c, aR, Q, y, z, A, aS, R, aT, aU int32
	var l, aV, aW, S, T, U, aX, V, aY, W, aZ, a0, a1, a2, a3, a4 int32
	var B, a5, a6, a7, X, a8, n, a9, Y, ba, o, p, bb, Z, bc, bd int32
	var be, bf, bg, aa, bh, bi, q, ab, bj, C, bk, bl, bm, bn, bo, bp int32
	var bq, br, ac, bs, bt, D, bu, ad, bv, bw, E, bx, by, bz, bA, bB int32
	var bC, ae, bD, bE, bF, af, ag, bG, r, bH, bI, bJ, ah, bK, F, G int32
	var H, I, bL, bM, bN, bO, bP, bQ, s, bR, bS, bT int32
	e = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	t = l0
	J = e
	u = e
	v = e
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	g = e
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	i = t
	d = J
k:
	aA = m.G1
	K = 0
	if base.B2i32(aA == K)|base.B2i32(g == K) != 0 {
		goto l
	}
	n = u
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	o = i
	p = v
o:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
	r = o
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	ah = r
s:
	bK = m.G1
	if bK == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = an
	J = ao
	u = aq
	v = ap
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = G
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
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
	g = ax
	goto i
j:
	az = m.G0
	h = az - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	i = h + 12
	d = h
	goto k
l:
	w = 0
	aB = m.G1
	if aB == 2 {
		goto u
	}
	j = i
	L = w
	N = w
v:
	aJ = m.G1
	if aJ == 2 {
		goto w
	}
	O = w
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	k = L
	c = N
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	A = k
B:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(O == R) != 0 {
		goto C
	}
	l = c
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	S = A
F:
	T = S
	U = l
G:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = m.G1
	if a8 == 1 {
		F = i
		G = u
		H = v
		I = 0
		goto a
	}
	n = X
	goto m
u:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 12
	aF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = aG
	L = aI
	N = aH
	goto v
I:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	X = 0
	goto b
w:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	k = base.B2i32(P == 0)
	c = P
	goto z
A:
	if k != 0 {
		z = k
		goto c
	}
	Q = c & 3
	if Q != 0 {
		z = Q
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 5 {
		T = y
		U = c
		goto G
	}
	z = y
c:
	A = z
	goto B
C:
	m.StepsLeft = b - 1
	aT = Fn6094(m, c, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto I
	}
	l = aT
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	S = aW
	goto F
H:
	V = U + 16
	if T&8192 != 0 {
		goto J
	}
	W = V
K:
	X = W
	goto b
J:
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY
	goto K
n:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	o = Y
	p = ba
	goto o
p:
	Z = 0
	bc = m.G1
	if bc == 2 {
		goto L
	}
	q = o
	ab = Z
M:
	bj = m.G1
	if bj != 0 {
		goto N
	}
	C = 0
O:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto P
	}
	ac = Z
Q:
	if base.B2i32(bk == 0)|base.B2i32(ac == 0) != 0 {
		goto R
	}
	D = q
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		F = o
		G = n
		H = p
		I = ag
		goto a
	}
	r = af
	goto q
U:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	af = 0
	goto d
L:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	q = bh
	ab = bi
	goto M
N:
	C = ab
	goto O
P:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ac = br
	goto Q
R:
	m.StepsLeft = b - 1
	bs = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto U
	}
	D = bs
	goto S
T:
	if D < 0 {
		E = C
		goto e
	}
	ad = D & 16777215
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	if bv <= ad {
		E = 0
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[39])))
	E = bw
e:
	af = E
	goto d
r:
	m.StepsLeft = b - 1
	bI = Fn7935(m, n, p, r, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		F = r
		G = n
		H = p
		I = 2
		goto a
	}
	ah = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.G0 = d + 16
	m.StepsLeft = b
	return base.B2i32(ah == 0)
}
func Fn7994(m *base.Module, l0 int32) {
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
	Fn4511(m, n)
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
func Fn8016(m *base.Module, l0 int32) int32 {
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
	if n == 18084512 {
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
	Fn4019(m, h, 18084512)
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
	Fn4020(m, c, 16782526)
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
func Fn8062(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o == 18084512 {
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
	Fn4019(m, f, 18084512)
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
	Fn4020(m, c, 16782526)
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
func Fn8153(m *base.Module, l0 int32, l1 int32) int32 {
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
	aK = Fn7957(m, k)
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
	e = 18089328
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
	Fn4019(m, p, e)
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
	Fn4020(m, d, A)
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
func Fn8178(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, C, D, E, F, k, G, H, I, c, e, p, J, K, L int32
	var N, O, P, Q, l, R, d, S, T, q, r, s, g, h, U, n int32
	var t, V, u, W, X, Y, v, Z, w, i, j, aa, x, ab, ac, y int32
	var z, A, ad, ae, af, ag, ah, ai, o, aj, ak, al int32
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
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	ac = m.G1
	if ac == 0 {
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
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = y
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 12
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
	if n == 18085472 {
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
	Fn4019(m, h, 18085472)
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	m.StepsLeft = b
	return c
v:
	w = v
	goto w
r:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16832586)
	a = m.M
	b = m.StepsLeft
	x = 1
	ab = m.G1
	if ab == x {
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
func Fn8179(m *base.Module, l0 int32) int32 {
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
	if n == 18085472 {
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
	Fn4019(m, h, 18085472)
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
	Fn4020(m, c, 16832586)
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
func Fn8247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, W, X, Y, Z, aa, p, ab, ac, ad, c, F, q, ae, af, ag int32
	var ah, ai, aj, ak, h, al, G, e, i, am, H, r, an, I, J, j int32
	var ao, K, s, ap, aq, ar, as, at, f, au, av, aw, ax, ay, t, u int32
	var k, L, N, az, aA, aB, aC, aD, aE, aF, O, aG, aH, v, P, aI int32
	var aJ, aK, w, x, aL, Q, aM, aN, R, aO, aP, aQ, aR, aS, aT, aU int32
	var g, aV, aW, aX, S, aY, d, aZ, T, a0, a1, l, y, a2, a3, z int32
	var a4, a5, U, a6, n, a7, a8, a9, V, ba, A, B, C, D, bb, bc int32
	var bd, be, bf, bg, E, bh, bi, bj int32
	o = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	F = o
	q = o
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	h = o
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	j = F
j:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(h == K) != 0 {
		goto k
	}
	d = q
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	z = j
n:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	n = c
p:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto q
	}
	V = n
r:
	ba = m.G1
	if ba == 0 {
		goto s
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
	p = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c = ab
	F = ac
	q = ad
	goto f
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = D
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 12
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
	h = ak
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
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto t
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if am&8220 != 0 {
		goto u
	}
	I = i
v:
	J = I
w:
	j = J
	goto j
c:
	switch c {
	case 0:
		e = 18725124
		goto a
	default:
	case 2:
		goto x
	case 6:
		goto y
	}
	if c&1 != 0 {
		goto z
	}
	G = 18726620
A:
	e = G
	goto a
y:
	e = 18725120
	goto a
x:
	e = 18725116
	goto a
z:
	G = 18725052
	goto A
t:
	J = 0
	goto w
u:
	H = i
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(H+20)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if an&8220 != 0 {
		H = r
		goto B
	}
	I = r
	goto v
k:
	s = 0
	ap = m.G1
	if ap == 2 {
		goto C
	}
	t = j
	u = 32
	k = 18085776
	L = s
	N = s
D:
	az = m.G1
	if az == 2 {
		goto E
	}
	O = s
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	w = L
	x = N
H:
	aL = m.G1
	Q = 0
	if base.B2i32(aL == Q)|base.B2i32(O == Q) != 0 {
		goto I
	}
	R = k
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G1
	if aY == 1 {
		A = c
		B = j
		C = q
		D = 0
		goto b
	}
	d = S
	goto l
C:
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
	t = au
	u = av
	k = aw
	L = ay
	N = ax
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
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	S = 0
	goto d
E:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	O = aF
	goto F
G:
	aH = m.G0
	v = aH - 16
	m.G0 = v
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	aI = *(*int32)(unsafe.Add(a, uint32(P+28)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+328)))
	w = aK
	x = v
	goto H
I:
	m.StepsLeft = b - 1
	aM = Fn4474(m, w, t, u, k)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto L
	}
	R = aM
	goto J
K:
	m.G0 = x + 16
	S = R
	goto d
m:
	T = d + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if a0&1 == 0 {
		goto M
	}
	l = T
N:
	*(*int64)(unsafe.Add(a, uint32(l))) = 1
	*(*int32)(unsafe.Add(a, uint32(l+20))) = 2
	y = l + 28
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a3 = a2&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(a3)
	z = y
	goto n
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	l = a1
	goto N
o:
	m.StepsLeft = b - 1
	a5 = Fn8244(m, d, c)
	a = m.M
	b = m.StepsLeft
	U = 1
	a6 = m.G1
	if a6 == U {
		A = c
		B = z
		C = d
		D = U
		goto b
	}
	n = a5
	goto p
q:
	m.StepsLeft = b - 1
	a8 = Fn8215(m, n)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		A = n
		B = z
		C = d
		D = 2
		goto b
	}
	V = a8
	goto r
s:
	m.StepsLeft = b
	return V
}
func Fn8420(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var u, v, g, C, j, h, a, D, k, c, E, l, d, F, n, e int32
	var G, o, p, w, b, x, H, y, z, I, i, q, r, A, J, B int32
	var s, t int32
	_, _, _, _ = D, E, F, G
	u = 0
	v = 16
	g = l0 + 20
	C = *(*int32)(unsafe.Add(f, uint32(l0+v)))
	j = g + C<<2
	h = j - 4
	a = *(*int32)(unsafe.Add(f, uint32(h)))
	D = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = v
	} else {
		k = u
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	E = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	F = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	G = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		w = 32
	} else {
		w = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = w
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if uint32(b) <= 10 {
		x = 11 - b
		if uint32(g) < uint32(h) {
			H = *(*int32)(unsafe.Add(f, uint32(j-8)))
			y = H
		} else {
			y = 0
		}
		s = int32(int64(a<<(uint(b+21)%32)) | int64(int32(uint32(y)>>(uint(x)%32))))
		t = int32(uint32(a) >> (uint(x) % 32))
	} else {
		if uint32(g) < uint32(h) {
			z = j - 8
			I = *(*int32)(unsafe.Add(f, uint32(z)))
			i = I
			q = z
		} else {
			i = u
			q = h
		}
		r = b - 11
		if r == 0 {
			s = i
			t = a
		} else {
			A = 43 - b
			if uint32(g) < uint32(q) {
				J = *(*int32)(unsafe.Add(f, uint32(q-4)))
				B = J
			} else {
				B = 0
			}
			s = int32(int64(i<<(uint(r)%32)) | int64(int32(uint32(B)>>(uint(A)%32))))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(i)>>(uint(A)%32))))
		}
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(s) | base.I64_extend_i32_u(t|1072693248)<<32)
}
func Fn8449(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ad = Fn8450(m, f, h)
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
	az = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	aA = Fn7947(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	r = az
	s = q
	goto z
A:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16821689, s)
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
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 4647
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 4648
	F = 16
	*(*int32)(unsafe.Add(a, uint32(d+F))) = 4649
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 4650
	*(*int32)(unsafe.Add(a, uint32(d+8))) = j
	m.G0 = g + F
	goto q
}
func Fn8603(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, F, G, H, I, J, i, K, L, N, j, b, s, O, P, Q int32
	var R, S, T, U, k, V, t, u, d, W, e, X, v, w, l, Y int32
	var x, Z, aa, y, n, f, ab, g, o, ac, ad, p, q, ae, af, z int32
	var ag, A, ah, B, C, D, E, ai, aj, ak, al, am, an, r, ao, ap int32
	var aq int32
	h = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	j = l0
	b = l1
	s = h
d:
	O = m.G1
	if O == 2 {
		goto e
	}
	k = h
f:
	V = m.G1
	if V == 0 {
		goto g
	}
	u = h
	d = s
h:
	W = m.G1
	if W == 0 {
		goto i
	}
	e = j
j:
	X = m.G1
	if X|e == 0 {
		goto k
	}
	l = e
l:
	Y = m.G1
	x = 0
	if base.B2i32(Y == x)|base.B2i32(k == x) != 0 {
		goto m
	}
	y = b
n:
	n = l
	f = y
a:
	ab = m.G1
	if ab == 0 {
		goto o
	}
	g = n
	o = f
p:
	ac = m.G1
	if ac == 0 {
		goto q
	}
	p = o
	q = d
r:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	A = g
t:
	ah = m.G1
	if ah == 0 {
		goto u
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
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = K
	b = L
	s = N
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
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 12
	m.StepsLeft = c
	return 0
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
	if b != 0 {
		t = b & 3
		u = t - 1
		d = t
		goto h
	}
	m.StepsLeft = c
	return 2
i:
	switch u {
	case 0, 2:
		g = j
		o = b
		goto p
	default:
	}
	e = base.B2i32(b&255 == 14)
	goto j
k:
	if d != 0 {
		n = e
		f = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = base.B2i32(v&31 != 20)
	if v&31 != 20 {
		n = w
		f = b
		goto a
	}
	l = w
	goto l
m:
	m.StepsLeft = c - 1
	Z = Fn6417(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.G1
	if aa == 1 {
		B = l
		C = b
		D = d
		E = 0
		goto b
	}
	y = Z
	goto n
o:
	m.StepsLeft = c
	return f
q:
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	p = o & -4
	q = ad
	goto r
s:
	m.StepsLeft = c - 1
	af = Fn8604(m, g, p, q, 0)
	a = m.M
	c = m.StepsLeft
	z = 1
	ag = m.G1
	if ag == z {
		B = g
		C = p
		D = q
		E = z
		goto b
	}
	A = af
	goto t
u:
	m.StepsLeft = c
	return A
}
func Fn8765(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, D, E, F, G, f, H, I, J, K, c, k, r, l, L int32
	var N, O, P, Q, R, S, n, T, U, g, V, W, X, h, e, Y int32
	var s, t, u, Z, aa, d, ab, ac, v, ad, ae, af, o, p, ag, ah int32
	var ai, aj, ak, al, am, an, q, ao, ap, aq, ar, as, at, au, av, w int32
	var aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF, aG, aH, y, aI, aJ int32
	var aK, z, A, B, aL, aM, aN, aO, aP, aQ, i, aR, aS, aT int32
	j = 0
	C = m.G1
	if C == 2 {
		goto e
	}
	c = l0
	k = l1
	r = j
	l = j
f:
	L = m.G1
	if L == 2 {
		goto g
	}
	n = j
h:
	T = m.G1
	if T == 0 {
		goto i
	}
	g = r
j:
	V = m.G1
	if V == 0 {
		goto k
	}
	h = g
	e = l
l:
	Y = m.G1
	s = 0
	if base.B2i32(Y == s)|base.B2i32(n == s) != 0 {
		goto m
	}
	d = h
n:
	ab = m.G1
	if ab == 0 {
		goto o
	}
p:
	o = d
	p = e
a:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aJ = m.G1
	if aJ == 0 {
		goto s
	}
b:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = H
	k = K
	r = I
	l = J
	goto f
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = B
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = b
	return 0
g:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 4
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	n = S
	goto h
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	g = U & 1
	goto j
k:
	if g != 0 {
		o = g
		p = l
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	h = X
	e = W
	goto l
m:
	t = 0
	u = 1
	m.StepsLeft = b - 1
	Z = Fn8636(m, h, e, t, u)
	a = m.M
	b = m.StepsLeft
	aa = m.G1
	if aa == u {
		z = h
		A = e
		B = t
		goto c
	}
	d = Z
	goto n
o:
	if d == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ac&8 != 0 {
		goto d
	}
	v = 8
	ad = *(*int32)(unsafe.Add(a, uint32(d+v)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae&15 == v {
		o = d
		p = e
		goto a
	}
	goto b
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if af&2 == 0 {
		goto b
	}
	goto p
q:
	ah = m.G1
	if ah == 2 {
		goto u
	}
	q = k
v:
	ao = m.G1
	ap = m.G1
	if ap == 2 {
		goto w
	}
	w = 0
x:
	if base.B2i32(ao == 0)|base.B2i32(w == 0) != 0 {
		goto y
	}
z:
	ax = m.G1
	if ax == 0 {
		goto A
	}
B:
	y = 1
	aI = m.G1
	if aI == y {
		z = o
		A = p
		B = y
		goto c
	}
	goto r
u:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	q = an
	goto v
C:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + x
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + x
	goto B
w:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	w = av
	goto x
y:
	m.StepsLeft = b - 1
	Fn4134(m, q, 6, 10)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b
	return 10
}
func Fn8916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn8628(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4695
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 8
	goto k
l:
	m.StepsLeft = b - 1
	aa = Fn8902(m, i, j, f)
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
func Fn8950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, F, G, H, I, J, K, k, L, e, N, f, l, n, O, o int32
	var p, q, P, Q, r, b, s, d, g, R, S, h, i, T, U, t int32
	var u, V, v, w, W, X, Y, Z, aa, ab, ac, x, ad, ae, af, ag int32
	var ah, ai, aj, y, ak, al, z, A, j, am, B, C, an, ao, ap, aq int32
	var ar, as, at, D, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	E = m.G1
	if E == 2 {
		goto a
	}
	k = 0
b:
	L = m.G1
	if L == 0 {
		goto c
	}
d:
	V = m.G1
	v = 0
	if base.B2i32(V == v)|base.B2i32(k == v) != 0 {
		goto e
	}
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	m.StepsLeft = c
	return 0
a:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	k = K
	goto b
c:
	e = 4
	N = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	l = *(*int32)(unsafe.Add(a, uint32(N+f)))
	n = *(*int32)(unsafe.Add(a, uint32(l+f)))
	O = *(*int32)(unsafe.Add(a, uint32(n+f)))
	o = 16
	p = *(*int32)(unsafe.Add(a, uint32(n+o)))
	q = l1 + e
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2+o)))
	r = 2
	b = P - Q<<(uint(r)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = b - e
	s = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 28
	R = *(*int32)(unsafe.Add(a, uint32(p+e)))
	if !(uint32(R<<(uint(r)%32)+b+32) < uint32(g)) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	i = 12
	T = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	U = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = b + i
	*(*int32)(unsafe.Add(a, uint32(t))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(b+h))) = U
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(d-i))) = t
	*(*int32)(unsafe.Add(a, uint32(d-20))) = O
	u = 16
	*(*int32)(unsafe.Add(a, uint32(d-24))) = b + u
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(d-u))) = T
	m.StepsLeft = c
	return 10
e:
	w = 0
	W = m.G1
	if W == 2 {
		goto i
	}
	x = w
j:
	ad = m.G1
	if ad == 2 {
		goto k
	}
	y = w
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	j = x
n:
	am = m.G1
	B = 0
	if base.B2i32(am == B)|base.B2i32(y == B) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
r:
	az = m.G1
	if az == 1 {
		goto h
	}
	goto f
i:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	x = ac
	goto j
s:
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	D = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = at + D
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + D
	goto r
k:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = aj
	goto l
m:
	al = m.G0
	z = al - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	j = A
	goto n
o:
	C = 1
	m.StepsLeft = c - 1
	Fn8597(m, j, C)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == C {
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
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, G, H, I, J, K, L, k, N, e, O, f, l, n, P, o int32
	var p, q, Q, R, r, b, s, d, g, S, T, h, i, U, V, t int32
	var u, v, W, w, x, X, Y, Z, aa, ab, ac, ad, y, ae, af, ag int32
	var ah, ai, aj, ak, z, al, am, A, B, j, an, C, D, ao, ap, aq int32
	var ar, as, at, au, E, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG int32
	F = m.G1
	if F == 2 {
		goto a
	}
	k = 0
b:
	N = m.G1
	if N == 0 {
		goto c
	}
d:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(k == w) != 0 {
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
	k = L
	goto b
c:
	e = 4
	O = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	l = *(*int32)(unsafe.Add(a, uint32(O+f)))
	n = *(*int32)(unsafe.Add(a, uint32(l+f)))
	P = *(*int32)(unsafe.Add(a, uint32(n+f)))
	o = 16
	p = *(*int32)(unsafe.Add(a, uint32(n+o)))
	q = l1 + e
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(l2+o)))
	r = 2
	b = Q - R<<(uint(r)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = b - e
	s = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 28
	S = *(*int32)(unsafe.Add(a, uint32(p+e)))
	if !(uint32(S<<(uint(r)%32)+b+36) < uint32(g)) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	i = 12
	U = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = 16
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(b+i))) = V
	*(*int32)(unsafe.Add(a, uint32(b+h))) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(d-i))) = u
	v = 20
	*(*int32)(unsafe.Add(a, uint32(d-v))) = P
	*(*int32)(unsafe.Add(a, uint32(d-24))) = b + v
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(d-t))) = U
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
	j = y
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
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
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
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	j = B
	goto n
o:
	D = 1
	m.StepsLeft = c - 1
	Fn8597(m, j, D)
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
func Fn8956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, G, H, I, J, K, L, k, N, e, O, f, l, n, P, o int32
	var p, q, Q, R, r, b, s, d, g, S, T, h, i, U, V, t int32
	var u, v, W, w, x, X, Y, Z, aa, ab, ac, ad, y, ae, af, ag int32
	var ah, ai, aj, ak, z, al, am, A, B, j, an, C, D, ao, ap, aq int32
	var ar, as, at, au, E, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG int32
	F = m.G1
	if F == 2 {
		goto a
	}
	k = 0
b:
	N = m.G1
	if N == 0 {
		goto c
	}
d:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(k == w) != 0 {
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
	k = L
	goto b
c:
	e = 4
	O = *(*int32)(unsafe.Add(a, uint32(l2+e)))
	f = 8
	l = *(*int32)(unsafe.Add(a, uint32(O+f)))
	n = *(*int32)(unsafe.Add(a, uint32(l+f)))
	P = *(*int32)(unsafe.Add(a, uint32(n+f)))
	o = 16
	p = *(*int32)(unsafe.Add(a, uint32(n+o)))
	q = l1 + e
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(l2+o)))
	r = 2
	b = Q - R<<(uint(r)%32)
	*(*int32)(unsafe.Add(a, uint32(q))) = b - e
	s = l0 + f
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 28
	S = *(*int32)(unsafe.Add(a, uint32(p+e)))
	if !(uint32(S<<(uint(r)%32)+b+36) < uint32(g)) {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	h = 8
	*(*int64)(unsafe.Add(a, uint32(d-h))) = 0
	i = 12
	U = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	V = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	t = 16
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(u))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(b+i))) = V
	*(*int32)(unsafe.Add(a, uint32(b+h))) = l
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	*(*int32)(unsafe.Add(a, uint32(d-i))) = u
	v = 20
	*(*int32)(unsafe.Add(a, uint32(d-v))) = P
	*(*int32)(unsafe.Add(a, uint32(d-24))) = b + v
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(d-t))) = U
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
	j = y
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
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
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
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	j = B
	goto n
o:
	D = 1
	m.StepsLeft = c - 1
	Fn8597(m, j, D)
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
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8597(m, i, E)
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
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	j = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8597(m, j, E)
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
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8597(m, i, E)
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
func Fn8965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	i = C
	goto n
o:
	E = 1
	m.StepsLeft = c - 1
	Fn8597(m, i, E)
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
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	i = B
	goto n
o:
	D = 1
	m.StepsLeft = c - 1
	Fn8597(m, i, D)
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
func Fn8983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, y, z, A, B, C, b, D, E, F, G, H, I, J, K, L int32
	var g, h, d, i, q, r, s, t, u, N, O, P, Q, R, S, T int32
	var v, U, V, W, X, Y, Z, aa, j, k, l, n, o, p, ab, w int32
	var ac, ad, x, ae, af, ag, ah, ai, aj, ak, c, al, am, an int32
	f = 0
	y = m.G1
	if y == 2 {
		goto a
	}
	g = l0
	h = l1
	d = l2
	i = l3
	q = f
	r = f
	s = f
	t = f
	u = f
b:
	N = m.G1
	if N == 2 {
		goto c
	}
	v = f
d:
	U = m.G1
	if U == 0 {
		goto e
	}
	j = d
	k = q
	l = r
	n = s
	o = t
	p = u
f:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(v == w) != 0 {
		goto g
	}
	x = g
h:
	ae = m.G1
	if ae == 0 {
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
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = D
	h = E
	d = F
	i = G
	q = L
	r = H
	s = I
	t = J
	u = K
	goto b
j:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	ak = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 36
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
	v = T
	goto d
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+20)))
	j = aa
	k = Z
	l = V
	n = W
	o = X
	p = Y
	goto f
g:
	m.StepsLeft = e - 1
	ac = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, h, l, n, o, p, k, j)
	a = m.M
	e = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto j
	}
	x = ac
	goto h
i:
	m.StepsLeft = e
	return x
}
func Fn9049(m *base.Module, l0 int32) int32 {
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
	if n == 18090968 {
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
	Fn4019(m, h, 18090968)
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
	Fn4020(m, c, 16836960)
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
func Fn9074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, D, E, F, G, c, H, I, J, K, L, e, f, s, t int32
	var u, N, O, P, Q, R, S, T, l, U, V, g, v, h, i, n int32
	var W, w, o, X, Y, j, Z, p, aa, x, q, ab, y, r, ac, ad int32
	var ae, z, A, B, af, ag, ah, ai, aj, ak, d, al, am, an int32
	_ = ac
	k = 0
	C = m.G1
	if C == 2 {
		goto c
	}
	e = l0
	f = l1
	s = l2
	t = k
	u = k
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
	h = s
	i = t
	n = u
h:
	W = m.G1
	w = 0
	if base.B2i32(W == w)|base.B2i32(l == w) != 0 {
		goto i
	}
	j = f
j:
	Z = m.G1
	if Z != 0 {
		goto k
	}
	p = base.B2i32(j < 0)
l:
	aa = m.G1
	if aa == 0 {
		goto m
	}
	q = p
n:
	ab = m.G1
	if base.B2i32(ab == 0)|base.B2i32(l == 1) != 0 {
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
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 20
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = H
	f = L
	s = I
	t = J
	u = K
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
	d = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an + 20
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
	g = V - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	h = g
	i = v
	n = g + 8
	goto h
i:
	o = 1
	m.StepsLeft = b - 1
	X = Fn9059(m, i, e, f, o, o, n)
	a = m.M
	b = m.StepsLeft
	Y = m.G1
	if Y == o {
		z = e
		A = f
		B = 0
		goto b
	}
	j = X
	goto j
k:
	p = e
	goto l
m:
	if p != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if x == 0 {
		goto a
	}
	q = x
	goto n
o:
	y = 0
	r = 1
	m.StepsLeft = b - 1
	ac = Fn9052(m, i, j, q, y, y, r)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == r {
		z = q
		A = j
		B = r
		goto b
	}
	goto a
p:
	m.G0 = h + 16
	m.StepsLeft = b
	return 2
}
func Fn9120(m *base.Module, l0 int32, l1 int32) int32 {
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
	if o == 18091472 {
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
	Fn4019(m, f, 18091472)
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
	Fn4020(m, c, 16789107)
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
func Fn9163(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, G, H, I, J, K, l, L, N, O, c, e, r, P, Q, R int32
	var S, T, U, V, n, W, d, X, Y, s, t, u, h, i, Z, o int32
	var v, aa, w, ab, ac, ad, x, ae, y, f, p, af, z, ag, A, B int32
	var ah, ai, j, k, aj, C, ak, al, D, E, F, am, an, ao, ap, aq int32
	var ar, q, as, at, au int32
	g = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	c = l0
	e = g
	r = g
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
	u = g
	h = e
	i = d
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
m:
	aa = m.G1
	w = 0
	if base.B2i32(aa == w)|base.B2i32(n == w) != 0 {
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
	e = O
	r = N
	goto e
c:
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = F
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq + 4
	ar = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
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
	d = r
	goto i
j:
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 12 {
		j = e
		k = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = s & -2
	u = t
	h = s
	i = t
	goto k
l:
	o = u
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 18091676 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+52)))
	if v != 0 {
		o = v
		goto v
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4019(m, i, 18091676)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		D = h
		E = i
		F = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	x = c + 20
	if h&1 != 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ae
x:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(p) < 5 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+20)))
	z = int32(int64(af) + int64(int32(12)<<(uint(p)%32)))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[77])))
	A = ag << 2
	if A == 0 {
		goto b
	}
	base.MemoryFill(m, z, int32(0), A)
b:
	B = f + 3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ai = ah + 1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ai)
	m.StepsLeft = b
	return c
w:
	y = x
	goto x
s:
	m.StepsLeft = b - 1
	Fn4020(m, c, 16834271)
	a = m.M
	b = m.StepsLeft
	C = 1
	ak = m.G1
	if ak == C {
		D = j
		E = k
		F = C
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9399(m *base.Module, l0 int32) {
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
	Y = Fn9182(m, j, c, x)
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
func Fn9502(m *base.Module, l0 int32, l1 int32) {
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
	Fn9231(m, p, o, q, 2, 213, c)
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
func Fn9684(m *base.Module, l0 int32) int32 {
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
	s = Fn9848(m, 40)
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
	l = Fn9848(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if l != 0 {
		g = l
		n = c + 28
		goto h
	}
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	R = Fn9714(m, f, g, 4096, 0, n)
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
	Fn9849(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = h
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return w
}
func Fn9709(m *base.Module, l0 int32) int32 {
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
	Fn9747(m)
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
		*(*int32)(unsafe.Add(a, _consts[18])) = f
		m.StepsLeft = b
		return -1
	}
	m.StepsLeft = b
	return 0
}
func Fn9808(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, o, c, Y, Z, aS int32
	var aT, aU, aV, aW, aX, aY, p, aZ, aa, E, ab, a0, q, F, a1, ac int32
	var ad, ae, af, G, ag, H, ah, ai, r, aj, a2, ak, al, am, e, a3 int32
	var an, a4, I, a5, J, K, ao, f, s, a6, ap, t, a7, a8, a9, ba int32
	var bb, g, bc, bd, be, bf, bg, h, L, aq, ar, u, bh, bi, bj, bk int32
	var bl, bm, bn, v, bo, bp, as, w, i, bq, j, br, at, au, bs, bt int32
	var N, bu, x, av, bv, bw, y, z, bx, by, aw, bz, ax, A, ay, az int32
	var bA, aA, O, P, bB, bC, B, bD, bE, bF, aB, aC, bG, Q, R, S int32
	var T, bH, bI, bJ, bK, bL, bM, k, bN, bO, bP, aD, bQ, d, bR, bS int32
	var aE, aF, bT, bU, aG, bV, l, bW, aH, bX, bY, bZ, b0, aI, U, b1 int32
	var V, W, X, b2, b3, b4, b5, b6, b7, C, b8, b9, ca int32
	_, _ = a3, bY
	D = 0
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	o = l0
	c = l1
	Y = D
	Z = D
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	p = D
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	f = Y
	s = Z
j:
	a6 = m.G1
	ap = 0
	if base.B2i32(a6 == ap)|base.B2i32(p == ap) != 0 {
		goto k
	}
	d = o
l:
	bR = m.G1
	bS = m.G1
	if bS != 0 {
		goto m
	}
	aE = base.B2i32(d < 0)
n:
	if aE != 0 {
		goto o
	}
	aF = 1
p:
	if aF == 0 {
		U = f
		goto c
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	l = f
r:
	bW = m.G1
	if l != 0 {
		goto s
	}
	aH = 1
t:
	if aH == 0 {
		U = l
		goto c
	}
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 2) != 0 {
		goto u
	}
v:
	b0 = m.G1
	if b0 != 0 {
		goto w
	}
	aI = 0
x:
	U = aI
c:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aO
	c = aR
	Y = aP
	Z = aQ
	goto f
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = s
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	m.StepsLeft = b
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	p = aY
	goto h
i:
	aa = 16909852
	E = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ab = 4
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if a0 == E&255 {
		ag = aa
		H = ab
		goto z
	}
	q = aa
	F = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = a1 ^ E&255*16843009
	ad = -2139062144
	if (16843008-ac|ac)&ad != ad {
		ah = q
		ai = F
		goto B
	}
	ae = 4
	af = q + ae
	G = F - ae
	if 3 < uint32(G) {
		q = af
		F = G
		goto A
	}
	ag = af
	H = G
z:
	if H == 0 {
		goto C
	}
	ah = ag
	ai = H
B:
	r = ah
	aj = ai
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E&255 == a2 {
		goto E
	}
	ak = 1
	al = aj - ak
	if al != 0 {
		r = r + ak
		aj = al
		goto D
	}
C:
	am = 0
F:
	if am == 0 {
		goto G
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a3 = base.B2i32(e == 114)
	if e == 114 {
		goto H
	}
	an = 268435456
I:
	m.StepsLeft = b - 1
	a4 = Fn9833(m, c, 43)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		goto J
	}
	I = an
K:
	m.StepsLeft = b - 1
	a5 = Fn9833(m, c, 120)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto L
	}
	J = I
M:
	if e == 114 {
		goto N
	}
	K = J | 4096
O:
	if e == 119 {
		goto P
	}
	ao = K
Q:
	f = 0
	s = ao | base.B2i32(e == 97)
	goto j
E:
	am = r
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	m.StepsLeft = b
	return 0
H:
	an = 67108864
	goto I
J:
	I = 335544320
	goto K
L:
	J = I | 16384
	goto M
N:
	K = J
	goto O
P:
	ao = K | 32768
	goto Q
k:
	t = 0
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	h = o
	L = s
	aq = t
	ar = t
	u = t
S:
	bh = m.G1
	if bh == 2 {
		goto T
	}
	v = t
U:
	bo = m.G1
	if bo == 0 {
		goto V
	}
	w = aq
	i = ar
W:
	bq = m.G1
	if bq == 0 {
		goto X
	}
	j = w
Y:
	br = m.G1
	at = 0
	if base.B2i32(br == at)|base.B2i32(v == at) != 0 {
		goto Z
	}
	N = h
aa:
	bu = m.G1
	if bu == 0 {
		A = N
		ay = j
		az = u
		goto ab
	}
	x = N
	av = j
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	y = av
	z = u
ae:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(v == 1) != 0 {
		goto af
	}
	ax = x
ag:
	A = ax
	ay = y
	az = z
ab:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	O = ay
	P = az
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
	B = O
ak:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
	aB = B
am:
	aC = aB
an:
	bG = m.G1
	if bG == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		V = o
		W = f
		X = 0
		goto a
	}
	d = aD
	goto l
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bc
	L = bg
	aq = bd
	ar = be
	u = bf
	goto S
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = T
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	aD = 0
	goto d
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	v = bn
	goto U
V:
	bp = m.G0
	as = bp - 16
	m.G0 = as
	w = 0
	i = as
	goto W
X:
	if w != 0 {
		x = h
		av = w
		goto ac
	}
	j = i + 12
	goto Y
Z:
	au = 1
	m.StepsLeft = b - 1
	bs = Fn9729(m, h, j, 18890516, 18890520, au)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == au {
		Q = h
		R = j
		S = u
		T = 0
		goto b
	}
	N = bs
	goto aa
ad:
	bw = *(*int32)(unsafe.Add(a, _consts[81]))
	y = i + 12
	z = bw
	goto ae
af:
	m.StepsLeft = b - 1
	by = Fn9748(m, x, y, 18890516, z)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bz = m.G1
	if bz == aw {
		Q = x
		R = y
		S = z
		T = aw
		goto b
	}
	ax = by
	goto ag
ah:
	aA = -1
	O = aA
	P = base.B2i32(A != aA)
	goto ai
aj:
	if P != 0 {
		bC = *(*int32)(unsafe.Add(a, _consts[82]))
		B = bC
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 44
	aC = O
	goto an
al:
	m.StepsLeft = b - 1
	bE = Fn9719(m, A, B, L)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Q = A
		R = B
		S = P
		T = 2
		goto b
	}
	aB = bE
	goto am
ao:
	m.G0 = i + 16
	aD = aC
	goto d
m:
	aE = s
	goto n
o:
	aF = bR
	goto p
q:
	m.StepsLeft = b - 1
	bU = Fn9798(m, d, c)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bV = m.G1
	if bV == aG {
		V = d
		W = f
		X = aG
		goto a
	}
	l = bU
	goto r
s:
	aH = bW
	goto t
u:
	m.StepsLeft = b - 1
	bY = Fn9709(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		V = d
		W = l
		X = 2
		goto a
	}
	goto v
w:
	aI = l
	goto x
y:
	m.StepsLeft = b
	return U
}
func Fn9834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var w, x, V, j, W, k, X, y, l, Y, o, e, z, A, B, C int32
	var p, D, E, F, q, G, H, Z, f, I, g, J, h, K, L, i int32
	var N, d, r, O, s, P, Q, R, t, u, S, v, T, n, U, c int32
	w = l1 & 255
	if w != 0 {
		goto f
	}
	if l0&3 == 0 {
		e = l0
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if V == 0 {
		goto g
	}
	j = l0 + 1
	if j&3 == 0 {
		e = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		e = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto d
	}
	y = 3
	l = l0 + y
	if l&y == 0 {
		e = l
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Y == 0 {
		f = l
		goto d
	}
	o = l0 + 4
	if o&3 != 0 {
		f = o
		goto d
	}
	e = o
c:
	z = e - 5
	A = e - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto h
	}
	F = C
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Z != 0 {
		F = H
		q = q + G
		goto i
	}
	f = H
d:
	I = f - l0
j:
	m.StepsLeft = a
	return I + l0
a:
	m.StepsLeft = a
	return c
b:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	O = -2139062144
	if (16843008-r|r)&O != O {
		v = d
		goto e
	}
	s = d
	P = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P ^ w*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		v = s
		goto e
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	S = -2139062144
	if (16843008-u|u)&S == S {
		s = t
		P = u
		goto k
	}
	v = t
e:
	T = v - 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = T + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		c = n
		goto a
	}
	if U != l1&255 {
		T = n
		goto l
	}
	c = n
	goto a
m:
	g = l0 + 1
	if g&3 == 0 {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if J == 0 {
		c = g
		goto a
	}
	if J == l1&255 {
		c = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if K == 0 {
		c = h
		goto a
	}
	if K == l1&255 {
		c = h
		goto a
	}
	L = 3
	i = l0 + L
	if i&L == 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if N == 0 {
		c = i
		goto a
	}
	if N == l1&255 {
		c = i
		goto a
	}
	d = l0 + 4
	goto b
f:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x == 0 {
		goto q
	}
	if x != l1&255 {
		goto m
	}
	m.StepsLeft = a
	return l0
q:
	m.StepsLeft = a
	return l0
g:
	I = 0
	goto j
n:
	d = g
	goto b
o:
	d = h
	goto b
p:
	d = i
	goto b
}
